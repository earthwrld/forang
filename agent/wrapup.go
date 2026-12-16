package agent

import (
	"strings"

	"github.com/Autumn-27/norma/harness"
)

// wrap uppromptword(wrap-up / settlement prompt):when agent because【stepcount耗尽(MaxTurns)】or
// 【timeout(run_seconds/MaxDuration)】by终止when,SDK of settlement ranksegmentsessioninjectionthissegmentprompt,
// let agent firsttoalreadyidentifybutnotwritebackofcontentfalllibrary、againoutputonesentencesummary,avoid烂tail。
//
// each agent ofwrap uppromptwordcaninafterplatformbyneedcoverage(exist agents.wrapup_prompt),keepemptythenusethishereof
// built-indefault。only【promptwordbody】canedit;prohibitusewhichsometool、wrap upitselftohow manyroundpredictcalculatebelongcodesolidsetstrategy。

// WrapupOverride, if set, returns the stored wrap-up prompt for an agent key and
// whether a non-empty one exists. Wired by the server to the agents table (like
// PromptOverride for system prompts). nil / empty → the built-in default is used.
var WrapupOverride func(agentKey string) (string, bool)

// WrapupMaxTurnsOverride, if set, returns the admin-configured turn budget for the
// wrap-up phase of an agent and whether a positive one exists. Wired to the agents
// table. nil / ≤0 → the built-in per-agent default (wrapupTurnDefaults) is used.
var WrapupMaxTurnsOverride func(agentKey string) (int, bool)

// built-indefaultwrap uppromptword,by agent key searchintroduce。worker repeatusehistoryabovehardencodingof settleWrapUpPrompt
// (definein worker.go),planner/mainagent eachhaveoneversion;nothitof(custom agent)gopassusefallback。
var wrapupDefaults = map[string]string{
	"worker":    settleWrapUpPrompt,
	"planner":   plannerWrapUpDefault,
	"mainagent": mainAgentWrapUpDefault,
}

// wrapupTurnDefaults: each agent wrap upranksegment【itself】ofroundcountpredictcalculatebuilt-indefault(canbyafterplatform >0 coverage)。
// equalto 10 round,保proofwrap upranksegmenthaveenoughstepcountfalllibrary。nothitgo genericWrapupTurns。
var wrapupTurnDefaults = map[string]int{
	"worker":    10,
	"planner":   10,
	"mainagent": 10,
}

const genericWrapupTurns = 10

const plannerWrapUpDefault = "youthisroundplanningofstepcountcoming soonuse尽——注meaningonlyis【thisoneround】end,systemofafterstillsessionrandomsituationchangeagainsecondaryawakeyoucontinueplanning,andnontask终止,youno need tointhisreceive束wholecountplanning。pleasetothisroundalreadythrough想clearofconclusionfallground、do notletthisoneroundwhiterun,butalso【notneedis了wrap uphard凑intent】(thisround 0 countintentstilliscompletefullcorrectusuallyofresult)：(1) ifalreadyjudgmentoutput【currentthenthissendsend】ofexploration direction,useonesecondary add_intent batchvolumesubmit(想好ofdo not憋着notsend);(2) foralreadyby某discovery/factproofreachbecomeoftarget,tune prove_goal mark met(do not漏judge);(3) ifidentifyoutputneedneeddividestepofstringrowexploitchain,use TodoWrite recordbelow,便atbelowsecondaryawakeconnect着send。docompletedirectendthisround,no need tooutputsummarytextthis。"

const mainAgentWrapUpDefault = "youofstepcountcoming soonuse尽,thissecondaryinteractivethenneedend。notneedagaininitiatenewofexploration/operation。please**singlealoneuseonesentencewordpuretextthis**towardsusersummarycurrententerdisplay、closekeyconclusion,byandsuggestionofbelowonestep。"

const genericWrapUpDefault = "youcoming soonbecausepredictcalculate耗尽by终止。pleasefirsttocompletedbutnotfalllibraryofresultwriteback,again**singlealoneuseonesentencewordpuretextthis**summaryyoudo了what、gettowhichsomeclosekeyconclusion(thissentencesessiondoisthissecondaryrunofresultshow)。"

// WrapupDefault returns the built-in default wrap-up prompt for an agent key —
// used by the admin UI as the "restore default" value and empty-field placeholder.
func WrapupDefault(agentKey string) string {
	if d, ok := wrapupDefaults[agentKey]; ok {
		return d
	}
	return genericWrapUpDefault
}

// WrapupTurnsDefault returns the built-in wrap-up turn budget for an agent key —
// used by the admin UI as the "0 = default N" hint.
func WrapupTurnsDefault(agentKey string) int {
	if n, ok := wrapupTurnDefaults[agentKey]; ok {
		return n
	}
	return genericWrapupTurns
}

// resolveWrapup returns the effective wrap-up prompt: the DB override (if set and
// non-empty) over the built-in default.
func resolveWrapup(agentKey string) string {
	if WrapupOverride != nil {
		if t, ok := WrapupOverride(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return WrapupDefault(agentKey)
}

// resolveWrapupTurns returns the effective wrap-up turn budget: a positive DB
// override over the built-in per-agent default.
func resolveWrapupTurns(agentKey string) int {
	if WrapupMaxTurnsOverride != nil {
		if v, ok := WrapupMaxTurnsOverride(agentKey); ok && v > 0 {
			return v
		}
	}
	return WrapupTurnsDefault(agentKey)
}

// wrapupSettlement builds the settlement config for an agent's run. Prompt and the
// turn budget are admin-editable per agent; disabled tools are code-owned policy so
// a user can't edit away the "stop probing" guardrail. Resolved fresh each run
// (reads DB live), so edits apply on the next run without a restart.
func wrapupSettlement(agentKey string, disabledTools []string) *harness.Settlement {
	return &harness.Settlement{
		Prompt:        resolveWrapup(agentKey),
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
}

// ---------- taskleveltimeoutwrap upword（see docs/taskleveltimeoutandwrap upsetcount.md）----------
//
// and per-run wrap upwordis【twoset】：per-run is"youthisonesecondary run ofpredictcalculateusecomplete了"；tasktimeoutis
// "wholecounttasktopoint、coming soonend"。semanticusuallyeach otherreverse（尤that planner：per-run 说"do notstopcontinueplanning"，
// tasktimeout说"topointstoppedplanning、domostafterdetermine"）。onlyto worker/planner configuration。

// WrapupTaskTimeoutOverride / …TurnsOverride：tasktimeoutwrap upwordandroundcountof DB coverage
// （wire to agents.task_timeout_wrapup_prompt / _max_turns，only worker/planner）。
var (
	WrapupTaskTimeoutOverride      func(agentKey string) (string, bool)
	WrapupTaskTimeoutTurnsOverride func(agentKey string) (int, bool)
)

var taskTimeoutWrapupDefaults = map[string]string{
	"worker":  workerTaskTimeoutDefault,
	"planner": plannerTaskTimeoutDefault,
}

const workerTaskTimeoutDefault = "**wholecounttaskalreadytoreachtimeoutlimit，coming soonend**（notisyouthissecondary run ofpredictcalculate，iswhole场explorationtopoint了）。thisismostaftermachinesession：(1) toyoualreadyidentifybutstillnotwritebackofcontent【all】falllibrary——newasset insert_assets、explorationconclusion/fact record_fact、confirmvulnerability report_finding；(2) notneedagainstartanynewcommand/probe；(3) **mostaftersinglealoneuseonesentencewordpuretextthis**summaryyouinthisintentaboveofclosekeyconclusion。"

const plannerTaskTimeoutDefault = "**wholecounttaskalreadytoreachtimeoutlimit，coming soonend**（notisthisround，iswholecounttask终止）。pleasebaseatcurrent【all】factanddiscovery，domostafteronesecondarytargetdetermine：foralreadybyevidenceproofreachbecomeoftargettune prove_goal mark met（do not漏judge）。**notneedagaingenerateanynewintent**（thiswhensendintentalsowill notagainbyexecution）。determinecompletei.e.receive束，no need tooutputsummarytextthis。"

// TaskTimeoutWrapupDefault return某 agent oftasktimeoutbuilt-indefaultwrap upword（supplyafterplatformoccupybit/restoredefault）。
func TaskTimeoutWrapupDefault(agentKey string) string {
	return taskTimeoutWrapupDefaults[agentKey] // notconfiguration(mainagent/chat)returnemptystring
}

// resolveTaskTimeoutWrapup：DB coverage(nonempty) > built-indefault。emptystringtableshowthis agent notasktimeoutword
// （non worker/planner），thiswhencallwayshouldbackexit per-run word。
func resolveTaskTimeoutWrapup(agentKey string) string {
	if WrapupTaskTimeoutOverride != nil {
		if t, ok := WrapupTaskTimeoutOverride(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return TaskTimeoutWrapupDefault(agentKey)
}

func resolveTaskTimeoutTurns(agentKey string) int {
	if WrapupTaskTimeoutTurnsOverride != nil {
		if v, ok := WrapupTaskTimeoutTurnsOverride(agentKey); ok && v > 0 {
			return v
		}
	}
	return resolveWrapupTurns(agentKey) // default沿use per-run roundcount
}

// wrapupSettlementForTask builds settlement for a worker/planner run that is aware
// of the task deadline. See §5 of the design doc:
//   - clamped=true  → thissecondary run bytask deadline 夹逼：because Timeout wrap up=tasktopoint→tasktimeoutword；
//     because MaxTurns wrap up=夹逼windowinsidestepcountfirst耗尽、taskstill剩how manyminute→backfall per-run word。
//   - clamped=false → taskstill早：twotype reason alluse per-run word（i.e.exittransformis wrapupSettlement）。
//
// exchangeto harness of PromptByReason inwrap upwhenby【practical】reason appear场挑，no build whenwrongallocate。
func wrapupSettlementForTask(agentKey string, disabledTools []string, clamped bool) *harness.Settlement {
	perRun := resolveWrapup(agentKey)
	st := &harness.Settlement{
		Prompt:        perRun, // fallback(alsoisnon clamped whentwotype reason ofgetvalue)
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
	if clamped {
		if tt := resolveTaskTimeoutWrapup(agentKey); tt != "" {
			st.PromptByReason = map[harness.TerminalReason]string{
				harness.ReasonTimeout:  tt,     // tasktopoint
				harness.ReasonMaxTurns: perRun, // stepcountfirst耗尽、taskstill剩whentime
			}
			st.MaxTurns = resolveTaskTimeoutTurns(agentKey)
		}
	}
	return st
}
