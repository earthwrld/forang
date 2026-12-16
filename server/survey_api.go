package server

// survey_api.go — assetsurveyingconfiguration/verify/flow水 HTTP API（configurationdoorcontrolsemanticlight抄sentinel：
// saveafterimmediatelyverify；onlyhave「alreadyenable+alreadyallocate key+verifypasspassed」ofplatform，agent toolcheckinquirejustputrow）。

import (
	"net/http"

	"github.com/Autumn-27/artex/survey"
)

func (s *Server) registerSurveyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/survey/config", s.surveyGetConfig)
	mux.HandleFunc("PUT /api/survey/config", s.surveySetConfig)
	mux.HandleFunc("POST /api/survey/test", s.surveyTest)
	mux.HandleFunc("GET /api/survey/log", s.surveyLog)
}

func (s *Server) surveyGetConfig(w http.ResponseWriter, r *http.Request) {
	views := map[string]any{}
	for _, p := range survey.Platforms {
		views[string(p)] = s.surveySvc.ConfigView(p)
	}
	writeJSON(w, 200, views)
}

// surveySetConfig saveafterautomaticverify（enabled andhave key when），verifyresultwriteback status。
func (s *Server) surveySetConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Platform string `json:"platform"`
		Enabled  bool   `json:"enabled"`
		Key      string `json:"key"`      // empty=maintainnotchange；"clear"=clear
		BaseURL  string `json:"base_url"` // empty=restoreofficialwayaddress
	}
	if err := decode(r, &body); err != nil || body.Platform == "" {
		writeErr(w, 400, "platform required（fofa/quake/hunter）")
		return
	}
	var p survey.Platform
	switch body.Platform {
	case "fofa":
		p = survey.Fofa
	case "quake":
		p = survey.Quake
	case "hunter":
		p = survey.Hunter
	default:
		writeErr(w, 400, "unknownplatform")
		return
	}
	if body.Key == "clear" {
		body.Key = "\x00" // semantic：setempty（SaveConfig for "" explainismaintain）
	}
	cfg, err := s.surveySvc.SaveConfig(p, body.Enabled, body.Key, body.BaseURL)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if cfg.Enabled && cfg.Key != "" {
		go func() { _, _, _ = s.surveySvc.Probe(r.Context(), p, "", "") }()
	}
	writeJSON(w, 200, s.surveySvc.ConfigView(p))
}

// surveyTest notfalllibraryofi.e.whenverify（key/baseURL cantemporarycoverage）。
func (s *Server) surveyTest(w http.ResponseWriter, r *http.Request) {
	var body struct{ Platform, Key, BaseURL string }
	if err := decode(r, &body); err != nil || body.Platform == "" {
		writeErr(w, 400, "platform required")
		return
	}
	var p survey.Platform
	switch body.Platform {
	case "fofa":
		p = survey.Fofa
	case "quake":
		p = survey.Quake
	case "hunter":
		p = survey.Hunter
	default:
		writeErr(w, 400, "unknownplatform")
		return
	}
	ok, quota, err := s.surveySvc.Probe(r.Context(), p, body.Key, body.BaseURL)
	writeJSON(w, 200, map[string]any{"ok": ok, "quota": quota, "error": errString(err)})
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (s *Server) surveyLog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"items": s.surveySvc.ListLog(r.URL.Query().Get("platform"), 100)})
}
