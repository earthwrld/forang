package server

// feishu_app.go — Feishuselfbuildshoulduse（longconnectionmode）：approvalcardbuttonstraightanswer。
//
// and webhook machinedeviceperson（feishuChannel）ofareado not：
//   - webhook：onlycan往群heresendonlyreadmessage，receivenottointeractivecallback
//   - selfbuildshoulduse + longconnection（WebSocket outputstation）：intranetservicedevicemainmoveconnectFeishureceive
//     cardbuttoncallback，no need topublicnetaddress —— thisis"Feishuheredirectpointbuttonapproval"ofclosekey
//
// process：approvalevent → toconfigurationofusersendinteractivetypecard（approve/rejectbutton）→
// userclick → callbackentercome → check → interceptor.Decide → cardupdateisprocessed。
// configurationexist settings key feishu_app（JSON：app_id/app_secret/notify_user_ids）。

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/intercept"
)

type feishuAppConfig struct {
	AppID         string   `json:"app_id"`
	AppSecret     string   `json:"app_secret"`
	NotifyUserIDs []string `json:"notify_user_ids"` // receiveapprovalcardofuser open_id columntable
	Enabled       bool     `json:"enabled"`
}

func (s *Server) loadFeishuAppConfig() feishuAppConfig {
	var cfg feishuAppConfig
	if s.m != nil && s.m.pg != nil {
		if v, ok, _ := s.m.pg.GetSetting("feishu_app"); ok && v != "" {
			_ = json.Unmarshal([]byte(v), &cfg)
		}
	}
	return cfg
}

// feishuAppClient processlevelsingleexample：longconnectionheavyconnect、token bufferexist。
type feishuAppClient struct {
	mu       sync.Mutex
	cfg      feishuAppConfig
	token    string
	tokenExp time.Time
}

var feishuApp = &feishuAppClient{}

// tenantToken carrybufferexistof tenant_access_token。
func (c *feishuAppClient) tenantToken() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.tokenExp.Add(-2*time.Minute)) {
		return c.token, nil
	}
	body := fmt.Sprintf(`{"app_id":%q,"app_secret":%q}`, c.cfg.AppID, c.cfg.AppSecret)
	resp, err := httpPostJSON("https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal", body)
	if err != nil {
		return "", err
	}
	var out struct {
		Code              int    `json:"code"`
		Msg               string `json:"msg"`
		TenantAccessToken string `json:"tenant_access_token"`
		Expire            int    `json:"expire"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return "", err
	}
	if out.Code != 0 || out.TenantAccessToken == "" {
		return "", fmt.Errorf("Feishu token getfailed code=%d msg=%s", out.Code, out.Msg)
	}
	c.token = out.TenantAccessToken
	c.tokenExp = time.Now().Add(time.Duration(out.Expire) * time.Second)
	return c.token, nil
}

// sendApprovalCard toconfigurationusersendinteractivetypeapprovalcard。
// callbackrouteby /api/feishu-card backread pendingID + decision（see serveFeishuCardCallback）。
func (s *Server) sendApprovalCard(pendingID int64, taskID, agentName, toolName, reason string) {
	cfg := s.loadFeishuAppConfig()
	if !cfg.Enabled || cfg.AppID == "" || len(cfg.NotifyUserIDs) == 0 {
		return
	}
	feishuApp.mu.Lock()
	feishuApp.cfg = cfg
	feishuApp.mu.Unlock()

	tok, err := feishuApp.tenantToken()
	if err != nil {
		log.Printf("[feishu-app] token: %v", err)
		return
	}
	summary := fmt.Sprintf("task %s / %s call %s by拦：%.300s", taskID, agentName, toolName, reason)
	card := map[string]any{
		"config": map[string]any{"wide_screen_mode": true},
		"header": map[string]any{
			"title":    map[string]any{"tag": "plain_text", "content": "⏸ operationwaitapproval"},
			"template": "orange",
		},
		"elements": []any{
			map[string]any{"tag": "div", "text": map[string]any{"tag": "lark_md", "content": summary}},
			map[string]any{"tag": "hr"},
			map[string]any{
				"tag": "action",
				"actions": []any{
					map[string]any{
						"tag": "button", "type": "primary",
						"text":    map[string]any{"tag": "plain_text", "content": "✅ approve"},
						"value":   map[string]any{"pid": pendingID, "d": "allow"},
						"confirm": map[string]any{"title": map[string]any{"tag": "plain_text", "content": "confirmapprovethisoperation？"}},
					},
					map[string]any{
						"tag": "button", "type": "danger",
						"text":    map[string]any{"tag": "plain_text", "content": "❌ reject"},
						"value":   map[string]any{"pid": pendingID, "d": "deny"},
						"confirm": map[string]any{"title": map[string]any{"tag": "plain_text", "content": "confirmrejectthisoperation？"}},
					},
				},
			},
		},
	}
	cardJSON, _ := json.Marshal(card)
	for _, uid := range cfg.NotifyUserIDs {
		// Feishu im/v1/messages of content mustis「JSON characterstring」andnoninsideembedforimage：
		// %q convertmeaningischaracterstring（9499 Invalid parameter type ofrootbecause），%s sessionembedbecomeforimage。
		body := fmt.Sprintf(`{"receive_id":"open_id","receive_id":%q,"msg_type":"interactive","content":%q}`,
			uid, string(cardJSON))
		resp, err := httpPostWithAuth("https://open.feishu.cn/open-apis/im/v1/messages?receive_id_type=open_id", tok, body)
		if err != nil {
			// toFeishureturnbodyalsohitoutputcome（truncate），elsethenonlyhave HTTP statuscodenofromarrangecheck
			log.Printf("[feishu-app] sendcardto %s failed: %v resp=%s", uid, err, clipStr(string(resp), 200))
			continue
		}
		var out struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		_ = json.Unmarshal(resp, &out)
		if out.Code != 0 {
			log.Printf("[feishu-app] sendcard %s: code=%d %s", uid, out.Code, out.Msg)
		}
	}
}

// serveFeishuCardCallback cardbuttoncallback（longconnectioncustomerenddividesendentercome，see feishu_ws.go）。
// check value → Decide → returnupdateafterofcard（buttonchangeresulttextthis）。
func (s *Server) handleFeishuCardAction(value map[string]any) string {
	pidF, _ := value["pid"].(float64)
	d, _ := value["d"].(string)
	pid := int64(pidF)
	if pid <= 0 || (d != "allow" && d != "deny") {
		return "⚠️ invalidofoperation"
	}
	if err := s.m.interceptor.Decide(pid, d == "allow", nil); err != nil {
		if err == intercept.ErrAlreadyDecided {
			return "thisapprovalprocessedpassed（cancanmultiplepersonsamewhenpoint了button）"
		}
		return "processfailed: " + err.Error()
	}
	label := "✅ alreadyapprove，taskcontinueexecution"
	if d == "deny" {
		label = "❌ alreadyreject"
	}
	return fmt.Sprintf("%s（approval #%d）", label, pid)
}

// httpPostJSON / httpPostWithAuth smalltool（Feishu API 专use，15s timeout）。
func httpPostJSON(u, body string) ([]byte, error) {
	return feishuHTTPDo("POST", u, "", body)
}

func httpPostWithAuth(u, token, body string) ([]byte, error) {
	return feishuHTTPDo("POST", u, token, body)
}

var feishuHTTPClient = &http.Client{Timeout: 15 * time.Second}

func feishuHTTPDo(method, u, token, body string) ([]byte, error) {
	req, err := http.NewRequest(method, u, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := feishuHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return b, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return b, err
}

// clipStr truncatecharacterstringuseatlog。
func clipStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
