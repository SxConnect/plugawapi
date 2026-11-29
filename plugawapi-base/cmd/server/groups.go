package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

func (s *server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	var body struct {
		Name         string   `json:"name"`
		Participants []string `json:"participants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	if !sess.client.IsConnected() {
		if err := sess.client.Connect(); err != nil {
			writeJSON(w, 500, map[string]string{"error": "connect failed"})
			return
		}
	}
	parts := []types.JID{}
	for _, p := range body.Participants {
		jid, _ := types.ParseJID(p)
		parts = append(parts, jid)
	}
	info, err := sess.client.CreateGroup(r.Context(), whatsmeow.ReqCreateGroup{Name: body.Name, Participants: parts})
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"id": info.JID.String(), "name": info.Name})
}

func (s *server) handleSetGroupName(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	gid := r.PathValue("gid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	jid, _ := types.ParseJID(gid)
	if err := sess.client.SetGroupName(r.Context(), jid, body.Name); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

func (s *server) handleSetGroupTopic(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	gid := r.PathValue("gid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	var body struct {
		Topic string `json:"topic"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid body"})
		return
	}
	jid, _ := types.ParseJID(gid)
	if err := sess.client.SetGroupTopic(r.Context(), jid, "", "", body.Topic); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

func (s *server) handleSetGroupPhoto(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	gid := r.PathValue("gid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid form"})
		return
	}
	file, _, err := r.FormFile("photo")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "photo required"})
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "read failed"})
		return
	}
	jid, _ := types.ParseJID(gid)
	_, err = sess.client.SetGroupPhoto(r.Context(), jid, data)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

func (s *server) handleGroupParticipants(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	gid := r.PathValue("gid")
	sess, ok := s.sessions.Get(sid)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "session not found"})
		return
	}
	jid, _ := types.ParseJID(gid)
	if r.Method == http.MethodGet {
		info, err := sess.client.GetGroupInfo(r.Context(), jid)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		out := []map[string]any{}
		for _, p := range info.Participants {
			out = append(out, map[string]any{"jid": p.JID.String(), "isAdmin": p.IsAdmin, "isSuperAdmin": p.IsSuperAdmin})
		}
		writeJSON(w, 200, map[string]any{"participants": out})
		return
	}
	var body struct {
		Participants []string `json:"participants"`
		Action       string   `json:"action"` // add, remove, promote, demote
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid body"})
		return
	}
	parts := []types.JID{}
	for _, p := range body.Participants {
		jid2, _ := types.ParseJID(p)
		parts = append(parts, jid2)
	}
	switch body.Action {
	case "add":
		_, err := sess.client.UpdateGroupParticipants(r.Context(), jid, parts, whatsmeow.ParticipantChangeAdd)
		if err != nil { writeJSON(w, 500, map[string]string{"error": err.Error()}); return }
	case "remove":
		_, err := sess.client.UpdateGroupParticipants(r.Context(), jid, parts, whatsmeow.ParticipantChangeRemove)
		if err != nil { writeJSON(w, 500, map[string]string{"error": err.Error()}); return }
	case "promote":
		_, err := sess.client.UpdateGroupParticipants(r.Context(), jid, parts, whatsmeow.ParticipantChangePromote)
		if err != nil { writeJSON(w, 500, map[string]string{"error": err.Error()}); return }
	case "demote":
		_, err := sess.client.UpdateGroupParticipants(r.Context(), jid, parts, whatsmeow.ParticipantChangeDemote)
		if err != nil { writeJSON(w, 500, map[string]string{"error": err.Error()}); return }
	default:
		writeJSON(w, 400, map[string]string{"error": "invalid action"})
		return
	}
	writeJSON(w, 200, map[string]any{"status": "ok"})
}

var _ = fmt.Sprintf
