package server

// tunnel_notify.go — publicnetenterportchangewhenmainmovepushFeishu。
//
// 背景：temporarytunneleachsecondaryprocessheavystartallsessionswitchdomain，userinhandmachineaboverootthisunknownwayselfselfthisusewhichcount
// chainconnect。thisherestartonecount轻volume守候协journey：each 30 secondcomparefor data/entry-url.txt andabovesecondaryalreadypassknow
// ofvalue，one旦changethen：
//  1. falllibrary settings.tunnel.last_notified_entry（heavystartnotrepeatpush）；
//  2. if tunnel.auto_sync openstart，sync settings.notify_public_base_url；
//  3. useFeishushoulduse（andapprovalcardsameonesetcredential）to NotifyUserIDs sendoneitemtextthismessage。
//
// failedonlyrecordlog：passknowfailurecannotaffecttunnelthisbody。

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	settingTunnelLastNotified = "tunnel.last_notified_entry"
	tunnelWatchInterval       = 30 * time.Second
)

// sendFeishuText toFeishushoulduseconfigurationofreceivepersonsendoneitempuretextthismessage。
func (s *Server) sendFeishuText(text string) error {
	cfg := s.loadFeishuAppConfig()
	if !cfg.Enabled || cfg.AppID == "" || len(cfg.NotifyUserIDs) == 0 {
		return fmt.Errorf("Feishushouldusenotenableornotconfigurationreceiveperson")
	}
	feishuApp.mu.Lock()
	feishuApp.cfg = cfg
	feishuApp.mu.Unlock()

	tok, err := feishuApp.tenantToken()
	if err != nil {
		return fmt.Errorf("get tenant token failed: %w", err)
	}
	content, _ := json.Marshal(map[string]string{"text": text})
	var firstErr error
	for _, uid := range cfg.NotifyUserIDs {
		body := fmt.Sprintf(`{"receive_id":"open_id","receive_id":%q,"msg_type":"text","content":%q}`,
			uid, string(content))
		resp, err := httpPostWithAuth("https://open.feishu.cn/open-apis/im/v1/messages?receive_id_type=open_id", tok, body)
		if err != nil {
			firstErr = err
			log.Printf("[tunnel] Feishupushfailed %s: %v resp=%s", uid, err, clipStr(string(resp), 200))
			continue
		}
		var out struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
		}
		_ = json.Unmarshal(resp, &out)
		if out.Code != 0 {
			firstErr = fmt.Errorf("code=%d %s", out.Code, out.Msg)
			log.Printf("[tunnel] Feishupush %s: code=%d %s", uid, out.Code, out.Msg)
		}
	}
	return firstErr
}

// tunnelEntryMessage spellpushtext案（carry隐body token ofcompleteenterport）。
func (s *Server) tunnelEntryMessage(entry string) string {
	parts := []string{"🔗 MIXC-X publicnetenterportalreadyupdate", entry}
	if s.tunnelAutoSync() {
		parts = append(parts, "✅ pushbackconnectaddressalreadysync（Feishuapproval/detailschainconnectcandirectpoint）")
	} else {
		parts = append(parts, "⚠️ automaticsyncalreadyclose，pleaseto「settings → publicnetenterport」manualsyncbackconnectaddress")
	}
	parts = append(parts, "oldchainconnectalreadyinvalid，pleaseupdatereceive藏夹。")
	return strings.Join(parts, "\n")
}

// checkTunnelChange compareforandprocessonesecondarychange；returniselsehappen了passknow。
func (s *Server) checkTunnelChange() bool {
	entry := s.readTunnelEntry()
	if entry == "" {
		return false
	}
	last := ""
	if v, ok, _ := s.m.pg.GetSetting(settingTunnelLastNotified); ok {
		last = strings.TrimSpace(v)
	}
	if entry == last {
		return false
	}
	// firstfalllibraryagainpush：repeatpushcompare漏pushmore烦person
	_ = s.m.pg.SetSetting(settingTunnelLastNotified, entry)
	if s.tunnelAutoSync() {
		if share := s.tunnelShareBase(); share != "" {
			if err := s.m.pg.SetSetting(settingNotifyPublicBaseURL, share); err != nil {
				log.Printf("[tunnel] syncbackconnectaddressfailed: %v", err)
			}
		}
	}
	if err := s.sendFeishuText(s.tunnelEntryMessage(entry)); err != nil {
		log.Printf("[tunnel] enterportchangenotpushsuccess（%s）: %v", entry, err)
		return false
	}
	log.Printf("[tunnel] enterportalreadychangeandpushFeishu: %s", entry)
	return true
}

// startTunnelWatcher usually驻守候（30s oneround）。
func (s *Server) startTunnelWatcher(ctx context.Context) {
	// startwhenfirstrunonesecondary，avoid"platformheavystartafterwholesegmentwhentimeunknownwaynewchainconnect"
	if s.checkTunnelChange() {
		log.Printf("[tunnel] startinspecttesttoenterportchange，alreadypush")
	}
	t := time.NewTicker(tunnelWatchInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.checkTunnelChange()
		}
	}
}

// tunnelTestNotify manualtriggeronesecondarypush（settingspage「sendtoFeishu」buttonuse）。
func (s *Server) tunnelTestNotify(w http.ResponseWriter, r *http.Request) {
	entry := s.readTunnelEntry()
	if entry == "" {
		writeErr(w, 409, "stillnotunnelchainconnect")
		return
	}
	if err := s.sendFeishuText(s.tunnelEntryMessage(entry)); err != nil {
		writeErr(w, 502, "pushfailed: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "entry": entry})
}

var _ = http.StatusOK
