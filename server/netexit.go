package server

// netexit.go — testnetworkoutputport（intranet/互connectnetdividethreadrouteby）：
//   netthreadstraightconnectintranettestenterportwhen，Linux routebytablealreadyletalltoolcanreachintranet（direct outputportzeroconfiguration）；
//   platformnotinintranetwhen，canallocate socks5/http proxyoutputport。eachoutputportcanbindnetsegmentrulethen——platformnative
//   tool（portscan/directoryscan/fingerprint/Webshell）by「target IP matchnetsegment → selectoutputport」sendpackage，
//   and agent Bash offullscopeproxy（HTTP_PROXY/ALL_PROXY）互repair。
//
//   GET  /api/network/exits        outputport+rulethenconfiguration
//   PUT  /api/network/exits        save（check CIDR/proxy URL）
//   POST /api/network/check        connectpassselfinspect：foroutputportthroughthatitselfpathprobeexampletarget

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"time"

	"golang.org/x/net/proxy"
)

// insecureTLSConf penetrationtargetusuallyseeself签certificateofwideallow TLS configuration。
func insecureTLSConf() *tls.Config {
	return &tls.Config{InsecureSkipVerify: true} //nolint:gosec
}

// NetExit onecountnetworkoutputport。Type: direct（thismachinestraightconnect，gosystemrouteby——netthreadconnectintranetporti.e.pass）/
// socks5 / http（proxyaddress，Addr shapesuch as socks5://10.0.0.1:1080 or http://user:pass@ip:port）。
type NetExit struct {
	Name string `json:"name"`
	Type string `json:"type"` // direct | socks5 | http
	Addr string `json:"addr"` // direct keepempty；proxy fillcomplete URL
	Note string `json:"note"`
	// ProbeHost/ProbePort thisoutputportofselfinspecttarget（standalonesave；empty = direct 探publicnet DNS，
	// proxyoutputport探platformoutputportsideofconnectpassability）。netthread插好afterfillintranetnetcloseverifyintranetthread。
	ProbeHost string `json:"probe_host,omitempty"`
	ProbePort int    `json:"probe_port,omitempty"`
}

// NetRoute netsegment → outputport。havesequencematch：hiti.e.use；allnotinusedefaultoutputport（DefaultExit）。
type NetRoute struct {
	CIDR     string `json:"cidr"`      // such as 192.168.0.0/16
	ExitName string `json:"exit_name"` // forshould NetExit.Name
}

// NetExitConfig configurationoverall（settings KV，key=network_exits）。
type NetExitConfig struct {
	Exits       []NetExit  `json:"exits"`
	Routes      []NetRoute `json:"routes"`
	DefaultExit string     `json:"default_exit"` // fallbackoutputportname（one般=互connectnetoutputport）
}

const netExitSettingKey = "network_exits"

func defaultNetExitConfig() NetExitConfig {
	return NetExitConfig{
		Exits: []NetExit{
			{Name: "互connectnet", Type: "direct", Note: "defaultoutputport：thismachinesystemroutebystraightconnect"},
			{Name: "intranettest", Type: "direct", Note: "netthreadconnectintranettestenterportafteri.e.pass；platformnotinintranetwhenchangeis socks5/http proxy"},
		},
		Routes: []NetRoute{
			{CIDR: "192.168.0.0/16", ExitName: "intranettest"},
			{CIDR: "10.0.0.0/8", ExitName: "intranettest"},
			{CIDR: "172.16.0.0/12", ExitName: "intranettest"},
		},
		DefaultExit: "互connectnet",
	}
}

// netExitConfig read（carry 5s bufferexist：scaneach host allneedcheck）。
func (s *Server) netExitConfig() NetExitConfig {
	s.netExitMu.Lock()
	defer s.netExitMu.Unlock()
	if time.Since(s.netExitCacheAt) < 5*time.Second {
		return s.netExitCache
	}
	cfg := defaultNetExitConfig()
	if raw, ok, _ := s.m.PG().GetSetting(netExitSettingKey); ok && raw != "" {
		var loaded NetExitConfig
		if json.Unmarshal([]byte(raw), &loaded) == nil && len(loaded.Exits) > 0 {
			cfg = loaded
		}
	}
	s.netExitCache, s.netExitCacheAt = cfg, time.Now()
	return cfg
}

func (s *Server) invalidateNetExitCache() {
	s.netExitMu.Lock()
	s.netExitCacheAt = time.Time{}
	s.netExitMu.Unlock()
}

// findExit bynamegetoutputport；findnottoreturn nil。
func (c NetExitConfig) findExit(name string) *NetExit {
	for i := range c.Exits {
		if c.Exits[i].Name == name {
			return &c.Exits[i]
		}
	}
	return nil
}

// validate checkconfiguration：CIDR mergeway、routebyoutputportexistin、proxy URL mergeway、defaultoutputportexistin。
func (c NetExitConfig) validate() error {
	seen := map[string]bool{}
	for _, e := range c.Exits {
		if e.Name == "" {
			return fmt.Errorf("outputportnamecannotisempty")
		}
		if seen[e.Name] {
			return fmt.Errorf("outputportnamerepeat：%s", e.Name)
		}
		seen[e.Name] = true
		switch e.Type {
		case "direct":
		case "socks5", "http", "https":
			u, err := url.Parse(e.Addr)
			if err != nil || u.Host == "" {
				return fmt.Errorf("outputport %s ofproxyaddressnotmergeway：%q", e.Name, e.Addr)
			}
		default:
			return fmt.Errorf("outputport %s typemustis direct/socks5/http", e.Name)
		}
	}
	for _, r := range c.Routes {
		if _, _, err := net.ParseCIDR(r.CIDR); err != nil {
			return fmt.Errorf("netsegmentnotmergeway：%s", r.CIDR)
		}
		if !seen[r.ExitName] {
			return fmt.Errorf("netsegment %s point toofoutputport %q not existin", r.CIDR, r.ExitName)
		}
	}
	if c.DefaultExit != "" && !seen[c.DefaultExit] {
		return fmt.Errorf("defaultoutputport %q not existin", c.DefaultExit)
	}
	return nil
}

// MatchExit bytarget host（IP ordomain）selectoutputport。domainnotmatchnetsegment → defaultoutputport。
func (s *Server) MatchExit(host string) *NetExit {
	cfg := s.netExitConfig()
	if ip := net.ParseIP(host); ip != nil {
		for _, r := range cfg.Routes {
			if _, net4, err := net.ParseCIDR(r.CIDR); err == nil && net4.Contains(ip) {
				if e := cfg.findExit(r.ExitName); e != nil {
					return e
				}
			}
		}
	}
	if e := cfg.findExit(cfg.DefaultExit); e != nil {
		return e
	}
	return &NetExit{Name: "direct", Type: "direct"}
}

// ExitHTTPClient byoutputportconstructbuild HTTP customerend（direct=systemroutebystraightconnect；socks5/http=throughproxy）。
// callwayselfrow叠add Timeout/InsecureSkipVerify。
func ExitHTTPClient(e *NetExit, timeout time.Duration, insecureTLS bool) *http.Client {
	tr := &http.Transport{}
	if insecureTLS {
		tr.TLSClientConfig = insecureTLSConf()
	}
	switch e.Type {
	case "socks5", "http", "https":
		if u, err := url.Parse(e.Addr); err == nil && u.Host != "" {
			tr.Proxy = http.ProxyURL(u)
		}
	}
	return &http.Client{Timeout: timeout, Transport: tr}
}

// ExitDialContext byoutputportreturn TCP 拨numberfunctioncount（portscanuse）。
// direct → systemrouteby（netthreadintranetporti.e.pass）；socks5 → SOCKS5 拨number；http proxynotsupport
// arbitrary TCP 拨number（only CONNECT），returnclarifyerrorletscanlayerpromptchange socks5。
func ExitDialContext(ctx context.Context, e *NetExit, timeout time.Duration) (func(ctx context.Context, network, addr string) (net.Conn, error), error) {
	if e == nil || e.Type == "direct" {
		d := &net.Dialer{Timeout: timeout}
		return d.DialContext, nil
	}
	if e.Type == "socks5" {
		u, err := url.Parse(e.Addr)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("socks5 outputportaddressnotmergeway")
		}
		var auth *proxy.Auth
		if u.User != nil {
			pw, _ := u.User.Password()
			auth = &proxy.Auth{User: u.User.Username(), Password: pw}
		}
		d, err := proxy.SOCKS5("tcp", u.Host, auth, &net.Dialer{Timeout: timeout})
		if err != nil {
			return nil, err
		}
		if cd, ok := d.(proxy.ContextDialer); ok {
			return cd.DialContext, nil
		}
		return func(ctx context.Context, network, addr string) (net.Conn, error) {
			return d.Dial(network, addr)
		}, nil
	}
	return nil, fmt.Errorf("outputport %s is http proxy：notsupportportscanofarbitrary TCP 拨number，pleaseisthisnetsegmentallocate socks5 outputportor direct", e.Name)
}

// exitProxyFor target URL shouldgoofoutputportproxyaddress（direct outputportreturnemptystring=straightconnect）。
// supply webshell API / agent injectioncallbacksystemoneuseuse。
func (s *Server) exitProxyFor(targetURL string) string {
	host := targetURL
	if u, err := url.Parse(targetURL); err == nil && u.Host != "" {
		host = u.Hostname()
	}
	if e := s.MatchExit(host); e != nil && (e.Type == "socks5" || e.Type == "http" || e.Type == "https") {
		return e.Addr
	}
	return ""
}

// ---- API ----

func (s *Server) netExitsGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"data": s.netExitConfig()})
}

func (s *Server) netExitsSet(w http.ResponseWriter, r *http.Request) {
	var cfg NetExitConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if err := cfg.validate(); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	raw, _ := json.Marshal(cfg)
	if _, err := s.m.PG().Exec(`INSERT INTO settings (key, value) VALUES ($1,$2)
		ON CONFLICT (key) DO UPDATE SET value=$2`, netExitSettingKey, string(raw)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	s.invalidateNetExitCache()
	writeJSON(w, 200, map[string]any{"data": cfg})
}

// netExitCheck connectpassselfinspect：POST {exit_name, probe_host, probe_port}
//
//	direct → thismachinestraightconnect TCP probe；socks5/http → throughproxy TCP（socks5）or HTTP GET（http）。
func (s *Server) netExitCheck(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ExitName  string `json:"exit_name"`
		ProbeHost string `json:"probe_host"`
		ProbePort int    `json:"probe_port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, 400, "bad json")
		return
	}
	cfg := s.netExitConfig()
	e := cfg.findExit(b.ExitName)
	if e == nil {
		writeErr(w, 404, "outputportnot existin")
		return
	}
	if b.ProbeHost == "" {
		b.ProbeHost = e.ProbeHost // outputportsaveofstandaloneselfinspecttargetexcellentfirst
		b.ProbePort = e.ProbePort
	}
	if b.ProbeHost == "" {
		b.ProbeHost = "223.5.5.5" // fallback：publicnet DNS TCP
		if b.ProbePort == 0 {
			b.ProbePort = 53
		}
	}
	if b.ProbePort == 0 {
		b.ProbePort = 80
	}
	addr := net.JoinHostPort(b.ProbeHost, fmt.Sprint(b.ProbePort))
	start := time.Now()

	if e.Type == "http" || e.Type == "https" {
		// HTTP proxy：throughproxy GET http://probe（80 port）verifychainroute
		client := ExitHTTPClient(e, 8*time.Second, true)
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, "http://"+addr+"/", nil)
		resp, err := client.Do(req)
		if err != nil {
			writeJSON(w, 200, map[string]any{"data": map[string]any{"ok": false, "error": "throughproxyprobefailed: " + err.Error(), "ms": time.Since(start).Milliseconds()}})
			return
		}
		resp.Body.Close()
		writeJSON(w, 200, map[string]any{"data": map[string]any{"ok": true, "detail": fmt.Sprintf("throughproxyconnectpass %s（HTTP %d）", addr, resp.StatusCode), "ms": time.Since(start).Milliseconds()}})
		return
	}

	dial, err := ExitDialContext(r.Context(), e, 5*time.Second)
	if err != nil {
		writeJSON(w, 200, map[string]any{"data": map[string]any{"ok": false, "error": err.Error()}})
		return
	}
	conn, err := dial(r.Context(), "tcp", addr)
	if err != nil {
		writeJSON(w, 200, map[string]any{"data": map[string]any{"ok": false, "error": "probe " + addr + " failed: " + err.Error(), "ms": time.Since(start).Milliseconds()}})
		return
	}
	conn.Close()
	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"ok": true, "detail": fmt.Sprintf("outputport %s（%s）connectpass %s，耗when %dms", e.Name, e.Type, addr, time.Since(start).Milliseconds()),
		"ms": time.Since(start).Milliseconds(),
	}})
}

// sortedExitNames supply UI belowpull。
func (c NetExitConfig) sortedExitNames() []string {
	names := make([]string, 0, len(c.Exits))
	for _, e := range c.Exits {
		names = append(names, e.Name)
	}
	sort.Strings(names)
	return names
}
