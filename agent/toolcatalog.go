package agent

import (
	"context"
	"encoding/json"

	"github.com/Autumn-27/artex/survey"
	actool "github.com/Autumn-27/norma/tool"
)

// thisfileto「built-intool」frompurecodechangebecomecanenumeration、canby DB coverageofdirectory：
//   - BuiltinToolSeeds()：tothreecountexecution agent ofbuilt-intoolcollectdisplayopenbecome seed record（key +
//     description + parameter schema + defaultbindof agent），supplyserviceendopenmachine幂etcbroadcasttypeenter tools table。
//   - ToolResolve 钩sub：runwhenby DB hereof tools rowforalreadyinstallallocateoftooldo「by agent passedfilter +
//     coveragedescription/schema + injectionparameterdefaultvalue」。key/handler stillincodelayer，DB onlychange「散textanddefaultvalue」。
// handler（Call rowis）永远fromcode——DB changecannotit，onlycanchangemodellooktoofinstructionanddefaultenterjoin。

// ToolSeed isonecountbuilt-intoolofcanbroadcasttypesnapshot：key i.e. CoreTool.Name()（and handler 死绑，
// UI onlyread），Desc/Schema getselfcodehereoftooldefine，Agents iscodedefaulttoitto了whichsome agent。
type ToolSeed struct {
	Key    string         // = CoreTool.Name()，mainkey，notcanchange
	Desc   string         // toplayerdescription（canin UI coverage）
	Schema map[string]any // parameter JSON-Schema（structureonlyread，description/default canin UI change）
	Agents []string       // defaultbindof agent key（worker/planner/mainagent）
}

// builtinToolsByAgent useonecount「onlyreadempty壳」ToolSet（nil stores）constructbuildeachexecution agent of
// fieldtoolcollect。toolconstructbuildfunctioncountonlyto闭package塞enter Spec、constructbuildperiodnotsolveintroduceuse store，so nil safefull——
// thissometoolinthishereonlyusecomeread Name()/Description()/InputSchema()，absolutelynot Call。
//
// 刻meaning【notcontain】SDK passusetool actool.DefaultTools()（Read/Write/Edit/MultiEdit/LS/Glob/
// Grep/Bash）：it们each agent allsolidset拥have、no「bindto谁」ofget舍，andinstructionbigmultiplein Prompt()
// here（thistableonlycoverage Description()，sessionbuildbecome半coveragemislead）。not seed → no DB row → ToolResolve
// as isputrow、notcoverage，rowisandfromfrontonecause。onlyhave artex selfselfoffieldtoolentertablecan管。
func builtinToolsByAgent() map[string][]actool.CoreTool {
	ts := NewToolSet(nil, "")
	// assetsurveying dummy service：onlyislettoolentertypesubtable（runwhenbyconfigurationdoorcontrol）
	ts.SetSurveyService(survey.NewService(nil, ""))
	// replayd keepproof dummy callback：sameabove，onlyislet replay_capture entertypesubtable（runwhenby
	// server injectionrealcallback；stub 永notby Call，bytunealsoonlyreportnotdeploy）。
	return map[string][]actool.CoreTool{
		"mainagent": ts.MainAgentTools(),
		"planner":   ts.PlannerTools(),
		"worker":    ts.WorkerTools(),
		// goals（targetdecomposedevice）default绑 set_goals + set_constraints：relyit们tosplitoutputoftarget、
		// 抽outputofoperationconstraintwriteenterlibrary。and mainagent totalusesameonereceive管tool，web endcanchangedescription/schema、by agent 勾select。
		"goals": {ts.setGoals(), ts.setConstraints()},
		// auto default绑vulnerabilityabovereport + assetmanagetool，otherdomaintoolcanin UI byneed勾select。
		// newlibrarybythis seed writeenter；老libraryby seedAutoDefaultBindings 迁move。
		"auto": {ts.addFinding(), ts.insertAssets(), ts.addCompanyScope(), ts.listAssets(), ts.listCompanies()},
		// pentest（standalonepenetration agent）default绑：checkasset / 插asset / reportvulnerability / checkvulnerability / checkenterprise，
		// byandmovemovedevicedynamictestfull家桶（adb straightconnect模拟device/truemachine，APP penetrationpredictsetofexecutionlayer）。
		// newlibrarybythis seed writeenter；老libraryby seedPentestDefaultBindings 迁move。
		"pentest": append(
			[]actool.CoreTool{ts.listAssets(), ts.insertAssets(), ts.addFinding(), ts.listFindings(), ts.listCompanies()},
			append(append(append(ts.droidTools(), ts.fridaTools()...), ts.surveyTools()...), ts.apiModelTools()...)...,
		),
	}
}

// defaultUnbound：thissome system toolsessionlightusuallyenterdirectory（web endcansee、canmanualby agent 勾select），but
// default【not绑any agent】——ToolResolve foremptybindoftoolforall agent onelawdiscard,须explicit opt-in。
// ofsostillkeepincertain agent of base toolcollecthere(such as goal_met in PlannerTools):oneislet seed can
// constructbuilditgetto desc/schema,twoisusermanual绑backafterrunwhen base herehaveit、ToolResolve justkeepget住。
//
// goal_met：bypassone by onecount prove_goal、directfromfullscope宣cloth【wholecounttaskcomplete】,权heavybigandhavemistakejudge风险,又and
// 「prove_goal markmostafteronecounttarget → automaticreceiveofficial」repeat,故defaultnottoany agent,needneedwhenagainmanual绑。
var defaultUnbound = map[string]bool{"goal_met": true}

// BuiltinToolSeeds toeach agent ofbuilt-intoolcollectgoheavymergeandbecome seed columntable：samenametool（such as list_assets
// multiple agent allhave）mergebecomeoneitem，Agents getandcollect；defaultUnbound hereoftoolthenstrongmakebindisempty。
func BuiltinToolSeeds() []ToolSeed {
	byAgent := builtinToolsByAgent()
	order := []string{"mainagent", "goals", "planner", "worker", "auto", "pentest"}

	type acc struct {
		tool   actool.CoreTool
		agents []string
	}
	m := map[string]*acc{}
	var keys []string
	for _, ak := range order {
		for _, t := range byAgent[ak] {
			a, ok := m[t.Name()]
			if !ok {
				a = &acc{tool: t}
				m[t.Name()] = a
				keys = append(keys, t.Name())
			}
			a.agents = append(a.agents, ak)
		}
	}

	out := make([]ToolSeed, 0, len(keys))
	for _, k := range keys {
		a := m[k]
		agents := a.agents
		if defaultUnbound[k] {
			agents = []string{} // enterdirectory、canmanual绑，butdefaultnottoany agent（exist [] andnon null，rather thanittoolonecause）
		}
		out = append(out, ToolSeed{
			Key:    k,
			Desc:   a.tool.Description(),
			Schema: a.tool.InputSchema(),
			Agents: agents,
		})
	}
	return out
}

// ToolResolve, if set, post-processes an agent's fully-assembled tool list against
// the DB tools table: it drops tools not bound to this agent (or globally disabled)
// and wraps the rest so the model sees the DB-overridden description/schema and
// defaultenterjoin get injected. Tools with no matching DB row (MCP/skill/host tools like
// traffic) pass through untouched. nil = tools unchanged. Wired in server/assembly.go.
var ToolResolve func(ctx context.Context, agentKey string, tools []actool.CoreTool) []actool.CoreTool

// DecorateTool wraps t so Description()/InputSchema() report the DB overrides and
// Call() injects scalar parameter defaults (from schema's "default" props) whenever
// the model omitted them. Name/Prompt/permission/scheduler flags delegate to t, so
// the tool's identity and handler are unchanged. Empty desc/schema fall back to t's.
func DecorateTool(t actool.CoreTool, desc string, schema map[string]any) actool.CoreTool {
	if desc == "" {
		desc = t.Description()
	}
	if len(schema) == 0 {
		schema = t.InputSchema()
	}
	return &overriddenTool{CoreTool: t, desc: desc, schema: schema}
}

// overriddenTool is a CoreTool decorator: it embeds the original (so all behavioral
// methods — Prompt/IsReadOnly/IsConcurrencySafe/CheckPermissions/Name — delegate)
// and overrides only the model-facing description/schema plus default injection.
type overriddenTool struct {
	actool.CoreTool
	desc   string
	schema map[string]any
}

func (o *overriddenTool) Description() string         { return o.desc }
func (o *overriddenTool) InputSchema() map[string]any { return o.schema }

func (o *overriddenTool) Call(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error) {
	return o.CoreTool.Call(ctx, injectDefaults(in, o.schema), tc)
}

// injectDefaults fills scalar parameter defaults declared in the (possibly edited)
// schema into the input JSON whenever the model omitted the field or left it empty/
// null. Structure (names/types/required) is untouched — onlydefaultvalue are merged in.
func injectDefaults(in json.RawMessage, schema map[string]any) json.RawMessage {
	defs := scalarDefaults(schema)
	if len(defs) == 0 {
		return in
	}
	m := map[string]json.RawMessage{}
	if len(in) > 0 {
		if err := json.Unmarshal(in, &m); err != nil {
			return in // non-object input: don't touch it
		}
	}
	changed := false
	for k, dv := range defs {
		if cur, ok := m[k]; !ok || isEmptyJSON(cur) {
			m[k] = dv
			changed = true
		}
	}
	if !changed {
		return in
	}
	b, err := json.Marshal(m)
	if err != nil {
		return in
	}
	return b
}

// scalarDefaults extracts properties[k]["default"] for scalar params (string/
// integer/number/boolean). Array/object defaults are skipped: merging them is
// ambiguous and not worth the surprise.
func scalarDefaults(schema map[string]any) map[string]json.RawMessage {
	props, _ := schema["properties"].(map[string]any)
	if len(props) == 0 {
		return nil
	}
	out := map[string]json.RawMessage{}
	for name, raw := range props {
		p, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		dv, ok := p["default"]
		if !ok || dv == nil {
			continue
		}
		switch p["type"] {
		case "string", "integer", "number", "boolean":
			if b, err := json.Marshal(dv); err == nil {
				out[name] = b
			}
		}
	}
	return out
}

func isEmptyJSON(raw json.RawMessage) bool {
	s := string(raw)
	return s == "null" || s == `""`
}
