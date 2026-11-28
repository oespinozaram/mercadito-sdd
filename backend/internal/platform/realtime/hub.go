// Package realtime es el hub en memoria que empuja eventos a las conexiones WebSocket
// de cada usuario (research.md §8). Una sola instancia de la app.
package realtime

import (
	"context"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
)

// Notifier es lo único que necesitan otros paquetes para avisar a un usuario.
type Notifier interface {
	SendToUser(userID uuid.UUID, eventType string, data any)
	CloseUser(userID uuid.UUID, code int, reason string)
}

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type conn struct {
	ws   *websocket.Conn
	send chan Event
}

type Hub struct {
	mu    sync.RWMutex
	conns map[uuid.UUID]map[*conn]struct{}
}

func NewHub() *Hub { return &Hub{conns: map[uuid.UUID]map[*conn]struct{}{}} }

func (h *Hub) add(id uuid.UUID, c *conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.conns[id] == nil {
		h.conns[id] = map[*conn]struct{}{}
	}
	h.conns[id][c] = struct{}{}
}

func (h *Hub) remove(id uuid.UUID, c *conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns[id], c)
	if len(h.conns[id]) == 0 {
		delete(h.conns, id)
	}
}

// SendToUser entrega a todas las pestañas conectadas del usuario; si no hay, no hace nada.
func (h *Hub) SendToUser(userID uuid.UUID, eventType string, data any) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.conns[userID] {
		select {
		case c.send <- Event{Type: eventType, Data: data}:
		default: // cola llena: el cliente se pondrá al día por REST al reconectar
		}
	}
}

// CloseUser cierra todas las conexiones del usuario (por ejemplo, al suspender la cuenta).
func (h *Hub) CloseUser(userID uuid.UUID, code int, reason string) {
	h.mu.RLock()
	cs := make([]*conn, 0, len(h.conns[userID]))
	for c := range h.conns[userID] {
		cs = append(cs, c)
	}
	h.mu.RUnlock()
	for _, c := range cs {
		c.ws.Close(websocket.StatusCode(code), reason)
	}
}

// Serve atiende una conexión ya aceptada hasta que se cierre.
func (h *Hub) Serve(ctx context.Context, userID uuid.UUID, ws *websocket.Conn) {
	c := &conn{ws: ws, send: make(chan Event, 32)}
	h.add(userID, c)
	defer h.remove(userID, c)
	defer ws.CloseNow()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Lectura: el cliente no envía nada útil; se descarta y sirve para detectar el cierre y los pong.
	go func() {
		defer cancel()
		for {
			if _, _, err := ws.Read(ctx); err != nil {
				return
			}
		}
	}()

	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-c.send:
			wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
			err := wsjson.Write(wctx, ws, ev)
			wcancel()
			if err != nil {
				return
			}
		case <-ping.C:
			pctx, pcancel := context.WithTimeout(ctx, 10*time.Second)
			err := ws.Ping(pctx)
			pcancel()
			if err != nil {
				return
			}
		}
	}
}

// Nop descarta todo; útil en pruebas que no usan tiempo real.
type Nop struct{}

func (Nop) SendToUser(uuid.UUID, string, any) {}
func (Nop) CloseUser(uuid.UUID, int, string)  {}
