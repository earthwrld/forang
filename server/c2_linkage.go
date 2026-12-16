package server

// c2_linkage.go — C2 ↔ passknow/fingerprint/POC/AI taskconnectmove：
//   1) C2 new beacon abovethread → DingTalk/Feishureal-timepush
//   2) fingerprintingtool（agent cantune，enterlibrary assets）
//   3) fingerprint → POC automaticmatch → automaticcreate AI penetrationtask
//   4) assetdiscovery → automatictrigger POC scan

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	neturl "net/url"
	"strings"
	"sync"
	"time"
)

// ═══════════════════════════════════════════════════════════════
// 1) C2 newabovethread → passknowpush
// ═══════════════════════════════════════════════════════════════

var (
	c2NotifiedSessions sync.Map // alreadypushpassedof session_id
)

// c2CheckNewSessions inspecttestnewabovethread beacon → pushpassknow。
// in load() sessioncolumntablerefreshwhencall。
func (s *Server) c2CheckNewSessions(clients []any) {
	for _, c := range clients {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		id, _ := m["id"].(string)
		if id == "" {
			continue
		}
		// alreadypushpassed？skippassed
		if _, loaded := c2NotifiedSessions.LoadOrStore(id, true); loaded {
			continue
		}
		hostname, _ := m["hostname"].(string)
		ip, _ := m["internalIp"].(string)
		os, _ := m["osType"].(string)
		arch, _ := m["arch"].(string)

		title := fmt.Sprintf("🔴 C2 new Beacon abovethread：%s", hostname)
		body := fmt.Sprintf("**host**: %s\n**intranet IP**: %s\n**system**: %s/%s\n**session ID**: `%s`\n\n> clicktool箱→C2 point挥 viewdetails",
			hostname, ip, os, arch, truncateStr(id, 20))

		go func() {
			if err := s.sendAll(title, body); err != nil {
				// passknowfailednotaffectmainprocess
				_ = err
			}
			s.c2AuditHashed(id, hostname, "beacon_online", fmt.Sprintf("IP:%s OS:%s", ip, os))
		}()
	}
}

// ═══════════════════════════════════════════════════════════════
// 2) fingerprinting（Agent tool + API）
// ═══════════════════════════════════════════════════════════════

// FingerPrint fingerprintingresult。
type FingerPrint struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Server      string `json:"server"`
	XPower      string `json:"x_powered_by"`
	Framework   string `json:"framework"`   // ThinkPHP/Spring/Django/Express...
	CMS         string `json:"cms"`         // WordPress/ Discuz /...
	Language    string `json:"language"`    // PHP/Java/Python/Node...
	Container   string `json:"container"`   // Tomcat/Nginx/Apache...
	Fingerprint string `json:"fingerprint"` // 综mergefingerprintdescription
}

// fingerprintrulethenlibrary（correctthen → label）
var fingerprintRules = []struct {
	Header   string // checkwhichcountresponsehead
	Pattern  string // correctthen
	Tag      string // labelvalue
	Category string // category
}{
	{"server", `(?i)nginx`, "Nginx", "container"},
	{"server", `(?i)apache`, "Apache", "container"},
	{"server", `(?i tomcat|tengine`, "Tomcat/Tengine", "container"},
	{"server", `(?i)iis`, "IIS", "container"},
	{"server", `(?i)jetty`, "Jetty", "container"},
	{"x-powered-by", `(?i)php`, "PHP", "language"},
	{"x-powered-by", `(?i)asp\.net`, "ASP.NET", "language"},
	{"x-powered-by", `(?i)express`, "Express/Node.js", "language"},
	{"x-powered-by", `(?i)servlet`, "Java Servlet", "language"},
	{"x-generator", `(?i)drupal`, "Drupal", "cms"},
	{"x-generator", `(?i)wordpress`, "WordPress", "cms"},
}

// GET /api/tools/fingerprint?url= — fingerprinting（HTTP responsehead + Body closekeyword）。
func (s *Server) fingerprintAPI(w http.ResponseWriter, r *http.Request) {
	targetURL := r.URL.Query().Get("url")
	if targetURL == "" {
		writeErr(w, 400, "url required")
		return
	}
	fp, err := s.doFingerprint(r.Context(), targetURL)
	if err != nil {
		writeErr(w, 502, "fingerprintingfailed: "+err.Error())
		return
	}

	// enterlibrary assets
	_, _ = s.m.PG().Exec(`INSERT INTO assets (type, value, source, metadata)
		VALUES ('service', $1, 'fingerprint', $2)
		ON CONFLICT DO NOTHING`,
		targetURL, fp.Fingerprint)

	// enterlibrarycharacterclassicinheart（kind=fingerprint，supply Agent dict_query repeatuse+knowledge base沉淀）
	s.fingerprintToDict(fp)

	// POC match
	matches := s.matchPOCByFingerprint(fp)

	// checkknowledge base：sameclassfingerprintofhistoryexperience
	kbHits := s.c2KBSearchCached(fp.Fingerprint)

	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"fingerprint":   fp,
		"poc_matches":   matches,
		"kb_experience": kbHits,
	}})
}

// fingerprintToDict fingerprintresultenterlibrarycharacterclassicinheart（kind=fingerprint）。
// each tag doisstandaloneentry沉淀，Agent can dict_query kind=fingerprint q=Nacos checkinquire。
func (s *Server) fingerprintToDict(fp *FingerPrint) {
	tags := strings.Split(fp.Fingerprint, " / ")
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || tag == "Unknown" {
			continue
		}
		note := fmt.Sprintf("URL:%s Server:%s X-Powered-By:%s",
			truncateStr(fp.URL, 100), fp.Server, fp.XPower)
		s.dictAdd("fingerprint", tag, note, truncateStr(fp.URL, 100), "fingerprint", 0, 0)
	}
}

// doFingerprint executionfingerprinting（Server wayway：bytargethostgotestnetworkoutputport）。
func (s *Server) doFingerprint(ctx context.Context, url string) (*FingerPrint, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	host := url
	if u, err := neturl.Parse(url); err == nil && u.Host != "" {
		host = u.Hostname()
	}
	resp, err := ExitHTTPClient(s.MatchExit(host), 15*time.Second, true).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	fp := &FingerPrint{URL: url}
	fp.Title = resp.Header.Get("Title")
	fp.Server = resp.Header.Get("Server")
	fp.XPower = resp.Header.Get("X-Powered-By")

	// read body front 4KB inspecttestframework/CMS
	body := make([]byte, 4096)
	n, _ := resp.Body.Read(body)
	bodyStr := string(body[:n])

	// matchrulethen
	var tags []string
	for _, rule := range fingerprintRules {
		headerVal := resp.Header.Get(rule.Header)
		if headerVal != "" && strings.Contains(strings.ToLower(headerVal), strings.ToLower(extractPattern(rule.Pattern))) {
			tags = append(tags, rule.Tag)
		}
	}

	// Body closekeywordinspecttest
	bodyChecks := map[string]string{
		"ThinkPHP": "thinkphp", "Laravel": "laravel", "Spring Boot": "spring",
		"Django": "django", "Flask": "flask", "WordPress": "wp-content",
		"Discuz": "discuz", "Typecho": "typecho", "Vue.js": "vue.js",
		"React": "react", "jQuery": "jquery", "Bootstrap": "bootstrap",
		"Nacos": "nacos", "Druid": "druid", "Eureka": "eureka",
		"Swagger": "swagger", "Kibana": "kibana", "Grafana": "grafana",
		"Jenkins": "jenkins", "Solr": "solr", "Zabbix": "zabbix",
	}
	for tag, keyword := range bodyChecks {
		if strings.Contains(strings.ToLower(bodyStr), keyword) {
			tags = append(tags, tag)
		}
	}

	fp.Fingerprint = strings.Join(tags, " / ")
	if fp.Fingerprint == "" {
		fp.Fingerprint = "Unknown"
	}
	return fp, nil
}

func extractPattern(p string) string {
	// simplified：getcorrecttheninofcanreadsome
	return strings.TrimPrefix(strings.TrimPrefix(p, "(?i)"), "(?i")
}

// ═══════════════════════════════════════════════════════════════
// 3) fingerprint → POC automaticmatch
// ═══════════════════════════════════════════════════════════════

type POCMatch struct {
	POCID    string `json:"poc_id"`
	Name     string `json:"name"`
	Target   string `json:"target"`
	Severity string `json:"severity"`
	Reason   string `json:"reason"`
}

// matchPOCByFingerprint rootaccording tofingerprintmatch POC library。
func (s *Server) matchPOCByFingerprint(fp *FingerPrint) []POCMatch {
	matches := []POCMatch{}
	fpLower := strings.ToLower(fp.Fingerprint + " " + fp.Server + " " + fp.XPower + " " + fp.Title)

	rows, err := s.m.PG().Query(`SELECT id, name FROM pocs WHERE enabled=true LIMIT 500`)
	if err != nil {
		return matches
	}
	defer rows.Close()

	for rows.Next() {
		var id, name string
		if rows.Scan(&id, &name) != nil {
			continue
		}
		nameLower := strings.ToLower(name)
		// 简singleclosekeywordmatch：POC namepackagecontainfingerprintclosekeyword
		for _, kw := range strings.Fields(fpLower) {
			if len(kw) > 2 && strings.Contains(nameLower, kw) {
				matches = append(matches, POCMatch{
					POCID: id, Name: name, Target: fp.URL,
					Reason: fmt.Sprintf("fingerprint %q match POC %q", kw, name),
				})
				break
			}
		}
		if len(matches) >= 10 {
			break
		}
	}
	return matches
}

// POST /api/tools/fingerprint/autotest — fingerprinting + POC match + automaticcreate AI penetrationtask。
func (s *Server) fingerprintAutoTest(w http.ResponseWriter, r *http.Request) {
	var b struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.URL == "" {
		writeErr(w, 400, "url required")
		return
	}

	// 1) fingerprinting
	fp, err := s.doFingerprint(r.Context(), b.URL)
	if err != nil {
		writeErr(w, 502, "fingerprintingfailed: "+err.Error())
		return
	}

	// 2) POC match
	matches := s.matchPOCByFingerprint(fp)

	// 3) constructbuildtasktarget
	var goalLines []string
	goalLines = append(goalLines, fmt.Sprintf("fortarget %s enterrowpenetration testing。", b.URL))
	goalLines = append(goalLines, fmt.Sprintf("fingerprintingresult：%s（Server: %s, X-Powered-By: %s）", fp.Fingerprint, fp.Server, fp.XPower))
	if len(matches) > 0 {
		goalLines = append(goalLines, fmt.Sprintf("alreadymatch %d count POC template：", len(matches)))
		for i, m := range matches {
			if i >= 5 {
				break
			}
			goalLines = append(goalLines, fmt.Sprintf("  %d. %s（%s）", i+1, m.Name, m.Reason))
		}
		goalLines = append(goalLines, "excellentfirstverifybyabove POC，然afterenterrowmanualpenetration testing。")
	} else {
		goalLines = append(goalLines, "notmatchto POC template，pleasemanualenterrowpenetration testing。")
	}
	goalLines = append(goalLines, "discoveryofvulnerabilityuse report_finding submit，screenshotuse bind_finding_evidence bind。")

	// 4) createexplorationimage + AI penetrationtask（tasks needneed exploration_id）
	goalStr := strings.Join(goalLines, "\n")
	taskName := fmt.Sprintf("fingerprintconnectmovepenetration：%s", fp.Fingerprint)

	// createexplorationimage
	var expID int64
	if err := s.m.PG().QueryRow(`INSERT INTO explorations(description, goal) VALUES ($1,$2) RETURNING id`,
		b.URL, goalStr).Scan(&expID); err != nil {
		writeErr(w, 500, "createexplorationimagefailed: "+err.Error())
		return
	}
	// create origin fact node
	originPayload, _ := json.Marshal(map[string]any{
		"summary":     "fingerprintconnectmovetask：" + taskName,
		"description": b.URL,
		"goal":        goalStr,
	})
	_, _ = s.m.PG().Exec(`INSERT INTO exploration_nodes(exploration_id, kind, payload, priority, state, origin)
		VALUES ($1, 'fact', $2, 0, 'origin', 'system')`, expID, string(originPayload))

	// createtask
	var taskID int64
	err = s.m.PG().QueryRow(`INSERT INTO tasks (name, description, goal, exploration_id, category_id)
		VALUES ($1, $2, $3, $4, (SELECT id FROM task_categories WHERE name='Web' LIMIT 1))
		RETURNING id`, taskName, b.URL, goalStr, expID).Scan(&taskID)
	if err != nil {
		// attemptnocategory
		err = s.m.PG().QueryRow(`INSERT INTO tasks (name, description, goal, exploration_id)
			VALUES ($1, $2, $3, $4) RETURNING id`, taskName, b.URL, goalStr, expID).Scan(&taskID)
		if err != nil {
			writeErr(w, 500, "createtaskfailed: "+err.Error())
			return
		}
	}

	s.c2AuditHashed("", "", "fingerprint_autotest", fmt.Sprintf("URL:%s FP:%s POCs:%d Task:%d", b.URL, fp.Fingerprint, len(matches), taskID))

	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"fingerprint": fp,
		"poc_matches": matches,
		"task_id":     taskID,
		"task_goal":   strings.Join(goalLines, "\n"),
		"message":     fmt.Sprintf("✅ fingerprint=%s，match %d count POC，AI penetrationtask #%d alreadycreate", fp.Fingerprint, len(matches), taskID),
	}})
}

// ═══════════════════════════════════════════════════════════════
// 4) Hook：load() sessionrefreshwheninspecttestnewabovethread
// ═══════════════════════════════════════════════════════════════

// initC2SessionNotify in c2StatusAPI here hook inspecttestnewabovethread。
func (s *Server) initC2SessionNotify() {
	// originalhave c2StatusAPI / load sessioncolumntablewhencall c2CheckNewSessions
	// in C2Console of load callbackininjection
}
