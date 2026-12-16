package agent

import (
	"encoding/json"
	"fmt"

	"github.com/Autumn-27/artex/db"
	actool "github.com/Autumn-27/norma/tool"
)

const findingIDGuidance = "\n\n**vulnerabilityeditnumberagreement**：finding_id isstandalonevulnerabilityrecord ID；finding_node_id isexplorationnode ID。list_findings / list_task_findings / node_detail / get_task_node_detail of id keepisexplorationnode ID，shouldfromsameonereturnof finding_id readstandaloneeditnumber。get_finding_traffic / bind_finding_traffic usestandalone finding_id。old update_finding_report of finding_id parameterstillpass finding_node_id。notneedto report_finding firstrowofcountcharacteruseatevidencetool，alsonotneed遇toeditnumbererrorafter猜testothercountcharacter。"

// The server supplies the persisted setting. A missing setting/host is off.
// Consulted at assembly and again on writes so an already-running session
// cannot keep binding after the user switches the feature off.
var FindingTrafficBindingEnabled func() bool

func findingTrafficBindingEnabled() bool {
	return FindingTrafficBindingEnabled != nil && FindingTrafficBindingEnabled()
}

// Applied after ToolResolve: user descriptions and prompts remain intact, while
// all actual reporters (including Planner and custom chat agents) see the same
// API contract. Disabled/unbound tools are never reintroduced here.
func findingWorkflowTools(agentKey string, tools []actool.CoreTool) ([]actool.CoreTool, string) {
	if !findingTrafficBindingEnabled() {
		out := make([]actool.CoreTool, 0, len(tools))
		for _, tool := range tools {
			if tool.Name() == "bind_finding_traffic" {
				continue
			}
			if agentKey == "reporter" && (tool.Name() == "traffic_search" || tool.Name() == "traffic_get" || tool.Name() == "traffic_blob") {
				continue
			}
			switch tool.Name() {
			case "report_finding", "add_hint", "add_task_hint":
				// Work on a copy: toggling back on must restore the original schema.
				raw, _ := json.Marshal(tool.InputSchema())
				var schema map[string]any
				if json.Unmarshal(raw, &schema) == nil {
					stripTrafficParameters(schema)
					tool = DecorateTool(tool, tool.Description(), schema)
				}
			}
			out = append(out, tool)
		}
		return out, ""
	}
	out := append([]actool.CoreTool(nil), tools...)
	has := map[string]bool{}
	for i, tool := range out {
		has[tool.Name()] = true
		note := ""
		switch tool.Name() {
		case "report_finding":
			note = "\ndefaultbyreport Agent ineditwritereportfrontcoreforandbindtraffic。abovereportonein evidence inkeepverifycommand、closekeyoutput、alreadyhaveofrealtraffic ID andthatuse途，supplyreport Agent forlightexecutionrecordcorereal；no need toisbindforeheadoutsidecheckpackage。compatibleexpliciti.e.whenbind：traffic_refs or evidence_hint_id cansubmitalreadycorerealofintroduceuse，afteronereadthistaskpointset hint ofstructuretransformintroduceuse；任oneinvalidthenthissecondaryabovereportallfailed。TCP/nopackagenotneedneedthissomeoptionalparameter。return finding_id and finding_node_id dividedo nottableshowstandalonerecordandexplorationnode。"
		case "add_hint", "add_task_hint":
			note = "\nexchangeconnectalreadyconfirmvulnerabilitywhen，inforshouldpromptof traffic_refs inkeepalreadycorerealtrafficof ID、use途、instructionandsmoothsequence（singleitemputtoplayer，batchvolumeputforshould hints 元素），andin text ininstructionitproofoftoolbodyvulnerability。callwaycannotonlyexchangeconnecttextcharacteranddiscardalreadyhavetrafficintroduceuse。notcorerealof候selectcannotdoisevidencepass on。"
		case "get_finding_traffic", "bind_finding_traffic", "list_findings", "list_task_findings", "node_detail", "get_task_node_detail", "update_finding_report":
			note = findingIDGuidance
		}
		if note != "" {
			out[i] = DecorateTool(tool, tool.Description()+note, tool.InputSchema())
		}
	}
	guidance := ""
	if has["report_finding"] || has["add_task_hint"] || has["add_hint"] {
		guidance = "\n\n**trafficevidenceexchangeconnect（optional）**：automaticbinddefaultbyreport Agent invulnerabilityenterlibraryafter、editwritereportfrontcomplete。abovereportoneshouldin evidence keepverifycommand、closekeyoutput、alreadyhaverealtraffic ID andthatuse途，taskincarry intent_id，便atreport Agent 追溯；notmustis了bindforeheadoutsidecheckpackage。Auto / Planner generationisabovereportwhennotneeddiscardexecutiononealreadyhaveofintroduceuse。add_hint / add_task_hint canuse traffic_refs exchangeconnect；expliciti.e.whenbindstillcompatible report_finding of traffic_refs / evidence_hint_id。TCP ornopackagewhencorrectusuallyregister，cannot猜test ID，alsocannotonlyisrepairpackagerepeatprobe。"
		if has["add_task_hint"] && !has["add_hint"] {
			guidance += "\nplatformforwordnotaskabovebelowtextwhen，notdirectcall report_finding；passpassed add_task_hint towardsalreadyhaveforshouldtaskexchangeconnect，bytask Agent register，anduse list_task_findings coreforresult。"
		}
		if has["prove_goal"] || has["goal_met"] {
			guidance += "\ndeterminetargetcompletefront，firstcompletethissecondaryalreadyhaveevidenceofabovereport/exchangeconnect。notneedinevidenceexchangeconnectyetnotcompletewhenonlybecausetextcharactervulnerabilityalreadyregisterthenendtask、cancel Worker；nopackagenotrequireetcwaitorstrongrowcatchpackage。"
		}
	}
	if has["update_finding_report"] && has["bind_finding_traffic"] && has["get_finding_traffic"] {
		guidance += "\n\n**reportfrontautomaticrelationshiptraffic（alreadyopenstart）**：you负责isthissecondarytriggerofvulnerabilitycoreforandbindtraffic，again撰writereport。firstfrom report_finding return JSON or get_task_node_detail / list_task_findings getgetclarifyof finding_id and finding_node_id。readvulnerabilitydetails、forshouldintentofexecutionrecordandalreadyhaveevidenceclearsingle，excellentfirstuseuseabovereportoneexchangeconnectofreal ID。ifthissecondaryverifyis HTTP andtraffictoolcanuse，use traffic_search filter候select，againuse traffic_get one by oneitemcorerealrequest/responseconfirmrealsupportthisvulnerability；domainandwhentimeonlyuseatfilter，notproofreturnbelong。willconfirmofevidencebyrepeatappearsmoothsequenceuse bind_finding_traffic(finding_id, traffic_refs) relationship，select baseline / proof / verification / supporting andinstructionuse途。onlycanoperationthissecondaryvulnerability，notrepeatcreatevulnerabilityorheavynewprobetarget。bindsuccessafterheavynewcall get_finding_traffic getmostnew version，readplaceneedbody，againwillpracticalreadof version dois evidence_version passto update_finding_report（that finding_id parameterstilluse finding_node_id）。alreadyhavebindnotmustrepeatappend。TCP、not采collect、toolnotcanuseornoconfirmcutmatchwhen，skippassedautomaticbind，relyaccording totextcharacter/commandevidencecorrectusuallywritereportandinstructionreason，notgetis凑completetrafficand猜test。bindfailednot宣称success；keepalreadyhaveevidenceandinreportinstructionnotbindreason。"
	}
	if guidance != "" || has["get_finding_traffic"] || has["update_finding_report"] {
		guidance += findingIDGuidance
	}
	return out, guidance
}

func stripTrafficParameters(schema map[string]any) {
	props, _ := schema["properties"].(map[string]any)
	delete(props, "traffic_refs")
	delete(props, "evidence_hint_id")
	if required, ok := schema["required"].([]any); ok {
		kept := required[:0]
		for _, key := range required {
			if key != "traffic_refs" && key != "evidence_hint_id" {
				kept = append(kept, key)
			}
		}
		schema["required"] = kept
	}
	if hints, ok := props["hints"].(map[string]any); ok {
		if items, ok := hints["items"].(map[string]any); ok {
			stripTrafficParameters(items)
		}
	}
}

// HintTrafficSchema is shared by the task-local and cross-task hint tools.
func HintTrafficSchema() map[string]any {
	return map[string]any{"type": "array", "description": "optional：alreadycorerealandforshouldthispromptintoolbodyvulnerabilityoftrafficintroduceuse，keepsmoothsequence；exchangeconnectafter report_finding canpass evidence_hint_id 携carrythissomeintroduceuse。", "items": obj(map[string]any{"traffic_id": str("realtraffic ID"), "role": str("baseline / proof / verification / supporting"), "note": str("thistrafficsupportwhatconclusion")}, "traffic_id")}
}

func (t *ToolSet) findingRefsFromHint(hintID int64, explicit []db.TrafficRef) ([]db.TrafficRef, error) {
	if hintID <= 0 {
		return db.NormalizeTrafficRefs(explicit)
	}
	n, err := t.ts.GetNode(hintID) // local store only: inherited hints cannot supply evidence
	if err != nil {
		return nil, err
	}
	if n == nil || n.Kind != db.KindHint {
		return nil, fmt.Errorf("evidence_hint_id=%d mustisthistaskofpromptnode（inheritpromptnotcandirectuseatbind）", hintID)
	}
	var payload struct {
		Refs []db.TrafficRef `json:"traffic_refs"`
	}
	if err := json.Unmarshal(n.Payload, &payload); err != nil {
		return nil, err
	}
	return db.NormalizeTrafficRefs(append(append([]db.TrafficRef{}, explicit...), payload.Refs...))
}
