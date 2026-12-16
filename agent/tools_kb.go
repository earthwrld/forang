package agent

// tools_kb.go — kb_search：knowledge basesearch（portself AI-PENTEST agent/tools/knowledge_search.py）。
// searchforimage：taskfinal stateautomatic蒸馏offour章knowledgesummary（execution概况/vulnerabilityandcanrepeatusehandway/experience教训/belowsecondarysuggestion），
// bigram remaining弦 + wordfacehit混mergehitdivide。let agent opennewtaskfrontfirstcheckpassed往sametarget/same技术沉淀，
// repeatusealreadyverifyhandway、avoidopenalreadyknow弯route。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	actool "github.com/Autumn-27/norma/tool"
)

// kbSearcher searchcallback（server injection，avoid agent directdependency server package）。
var kbSearchHook func(query string, topK int) (results []KBHit, totalChunks int, err error)

type KBHit struct {
	TaskID int64   `json:"task_id"`
	Title  string  `json:"title"`
	Score  float64 `json:"score"`
	Text   string  `json:"text"`
}

// SetKBSearcher server startwheninjectionsearchinsidecore。
func SetKBSearcher(fn func(string, int) ([]KBHit, int, error)) {
	kbSearchHook = fn
}

func (t *ToolSet) kbSearchTool() actool.CoreTool {
	return readTool("kb_search",
		"searchhistorytaskknowledge base（crosstaskexperience沉淀repeatuse）。eachfinal statetasksessionautomatic蒸馏becomeknowledgesummary：execution概况/vulnerabilityandcanrepeatusehandway（containtarget、payload/POC）/experience教训/belowsecondarysuggestion。useusescenario：①starttestnewtargetfrontfirstchecksametarget/same技术closekeyword，repeatusealreadyverifyhandway；②遇to卡pointwhencheckclass似scenarioofexperience教训。searchwordsuggestion「target特征 + 技术closekeyword」，such as「nacos unauthorized」「SQLinjection union」。",
		obj(map[string]any{
			"query": str("searchword，suggestioncontaintarget特征 + 技术closekeyword"),
			"top_k": intp("returnitemcount 3-10，default 5"),
		}, "query"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Query string `json:"query"`
				TopK  int    `json:"top_k"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if strings.TrimSpace(a.Query) == "" {
				return actool.Errorf("query required"), nil
			}
			if kbSearchHook == nil {
				return actool.Errorf("knowledge basesearchnotcanuse（notconnectpass）"), nil
			}
			hits, total, err := kbSearchHook(a.Query, a.TopK)
			if err != nil {
				return actool.Errorf("searchfailed: " + err.Error()), nil
			}
			if len(hits) == 0 {
				return actool.Text(fmt.Sprintf("knowledge basenoeach otherclose沉淀（searchword：%s；searchintroduce chunk count %d）。", a.Query, total)), nil
			}
			var b strings.Builder
			fmt.Fprintf(&b, "knowledge basehit %d item（each otherclosedegreelowersequence）：\n", len(hits))
			for i, h := range hits {
				text := h.Text
				if len(text) > 1500 {
					text = text[:1500] + "…(truncate)"
				}
				fmt.Fprintf(&b, "\n---- [%d] task#%d %s（score %.3f）----\n%s\n", i+1, h.TaskID, h.Title, h.Score, text)
			}
			return actool.Text(b.String()), nil
		})
}

// ---- characterclassicinhearttool（knowledge basetwoperiod）：沉淀 + repeatuse ----

// dictHooks server injectionofcharacterclassicreadwritecallback（solve耦 agent and server package）。
var dictHooks struct {
	add    func(kind, value, note string) error
	query  func(kind, q string, limit int) ([]DictEntry, error)
}

// DictEntry characterclassicentry（agent sideviewimage）。
type DictEntry struct {
	Kind     string `json:"kind"`
	Value    string `json:"value"`
	Note     string `json:"note"`
	Context  string `json:"context"`
	HitCount int    `json:"hit_count"`
	LastStatus int `json:"last_status"`
}

// SetDictHooks server startwheninjection。
func SetDictHooks(add func(kind, value, note string) error, query func(kind, q string, limit int) ([]DictEntry, error)) {
	dictHooks.add = add
	dictHooks.query = query
}

// dictAddTool testin沉淀characterclassic：discoveryvalidpath/canusecredential/sensitiveparameterwhenrecord，crosstaskrepeatuse。
func (t *ToolSet) dictAddTool() actool.CoreTool {
	return writeTool("dict_add",
		"totestinverifyvalidofentry沉淀entercharacterclassicinheart（crosstaskrepeatuse）。kind：path(Web path/directory/API systemone)/user(username)/pass(password)/param(sensitiveparametername)/subdomain(subdomain)。useusescenario：①discoveryunauthorizedcanaccessofpath（such as /actuator/env）→ path；②gettovalidcredential（弱portcause/defaultportcause/leakcredential）→ user+pass；③discoverysensitiveparameter（debug/file/url etccanexploitparameter）→ param。",
		obj(map[string]any{
			"kind":  str("category：path / user / pass / param / subdomain"),
			"value": str("entryvalue（path classnotcarryfrontguide斜杠more佳，automaticrulewhole）"),
			"note":  str("optional：onesentencewordinstruction（such as：nacos defaultportcause，2024 usuallysee）"),
		}, "kind", "value"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Kind  string `json:"kind"`
				Value string `json:"value"`
				Note  string `json:"note"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if dictHooks.add == nil {
				return actool.Errorf("characterclassicinheartnotcanuse（notconnectpass）"), nil
			}
			if err := dictHooks.add(a.Kind, a.Value, a.Note); err != nil {
				return actool.Errorf("沉淀failed: " + err.Error()), nil
			}
			return actool.Text("✅ already沉淀tocharacterclassicinheart（" + a.Kind + "）：" + a.Value), nil
		})
}

// dictQueryTool checkinquirecharacterclassic：get候selectpathgotest / getusernamepassword候selectdologinattempt。
func (t *ToolSet) dictQueryTool() actool.CoreTool {
	return readTool("dict_query",
		"checkinquirecharacterclassicinheart（crosstask沉淀 + built-intypesub）。kind：path(path/directory/API)/user/pass/param/subdomain；q optionalfuzzypassedfilter。useusescenario：①fingerprintingaftercheckeach otherclosepath（q=nacos）one by onecountverify；②loginpointtestfrontcheck user/pass characterclassicgroupmerge候select（allocatemerge repeater_send orselfrowconstructbuildrequest）；③Fuzz parameternamewhenget param 候select。returnbyhistoryhitsecondarycountlowersequence。",
		obj(map[string]any{
			"kind":  str("category：path / user / pass / param / subdomain"),
			"q":     str("optional：fuzzypassedfilter（value/instruction/abovebelowtext）"),
			"limit": intp("returnitemcount，default 30，mostbig 100"),
		}, "kind"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Kind  string `json:"kind"`
				Q     string `json:"q"`
				Limit int    `json:"limit"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if dictHooks.query == nil {
				return actool.Errorf("characterclassicinheartnotcanuse（notconnectpass）"), nil
			}
			if a.Limit <= 0 || a.Limit > 100 {
				a.Limit = 30
			}
			entries, err := dictHooks.query(a.Kind, a.Q, a.Limit)
			if err != nil {
				return actool.Errorf("checkinquirefailed: " + err.Error()), nil
			}
			if len(entries) == 0 {
				return actool.Text("characterclassicinheartthiscategorytemporarynomatch（kind=" + a.Kind + " q=" + a.Q + "）。"), nil
			}
			var b strings.Builder
			fmt.Fprintf(&b, "characterclassic %s hit %d item（byhistoryhitlowersequence）：\n", a.Kind, len(entries))
			for i, e := range entries {
				v := e.Value
				if a.Kind == "path" {
					v = "/" + strings.TrimLeft(v, "/")
				}
				fmt.Fprintf(&b, "%d. %s", i+1, v)
				if e.HitCount > 1 {
					fmt.Fprintf(&b, "（hit %d secondary", e.HitCount)
					if e.LastStatus > 0 {
						fmt.Fprintf(&b, "，mostnear %d", e.LastStatus)
					}
					b.WriteString("）")
				}
				if e.Note != "" {
					b.WriteString("  — " + e.Note)
				}
				b.WriteByte('\n')
			}
			return actool.Text(b.String()), nil
		})
}
