package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/kliuchnikovv/dnd/llm"
	"github.com/kliuchnikovv/dnd/master"
)

// masterChatConn — одна WS-сессия мастер-чата. Держит историю этого разговора
// (отдельно от игровой ленты) и mutex на отправку.
type masterChatConn struct {
	mu      sync.Mutex
	history []master.ChatExchange
}

// serveMasterChat — WS-хендлер канала master: прямая беседа с Мастером вне хода.
// Одно сообщение → стрим ответа (start/message/done), без game-state.
func (s *Server) serveMasterChat(w http.ResponseWriter, r *http.Request, uid, chatID string) {
	rt, ok := s.mgr.GetLive(chatID)
	if !ok {
		http.Error(w, "no such session", http.StatusNotFound)
		return
	}
	if s.auth != nil && rt.UserID() != uid {
		http.Error(w, "someone else's session", http.StatusForbidden)
		return
	}

	world, narrator, ok := rt.masterContext()
	if !ok {
		http.Error(w, "no master in this session", http.StatusNotFound)
		return
	}

	// Кто платит. В auth-режиме это владелец токена (uid), и он же владелец
	// сессии — проверка выше. В анонимном режиме токен не идентифицирует
	// пользователя, поэтому плательщиком становится владелец САМОЙ сессии
	// (rt.UserID()): иначе uid пустой, лимит на пользователя не считается
	// вовсе, и канал master стал бы способом тратить чужой бюджет.
	owner := uid
	if owner == "" {
		owner = rt.UserID()
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	mc := &masterChatConn{}
	outSeq := 0
	nextID := func() int { outSeq++; return outSeq }

	for {
		var f Frame
		if err := wsjson.Read(ctx, conn, &f); err != nil {
			return
		}
		switch f.Op {
		case OpPing:
			pong := newFrame(nextID(), chatID, ChannelMaster, KindSignal, OpPing, nil)
			if wsjson.Write(ctx, conn, pong) != nil {
				return
			}
			continue
		case OpMessage:
		default:
			continue
		}

		var in inputPayload
		if len(f.Payload) > 0 {
			_ = json.Unmarshal(f.Payload, &in)
		}
		text := strings.TrimSpace(in.Text)
		if text == "" || len(text) > 2000 {
			continue
		}

		mc.mu.Lock()
		hist := make([]master.ChatExchange, len(mc.history))
		copy(hist, mc.history)
		mc.mu.Unlock()

		st, err := narrator.ChatStream(ctx, text, world, hist, llm.Request{UserID: owner})
		if err != nil {
			errF := Frame{
				ID: nextID(), ChatID: chatID, Channel: ChannelMaster,
				Kind: KindError, Op: OpMessage, Error: map[string]string{"message": err.Error()},
			}
			_ = wsjson.Write(ctx, conn, errF)
			continue
		}

		startF := newFrame(nextID(), chatID, ChannelMaster, KindMeta, OpStart, proseStart{Role: RoleGM})
		if wsjson.Write(ctx, conn, startF) != nil {
			st.Close()
			return
		}

		var reply strings.Builder
		pumpOK := true
		for {
			d, err := st.Recv()
			if d.Text != "" {
				reply.WriteString(d.Text)
				df := newFrame(nextID(), chatID, ChannelMaster, KindData, OpMessage,
					textDelta{Type: "text", Delta: d.Text})
				if wsjson.Write(ctx, conn, df) != nil {
					st.Close()
					return
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				pumpOK = false
				break
			}
		}
		st.Close()
		if !pumpOK {
			cancel()
			return
		}

		mc.mu.Lock()
		mc.history = append(mc.history, master.ChatExchange{Player: text, Master: reply.String()})
		if len(mc.history) > 20 {
			mc.history = mc.history[len(mc.history)-20:]
		}
		mc.mu.Unlock()

		doneF := newFrame(nextID(), chatID, ChannelMaster, KindMeta, OpDone, nil)
		if wsjson.Write(ctx, conn, doneF) != nil {
			return
		}
	}
}
