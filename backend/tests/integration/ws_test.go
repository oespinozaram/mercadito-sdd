package integration

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/require"
)

// WS es una conexión de tiempo real abierta con la sesión del cliente.
type WS struct {
	t    *testing.T
	conn *websocket.Conn
}

func (c *Client) WS() *WS {
	c.T.Helper()
	u, _ := url.Parse(c.Base)
	hdr := http.Header{}
	for _, ck := range c.HC.Jar.Cookies(u) {
		hdr.Add("Cookie", ck.String())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(c.Base, "http")+"/ws", &websocket.DialOptions{HTTPHeader: hdr})
	require.NoError(c.T, err)
	c.T.Cleanup(func() { conn.CloseNow() })
	return &WS{t: c.T, conn: conn}
}

// Next espera el siguiente evento (máximo 3 s, como pide SC-004).
func (w *WS) Next() map[string]any {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var ev map[string]any
	require.NoError(w.t, wsjson.Read(ctx, w.conn, &ev), "no llegó ningún evento en 3 s")
	return ev
}

// NextOfType descarta eventos hasta encontrar uno del tipo pedido.
func (w *WS) NextOfType(typ string) map[string]any {
	w.t.Helper()
	for i := 0; i < 6; i++ {
		if ev := w.Next(); ev["type"] == typ {
			return ev
		}
	}
	w.t.Fatalf("no llegó un evento %s", typ)
	return nil
}
