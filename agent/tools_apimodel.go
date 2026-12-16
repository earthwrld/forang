package agent

// tools_apimodel.go — businessbuild模 agent tool（portselfsentinel apimodel-tool.ts，MIT）。
// api_model_submit canmultiplesecondarycall：bigstationinterfacemultiple，singlesecondaryinstallnotbelowthenby paths/components
// divide片submitmergeand；api_model_done declarationcomplete；api_model_read readback（containmountrecord）。
// 纪lawlight抄：tooldescriptionopenheaddeclaration「onlyinoperation员requirebusinessbuild模whencall」。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/artex/db"
)

// SetApiModels wires the api-model store (nil = tools unavailable).
func (t *ToolSet) SetApiModels(ms *db.ApiModelStore) { t.apimodels = ms }

func (t *ToolSet) apiModelTools() []actool.CoreTool {
	return []actool.CoreTool{t.apiModelSubmitTool(), t.apiModelDoneTool(), t.apiModelReadTool()}
}

func (t *ToolSet) apiModelSubmitTool() actool.CoreTool {
	return writeTool("api_model_submit",
		"businessbuild模submit（onlyinoperation员requirebusinessbuild模whencall）。totargetstationpointrestorebecome OpenAPI 3.x documentation：canwholedocumentation（openapi），orbypathdivide片（paths，such as {\"/api/users\":{\"get\":{...},\"post\":{...}}}，samepathoverallreplaceswitch）、bysegmentdivide片（components，such as {\"schemas\":{\"User\":{...}}}，bysegmentinsidenamemergeand）；entities tobusinessrealbodyandclose系（to了thenwholeportionreplaceswitch）。canmultiplesecondarycallgraduallymergeand，returnmergeandafterofsystemcountandalert。",
		obj(map[string]any{
			"openapi":    map[string]any{"type": "object", "description": `OpenAPI 3.x documentationforimage，such as {"openapi":"3.0.3","info":{...},"paths":{...}}`},
			"paths":      map[string]any{"type": "object", "description": `bypathdivide片：{"/api/users":{"get":{"summary":...,"parameters":...,"responses":{...}}}}`},
			"components": map[string]any{"type": "object", "description": "bysegmentdivide片：{\"schemas\":{\"User\":{...}}}"},
			"entities":   map[string]any{"type": "array", "description": "businessrealbodyandclose系（wholeportionreplaceswitch）", "items": obj(map[string]any{
				"name": str("realbodyname，such as user/订single"), "description": str("businesscontainmeaning"),
				"fields": map[string]any{"type": "array", "items": obj(map[string]any{"name": str("fieldname"), "type": str("type，such as string/array<Order>"), "description": str("businesscontainmeaning")})},
				"relations": map[string]any{"type": "array", "items": obj(map[string]any{"target": str("relationshiprealbodyname"), "kind": str("close系，such as 1:N/belongat/packagecontain")})},
			})},
			"target": str("build模target：stationpointrootaddressorhost"),
			"title":  str("thissecondarybuild模name，such as「商城frontplatform API」"),
			"note":   str("thissecondarysubmitrepair了what"),
		}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			if t.apimodels == nil {
				return actool.Errorf("businessbuild模exist储notcanuse"), nil
			}
			var a struct {
				Openapi, Paths, Components, Entities json.RawMessage
				Target, Title, Note string
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if len(a.Openapi)+len(a.Paths)+len(a.Components)+len(a.Entities) == 0 {
				return actool.Errorf("至少submit openapi / paths / components / entities ofone"), nil
			}
			m, err := t.apimodels.EnsureDraft(t.taskID, a.Title, a.Target)
			if err != nil {
				return actool.Errorf("openbuild模recordfailed: " + err.Error()), nil
			}
			pc, oc, ec, warns, err := t.apimodels.SubmitMerge(m.ID, a.Openapi, a.Paths, a.Components, a.Entities, a.Title, a.Target)
			if err != nil {
				return actool.Errorf("mergeandfailed: " + err.Error()), nil
			}
			var sb strings.Builder
			fmt.Fprintf(&sb, "✅ alreadymergeandtobuild模record #%d《%s》（draft）：path %d / operation %d / realbody %d", m.ID, m.Title, pc, oc, ec)
			if len(warns) > 0 {
				sb.WriteString("\nalert：\n- " + strings.Join(warns, "\n- "))
			}
			if a.Note != "" {
				sb.WriteString("\nthissecondarysubmit：" + a.Note)
			}
			return actool.Text(sb.String()), nil
		})
}

func (t *ToolSet) apiModelDoneTool() actool.CoreTool {
	return writeTool("api_model_done",
		"businessbuild模receiveport（onlyinoperation员requirebusinessbuild模whencall）：declarationcurrentbuild模documentationalreadycomplete，recordconvertis done。ofaftersuch asneedsupplement，newonesecondary api_model_submit sessionopennewof draft。",
		obj(map[string]any{"summary": str("completeinstruction：coverage了whichsomemodule/still差what")}, "summary"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			if t.apimodels == nil {
				return actool.Errorf("businessbuild模exist储notcanuse"), nil
			}
			var a struct{ Summary string }
			_ = json.Unmarshal(in, &a)
			ms, err := t.apimodels.List(t.taskID)
			if err != nil || len(ms) == 0 {
				return actool.Errorf("noenterrowinofbuild模record"), nil
			}
			for _, m := range ms {
				if m.Status == "draft" {
					if err := t.apimodels.Finish(m.ID); err == nil {
						return actool.Text(fmt.Sprintf("✅ build模record #%d《%s》completed。%s", m.ID, m.Title, a.Summary)), nil
					}
				}
			}
			return actool.Errorf("no draft statusofbuild模record"), nil
		})
}

func (t *ToolSet) apiModelReadTool() actool.CoreTool {
	return readTool("api_model_read",
		"readbusinessbuild模record（operation员requirebaseatbuild模datacontinuepenetrationwhencall）。notpass id columnoutputthistaskallrecordsummary；pass id returncomplete OpenAPI documentationandrealbody（longtexttruncate）。",
		obj(map[string]any{"id": intp("optional，record id；omit=columnclearsingle")}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			if t.apimodels == nil {
				return actool.Errorf("businessbuild模exist储notcanuse"), nil
			}
			id := droidInt(in, "id", 0)
			if id == 0 {
				ms, err := t.apimodels.List(t.taskID)
				if err != nil {
					return actool.Errorf(err.Error()), nil
				}
				if len(ms) == 0 {
					return actool.Text("（temporarynobuild模record）"), nil
				}
				var sb strings.Builder
				for _, m := range ms {
					fmt.Fprintf(&sb, "#%d [%s] %s · target %s\n", m.ID, m.Status, m.Title, m.Target)
				}
				return actool.Text(sb.String()), nil
			}
			m, err := t.apimodels.Get(int64(id))
			if err != nil {
				return actool.Errorf("recordnot existin"), nil
			}
			return actool.Text(fmt.Sprintf("#%d [%s] %s · %s\nOpenAPI:\n%s\n\nrealbody:\n%s",
				m.ID, m.Status, m.Title, m.Target, vulnPreview(string(m.Doc), 6000), vulnPreview(string(m.Entities), 2000))), nil
		})
}
