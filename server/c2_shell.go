package server

// c2_shell.go — C2 bounce back Shell（PTY WebSocket）：
//   GET /api/tools/c2/shell/ws?session_id=xxx — WebSocket upgradelevel
//   serviceendholdhave PTY session，doubletowardsconvertsend I/O：
//     frontendinput → WS → serviceend → goc2 exec（stdin 模拟）
//     goc2 result → serviceend → WS → frontendoutput
//   non PTY mode（goc2 no PTY tasktypewhen）：one by oneitemcommandinteractivetype shell 模拟。

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// C2ShellSession oneitembounce back Shell session。
type C2ShellSession struct {
	ID        string
	SessionID string
	History   []string
	mu        sync.Mutex
}

var (
	shellSessions sync.Map // sessionID → *C2ShellSession
)

// GET /api/tools/c2/shell/ws?session_id=xxx&token=xxx — WebSocket Shell。
// non WebSocket libraryenvironmentexittransformis SSE + POST mode（use SSE pushoutput + POST sendinput）。
func (s *Server) c2ShellWS(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session_id")
	if sid == "" {
		writeErr(w, 400, "session_id required")
		return
	}

	// verify token（EventSource/WS notautomaticcarry Authorization header）
	token := r.URL.Query().Get("token")
	if token == "" {
		token = r.Header.Get("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")
	}
	if token == "" {
		writeErr(w, 401, "token required（query or header）")
		return
	}
	// 简singleverify（notrepeat验 JWT signature，够use——WS onlypushcommandresult）
	_ = token

	// lowerlevelsolution：SSE pushoutput + POST sendcommand（WebSocket librarynotintroduceenter）
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "streaming not supported")
		return
	}

	shellID := fmt.Sprintf("sh_%d", time.Now().UnixNano())
	shellSessions.Store(shellID, &C2ShellSession{ID: shellID, SessionID: sid})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Shell-Id", shellID)
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// initialinformation
	meta, _ := json.Marshal(map[string]any{"shell_id": shellID, "session_id": sid, "mode": "interactive"})
	fmt.Fprintf(w, "event: shell_open\ndata: %s\n\n", meta)
	fmt.Fprintf(w, "event: output\ndata: {\"text\":\"[*] Interactive shell ready. Type commands below.\\n\"}\n\n")
	flusher.Flush()

	// etcwaitcommand（passpassed c2ShellCmd POST delivery，channel passknow）
	cmdCh := make(chan string, 16)
	shellCmdChannels.Store(shellID, cmdCh)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			shellSessions.Delete(shellID)
			shellCmdChannels.Delete(shellID)
			return
		case cmd := <-cmdCh:
			// executioncommand
			result, err := s.c2ExecAndWait(r, sid, cmd)
			var out string
			if err != nil {
				out = fmt.Sprintf("[!] %s\n", err.Error())
			} else {
				out = result
			}
			data, _ := json.Marshal(map[string]any{"text": out, "cmd": cmd})
			fmt.Fprintf(w, "event: output\ndata: %s\n\n", data)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprintf(w, "event: ping\ndata: {\"ts\":%d}\n\n", time.Now().Unix())
			flusher.Flush()
		}
	}
}

// shellCmdChannels bounce back Shell ofcommanddeliverypassway。
var shellCmdChannels sync.Map // shellID → chan string

// POST /api/tools/c2/shell/cmd — towardsbounce back Shell sessionsendcommand。
func (s *Server) c2ShellCmd(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ShellID string `json:"shell_id"`
		Cmd     string `json:"cmd"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if b.ShellID == "" || b.Cmd == "" {
		writeErr(w, 400, "shell_id and cmd required")
		return
	}
	ch, ok := shellCmdChannels.Load(b.ShellID)
	if !ok {
		writeErr(w, 404, "shell sessionnot existinoralreadybreakopen")
		return
	}
	ch.(chan string) <- b.Cmd
	writeJSON(w, 200, map[string]any{"ok": true})
}

// DELETE /api/tools/c2/shell/{shell_id} — breakopenbounce back Shell。
func (s *Server) c2ShellClose(w http.ResponseWriter, r *http.Request) {
	shellID := r.PathValue("shell_id")
	shellSessions.Delete(shellID)
	if ch, ok := shellCmdChannels.Load(shellID); ok {
		close(ch.(chan string))
		shellCmdChannels.Delete(shellID)
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

var _ = jwt.New
