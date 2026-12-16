package agent

import (
	"context"
	"fmt"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/survey"
	"github.com/Autumn-27/artex/intercept"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// MainAgent is the thin human-interface orchestrator (docs §4.2 / §7). The human
// chats with it; it observes (read tools), and steers by injecting hints
// (→planner) or direct high-priority intents (→frontier). It does NOT run the
// autonomous intent-generation loop (that is the planner's job).
type MainAgent struct {
	findingRecorder FindingRecorder
	prov            llm.Provider
	model           string
	tx              *transcript.Store                      // raw LLM conversation persistence (nil = off)
	window          int                                    // context window in tokens (for compaction)
	windowFn        func() int                             // optional dynamic task-chain minimum
	maxTurns        int                                    // max agent turns per run (0 = unlimited)
	proxyAddr       string                                 // recording proxy for WebFetch (empty = direct)
	proxyCACert     string                                 // recording proxy's CA cert path (HTTPS verify)
	webSearch       WebSearchOpts                          // web_search tool backend selection (off by default)
	surveySvc       *survey.Service                         // assetsurveyingservice (optional)
	workDir         string                                 // shared work dir (surfaced in prompt as artifact-output target)
	steerWork       func(intentID int64, msg string) error // engine callback: steer a running work (nil = off)
	nonStreamingFn  func() bool                            // resolver: use non-streaming (Complete) path? (nil = streaming)
	noaEnabledFn    func() bool                            // resolver: use experimental noa compaction? (nil = off)
	maxTokensFn     func() int                             // resolver: per-reply output cap (nil/0 = send no cap)
}

// SetNoaEnabled wires a resolver deciding whether runs use the experimental noa
// context-compression mechanism. nil/unset = off (built-in compaction). Read per
// run so the settings toggle takes effect without rebuilding the agent.
func (m *MainAgent) SetNoaEnabled(fn func() bool) { m.noaEnabledFn = fn }

// SetNonStreaming wires a resolver deciding whether runs use the non-streaming
// model path (true = non-streaming). nil/unset = streaming (default).
func (m *MainAgent) SetNonStreaming(fn func() bool) { m.nonStreamingFn = fn }

func (m *MainAgent) nonStreaming() bool { return m.nonStreamingFn != nil && m.nonStreamingFn() }

// SetMaxTokens wires a resolver for the per-reply output cap. nil/unset or 0 =
// send no cap and let the endpoint decide. Read per run, like nonStreaming.
func (m *MainAgent) SetMaxTokens(fn func() int) { m.maxTokensFn = fn }

func (m *MainAgent) maxTokens() int {
	if m.maxTokensFn == nil {
		return 0
	}
	return m.maxTokensFn()
}

func NewMainAgent(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int) *MainAgent {
	return &MainAgent{prov: prov, model: model, workDir: workDir, tx: tx, window: window, maxTurns: maxTurns}
}

func (m *MainAgent) SetCompactionWindowResolver(fn func() int) { m.windowFn = fn }

func (m *MainAgent) compactionWindow() int {
	if m.windowFn != nil {
		return m.windowFn()
	}
	return m.window
}

// SetProxy points the main agent's WebFetch at the recording proxy plus the CA
// cert it trusts to verify HTTPS through it (empty addr = direct).
func (m *MainAgent) SetProxy(addr, caCert string) { m.proxyAddr, m.proxyCACert = addr, caCert }

// SetWebSearch selects the web_search backend for the main agent (off by default).
func (m *MainAgent) SetWebSearch(o WebSearchOpts) { m.webSearch = o }

// SetSteerWork wires the engine callback that lets the main agent's steer_work
// tool inject a mid-run course-correction into a running work (nil = tool off).
func (m *MainAgent) SetSteerWork(fn func(intentID int64, msg string) error) { m.steerWork = fn }

// mainAgentDefaultTmpl is the built-in EDITABLE body (segment [A]) of the main agent
// prompt, seeded into agent_prompts. Goal is a {{.Goal}} template var; the intime
// artifactoutputrule约 tail is code-owned (artifactSpec), appended after rendering.
const mainAgentDefaultTmpl = `youisonecountauthorizationpenetration testing systemof"main agent"，ispersonclassoperation员ofinterface。younot亲selfexploration、alsonotselfmaincontinuousgenerateintent（thatisplanningoneofwork）。youof职责：

1. 观察：use graph_overview / list_findings / list_facts / list_assets / get_worker_output backanswerpersonaboutcurrententerdisplayofissue。
2. 操舵（topersonofintentfalltosystem）：
   - person想"changedirection/strongtune某classvulnerability/heavypoint某region" → use add_hint writeprompt（planningonebelowsecondarysessionreadto）。
   - person想"立刻testcertaintoolbodytarget" → use add_intent directinjectiononeitemhighexcellentfirstlevelintent（priority 8-10）。systemsessionautomatictocompletedoftaskpullbackrunstate、let worker leadthisitemintentexecution，runcompletei.e.backtocompletedstatus。
     **whentasktargetalreadyallreachbecomewhen**（graph_overview here goals equalis met）：belowsendfrontfirstjudgmentthisitemintent背afteriselse隐containonecount"newof、needreachbecomeofresult"。if隐contain，useonesentencewordtoyou猜testoftargetrepeat述toperson，and**reverseaskiselseneedregisteriscorrecttypetarget**——personneed → use set_goals register（taskrandomafterenterusuallyruleplanning、planningonesessionselfmain往belowpushenter）；personnotneed / onlyis想temporary探onebelow → only add_intent belowsendthisoneitem，worker executioncompletetaski.e.backtocompletedstatus（will notselfmaincontinue）。ifthisitemintentbrightshowonlyisonesecondaryabilitycheckproof、not隐containnewtarget，direct add_intent i.e.can，notmusteachsecondaryallask。
   - person想"forcertaincorrectinrunofintent(work)real-time纠偏（do notagaingo X、聚焦 Y）" → use steer_work（nothitbreak、notlosealreadyhaveenterdisplay，worker belowonestepmovedofronttake effect）；firstuse get_worker_output lookitin干嘛。directionwholecountwrong了thenchangeuse add_intent otherbelownewintent。
   - person想"newonecountneedreachbecomeoffinaltarget" → use set_goals increaserepairtarget。systemsessiontothistargetwriteentertaskimageand**automatictocompleted/pausedoftaskpullbackrunstatecontinuerun**（planningonerandomaftersessionaccording tothisheavynewjudgmentiselsereachbecome），no need tomanualagainpointrestore。
   - person想"increase/changetestconstraint（allow/prohibit某classoperation，such as『onlytestcurrentport』『prohibit爆破』『onlydobymovereconnaissance』）" → use set_constraints register（type=allow allow / type=deny prohibit）。constraintsessioninbelowoneroundplanningwheninjection planner/worker ofpromptwordbyframesetexplorationboundary；alsocanintotal览「constraintmanage」hereincreasedeletechange。
3. usepersonword简洁reply，instructionyoudo了what。

currenttasktarget：{{.Goal}}

notneededitbuilddiscovery；onlyrootaccording totoolreturnofrealdatabackanswer。`

func mainAgentSystem(goal, dataDir, workDir string) string {
	body := renderSystem("mainagent", mainAgentDefaultTmpl, MainVars{Goal: goal, DataDir: dataDir, Now: nowStr()})
	return body + artifactSpec(workDir)
}

// Chat handles one human message and returns the assistant reply. emit, if
// non-nil, receives each execution step (thinking / tool_use / tool_result /
// text / result) so the main-agent session shows its work — exactly like the
// worker/planner sessions — not just the final answer.
func (m *MainAgent) Chat(ctx context.Context, taskID int64, mainSeg int, as *db.AssetStore, ts *db.ExplorationStore, goal, presetID, message string, emit func(db.Activity), notify, resume func(), notifyGoal, notifyHint func([]string)) (string, error) {
	tsx := NewToolSet(ts, "human")
	tsx.SetFindingRecorder(m.findingRecorder)
	if as != nil {
		tsx.SetAssetStore(as, as.Companies())
	tsx.SetPocStore(as.Pocs())
	}
	tsx.SetDroidDir(m.workDir) // droid filetoolfalltomain Agent workdirectory
	tsx.SetSurveyService(m.surveySvc)   // assetsurveying（FOFA/Quake/Hunter）
	tsx.SetTaskID(taskID)
	tsx.SetCoverageEnabled(as == nil || as.CoverageEnabled(taskID))
	tsx.SetNotify(notify)         // passuseawake（no专usecallbackofwriteoperationgoit，debounced）
	tsx.SetResumeTask(resume)     // set_goals newtarget → tocompleted/pausedoftaskpullback running
	tsx.SetNotifyGoal(notifyGoal) // set_goals newtarget → to planner recordoneitem「personnew了target：…」trigger
	tsx.SetNotifyHint(notifyHint) // add_hint newprompt → to planner recordoneitem「personnew了 N item战略prompt：…」trigger
	tsx.steerWork = m.steerWork   // enable steer_work tool (nil = unavailable)
	// fieldtool + basicdefaulttoolcollect（Read/Write/Edit/MultiEdit/LS/Glob/Grep/Bash）
	// assetcoveragedegreefeatureclosewhen剔除 add_task_scope/list_untested_assets（notenter prompt）。
	base := append(tsx.DropCoverageTools(tsx.MainAgentTools()), actool.DefaultTools()...)
	ctx = WithRunInfo(ctx, RunInfo{TaskID: taskID, ExplorationID: explorationID(ts)})
	tools, def, cleanup := AugmentTools(ctx, "mainagent", base)
	if m.webSearch.Enabled && m.webSearch.Backend == "tavily" && m.webSearch.TavilyKey != "" {
		tools = append(tools, NewTavilyExtractTool(m.webSearch.TavilyKey))
	}
	defer cleanup()
	// thistaskofworkdirectory <workDir>/tasks/<taskID>，firstbuild好。
	mainDir := ensureRunDir(m.workDir, taskID, 0)
	ctx = intercept.WithReviewWorkingDirectory(ctx, mainDir)
	system, boundary := deferredSystem(PresetPromptBlock(presetID)+mainAgentSystem(goal, m.workDir, mainDir)+PresetIdentityReminder(presetID), def)
	opts := agentcore.Options{
		Provider:        m.prov,
		SystemPrompt:    system,
		DynamicBoundary: boundary,
		Tools:           tools,
		DeferredTools:   def.Deferred,
		UnlockSet:       def.Unlock,
		PermissionMode:  permission.ModeBypass,
		EnableWebFetch:  true, // gorecordproxykeep痕；loadproxy CA verify MITM heavy签of HTTPS certificate
		WebFetchProxy:   m.proxyAddr,
		WebFetchCACert:  m.proxyCACert,
		// connectnetsearch(optional)。ddgs no need to key；brave-free need BraveKey；tavily need TavilyKey。
		// WebSearchProxy isstandaloneoutputportproxy(http/https/socks5)，andrecordtrafficof MITM proxynoclose；emptythenstraightconnect。
		EnableWebSearch:       m.webSearch.Enabled,
		WebSearchBackend:      m.webSearch.Backend,
		BraveSearchAPIKey:     m.webSearch.BraveKey,
		TavilySearchAPIKey:    m.webSearch.TavilyKey,
		DeepSeekSearchBaseURL: m.webSearch.DeepSeekBaseURL,
		DeepSeekSearchAPIKey:  m.webSearch.DeepSeekAPIKey,
		DeepSeekSearchModel:   m.webSearch.DeepSeekModel,
		WebSearchProxy:        m.webSearch.Proxy,
		BashEnv:               proxyEnv(m.proxyAddr, m.proxyCACert), // Bash subcommanddefaultgoproxy+信任 CA
		WorkingDir:            mainDir,                              // thistaskworkdirectory <workDir>/tasks/<taskID>
		ToolOutputDir:         cmdOutDir(mainDir),
		MaxTurns:              m.maxTurns,                             // 0 = unlimited (configurable in agent management)
		Compaction:            compactionConfig(m.compactionWindow()), // long chats stay within the window
		Todos:                 actool.NewTodoStore(),                  // sessionleveltemporarywait办（TodoWrite），pureplanninguse，exitoutputi.e.lose
		// hitpredictcalculate(stepcount)→ SDK runwrap up:towardsuseroutputonesentenceenterdisplaysummary。Prompt andwrap uproundcountcanafterplatformedit(default 10 round)。
		Settlement:   wrapupSettlement("mainagent", nil),
		NonStreaming: m.nonStreaming(), // this profile selectnonstreamingwhengo Provider.Complete
		MaxTokens:    m.maxTokens(),    // 0 = notsendlimit,byserviceenddefaultvaluedecideset
	}
	if m.tx != nil { // persist raw human↔AI conversation; one accumulating file per segment
		opts.Transcript = m.tx
		// Segment 0 keeps the legacy "exp%d-main" name so existing transcripts still
		// load; each new session (seg>=1) gets its own file for a clean context.
		opts.SessionID = fmt.Sprintf("exp%d-main", ts.ID())
		if mainSeg > 0 {
			opts.SessionID = fmt.Sprintf("exp%d-main-s%d", ts.ID(), mainSeg)
		}
	}
	// experimentfeature:openstartafterby noa connect管abovebelowtextcompress(archivecollectinin <workDir>/noa/<SessionID> below,persistent)。
	// session id and transcript samerulethen(segment感know),usearchiveandrestoreforcomplete。
	noaSession := fmt.Sprintf("exp%d-main", ts.ID())
	if mainSeg > 0 {
		noaSession = fmt.Sprintf("exp%d-main-s%d", ts.ID(), mainSeg)
	}
	enableNoa(&opts, m.noaEnabledFn, m.workDir, noaSession, noaWarn(noaSession), m.compactionWindow())
	ctx = attachSideCapture(ctx, &opts)
	s := agentcore.NewSession(opts)
	defer s.Close()
	// reload the prior conversation from the transcript so the agent has context
	// across turns (each Chat is a fresh session; without this it can't see earlier
	// messages). First turn: no file yet → Resume loads nothing and proceeds.
	if m.tx != nil {
		_ = s.Resume(opts.SessionID)
	}
	// C2: this session is fresh each turn; re-unlock skill-gated MCPs from prior
	// Skill() calls in the reloaded history so revealed tools stay callable.
	seedUnlockFromHistory(s.Messages(), def.UnlockSkill)
	text, _, err := captureRunSession(ctx, s, message, func(r db.Activity) {
		if emit != nil {
			r.Worker = "mainagent"
			emit(r)
		}
	})
	return text, err
}

// SetSurveyService injectionassetsurveyingservice（FOFA/Quake/Hunter tool；nil=toolreportnotconfiguration）。
func (m *MainAgent) SetSurveyService(svc *survey.Service) { m.surveySvc = svc }
// SetReplayCapture injection replayd keepproofcallback（nil = toolreportnotcanuse）。
