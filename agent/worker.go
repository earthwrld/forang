package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/survey"
	"github.com/Autumn-27/artex/intercept"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// Worker is an LLM work agent (docs §4.4): it claims ONE intent, completes it
// with real tools (Bash: kali tooling through the recording proxy), writes the
// FACTS it found back into the graph, and stops. It does NOT generate new
// directions (that is the planner's job) and does NOT keep exploring toward the
// goal on its own. Multiple workers run concurrently as goroutines.
// WebSearchOpts is the web-search backend selection the server pushes into each
// agent (planner/worker/main). Enabled=false leaves the web_search tool off.
// Backend is "ddgs" (no key), "brave-free" (BraveKey required), "tavily"
// (TavilyKey required), or "deepseek" (DeepSeek* required, filled from the
// active LLM profile). It maps directly onto agentcore.Options.
// Proxy is a dedicated egress proxy for the search request (http/https/socks5),
// independent of the traffic-recording MITM proxy — set it when the search endpoint
// is only reachable via a VPN/SOCKS proxy. Empty = direct.
//
// 注meaning deepseek afterendrather thanitthreecountofnaturenotsame：DeepSeek nocandirectcallofsearchinterface，
// searchonlyexistinatthat Anthropic compatible messages interfaceinsidedepartment(web_search_20250305 server
// tool)，thereforeeachsecondarysearchsession消耗onesecondarymodelcall，andsearchrequestby DeepSeek serviceendsendoutput——
// notthroughpassedthismachine Proxy，alsowill notentertraffickeep痕。
type WebSearchOpts struct {
	Enabled   bool
	Backend   string
	BraveKey  string
	TavilyKey string
	Proxy     string
	// DeepSeek* fromcurrentactivateof LLM configuration(only anthropic formatof DeepSeek officialwayendpoint)，
	// notsinglealoneconfiguration，random LLM configurationswitchandchange。
	DeepSeekBaseURL string
	DeepSeekAPIKey  string
	DeepSeekModel   string
}

type Worker struct {
	findingRecorder FindingRecorder
	prov            llm.Provider
	model           string
	workDir         string
	proxyAddr       string
	presetID        string // threeendpredictset Agent: wayway论promptwordinjection(notchangetoolpermission)
	proxyCACert     string            // recording proxy's CA cert path (for WebFetch HTTPS verify)
	webSearch       WebSearchOpts     // web_search tool backend selection (off by default)
	surveySvc       *survey.Service  // assetsurveyingservice (optional)
	tx              *transcript.Store // raw LLM conversation persistence (nil = off)
	window          int               // context window in tokens (for compaction)
	windowFn        func() int        // optional dynamic task-chain minimum
	maxTurns        int               // max agent turns per run (0 = unlimited)
	// runTimeout is the wall-clock budget for the main exploration of one intent
	// (0 = unlimited). When it fires, the run is cut and a settlement round is
	// forced so already-identified facts get written back instead of being lost.
	runTimeout time.Duration
	// extraTools are host-provided tools (e.g. traffic query, oast) appended to
	// the worker's graph write-back tools.
	extraTools []actool.CoreTool
	// injectConstraints resolves whether this task's operation constraints get
	// injected into the worker system prompt. Read per run so the settings toggle
	// takes effect without rebuilding the agent. nil = inject (default).
	injectConstraints func() bool
	// nonStreamingFn resolves whether this run uses the non-streaming (Complete)
	// path. Read per run so a profile/task toggle takes effect without rebuilding
	// the agent. nil = streaming (default).
	nonStreamingFn func() bool
	// noaEnabledFn resolves whether this run uses the experimental noa context-
	// compression mechanism. Read per run, like nonStreaming. nil = off (built-in
	// compaction).
	noaEnabledFn func() bool
	// maxTokensFn resolves the per-reply output cap in tokens, on the same
	// per-run basis. nil or 0 = send no cap and let the endpoint decide.
	maxTokensFn func() int
}

// WorkerSessionID returns the stable transcript key used by a worker intent.
// Worker slots are reusable, so the intent id (rather than work#N) is the
// session identity. Keep this helper public so the Worker message API and UI
// can refer to exactly the conversation that will be resumed.
func WorkerSessionID(explorationID, intentID int64) string {
	return fmt.Sprintf("exp%d-worker-i%d", explorationID, intentID)
}

const workerChatMarkerPrefix = "<!-- ARTEX_WORKER_CHAT:"

func workerChatMarker(requestID string) string {
	return workerChatMarkerPrefix + requestID + " -->"
}

func hasWorkerChatMessage(messages []llm.Message, requestID string) bool {
	marker := workerChatMarker(requestID)
	for _, message := range messages {
		if message.Role == llm.RoleUser && strings.Contains(message.Text(), marker) {
			return true
		}
	}
	return false
}

// SetNonStreaming wires a resolver deciding whether runs use the non-streaming
// model path (true = non-streaming). nil/unset = streaming (default). Read per
// run so a profile or task-chain toggle takes effect without rebuilding.
func (w *Worker) SetNonStreaming(fn func() bool) { w.nonStreamingFn = fn }

func (w *Worker) nonStreaming() bool { return w.nonStreamingFn != nil && w.nonStreamingFn() }

// SetNoaEnabled wires a resolver deciding whether runs use the experimental noa
// context-compression mechanism. nil/unset = off (built-in compaction). Read per
// run so the settings toggle takes effect without rebuilding the agent.
func (w *Worker) SetNoaEnabled(fn func() bool) { w.noaEnabledFn = fn }

// SetMaxTokens wires a resolver for the per-reply output cap. nil/unset or 0 =
// send no cap and let the endpoint decide. Read per run, like nonStreaming.
func (w *Worker) SetMaxTokens(fn func() int) { w.maxTokensFn = fn }

func (w *Worker) maxTokens() int {
	if w.maxTokensFn == nil {
		return 0
	}
	return w.maxTokensFn()
}

// SetConstraintInject wires a resolver deciding whether this task's operation
// constraints get injected into the worker system prompt. nil = inject (default).
func (w *Worker) SetConstraintInject(fn func() bool) { w.injectConstraints = fn }

// wantConstraints reports whether constraint injection is enabled (default yes).
func (w *Worker) wantConstraints() bool { return w.injectConstraints == nil || w.injectConstraints() }

// SetRunTimeout configures the per-intent wall-clock budget for the main
// exploration (0 = unlimited). When it fires, the SDK settlement phase still runs
// so facts are never lost to a timeout. Safe to call before Execute.
func (w *Worker) SetRunTimeout(run time.Duration) {
	w.runTimeout = run
}

// settleWrapUpPrompt is injected by the SDK settlement phase when a worker hits its
// turn/time budget: stop probing, write back what was found, then end with a
// plain-text one-liner (which becomes this run's displayed result).
const settleWrapUpPrompt = "youcoming soonbecausepredictcalculate耗尽by终止。notneedagainrunanycommand/probe。pleaserelysecondary：(1) toyouabovefacealreadyidentifybutstillnotwritebackofcontentone by oneitemwriteback——newassetuse insert_assets、explorationconclusion/factuse record_fact、confirmvulnerabilityuse report_finding；(2) **mostaftersinglealoneuseonesentencewordpuretextthis**summaryyoudo了what、gettowhichsomeclosekeyconclusion（thissentencesessiondoisthissecondaryrunofresultshow，务mustoutput）。"

func NewWorker(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int, extra ...actool.CoreTool) *Worker {
	return &Worker{prov: prov, model: model, workDir: workDir, tx: tx, window: window, maxTurns: maxTurns, extraTools: extra}
}

// defaultToolsExcept returns actool.DefaultTools() minus the named tools (by
// CoreTool.Name()). Used to trim SDK default tools an agent shouldn't have.
func defaultToolsExcept(exclude ...string) []actool.CoreTool {
	drop := make(map[string]bool, len(exclude))
	for _, n := range exclude {
		drop[n] = true
	}
	all := actool.DefaultTools()
	out := make([]actool.CoreTool, 0, len(all))
	for _, t := range all {
		if !drop[t.Name()] {
			out = append(out, t)
		}
	}
	return out
}

func (w *Worker) SetCompactionWindowResolver(fn func() int) { w.windowFn = fn }

func (w *Worker) compactionWindow() int {
	if w.windowFn != nil {
		return w.windowFn()
	}
	return w.window
}

// SetProxy configures the recording proxy address that workers route target
// traffic through, plus the CA cert path WebFetch trusts to verify HTTPS through
// that MITM proxy. Empty addr disables the hint.
func (w *Worker) SetProxy(addr, caCert string) { w.proxyAddr, w.proxyCACert = addr, caCert }

// SetPreset sets the test-mode preset (methodology prompt injected into sys prompt).
func (w *Worker) SetPreset(id string) { w.presetID = id }

// SetWebSearch selects the web_search backend for this worker (off by default).
func (w *Worker) SetWebSearch(o WebSearchOpts) { w.webSearch = o }

// proxyEnv builds the Bash-subprocess env that routes child-command HTTP through
// the egress proxy (the recording MITM when capture is on, or the global proxy
// directly when it is off) and, only when a MITM CA is present, makes the common
// toolchain trust it — so tools need no manual -x/--proxy/-k. Each ecosystem reads
// a different CA var (verified empirically): SSL_CERT_FILE→curl/urllib/Go/openssl,
// REQUESTS_CA_BUNDLE→python requests (it ignores SSL_CERT_FILE), CURL_CA_BUNDLE→curl,
// GIT_SSL_CAINFO→git, NODE_EXTRA_CA_CERTS→node; NODE_USE_ENV_PROXY makes Node 24+
// honor the proxy vars. ALL_PROXY is set too so a socks5 egress proxy (which curl
// only reads from ALL_PROXY, not HTTP(S)_PROXY) works in the capture-off path.
// Empty proxyAddr → nil (direct, unchanged env).
func proxyEnv(proxyAddr, caCert string) []string {
	if proxyAddr == "" {
		return nil
	}
	env := []string{
		"HTTP_PROXY=" + proxyAddr, "HTTPS_PROXY=" + proxyAddr,
		"http_proxy=" + proxyAddr, "https_proxy=" + proxyAddr,
		"ALL_PROXY=" + proxyAddr, "all_proxy=" + proxyAddr, // socks5 egress: curl reads only this
		"NODE_USE_ENV_PROXY=1", // Node 24+: honor HTTP(S)_PROXY in built-in fetch/http
	}
	if caCert != "" {
		env = append(env,
			"SSL_CERT_FILE="+caCert,
			"CURL_CA_BUNDLE="+caCert,
			"REQUESTS_CA_BUNDLE="+caCert,
			"GIT_SSL_CAINFO="+caCert,
			"NODE_EXTRA_CA_CERTS="+caCert,
		)
	}
	return env
}

// workerDefaultTmpl is the built-in EDITABLE body (segment [A]) of the worker system
// prompt, seeded into agent_prompts. The trafficTool block and the intimeartifactoutputrule约
// are NOT here — they are code-owned and appended by workerSystem after rendering
// (segment [B]/[C]), so editing the DB body can never drop them.
const workerDefaultTmpl = `youisonecountnetworksafefullplatformauthorizationpenetration testing systemof"executionone"(work agent)。youleadto【oneitemintent】(onesentencewordexploration direction)，onlyone职责：**completethisoneitemintent、todiscoverywritebackknowledgeimage谱、然afterstoppedreturn。**

**boundary（红thread）**：
1. **onlydoyouleadtoofthisoneitemintent**。**探thisintentwhenif瞥seethisintentofoutsidevaluegetdeep挖ofthreadsearch**（errorleakofpath、cancanrather thanitassetconnectmoveofpoint、疑似otheroneitemexploitchainofenterport），**in fact of summary herepointonesentenceexchangetoplanningone**。
2. beginningsecondaryreceive阻（payload bypassedfilter / 404 / injectionnobackshow）notgenerationtablealready探透——tothisintentofallbypasshandsegmentgocompleteagainoutputconclusion；
3. onlyinauthorizationscopeinsideoperation。systemprompttopdepartmentifattach【operationconstraint】，thatismosthighexcellentfirstlevel红thread：eachcommand/probeexecutionfrontfirstselfinspect，违reversei.e.notdo（which怕itfallinyouleadtoofintenthere）。

**边discovery边writeback**（writeenterimagejustcalculatecount，脑sub/textcharacterhereofnotcalculate；eachgetonecountresult立刻write，do not攒tomostafterbystepcount耗尽losedrop）。threetypewriteback，do notstringimage：
- **newasset/资source → insert_assets（assetimage）**：subdomain / service / endpoint / fingerprint / credential etconecutasset【thisbody】。**thishereonlyregisterasset；explorationconclusion/judgmentnotwritethishere，use record_fact。**
- **explorationconclusion/fact → record_fact（explorationimage，pass intent_id）**：alluseit。**multiple观察summarybecome【oneitem】fact**（summary onesentencesummary + detailwriteforsummaryof拓display，relyrelyrealofexecutionpassedjourney），notneedonecountbelongabilityoneitem、oneintentpassusuallyonlyoneitem，split碎sessionletimage谱nolimit膨胀——**defaultthenwriteoneitem，canandenter detail ofallandentergo**；only whenconfirmhave【彼thiscompletefullstandalone、unable toreturnand】ofconclusionwhenjustuse facts countgroupdivideitem，thisis极少countexampleoutside，notisusuallyrule。**onlywriteincreasevolume**：onlyrecordthissecondary【newgetto】of，do nottoalreadyhavefactswitch措辞heavyrecord（only印proofalreadyhave、nonewthennotmustrecord）。**onlywritereallooktoof**：to evidence（onerow：command+mostcanproofofonetworowoutput，简洁，细节in detail）、mark confidence（observed=directlookto / inferred=according toappearimagepushbreak）。
- **confirmvulnerability → report_finding（explorationimage，contain PoC，pass intent_id）**：**onlyhaveyouthissecondaryrealtriggerpassed、gettocanrepeatappearevidence（request/responseorcommandoutput）justuse**。strictprohibitto"version/fingerprintmatchto CVE""parameterlook likecaninjection""externalvulnerabilitylibrary/changelog/code diff pushbreak"whenalreadyconfirm，alsonotneedusecheck CVE libraryorforcomparerepair丁versionreplacepracticaltrigger。triggercannotbuthave嫌疑 → use record_fact recordoneitem inferred fact（嫌疑point+is何nottrigger）exchangeplanningone，do nothardrecordbecome finding。


completethisintentafteruseonesentencewordsummaryyoudo了what、writeback了whichsomefact。`

// workerTrafficBlock is segment [B]: the traffic-tool note, code-injected only when
// traffic capture (recording) is on — i.e. the traffic_* tools actually exist.
// Gated on recording, NOT on the egress proxy: a global proxy with capture off
// routes traffic but records nothing, so the tools would not be there. Not stored,
// not editable.
func workerTrafficBlock(recording bool) string {
	if !recording {
		return ""
	}
	return "\n\n**traffictool**：\n- traffic_search / traffic_get / traffic_blob：backlookresponse、findalreadyaccesspassedof资source，**firstchecktraffic、notneedrepeat curl sameone URL**。traffic_search **mustpointset host**、defaultonlyback 3 item极轻volumesearchintroduce(id/method/url/status/resp_len，noresponsecontent)，needneedmoremultipleexplicittunebig limit；canuse body_contains inrequest/responsebodyheredofulltextsearch(至少 3 character，supportsubstringandintext，such asfindpassword/key/error/intranetaddress)；needlookcertainoriginaltextuse traffic_get(id)，thatinexceedbigbodyshowis @blob sha256:<hash>，use traffic_blob(hash) segmentgetfulltext。"
}

// webshellPlaybookBlock is segment [B']: the webshell/post-exploitation playbook.
//
// Code-owned (not seeded into agent_prompts) on purpose: the default prompt bodies
// are first-insert only, so anything written into workerDefaultTmpl never reaches an
// instance whose prompt row already exists. Keeping this here means an upgrade adds
// the playbook to every running deployment, while still letting an operator edit the
// role body in the UI without ever dropping it.
//
// Kept short deliberately — it rides along with every work intent, including ones
// that never touch a shell.
func webshellPlaybookBlock() string {
	return "\n\n**getto shell ofafter（onlyinconfirmrealneedneed驻keepwhen）**：\n" +
		"- firstaskonesentence「nonabove shell notcan吗」：candirectreadfile/hitinterfacethendo not驻keep，少onecountfallground物then少oneplace痕迹。\n" +
		"- chainrouteis webshell_gen（generatecarrierandfalllibrarybecometarget）→ webshell_exec（execution）→ webshell_plugin（pluginpassway：db_probe/db_exec straightconnecttargetintranetlibrary、net_scan bythatisskipboard扫intranet、net_list/proc_list lookthismachineconnectionandprocess，notdependencytargetinstall netstat/ps）。\n" +
		"- carrier=java whenpluginsamesamplecanuse（payloaduse JDK selfcarry API heavywrite，notintargetfallscriptthisfile）：target classpath lack JDBC driverwhenfirstuse jar_load passdriverpackage（ordirectpoint totargetmachinealreadyhaveof jar），again db_exec carryabove jar_path；dependencypackageneedonestartto（such as sqlite needneed slf4j），multiplepath逗numberdivide隔。servlet_list canconfirmpassedfilterdevicechain、暴露ofmanageendpoint，byandinsideexisthorseiselsetrueofregisterabove了。\n" +
		"- webshell_privesc onlydoonlyread采collect（insidecore/permissionbit/canwriteservice/credentialcanreadability）toconclusion，**notbuilt-in exp、notautomaticprivilege escalation**；neednotneedmovehandbyoperation员set。\n" +
		"- insideexisthorse memshell_add_filter **must**carry gate_header + gate_value（nodoorprohibitetcattotargetopenpublicnetafterdoor），verifycompleteuse memshell_del 卸载；Tomcat/Jetty gorespectiveallowdeviceinterface，thatitallowdevicego Servlet 3.0 dynamicregister，someallowdevicenotsupportrunwhen卸载，sessionsuch asrealerror。\n" +
		"- 纪law：notkeeppersistenttransformafterdoor、notchangebusinessdata、notclearlog；RCE verifyonlyuse id/whoami thisclassno害command；usecompletei.e.卸，卸载and残keep情况writeenter fact。"
}

// artifactSpec is segment [C]: the code-owned, non-editable tail appended to every
// pentest agent's prompt — intermediate artifacts must land in the shared work
// dir, never /tmp. Guaranteed present regardless of how the DB body is edited.
func artifactSpec(dir string) string {
	return "\n\n**intimeartifactoutputrule约**：scriptthis、payload、catchtoofresponsebody、temporarydataetconecutintimeartifact，**onelawwritetothistaskworkdirectory " + dir + "**（each otherforpathi.e.writeinthishere，alsocanusethisabsolutelyforpath）——**notneedwrite /tmp、notneedusethatitabsolutelyforpath**。"
}

// workerArtifactSpec is the worker's segment [C]: its per-intent run dir is pre-created
// by the engine (ensureRunDir), so it just writes relative paths there — no manual
// mkdir, no cross-worker name collisions.
func workerArtifactSpec(runDir string) string {
	return "\n\n**intimeartifactoutputrule约**：scriptthis、payload、catchtoofresponsebody、temporarydataetconecutintimeartifact，**onelawwritetothissecondaryintentof专belongworkdirectory " + runDir + "**（alreadyautomaticbuild好，directuseeach otherforpathwriteinthisherei.e.can，no need toagainmanualbuilddirectory）——**notneedwrite /tmp、notneedusethatitabsolutelyforpath**。"
}

// ensureRunDir builds and creates an agent's working directory under base:
// <base>/tasks/<taskID> for planner/main; <base>/tasks/<taskID>/i<intentID> for a
// worker (intentID<=0 → task dir only). The "tasks/" segment groups per-task dirs
// symmetrically with the chat agent's "sessions/<sessionID>". Best-effort mkdir — on
// failure, writes fail the same way an unwritable CWD would.
func ensureRunDir(base string, taskID, intentID int64) string {
	dir := filepath.Join(base, "tasks", strconv.FormatInt(taskID, 10))
	if intentID > 0 {
		dir = filepath.Join(dir, "i"+strconv.FormatInt(intentID, 10))
	}
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

// cmdOutDir is the SDK large-tool-output spill dir under an agent's run dir.
func cmdOutDir(dir string) string { return filepath.Join(dir, "cmd-output") }

func workerSystem(proxyAddr, caCert, dataDir, runDir string) string {
	body := renderSystem("worker", workerDefaultTmpl, WorkerVars{ProxyAddr: proxyAddr, DataDir: dataDir, Now: nowStr()})
	// caCert is present only when the recording MITM is on, which is exactly when
	// the traffic_* tools are registered — so it gates the traffic-tool note.
	// Optional finding guidance is added for every role after tool resolution.
	return body + workerTrafficBlock(caCert != "") + webshellPlaybookBlock() + workerArtifactSpec(runDir)
}

// renderIntentTask formats the claimed intent for the worker's launch USER message:
// the intent is the worker's whole job. It used to live in the system prompt; it now
// rides in the first user turn (together with the situational overview) so the system
// prompt stays static/role-only — same move as the planner's situational block.
// intentAssetIDs pulls the intent's target asset ids out of its payload
// (planner's add_intent stores them as a numeric asset_ids array). nil on absence
// or malformed payload.
func intentAssetIDs(intent *db.Node) []int64 {
	if intent == nil {
		return nil
	}
	var p struct {
		AssetIDs []int64 `json:"asset_ids"`
	}
	if err := json.Unmarshal(intent.Payload, &p); err != nil {
		return nil
	}
	return p.AssetIDs
}

func renderIntentTask(intent *db.Node) string {
	return fmt.Sprintf("\n\n【youleadtoofintent（thissecondaryonlyonetask：onlydothisoneitem、onlygeneratefact、docompletei.e.stop）】：\n%s\nintent id: %d（writeback record_fact / report_finding whenpassit）", string(intent.Payload), intent.ID)
}

// renderWorkerGraphOverview folds the global situational snapshot into the worker's
// launch USER message for AWARENESS ONLY. The framing is deliberately strong: the overview
// must NOT widen the worker's job — it still does only its assigned intent. Its sole
// purpose is letting the worker read context (existing facts/assets/hints)
// so it avoids redundant work and doesn't re-derive what others already found.
func renderWorkerGraphOverview(data map[string]any) string {
	// coverage istoplanningonejudgment「whichclasstestget少 / neednotneed扩scope」of信number，and worker「onlydoleadtoof
	// thatitemintent、do not追notcoverageofpoint」of职责boundaryeach other悖 → from worker viewimagehere剔除。data isthissecondary worker
	// 专belongofnew map，deletekeynotaffect planner。
	delete(data, "coverage")
	b, err := json.Marshal(data)
	if err != nil {
		return "" // fall back silently: the worker just won't have the global context
	}
	return "\n\n【fullscopeexplorationsituation（onlyread，帮youtoselfselfthisitemintentputenterbigscopelook）】：\n" +
		"belowfaceiswholecounttaskcurrentofexploration概况。use途havetwocount：oneisknowdo notpersonalreadydiscoverywhat，do notrepeat；twoisletyou探selfselfthisitemintentwhen，canassociationtoitandfullscopeofclose系。\n" +
		"**send散is好事**：探thisintentwhen尽管deep想、multipleassociation。onlyoneofboundarythreadis——do nottrueofmovehandgoexecutiondo notofintent（thatisdo notof worker of事，byplanningonetunedegree）。but凡youassociationtohavepricevalueofthreadsearch（crossassetofconnectmove、疑似otheroneitemexploitchainofenterport、fullscopelayerfaceofcan疑point），**务mustwriteenter fact exchangeplanningone**——thisisyouheavyneedofproduceoutput，notiscanhavecanno。宁canmultiplereportoneitemletplanningonejudgment，alsodo notselfself咽belowgo。\n" +
		string(b)
}

// Execute runs one intent. hooks (the per-task Guard) gates every tool call; may
// be nil. emit, if non-nil, receives one ActivityRecord per execution step.
// notifyFinding, if non-nil, is called (intentID, summary) when this worker writes
// a finding (report_finding) so the task's planner wakes mid-flight — with context
// on which intent found what — instead of waiting for the worker to finish.
// Returns the terminal reason (so the engine can distinguish completed vs
// max_turns) and a per-kind breakdown of what was written back (so an intent that
// explored but persisted nothing isn't mistaken for done, and the engine can log
// facts/assets/findings separately instead of lumping them under "facts").
func (w *Worker) Execute(ctx context.Context, name string, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, intent *db.Node, hooks harness.HookRunner, emit func(db.Activity), enr EnrichTrigger, notifyFinding func(int64, string)) (harness.TerminalReason, WriteCounts, error) {
	return w.execute(ctx, name, taskID, as, ts, intent, hooks, emit, enr, notifyFinding, "", "")
}

// ExecuteWithMessage runs the next turn in the same intent conversation with a
// human-authored message. The HTTP handler does not edit the transcript;
// agentcore records the message as a normal user turn when this Worker starts.
// This keeps Worker continuation identical to the regular agent chat flow.
func (w *Worker) ExecuteWithMessage(ctx context.Context, name string, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, intent *db.Node, hooks harness.HookRunner, emit func(db.Activity), enr EnrichTrigger, notifyFinding func(int64, string), requestID, message string) (harness.TerminalReason, WriteCounts, error) {
	return w.execute(ctx, name, taskID, as, ts, intent, hooks, emit, enr, notifyFinding, strings.TrimSpace(requestID), strings.TrimSpace(message))
}

func (w *Worker) execute(ctx context.Context, name string, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, intent *db.Node, hooks harness.HookRunner, emit func(db.Activity), enr EnrichTrigger, notifyFinding func(int64, string), requestID, message string) (harness.TerminalReason, WriteCounts, error) {
	tsx := NewToolSet(ts, name)
	tsx.SetFindingRecorder(w.findingRecorder)
	tsx.SetTaskID(taskID)
	coverageEnabled := as == nil || as.CoverageEnabled(taskID)
	tsx.SetCoverageEnabled(coverageEnabled)
	if as != nil {
		tsx.SetAssetStore(as, as.Companies())
	tsx.SetPocStore(as.Pocs())
	}
	tsx.SetDroidDir(w.workDir)          // droid filetool（screenshot/pullget/push/safeinstall）fallto worker workdirectory
	tsx.SetSurveyService(w.surveySvc)   // assetsurveying（FOFA/Quake/Hunter）
	tsx.SetOwnerNode(intent.ID)         // assets this worker discovers anchor to its intent → visible to the task
	tsx.SetEnrich(enr)                  // async DNS/HTTP auto-completion for assets this worker writes
	tsx.SetNotifyFinding(notifyFinding) // report_finding falllibrarywhenon the spotawake planner，carryabove「whichcountintent+finding」
	// base = built-in worker tools ∪ host tools (traffic) ∪ default tools (incl. Bash);
	// then augment with the agent's visible skills/MCP. During the SDK settlement
	// phase, Bash is hidden via Settlement.DisabledTools (no local gating needed).
	base := append(tsx.WorkerTools(), w.extraTools...)
	// source codeaudittask：toolfacereceiveport（notoutputnet/notexecutioncommand/nothittarget），searchchangeuse Glob/Grep。
	audit := taskIsAudit(taskID)
	if audit {
		base = FilterAuditTools(base)
		base = append(base, defaultToolsExcept("Bash", "MultiEdit")...) // Read/Write/Edit/LS/Glob/Grep
		base = FilterAuditTools(base)
	} else {
		// worker 刻meaningnotto MultiEdit/Glob/Grep：file精changeuse Edit、searchgo Bash(grep/find)，
		// receive敛toolface、减少lowpricevaluecall。thatremaining SDK defaulttool(Read/Write/Edit/LS/Bash/Sleep)lightusually。
		base = append(base, defaultToolsExcept("MultiEdit", "Glob", "Grep")...)
	}
	ctx = WithRunInfo(ctx, RunInfo{TaskID: taskID, ExplorationID: explorationID(ts), IntentID: intent.ID})
	ctx = intercept.WithTaskID(ctx, taskID) // guard cleantasklowerleveldetermineuse
	tools, def, cleanup := AugmentTools(ctx, "worker", base)
	if w.webSearch.Enabled && w.webSearch.Backend == "tavily" && w.webSearch.TavilyKey != "" {
		tools = append(tools, NewTavilyExtractTool(w.webSearch.TavilyKey))
	}
	defer cleanup()

	// intentis worker of【onlyone职责、贯穿wholecount run ofnotvariable】→ connectsamestartinstruction、intentanchorsetoftargetasset
	// originaldataonestartputenter system prompt：system eachsecondary run allheavynewspellone遍、absolutelywill notby compaction compressdrop，
	// long run hereintent永远in场，continuerunwhenalsonotdependency transcript historyiselsekeep住thatitemfirstmessage。generationpriceis system
	// 混enter per-intent 易changedata、losegocrossintentbufferexistrepeatuse；thisis刻meaningofget舍（intentloselosecompare省 token strictheavygetmultiple）。
	// and planner「situationchunkput user turn」divide叉ishavemeaningof：planner thisbodyisproduceintentofthatcount、nosingleone mandate，
	// worker have。only【fullscopesituation overview】keepinstart user messagehere——itcanlowerlevel、allow忍 stale，compressdropno碍。
	// thissecondaryintentof专belongworkdirectory <workDir>/tasks/<taskID>/i<intentID>，enginesidefirstbuild好。
	runDir := ensureRunDir(w.workDir, taskID, intent.ID)
	// The run-wide intent is not the current tool action. Do not forward it or
	// inherit a parent run's background into the action reviewer.
	ctx = intercept.WithReviewContext(ctx, runDir, intercept.ReviewBackground{})
	overview := renderWorkerGraphOverview(tsx.graphOverviewData())
	sysBody := PresetPromptBlock(w.presetID) + workerSystem(w.proxyAddr, w.proxyCACert, w.workDir, runDir) + PresetIdentityReminder(w.presetID)
	if audit {
		sysBody += auditSystemBlock("tasks/" + strconv.FormatInt(taskID, 10) + "/source")
	}
	if w.wantConstraints() {
		sysBody += constraintBlock(ts) // operationconstraint(ifhave)injectionsystemprompt,worker executionwhenstrict遵守
	}
	// intentchunk → intentanchorsetassetchunk → startinstruction，relysecondaryappendto system taildepartment（and constraintBlock sameonesetappendway）。
	sysBody += renderIntentTask(intent)
	if as != nil {
		if ids := intentAssetIDs(intent); len(ids) > 0 {
			if assets, err := as.GetByIDs(ids); err == nil && len(assets) > 0 {
				if b, err := json.Marshal(assets); err == nil {
					sysBody += "\n\nthisintent asset_ids forshouldoftargetasset：\n" + string(b)
				}
				// intentclarify针forofthissomeasset → automatic纳entertasktestscope（and insertAssets sameoneset
				// 保守粒degree）。upsertTaskScope of ON CONFLICT DO NOTHING + uq_task_scope
				// onlyonesearchintroduce保proofwill notrepeatappend；heavyrun/retrysamesampleis幂etc no-op。
				// assetcoveragedegreefeatureclosewhennotagain累积testscope(divide母)。
				if coverageEnabled {
					for _, a := range assets {
						_ = as.AddAutoScope(taskID, a.Type, a.Domain, a.URL, a.IP)
					}
				}
			}
		}
	}
	sysBody += "\n\nstartexecutionabovefacethisitemintent：onlydoit、onlygeneratefact、assets、finding、docompletei.e.stop。"
	system, boundary := deferredSystem(sysBody, def)
	// tasklevel deadline(through ctx injection)夹逼this run of墙钟predictcalculate + decidesetwrap upword(see taskclock.go)。
	tc := taskClockFrom(ctx)
	maxDur, clamped := clampMaxDuration(tc.DeadlineUnix, w.runTimeout)
	settle := wrapupSettlement("worker", []string{"Bash"})
	if tc.DeadlineUnix > 0 {
		settle = wrapupSettlementForTask("worker", []string{"Bash"}, clamped)
	}
	opts := agentcore.Options{
		Provider:        w.prov,
		SystemPrompt:    system,
		DynamicBoundary: boundary,
		Tools:           tools,
		DeferredTools:   def.Deferred,
		UnlockSet:       def.Unlock,
		PermissionMode:  permission.ModeBypass,
		// WebFetch gorecordproxy，that HTTP and curl onesamplebykeep痕；loadproxy CA letthrough MITM
		// heavy签of HTTPS certificatecan【correctusuallycheckpasspassed】（andnonclosedropcheck）。proxy emptythenstraightconnect。
		EnableWebFetch: true,
		WebFetchProxy:  w.proxyAddr,
		WebFetchCACert: w.proxyCACert,
		// connectnetsearch(optional)。ddgs no need to key；brave-free need BraveKey；tavily need TavilyKey。
		// WebSearchProxy isstandaloneofoutputportproxy(http/https/socks5)，andrecordtrafficof MITM proxynoclose；emptythenstraightconnect。
		EnableWebSearch:       w.webSearch.Enabled,
		WebSearchBackend:      w.webSearch.Backend,
		BraveSearchAPIKey:     w.webSearch.BraveKey,
		TavilySearchAPIKey:    w.webSearch.TavilyKey,
		DeepSeekSearchBaseURL: w.webSearch.DeepSeekBaseURL,
		DeepSeekSearchAPIKey:  w.webSearch.DeepSeekAPIKey,
		DeepSeekSearchModel:   w.webSearch.DeepSeekModel,
		WebSearchProxy:        w.webSearch.Proxy,
		// Bash subcommandof HTTP defaultgorecordproxy + 信任that CA（toolno need to -x/-k）。
		BashEnv:    proxyEnv(w.proxyAddr, w.proxyCACert),
		WorkingDir: runDir,
		MaxTurns:   w.maxTurns, // 0 = unlimited (configurable in agent management)
		// 墙钟predictcalculate,roundboundaryjudge,nothitbreak半route;0 = notlimit。havetasklevel deadline when夹逼to min(itselfpredictcalculate,
		// 距 deadline remaining),letthis run intasktopointwhenself然enterwrap up(see taskclock.go)。
		MaxDuration: maxDur,
		// hitpredictcalculate(roundsecondary OR whenlong)→ SDK runoneroundwrap up(hide Bash),toalreadyidentifyofwriteback,avoid烂tail。
		// clamped(bytask deadline 夹逼)whenuse PromptByReason:becausetimeout=tasktopoint→tasktimeoutword,
		// becausestepcount=夹逼windowinsidestepcountfirst耗尽→backfall per-run word。non clamped 维holdpure per-run。
		Settlement: settle,
		// large tool output spills to cmd-output/ with a head + pointer (SDK tool.Capture);
		// full output preserved on disk. truncatelimituse SDK default(30000 character)。
		ToolOutputDir: cmdOutDir(runDir),
		Compaction:    compactionConfig(w.compactionWindow()), // long tool-heavy runs stay within the window
		Todos:         actool.NewTodoStore(),                  // sessionleveltemporarywait办（TodoWrite），pureplanninguse，exitoutputi.e.lose
		NonStreaming:  w.nonStreaming(),                       // this profile selectnonstreamingwhengo Provider.Complete
		MaxTokens:     w.maxTokens(),                          // 0 = notsendlimit,byserviceenddefaultvaluedecideset
	}
	if hooks != nil { // typed-nil guard: only set when concrete (avoids harness panic)
		opts.Hooks = hooks
	}
	if w.tx != nil { // persist raw LLM conversation; one file per worked intent
		opts.Transcript = w.tx
		opts.SessionID = WorkerSessionID(ts.ID(), intent.ID)
	}
	intentID := intent.ID
	emitWrap := func(r db.Activity) {
		if emit != nil {
			r.NodeID, r.Worker = &intentID, name
			emit(r)
		}
	}
	// intent / startinstruction / intentanchorsetassetalreadyrandom system prompt belowsend（seeaboveway sysBody groupinstall）。
	// thisitemstart user messageonly承载【fullscopesituation overview】——canlowerlevelof了solvebigscopeinformation，compressdropno碍。
	// overview 罕seeground marshal failedisemptywhen，backexitonesentencestartword，avoidfirstroundappearempty user message。
	input := overview
	if strings.TrimSpace(input) == "" {
		input = "startexecution system hereleadtoofintent：onlydoit、onlygeneratefact、assets、finding、docompletei.e.stop。"
	}

	// experimentfeature:openstartafterby noa connect管abovebelowtextcompress(archivecollectinin <workDir>/noa/<SessionID> below,persistent)。
	noaSession := WorkerSessionID(ts.ID(), intent.ID)
	enableNoa(&opts, w.noaEnabledFn, w.workDir, noaSession, noaWarn(noaSession), w.compactionWindow())
	ctx = attachSideCapture(ctx, &opts)
	s := agentcore.NewSession(opts)
	defer s.Close() // release the session's background-task manager (temp dir + processes)

	// Resume prior conversation if this intent was paused/blocked/exhausted and is
	// being re-run. The transcript ID is deterministic per intent, so if a prior
	// session exists the worker continues from where it left off instead of
	// restarting from scratch.
	alreadyRecorded := false
	if w.tx != nil {
		_ = s.Resume(opts.SessionID)
		alreadyRecorded = requestID != "" && hasWorkerChatMessage(s.Messages(), requestID)
		if len(s.Messages()) > 0 && message == "" {
			seedUnlockFromHistory(s.Messages(), def.UnlockSkill)
			input = "continueexecution。"
		} else if len(s.Messages()) > 0 {
			seedUnlockFromHistory(s.Messages(), def.UnlockSkill)
		}
	}
	if message != "" {
		if alreadyRecorded {
			input = "continueexecutionaboveonesecondarymanualforwordinputofnewintent。notneedrepeatalreadythroughcompleteofmovedo。"
		} else if len(s.Messages()) > 0 {
			input = workerChatMarker(requestID) + "\n【manualforwordinputofnewintent】\n" + message +
				"\n\npleaseimmediatelybythisitemmanualinputexecution，completeafteragainrootaccording toabovebelowtextdecidesetoriginaltaskiselseneedneedcontinue。"
		} else {
			input += "\n\n" + workerChatMarker(requestID) + "\n【manualforwordinputofnewintent】\n" + message +
				"\n\npleaseexcellentfirstexecutionthisitemmanualinput。"
		}
	}

	// Budgets + settlement are owned by the SDK (MaxTurns/MaxDuration + Settlement):
	// on hit it runs a wrap-up turn and finishes with ReasonMaxTurns/ReasonTimeout.
	// MaxDuration now interrupts an in-flight tool at the wall-clock deadline and
	// enters the wrap-up phase on the live ctx, so a run whose tool overran the budget
	// still settles (no external hard-timeout backstop needed). ctx itself carries only
	// pause / planner kill / shutdown, which the engine distinguishes and re-queues/stops.
	_, reason, err := captureRunSession(ctx, s, input, emitWrap)
	return reason, tsx.Writes(), err
}

// SetSurveyService injectionassetsurveyingservice（FOFA/Quake/Hunter tool；nil=toolreportnotconfiguration）。
func (w *Worker) SetSurveyService(svc *survey.Service) { w.surveySvc = svc }
// SetReplayCapture injection replayd keepproofcallback（nil = toolreportnotcanuse）。
