package ws

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	logger "github.com/taigrr/log-socket/v2/log"
)

var (
	acceptOptions    *websocket.AcceptOptions
	acceptOptionsMux sync.RWMutex
)

// SetAcceptOptions replaces the [websocket.AcceptOptions] used by
// [LogSocketHandler]. Passing nil restores the defaults, which only accept
// same-origin requests.
func SetAcceptOptions(opts *websocket.AcceptOptions) {
	acceptOptionsMux.Lock()
	defer acceptOptionsMux.Unlock()
	if opts == nil {
		acceptOptions = nil
		return
	}
	optsCopy := *opts
	optsCopy.Subprotocols = append([]string(nil), opts.Subprotocols...)
	optsCopy.OriginPatterns = append([]string(nil), opts.OriginPatterns...)
	acceptOptions = &optsCopy
}

func getAcceptOptions() *websocket.AcceptOptions {
	acceptOptionsMux.RLock()
	defer acceptOptionsMux.RUnlock()
	if acceptOptions == nil {
		return nil
	}
	optsCopy := *acceptOptions
	return &optsCopy
}

func parseNamespaces(raw string) []string {
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	namespaces := make([]string, 0, len(parts))
	for _, part := range parts {
		namespace := strings.TrimSpace(part)
		if namespace == "" {
			continue
		}
		namespaces = append(namespaces, namespace)
	}
	if len(namespaces) == 0 {
		return nil
	}
	return namespaces
}

// LogSocketHandler upgrades the HTTP connection to a WebSocket and streams
// log entries to the client. An optional "namespaces" query parameter
// (comma-separated) filters which namespaces the client receives.
func LogSocketHandler(w http.ResponseWriter, r *http.Request) {
	// Get namespaces from query parameter, comma-separated.
	// Empty or missing means all namespaces.
	namespaces := parseNamespaces(r.URL.Query().Get("namespaces"))

	conn, err := websocket.Accept(w, r, getAcceptOptions())
	if err != nil {
		logger.Error("accept:", err)
		return
	}
	defer conn.CloseNow()
	// gorilla/websocket imposed no read limit; keep that behavior.
	conn.SetReadLimit(-1)

	lc := logger.CreateClient(namespaces...)
	defer lc.Destroy()
	lc.SetLogLevel(logger.LTrace)
	logger.Info("Websocket client attached.")

	// Start a read pump so the server detects client disconnects promptly
	// and responds to pings and close frames.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go func() {
		defer cancel()
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	}()

	for {
		entry, ok := lc.GetContext(ctx)
		if !ok {
			conn.Close(websocket.StatusGoingAway, "")
			return
		}
		if err := wsjson.Write(ctx, conn, entry); err != nil {
			if !errors.Is(err, context.Canceled) && websocket.CloseStatus(err) == -1 {
				logger.Warn("write:", err)
			}
			return
		}
	}
}
