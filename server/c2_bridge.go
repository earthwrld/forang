package server

// c2_bridge.go — C2 ↔ FORANG coresystem桥connect：
//   1) AI analysis C2 commandoutput → automaticidentifysafefullissue → submitvulnerabilityinplatform（findings）
//   2) AI planningwhencheckinquireknowledge base（kb_search）→ injectionpassed往experience → avoidrepeatreconnaissance

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

// ---- 1) AI discoveryanalysisdevice ----

// c2FindingPrompt AI analysiscommandoutputmentiongetsafefulldiscovery。
const c2FindingPrompt = `youissafefullanalysis师。analysisbybelowpenetration testingcommandoutput，identifyvaluegetrecordofsafefulldiscovery。

rulethen：
1. onlyoutput JSON countgroup，each元素isoneitemsafefulldiscovery：
[{"title":"discoverytitle","severity":"critical|high|medium|low","class":"vulnerabilitycategory","description":"description","evidence":"closekeyevidence（commandoutputfragment）"}]
2. strictheavydegreedetermine：credentialleak/远journeycodeexecution/privilege escalationsuccess = critical；unauthorizedaccess/sensitiveinformation暴露 = high；configuration弱point = medium；informationleak = low
3. onlyreporthavepracticalevidenceofdiscovery（outputinhaveclarifycredential/path/configurationetc），notneedpushtest
4. mostmultiple 3 item
5. such asresultoutputinnosafefullissue，output []

onlyoutput JSON，notneedcode围bar。`

// C2Finding AI mentiongetofdiscovery。
type C2Finding struct {
	Title       string `json:"title"`
	Severity    string `json:"severity"`
	Class       string `json:"class"`
	Description string `json:"description"`
	Evidence    string `json:"evidence"`
}

// c2AnalyzeAndReport AI analysisoutput → discovery → submitvulnerabilityinplatform。
func (s *Server) c2AnalyzeAndReport(ctx context.Context, sessionID, hostname, cmd, output string) {
	if strings.TrimSpace(output) == "" {
		return
	}
	// LLM analysis
	profileID := s.reviewerProfileID()
	if profileID == 0 {
		if p, err := s.m.pg.ActiveProfile(); err == nil && p != nil {
			profileID = p.ID
		}
	}
	prov, _, ok := s.providerForProfile(profileID)
	if !ok {
		return
	}
	llmCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	prompt := fmt.Sprintf("host: %s\ncommand: %s\noutput:\n%s\n\npleaseanalysisandmentiongetsafefulldiscovery：", hostname, cmd, truncateStr(output, 3000))
	raw, err := streamCollectText(llmCtx, prov, c2FindingPrompt, prompt)
	if err != nil {
		return
	}
	// 剥code围bar
	raw = strings.TrimSpace(raw)
	if i := strings.Index(raw, "["); i >= 0 {
		if j := strings.LastIndex(raw, "]"); j > i {
			raw = raw[i : j+1]
		}
	}
	var findings []C2Finding
	if err := json.Unmarshal([]byte(raw), &findings); err != nil || len(findings) == 0 {
		return
	}
	// submittovulnerabilityinplatform（findings table）
	for _, f := range findings {
		if f.Title == "" {
			continue
		}
		if f.Severity == "" {
			f.Severity = "low"
		}
		if f.Class == "" {
			f.Class = "C2discovery"
		}
		_, _ = s.m.PG().Exec(`INSERT INTO findings (task_id, vulnclass, name, severity, summary, evidence)
			VALUES (0, $1, $2, $3, $4, $5)`,
			f.Class, f.Title, f.Severity,
			truncateStr(fmt.Sprintf("C2 session %s (%s)：%s\n\ncommand：%s\nevidence：%s",
				sessionID[:12], hostname, f.Description, cmd, truncateStr(f.Evidence, 500)), 2000),
			truncateStr(f.Evidence, 2000))
		s.c2Audit(sessionID, hostname, "auto_finding", fmt.Sprintf("[%s] %s", f.Severity, f.Title))
	}
}

// ---- 2) knowledge baseconnectmove ----

// c2AIPlanWithKB increasestrongversion AI planning：injectionknowledge baseexperience。
func (s *Server) c2AIPlanWithKB(sessionID, instruction string) (string, error) {
	// getimageabovebelowtext
	graphCtx := s.c2GraphContext(sessionID)

	// checkknowledge base（carrybufferexist，5 minute TTL）
	kbCtx := s.c2KBSearchCached(instruction)

	profileID := s.reviewerProfileID()
	if profileID == 0 {
		if p, err := s.m.pg.ActiveProfile(); err == nil && p != nil {
			profileID = p.ID
		}
	}
	prov, _, ok := s.providerForProfile(profileID)
	if !ok {
		return "", fmt.Errorf("LLM notcanuse")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// planningbufferexist（sameclassinstruction 2 minuteinsiderepeatuse）
	cacheKey := fmt.Sprintf("%s|%s", sessionID, instruction)
	planCacheMu.RLock()
	if entry, ok := planCache[cacheKey]; ok && time.Now().Before(entry.expires) {
		planCacheMu.RUnlock()
		return entry.plan, nil
	}
	planCacheMu.RUnlock()

	// Sanitize instruction to prevent prompt injection: limit length and escape problematic sequences
	sanitizedInstruction := sanitizePromptInput(instruction, 500)
	
	userPrompt := fmt.Sprintf(`currentimageabovebelowtext：
%s

%s

userinstruction：%s

pleaseplanningneedexecutionofcommand（referenceknowledge baseexperience，avoidrepeatalreadyhavenodeofreconnaissance）：`, graphCtx, kbCtx, sanitizedInstruction)
	result, err := streamCollectText(ctx, prov, c2AISystemPrompt, userPrompt)
	if err == nil {
		planCacheMu.Lock()
		planCache[cacheKey] = planCacheEntry{plan: result, expires: time.Now().Add(planCacheTTL)}
		planCacheMu.Unlock()
	}
	return result, err
}

// ---- 3) Webshell passwordencryption ----

// ---- Webshell passwordencryption（v2，2026-11-04 selfaudit 1950/1935 heavyconstruct）----
// oldimplement：repeating-key XOR + FNV-1a 冒充 MD5 sendgeneratekey（commentyet声称 AES-GCM），
// keyby PG DSN sendgenerate、DSN lacklosewhenbackexithardencoding "forang-default-key"——confirmability、no盐、
// secrettextcan离thread穷举。appearchangeis AES-256-GCM：key = firstsecondaryuseusewhen crypto/rand generateof 32 byte，
// base64 exist settings(webshell_secret)，eachdeployonlyone。
//
// secrettextformat："aes:" + base64(nonce[12] || ciphertext||tag)。
// readcompatible：old "enc:"（XOR secrettext）andmore早brighttextas iscanread（decrypt sidebyfrontsuffixdividesend），
// belowonesecondarysavei.e.upgradelevelis AES。

var (
	wsAesKeyOnce sync.Once
	wsAesKeyVal  []byte
	wsAesKeyErr  error
)

// wsAesKey get（orfirstsecondarygenerate）thisdeployof webshell encryptionkey。
func (s *Server) wsAesKey() ([]byte, error) {
	wsAesKeyOnce.Do(func() {
		if v, ok, _ := s.m.PG().GetSetting("webshell_secret"); ok {
			if raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(v)); err == nil && len(raw) == 32 {
				wsAesKeyVal = raw
				return
			}
		}
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			wsAesKeyErr = fmt.Errorf("generate webshell keyfailed: %w", err)
			return
		}
		if err := s.m.PG().SetSetting("webshell_secret", base64.StdEncoding.EncodeToString(raw)); err != nil {
			wsAesKeyErr = fmt.Errorf("persistenttransform webshell keyfailed: %w", err)
			return
		}
		wsAesKeyVal = raw
	})
	return wsAesKeyVal, wsAesKeyErr
}

// wsEncryptPassword AES-256-GCM encryption webshell password。
func (s *Server) wsEncryptPassword(plain string) string {
	if plain == "" {
		return ""
	}
	key, err := s.wsAesKey()
	if err != nil {
		log.Printf("[webshell] encryptionfailed（existbrighttextreject）: %v", err)
		return "" // encryptionfailed宁canlosepasswordalsonotfallbrighttext
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return ""
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		return ""
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return ""
	}
	return "aes:" + base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), nil))
}

// wsDecryptPassword decryption：aes:（v2 GCM）/ enc:（v1 XOR，readcompatible）/ nofrontsuffix（远古brighttext）。
func (s *Server) wsDecryptPassword(enc string) string {
	if enc == "" {
		return ""
	}
	if !strings.HasPrefix(enc, "aes:") && !strings.HasPrefix(enc, "enc:") {
		return enc // compatibleoldbrighttext
	}
	if strings.HasPrefix(enc, "aes:") {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, "aes:"))
		if err != nil {
			return ""
		}
		key, kerr := s.wsAesKey()
		if kerr != nil {
			return ""
		}
		blk, err := aes.NewCipher(key)
		if err != nil {
			return ""
		}
		gcm, err := cipher.NewGCM(blk)
		if err != nil {
			return ""
		}
		if len(raw) < gcm.NonceSize() {
			return ""
		}
		plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
		if err != nil {
			return "" // keynot符/secrettext损坏
		}
		return string(plain)
	}
	// v1 XOR readcompatible（onlydecryption，notagainproduceoutputnew enc: secrettext）
	hexStr := strings.TrimPrefix(enc, "enc:")
	b := make([]byte, len(hexStr)/2)
	for i := 0; i < len(hexStr); i += 2 {
		fmt.Sscanf(hexStr[i:i+2], "%02x", &b[i/2])
	}
	key := wsLegacyKey(s)
	out := make([]byte, len(b))
	for i := range b {
		out[i] = b[i] ^ key[i%len(key)]
	}
	return string(out)
}

// wsLegacyKey old XOR key（onlyuseatdecryptionhistory enc: secrettext，notagainuseatencryption）。
func wsLegacyKey(s *Server) []byte {
	dsn := ""
	if cfg, ok, _ := s.m.PG().GetSetting("database_dsn"); ok {
		dsn = cfg
	}
	if dsn == "" {
		dsn = "forang-default-key"
	}
	sum := md5Sum(dsn)
	return []byte(sum[:16])
}

func md5Sum(s string) string {
	h := fmt.Sprintf("%x", simpleHash(s))
	for len(h) < 32 {
		h += h
	}
	return h[:32]
}

func simpleHash(s string) uint64 {
	var h uint64 = 14695981039346656037
	for _, c := range s {
		h ^= uint64(c)
		h *= 1099511628211
	}
	return h
}
