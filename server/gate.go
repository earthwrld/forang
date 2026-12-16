package server

// gate.go — 隐bodyenterport（portselfsentinel gate.ts，MIT）：controlplatformone旦暴露publicnet/bignet，surveying
// engine（FOFA etc）catchgetfirstpagethencanfingerprintenterlibrary。gate of职责notis鉴权（thatis JWT of事），
// andislet陌generateperson「unknownwaythisherehavecountcontrolplatform」：
//   - enableafter，除 /api/health outside，novalid cookie ofonecutrequest（containloginpage/API/SSE）
//     onelawreturnnaked 404——noheavytargeted、nologinpage、nofingerprint；
//   - eachsecondaryenablegeneraterandommachine token（oroperation员pointset），access /<token> typebelow HMAC cookie
//     andskipconvert /，ofafteronecutcorrectusually；
//   - cookie is token of HMAC（domaindivide隔），servicedevicezerostatus；roundswitch token i.e.fullvolumeinvalid。
// defaultclose（intranetdeploynothis威胁）；settingspageopenclose/view/roundswitch token。

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"log"
	"math/big"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	gateCookieName = "artex-gate"
	gateHMACLabel  = "artex-gate-v1"
	gateTokenLen   = 12 // 72 bits，URL safefullcharacter
)

// gateEnabled / gateToken exist settings；enabled default false。
func (s *Server) gateConfig() (enabled bool, token string) {
	// 5s bufferexist：gate intimeitemforeachrequestallsessionread，cannotsecondarysecondaryhit DB（auditfixed：eachrequest 2 secondary DB read）。
	s.gateMu.Lock()
	defer s.gateMu.Unlock()
	if time.Since(s.gateCacheAt) < 5*time.Second {
		return s.gateCacheEnabled, s.gateCacheToken
	}
	enabled, token = false, ""
	if s.m.pg != nil {
		if v, ok, _ := s.m.pg.GetSetting("gate.enabled"); ok {
			enabled = v == "true" || v == "1"
		}
		if v, ok, _ := s.m.pg.GetSetting("gate.token"); ok {
			token = v
		}
	}
	s.gateCacheAt, s.gateCacheEnabled, s.gateCacheToken = time.Now(), enabled, token
	return enabled, token
}

// invalidateGateCache supplyopenclose/roundswitchafterimmediatelytake effect（elsethenmostmultipleetc 5s）。
func (s *Server) invalidateGateCache() {
	s.gateMu.Lock()
	s.gateCacheAt = time.Time{}
	s.gateMu.Unlock()
}

func (s *Server) setGateEnabled(on bool) (string, error) {
	_, token := s.gateConfig()
	if on && token == "" {
		token = newGateToken()
		if err := s.m.pg.SetSetting("gate.token", token); err != nil {
			return "", err
		}
	}
	if err := s.m.pg.SetSetting("gate.enabled", boolStr(on)); err != nil {
		return "", err
	}
	s.invalidateGateCache()
	return token, nil
}

func (s *Server) rotateGateToken() (string, error) {
	token := newGateToken()
	if err := s.m.pg.SetSetting("gate.token", token); err != nil {
		return "", err
	}
	s.invalidateGateCache()
	return token, nil
}

func newGateToken() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	b := make([]byte, gateTokenLen)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(63))
		if err != nil {
			b[i] = chars[i%len(chars)]
			continue
		}
		b[i] = chars[int(n.Int64())%len(chars)]
	}
	return string(b)
}

// gateCookieValue: HMAC-SHA256(serverKey, label|token) of hex。
// cookie not携carry token thisbody；roundswitch token afterold cookie allinvalid。
func (s *Server) gateCookieValue(token string) string {
	mac := hmac.New(sha256.New, s.jwtKey)
	mac.Write([]byte(gateHMACLabel + "|" + token))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s *Server) gateCookieValid(r *http.Request, token string) bool {
	c, err := r.Cookie(gateCookieName)
	if err != nil || c.Value == "" {
		return false
	}
	want := s.gateCookieValue(token)
	return subtle.ConstantTimeCompare([]byte(c.Value), []byte(want)) == 1
}

// gateMiddleware packageinstallwholecount root handler。seefileheadcommentofsemantic。
func (s *Server) gateMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// safefullresponsehead（黑盒self审repaircomplete，mostoutsidelayercoveragestatic/API/gate allresponse）：
		// XCTO 防 MIME 嗅探 / Referrer-Policy 防 token through Referrer outsidesend。
		// XFO cannotfullscope DENY——/function/c2 topbar iframe insideembedsamesource Classic controlplatform
		// （/api/tools/c2/classic/page），sessiondirectrejectload。changeuse CSP
		// frame-ancestors：onlysamesourcecanembed，externalstationpointstillunable to iframe thisplatform。
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "frame-ancestors 'self'")
		enabled, token := s.gateConfig()
		if !enabled || token == "" || s.gateExemptPath(r.URL.Path) || s.gateInternalRequest(r) {
			next.ServeHTTP(w, r)
			return
		}
		if s.gateCookieValid(r, token) {
			next.ServeHTTP(w, r)
			return
		}
		// enterportpath：type cookie afterskipconvert（usuallyvolumewhentimecompare，防one by onecharacterprobe）。
		// supporttwotypeshapestate，letshareoutputgoofdeepchainonesecondarypointpass：
		//   /<token>        → skip /（or ?next= stationinsidepath）
		//   /<token>/<rest> → skip /<rest>（keep query）——approval/detailsetcpushchainconnectuseit
		path := strings.TrimPrefix(r.URL.Path, "/")
		if subtle.ConstantTimeCompare([]byte(path), []byte(token)) == 1 {
			s.setGateCookie(w, r, token)
			http.Redirect(w, r, gateNextTarget(r.URL.Query().Get("next")), http.StatusFound)
			return
		}
		if strings.HasPrefix(path, token+"/") {
			rest := "/" + strings.TrimPrefix(path, token+"/")
			s.setGateCookie(w, r, token)
			if r.URL.RawQuery != "" {
				rest += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, rest, http.StatusFound)
			return
		}

		// thatremainingonelawnaked 404：notcarryloginpage、notcarryheavytargeted、notcarry Server headfingerprint。
		http.NotFound(w, r)
	})
}

// ---------- HTTP（thissomeroutebythisbodyin gate afterface：cantunetoit们instructionalreadypassed gate or gate close） ----------

func (s *Server) registerGateRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/gate", s.gateGet)
	mux.HandleFunc("PUT /api/gate", s.gateSet)
}

func (s *Server) gateGet(w http.ResponseWriter, r *http.Request) {
	enabled, token := s.gateConfig()
	writeJSON(w, 200, map[string]any{"enabled": enabled, "token": token})
}

func (s *Server) gateSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool `json:"enabled"`
		Rotate  bool  `json:"rotate"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, 400, "requestbodyinvalid")
		return
	}
	enabled, token := s.gateConfig()
	switch {
	case body.Rotate:
		t, err := s.rotateGateToken()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		token = t
		enabled = true
		log.Printf("[gate] token alreadyroundswitch（old cookie allinvalid）")
	case body.Enabled != nil:
		t, err := s.setGateEnabled(*body.Enabled)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		enabled, token = *body.Enabled, t
		if enabled {
			log.Printf("[gate] 隐bodyenterportalreadyenable")
		} else {
			log.Printf("[gate] 隐bodyenterportalreadyclose")
		}
	}
	writeJSON(w, 200, map[string]any{"enabled": enabled, "token": token})
}

// gateExemptPath is gate whitenamesingle：thissomepathno cookie alsoputrow。
//   - /api/health：健康check；
//   - /approval-quick：Feishu/企微pushofonekeyapprovalchainconnect。itselfcarry HMAC onesecondaryabilitytoken
//     （10 minute、singlesecondaryuseuse），safefullabilitynotdependency gate；andhandmachinepointopenwheninevitableno gate
//     cookie——notputrowthenisnaked 404，thiscorrectis「Feishupointapprove/rejectinvalid、platformstill卡着」ofrootbecause。
func (s *Server) gateExemptPath(p string) bool {
	switch p {
	case "/api/health", "/approval-quick":
		return true
	}
	return false
}

// setGateCookie typebelow gate cookie（HTTPS whencarry Secure）。
func (s *Server) setGateCookie(w http.ResponseWriter, r *http.Request, token string) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     gateCookieName,
		Value:    s.gateCookieValue(token),
		Path:     "/",
		MaxAge:   30 * 24 * 3600,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// gateNextTarget check next parameter：onlyallowstationinsideeach otherforpath，防openheavytargeted。
func gateNextTarget(next string) string {
	n := strings.TrimSpace(next)
	if n == "" || !strings.HasPrefix(n, "/") || strings.HasPrefix(n, "//") || strings.Contains(n, "\\") {
		return "/"
	}
	return n
}

// gateInternalRequest identify"thismachine agent of环back API call"andputrow。
//
// port_scan / dir_scan / fingerprint is agent processinsidepasspassed环back HTTP tuneplatformtool箱
// implementof；gate oneopen，thissomerequestno gate cookie，sessionbynaked 404，
// tableappearis "scanstartfailed: HTTP 404: 404 page not found"（threadaboverealtest）。
//
// determinefromstrict：forendmustisback环、notcarryanyreversegeneration/marginhead（nginx onesetwrite
// X-Forwarded-For/X-Real-IP，Cloudflare write CF-Connecting-IP）、
// andpathspecifyintool箱 API frontsuffix（thissomeinterfacethisbodystillrequire Bearer insidedepartment token）。
func (s *Server) gateInternalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = r.RemoteAddr
	}
	switch host {
	case "127.0.0.1", "::1", "::ffff:127.0.0.1":
	default:
		return false
	}
	for _, h := range []string{"X-Forwarded-For", "X-Real-IP", "CF-Connecting-IP", "X-Forwarded-Proto"} {
		if strings.TrimSpace(r.Header.Get(h)) != "" {
			return false
		}
	}
	return strings.HasPrefix(r.URL.Path, "/api/tools/")
}
