package server

// approval_quick.go — approval快捷operation：Feishu/企微pushhereof免loginonekeyapprove/rejectchainconnect。
//
// safefullsetcount（forlightwhite boxauditof教训，thisherefromsetcountperiodthenreceive紧）：
//   - tokenuse HMAC(servicedevice jwtKey, "approval:{pendingID}:{expires}") sendgenerate，
//     notintroduceenternewkey；leakface=singleitemapprovalofsinglesecondarydecideset权，10 minuteexpired。
//   - singlesecondaryuseuse：usepassedoftokenenterinsideexist黑namesingle（processgeneratelifecycleinside）；heavystartclearcanconnectreceive
//     （token 10 minute短when效，heavystartafteroldchainconnectself然expired）。
//   - pending statusfrontsetcheck：alreadydecisionof pending anytokenallreturn 409 page。
//   - decisiononlycan allow/deny twotype，chainconnectbyserviceendspell，usernotcanconstructbuildintimestate。
//
// body验：handmachineFeishupointchainconnect → browsedeviceopen → showresultpage（success绿page/failed红page）。
// compare「skiplogin→findapprovalpage→findbutton」少threestep。

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/Autumn-27/artex/intercept"
)

const approvalQuickTTL = 10 * time.Minute

var (
	quickMu      sync.Mutex
	quickUsed    = map[string]time.Time{} // alreadyusetoken → useusewhentime（useat懒clean）
	quickUsedMax = 4096
)

// approvalQuickToken is pending generateonesecondaryabilityapprovaltoken（expiresUnix isexpired Unix second）。
func (s *Server) approvalQuickToken(pendingID int64, expiresUnix int64) string {
	mac := hmac.New(sha256.New, s.jwtKey)
	fmt.Fprintf(mac, "approval:%d:%d", pendingID, expiresUnix)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// approvalQuickVerify checktokenandvalidperiod；passpassedi.e.recordenteralreadyuse（singlesecondarysemantic）。
func (s *Server) approvalQuickVerify(pendingID int64, expiresUnix int64, token string) bool {
	if time.Now().Unix() > expiresUnix {
		return false
	}
	if !hmac.Equal([]byte(s.approvalQuickToken(pendingID, expiresUnix)), []byte(token)) {
		return false
	}
	key := fmt.Sprintf("%d:%d:%s", pendingID, expiresUnix, token)
	quickMu.Lock()
	defer quickMu.Unlock()
	if _, used := quickUsed[key]; used {
		return false
	}
	// 懒clean：exceedlimitwhenlosedropexpireditem（by签sendwhentimeapproximate——use map sizetriggeri.e.can）
	if len(quickUsed) >= quickUsedMax {
		quickUsed = map[string]time.Time{}
	}
	quickUsed[key] = time.Now()
	return true
}

// serveApprovalQuick GET /approval-quick?pid=..&exp=..&d=allow|deny&t=..
// return极简 HTML resultpage（handmachinebrowsedevicestraightopen）。
func (s *Server) serveApprovalQuick(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pid, err1 := strconv.ParseInt(q.Get("pid"), 10, 64)
	exp, err2 := strconv.ParseInt(q.Get("exp"), 10, 64)
	decision := q.Get("d")
	token := q.Get("t")
	if err1 != nil || err2 != nil || (decision != "allow" && decision != "deny") || token == "" {
		s.approvalQuickPage(w, 400, "chainconnectinvalid", "parameterlackloseorinvalid format")
		return
	}
	if !s.approvalQuickVerify(pid, exp, token) {
		s.approvalQuickPage(w, 401, "chainconnectalreadyinvalid", "tokenexpiredoralreadybyuseuse；pleasetoplatform「approvalandaudit」pageprocess")
		return
	}
	if err := s.m.interceptor.Decide(pid, decision == "allow", nil); err != nil {
		// usuallyseescenario：sameonechainconnectbypointpassedtwosecondary（firstsecondarysuccess，secondsecondarygotothishere）。
		if errors.Is(err, intercept.ErrAlreadyDecided) {
			s.approvalQuickPage(w, 409, "processedpassed", "thisapprovalthisfrontalreadyhavedecideset（thischainconnectonesecondaryability）。such asneedchangejudgepleasetoplatform「approvalandaudit」page。")
			return
		}
		s.approvalQuickPage(w, 409, "processfailed", err.Error())
		return
	}
	label := "alreadyapprove"
	if decision == "deny" {
		label = "alreadyreject"
	}
	w.Header().Set("Cache-Control", "no-store")
	s.approvalQuickPage(w, 200, label, fmt.Sprintf("approval #%d processcomplete，taskwillcontinueexecution。", pid))
}

// approvalQuickPage renderresultpage（insideconnectstyle，noexternaldependency）。
func (s *Server) approvalQuickPage(w http.ResponseWriter, code int, title, detail string) {
	ok := code == 200
	bg, fg := "#0b3d2b", "#00ff88"
	if !ok {
		bg, fg = "#431216", "#ff7a90"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	fmt.Fprintf(w, `<!doctype html><html lang="zh"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>approval - %s</title></head>
<body style="margin:0;font-family:system-ui;background:%s;color:%s;display:flex;align-items:center;justify-content:center;min-height:100vh">
<div style="text-align:center;padding:32px">
<div style="font-size:56px;margin-bottom:12px">%s</div>
<div style="font-size:24px;font-weight:700">%s</div>
<div style="opacity:.75;margin-top:8px;font-size:14px">%s</div>
</div></body></html>`, title, bg, fg, map[bool]string{true: "✅", false: "⚠️"}[ok], title, detail)
}

// notifyPublicBaseURL readpushbackchainbase址（settings notify_public_base_url）。
func (s *Server) notifyPublicBaseURL() string {
	if s.m == nil || s.m.pg == nil {
		return ""
	}
	v, ok, err := s.m.pg.GetSetting(settingNotifyPublicBaseURL)
	if err != nil || !ok {
		return ""
	}
	return trimTrailingSlash(v)
}
