package server

// proxy_subscription.go — outputportproxy订阅chainconnect（port思routeselffullchainsentinel subscription.ts）：
// 订阅 URL pullget（multipleis base64 nodecolumntable）→ parseoutput socks5/http/https canuseproxy →
// 健康check → roundswitchsettingstofullscopeoutputportproxy。ss/vmess etcneedthisgroundconvertswitchofprotocoltemporarynotstraightuse，skippassed。
// configurationexist settings key global_proxy_subscription；notsettingsi.e.wholegroupfeaturesilent。

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"io"
	"log"
)

const (
	settingProxySubscription = "global_proxy_subscription"
	proxySubCheckTimeout     = 10 * time.Second
	proxySubInterval         = 10 * time.Minute
)

func (s *Server) proxySubGet(w http.ResponseWriter, r *http.Request) {
	v, _, _ := s.m.PG().GetSetting(settingProxySubscription)
	writeJSON(w, 200, map[string]any{"url": v})
}

func (s *Server) proxySubSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	v := strings.TrimSpace(body.URL)
	if v != "" {
		if _, err := url.Parse(v); err != nil {
			writeErr(w, 400, "订阅addressinvalid: "+err.Error())
			return
		}
	}
	if err := s.m.PG().SetSetting(settingProxySubscription, v); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	// immediatelyattemptrefreshonesecondary（异step，not阻塞configurationsave）
	go s.refreshProxySubscription()
	writeJSON(w, 200, map[string]any{"ok": true, "url": v})
}

// GET /api/settings/proxy-subscription/check?url=... — manualtriggerparseandreturncanusenode（debuguse）。
func (s *Server) proxySubCheck(w http.ResponseWriter, r *http.Request) {
	u := r.URL.Query().Get("url")
	if u == "" {
		if v, _, _ := s.m.PG().GetSetting(settingProxySubscription); v != "" {
			u = v
		}
	}
	if u == "" {
		writeErr(w, 400, "notsettings订阅address")
		return
	}
	proxies, err := fetchProxySubscription(u)
	if err != nil {
		// 1952：errororiginaltext（dial tcp 172.25.x.x:port: connection refused/i/o timeout
		// 差异）constructbecomeintranetportprobepredict言machine。API onlybackcategoryinformation，originaltextenterserviceendlog。
		msg := err.Error()
		if isNetworkDialError(err) {
			log.Printf("[proxy-sub] check pullgetfailed(%s): %v", u, err)
			msg = "unable toaccess订阅address（connection failedortimeout）"
		}
		writeJSON(w, 200, map[string]any{"error": msg})
		return
	}
	// andsend健康check（allnode，mostmultiple 20 countavoid刷爆）
	type checked struct {
		Proxy string `json:"proxy"`
		OK    bool   `json:"ok"`
		MS    int64  `json:"ms"`
	}
	var wg sync.WaitGroup
	results := make([]checked, len(proxies))
	for i, px := range proxies {
		wg.Add(1)
		go func(i int, px string) {
			defer wg.Done()
			ok, ms := proxyHealthCheck(px)
			results[i] = checked{Proxy: px, OK: ok, MS: ms}
		}(i, px)
	}
	wg.Wait()
	sort.Slice(results, func(a, b int) bool { return results[a].MS < results[b].MS })
	writeJSON(w, 200, map[string]any{"nodes": results})
}

var (
	proxySubMu       sync.Mutex
	proxySubFetching bool
)

// refreshProxySubscription pullget订阅 → parsenode → 健康check → tomost快of健康node
// writeenterfullscopeoutputportproxy。byafterplatformroundinquireandmanualtriggertotalsameuseuse。
func (s *Server) refreshProxySubscription() {
	u, ok, _ := s.m.PG().GetSetting(settingProxySubscription)
	if !ok || strings.TrimSpace(u) == "" {
		return
	}
	proxySubMu.Lock()
	if proxySubFetching {
		proxySubMu.Unlock()
		return
	}
	proxySubFetching = true
	proxySubMu.Unlock()

	proxies, err := fetchProxySubscription(u)
	if err != nil {
		log.Printf("[proxy-sub] pullget订阅failed: %v", err)
		proxySubMu.Lock()
		proxySubFetching = false
		proxySubMu.Unlock()
		return
	}
	if len(proxies) == 0 {
		log.Printf("[proxy-sub] 订阅nocanuse socks5/http node")
		proxySubMu.Lock()
		proxySubFetching = false
		proxySubMu.Unlock()
		return
	}
	// smoothsequence健康check（front 8 count），selectfirstcount健康node
	picked := ""
	for i, px := range proxies {
		if i >= 8 {
			break
		}
		if ok, _ := proxyHealthCheck(px); ok {
			picked = px
			break
		}
	}
	proxySubMu.Lock()
	proxySubFetching = false
	proxySubMu.Unlock()
	if picked == "" {
		log.Printf("[proxy-sub] 订阅nodeequalnot健康，maintaincurrentoutputportnotchange")
		return
	}
	if err := s.m.SetGlobalProxy(picked); err != nil {
		log.Printf("[proxy-sub] writeenterfullscopeproxyfailed: %v", err)
		return
	}
	log.Printf("[proxy-sub] fullscopeoutputportproxyalreadyupdate: %s", picked)
}

// StartProxySubscriptionLoop 订阅roundinquire：each 10 minuterefreshonesecondary（幂etc，processinsideoneportion）。
func (s *Server) StartProxySubscriptionLoop() {
	go func() {
		t := time.NewTicker(proxySubInterval)
		defer t.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-t.C:
				s.refreshProxySubscription()
			}
		}
	}()
}

// isNetworkDialError judgmenterroriselse携carrynetworklayer细节（dial/connectionclass）——thisclassoriginaltextnotagainbackshow。
func isNetworkDialError(err error) bool {
	if err == nil {
		return false
	}
	if ue, ok := err.(interface{ Unwrap() error }); ok && ue.Unwrap() != nil {
		return true // url.Error packageinstalloftransmiterror
	}
	s := err.Error()
	return strings.Contains(s, "dial") || strings.Contains(s, "connect") ||
		strings.Contains(s, "timeout") || strings.Contains(s, "refused") ||
		strings.Contains(s, "lookup ") || strings.Contains(s, "no such host")
}

// fetchProxySubscription pullget订阅chainconnectandparseoutput socks5/http/https proxycolumntable。
// compatibletwotypeformat：puretextthisnodecolumntable and base64 encodingnodecolumntable。
func fetchProxySubscription(subURL string) ([]string, error) {
	client := &http.Client{Timeout: proxySubCheckTimeout}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, subURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "FORANG/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(body))
	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		return nil, fmt.Errorf("订阅return JSON（cancanis clash configuration），temporaryonlysupport base64/brighttextnodecolumntable")
	}
	// firstby base64 attemptsolvecode（machine场订阅usuallyseeshapestate）
	if !strings.Contains(text, "://") {
		if dec, err := base64.StdEncoding.DecodeString(text); err == nil && strings.Contains(string(dec), "://") {
			text = strings.TrimSpace(string(dec))
		} else if dec, err := base64.URLEncoding.DecodeString(text); err == nil && strings.Contains(string(dec), "://") {
			text = strings.TrimSpace(string(dec))
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "socks5://") || strings.HasPrefix(lower, "socks://") {
			line = "socks5://" + strings.TrimPrefix(strings.TrimPrefix(line, "socks5://"), "socks://")
		} else if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
			// keep
		} else {
			continue // ss://、vmess://、trojan:// etcneedthisgroundconvertswitchofprotocoltemporarynotsupport
		}
		if !seen[line] {
			seen[line] = true
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("订阅inno socks5/http proxynode")
	}
	return out, nil
}

// proxyHealthCheck passpassedproxyaccessonesecondary HTTP endpoint，judgmentproxyiselsecanuse。
func proxyHealthCheck(proxyURL string) (bool, int64) {
	start := time.Now()
	pu, err := url.Parse(proxyURL)
	if err != nil {
		return false, 0
	}
	client := &http.Client{
		Timeout: proxySubCheckTimeout,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(pu),
		},
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://www.baidu.com/", nil)
	if err != nil {
		return false, 0
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, 0
	}
	resp.Body.Close()
	return true, time.Since(start).Milliseconds()
}
