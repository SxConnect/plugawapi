package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"sync"
	"time"

	"plugawapi/internal/voip/call"
	"plugawapi/internal/voip/core"
	"plugawapi/internal/voip/signaling"
	"plugawapi/internal/voip/wanode"
	"plugawapi/internal/wa"

	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

type Session struct {
	id        string
	name      string
	mgr       *SessionManager
	chatStore *chatStore
	log       *slog.Logger

	client *whatsmeow.Client
	reg    *callRegistry

	mu   sync.Mutex
	auth AuthSnapshot
}

func newSession(mgr *SessionManager, id, name string, client *whatsmeow.Client, cs *chatStore) *Session {
	s := &Session{
		id:        id,
		name:      name,
		mgr:       mgr,
		chatStore: cs,
		log:       mgr.log.With("session", id),
		client:    client,
		auth:      AuthSnapshot{State: "connecting"},
		reg:       newCallRegistry(),
	}
	client.AddEventHandler(s.handleEvent)
	return s
}

func (s *Session) createCall(callID string) *call.CallManager {
	cm := call.NewCallManager(wa.NewSocket(s.client), s.log)
	s.wireCall(cm, callID)
	s.reg.add(callID, &activeCall{cm: cm})
	return cm
}

func (s *Session) wireCall(cm *call.CallManager, callID string) {
	cm.OnIncoming = func(c *call.CallInfo) {
		s.mgr.broker.upsertCall(CallRecord{
			SessionID: s.id, CallID: c.CallID, Direction: "inbound", Peer: c.PeerJid,
			StartedAt: time.Now().UnixMilli(), Status: StatusRinging,
		})
		s.mgr.broker.emitIncoming(s.id, c.CallID, c.PeerJid)
	}
	cm.OnStateChange = func(c *call.CallInfo) {
		if c.IsEnded() {
			s.removeCall(c.CallID)
			s.mgr.broker.endCall(c.CallID, string(c.StateData.EndReason))
			return
		}
		dir := "outbound"
		if c.Direction == core.CallDirectionIncoming {
			dir = "inbound"
		}
		existing, _ := s.mgr.broker.getCall(c.CallID)
		rec := CallRecord{
			SessionID: s.id, CallID: c.CallID, Direction: dir, Peer: c.PeerJid,
			StartedAt: time.Now().UnixMilli(), Status: mapStatus(c.StateData.State),
		}
		if existing != nil {
			rec.Owner = existing.Owner
			rec.StartedAt = existing.StartedAt
		}
		s.mgr.broker.upsertCall(rec)
	}
	cm.OnEnded = func(c *call.CallInfo) {
		s.removeCall(c.CallID)
		s.mgr.broker.endCall(c.CallID, string(c.StateData.EndReason))
	}
	cm.OnPeerAudio = func(pcm16 []float32) {
		ac, ok := s.reg.get(callID)
		if !ok || ac.bridge == nil {
			return
		}
		_ = ac.bridge.WritePCM(pcm16)
		if ac.cm.IsRecording() {
			ac.cm.AppendRecording(pcm16)
		}
	}
}

func (s *Session) startOutgoing(ctx context.Context, peer types.JID, isVideo bool) (string, error) {
	callID := signaling.GenerateCallID()
	cm := s.createCall(callID)
	if err := cm.StartCall(ctx, callID, peer, isVideo); err != nil {
		s.removeCall(callID)
		return "", err
	}
	return callID, nil
}

func (s *Session) callForEvent(from types.JID, data *waBinary.Node) (*activeCall, bool) {
	callID := callIDFromNode(wrapCall(from, data))
	if callID == "" {
		return nil, false
	}
	return s.reg.get(callID)
}

func (s *Session) onIncomingOffer(ctx context.Context, evt *events.CallOffer) {
	node := wrapCall(evt.From, evt.Data)
	callID := callIDFromNode(node)
	if callID == "" {
		return
	}
	if max := s.mgr.maxCalls; max > 0 && s.reg.count() >= max {
		s.rejectOffer(ctx, node, evt.From)
		return
	}
	cm := s.createCall(callID)
	cm.HandleCallOffer(ctx, node, evt.From)
}

func (s *Session) rejectOffer(ctx context.Context, node *waBinary.Node, from types.JID) {
	info := signaling.ExtractNodeInfo(node)
	if info == nil {
		return
	}
	creator := wanode.AttrString(info.InnerNode.Attrs, "call-creator")
	if creator == "" {
		creator = from.String()
	}
	reject := signaling.BuildRejectStanza(from, info.CallID, wanode.MustJID(creator))
	_ = wa.NewSocket(s.client).SendNode(ctx, reject)
	s.log.Info("inbound call rejected: session at capacity", "call_id", info.CallID)
}

func (s *Session) handleEvent(rawEvt any) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic in handleEvent", "panic", r, "stack", string(debug.Stack()))
		}
	}()
	ctx := context.Background()
	switch evt := rawEvt.(type) {
	case *events.Connected:
		if id := s.client.Store.ID; id != nil {
			_ = s.mgr.store.setJID(s.mgr.appCtx, s.id, id.String())
		}
		s.setAuth(AuthSnapshot{State: "open", Paired: true})
	case *events.LoggedOut:
		s.setAuth(AuthSnapshot{State: "logged_out", Paired: false})
	case *events.Disconnected:
		s.log.Warn("disconnected, attempting reconnect")
		go func() {
			for i := 0; i < 5; i++ {
				time.Sleep(time.Duration(i+1) * 2 * time.Second)
				if s.client.IsConnected() {
					return
				}
				if err := s.client.Connect(); err != nil {
					s.log.Warn("reconnect failed", "attempt", i+1, "err", err)
					continue
				}
				s.log.Info("reconnected", "attempt", i+1)
				return
			}
			s.log.Error("reconnect exhausted")
		}()
	case *events.CallOffer:
		s.onIncomingOffer(ctx, evt)
	case *events.CallAccept:
		if ac, ok := s.callForEvent(evt.From, evt.Data); ok {
			ac.cm.HandleCallAccept(ctx, wrapCall(evt.From, evt.Data), evt.From)
		}
	case *events.CallTransport:
		if ac, ok := s.callForEvent(evt.From, evt.Data); ok {
			ac.cm.HandleCallTransport(ctx, wrapCall(evt.From, evt.Data), evt.From)
		}
	case *events.CallTerminate:
		if ac, ok := s.callForEvent(evt.From, evt.Data); ok {
			ac.cm.HandleCallTerminate(wrapCall(evt.From, evt.Data))
		}
	case *events.CallReject:
		if ac, ok := s.callForEvent(evt.From, evt.Data); ok {
			ac.cm.HandleCallTerminate(wrapCall(evt.From, evt.Data))
		}
	case *events.HistorySync:
		if evt.Data == nil {
			break
		}
		s.log.Info("history sync received", "conversations", len(evt.Data.GetConversations()))
		if s.chatStore == nil {
			s.log.Error("chatStore is nil in HistorySync")
			break
		}
		{
			totalMsgs := 0
			s.log.Info("STARTING loop", "nconvs", len(evt.Data.GetConversations()))
			for _, conv := range evt.Data.GetConversations() {
				chatJID := conv.GetID()
				msgs := conv.GetMessages()
				totalMsgs += len(msgs)
				if len(msgs) > 0 {
					s.log.Info("conv has msgs", "chat", chatJID, "count", len(msgs))
				}
				for _, hm := range msgs {
					mi := hm.GetMessage()
					if mi == nil || mi.Message == nil {
						continue
					}
					content := ""
					mediaType := "text"
					mediaURL := ""
					if mi.Message != nil {
						content = mi.Message.GetConversation()
						if content == "" && mi.Message.ExtendedTextMessage != nil {
							content = mi.Message.ExtendedTextMessage.GetText()
						}
						if mi.Message.ImageMessage != nil {
							if content == "" {
								content = mi.Message.ImageMessage.GetCaption()
								if content == "" { content = "[imagem]" }
							}
							mediaType = "image"
							mediaURL = mi.Message.ImageMessage.GetURL()
						}
						if mi.Message.VideoMessage != nil {
							if content == "" {
								content = mi.Message.VideoMessage.GetCaption()
								if content == "" { content = "[video]" }
							}
							mediaType = "video"
							mediaURL = mi.Message.VideoMessage.GetURL()
						}
						if mi.Message.AudioMessage != nil {
							if content == "" { content = "[audio]" }
							mediaType = "audio"
							mediaURL = mi.Message.AudioMessage.GetURL()
						}
						if mi.Message.DocumentMessage != nil {
							if content == "" {
								content = mi.Message.DocumentMessage.GetFileName()
								if content == "" { content = "[documento]" }
							}
							mediaType = "document"
							mediaURL = mi.Message.DocumentMessage.GetURL()
						}
					}
					if mi.Message.StickerMessage != nil {
						if content == "" { content = "[sticker]" }
						mediaType = "sticker"
						mediaURL = mi.Message.StickerMessage.GetURL()
					}
					if mi.Message.LocationMessage != nil {
						if content == "" { content = "[localização]" }
						mediaType = "location"
					}
					if content == "" && mi.Message.ContactMessage != nil {
						content = "[contato]"
					}
					if content == "" && mi.Message.PollCreationMessage != nil {
						content = "[enquete]"
					}
					if content == "" {
						content = "[mensagem]"
					}
					ts := time.Unix(int64(mi.GetMessageTimestamp()), 0)
					fromMe := mi.Key != nil && mi.Key.GetFromMe()
					sender := ""
					if mi.Key != nil {
						sender = mi.Key.GetRemoteJID()
					}
					func() {
						defer func() {
							if r := recover(); r != nil {
								s.log.Error("panic in save", "panic", r)
							}
						}()
						s.log.Info("saving content", "len", len(content), "firstbyte", fmt.Sprintf("%x", []byte(content)[:1]))
						s.chatStore.save(s.id, chatJID, sender, content, mediaType, mediaURL, ts, fromMe)
						s.log.Info("history msg saved", "chat", chatJID)
					}()
				}
			}
			s.log.Info("history sync done", "conversations", len(evt.Data.GetConversations()), "messages", totalMsgs)
		}
	case *events.Message:
		s.log.Info("incoming message event", "from", evt.Info.Sender.String())
		text := ""
		mediaURL := ""
		mediaType := "text"
		if evt.Message != nil {
			text = evt.Message.GetConversation()
			if text == "" && evt.Message.ExtendedTextMessage != nil {
				text = evt.Message.ExtendedTextMessage.GetText()
			}
			if evt.Message.ImageMessage != nil {
				if text == "" {
					text = "[imagem]"
				}
				mediaType = "image"
				mediaURL = evt.Message.ImageMessage.GetURL()
			}
			if evt.Message.VideoMessage != nil {
				if text == "" {
					text = "[video]"
				}
				mediaType = "video"
				mediaURL = evt.Message.VideoMessage.GetURL()
			}
			if evt.Message.AudioMessage != nil {
				if text == "" {
					text = "[audio]"
				}
				mediaType = "audio"
				mediaURL = evt.Message.AudioMessage.GetURL()
			}
			if evt.Message.DocumentMessage != nil {
				if text == "" {
					text = evt.Message.DocumentMessage.GetFileName()
					if text == "" {
						text = "[documento]"
					}
				}
				mediaType = "document"
				mediaURL = evt.Message.DocumentMessage.GetURL()
			}
			if evt.Message.StickerMessage != nil {
				if text == "" {
					text = "[sticker]"
				}
				mediaType = "sticker"
				mediaURL = evt.Message.StickerMessage.GetURL()
			}
			if evt.Message.LocationMessage != nil && text == "" {
				text = "[localizacao]"
			}
			if evt.Message.ContactMessage != nil && text == "" {
				text = "[contato]"
			}
		}
		buttonID := ""
		if evt.Message != nil {
			if br := evt.Message.ButtonsResponseMessage; br != nil {
				buttonID = br.GetSelectedButtonID()
				if buttonID == "" {
					buttonID = br.GetSelectedDisplayText()
				}
			}
			if lr := evt.Message.ListResponseMessage; lr != nil {
				buttonID = lr.GetSingleSelectReply().GetSelectedRowID()
			}
			if ir := evt.Message.InteractiveResponseMessage; ir != nil {
				if nfr := ir.GetNativeFlowResponseMessage(); nfr != nil {
					buttonID = nfr.GetParamsJSON()
				}
			}
		}
		if buttonID != "" {
			text = "button:" + buttonID
			mediaType = "button_reply"
		}
		if text == "" {
			text = "[media]"
		}
		s.chatStore.save(s.id, evt.Info.Chat.String(), evt.Info.Sender.String(), text, mediaType, mediaURL, evt.Info.Timestamp, evt.Info.IsFromMe)
		// dispatch webhook with button_id
		if buttonID != "" {
			if url := os.Getenv("PLUGAWAPI_WEBHOOK_URL"); url != "" {
				go func() {
					b, _ := json.Marshal(map[string]any{
						"session":   s.id,
						"event":     "button_reply",
						"from":      evt.Info.Sender.String(),
						"chat":      evt.Info.Chat.String(),
						"button_id": buttonID,
						"isFromMe":  evt.Info.IsFromMe,
					})
					http.Post(url, "application/json", bytes.NewReader(b))
				}()
			}
		}
		s.log.Info("incoming saved", "chat", evt.Info.Chat.String(), "text", text, "mediaType", mediaType, "mediaURL", mediaURL)
		if url := os.Getenv("PLUGAWAPI_WEBHOOK_URL"); url != "" {
			go func() {
				b, _ := json.Marshal(map[string]any{
					"session":  s.id,
					"event":    "message",
					"from":     evt.Info.Sender.String(),
					"chat":     evt.Info.Chat.String(),
					"text":     text,
					"isFromMe": evt.Info.IsFromMe,
				})
				for i := 0; i < 3; i++ {
					resp, err := http.Post(url, "application/json", bytes.NewReader(b))
					if err == nil && resp.StatusCode < 300 {
						resp.Body.Close()
						return
					}
					if resp != nil {
						resp.Body.Close()
					}
					time.Sleep(time.Duration(i+1) * time.Second)
				}
				s.log.Warn("webhook delivery failed after retries")
			}()
		}
	}
}

func (s *Session) connect(ctx context.Context) error {
	if s.client.Store.ID != nil {
		return s.client.Connect()
	}
	return s.startPairing(ctx)
}

func (s *Session) startPairing(ctx context.Context) error {
	qrChan, err := s.client.GetQRChannel(ctx)
	if err != nil {
		return err
	}
	if err := s.client.Connect(); err != nil {
		return err
	}
	go func() {
		for evt := range qrChan {
			switch evt.Event {
			case "code":
				s.log.Info("scan the QR code to pair this session")
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				s.setAuth(AuthSnapshot{State: "qr", QR: evt.Code})
				s.mgr.broker.emitSessionQR(s.id, evt.Code)
			case "success":
				if id := s.client.Store.ID; id != nil {
					_ = s.mgr.store.setJID(s.mgr.appCtx, s.id, id.String())
				}
				s.setAuth(AuthSnapshot{State: "open", Paired: true})
			case "timeout":
				s.setAuth(AuthSnapshot{State: "logged_out", Paired: false})
			}
		}
	}()
	return nil
}

func (s *Session) setAuth(a AuthSnapshot) {
	s.mu.Lock()
	s.auth = a
	s.mu.Unlock()
	s.mgr.broker.emitAuthState(s.id, a)
	s.mgr.broker.emitSessionList(s.mgr.infos())
}

func (s *Session) info() SessionInfo {
	s.mu.Lock()
	a := s.auth
	s.mu.Unlock()
	jid := ""
	if id := s.client.Store.ID; id != nil {
		jid = id.String()
	}
	return SessionInfo{ID: s.id, Name: s.name, JID: jid, State: a.State, Paired: a.Paired || jid != "", QR: a.QR}
}

func (s *Session) setBridge(callID string, b *Bridge) {
	oldB, found := s.reg.setBridge(callID, b)
	if !found {
		b.Close()
		return
	}
	if oldB != nil {
		oldB.Close()
	}
}

func (s *Session) removeCall(callID string) {
	ac, ok := s.reg.remove(callID)
	if !ok {
		return
	}
	if ac.bridge != nil {
		ac.bridge.Close()
	}
}

func (s *Session) terminateCall(callID string, reason core.EndCallReason) {
	ac, ok := s.reg.get(callID)
	if !ok {
		return
	}
	_ = ac.cm.EndCall(context.Background(), reason)
}

func (s *Session) teardownAllCalls() {
	for _, ac := range s.reg.drain() {
		_ = ac.cm.EndCall(context.Background(), core.EndCallReasonUserEnded)
		if ac.bridge != nil {
			ac.bridge.Close()
		}
	}
}

func (s *Session) replaceClient(client *whatsmeow.Client) {
	s.teardownAllCalls()
	s.client.Disconnect()
	s.client = client
	client.AddEventHandler(s.handleEvent)
}

func (s *Session) shutdown() {
	s.teardownAllCalls()
	s.client.Disconnect()
}

func mapStatus(state core.CallState) CallStatus {
	switch state {
	case core.CallStateActive:
		return StatusConnected
	case core.CallStateEnded:
		return StatusEnded
	case core.CallStateInitiating:
		return StatusStarting
	default:
		return StatusRinging
	}
}
