package server

// c2_settings.go — goc2 (C2 teamserver) connectionconfiguration：settings key c2_url/c2_token，
// startandsavewhensyncenter c2client runwhendefault（excellentfirstlevel settings > env > built-indefault）。
// token onlyenterserviceend settings table，absolutelynotwriteentercode/仓library。

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Autumn-27/artex/c2client"
)

const (
	settingC2URL   = "c2_url"
	settingC2Token = "c2_token"
)

// syncC2Settings to settings hereof goc2 configurationsyncenter c2client defaultvalue。
// notconfigurationwhennotmove（keep env/built-indefault）。
func (s *Server) syncC2Settings() {
	u, okU, _ := s.m.PG().GetSetting(settingC2URL)
	t, okT, _ := s.m.PG().GetSetting(settingC2Token)
	if (!okU || strings.TrimSpace(u) == "") && (!okT || strings.TrimSpace(t) == "") {
		return
	}
	base := c2client.CurrentOrDefault()
	if okU && strings.TrimSpace(u) != "" {
		base.BaseURL = strings.TrimRight(strings.TrimSpace(u), "/")
	}
	if okT && strings.TrimSpace(t) != "" {
		base.Token = strings.TrimSpace(t)
	}
	c2client.SetDefault(base)
}

func (s *Server) c2SettingsGet(w http.ResponseWriter, r *http.Request) {
	u, _, _ := s.m.PG().GetSetting(settingC2URL)
	t, _, _ := s.m.PG().GetSetting(settingC2Token)
	// token onlybackfront 6 bitsupplyconfirm，completevaluenotbelowsend
	masked := ""
	if len(t) > 6 {
		masked = t[:6] + "…"
	} else if t != "" {
		masked = "alreadysettings"
	}
	writeJSON(w, 200, map[string]any{"url": u, "token_masked": masked})
}

func (s *Server) c2SettingsSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if body.URL != "" && !strings.HasPrefix(strings.TrimSpace(body.URL), "http") {
		writeErr(w, 400, "url 需以 http(s):// openhead")
		return
	}
	if body.URL != "" {
		if err := s.m.PG().SetSetting(settingC2URL, strings.TrimSpace(body.URL)); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	// token emptystring=clearconfiguration（backexit env/default）；occupybit符 "…" tableshownotchange
	if body.Token != "…" {
		if err := s.m.PG().SetSetting(settingC2Token, strings.TrimSpace(body.Token)); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	s.syncC2Settings()
	// 探live：columnonesecondary clients verifyconfiguration
	cli := c2client.New(c2client.CurrentOrDefault())
	_, err := cli.ListClients(r.Context(), nil)
	status := "ok"
	if err != nil {
		status = "unreachable: " + err.Error()
	}
	writeJSON(w, 200, map[string]any{"ok": err == nil, "status": status})
}
