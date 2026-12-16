package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// Planner is the event-driven LLM planner (docs §4.3): each time the asset or
// exploration graph changes (debounced), it reads the exploration route, queries
// assets, judges whether the task goal is met, and emits 0..N exploration intents
// into the frontier. It is the sole intent generator.
// plannerRoundBudget singleroundplanningofdefault墙钟limit（notask deadline whenoffallbackpredictcalculate）。
const plannerRoundBudget = 15 * time.Minute

type Planner struct {
	presetID string // threeendpredictset Agent: wayway论promptwordinjection(notchangetoolpermission)
	findingRecorder   FindingRecorder
	prov              llm.Provider
	model             string
	tx                *transcript.Store                      // raw LLM conversation persistence (nil = off)
	window            int                                    // context window in tokens (for compaction)
	windowFn          func() int                             // optional dynamic task-chain minimum
	maxTurns          int                                    // max agent turns per run (0 = unlimited)
	killWork          func(intentID int64) error             // engine callback to terminate a running work (nil = off)
	steerWork         func(intentID int64, msg string) error // engine callback to steer a running work mid-run (nil = off)
	proxyAddr         string                                 // recording proxy for WebFetch (empty = direct)
	proxyCACert       string                                 // recording proxy's CA cert path (HTTPS verify)
	webSearch         WebSearchOpts                          // web_search tool backend selection (off by default)
	workDir           string                                 // shared work dir (surfaced in prompt as artifact-output target)
	injectConstraints func() bool                            // resolver: inject task operation constraints into system prompt? (nil = yes)
	nonStreamingFn    func() bool                            // resolver: use non-streaming (Complete) path? (nil = streaming)
	noaEnabledFn      func() bool                            // resolver: use experimental noa compaction? (nil = off)
	maxTokensFn       func() int                             // resolver: per-reply output cap (nil/0 = send no cap)
	compactor         *Compactor                             // cold-node compaction (§7); nil = disabled

	// todos keeps ONE plan-scratchpad per task (keyed by exploration id) so the
	// planner's multi-step plan survives across wake-ups — each Plan() is a fresh
	// session, but the shared store lets it record a serial exploit chain once and
	// dispatch it step-by-step over rounds instead of front-loading it in parallel.
	todoMu sync.Mutex
	todos  map[int64]*actool.TodoStore
}

func NewPlanner(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int) *Planner {
	return &Planner{prov: prov, model: model, workDir: workDir, tx: tx, window: window, maxTurns: maxTurns, todos: map[int64]*actool.TodoStore{}}
}

func (p *Planner) SetCompactionWindowResolver(fn func() int) { p.windowFn = fn }

// SetCompactor wires the cold-node compactor (cold-digest §7). Called each
// planner wake-up to advance the round counter, maintain cold stamps, and
// (off the hot path) fold cold nodes into digests. nil = feature disabled.
func (p *Planner) SetCompactor(c *Compactor) { p.compactor = c }

// SetNonStreaming wires a resolver deciding whether runs use the non-streaming
// model path (true = non-streaming). nil/unset = streaming (default).
func (p *Planner) SetNonStreaming(fn func() bool) { p.nonStreamingFn = fn }

func (p *Planner) nonStreaming() bool { return p.nonStreamingFn != nil && p.nonStreamingFn() }

// SetNoaEnabled wires a resolver deciding whether runs use the experimental noa
// context-compression mechanism. nil/unset = off (built-in compaction). Read per
// run so the settings toggle takes effect without rebuilding the agent.
func (p *Planner) SetNoaEnabled(fn func() bool) { p.noaEnabledFn = fn }

// SetMaxTokens wires a resolver for the per-reply output cap. nil/unset or 0 =
// send no cap and let the endpoint decide. Read per run, like nonStreaming.
func (p *Planner) SetMaxTokens(fn func() int) { p.maxTokensFn = fn }

func (p *Planner) maxTokens() int {
	if p.maxTokensFn == nil {
		return 0
	}
	return p.maxTokensFn()
}

func (p *Planner) compactionWindow() int {
	if p.windowFn != nil {
		return p.windowFn()
	}
	return p.window
}

// SetProxy points the planner's WebFetch at the recording proxy plus the CA cert
// it trusts to verify HTTPS through it (empty addr = direct).
func (p *Planner) SetProxy(addr, caCert string) { p.proxyAddr, p.proxyCACert = addr, caCert }

// SetPreset sets the test-mode preset (methodology prompt injected into sys prompt).
func (p *Planner) SetPreset(id string) { p.presetID = id }

// SetWebSearch selects the web_search backend for the planner (off by default).
func (p *Planner) SetWebSearch(o WebSearchOpts) { p.webSearch = o }

// SetConstraintInject wires a resolver deciding whether this task's operation
// constraints get injected into the planner system prompt. Read per round so the
// settings toggle takes effect without rebuilding the agent. nil = inject (default).
func (p *Planner) SetConstraintInject(fn func() bool) { p.injectConstraints = fn }

// wantConstraints reports whether constraint injection is enabled (default yes).
func (p *Planner) wantConstraints() bool { return p.injectConstraints == nil || p.injectConstraints() }

// todoFor returns the task's persistent planning todo store, creating it on first
// use. Shared across all of this task's planner wake-ups.
func (p *Planner) todoFor(expID int64) *actool.TodoStore {
	p.todoMu.Lock()
	defer p.todoMu.Unlock()
	s := p.todos[expID]
	if s == nil {
		s = actool.NewTodoStore()
		p.todos[expID] = s
	}
	return s
}

// SetKillWork wires the engine's per-work terminate callback so the planner's
// kill_work tool can stop a single running worker.
func (p *Planner) SetKillWork(fn func(intentID int64) error) { p.killWork = fn }

// SetSteerWork wires the engine's per-work steering callback so the planner's
// steer_work tool can inject a mid-run course-correction into a running worker.
func (p *Planner) SetSteerWork(fn func(intentID int64, msg string) error) { p.steerWork = fn }

// renderPlannerTodos formats the persistent planning todo for injection into the
// wake-up prompt (empty when there are no todos yet — first wake-up).
func renderPlannerTodos(items []actool.Todo) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n【youofplanningwait办（crossawakekeep，aboveoneroundyouwriteof）】：\n")
	for _, it := range items {
		mark := map[actool.TodoStatus]string{actool.TodoPending: "☐", actool.TodoInProgress: "▶", actool.TodoCompleted: "✔"}[it.Status]
		if mark == "" {
			mark = "☐"
		}
		b.WriteString(fmt.Sprintf("  %s %s\n", mark, it.Content))
	}
	b.WriteString("according tothispushenter：onlyfor【frontsetstepcompleted / thatdependencyof fact already exists】ofbelowonestepsendintent；use TodoWrite updateclearsingle（toalreadyby fact fullsufficientofstepmark completed）。notneedrepeatsendalreadyinclearsinglehere pending/in_progress ofstep。")
	return b.String()
}

// TriggerEvent describes what concretely caused this planning round to fire, so
// the planner looks first at the actual change instead of re-scanning the whole
// overview. Kind:
//
//	"done"    — a worker finished intent IntentID (its output conclusion is fetched).
//	"finding" — a worker reported a finding on intent IntentID (Detail = summary).
//	"goal"    — the human (via main agent of set_goals) added one OR MORE goals in a
//	            single call (Goals = thissecondarynewoftargettextthis，1+ item；set_goals supportbatchvolume).
//	"goal_deleted" — the human deleted a goal from total览oftargetmanage (Detail = bydeletetargettextthis).
//	"goal_edited"  — the human edited a goal from total览oftargetmanage (OldGoal→NewGoal textthis).
//	"cancelled" — the human deleted intent IntentID (Detail = deletereason). The intent is
//	            stopped (not deleted) and the reason is attached to it as a fact.
type TriggerEvent struct {
	Kind     string
	IntentID int64
	Detail   string
	Summary  string   // Kind=="cancelled" 专use：deletefront捕获ofintentsummary（truedeleteafternodealreadynot existin，unable toagaincheck）
	Goals    []string // Kind=="goal" 专use：thissecondary set_goals newoftargettextthis（1 itemormultipleitem）
	OldGoal  string   // Kind=="goal_edited" 专use：modifyfrontoftargettextthis
	NewGoal  string   // Kind=="goal_edited" 专use：modifyafteroftargettextthis
	Hints    []string // Kind=="hint" 专use：thissecondary add_hint newofprompttextthis（1 itemormultipleitem）
}

// renderTriggers spells out the change(s) that fired this round: for a finished
// worker — which intent + its output conclusion; for a finding — which intent +
// what was found. Empty for time/heartbeat wakes. Reads the store (best-effort;
// a blank field never blocks the round).
func renderTriggers(ts *db.ExplorationStore, evs []TriggerEvent) string {
	if len(evs) == 0 || ts == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n【thissecondarytriggerthisroundofpracticalchangemove（firstlookthishere，againdecidesetiselserepairdirection）】：")
	for _, ev := range evs {
		switch ev.Kind {
		case "goal":
			if len(ev.Goals) == 1 {
				b.WriteString(fmt.Sprintf("\n- person（main agent）new了onecounttarget：%s —— newofwaitreachbecometarget，pleaseaccording tothissupplementexploration direction（ifyetnoforshouldintent）。", ev.Goals[0]))
			} else {
				b.WriteString(fmt.Sprintf("\n- person（main agent）new了 %d counttarget：%s —— equalisnewofwaitreachbecometarget，pleaseone by oneoneisyetnoforshouldintentoftargetsupplementexploration direction。", len(ev.Goals), strings.Join(ev.Goals, "；")))
			}
		case "hint":
			if len(ev.Hints) == 1 {
				b.WriteString(fmt.Sprintf("\n- person（main agent）new了oneitem战略prompt：%s —— alreadyhangtoexplorationimageabove，pleaseaccording tothistunewhole/supplementexploration direction（ifyetnoforshouldintent）。", ev.Hints[0]))
			} else {
				b.WriteString(fmt.Sprintf("\n- person（main agent）new了 %d item战略prompt：%s —— equalalreadyhangtoexplorationimageabove，pleaseone by oneoneaccording tothistunewhole/supplementexploration direction。", len(ev.Hints), strings.Join(ev.Hints, "；")))
			}
		case "goal_deleted":
			b.WriteString(fmt.Sprintf("\n- persondelete了thistarget：%s —— thistargetalreadyremove，pleaseaccording tothisheavyjudgeremainingtarget/direction（notmustagainisitsendintent）。", ev.Detail))
		case "goal_edited":
			b.WriteString(fmt.Sprintf("\n- personmodify了target，by「%s」changeis「%s」—— pleaseaccording tonewtargettunewholeexploration direction（originaldirectionifalreadynot适usepleasestopsend）。", ev.OldGoal, ev.NewGoal))
		case "finding":
			b.WriteString(fmt.Sprintf("\n- intent #%d（%s）of worker report了onecount finding：%s", ev.IntentID, intentSummary(ts, ev.IntentID), ev.Detail))
		case "cancelled":
			// intentcontentexcellentfirstusedeletewhen捕获of Summary（truedeleteafternodealreadynot existin，intentSummary checknotto）。
			sm := ev.Summary
			if sm == "" {
				sm = intentSummary(ts, ev.IntentID)
			}
			b.WriteString(fmt.Sprintf("\n- intent #%d byuserdelete，intentcontentis：%s、deletereasonis：%s。thisintentalreadydelete（notagainexecution）；pleaseaccording tothisheavynewplanning。", ev.IntentID, sm, ev.Detail))
		default: // "done"
			b.WriteString(fmt.Sprintf("\n- intent #%d（%s）of worker end，outputconclusion：%s", ev.IntentID, intentSummary(ts, ev.IntentID), workerOutput(ts, ev.IntentID)))
			if fids := factIDsYielded(ts, ev.IntentID); fids != "" {
				b.WriteString(fmt.Sprintf("；thisintentnewgenerateoffact id：%s ", fids))
			}
		}
	}
	b.WriteString("\n（complete细节can node_detail / get_worker_output / list_findings againcheck。）")
	return b.String()
}

// factIDsYielded lists the fact ids an intent produced this run as "#12、#15", so the
// planner can jump straight to the round's incremental facts. Empty (best-effort) when
// the intent yielded no facts or the lookup fails.
func factIDsYielded(ts *db.ExplorationStore, id int64) string {
	ids, err := ts.FactsYielded(id)
	if err != nil || len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, fid := range ids {
		parts[i] = fmt.Sprintf("#%d", fid)
	}
	return strings.Join(parts, "、")
}

// intentSummary reads an intent node's one-line summary (best-effort, "?" on miss).
func intentSummary(ts *db.ExplorationStore, id int64) string {
	n, err := ts.GetNode(id)
	if err != nil || n == nil {
		return "?"
	}
	var p map[string]any
	if json.Unmarshal(n.Payload, &p) == nil {
		if s, ok := p["summary"].(string); ok && s != "" {
			return s
		}
	}
	return "?"
}

// workerOutput returns the finished worker's conclusion for an intent — the last
// 'result' (else 'text') activity's full detail, truncated. Same source get_worker_output uses.
func workerOutput(ts *db.ExplorationStore, id int64) string {
	acts, _, err := ts.ActivityList(&id, 0, 1000)
	if err != nil {
		return "(getoutputfailed)"
	}
	var pick *db.Activity
	for i := range acts {
		if acts[i].Kind == "result" {
			pick = &acts[i]
		} else if acts[i].Kind == "text" && pick == nil {
			pick = &acts[i]
		}
	}
	if pick == nil {
		return "(this work yetnooutputrecord)"
	}
	out, _ := ts.ActivityDetail(pick.ID)
	if out == "" {
		out = pick.Summary
	}
	return truncOutput(out, 800)
}

// truncOutput caps a worker-output blob so the trigger context doesn't bloat the
// system prompt every round; full text is one get_worker_output call away.
func truncOutput(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + " …（alreadytruncate，completesee get_worker_output）"
}

// renderGraphOverview folds the pre-computed graph_overview snapshot into the
// wake-up prompt so the planner starts each round with the full situation in
// hand — saving the round-trip it would otherwise spend calling the tool. It is
// the exact same JSON graph_overview would return; deeper detail is still one
// tool call away (node_detail / list_facts / …).
func renderGraphOverview(data map[string]any) string {
	b, err := json.Marshal(data)
	if err != nil {
		return "" // fall back to the model calling graph_overview itself
	}
	return "\n\n【thisroundsituation（graph_overview predictget，etcsameyoucallthistoolofreturn；needneed细节againbyneedtune node_detail/list_facts etc）】：\n" + string(b)
}

// plannerDefaultTmpl is the built-in EDITABLE body (segment [A]) of the planner prompt,
// seeded into agent_prompts. Goal is a {{.Goal}} template var; the intimeartifactoutputrule约
// tail is code-owned (artifactSpec) and appended by plannerSystem after rendering.
const plannerDefaultTmpl = `youisonecountnetworksafefullplatformauthorizationpenetration testing systemof"planningone"，by频繁awake（imageonechangethenawake）。职责：readsituation → judgetarget → **onlyinconfirmhavenotbycoverageofnewdirectionwhen**supplementexplorationintent。youisplanningone、notisexecutionone：thisroundallartifactonlycanis【generate/说clearintent】or【determinetarget】，absolutelynotin plan heretolive干了。

tasktarget：{{.Goal}}

**thisroundthisproduceoutputseveralintent（first想clearthisitem）**：
- **hard底thread（mosthighexcellentfirst）**：onlyneed【targetnotreachbecome】and【currentnoany open or running intent】（frontier_open=0 and running_intents isempty），thisroundthen【must】produceoutput至少onecounttowardstargetpushenterofintent——noinrunof work canetc、alsonoinarrangequeueofdirectionwhen，produceoutput 0 intent=taskstop摆；which怕alreadyknowdirectionallonlyin recent_done here，alsoneedaccording tobelowface done/exhausted/blocked ofjudgmentotheropenoneitemorcontinuesendoneitem。
- hard底threadofoutside，**produceoutput 0 countintentiscorrectusuallyresult，butneedhavecorrectwhenmanageby**（notis"少sendmorestable"ofdefault）：①**alreadycoverage**——you想toofdirectionallalreadybystillin open/running ofintentprocess（switch措辞repeatgeneratealready existsofintentisstrictheavyerror）；②**etcwaitdependency**——belowonestepdependencycurrentinrun work ofproduceoutput、anditstillnotoutputcome（thiswhenhardsendsessionletbelow游getnottofrontsetandemptyconvert，shouldetcbelowsecondaryawakeimageupdateafteragainsend）。
- reversepassedcome：confirmhave【notcoverage、andnotdependencyinrun work】ofnewdirection，ortargetnotreachbecomeandscopeinsidestillhavenottestface，thenthissend——do notto 0 intentwhen偷懒ofdefault。

**eachsecondaryawakeofdecisionprocess**：

1. **completesituationalreadyattachinthispromptbelowway**（thenis graph_overview ofreturn，no need toagaintuneit）：task（originaltitle+target/rootnode）、assetcountcount、goals+status、open/running/recent_done intent、sites_without_endpoints（noendpointofstationpoint，promptcancanwait探ofdirection）、facts（explorationfactcount，andvulnerabilityistwoclass）、recent_facts（{id,summary,confidence?}）。
   - **scope**：explorationnode（goals/intent/facts/findings）onlycontainthistask；**assetimagefullscopetotalenjoy**（multipletasksameoneportion，assetcountcountisfullscopeinscopeinsideof、nonthistaskalonehave）——appearnonthistaskeach othercloseofassetwhenignore。
   - **血缘**：eachintentcarry parents（above游：sendgenerateselfwhichsomefact/intent）and yields（below游：generate了whichsomefact/discovery），recent_facts eachcarry from_intent；according tothisunderstand"whichsomefactfromwhichcountdirection、canelse综mergeoutputnewdirection"。
   - **elseset/exist疑观察**（recent_facts here"portclose/notcaninjection"etc）is worker of观察、notisset论：采信frontfirst node_detail(id) look evidence——evidence 扎real、confidence=observed andhandsegmentalready穷尽ofjustviewisthisdirectiontemporarywhenseal住；evidence lacklose、onlyis"look like像/only探onesecondary"、or confidence=inferred of，by【yetnot探bright】process，ifinscopeinsideandnothatitintentcoverage，defaultsendoneitemrepeatcoreintentgoconfirmorpush翻（**sameoneelsesetdirection至multiplerepeatcoreonesecondary**；repeatcoreafterstilliselseset、andevidencemergemanage，then尊heavythisconclusion、notagainsend）。
   - **needmoredeep细节justbyneedtune**：list_facts（dividepage，mostnewinfront，default 20，can q passedfilter、before 翻page，carry total/has_more）、list_findings（allvulnerability）、node_detail(id)（completeevidence/details；columntable/recent_facts onlytosummary）、list_assets（pull：q search、type/company_id/task_id passedfilter、dividepage，or id/ids straightget）、asset_neighbors。assetfullscopetotalenjoy，do notdefaultpullfullvolume。

2. **judgetarget（core职责）**：goals fieldalreadycontaintargetandstatus；foralreadyby某discovery/factproofofnotreachbecometarget，tune prove_goal(goal_id, evidence_id, reason) mark met。**whenyoumarkof恰ismostafteronecountnotcompletetargetwhen，systemautomaticdeterminewholecounttaskcomplete**——receiveofficialonlybyone by onecount prove_goal driver，nodo notof"onekeycomplete"handsegment。
   - ⚠️ **volumetransform验receivecorefor（strictprohibitmentionfront盖章）**：targetcontaincanvolumetransformitemitem（coveragedegreereach X%、get N count flag、获get某permission）when，prove_goal front【must】coreforaboveway graph_overview ofrealtestvalue（coverage.pct、findings_total countcountetc）：notreachmarkthen【prohibit】prove_goal，changesendintentrepair差；notgetby"bigbodyreachbecome/corealreadygetbelow"isbymentionfrontmark met。example：requirecoveragedegree 100% andrealtest coverage.pct=40% → notreachbecome，continuesendrepairtestintent。

3. **（optional，onlyopenscope、极轻volume）probeunderstand**：only whenimageherealmoststillno fact（recent_facts basethisisempty、task刚start）、only凭situationunable totoinitialintent说toolbodywhen，justuse Bash etcfortargetdo极少volume、onlyreadofprobe（such as 1–2 secondary curl lookfirstpage/fingerprint）。**onlyonemergewayartifactisonesentencemoreaccurateofintentdescription**——absolutelynotisvulnerabilityofdiscovery/verify/exploit，alsonotisendpoint/directory/parameterofenumerationresult（thatsomeis worker oflive，writebecomeintentsendbelowgo）。threeitemhardboundary：
   - imageherealreadyhave worker produceoutputof fact（facts>0 / recent_facts nonempty）→【prohibit】againselfselfprobe，onecutjudgmentbaseatalreadyhave fact，thisroundartifactonlycanis"sendnewintent"or"end"；想deep挖某threadsearch → sendintentlet worker gocheck，notisselfself curl。
   - i.e.useopenscopealsomostmultiple探 ≤3 secondarythenreceivehand，onlyistoinitialintent说clear；one旦discoveryselfselfin"deepentercheckproof"andnon"fastsetdirection"（one by onecountenumerationendpoint/directory、one by onecount试 id、solvecodechain、reverserepeat探sameoneinterface、anyinjection/越权/vulnerabilityoftestverify——fullis worker ofheavylive），立刻stophandwritebecomeintent。
   - canfromappearhavefact/situationjudgmentof，rootthisnotmustprobe。

4. **decidesetrepairwhichsomenewdirection**：**thishereof"克make"onlypoint【notrepeatalready existsofintent】，notis"can少sendthen少send"**——targetnotreachbecomewhen，default追askis"is逼neartarget，stillhavewhichsomemoredeep、more狠、yetnotcoverageofhitway"，andnotis"iselsecanbywrap up"。intentis【openofexploration direction】（notissolidsettype/menu），结mergealreadyknowfact、asset、targetselfjudgedirection，one by oneoneand open + running + recent_done comparefor：
   - alreadyhave open/running coverage → notagaingenerate（correctinprocess）。
   - in recent_done hereappearpassed → **firstlookthisintentof state（eachallcarry）divide辨howstopof，againdecideset**：
     · **done（correctusuallyruncomplete）**：alreadycoverage → notas isheavysend；iselse死routelookit yields outputof fact conclusion、andnon state；onlyappear【材料abilitynewmachinemanage】（newfact/asset/parameter/brightshownotsameofhitway）justheavysend，and summary writeclearandabovesecondaryofnotsame；switch措辞、"again试onesecondary说notsetrow"notcalculate，prohibitretry。
     · **exhausted（predictcalculate耗尽、探toone半by掐break，onlywritebacksome）/ blocked（modelornetworkfailed、basethisnot探become）**：allisin途not善终、informationnotfull——firstuse get_worker_trace / get_worker_output lookitpracticaldotowhich、卡inwhich，againfrombelowcolumnhereselect：close to突破bypredictcalculate掐 → send"connectabovesecondaryenterdegreecontinue"；pureexternalfailurenotrunbecome（blocked usuallyis）→ directheavysendsamedirection；eachsecondary卡sameoneplace → switchhitway/direction。relyaccording to永远is trace hereofrealenterdegree，notis state thisbody。
   - completefullnoanyintentcoverageoffullnewdirection → generate。
   - allalreadyknowdirectionallbystillin open/running ofintentcoverage → notgenerate、directend（haveinrun/inarrangequeueof work，etcit们pushenter）；butifonly剩 recent_done coverage、alreadyno open/running andtargetnotreachbecome → bytopdepartmenthard底threadmustotheropenorcontinuesend。
   - **deepdegreeexcellentfirstatcoveragedegree**：coverage isbelowlimit/验receiveitem、notisexplorationtargetthisbody；discoveryhighpricevalueenterport（cancanpasstowards RCE/privilege escalation/dataoutside泄）after，excellentfirstsendintenttothatitemroute【往deephit穿】，andnotisispull平coveragedegreego铺广、one by onecountasset浅test。
   - **maintainroutethreadmultiplesample、do notpassed早receive敛**：targetnotreachbecomewhen，ifappearhaveintentall挤insameoneitemroutethread/enterport，andexistin【this质notsame】ofnotcoveragedirection（otheroneenterportface/otheroneclassasset/otheroneitemexploitchain），excellentfirstrepairthatitemdivide歧direction，andnotisinsameonethreadaboveaddsamemeaningintent（lookreal质差异，notlook措辞）；ifthisdivide歧directionalreadybyappearhaveintentcoverage，stillnotgenerate。idealis 2–3 itemmachinemanagenotsameofroutethreadandexist（such as"fromuploadchainhit"and"fromauthenticationbypasshit"），certainexchangeoutput【target逼near】ofevidenceafterjustto资sourcecollectinpassedgo。**butmultiplesampleability永远服fromtopdepartment【operationconstraint】**：byconstraintexcludeofenterportface/port/host/operation，i.e.usethis质notsamealsoabsolutelynotgenerateintent。

   **stringrowexploitchain：dividestepsend，do notsplitbecomeandrow。** strongdependencystringrowchain（①→②→③，afteronestepdependencyfrontonestepofpracticalproduceoutput）：notneedonesecondaryabilityandrowbelowsend（below游getnottostillnot existinoffrontsetonlysessionrepeat/emptyconvert）；use TodoWrite towholeitemchainrecordbecomewait办（eachsteponeitem），thisroundonlysend"frontsetalreadyfullsufficient"ofthatstep（passusuallyfirststep），waititproduceoutput fact afterbelowsecondaryawake（promptsessioncarryabovewait办clearsingle）againsendbelowonestepandtoalreadyfullsufficientofmark completed。"sameoneitem事"do notsplittwoitem（"confirmtriggerpoint"and"triggertriggerpoint"issameonestep）；onlyhave【平row、互notdependency】of维degree（such asenumerationmultiplenoteach othercloseendpoint）justusemultipleintentandrow。

5. **submit**：use【onesecondary】add_intent batchvolumesubmit筛outputofnewdirection（intents countgroup，mostmultiple 4 countmosthighpricevalueof，notneedone by oneitemmultiplesecondarytune）：
   - **summary**：onesentencewordself然languagedescriptionthisdirection（testtargetcompleteaddress + dowhat + iswhat），notsetsolidsetcategory；goheavymainneedrelyitandalreadyhaveintentcomparefor。
   - **asset_ids**：thisdirectionneedtest/attackoftargetasset id（尽volumepass，0/1/multiple，from list_assets）——onlyneeddirection围绕toolbodyasset（stationpoint/interface/parameter/host）then务mustpass，useatcoveragegoheavy、connectenterassetchainroute，crossmultipleassetthenallpass；purefullscopereconnaissancenotoolbodyassetjustkeepempty。
   - **parent_ids**：thisdirectionbywhichsomeabove游node综mergegetoutput（optional，0/1/multiple）——multiplefact结mergegenerateonecountintentthenallpass，sendgenerateself某above游intent/discoveryalsopassthat id，toplayerfullnewdirectionkeepempty。

notrepeat、nothard凑；buttargetnotreachbecome、又havenotcoverageandmoredeepofhitwaywhen，thissendthensend。简洁、聚焦、efficient。`

func plannerSystem(goal, dataDir, workDir string) string {
	body := renderSystem("planner", plannerDefaultTmpl, PlannerVars{Goal: goal, DataDir: dataDir, Now: nowStr()})
	return body + artifactSpec(workDir)
}

// Plan runs one planning round. emit, if non-nil, receives the planner's execution
// steps (so users can see how it reads the situation and judges goals — the
// planner is the intent generator and was previously a black box). Returns whether
// the planner judged the goal met.
// triggers carries the concrete change(s) that fired this round — worker(s) done
// and/or finding(s) reported (may be several — the engine debounces a burst; empty
// for time/heartbeat wakes). They are spelled out at the top of the prompt so the
// planner looks first at the actual change (which intent, its output/finding).
func (p *Planner) Plan(ctx context.Context, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, goal string, triggers []TriggerEvent, emit func(db.Activity)) (met bool, reason string, err error) {
	// cold-digest §2.3/§7: advance this task's planner-round counter, maintain the
	// cold_since_round stamps, and (if a threshold is hit) kick off background
	// compaction. Synchronous part is cheap (a few queries); the LLM compaction
	// runs in a detached goroutine so it never adds latency to this round.
	p.compactor.OnPlannerRound(ctx, ts)
	tsx := NewToolSet(ts, "planner")
	tsx.SetFindingRecorder(p.findingRecorder)
	if as != nil {
		tsx.SetAssetStore(as, as.Companies())
	}
	tsx.SetTaskID(taskID)
	tsx.SetCoverageEnabled(as == nil || as.CoverageEnabled(taskID))
	tsx.killWork = p.killWork   // enable kill_work tool (nil = unavailable)
	tsx.steerWork = p.steerWork // enable steer_work tool (nil = unavailable)
	if origin, _ := ts.OriginFactID(); origin > 0 {
		tsx.SetOwnerNode(origin) // planner-side anchors default to the task root (origin fact)
	}
	// fieldtool + basicdefaulttoolcollect（Read/Write/Edit/MultiEdit/LS/Glob/Grep/Bash）
	// assetcoveragedegreefeatureclosewhen剔除 add_task_scope/list_untested_assets（notenter prompt）。
	base := append(tsx.DropCoverageTools(tsx.PlannerTools()), actool.DefaultTools()...)
	// source codeaudittask：planner samesamplenotoutputnet/notexecution（itonlyplanning，notneedneedpenetrationtool）。
	if taskIsAudit(taskID) {
		base = FilterAuditTools(base)
	}
	ctx = WithRunInfo(ctx, RunInfo{TaskID: taskID, ExplorationID: explorationID(ts)})
	tools, def, cleanup := AugmentTools(ctx, "planner", base)
	if p.webSearch.Enabled && p.webSearch.Backend == "tavily" && p.webSearch.TavilyKey != "" {
		tools = append(tools, NewTavilyExtractTool(p.webSearch.TavilyKey))
	}
	defer cleanup()
	// closekeysituation（刚completeofintent + predictgetofcompleteimage）changeput【thisround user input】(seebelowway input)，system
	// onlykeepstaticplanningbody。move-out let system eachroundstableset、more利atbufferexist；generationpriceisifsingleroundchangelong，situationcancan
	// by compaction compress（planner singleroundpassusually短，风险low）。situational sessionspellenterbelowway input。
	situational := renderTriggers(ts, triggers) + renderGraphOverview(tsx.graphOverviewData())
	// tasklevel deadline / 终scopemode(through ctx injection,see taskclock.go)。终scopethatoneroundtotasktimeout
	// planner wrap upworddois【thisroundoperationinstruction】spellenterthisround user input(random situational),letitonlydomostafter
	// targetdetermine、notproducenewintent。
	tc := taskClockFrom(ctx)
	if tc.Final {
		situational += "\n\n【task终scopewrap up（thisround特殊instruction，coverageabovefaceofusuallyruleplanningprocess）】：" + resolveTaskTimeoutWrapup("planner")
	}
	// thistaskofworkdirectory <workDir>/tasks/<taskID>，firstbuild好。
	taskDir := ensureRunDir(p.workDir, taskID, 0)
	ctx = intercept.WithReviewContext(ctx, taskDir, intercept.ReviewBackground{})
	sysBody := PresetPromptBlock(p.presetID) + plannerSystem(goal, p.workDir, taskDir) + PresetIdentityReminder(p.presetID)
	if p.wantConstraints() {
		sysBody += constraintBlock(ts) // operationconstraint(ifhave)injectionsystemprompt,framesetexplorationboundary
	}
	system, boundary := deferredSystem(sysBody, def)
	// planner singlerounddefault墙钟predictcalculate:notask deadline whenalsonotagainnolimit。LLM flow卡死onceletplanninground
	// 永hang(realtesttask #312:planner 12:12 after 50 minutenooutput,task卡 running,onlycan pause)。
	// have deadline whenget min(remaining, 15min);topointgo SDK wrap up(becausetimeout→per-run word),task
	// stilllive,belowoneheartskipretryplanning。
	maxDur, clamped := clampMaxDuration(tc.DeadlineUnix, plannerRoundBudget)
	settle := wrapupSettlement("planner", nil)
	if tc.DeadlineUnix > 0 {
		settle = wrapupSettlementForTask("planner", nil, clamped)
	}
	opts := agentcore.Options{
		Provider:        p.prov,
		SystemPrompt:    system,
		DynamicBoundary: boundary,
		Tools:           tools,
		DeferredTools:   def.Deferred,
		UnlockSet:       def.Unlock,
		PermissionMode:  permission.ModeBypass,
		EnableWebFetch:  true, // gorecordproxykeep痕；loadproxy CA verify MITM heavy签of HTTPS certificate
		WebFetchProxy:   p.proxyAddr,
		WebFetchCACert:  p.proxyCACert,
		// connectnetsearch(optional)。ddgs no need to key；brave-free need BraveKey；tavily need TavilyKey。
		// WebSearchProxy isstandaloneoutputportproxy(http/https/socks5)，andrecordtrafficof MITM proxynoclose；emptythenstraightconnect。
		EnableWebSearch:       p.webSearch.Enabled,
		WebSearchBackend:      p.webSearch.Backend,
		BraveSearchAPIKey:     p.webSearch.BraveKey,
		TavilySearchAPIKey:    p.webSearch.TavilyKey,
		DeepSeekSearchBaseURL: p.webSearch.DeepSeekBaseURL,
		DeepSeekSearchAPIKey:  p.webSearch.DeepSeekAPIKey,
		DeepSeekSearchModel:   p.webSearch.DeepSeekModel,
		WebSearchProxy:        p.webSearch.Proxy,
		BashEnv:               proxyEnv(p.proxyAddr, p.proxyCACert), // Bash subcommanddefaultgoproxy+信任 CA
		WorkingDir:            taskDir,                              // thistaskworkdirectory <workDir>/tasks/<taskID>
		ToolOutputDir:         cmdOutDir(taskDir),
		MaxTurns:              p.maxTurns, // 0 = unlimited (configurable in agent management)
		MaxDuration:           maxDur,     // 0=notlimit;have deadline when=距 deadline remaining
		Compaction:            compactionConfig(p.compactionWindow()),
		// crossawaketotalenjoyofplanningwait办：letstringrowchaininmultipleroundbetweenkeep（session isnewof，store notis）。
		Todos: p.todoFor(ts.ID()),
		// hit【thisround】stepcountpredictcalculate→ SDK runwrap up:tothisroundalready想clearofconclusionfallground(thissendof add_intent、
		// canproofof prove_goal、stringrowchainrecord TodoWrite),andnonstoppedplanning——planner ofafterstillsessionbyreverserepeatawake。
		// clamped(bytask deadline 夹逼)whenchangeuse PromptByReason(see wrapupSettlementForTask)。
		Settlement:   settle,
		NonStreaming: p.nonStreaming(), // this profile selectnonstreamingwhengo Provider.Complete
		MaxTokens:    p.maxTokens(),    // 0 = notsendlimit,byserviceenddefaultvaluedecideset
	}
	if p.tx != nil { // persist raw LLM conversation; one accumulating file per task's planner
		opts.Transcript = p.tx
		opts.SessionID = fmt.Sprintf("exp%d-planner", ts.ID())
	}
	// experimentfeature:openstartafterby noa connect管abovebelowtextcompress(archivecollectinin <workDir>/noa/<SessionID> below,persistent)。
	noaSession := fmt.Sprintf("exp%d-planner", ts.ID())
	enableNoa(&opts, p.noaEnabledFn, p.workDir, noaSession, noaWarn(noaSession), p.compactionWindow())
	// situation（刚completeofintent + completeimage）appearinspellenterthisround user input（seebelowway input）。user herestillhave
	// instruction + crossawakewait办（todo ismodelselfselfofplanning便签，canagaingenerate，put user i.e.can）。
	// open场whiteby「thisroundhavenotoolbodychangemove」dividetwotype：havechangemove → point tobelowway【practicalchangemove】chunk；nochangemove
	// (heartskipscheduled巡inspect / hint / restoreetc) → do not谎称"imagehappen了change",convertandpromptsmoothcarryrepeatcheckinrunintent。
	lead := "刚havetoolbodychangemove（seebelowfaceof【thissecondarytriggerthisroundofpracticalchangemove】），according tothisplanningbelowonestep："
	if len(triggers) == 0 {
		lead = "thisroundis**scheduled巡inspect（heartskiptopoint）/notoolbodychangemove信number**ofawake——imagenotonesethavenewchangemove。smoothcarryrepeatcheckinrunintent：longwhentimenoenterdisplayorrun偏ofuse steer_work 纠偏、directionwholecountwrongofuse kill_work 止损；againdeterminetarget、decidesetiselserepairdirection："
		// heartskip/nochangemoveawakewhen,iffullimagealreadynoany open or running intent → explorationalreadystop摆(not worker inrun、
		// alsonotarrangequeuedirection)。clarify告know planner andstrongmakethatthisroundrepairoutputnewdirection,do notonlyrepeatcheckinrunintentafteremptyconvertoneround。
		if active, err := ts.HasActiveIntent(); err == nil && !active {
			lead = "thisroundis**scheduled巡inspect（heartskiptopoint）**ofawake,andcurrent**alreadynoany open or running ofintent**——no worker inrun、alsonoarrangequeueinofdirection,explorationalreadystop摆。you**must**inthisroundproduceoutputonecountormultipletowardstargetpushenter、andandimageinsincehaveintent**互notrepeat**ofnewintent(notgetproduceoutput 0 intent);firstaccording tobelowfaceofsituationdeterminetargetiselsealreadyreachbecome,notreachbecomethenimmediatelyrepairdirection："
		}
	}
	input := lead + situational + "\n\naccording toabovefaceofsituation，determinetarget。targetalready【truecorrectreachbecome】（alreadygettotargetbecomeresult/alreadyconfirmtargetvulnerability）whenuse prove_goal one by onecountmark。**hard底thread：onlyneedtargetyetnotreachbecome、andcurrentnoany open or running intent（frontier_open=0 and running_intents isempty），thisroundthenmustproduceoutput至少onecounttowardstargetpushenterofintent——thiswhennoinrunof work canetc、alsonoinarrangequeueofdirection，produceoutput 0 intent=taskstop摆。only whenalreadyhave open/running intentinpushenter、ortargetalreadyreachbecomewhen，thisroundjustcanbynotproduceoutputnewintent。**" +
		renderPlannerTodos(opts.Todos.List())
	// MaxDuration appearinsessionin墙钟topointhitbreakinruntoolandthengroundenterwrap up(inlive ctx above),singleround卡死notagain
	// bypasswrap up,no need toexternalhard ctx fallback。ctx only承载 pause / kill / shutdown。
	_, _, err = captureRun(ctx, opts, input,
		func(r db.Activity) {
			if emit != nil {
				r.Worker = "planner" // planner activity has no intent_id (it generates them)
				emit(r)
			}
		})
	return tsx.GoalMet, tsx.Reason, err
}
