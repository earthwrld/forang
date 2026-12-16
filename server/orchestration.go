package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
)

// jsonResult marshals v to a JSON tool result.
func jsonResult(v any) (actool.Result, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return actool.Errorf(err.Error()), nil
	}
	return actool.Text(string(b)), nil
}

// thisfileimplement P2「crosstaskeditarrangetoolcollect」(docs/rundivideeditarrange §2 P2)。thissomeis host tool——needneed
// access Manager(arbitrarytaskof Store)、Engine(paused)、byandbuildtaskprocess,so住in server layer。
// readclasstoolto「appearhave per-task tool」heavytargetedtotargettaskof store aboverun(buildonecounttemporary ToolSet
// and Call thatforshouldtool),fromandrepeatusecompletefulleach othersameof逻辑;controlclass(spawn/pause)directtune Manager/Engine。
// it们像traffictoolonesample seed enter tools table、by agent bind(only绑toeditarrange agent justcansee)。

// hostTools is the runtime host-tool provider fed to ToolAugment: traffic tools
// (gated by capture) + cross-task orchestration tools + user-defined custom tools.
// The second return is the names of custom tools flagged `deferred` (schema
// withheld, routed via SearchExtraTools/ExecuteExtraTool). Per-agent binding still
// decides who actually sees any of them.
//
//nolint:unused // used as the hostTools provider in wireAgentAugment
func (s *Server) hostTools() ([]actool.CoreTool, map[string][]string) {
	tools := append(s.m.HostTools(), s.orchestrationTools()...)
	tools = append(tools, s.findingRetestTools()...)
	tools = append(tools, s.platformTools()...) // platformoperationtool(buildchange skill/tool/MCP，to Auto use)
	custom, err := s.customTools()
	if err != nil {
		log.Printf("[custom-tool] loadfailed: %v", err)
		return tools, nil
	}
	tools = append(tools, custom...)
	// deferred custom tools → name -> its bound agent keys. ToolAugment turns a
	// name into a deferred entry only for agents it's actually bound to (so we don't
	// advertise a tool the per-agent binding will drop from the callable set).
	deferred := map[string][]string{}
	rows, _ := s.m.pg.ListCustomTools()
	for _, t := range rows {
		if t.Deferred && t.Enabled {
			deferred[t.Key] = t.Agents
		}
	}
	return tools, deferred
}

// orchestrationTools returns the cross-task tool set. Bound per-agent via the
// tools table (default: no binding — opt-in for orchestration agents).
func (s *Server) orchestrationTools() []actool.CoreTool {
	return []actool.CoreTool{
		s.toolListTasks(),
		s.toolListLLMProfiles(),
		s.toolSpawnTask(),
		s.toolPauseTask(),
		s.toolGetTaskGraph(),
		s.toolListTaskFindings(),
		s.toolAddHint(),
		s.toolGetWorkerTrace(),
		s.toolListWorkerTraces(),
		s.toolSearchWorkerTraces(),
		s.toolGetTaskNodeDetail(),
		s.toolUpdateFindingReport(),
		s.toolGetFindingTraffic(),
		s.toolBindFindingTraffic(),
	}
}

// --- schema helpers ---

func strParam(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

// parseProfileID reads an LLM profile id from a tool arg that may arrive as a JSON
// number (5) or a numeric string ("5"); returns 0 when absent/unparseable.
func parseProfileID(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil {
		return n
	}
	var str string
	if json.Unmarshal(raw, &str) == nil {
		v, _ := strconv.ParseInt(strings.TrimSpace(str), 10, 64)
		return v
	}
	return 0
}

func objSchema(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		req := make([]any, len(required))
		for i, r := range required {
			req[i] = r
		}
		m["required"] = req
	}
	return m
}

func roTool(name, desc string, schema map[string]any, run func(context.Context, json.RawMessage) (actool.Result, error)) actool.CoreTool {
	return actool.Build(actool.Spec{
		Name: name, Description: desc, Schema: schema,
		ReadOnly:   func(json.RawMessage) bool { return true },
		Concurrent: func(json.RawMessage) bool { return true },
		Permissions: func(context.Context, json.RawMessage, permission.Context) permission.Decision {
			return permission.Allowed()
		},
		Run: func(ctx context.Context, in json.RawMessage, _ *actool.ToolContext) (actool.Result, error) {
			return run(ctx, in)
		},
	})
}

func wrTool(name, desc string, schema map[string]any, run func(context.Context, json.RawMessage) (actool.Result, error)) actool.CoreTool {
	return actool.Build(actool.Spec{
		Name: name, Description: desc, Schema: schema,
		Permissions: func(context.Context, json.RawMessage, permission.Context) permission.Decision {
			return permission.Allowed()
		},
		Run: func(ctx context.Context, in json.RawMessage, _ *actool.ToolContext) (actool.Result, error) {
			return run(ctx, in)
		},
	})
}

// delegateToTask resolves the `task_id` in the input, builds a ToolSet bound to
// that task's store, strips task_id, and calls the chosen per-task tool — so the
// cross-task read reuses the exact in-task logic against another task.
func (s *Server) delegateToTask(ctx context.Context, in json.RawMessage, pick func(*agent.ToolSet) actool.CoreTool) (actool.Result, error) {
	var head struct {
		TaskID string `json:"task_id"`
	}
	_ = json.Unmarshal(in, &head)
	if strings.TrimSpace(head.TaskID) == "" {
		return actool.Errorf("task_id isrequired"), nil
	}
	t, ok := s.m.Task(head.TaskID)
	if !ok {
		return actool.Errorf("task not existin: " + head.TaskID), nil
	}
	var m map[string]json.RawMessage
	_ = json.Unmarshal(in, &m)
	delete(m, "task_id")
	inner, _ := json.Marshal(m)
	tsx := agent.NewToolSet(t.Store, "orchestrator")
	if s.m.Assets() != nil {
		tsx.SetAssetStore(s.m.Assets(), s.m.Assets().Companies())
	}
	tsx.SetNotify(t.Notify)         // passuseawake（no专usecallbackofwriteoperationgoit；readtoolis no-op）
	tsx.SetNotifyHint(t.NotifyHint) // add_hint → recordoneitem「personnew了 N item战略prompt：…」triggerandawake planner
	return pick(tsx).Call(ctx, inner, nil)
}

// --- tools ---

func (s *Server) toolListTasks() actool.CoreTool {
	return roTool("list_tasks",
		"columnoutputalltask(id/description/target/status/runwhenlong/fathertask/LLM configuration)，editarrange agent useit掌握fullscope、lookwhichsometask卡太久、respectiveusewhichcount LLM。runwhenlong：running=create→appearin，final state=create→mostafterlivemove(second)。llm_profile：task planner/worker useofconfigurationname，(activateconfiguration)=followrandomfullscopeactivate。",
		objSchema(map[string]any{}),
		func(context.Context, json.RawMessage) (actool.Result, error) {
			lastAct, _ := s.m.PG().LastActivityAll()
			// id -> name to resolve each task's pinned LLM profile.
			profName := map[int64]string{}
			if profs, err := s.m.pg.ListProfiles(); err == nil {
				for _, p := range profs {
					profName[p.ID] = p.Name
				}
			}
			out := make([]map[string]any, 0)
			for _, t := range s.m.List() {
				status := s.deriveTaskStatus(t)
				end := lastAct[t.ExpID]
				if live := s.engine.LastActivity(t.ID); live > end {
					end = live
				}
				dur := int64(0)
				if status == "running" {
					dur = time.Now().Unix() - t.CreatedAt
				} else if end > t.CreatedAt {
					dur = end - t.CreatedAt
				}
				row := map[string]any{"id": t.ID, "description": t.Description, "goal": t.Goal, "status": status, "run_seconds": dur}
				if t.ParentRef != "" {
					row["parent_ref"] = t.ParentRef
				}
				llmState := t.llmStateSnapshot()
				if llmState.ProfileID == nil {
					row["llm_profile"] = "(activateconfiguration)"
				} else if n, ok := profName[*llmState.ProfileID]; ok {
					row["llm_profile"] = n
				} else {
					row["llm_profile"] = fmt.Sprintf("#%d(alreadydelete)", *llmState.ProfileID)
				}
				out = append(out, row)
			}
			return jsonResult(out)
		})
}

// toolListLLMProfiles lists the available LLM profiles (name/model/active) so an
// orchestration agent can pick one for spawn_task's llm_profile. Never leaks keys.
func (s *Server) toolListLLMProfiles() actool.CoreTool {
	return roTool("list_llm_profiles",
		"columnoutputcanuseof LLM configuration(profile)：id、name、model、format、iselseiscurrentactivateconfiguration。use id to spawn_task of llm_profile_id parameterpointsetsubtask专belong LLM（such asreconnaissanceuse便宜model、exploitusestrongmodel）。notcontain API Key。",
		objSchema(map[string]any{}),
		func(context.Context, json.RawMessage) (actool.Result, error) {
			profs, err := s.m.pg.ListProfiles()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			out := make([]map[string]any, 0, len(profs))
			for _, p := range profs {
				out = append(out, map[string]any{
					"id": p.ID, "name": p.Name, "model": p.Model, "format": p.Format, "is_active": p.IsDefault,
				})
			}
			return jsonResult(map[string]any{"profiles": out})
		})
}

func (s *Server) toolSpawnTask() actool.CoreTool {
	return wrTool("spawn_task",
		"createonecountsubtaskandstartexplorationengine，return task_id。useattooneitem事(such asoneway题/onecounttarget)sendbecomestandalonetask。parent_ref optional：fillcurrenteditarrangerelationshipoffathertask id dofathersubrelationship。",
		objSchema(map[string]any{
			"description":            strParam("taskdescription(简短title)"),
			"goal":                   strParam("tasktarget(needreachbecomewhat)"),
			"parent_ref":             strParam("optional：fathertask id(dofathersubrelationship)"),
			"source_task_ids":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": fmt.Sprintf("optional：onlyreadinheritofsourcetask id columntable(mostmultiple %d count)。subtaskcanonlyreadintroduceusethissometaskalready探brightofasset/conclusiondoisstartpoint；and parent_ref ofpurefathersubpointernotsame，thisiscontentinherit。", db.MaxTaskSourceCount)},
			"llm_profile_id":         map[string]any{"type": "integer", "description": "optional：pointsetthissubtask planner/worker useof LLM configuration id(see list_llm_profiles)；keepemptytheninheritfathertask、againbackexitfullscopeactivateconfiguration"},
			"timeout_seconds":        map[string]any{"type": "integer", "description": "optional：taskleveltimeout(second)。topointaftertriggerexcellent雅wrap upandenter timeout final state；keepemptyor 0 = notlimitwhen"},
			"plan_heartbeat_seconds": map[string]any{"type": "integer", "description": "optional：planner heartskiptriggerinterval(second)。距aboveroundplanningend/taskstartfullthisvalueandperiodtimenotrigger → triggeroneroundplanning(fallback死锁 + awakego监督飞rowinof worker)。keepemptyor 0 = default 600(10min)；"},
			"seed_first_intent":      map[string]any{"type": "boolean", "description": "optional：forat简singletaskcanopenstart，createwhendirectbelowsendoneitemtypesubintent(content=description+target)let worker 免etcfirstround planner directopenruntest；default false(gostandardfirstplanningagainexecution)。"},
		}, "description", "goal"),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Description          string          `json:"description"`
				Goal                 string          `json:"goal"`
				ParentRef            string          `json:"parent_ref"`
				SourceTaskIDs        []string        `json:"source_task_ids"`
				LLMProfileID         json.RawMessage `json:"llm_profile_id"`
				TimeoutSeconds       int             `json:"timeout_seconds"`
				PlanHeartbeatSeconds int             `json:"plan_heartbeat_seconds"`
				SeedFirstIntent      bool            `json:"seed_first_intent"`
			}
			_ = json.Unmarshal(in, &a)
			if strings.TrimSpace(a.Description) == "" {
				a.Description = "notlifenametask"
			}
			if strings.TrimSpace(a.Goal) == "" {
				return actool.Errorf("goal isrequired"), nil
			}
			if a.TimeoutSeconds < 0 {
				a.TimeoutSeconds = 0
			}
			// onlyreadinheritsourcetask：countvolumelimit + each id valid/goheavy/existin，checkrulethenand HTTP buildtaskonecause。
			if len(a.SourceTaskIDs) > db.MaxTaskSourceCount {
				return actool.Errorf(fmt.Sprintf("relationshiptaskmostmultipleselect %d count", db.MaxTaskSourceCount)), nil
			}
			sourceIDs := make([]int64, 0, len(a.SourceTaskIDs))
			seenSources := map[int64]bool{}
			for _, raw := range a.SourceTaskIDs {
				id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
				if err != nil || id <= 0 || seenSources[id] {
					return actool.Errorf("relationshiptask id invalidorrepeat"), nil
				}
				if _, ok := s.m.Task(strconv.FormatInt(id, 10)); !ok {
					return actool.Errorf(fmt.Sprintf("relationshiptask #%d not existin", id)), nil
				}
				seenSources[id] = true
				sourceIDs = append(sourceIDs, id)
			}
			// LLM profile resolution: explicit id > inherit parent's pin > active(nil).
			var pin *int64
			if id := parseProfileID(a.LLMProfileID); id > 0 {
				if _, ok := s.loadProfileConfig(id); !ok {
					return actool.Errorf(fmt.Sprintf("LLM configuration #%d not existinornotsettings API Key", id)), nil
				}
				pin = &id
			} else if a.ParentRef != "" {
				if pt, ok := s.m.Task(a.ParentRef); ok {
					pin = pt.LLMProfileID
				}
			}
			var llmIDs []int64
			if pin != nil {
				llmIDs = []int64{*pin}
			}
			t, err := s.m.CreateTaskWithOptions(a.Description, a.Goal, db.TaskCreateOptions{
				SourceTaskIDs:        sourceIDs,
				LLMProfileIDs:        llmIDs,
				TimeoutSeconds:       a.TimeoutSeconds,
				PlanHeartbeatSeconds: a.PlanHeartbeatSeconds,
			})
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			if a.ParentRef != "" {
				t.ParentRef = a.ParentRef
				if id, e := strconv.ParseInt(t.ID, 10, 64); e == nil {
					_ = s.m.PG().SetParentRef(id, a.ParentRef)
				}
			}
			// totalenjoyofbuildafterprocess,and HTTP buildtask(server.go createTask)repeatusesameonesegment launchTask:
			// seed + afterplatformcanseegrounddotargetdividesolve(th0round/LLMstep/one by oneitemgoal) + engine.Run。
			// seed_first_intent default false(standardfirstplanningagainexecution);简singletaskcanopenstartdirectbelowsendone work test。
			s.launchTask(t, a.Description+" "+a.Goal, a.SeedFirstIntent)
			return actool.Text(fmt.Sprintf("task created: %s", t.ID)), nil
		})
}

func (s *Server) toolPauseTask() actool.CoreTool {
	return wrTool("pause_task", "pausedpointsettask(stoppedthat planner/worker 循环)。",
		objSchema(map[string]any{"task_id": strParam("needpausedoftask id")}, "task_id"),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				TaskID string `json:"task_id"`
			}
			_ = json.Unmarshal(in, &a)
			t, ok := s.m.Task(a.TaskID)
			if !ok {
				return actool.Errorf("task not existin: " + a.TaskID), nil
			}
			if _, err := s.applyTaskControlWithCause(t, "pause", agent.AbortPausedByOrchestrator); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			return actool.Text("task paused: " + a.TaskID), nil
		})
}

func (s *Server) toolGetTaskGraph() actool.CoreTool {
	return roTool("get_task_graph", "readpointsettaskofexplorationimagetotal览(same graph_overview：assetcountcount/frontier/discovery/coverageetc)，use task_id pointsettask。",
		objSchema(map[string]any{"task_id": strParam("task id")}, "task_id"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).GraphOverviewTool)
		})
}

func (s *Server) toolListTaskFindings() actool.CoreTool {
	return roTool("list_task_findings", "readpointsettaskofconfirmvulnerability(contain flag/PoC；eachcarry id/task_id/intent_id/vulnclass/severity/summary/status)，use task_id pointsettask。",
		objSchema(map[string]any{"task_id": strParam("task id")}, "task_id"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).ListFindingsTool)
		})
}

func (s *Server) toolAddHint() actool.CoreTool {
	return wrTool("add_task_hint", "topointsettaskinjection战略prompt(thistaskof planner belowroundgenerateintentwhensessionreadto)。\n"+
		"★excellentfirstbatchvolume：multipleitempromptputenter hints countgrouponesecondarysubmit（return ids countgroup，and hints etclongsamesequence，faileditem id=0）；singleitemthenomit hints directtotoplayer text。",
		objSchema(map[string]any{
			"task_id":      strParam("task id"),
			"hints":        map[string]any{"type": "array", "description": "【excellentfirstusethiscount】promptcountgroup，each元素fieldsametoplayer（text/asset_ids/traffic_refs）。", "items": objSchema(map[string]any{"text": strParam("promptcontent"), "asset_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}}, "traffic_refs": agent.HintTrafficSchema()})},
			"text":         strParam("[singleitem] promptcontent"),
			"traffic_refs": agent.HintTrafficSchema(),
			"asset_ids":    map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "anchorsetofasset id（optional，0/1/multiple；thistaskinsideofasset id）"},
		}, "task_id"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).AddHintTool)
		})
}

func (s *Server) toolGetWorkerTrace() actool.CoreTool {
	return roTool("get_task_worker_trace",
		"lookpointsettaskherecertain work(intent)ofexecutionpassedjourney：get_task_worker_trace(task_id, intent_id) lookstepsummary；againcarry step_ids=[...] getthathow manystepcompletecontent(onesecondarymostmultiple 5 count,multiplepassonlyreturnfront 5 count)。",
		objSchema(map[string]any{
			"task_id":   strParam("task id"),
			"intent_id": map[string]any{"type": "integer", "description": "intent id(thistaskhereof work)"},
			"step_ids":  map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "optional：needgetcompletecontentofstep id(onesecondarymostmultiple 5 count,multiplepassonlyreturnfront 5 count,thatremainingin omitted_step_ids herecolumnoutput)"},
		}, "task_id", "intent_id"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).GetWorkerTraceTool)
		})
}

func (s *Server) toolListWorkerTraces() actool.CoreTool {
	return roTool("list_task_worker_traces", "columnoutputpointsettaskhererunpassedwhichsome work(intent) + respectivestepcount，useatdiscoverywhichsome work valueget翻look(againuse get_task_worker_trace)。",
		objSchema(map[string]any{"task_id": strParam("task id")}, "task_id"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).ListWorkerTracesTool)
		})
}

func (s *Server) toolSearchWorkerTraces() actool.CoreTool {
	return roTool("search_task_worker_traces", "inpointsettaskherebyclosekeycharactersearchall work ofexecutionpassedjourney(returnhitstepsummary + intent_id)。",
		objSchema(map[string]any{"task_id": strParam("task id"), "q": strParam("searchclosekeycharacter")}, "task_id", "q"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).SearchWorkerTracesTool)
		})
}

func (s *Server) toolGetTaskNodeDetail() actool.CoreTool {
	return roTool("get_task_node_detail",
		"readpointsettaskherecertainexplorationimagenodeofcompletecontent(discovery/fact/intent/target：summary + details/evidence/PoC)。id isexplorationnode id(such as report_finding return、or list_task_findings hereof id)。writevulnerabilityreportfrontuseitgetthisvulnerabilityofcompleteevidence。",
		objSchema(map[string]any{
			"task_id": strParam("task id"),
			"id":      map[string]any{"type": "integer", "description": "explorationimagenode id(nonasset id)"},
		}, "task_id", "id"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			return s.delegateToTask(ctx, in, (*agent.ToolSet).NodeDetailTool)
		})
}

// toolUpdateFindingReport writes/overwrites a finding's detailed Markdown report.
// finding_id is the id report_finding returned ("finding recorded: <id>", the
// finding node id). The write (SetFindingReportByNodeID) is keyed by node_id and
// task-agnostic, so this host tool needs no task_id / exploration store.
func (s *Server) toolUpdateFindingReport() actool.CoreTool {
	return wrTool("update_finding_report",
		"isalreadyregisterofvulnerabilitywriteenter/update【detailedreport】(Markdown fulltext,wholesegmentcoverageoldcontent)。finding_id pass report_finding returnofthatcount id(\"finding recorded: <id>\" hereofcountcharacter)。reportsuggestionpackagecontain:vulnerability概述、affectandharm、repeatappearstep、evidence/PoC、fixedsuggestion。",
		objSchema(map[string]any{
			"finding_id":       map[string]any{"type": "integer", "description": "targetvulnerability id(report_finding returnof id)"},
			"report":           strParam("detailedreportfulltext,Markdown format"),
			"evidence_version": map[string]any{"type": "integer", "description": "get_finding_traffic returnofevidence version；useat防止reportcoveragenewofevidencechange"},
		}, "finding_id", "report"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				EvidenceVersion *int64          `json:"evidence_version"`
				FindingID       json.RawMessage `json:"finding_id"`
				Report          string          `json:"report"`
			}
			_ = json.Unmarshal(in, &a)
			nodeID := parseProfileID(a.FindingID) // repeatuse「countcharacterorcountcharactercharacterstring」parse
			if nodeID <= 0 {
				return actool.Errorf("finding_id invalid"), nil
			}
			n, err := s.m.pg.SetFindingReportVersionByNodeID(ctx, nodeID, a.Report, a.EvidenceVersion)
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			if n == 0 {
				return actool.Errorf(fmt.Sprintf("not found finding_id=%d forshouldofvulnerabilityrecord(firstuse report_finding register)", nodeID)), nil
			}
			return actool.Text(fmt.Sprintf("finding %d report updated (%d chars)", nodeID, len(a.Report))), nil
		})
}

// deriveTaskStatus mirrors listTasks' status derivation for the list_tasks tool.
func (s *Server) deriveTaskStatus(t *Task) string {
	lifecycle := t.lifecycleSnapshot()
	switch {
	case isTerminalStatus(lifecycle.Status):
		return lifecycle.Status
	case lifecycle.Paused || s.engine.IsPaused(t.ID):
		return "paused"
	case s.engine.ReadyFor(t) && s.engine.Started(t.ID):
		return "running"
	}
	return "created"
}

// orchestrationToolSeeds seeds the cross-task tools into the tools table so they
// are bindable per-agent (default: bound to nobody — opt-in for orchestration
// agents). First-insert only, like the traffic seeds.
func (s *Server) seedOrchestrationTools() {
	// task-op + platform tools default-bind to the built-in Auto agent (itdaygenerateusecome
	// operationplatform)。SeedTool first插entertake effect;老libraryalready seed ofrowby seedAutoDefaultBindings repair绑。
	autoAgents, _ := json.Marshal([]string{"auto"})
	for _, t := range s.orchestrationTools() {
		schema, _ := json.Marshal(t.InputSchema())
		bindings := autoAgents
		if t.Name() == "bind_finding_traffic" {
			bindings = json.RawMessage(`["reporter"]`)
		}
		_ = s.m.PG().SeedTool(t.Name(), t.Description(), schema, bindings)
	}
	for _, t := range s.platformTools() {
		schema, _ := json.Marshal(t.InputSchema())
		_ = s.m.PG().SeedTool(t.Name(), t.Description(), schema, autoAgents)
	}
	s.refreshBuiltinToolSchemas()
	s.seedAutoDefaultBindings()
	s.seedPlannerDefaultBindings()
	s.seedPlannerListAssetsBinding()
	s.seedCompanyScopeRebind()
	s.seedWorkerReadToolsUnbind() // list_facts/list_companies/list_worker_traces from worker defaultunbind(onesecondaryability)
	s.seedWorkerReadbackRebind()  // fixedold迁movemistakedelete：to search_all_worker_traces/get_worker_trace/node_detail repair绑back worker(onesecondaryability)
	s.seedAutoReportFindingBinding()
	s.unbindGoalMetDefault()
	s.reseedGoalsPrompt()             // goals promptwordaddenter「抽operationconstraint」step → oldlibraryappendoneversionnewdefault(onesecondaryability)
	s.reseedMainAgentPrompt()         // mainagent promptwordaddenter「targetreachbecomeafter add_intent reverseaskiselsebuildtarget」(onesecondaryability)
	s.reseedPlannerPrompt()           // planner promptword:heavywrite「0 intent」correctwhenmanageby + addvolumetransform验receivecorefor(onesecondaryability)
	s.reseedWorkerPrompt()            // worker promptword:addelsesetconclusionevidencethreshold(onesecondaryability)
	s.seedReporterAgent()             // predictset「report撰write」agent + toolbind + finding triggerdevice(onesecondaryability)
	s.upgradeReporterTriggerMessage() // 老libraryrepair迁move:let reporter backpass evidence_version(onesecondaryability)
	s.seedFindingTrafficTools()       // increaseaddoptionalevidenceparameterandonlyreadevidencetool，keepuserconfiguration
	s.seedFindingWorkflowTools()
	// 注：pentest ofdefaulttoolbindno need to迁move——BuiltinToolSeeds infullnewinitialtransformwhenthento
	// list_assets/insert_assets/report_finding/list_findings/list_companies connectsame
	// pentest onestart seed 好了（itemeyeyetnooldlibrary，notdo迁move）。
}

// refreshBuiltinToolSchemas propagates code schema/description changes on the
// orchestration + platform tools into already-seeded rows ONCE per version flag —
// SeedTool is first-insert-only, so a new param (e.g. spawn_task of llm_profile) never
// reaches an old DB otherwise. Preserves each tool's agent binding + enabled flag.
// Bump the flag whenever these tools' schemas/descriptions change in code.
func (s *Server) refreshBuiltinToolSchemas() {
	const flag = "tool_schema_refresh_v7_list_facts_paging"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	tools := append(s.orchestrationTools(), s.platformTools()...)
	for _, t := range tools {
		schema, _ := json.Marshal(t.InputSchema())
		if err := s.m.pg.RefreshToolDefaults(t.Name(), t.Description(), schema); err != nil {
			log.Printf("[tools] refresh %s schema failed: %v", t.Name(), err)
		}
	}
	// samewhentosomebuilt-in agent tool刷becomecodedefault：
	//   - goal_met：oldlibrary seed ofdescriptioncarry“endthisroundplanning”ofmislead，sessionlet planner toitwhenbecome
	//     “endemptyround”ofhandsegment、刚openrunthenmistakejudgewholecounttaskcomplete。
	//   - insert_assets：new related enterjoin(markassetiselseandcurrenttaskeach otherclose、decidesetiselseentercoveragedegree)，
	//     SeedTool first插enteronly，oldlibraryalready seed of schema elsethenreceivenottothiscountnewparameter。
	//   - list_facts：changeisdividepage，new limit/before/q enterjoin；oldlibraryalready seed ofempty schema elsethen
	//     intoolmanagepageshow「noparameter」，modelalsogetnottothisseveralparameterinstruction。
	refreshBuiltin := map[string]bool{"goal_met": true, "insert_assets": true, "list_facts": true}
	for _, sd := range agent.BuiltinToolSeeds() {
		if !refreshBuiltin[sd.Key] {
			continue
		}
		schema, _ := json.Marshal(sd.Schema)
		if err := s.m.pg.RefreshToolDefaults(sd.Key, sd.Desc, schema); err != nil {
			log.Printf("[tools] refresh %s desc failed: %v", sd.Key, err)
		}
	}
	_ = s.m.pg.SetSetting(flag, "true")
	log.Printf("[tools] alreadyrefresh orchestration/platform tool schema tocodedefault(onesecondaryability)")
}

// unbindGoalMetDefault removes goal_met's default "planner" binding ONCE (guarded by
// a settings flag), so existing DBs match the new default of NO agent. goal_met bypasses
// per-goal prove_goal to declare the whole task done — powerful/risky and redundant with
// the prove_goal→auto-complete path — so it ships unbound; users can re-bind it per agent
// in the UI. A user's own binding to another agent is untouched (we only strip planner).
func (s *Server) unbindGoalMetDefault() {
	const flag = "goal_met_unbind_default_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	if err := s.m.pg.RemoveAgentFromTool("planner", "goal_met"); err != nil {
		log.Printf("[tools] goal_met unbind planner failed: %v", err)
		return
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// reseedGoalsPrompt to goals targetdecomposedeviceofpromptword刷become【currentcodedefault】——becauseisdefaultbodynew了
// 「first抽operationconstraint(set_constraints)againsplittarget」thisonestep,and SeedPromptIfEmpty first插enteronly,oldlibrary
// alreadyhaveof version 1 receivenottothisstep。thishereuseversionmanage【appendonecountnewversion】andcutpassedgo(ResetPromptToDefault),
// oldofversionstillkeepinhistoryhere,userifcustompassedcanfromversionrecordfindback。settings flag 守卫 → onlydoonesecondary;
// byafterdefaultagainchangethen bump thiscount flag。fullnewlibraryno need toprocess(SeedPromptIfEmpty already seed mostnewdefault)。
func (s *Server) reseedGoalsPrompt() {
	const flag = "goals_prompt_constraint_step_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	defer func() { _ = s.m.pg.SetSetting(flag, "true") }() // no论successandelseonlyattemptonesecondary
	a, err := s.m.pg.GetAgentByKey("goals")
	if err != nil || a == nil {
		return // fullnewlibraryyetnotbuild agent rowwhen,seedPrompts sessiondirect seed mostnewdefault,no need tothis迁move
	}
	tmpl := agent.BuiltinPromptSeeds()["goals"]
	if tmpl == "" {
		return
	}
	// fullnewlibrary seedPrompts already seed mostnewdefault → currentversionalreadyetcatcodedefault,notmustagainappendrepeatversion。
	if cur, err := s.m.pg.CurrentPrompt(a.ID); err == nil && cur == tmpl {
		return
	}
	if _, err := s.m.pg.ResetPromptToDefault(a.ID, tmpl); err != nil {
		log.Printf("[prompts] goals promptwordheavy刷isnewdefaultfailed: %v", err)
		return
	}
	log.Printf("[prompts] goals promptwordalreadyappendnewdefaultversion(addenter抽operationconstraintstep,onesecondaryability)")
}

// reseedMainAgentPrompt to mainagent promptword刷become【currentcodedefault】——defaultbodynew了「targetall
// reachbecomeafter add_intent straight投intentwhen,reverseaskpersoniselseregisteriscorrecttypetarget」thissegmentintroduceguide,and SeedPromptIfEmpty first插enter
// only,oldlibraryalreadyhaveversionreceivenotto。useversionmanage【appendonecountnewversion】andcutpassedgo(ResetPromptToDefault),oldversionstill
// keepinhistoryhere,userifcustompassedcanfromversionrecordfindback。settings flag 守卫 → onlydoonesecondary。fullnewlibraryno need toprocess
// (SeedPromptIfEmpty already seed mostnewdefault)。and reseedGoalsPrompt completefullsameconstruct。
func (s *Server) reseedMainAgentPrompt() {
	const flag = "mainagent_prompt_goalless_intent_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	defer func() { _ = s.m.pg.SetSetting(flag, "true") }() // no论successandelseonlyattemptonesecondary
	a, err := s.m.pg.GetAgentByKey("mainagent")
	if err != nil || a == nil {
		return // fullnewlibraryyetnotbuild agent rowwhen,seedPrompts sessiondirect seed mostnewdefault,no need tothis迁move
	}
	tmpl := agent.BuiltinPromptSeeds()["mainagent"]
	if tmpl == "" {
		return
	}
	// fullnewlibrary seedPrompts already seed mostnewdefault → currentversionalreadyetcatcodedefault,notmustagainappendrepeatversion。
	if cur, err := s.m.pg.CurrentPrompt(a.ID); err == nil && cur == tmpl {
		return
	}
	if _, err := s.m.pg.ResetPromptToDefault(a.ID, tmpl); err != nil {
		log.Printf("[prompts] mainagent promptwordheavy刷isnewdefaultfailed: %v", err)
		return
	}
	log.Printf("[prompts] mainagent promptwordalreadyappendnewdefaultversion(addentertargetreachbecomeafterreverseaskbuildtarget,onesecondaryability)")
}

// reseedPlannerPrompt to planner promptword刷become【currentcodedefault】——defaultbodydo了精简heavyconstruct,andto「克make」lowerlevelis
// onlygoheavy、new「deepdegreeexcellentfirstatcoveragedegree」「hard底thread:targetnotreachbecomeandnoinrunintentmustproduceoutput」、toelsesetconclusionrepeatcoreaddaboveboundary。
// eachsecondarydefaulthavereal质changethen bump belowfaceof flag(current v2)letexistvolumeoldlibraryagain刷onesecondary。SeedPromptIfEmpty first插enteronly,oldlibraryalreadyhaveversionreceivenotto,故useversionmanage
// 【appendonecountnewversion】andcutpassedgo(ResetPromptToDefault),oldversionstillkeepinhistoryhere,userifcustompassedcanfromversionrecord
// findback。settings flag 守卫 → onlydoonesecondary。fullnewlibraryno need toprocess(SeedPromptIfEmpty already seed mostnewdefault)。and
// reseedGoalsPrompt completefullsameconstruct。
func (s *Server) reseedPlannerPrompt() {
	const flag = "planner_prompt_compact_realistic_v2"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	defer func() { _ = s.m.pg.SetSetting(flag, "true") }() // no论successandelseonlyattemptonesecondary
	a, err := s.m.pg.GetAgentByKey("planner")
	if err != nil || a == nil {
		return // fullnewlibraryyetnotbuild agent rowwhen,seedPrompts sessiondirect seed mostnewdefault,no need tothis迁move
	}
	tmpl := agent.BuiltinPromptSeeds()["planner"]
	if tmpl == "" {
		return
	}
	// fullnewlibrary seedPrompts already seed mostnewdefault → currentversionalreadyetcatcodedefault,notmustagainappendrepeatversion。
	if cur, err := s.m.pg.CurrentPrompt(a.ID); err == nil && cur == tmpl {
		return
	}
	if _, err := s.m.pg.ResetPromptToDefault(a.ID, tmpl); err != nil {
		log.Printf("[prompts] planner promptwordheavy刷isnewdefaultfailed: %v", err)
		return
	}
	log.Printf("[prompts] planner promptwordalreadyappendnewdefaultversion(精简heavyconstruct+克makelowerlevelgoheavy+deepdegreeexcellentfirst+elsesetrepeatcoreaboveboundary,onesecondaryability)")
}

// reseedWorkerPrompt to worker promptword刷become【currentcodedefault】——defaultbody record_fact segmentdeletedrop了「elsesetclassconclusion
// write观察+试探abilityreadway」wholesentence、andto confidence(observed/inferred)and「iselse穷尽thisintenthandsegment」solve耦(thissome易misleadplanningone),
// samewhento facts countgroupdivideitemreceive紧is「彼thiscompletefullstandalone、unable toreturnand」of极少countexampleoutside。bump flag 至 v3 letexistvolumeoldlibraryagain刷onesecondary。
// SeedPromptIfEmpty first插enteronly,oldlibraryalreadyhaveversionreceivenotto,故useversionmanage【appendonecountnewversion】andcutpassedgo,oldversionstillkeepinhistoryherecanfindback。
// settings flag 守卫 → onlydoonesecondary。fullnewlibraryno need toprocess。and reseedGoalsPrompt completefullsameconstruct。
func (s *Server) reseedWorkerPrompt() {
	const flag = "worker_prompt_compact_v4"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	defer func() { _ = s.m.pg.SetSetting(flag, "true") }() // no论successandelseonlyattemptonesecondary
	a, err := s.m.pg.GetAgentByKey("worker")
	if err != nil || a == nil {
		return // fullnewlibraryyetnotbuild agent rowwhen,seedPrompts sessiondirect seed mostnewdefault,no need tothis迁move
	}
	tmpl := agent.BuiltinPromptSeeds()["worker"]
	if tmpl == "" {
		return
	}
	// fullnewlibrary seedPrompts already seed mostnewdefault → currentversionalreadyetcatcodedefault,notmustagainappendrepeatversion。
	if cur, err := s.m.pg.CurrentPrompt(a.ID); err == nil && cur == tmpl {
		return
	}
	if _, err := s.m.pg.ResetPromptToDefault(a.ID, tmpl); err != nil {
		log.Printf("[prompts] worker promptwordheavy刷isnewdefaultfailed: %v", err)
		return
	}
	log.Printf("[prompts] worker promptwordalreadyappendnewdefaultversion(checkabovebelowtextsegmentreceive敛is list_assets/list_findings,remove list_facts/node_detail/asset_neighbors,onesecondaryability)")
}

// reporterToolCallMessage mustnoitemitemrequirefirstreadonesecondary get_finding_traffic againwritereport。
// thistoolisonlyreadof、「notdependency捕获openclose」,automaticbindclosenotcloseallcanreadtomanualbindofevidence。ifthishere
// writebecome「enableautomaticbindjustread」,defaultcloseconfigurationbelow reporter thenwill notpass evidence_version,
// SetFindingReportVersionByNodeID 便by legacy semanticwrite -1,vulnerabilitydetailsand Markdown export
// fromthisusually驻「evidencealreadychange，reportwaitupdate」,and UI abovenoanyenterportcantoitcleardrop。
const reporterToolCallMessage = "aboveface刚haveonecountvulnerabilityby report_finding register。pleasereadreturn JSON of finding_id（standalonevulnerabilityrecord ID）and finding_node_id（explorationnode ID），" +
	"firstuse get_finding_traffic(finding_id) readcurrentevidenceclearsingleandthat version（emptyclearsingleiscorrectusually情况，lightusuallywritereport）；" +
	"ifrunpointintroduceenableautomaticbind，inreadfrontfirstcorerealandrelationshipthissecondaryvulnerabilityoftraffic。nodedetailsuseuse finding_node_id。" +
	"mostaftercall update_finding_report(finding_id=finding_node_id, report, evidence_version=practicalreadversion) save，" +
	"evidence_version mustpass，elsethenreportsessionbypermanentmarkiswaitupdate。notneed混usetwotypeeditnumber。"

// oldversiontriggermessage(0.3.8 andmore早)。onlyhavestillanditone by onecharactereach othersameofrecordjustsessionby迁movecoverage，userchangepassedofmaintainas is。
const reporterToolCallMessageV1 = "aboveface刚haveonecountvulnerabilityby report_finding register。pleasefromtriggerabovebelowtextheregetoutput finding_id" +
	"（toolreturn \"finding recorded: <id>\" hereofcountcharacter）andtask id，byyouof职责撰writethisvulnerabilityofdetailedreport，" +
	"mostaftercall update_finding_report(finding_id, report) save。"

// upgradeReporterTriggerMessage to老libraryherestillisdefaulttext案of reporter triggermessage刷becomenewversion。
// seedReporterAgent receive reporter_agent_seed_v1 守卫andonlyincreate agent whenwritetriggerdevice，so
// upgradelevelabovecomeoflibrarygetnottonewtext案 —— tool schema by seedFindingTrafficTools repaircomplete了
// evidence_version，butnoany东西告诉 reporter gouseit。onesecondaryability，andonlycoveragenotbychangemoveoftext案。
func (s *Server) upgradeReporterTriggerMessage() {
	const flag = "reporter_trigger_evidence_version_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	defer func() { _ = s.m.pg.SetSetting(flag, "true") }() // onlyattemptonesecondary
	triggers, err := s.m.pg.ListTriggersFor("reporter")
	if err != nil {
		log.Printf("[reporter] readtriggerdevicefailed: %v", err)
		return
	}
	for _, t := range triggers {
		if !t.OnToolCall || t.ToolCallMessage != reporterToolCallMessageV1 {
			continue // userchangepassedornotis finding triggerdevice，notmove。
		}
		t.ToolCallMessage = reporterToolCallMessage
		if err := s.m.pg.UpdateTrigger(t); err != nil {
			log.Printf("[reporter] upgradeleveltriggermessagefailed: %v", err)
			return
		}
		log.Printf("[reporter] triggermessagealreadyupgradelevelisreadandbackpass evidence_version")
	}
}

// seedReporterAgent predictsetonecount「report撰write」custom agent(builtin=false，canin UI edit/delete)：
// bind update_finding_report + taskcheckinquiretool，andhangonecount「report_finding bycalli.e.trigger」of
// triggerdevice —— eachregisteronecountvulnerabilitythen唤startitwritedetailedreport。onesecondaryability(settings flag 守卫)：userdeletedropafternotagainheavybuild。
// dependency：orchestration toolalreadyinthisfunctioncountaboveway SeedTool enterlibrary，故bindgetabove。
func (s *Server) seedReporterAgent() {
	const flag = "reporter_agent_seed_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	defer func() { _ = s.m.pg.SetSetting(flag, "true") }() // no论successandelseonlyattemptonesecondary

	if exist, _ := s.m.pg.GetAgentByKey("reporter"); exist != nil {
		return // key alreadybyoccupyuse(userhandbuildpassed)——notcoverage
	}
	a, err := s.m.pg.CreateAgent("reporter", "report撰write",
		"vulnerabilitydetailedreport撰write：discoveryvulnerabilitywhenautomatictrigger，checkgetevidenceandexecutionpassedjourneyafterwrite Markdown reportandbackwrite。")
	if err != nil {
		log.Printf("[reporter] create agent failed: %v", err)
		return
	}
	if err := s.m.pg.SeedPromptIfEmpty(a.ID, agent.ReporterDefaultPrompt); err != nil {
		log.Printf("[reporter] seed prompt failed: %v", err)
	}
	// triggerrunstrategy：parallel + none —— onevulnerabilityonereport、multiple finding andsendeachwriteeachof。
	// merge mustis none：elsethen(default all)one波 finding sessionbymergeandbecomeonesecondaryrun，androwthennotmeaningmeaning。
	// maxParallel=5：samewhenmostmultiple 5 countreportsession，avoid瞬when太multiple LLM call。
	if err := s.m.pg.SetAgentTriggerBehavior("reporter", "parallel", "none", 5); err != nil {
		log.Printf("[reporter] settingstriggerrunstrategyfailed: %v", err)
	}
	// binditneedneedoftool：writereport + readevidence/executionpassedjourney/situation。
	if err := s.m.pg.AddAgentToToolBinding("reporter", []string{
		"update_finding_report", "get_task_node_detail", "list_task_findings",
		"get_task_worker_trace", "list_task_worker_traces", "search_task_worker_traces",
		"get_task_graph",
	}); err != nil {
		log.Printf("[reporter] bindtoolfailed: %v", err)
	}
	// triggerdevice：report_finding bycalli.e.trigger（toolreturn "finding recorded: <id>" carryabove finding_id，
	// task id alsointriggermessagehere）。
	if _, err := s.m.pg.CreateTrigger(&db.AgentTrigger{
		AgentKey:        "reporter",
		Enabled:         true,
		OnToolCall:      true,
		ToolNames:       []string{"report_finding"},
		ToolCallMessage: reporterToolCallMessage,
	}); err != nil {
		log.Printf("[reporter] createtriggerdevicefailed: %v", err)
	}
	log.Printf("[reporter] alreadypredictset「report撰write」agent + finding triggerdevice")
}

// seedAutoReportFindingBinding adds "auto" to report_finding's binding ONCE so
// conversation-context agents can call it without requiring an intent_id.
func (s *Server) seedAutoReportFindingBinding() {
	const flag = "auto_report_finding_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	if err := s.m.pg.AddAgentToToolBinding("auto", []string{"report_finding"}); err != nil {
		log.Printf("[auto] report_finding defaultbindfailed: %v", err)
		return
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// seedPlannerDefaultBindings adds "planner" to report_finding's binding ONCE
// (guarded by a settings flag), so existing DBs — whose report_finding row was
// seeded as worker-only — also let the planner record findings. Fresh DBs already
// get it via PlannerTools(); this only backfills without overriding a user unbind.
func (s *Server) seedPlannerDefaultBindings() {
	const flag = "planner_report_finding_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	if err := s.m.pg.AddAgentToToolBinding("planner", []string{"report_finding"}); err != nil {
		log.Printf("[planner] report_finding defaultbindfailed: %v", err)
		return
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// seedPlannerListAssetsBinding adds "planner" to list_assets's binding ONCE
// (guarded by a settings flag), so existing DBs — whose list_assets row was seeded
// as auto/pentest-only — also let the planner query the asset store by DSL. Fresh
// DBs already get it via PlannerTools(); this only backfills without overriding a
// user unbind.
func (s *Server) seedPlannerListAssetsBinding() {
	const flag = "planner_list_assets_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	if err := s.m.pg.AddAgentToToolBinding("planner", []string{"list_assets"}); err != nil {
		log.Printf("[planner] list_assets defaultbindfailed: %v", err)
		return
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// seedCompanyScopeRebind changes add_company_scope's default binding ONCE on
// existing DBs (guarded by a settings flag): the tool moves off worker and onto
// planner — defining a company's asset scope is a planning/main/auto concern, not
// something a worker does mid-exploration. Fresh DBs already get planner via
// PlannerTools() and lack worker via WorkerTools(); this only backfills old rows.
// One-shot + flag-guarded so a user who later re-binds worker isn't overridden.
func (s *Server) seedCompanyScopeRebind() {
	const flag = "company_scope_rebind_v1" // worker→planner defaultbindswitch
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	if err := s.m.pg.AddAgentToToolBinding("planner", []string{"add_company_scope"}); err != nil {
		log.Printf("[planner] add_company_scope defaultbindfailed: %v", err)
		return
	}
	if err := s.m.pg.RemoveAgentFromTool("worker", "add_company_scope"); err != nil {
		log.Printf("[worker] add_company_scope unbindfailed: %v", err)
		return
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// seedWorkerReadToolsUnbind strips the read-context tools off worker's default
// binding ONCE on existing DBs (guarded by a settings flag): a worker executes one
// intent and writes back — reading facts/companies and listing all workers' traces is
// a planning/main concern, not the executor's. Fresh DBs already lack these via
// WorkerTools(); this only backfills old rows without overriding a user who
// deliberately re-binds worker. Each RemoveAgentFromTool is per-tool +
// membership-guarded, so planner/mainagent bindings of the same tool are untouched.
//
// NOTE: search_all_worker_traces / get_worker_trace / node_detail are intentionally NOT
// unbound — worker owns them for cross-work look-back + node drill-down (see WorkerTools).
// They used to be in this list back when worker lacked them; seedWorkerReadbackRebind
// repairs DBs whose old run stripped them.
func (s *Server) seedWorkerReadToolsUnbind() {
	const flag = "worker_readtools_unbind_v1"
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	for _, k := range []string{
		"list_facts", "list_companies", "list_worker_traces",
	} {
		if err := s.m.pg.RemoveAgentFromTool("worker", k); err != nil {
			log.Printf("[worker] %s from worker unbindfailed: %v", k, err)
			return // errorthennotfall flag，belowsecondarystartretry
		}
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// seedWorkerReadbackRebind re-binds the cross-work look-back / drill-down tools onto
// worker ONCE (guarded by a settings flag): an earlier seedWorkerReadToolsUnbind wrongly
// stripped search_all_worker_traces / get_worker_trace / node_detail from worker after
// they had been added to WorkerTools(), so any DB that ran that migration lost them.
// Fresh DBs already have them via WorkerTools() and this is a harmless no-op there.
// One-shot + flag-guarded so a user who later deliberately unbinds them isn't overridden.
func (s *Server) seedWorkerReadbackRebind() {
	const flag = "worker_readback_rebind_v2" // v2: append node_detail
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	if err := s.m.pg.AddAgentToToolBinding("worker", []string{
		"search_all_worker_traces", "get_worker_trace", "node_detail",
	}); err != nil {
		log.Printf("[worker] backlook/detailstoolrepair绑failed: %v", err)
		return // errorthennotfall flag，belowsecondarystartretry
	}
	_ = s.m.pg.SetSetting(flag, "true")
}

// seedAutoDefaultBindings adds "auto" to the task-op + platform tools' bindings
// ONCE (guarded by a settings flag), so existing DBs whose tool rows were seeded
// before Auto existed still give Auto its default toolset — without re-adding it
// after a user deliberately unbinds.
func (s *Server) seedAutoDefaultBindings() {
	const flag = "auto_default_bindings_v3" // v3: replaceswitcholdassettoolname，addenter insert_assets/add_company_scope
	if v, _, _ := s.m.pg.GetSetting(flag); v == "true" {
		return
	}
	keys := make([]string, 0, len(platformToolKeys)+12)
	for _, t := range s.orchestrationTools() {
		keys = append(keys, t.Name())
	}
	keys = append(keys, platformToolKeys...)
	// assettool：Auto operationplatformusuallyneedlook/registerasset、managecompanyscope。
	keys = append(keys, "insert_assets", "add_company_scope", "list_assets")
	if err := s.m.pg.AddAgentToToolBinding("auto", keys); err != nil {
		log.Printf("[auto] defaultbindfailed: %v", err)
		return
	}
	_ = s.m.pg.SetSetting(flag, "true")
}
