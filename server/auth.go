package server

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	jwtKeyFilename = "jwt.key"
	authPassKey    = "auth.password_hash"
	// authNotBeforeKey: changesecretwhenwriteenterof unix second。iat 早atitof token onelawreject——
	// JWT thisbodynostatus、changesecretthisnot吊销oldsession，thisismostsmallbecomethisofhavestatus吊销control。
	authNotBeforeKey = "auth.token_not_before"
	jwtTTL           = 7 * 24 * time.Hour
	keyChars         = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// belowlimitand setup pageoffrontendcheckonecause——checkonlyputinfrontendetcatnotput，directhit API thencan
	// bypass。limitis bcrypt ofhardlimit：exceedpassed 72 byte GenerateFromPassword sessionreturn
	// ErrPasswordTooLong，mentionfront挡drop好passedletuserreceivetoonesentencecontainmeaningnotbrightof「passwordencryptionfailed」。
	minPasswordRunes = 8
	maxPasswordBytes = 72
)

// errDataSourceUnavailable ispasswordeach otherclosereadoperationfailedwhensystemoneofreply。thissome handler absolutelycannot
// to"readnotto"whenbecome"nosettings"：authInit oncethereforeindatabaseerrorwhenputrow，letnotauthenticationrequestcoverage
// dropalreadyhaveofadminpassword。
const errDataSourceUnavailable = "datasourcetemporarywhennotcanuse，please稍afterretry"

// validatePassword returnemptystringtableshowpasspassed，elsethenreturncandirectshowtouserofintextreason。
func validatePassword(pw string) string {
	if utf8.RuneCountInString(pw) < minPasswordRunes {
		return fmt.Sprintf("passwordlength至少 %d bit", minPasswordRunes)
	}
	if len(pw) > maxPasswordBytes {
		return fmt.Sprintf("passwordlengthcannotexceedpassed %d byte", maxPasswordBytes)
	}
	return ""
}

// loadOrCreateJWTKey reads the 32-byte signing key from keyDir/jwt.key. keyDir is
// the project base dir (next to the executable), NOT the browsable workspace root
// (dataDir) — the signing key must never be listable/downloadable via the file
// manager. Legacy installs kept it at dataDir/jwt.key; if present there and not yet
// at the new location, it is migrated (key preserved, so sessions stay valid) and
// the old file removed so it disappears from the workspace. On first run a random
// key is generated and persisted.
func loadOrCreateJWTKey(keyDir, dataDir string) ([]byte, error) {
	path := filepath.Join(keyDir, jwtKeyFilename)
	// one-time migration out of the old in-workspace location.
	if legacy := filepath.Join(dataDir, jwtKeyFilename); legacy != path {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if data, rerr := os.ReadFile(legacy); rerr == nil {
				if werr := os.WriteFile(path, data, 0o600); werr == nil {
					_ = os.Remove(legacy)
					log.Printf("[auth] JWT key alreadyfrom %s 迁moveto %s（moveoutputcanbrowseworkarea）", legacy, path)
				}
			}
		}
	}
	if data, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(data))) >= 32 {
		return []byte(strings.TrimSpace(string(data))), nil
	}
	buf := make([]byte, 32)
	for i := range buf {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(keyChars))))
		if err != nil {
			return nil, fmt.Errorf("generate jwt key: %w", err)
		}
		buf[i] = keyChars[n.Int64()]
	}
	if err := os.WriteFile(path, buf, 0600); err != nil {
		return nil, fmt.Errorf("write jwt key: %w", err)
	}
	log.Printf("[auth] new JWT key alreadywriteenter %s", path)
	return buf, nil
}

// signJWT issues a 7-day HS256 token for user ARTEX.
func signJWT(key []byte) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "FORANG",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}).SignedString(key)
}

// verifyJWTToken parses and validates an HS256 token, returning the parsed
// token (claims included) on success.
func verifyJWTToken(tokenStr string, key []byte) (*jwt.Token, bool) {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return key, nil
	})
	return t, err == nil && t.Valid
}

// verifyJWT returns true when tokenStr is a valid, non-expired HS256 token.
func verifyJWT(tokenStr string, key []byte) bool {
	_, ok := verifyJWTToken(tokenStr, key)
	return ok
}

// extractToken reads the JWT from Authorization: Bearer header, forang_token
// cookie, or ?token= query param. The query fallback exists ONLY for SSE:
// native EventSource cannot send headers. It is restricted to GET requests on
// */stream and */event endpoints — letting a URL-embedded token authenticate
// arbitrary API calls means every access log, browser history entry and
// Referer header carrying the URL leaks full API access (selftestvulnerability #3).
func extractToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	if c, err := r.Cookie("forang_token"); err == nil && c.Value != "" {
		return c.Value
	}
	// 1958 wrap up：SSE notagainconnectreceive ?token=（long效 JWT enterlog/history）。EventSource oftwoitem
	// mergewaypassway：①samesource forang_token cookie；②onesecondaryability ?ticket=（sse-ticket，seeabove）。
	return ""
}

// ---- SSE onesecondaryability票according to（selftest 1958）----
// POST /api/auth/sse-ticket（need JWT）→ {ticket, expires_in}；GET <sse>?ticket=…
// 票according to 60 secondvalid、singlesecondaryuseuse，onlylimit /stream|/events 结tailof GET。

var (
	sseTicketMu    sync.Mutex
	sseTicketLive  = map[string]time.Time{}
	sseTicketTTL   = 60 * time.Second
	sseTicketSweep = 5 * time.Minute
)

func issueSSETicket() (string, int) {
	raw := make([]byte, 24)
	_, _ = rand.Read(raw)
	tk := base64.RawURLEncoding.EncodeToString(raw)
	now := time.Now()
	sseTicketMu.Lock()
	defer sseTicketMu.Unlock()
	// smoothhandcleanexpireditem（签send频率low，no need tostandalone协journey）
	if len(sseTicketLive) > 512 {
		for k, exp := range sseTicketLive {
			if now.After(exp) {
				delete(sseTicketLive, k)
			}
		}
	}
	sseTicketLive[tk] = now.Add(sseTicketTTL)
	return tk, int(sseTicketTTL / time.Second)
}

func consumeSSETicket(tk string) bool {
	sseTicketMu.Lock()
	defer sseTicketMu.Unlock()
	exp, ok := sseTicketLive[tk]
	if !ok {
		return false
	}
	delete(sseTicketLive, tk) // onesecondaryability
	return time.Now().Before(exp)
}

func isSSEPath(r *http.Request) bool {
	return r.Method == http.MethodGet &&
		(strings.HasSuffix(r.URL.Path, "/stream") || strings.HasSuffix(r.URL.Path, "/events"))
}

// sseTicketIssue POST /api/auth/sse-ticket — to EventSource switchonesecondaryability短票according to。
func (s *Server) sseTicketIssue(w http.ResponseWriter, r *http.Request) {
	tk, ttl := issueSSETicket()
	writeJSON(w, 200, map[string]any{"ticket": tk, "expires_in": ttl})
}

// requireAuth wraps h with JWT validation.
// /api/auth/* and /api/health are exempt.
func (s *Server) requireAuth(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		// payloadstraightchaindownload免鉴权：filenamethisbodyisonesecondaryability秘secret（generatejustknow）+ 10min TTL，
		// window.location.href unable to携carry Authorization head（browsedevicenavigationrequest）
		if strings.HasPrefix(p, "/api/auth/") || p == "/api/health" ||
			strings.HasPrefix(p, "/api/tools/c2/download/") ||
			strings.HasPrefix(p, "/api/tools/c2/classic/page") ||
			strings.HasPrefix(p, "/api/tools/c2/classic/static/") {
			// classic/stream not豁免：andplatformthatit SSE onecausego requireAuth of ?ticket= onesecondaryability票according to
			h.ServeHTTP(w, r)
			return
		}
		// SSE 票according to（selftest 1958 fixed）：EventSource unable tocarry Authorization head，originalsolutionto
		// long效 JWT spellenter ?token= enterlog/history。appearchange ?ticket= onesecondaryability 60s 票according to——leakface
		// from"long效fullpermission"缩to"60 secondsinglesecondary SSE"。carry Authorization ofgeneralpassrequestnotreceiveaffect。
		if tk := r.URL.Query().Get("ticket"); tk != "" && isSSEPath(r) {
			if consumeSSETicket(tk) {
				h.ServeHTTP(w, r)
				return
			}
			writeErr(w, 401, "ticket invalidoralreadyuseuse")
			return
		}
		tok := extractToken(r)
		if tok == "" {
			writeErr(w, 401, "unauthorized")
			return
		}
		t, ok := verifyJWTToken(tok, s.jwtKey)
		if !ok {
			writeErr(w, 401, "token invalidoralreadyexpired")
			return
		}
		if s.tokenRejected(t) {
			writeErr(w, 401, "token alreadyinvalid（passwordmodifysession吊销oldsession），pleaseheavynewlogin")
			return
		}
		h.ServeHTTP(w, r)
	})
}

// tokenRejected reports whether the token predates the latest password change
// (auth.token_not_before). The setting is cached briefly so the per-request
// auth path does not hit the DB on every /api call.
func (s *Server) tokenRejected(t *jwt.Token) bool {
	nb := s.tokenNotBefore()
	if nb == 0 {
		return false
	}
	if cl, ok := t.Claims.(jwt.MapClaims); ok {
		if v, ok := cl["iat"].(float64); ok {
			return int64(v) < nb
		}
	}
	return false
}

func (s *Server) tokenNotBefore() int64 {
	s.nbMu.Lock()
	defer s.nbMu.Unlock()
	if s.nbLoaded && time.Since(s.nbAt) < 60*time.Second {
		return s.nbVal
	}
	s.nbVal, s.nbLoaded, s.nbAt = 0, true, time.Now()
	if s.m.pg != nil {
		if v, ok, err := s.m.pg.GetSetting(authNotBeforeKey); err == nil && ok {
			var n int64
			if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
				s.nbVal = n
			}
		}
	}
	return s.nbVal
}

func (s *Server) invalidateNotBefore() {
	s.nbMu.Lock()
	s.nbLoaded = false
	s.nbMu.Unlock()
}

// GET /api/auth/status — reports whether the admin password has been initialised.
// readfailedmustback 503 andnotis initialized:false：frontendin initialized:false whensessiontouser
// sendto /setup gosettingspassword（login/page.tsx），todatabasefailurepackageinstallbecome 200 etcattouser往
// coveragealreadyhavepasswordofrouteabovepush。
func (s *Server) authStatus(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	hash, _, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	writeJSON(w, 200, map[string]any{"initialized": hash != ""})
}

// POST /api/auth/init — sets the password for the first time; rejected if already set.
func (s *Server) authInit(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	existing, _, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if existing != "" {
		writeErr(w, 403, "passwordalreadysettings")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil || req.Password == "" {
		writeErr(w, 400, "passwordcannotisempty")
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "passwordencryptionfailed")
		return
	}
	// use INSERT ... ON CONFLICT DO NOTHING andnotis upsert：abovefacethatsecondary GetSetting onlyis
	// fastfailedpath，truecorrect"onlyfirstsecondarycanset"of保prooffallinmainkeyconstraintabove。bcrypt needrunhow manyten毫second，
	// thisperiodtimedo notofrequestcompletefullcancanfirsttopasswordset好，andreadcheckthisbodyalsocancanbecausefailureandinvalid。
	inserted, err := pg.InsertSettingIfAbsent(authPassKey, string(hash))
	if err != nil {
		writeErr(w, 500, "save failed: "+err.Error())
		return
	}
	if !inserted {
		writeErr(w, 403, "passwordalreadysettings")
		return
	}
	tok, err := signJWT(s.jwtKey)
	if err != nil {
		writeErr(w, 500, "token generatefailed")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok})
}

// POST /api/auth/change-password — changes the admin password. Requires a valid
// token (this route is under /api/auth/* which requireAuth exempts, so the token
// is validated here) AND the current password.
func (s *Server) authChangePassword(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	if !verifyJWT(extractToken(r), s.jwtKey) {
		writeErr(w, 401, "unauthorized")
		return
	}
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, "requestinvalid format")
		return
	}
	if req.NewPassword == "" {
		writeErr(w, 400, "newpasswordcannotisempty")
		return
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, ok, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if !ok || hash == "" {
		writeErr(w, 403, "passwordnotinitialtransform，pleasefirstsettingspassword")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.OldPassword)); err != nil {
		writeErr(w, 401, "currentpassworderror")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "passwordencryptionfailed")
		return
	}
	if err := pg.SetSetting(authPassKey, string(newHash)); err != nil {
		writeErr(w, 500, "save failed: "+err.Error())
		return
	}
	// 吊销oldsession：not_before=now useallalready签send token（iat<now）invalid。writesettingsfailed
	// not阻塞changesecretthisbody（changesecretsuccessismaintarget），butsessionbackexitto「oldsessionstillvalid」ofoldrowis。
	if err := pg.SetSetting(authNotBeforeKey, fmt.Sprintf("%d", time.Now().Unix())); err != nil {
		log.Printf("[auth] write %s failed（oldsessionnotby吊销）: %v", authNotBeforeKey, err)
	}
	s.invalidateNotBefore()
	writeJSON(w, 200, map[string]any{"ok": true})
}

// POST /api/auth/login — validates username/password and returns a JWT.
// continuousfailedby IP|username limit速（see loginlimit.go），reachto阈valueafterrejectand告knowetcwaitwhenlong。
func (s *Server) authLogin(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, "requestinvalid format")
		return
	}
	ipKey, acctKey := loginKeys(r, req.Username)
	if ok, wait := s.logins.allow(ipKey, acctKey); !ok {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(wait.Seconds())+1))
		writeErr(w, 429, fmt.Sprintf("passworderrorsecondarycountpassedmultiple，already锁set，please %s afteragain试", humanWait(wait)))
		return
	}
	if req.Username != "FORANG" {
		writeErr(w, 401, "usernameorpassworderror")
		return
	}
	hash, ok, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if !ok || hash == "" {
		writeErr(w, 403, "passwordnotinitialtransform，pleasefirstsettingspassword")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		s.logins.record(ipKey, acctKey)
		writeErr(w, 401, fmt.Sprintf("usernameorpassworderror（thisroundstillcanattempt %d secondary）", s.logins.remaining(ipKey, acctKey)))
		return
	}
	if s.consentEnforced() {
		writeErr(w, 403, "consent_required")
		return
	}
	s.logins.reset(ipKey, acctKey)
	tok, err := signJWT(s.jwtKey)
	if err != nil {
		writeErr(w, 500, "token generatefailed")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok})
}

// humanWait toremainingetcwaitwhentimeformatbecomepersonword：secondlevel/minutelevel/hourlevel。
func humanWait(d time.Duration) string {
	secs := int(d.Seconds())
	if secs < 60 {
		if secs < 1 {
			secs = 1
		}
		return fmt.Sprintf("%d second", secs)
	}
	mins := (secs + 59) / 60
	if mins < 60 {
		return fmt.Sprintf("%d minute", mins)
	}
	hours := (mins + 59) / 60
	return fmt.Sprintf("%d hour", hours)
}
