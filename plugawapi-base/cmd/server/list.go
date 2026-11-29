package main

import (
	"encoding/json"
	"net/http"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func (s *server) handleSendList(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	var body struct {
		To         string `json:"to"`
		Title      string `json:"title"`
		Desc       string `json:"description"`
		ButtonText string `json:"buttonText"`
		Footer     string `json:"footer"`
		Sections   []struct {
			Title string `json:"title"`
			Rows  []struct {
				ID          string `json:"id"`
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"rows"`
		} `json:"sections"`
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
	sections := []*waE2E.ListMessage_Section{}
	for _, sec := range body.Sections {
		rows := []*waE2E.ListMessage_Row{}
		for _, row := range sec.Rows {
			rows = append(rows, &waE2E.ListMessage_Row{
				Title:       proto.String(row.Title),
				Description: proto.String(row.Description),
				RowID:       proto.String(row.ID),
			})
		}
		sections = append(sections, &waE2E.ListMessage_Section{Title: proto.String(sec.Title), Rows: rows})
	}
	bt := body.ButtonText
	if bt == "" { bt = "Ver opções" }
	msg := &waE2E.Message{ListMessage: &waE2E.ListMessage{
		Title:       proto.String(body.Title),
		Description: proto.String(body.Desc),
		ButtonText:  proto.String(bt),
		FooterText:  proto.String(body.Footer),
		Sections:    sections,
	}}
	resp, err := sess.client.SendMessage(r.Context(), jid, msg)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.chatStore.save(sid, jid.String(), sess.client.Store.ID.String(), body.Title, "list", "", resp.Timestamp, true)
	writeJSON(w, 200, map[string]any{"id": resp.ID, "timestamp": resp.Timestamp})
}
