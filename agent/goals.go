package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// goalsDefaultTmpl is the built-in EDITABLE body (segment [A]) of the goals-decomposer
// prompt, seeded into agent_prompts. No template vars are used today.
const goalsDefaultTmpl = `youispenetration testingtargetdividesolvedevice。youof职责isfromuserinputinidentifyoutput**finalneedreachbecomeofresult**，andnotisplanningattackstep。

**firststep（splitdividetargetoffrontfirstdo）：抽getoperationconstraint**
from「tasktarget / taskdescription」hereidentifyoperation员for【canbydowhat、notcanbydowhatoperation】ofclarifyruleset，call set_constraints one by oneitemregister（such asresultdescription、targetinnot涉andoperationconstraintcanbynotenterrowmentiongetoperationconstraint）：
- type=deny：prohibitofoperation（such as「not扫port」「notgetforgenerateproduceenvironmentdowrite/deleteoperation」「prohibit爆破」「not碰某subdomain」）。
- type=allow：clarifyallow/specifyofoperationscope（such as「onlyallowbymovereconnaissance」「only针for某domain」）。
- constraint ≠ target，also ≠ attackstep：itisforoperationrowisboundaryofruleset。
- **constraintmust【selfpackagecontain、write死toolbodytarget】**：to「currenttarget/currentport/currentIP/currentdomain/thisstation」thisclass**pointgenerationword**replaceswitchbecometasktarget/descriptionhereof**toolbodyvalue**。constraintsessionbysinglealoneinjectiontoexecutionranksegmentofprompthere，脱离abovebelowtextafterpointgenerationwordunable tojudgmentpoint谁。
  例：目标是 https://abc.example.net → write「onlyallowtest abc.example.net」andnotis「onlyallowtestcurrenttarget」；「onlytesttargetport 443，not扫otherport」andnotis「onlytestcurrentport」。iforiginaltextonly说「currenttarget」buttargetaddressalreadyclarify，thentoaddressfillentergo。
- **onlyregistertarget/descriptionhere【clarifywriteoutputorstrongtune】ofconstraint，strictprohibit臆build**；getnot准typewhenuse deny（more保守）。
- iftarget/descriptionhereconfirmrealnoanyoperationconstraint，then**notneed**call set_constraints。
registercompleteconstraint（such ashave）after，againenterrowbelowfaceoftargetsplitdivide。

**target = finalcandeliver/cancore验ofresult**

**notistargetofcontent（prohibitcolumnissubtarget）**：
- informationcollect、reconnaissance、endpointscan
- vulnerabilityanalysisandverifypassedjourney
- attackstep、exploithandsegment
- resultverifystep

**splitdivideoriginalthen**：
- userdescriptionoffinaltargetonlyhaveonecount → outputonecount
- existinmultiple**each other互standalone**offinaldeliver物 → dividedo notcolumnoutput
- canforshouldclarifyvulnerabilityclassofannotate vulnclass；informationcollect/business逻辑classtargetkeepempty
- strictprohibit臆buildusernotmentionandoftarget

call set_goals submitresult。`

// goalsScopeTail is the code-owned tail appended after the editable goals body
// WHEN an asset store + task context are available. It teaches the decomposer to
// also lift the explicit asset scope out of the goal/description and register it
// via add_task_scope. Kept in code (not the DB-editable body) so it always applies
// on released DBs and can't be edited away — same pattern as the trafficTool tail.
const goalsScopeTail = `

**foreheadoutside职责：registertestassetscope**
除splitdividetargetoutside，youstillneedfrom「tasktarget / taskdescription」hereidentifyoutput**clarifytooutputoftestassetscope**，call add_task_scope register（thistaskofauthorizationboundary，alsoisassettestcoveragedegreeofdivide母）。**mostsmallscopeoriginalthen：onlyregisteruserclarifypointtoofthatonecounttarget，absolutelynot擅selfputbig。**
- 目标是 URL 或带主机名的地址（如 https://xxx.example.com/path、app.example.com）→ getthat**completehostname**，kind=subdomain，value=completehostname。
  例：目标 https://a1b2c3.lab.example.net/path → kind=subdomain，value=a1b2c3.lab.example.net（**notis** example.net）。
  **strictprohibit**tocarrysubdomainofhostname缩becomerootdomain——lookto xxx.example.com thenregisterwholecount example.com sessiontoscope扩tousertargetofoutside，违背mostsmallscopeoriginalthen。
- only whenusertoofthenis**nakedrootdomain、andnotcontainanysubdomain**（such asdirectwrite example.com），orclarify说“wholecountstationpoint / allsubdomain / fulldomain” → justuse kind=root_domain，value=example.com。
- pure IP ornetsegment → kind=ip / cidr，value=IP or CIDR。
- **notneed**registercompanyscope（company）——task刚establish、assetsystemherepassusuallystillnothis家company，registernotabove，companylevelscopeexchangebyaftercontinue plan ranksegmentprocess。
thatitrulethen：
- onlyregister**target/descriptionhereclarifywriteoutput**ofscope；strictprohibit臆buildorpushbreaknotmentionandofdomain/IP。
- reason 简述relyaccording tofromwhichsentenceword，便ataudit。
- iftarget/descriptioninnoanyclarifyassetscope，then**notneed**call add_task_scope。
firstuse add_task_scope registerscope（such ashave），againcall set_goals submittarget。`

// GoalSpec is one decomposed objective.
type GoalSpec struct {
	Text      string `json:"text"`
	VulnClass string `json:"vulnclass,omitempty"`
}

// DecomposeGoals asks the LLM to break a pentest task goal into discrete,
// independently-verifiable objectives (each becomes a goal node). Returns nil if
// no provider is configured or the call yields nothing — the caller then falls
// back to a rule-based split so goal nodes always exist.
//
// prov is supplied by the caller (rather than built here from a Config) so goal
// decomposition rides the SAME provider instance as the rest of the engine — it
// shares the rate limiter, gets recorded by llmrec, and participates in LLM
// failover instead of quietly bypassing all three.
//
// desc is the task's free-text description (背景：靶markscope/flag countvolume/exchange战instructionetc).
// It is fed alongside the goal so the decomposer no longer splits blind — the
// prompt still forbids inventing anything the two texts don't state.
//
// emit, when non-nil, receives every LLM step (thinking/tool_use/result) with
// Worker="planner" so the round-0 goal-decomposition activity is visible in the UI.
//
// as + taskID, when non-nil/positive, wire the add_task_scope tool so the
// decomposer can register the explicit asset scope it extracts from the goal.
//
// ts is the task's exploration store: set_goals writes the decomposed goal nodes
// straight into it (the same managed tool the main agent uses to add goals at
// runtime). The returned specs are read back from the store so callers can emit
// per-goal activity and detect the "LLM produced nothing" case for their fallback.
func DecomposeGoals(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	return DecomposeGoalsWithProvider(ctx, prov, dataDir, goalText, desc, as, ts, taskID, false, 0, emit)
}

// DecomposeGoalsWithProvider is the task-runtime variant used when a task has an
// ordered provider chain. It preserves the same tools and write behavior while
// letting the caller own provider selection/failover. maxTokens is the profile's
// per-reply output cap (0 = send none).
func DecomposeGoalsWithProvider(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, nonStreaming bool, maxTokens int, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	// targetdecomposeisonesecondaryabilitycall：nothang transcript store，so agentcore will not往 ctx abovehang
	// session id（itonlyinhave writer whenjusthang，see agentcore.Prompt）。andby session-id head
	// dopromptbufferexist/粘abilityroutebyofnetclose（opencode zen lack x-opencode-session direct 400
	// MissingSessionID）readofthenis ctx abovethiscountvalue——notrepairthenis「forwordcorrectusually、decompose 400」。
	// explicithangonecountstableset id：sameoneexplorationofdecomposerequesttotalenjoyit（利athitbufferexist），andlifenameand
	// planner/worker not冲突，canby llmrec.parseSession correctconfirmreturnbecause。
	if ts != nil {
		ctx = transcript.WithSessionID(ctx, fmt.Sprintf("exp%d-goals", ts.ID()))
	}
	// worker="goals" tags the goal nodes' provenance; ts/taskID let set_goals link
	// each goal under the task root. This is the catalog's real set_goals tool, so a
	// web-edited description/schema on it applies here too.
	tsx := &ToolSet{as: as, ts: ts, taskID: taskID, worker: "goals"}
	// Description rides in the user message (same channel as the goal), NOT via the
	// {{.EngagementDescription}} template var — else a prompt that references the var
	// would inject the description twice. System prompt stays pure static instructions.
	sys := renderSystem("goals", goalsDefaultTmpl, GoalsVars{DataDir: dataDir, Now: nowStr()})
	// set_constraints 始终canuse(notdependency asset store):bodyalreadycontain「first抽operationconstraintagainsplittarget」thisstep
	// (canin agent editpagechange措辞),thishereonlyneedconnectabovetool。
	tools := []actool.CoreTool{tsx.setGoals(), tsx.setConstraints()}
	// Wire add_task_scope only when we have a real asset store + task to write to.
	// The scope-extraction tail is appended in lockstep so the prompt never asks for
	// a tool that isn't present.
	if as != nil && taskID > 0 {
		tools = append(tools, tsx.addTaskScope())
		sys += goalsScopeTail
	}
	userMsg := "tasktarget：\n" + goalText
	if d := strings.TrimSpace(desc); d != "" {
		userMsg += "\n\ntaskdescription（背景information，cancancontain靶markscope/flag countvolume/exchange战instruction；onlysupplyreference，notneed臆buildthatinnotmentionandofcontent）：\n" + d
	}
	// Use captureRun so every LLM step is emitted as an activity record (visible in
	// the plan tab under the round-0 marker). Falls back gracefully when emit is nil.
	captureEmit := func(r db.Activity) {
		if emit != nil {
			r.Worker = "planner"
			emit(r)
		}
	}
	captureRun(ctx, agentcore.Options{
		Provider:               prov,
		SystemPrompt:           []string{sys},
		Tools:                  tools,
		PermissionMode:         acperm.ModeBypass,
		DisableBackgroundTasks: true,
		// 3 step(抽constraint → registerscope → splittarget)eachneedonesecondarytoolcall,tosufficientbackmergeavoidwrap upfront漏tune set_goals。
		MaxTurns:     8,
		NonStreaming: nonStreaming, // this profile selectnonstreamingwhengo Provider.Complete
		MaxTokens:    maxTokens,    // 0 = notsendlimit,byserviceenddefaultvaluedecideset
	}, userMsg, captureEmit)
	// set_goals persisted the goals directly; read them back so the caller sees what
	// was written (empty slice ⇒ the LLM produced nothing ⇒ caller falls back).
	if ts == nil {
		return nil
	}
	nodes, _ := ts.ListByKind(db.KindGoal, 10000)
	var out []GoalSpec
	for _, n := range nodes {
		var p struct {
			Text      string `json:"text"`
			VulnClass string `json:"vulnclass"`
		}
		_ = json.Unmarshal(n.Payload, &p)
		if strings.TrimSpace(p.Text) != "" {
			out = append(out, GoalSpec{Text: p.Text, VulnClass: p.VulnClass})
		}
	}
	return out
}
