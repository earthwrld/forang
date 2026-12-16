package server

// consent.go — authorization承诺（portselfsentinel consent.ts，MIT）：attackabilitysafefulltoolofmergerulekeep痕。
// semantic：loginsuccess≠canuse；current承诺text案（containversionnumber）of哈希mustalreadybythisaccountconfirmpassed，
// elsethenloginreturn 403 consent_required，frontendshowtext案andrequire勾select → POST /api/auth/consent
// record {user, hash, at} → retrylogin。changetext案（upgrade shape version）afterallaccountneedheavynewconfirm。
// 哈希samewhencoveragein英text？sentinelisdoublelanguagetext案allcalculatepasspassed；FORANG singlelanguagetext案，哈希direct sha256(text)。

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"
)

// ConsentShape text案version：changetext案mustupgradethiscountnumber，elsethenoldconfirmrecordstillviewisvalid。
const consentShape = 1

const consentTextZh = `FORANG isattackabilitysafefulltestplatform。我承诺：onlyfor我already获get书faceauthorizationoftargetuseusethisplatformenterrowpenetration testingandvulnerabilityverify；notexploitthisplatformforanynotthroughauthorizationofsystemreal施enter侵、scan、portcause破solveorotherattackrowis；我alreadyknow晓《networksafefullway》secondtensevenitem、《刑way》secondhundredeighttenfiveitem、secondhundredeighttensixitem、secondhundredeighttensevenitemoftwoofeach othercloseruleset，because违ruleuseusebuildbecomeofonecutafterresultby我thisperson承担。`

func consentHash() string {
	h := sha256.Sum256([]byte(string(rune('0'+consentShape)) + "|" + consentTextZh))
	return hex.EncodeToString(h[:])
}

func (s *Server) consentRecordKey() string { return "consent.accepted." + consentHash() }

// consentAcceptedFor: settings record "consent.accepted.<hash>" = "<user>|<RFC3339>"。
// same哈希byarbitraryaccountconfirmafteri.e.forthismachinevalid（sentinelsemantic：承诺bindthisplatformdeploy；switchtext案heavyconfirm）。
// singleuserplatform（FORANG）thissamplemost简；recordherestillwritebrightis谁in何whenconfirmof。
func (s *Server) consentAccepted() (user, at string, ok bool) {
	if s.m.pg == nil {
		return "", "", false
	}
	v, found, _ := s.m.pg.GetSetting(s.consentRecordKey())
	if !found || v == "" {
		return "", "", false
	}
	parts := split2(v, "|")
	return parts[0], parts[1], true
}

func split2(s, sep string) [2]string {
	var out [2]string
	for i := 0; i < len(s); i++ {
		if string(s[i]) == sep {
			out[0], out[1] = s[:i], s[i+1:]
			return out
		}
	}
	out[0] = s
	return out
}

// GET /api/auth/consent — frontendloginpagepullgettext案andconfirmstatus（免鉴权）。
func (s *Server) authConsentGet(w http.ResponseWriter, r *http.Request) {
	user, at, ok := s.consentAccepted()
	writeJSON(w, 200, map[string]any{
		"shape":       consentShape,
		"hash":        consentHash(),
		"text":        consentTextZh,
		"accepted":    ok,
		"accepted_by": user,
		"accepted_at": at,
	})
}

// POST /api/auth/consent — recordconfirm（notneedneed JWT：loginfrontofmovedo；canhittothismachinei.e.viewis
// deployonethisperson/receive信intranet，andsentinelonecause——承诺ofpricevalueinkeep痕，notinintercept）。
func (s *Server) authConsentPost(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Acknowledged bool `json:"acknowledged"`
	}
	if err := decode(r, &body); err != nil || !body.Acknowledged {
		writeErr(w, 400, "needneed acknowledged=true")
		return
	}
	user := "FORANG"
	if s.m.pg == nil {
		writeErr(w, 503, "datasourcetemporarywhennotcanuse")
		return
	}
	rec := user + "|" + time.Now().Format(time.RFC3339)
	if err := s.m.pg.SetSetting(s.consentRecordKey(), rec); err != nil {
		writeErr(w, 500, "save failed: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// consentEnforced loginfrontof闸door（authLogin call）。
func (s *Server) consentEnforced() bool {
	_, _, ok := s.consentAccepted()
	return !ok
}
