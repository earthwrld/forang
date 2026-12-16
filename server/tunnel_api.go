package server

// tunnel_api.go — publicnetenterport（Cloudflare temporarytunnel）ofview / heavybuild / backchainsync。
//
// 背景：platformofpushbackchain（Feishuapproval、taskdetails）mustis**publicnetcanreach**address；andtemporary
// tunneldomaineachsecondaryprocessheavystartallsessionchange。offrontbackconnectaddresswrite死intranet IP，handmachinepointopeninevitablefailed，
// approvalthen卡inplatformhere。thisheretothreeitem事receiveporttoonecountinterface：
//  1. readcurrenttunnelchainconnect（data/entry-url.txt，by scripts/tunnel-run.sh writeenter）；
//  2. onekeyheavybuildtunnelandetcnewchainconnectthen绪（systemctl restart mixcx-tunnel）；
//  3. to「carry隐body token ofpublicnetbase址」syncto settings.notify_public_base_url，
//     pushchainconnectshapesuch as https://host/<token>/approval-quick?... —— gate recognizethiscountfrontsuffix，
//     automatictype cookie again 302 totargetpath，handmachinepointonesecondarythenpass。

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	settingTunnelAutoSync = "tunnel.auto_sync" // tunnelswitchdomainafteriselseautomaticsyncbackconnectaddress
	tunnelUnitName        = "mixcx-tunnel"
	tunnelRebuildTimeout  = 75 * time.Second
)

func (s *Server) tunnelEntryFile() string {
	dir := ""
	if s.m != nil {
		dir = s.m.dir
	}
	return filepath.Join(dir, "entry-url.txt")
}

// readTunnelEntry readcurrententerportchainconnect（shapesuch as https://xxx.trycloudflare.com/<token>）。
func (s *Server) readTunnelEntry() string {
	b, err := os.ReadFile(s.tunnelEntryFile())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// splitTunnelEntry splitbecome base（scheme://host）and token path。
func splitTunnelEntry(entry string) (base, tokenPath string) {
	entry = strings.TrimRight(strings.TrimSpace(entry), "/")
	if entry == "" {
		return "", ""
	}
	rest := entry
	if i := strings.Index(rest, "://"); i >= 0 {
		j := strings.IndexByte(rest[i+3:], '/')
		if j < 0 {
			return rest, ""
		}
		base = rest[:i+3+j]
		return base, strings.Trim(rest[i+3+j:], "/")
	}
	return rest, ""
}

func (s *Server) tunnelAutoSync() bool {
	if s.m == nil || s.m.pg == nil {
		return true
	}
	v, ok, _ := s.m.pg.GetSetting(settingTunnelAutoSync)
	if !ok {
		return true // defaultopenstart：backconnectaddressfollownotabovetunneletcatpushinvalid
	}
	return v == "true" || v == "1"
}

// tunnelShareBase iswriteenterpushbackchainofbase址：https://host/<token>
// letspellconnectoutputofanypathallselfcarry gate deepchainfrontsuffix。
func (s *Server) tunnelShareBase() string {
	base, tok := splitTunnelEntry(s.readTunnelEntry())
	if base == "" {
		return ""
	}
	if tok == "" {
		return base
	}
	return base + "/" + tok
}

func (s *Server) tunnelUnitActive() bool {
	c, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(c, "systemctl", "is-active", tunnelUnitName).Output()
	if err != nil {
		return strings.TrimSpace(string(out)) == "active"
	}
	return strings.TrimSpace(string(out)) == "active"
}

// registerTunnelRoutes registerpublicnetenterporteach othercloseinterface。
func (s *Server) registerTunnelRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tunnel", s.tunnelGet)
	mux.HandleFunc("POST /api/tunnel/refresh", s.tunnelRefresh)
	mux.HandleFunc("POST /api/tunnel/sync", s.tunnelSync)
	mux.HandleFunc("POST /api/tunnel/notify", s.tunnelTestNotify) // manualtocurrententerportpushonesecondaryFeishu
}

func (s *Server) tunnelPayload() map[string]any {
	entry := s.readTunnelEntry()
	base, tokenPath := splitTunnelEntry(entry)
	notifyBase := s.notifyPublicBaseURL()
	share := base
	if tokenPath != "" {
		share = base + "/" + tokenPath
	}
	return map[string]any{
		"entry":       entry, // completeenterport（contain token）
		"host":        strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://"),
		"token":       tokenPath,  // 隐body token
		"share_base":  share,      // canwriteenterbackconnectaddressofbase址（contain token）
		"notify_base": notifyBase, // currentpushbackconnectaddress
		"auto_sync":   s.tunnelAutoSync(),
		"in_sync":     notifyBase != "" && share != "" && strings.TrimRight(notifyBase, "/") == share,
		"unit_active": s.tunnelUnitActive(),
		"entry_file":  s.tunnelEntryFile(),
		"checked_at":  time.Now().Format(time.RFC3339),
	}
}

func (s *Server) tunnelGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.tunnelPayload())
}

// tunnelSync tocurrenttunnelbase址writeenterbackconnectaddress。
func (s *Server) tunnelSync(w http.ResponseWriter, r *http.Request) {
	share := s.tunnelShareBase()
	if share == "" {
		writeErr(w, 409, "stillnotunnelchainconnect（entry-url.txt isempty），pleasefirstheavybuildtunnel")
		return
	}
	if err := s.m.pg.SetSetting(settingNotifyPublicBaseURL, share); err != nil {
		writeErr(w, 500, "writeenterbackconnectaddressfailed: "+err.Error())
		return
	}
	out := s.tunnelPayload()
	out["ok"] = true
	writeJSON(w, 200, out)
}

// tunnelRefresh heavybuildtunnelandetcwaitnewchainconnect（mostmultiple 75s），randomafterbyopenclosesyncbackconnectaddress。
func (s *Server) tunnelRefresh(w http.ResponseWriter, r *http.Request) {
	old := s.readTunnelEntry()

	c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(c, "systemctl", "restart", tunnelUnitName).CombinedOutput(); err != nil {
		writeErr(w, 500, "heavystarttunnelservicefailed: "+strings.TrimSpace(string(out))+" "+err.Error())
		return
	}

	// etcnewchainconnectappear（domainchange = processtrueofheavybuild了）
	deadline := time.Now().Add(tunnelRebuildTimeout)
	var entry string
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		cur := s.readTunnelEntry()
		if cur != "" && cur != old {
			entry = cur
			break
		}
	}
	if entry == "" {
		writeErr(w, 504, "tunnelalreadyheavystart，but 75 secondinsidenogettonewchainconnect；pleaseview journalctl -u mixcx-tunnel")
		return
	}

	synced := false
	if s.tunnelAutoSync() {
		if err := s.m.pg.SetSetting(settingNotifyPublicBaseURL, s.tunnelShareBase()); err == nil {
			synced = true
		}
	}
	out := s.tunnelPayload()
	out["ok"] = true
	out["synced"] = synced
	fmt.Printf("[tunnel] newenterport %s（backconnectaddress%s）\n", entry, map[bool]string{true: "alreadysync", false: "notsync"}[synced])
	writeJSON(w, 200, out)
}
