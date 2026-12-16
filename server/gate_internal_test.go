package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// backreturn：gate openstartafter，agent of环backtoolcalloncebynaked 404（"scanstartfailed: HTTP 404"）。
func TestGateInternalRequest(t *testing.T) {
	s := &Server{}
	cases := []struct {
		name   string
		remote string
		path   string
		hdrs   map[string]string
		want   bool
	}{
		{"thismachinestraightconnecttoolinterface", "127.0.0.1:5555", "/api/tools/portscan", nil, true},
		{"thismachine IPv6 back环", "[::1]:5555", "/api/tools/portscan/1", nil, true},
		{"thismachinebutnontoolinterface", "127.0.0.1:5555", "/api/tasks", nil, false},
		{"throughpassed nginx（carry XFF）", "127.0.0.1:5555", "/api/tools/portscan", map[string]string{"X-Forwarded-For": "1.2.3.4"}, false},
		{"throughpassed nginx（X-Real-IP）", "127.0.0.1:5555", "/api/tools/portscan", map[string]string{"X-Real-IP": "1.2.3.4"}, false},
		{"throughpassed Cloudflare", "127.0.0.1:5555", "/api/tools/portscan", map[string]string{"CF-Connecting-IP": "1.2.3.4"}, false},
		{"externalsource", "8.8.8.8:5555", "/api/tools/portscan", nil, false},
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", c.path, nil)
		r.RemoteAddr = c.remote
		for k, v := range c.hdrs {
			r.Header.Set(k, v)
		}
		if got := s.gateInternalRequest(r); got != c.want {
			t.Errorf("%s: gateInternalRequest=%v want %v", c.name, got, c.want)
		}
	}
	_ = http.StatusOK
}
