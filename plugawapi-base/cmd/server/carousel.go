package main

import (
	"encoding/json"
	"net/http"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func (s *server) handleSendCarousel(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	var body struct {
		To    string `json:"to"`
		Body  string `json:"body"`
		Footer string `json:"footer"`
		Cards []struct {
			Title  string `json:"title"`
			Body   string `json:"body"`
			Footer string `json:"footer"`
			Image  string `json:"image"`
			Buttons []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"buttons"`
		} `json:"cards"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid body"})
		return
	}
	if !sess.client.IsConnected() {
		if err := sess.client.Connect(); err != nil {
			writeJSON(w, 500, map[string]string{"error": "connect failed"})
			return
		}
	}
	jid, _ := types.ParseJID(body.To)
	cards := []*waE2E.InteractiveMessage{}
	for _, c := range body.Cards {
		buttons := []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{}
		for _, b := range c.Buttons {
			buttons = append(buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
				Name:             proto.String("quick_reply"),
				ButtonParamsJSON: proto.String(`{"display_text":"` + b.Title + `","id":"` + b.ID + `"}`),
			})
		}
		card := &waE2E.InteractiveMessage{
			Body:   &waE2E.InteractiveMessage_Body{Text: proto.String(c.Body)},
			Footer: &waE2E.InteractiveMessage_Footer{Text: proto.String(c.Footer)},
			Header: &waE2E.InteractiveMessage_Header{Title: proto.String(c.Title)},
			InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
				NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
					Buttons:           buttons,
					MessageParamsJSON: proto.String("{}"),
					MessageVersion:    proto.Int32(3),
				},
			},
		}
		cards = append(cards, card)
	}
	msg := &waE2E.Message{
		InteractiveMessage: &waE2E.InteractiveMessage{
			Body: &waE2E.InteractiveMessage_Body{Text: proto.String(body.Body)},
			Footer: &waE2E.InteractiveMessage_Footer{Text: proto.String(body.Footer)},
			InteractiveMessage: &waE2E.InteractiveMessage_CarouselMessage_{
				CarouselMessage: &waE2E.InteractiveMessage_CarouselMessage{
					Cards:            cards,
					MessageVersion:   proto.Int32(1),
					CarouselCardType: waE2E.InteractiveMessage_CarouselMessage_HSCROLL_CARDS.Enum(),
				},
			},
		},
	}
	resp, err := sess.client.SendMessage(r.Context(), jid, msg)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.chatStore.save(sid, jid.String(), sess.client.Store.ID.String(), body.Body, "carousel", "", resp.Timestamp, true)
	writeJSON(w, 200, map[string]any{"id": resp.ID, "timestamp": resp.Timestamp})
}
