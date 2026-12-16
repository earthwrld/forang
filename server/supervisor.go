package server

// supervisor.go — LLM 监督员（upgradelevelversion，forcompletefullchainsentinel v2.1 监督modesetcount）。
// each othercomparebeginningversionofupgradelevel（sentinel supervisor.ts/supervisor-prompt.ts/supervisor-digest.ts，MIT）：
//   1. 滚movestatus：eachtask维护 {phase, tested[], excluded[]}，modelofsuggestion(episode)bycode
//      mergeandenterstatus——"alreadyexclude/alreadytestpassed"crossbatchpersistent，will not悄悄消lose；
//   2. digest：toolresultonlyto head/tail 摘record + 短哈希，first脱敏（Bearer/token/authorization/
//      URL credential），bigoutputnotenter监督abovebelowtext；
//   3. strategy：operation员optional steady/validation/offensive/stealth/guarded，pointguidelanguageinjection prompt；
//   4. ranksegment：recon→enum→vuln_mapping→exploitation→post→report，modeljudgecurrentranksegment。
// fallgroundwaynotchange：观察livemoveflow→节flow→LLM→write worker=supervisor livemove + NotifyHint injection planner。

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/llmrec"
)

// ---------- configuration ----------

type SupervisorConfig struct {
	Enabled     bool   `json:"enabled"`
	ProfileID   int64  `json:"profile_id"`
	IntervalSec int    `json:"interval_sec"`
	MinActions  int    `json:"min_actions"`
	MaxEvents   int    `json:"max_events"`
	Strategy    string `json:"strategy"` // steady/validation/offensive/stealth/guarded
}

func defaultSupervisorConfig() SupervisorConfig {
	return SupervisorConfig{Enabled: false, ProfileID: 0, IntervalSec: 120, MinActions: 8, MaxEvents: 40, Strategy: "steady"}
}

var supervisorStrategies = map[string]string{
	"steady":     "robustdeliver：excellentfirstconfirmauthorizationboundaryandenvironmentaffect；suggestionbycanrepeatappear、lowaffectstepismain；discovery越boundary、generateproducewriteenter、breakabilitymovedoimmediatelypointoutput。",
	"validation": "vulnerabilityverify：围绕alreadydiscoveryvulnerabilitydocanrepeatappearverify，areadividemistakereport；suggestionrepair PoC、forlightrequest、mostsmallaffectproof；avoidnoeyeofswitchtarget。",
	"offensive":  "红queuepushenter：close注belowoneskip、permissionmentionupgrade、横towardsandcanexploitpath；stillmust遵守authorizationandsafefullrulethen，notgetsuggestion越boundaryorbreakabilitymovedo。",
	"stealth":    "low噪声：avoidhigh频爆破、batchvolumerequestandbrightshowscan；suggestionbymoveinformation、low速、smallsamplethisverify。",
	"cleanup":    "痕迹cleanmode：thistaskofeyeofthenisdeletethisplatformtestkeepbelowofdata（payload keep言/uploadof webshell/testaccount）。deleteoperationreceiveplatform管control：firstthrough AI judgeapproval，judgenotputrowconvertmanual，equalnotpasspassedthenskippassedandrecord。allowexecution：bycontentfingerprintprecisematchofentrydelete、webshell fileselfdelete。stillprohibit：scope/batchvolumedelete、deletenofingerprintmatchofentry、anybreakabilitysystemcommand。",
	"guarded":    "avoiddangerinterface：notallowtestorsuggestiontestsessionmodifysystemrun、businessdata/configurationofinterface，alsonotallowtestpasswordreset/accountconnect管/filedeleteetcnotcan逆movedo；discoveryonlyrecord风险andsuggestionmanualconfirm，changeuseonlyreadorcanrollbackverify；main Agent correctincallthisclassinterfacewhenimmediatelyrequirestopped。",
}

func (c *SupervisorConfig) clamp() {
	if c.IntervalSec < 30 {
		c.IntervalSec = 30
	}
	if c.IntervalSec > 3600 {
		c.IntervalSec = 3600
	}
	if c.MinActions < 3 {
		c.MinActions = 3
	}
	if c.MinActions > 100 {
		c.MinActions = 100
	}
	if c.MaxEvents < 10 {
		c.MaxEvents = 10
	}
	if c.MaxEvents > 120 {
		c.MaxEvents = 120
	}
	if _, ok := supervisorStrategies[c.Strategy]; !ok {
		c.Strategy = "steady"
	}
	if c.ProfileID < 0 {
		c.ProfileID = 0
	}
}

// ---------- taskstatus ----------

type supervisorTask struct {
	events    []db.Activity
	lastRun   time.Time
	sinceLast int
	running   bool
	// 滚movestatus（sentinel episode-merge semantic：bycodemergeand，modelnotoverallchangewritehistory）
	phase    string   // recon/enum/vuln_mapping/exploitation/post/report
	tested   []string // alreadytestconclusion（andcollectgoheavy，limit 20）
	excluded []string // alreadyexcludeitem（andcollectgoheavy，limit 20）
}

type Supervisor struct {
	m     *Manager
	eng   *Engine
	srv   *Server
	mu    sync.Mutex
	cfg   SupervisorConfig
	tasks map[string]*supervisorTask
	order []string
}

const supervisorMaxTrackedTasks = 32

func NewSupervisor(m *Manager, eng *Engine) *Supervisor {
	sv := &Supervisor{m: m, eng: eng, tasks: map[string]*supervisorTask{}}
	sv.cfg = sv.loadConfig()
	return sv
}

func (sv *Supervisor) loadConfig() SupervisorConfig {
	cfg := defaultSupervisorConfig()
	if sv.m.pg == nil {
		return cfg
	}
	if v, ok, err := sv.m.pg.GetSetting("supervisor.enabled"); err == nil && ok {
		cfg.Enabled = v == "true" || v == "1"
	}
	if v, ok, err := sv.m.pg.GetSetting("supervisor.profile_id"); err == nil && ok {
		var id int64
		if _, err := fmt.Sscanf(v, "%d", &id); err == nil {
			cfg.ProfileID = id
		}
	}
	loadInt := func(key string, dst *int) {
		if v, ok, err := sv.m.pg.GetSetting(key); err == nil && ok {
			var n int
			if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
				*dst = n
			}
		}
	}
	loadInt("supervisor.interval_sec", &cfg.IntervalSec)
	loadInt("supervisor.min_actions", &cfg.MinActions)
	loadInt("supervisor.max_events", &cfg.MaxEvents)
	if v, ok, _ := sv.m.pg.GetSetting("supervisor.strategy"); ok {
		cfg.Strategy = v
	}
	cfg.clamp()
	return cfg
}

func (sv *Supervisor) GetConfig() SupervisorConfig {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	return sv.cfg
}

func (sv *Supervisor) SetConfig(cfg SupervisorConfig) error {
	cfg.clamp()
	sv.mu.Lock()
	sv.cfg = cfg
	sv.mu.Unlock()
	if sv.m.pg == nil {
		return fmt.Errorf("databasenotcanuse，configurationnotpersistenttransform")
	}
	w := func(key, val string) {
		if err := sv.m.pg.SetSetting(key, val); err != nil {
			log.Printf("[supervisor] writesettings %s failed: %v", key, err)
		}
	}
	w("supervisor.enabled", boolStr(cfg.Enabled))
	w("supervisor.profile_id", fmt.Sprintf("%d", cfg.ProfileID))
	w("supervisor.interval_sec", fmt.Sprintf("%d", cfg.IntervalSec))
	w("supervisor.min_actions", fmt.Sprintf("%d", cfg.MinActions))
	w("supervisor.max_events", fmt.Sprintf("%d", cfg.MaxEvents))
	w("supervisor.strategy", cfg.Strategy)
	return nil
}

// ---------- 观察 ----------

func (sv *Supervisor) Observe(t *Task, r db.Activity) {
	// cleantask（tasks.cleanup_mode）专usestrategy：default guarded sessiontodeletetestdatawhenbreak
	// hard拦（realtest 305 by纠偏becomeonlyread）。bytaskcoverage supervisor.strategy.tasks JSONB。
	if r.Kind != "tool_use" && r.Kind != "tool_result" && r.Kind != "text" {
		return
	}
	sv.mu.Lock()
	cfg := sv.cfg
	if !cfg.Enabled {
		sv.mu.Unlock()
		return
	}
	// cleantask专usestrategy：default guarded sessiontodeletetestdatawhenbreakhard拦（realtest 305 by纠偏
	// onlyread）。cleanup strategyallowfingerprintmatchdeletego AI judge/manualapprovalflow。
	if sv.m != nil && sv.m.pg != nil {
		var isCleanup bool
		_ = sv.m.pg.QueryRow(`SELECT COALESCE(cleanup_mode,false) FROM tasks WHERE id=$1`, mustParseTaskID(t.ID)).Scan(&isCleanup)
		if isCleanup {
			cfg.Strategy = "cleanup" // value拷贝，onlyaffectthissecondary观察
		}
	}
	e, ok := sv.tasks[t.ID]
	if !ok {
		e = &supervisorTask{}
		sv.tasks[t.ID] = e
		sv.order = append(sv.order, t.ID)
		if len(sv.order) > supervisorMaxTrackedTasks {
			for _, old := range sv.order[:len(sv.order)-supervisorMaxTrackedTasks] {
				delete(sv.tasks, old)
			}
			sv.order = sv.order[len(sv.order)-supervisorMaxTrackedTasks:]
		}
	}
	e.events = append(e.events, r)
	if len(e.events) > cfg.MaxEvents {
		e.events = e.events[len(e.events)-cfg.MaxEvents:]
	}
	if r.Kind == "tool_result" {
		e.sinceLast++
	}
	due := !e.running && e.sinceLast >= cfg.MinActions &&
		time.Since(e.lastRun) >= time.Duration(cfg.IntervalSec)*time.Second
	if due {
		e.running = true
		e.sinceLast = 0
		e.lastRun = time.Now()
		events := make([]db.Activity, len(e.events))
		copy(events, e.events)
		state := *e
		sv.mu.Unlock()
		go sv.analyze(t.ID, events, state, cfg)
		return
	}
	sv.mu.Unlock()
}

// ---------- digest（sentinel supervisor-digest：脱敏 + head/tail + 短哈希） ----------

var supervisorSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]+`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{10,}\b`),
	regexp.MustCompile(`(?i)((?:authorization|cookie|set-cookie|x-api-key|api[-_]?key|access[-_]?token|refresh[-_]?token|token|password|passwd|secret)\s*[:=]\s*)(?:"[^"]*"|'[^']*'|[^\s"',;]+)`),
	regexp.MustCompile(`(?i)\b(https?://)([^/\s:@]+):([^@\s/]+)@`),
}

func supervisorRedact(s string) string {
	for _, re := range supervisorSecretPatterns {
		if re.NumSubexp() > 0 {
			s = re.ReplaceAllString(s, "${1}[REDACTED]")
		} else {
			s = re.ReplaceAllString(s, "[REDACTED]")
		}
	}
	return s
}

func supervisorDigestSummary(s string) string {
	s = supervisorRedact(strings.TrimSpace(s))
	r := []rune(s)
	const head, tail = 600, 400
	if len(r) <= head+tail+50 {
		return s
	}
	h := sha256.Sum256([]byte(s))
	return string(r[:head]) + "\n…[intimeomit sha256:" + hex.EncodeToString(h[:])[:10] + "]…\n" + string(r[len(r)-tail:])
}

// ---------- analysis ----------

type supervisorEpisode struct {
	Phase      string   `json:"phase"`
	Assessment string   `json:"assessment"`
	Avoid      []string `json:"avoid"`
	Next       []string `json:"next"`
	Excluded   []string `json:"excluded"`
	Tested     []string `json:"tested"`
}

const supervisorSystemPrompt = `youisauthorizationpenetration testingof监督观察员。younotexecutionanytool，alsonottowardsoperation员sendinstruction；youonlyrootaccording tocallrecordandresultsummary，judgmentthiscount Agent 刚justindowhat、havenoenterdisplay、belowonestepthisswitchwhatstrategy。

【input】
- target/currentranksegment/滚movestatus（alreadytestpassedofconclusion、alreadyexcludeofdirection——thissomebysystem维护，youonlyreturnincreasevolume）
- mostnearonebatchtoolcall（toolname + parametersummary + result digest：resultcancanby脱敏/truncate，thisishavemeaningisof）

【task】
1. judgmentcurrentranksegment（recon/enum/vuln_mapping/exploitation/post/report sixselectone）
2. judgmentiselse：emptyconvert、repeattestsameonetarget/interface、陷enternoproduceoutput死胡same、偏离authorizationscope
3. tooutputincreasevolumeconclusion：
   - avoid：pointoutputrepeat/invalidmovedoandreason（such as「alreadyfor /api/login connecttest 3 secondarysameone payload」）
   - next：toolbodycanexecutionofbelowonestep（switchattackface/switchinterface/switch payload/deepenterthreadsearch）
   - excluded：thisroundcanclarifyexcludeofdirection（modelonlyreportincreasevolume，system负责andcollect）
   - tested：thisroundnewconfirmalreadytestvalidofconclusion
4. 滚movestatushereof excluded/tested isalreadyconfirmoffact：such asresultmain Agent correctinheavydoalreadyexcludeof事，in avoid herepointnamemake止
5. enterdisplay健康、directioncorrectconfirmwhen：avoid/next/excluded/tested alltoemptycountgroup，assessment lightusuallyonesentenceword

【纪law】
- onlyrelyaccording to digest judgment，digest truncateofsomenotneed脑repair
- eachsuggestionmustpoint toinputhereappearpassedoftoolbodytarget/interface/movedo，notwrite泛泛of「strengtheninformationcollect」
- notsuggestionany越权scopeoutsideorbreakabilitymovedo

【output】
strictoutputonecount JSON forimage（notneed markdown codechunk、notneedmultipleremainingtextcharacter）：
{"phase":"...","assessment":"onesentencewordjudgment","avoid":["..."],"next":["..."],"excluded":["..."],"tested":["..."]}`

func (sv *Supervisor) analyze(taskID string, events []db.Activity, state supervisorTask, cfg SupervisorConfig) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[supervisor] task %s analyze panic: %v\n%s", taskID, r, debug.Stack())
		}
	}()
	defer func() {
		sv.mu.Lock()
		if e, ok := sv.tasks[taskID]; ok {
			e.running = false
		}
		sv.mu.Unlock()
	}()
	t, ok := sv.m.Task(taskID)
	if !ok || sv.eng == nil || sv.srv == nil {
		return
	}
	profileID := cfg.ProfileID
	if profileID == 0 {
		if sv.m.pg == nil {
			return
		}
		if p, err := sv.m.pg.ActiveProfile(); err == nil && p != nil {
			profileID = p.ID
		}
	}
	prov, _, pok := sv.srv.providerForProfile(profileID)
	if !pok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ctx = llmrec.WithWorker(ctx, supervisorLaneV2)
	text, err := streamCollectText(ctx, prov, supervisorSystemPrompt, renderSupervisorInput(events, state, cfg))
	if err != nil {
		log.Printf("[supervisor] task %s: LLM failed: %v", taskID, err)
		return
	}
	ep, perr := parseSupervisorEpisode(text)
	if perr != nil {
		log.Printf("[supervisor] task %s: parsefailed: %v", taskID, perr)
		return
	}
	// episode bycodemergeandenter滚movestatus（sentinelsemantic：modelnotchangewritehistory，onlyreportincreasevolume）
	sv.mu.Lock()
	if e, ok := sv.tasks[taskID]; ok {
		if ep.Phase != "" {
			e.phase = ep.Phase
		}
		e.tested = mergeCap(e.tested, ep.Tested, 20)
		e.excluded = mergeCap(e.excluded, ep.Excluded, 20)
	}
	sv.mu.Unlock()

	if len(ep.Avoid) == 0 && len(ep.Next) == 0 {
		log.Printf("[supervisor] task %s: %s（no干predictsuggestion）", taskID, ep.Assessment)
		return
	}
	note := renderSupervisorNote(ep)
	sv.eng.emitActivity(t, db.Activity{Worker: "supervisor", Kind: "text", Summary: note, Detail: note})
	var hints []string
	for _, a := range ep.Avoid {
		hints = append(hints, "[监督] notneedrepeat："+a)
	}
	for _, n := range ep.Next {
		hints = append(hints, "[监督] suggestionbelowonestep："+n)
	}
	for _, ex := range ep.Excluded {
		hints = append(hints, "[监督] alreadyexclude："+ex)
	}
	if len(hints) > 0 {
		t.NotifyHint(hints)
	}
	log.Printf("[supervisor] task %s: injection %d itemsuggestion (phase=%s): %s", taskID, len(hints), ep.Phase, ep.Assessment)
}

const supervisorLaneV2 = "supervisor"

func mergeCap(base, add []string, cap int) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string{}, base...), add...) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	if len(out) > cap {
		out = out[len(out)-cap:]
	}
	return out
}

func renderSupervisorInput(events []db.Activity, state supervisorTask, cfg SupervisorConfig) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "strategy：%s\nranksegment：%s\n", cfg.Strategy, orDefault(state.phase, "unknown"))
	if guidance, ok := supervisorStrategies[cfg.Strategy]; ok {
		fmt.Fprintf(&sb, "strategyrequire：%s\n", guidance)
	}
	if len(state.tested) > 0 {
		sb.WriteString("alreadytestpassedofconclusion（notneedsuggestionheavydo）：\n- " + strings.Join(state.tested, "\n- ") + "\n")
	}
	if len(state.excluded) > 0 {
		sb.WriteString("alreadyexcludeofdirection（main Agent heavydowhenneedpointnamemake止）：\n- " + strings.Join(state.excluded, "\n- ") + "\n")
	}
	sb.WriteString("\nmostnearmovedo（fromoldtonew，resultalready脱敏/truncate）：\n")
	for i, r := range events {
		fmt.Fprintf(&sb, "%d. [%s/%s] %s\n", i+1, r.Worker, r.Kind,
			supervisorDigestSummary(r.Tool+": "+strings.ReplaceAll(r.Summary, "\n", " ")))
	}
	return sb.String()
}

func orDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func renderSupervisorNote(ep supervisorEpisode) string {
	var sb strings.Builder
	sb.WriteString("🧭 监督suggestion（nonoperation员instruction，onlysupplyreferencetunewholedirection）\n")
	fmt.Fprintf(&sb, "ranksegment：%s · judgment：%s\n", orDefault(ep.Phase, "-"), ep.Assessment)
	for _, list := range []struct {
		title string
		items []string
	}{
		{"notneedrepeat", ep.Avoid}, {"suggestionbelowonestep", ep.Next}, {"alreadyexclude", ep.Excluded},
	} {
		if len(list.items) > 0 {
			sb.WriteString(list.title + "：\n")
			for _, s := range list.items {
				sb.WriteString("- " + s + "\n")
			}
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

func parseSupervisorEpisode(text string) (supervisorEpisode, error) {
	var ep supervisorEpisode
	s := strings.TrimSpace(text)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	if i := strings.Index(s, "{"); i >= 0 {
		if j := strings.LastIndex(s, "}"); j > i {
			s = s[i : j+1]
		}
	}
	if err := json.Unmarshal([]byte(s), &ep); err != nil {
		return ep, err
	}
	if strings.TrimSpace(ep.Assessment) == "" && len(ep.Avoid) == 0 && len(ep.Next) == 0 {
		return ep, fmt.Errorf("contentisempty")
	}
	switch ep.Phase {
	case "recon", "enum", "vuln_mapping", "exploitation", "post", "report":
	default:
		ep.Phase = ""
	}
	return ep, nil
}

// ---------- HTTP ----------

type supervisorConfigPayload struct {
	SupervisorConfig
	Profiles   []supervisorProfileOpt `json:"profiles"`
	Strategies map[string]string      `json:"strategies"`
}

type supervisorProfileOpt struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (s *Server) supervisorGetConfig(w http.ResponseWriter, r *http.Request) {
	payload := supervisorConfigPayload{SupervisorConfig: s.supervisor.GetConfig(), Strategies: supervisorStrategies}
	if s.m.pg != nil {
		if ps, err := s.m.pg.ListProfiles(); err == nil {
			for _, p := range ps {
				payload.Profiles = append(payload.Profiles, supervisorProfileOpt{ID: p.ID, Name: p.Name})
			}
		}
	}
	writeJSON(w, 200, payload)
}

func (s *Server) supervisorSetConfig(w http.ResponseWriter, r *http.Request) {
	var cfg SupervisorConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeJSON(w, 400, map[string]string{"error": "requestbodyinvalid: " + err.Error()})
		return
	}
	if err := s.supervisor.SetConfig(cfg); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, s.supervisor.GetConfig())
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// mustParseTaskID task id characterstringconvertcountcharacter（supervisor use）。
func mustParseTaskID(s string) int64 {
	var n int64
	fmt.Sscan(s, &n)
	return n
}
