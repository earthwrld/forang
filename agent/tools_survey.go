package agent

// tools_survey.go — assetsurveying agent tool（FOFA/Quake/Hunter，portselfsentinel asset-tool.ts，MIT）。
// threecountstandalonetoolandnononecount query parameter：three家languagewaynotsame，systemoneenterportsessionsilentcheckempty。
// outputformatlight抄：hitheadrow + editnumberrecord（banner 截 400）+ tail注（emptyresultprompt/翻page/
// allocateforehead/evidencepath），fulltext 12000 charactertruncate。notconfiguration/notverifyofplatformdirecterrorintroduceguideconfiguration。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/artex/survey"
)

// SetSurveyService wires the asset-survey service (nil = tools report notconfiguration).
func (t *ToolSet) SetSurveyService(svc *survey.Service) { t.surveySvc = svc }

func (t *ToolSet) surveyTool(p survey.Platform) actool.CoreTool {
	return readTool(string(p)+"_search",
		fmt.Sprintf("%s assetsurveying：by %s selfselfoflanguagewaycheckinquirepublicnetasset（domain/IP/port/title/service/fingerprint），returnreturnonetransformrecordandfallevidence。languagewayshowexample：%s。翻pageuse page。", survey.Label(p), survey.Label(p), survey.Syntax(p)),
		obj(map[string]any{
			"query": str(fmt.Sprintf("%s languagewayofcheckinquirelanguagesentence，such as ip=\"1.1.1.1\" / domain=\"example.com\"", survey.Label(p))),
			"page":  intp("page number，from 1 start，default 1"),
			"size":  intp("eachpageitemcount，default 20，mostbig 100"),
		}, "query"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			if t.surveySvc == nil {
				return actool.Errorf("assetsurveyingservicenotcanuse"), nil
			}
			var a struct {
				Query string
				Page, Size int
			}
			if err := json.Unmarshal(in, &a); err != nil || strings.TrimSpace(a.Query) == "" {
				return actool.Errorf("query required（emptycheckinquirenotsupport，languagewayseetoolinstruction）"), nil
			}
			res, err := t.surveySvc.Search(ctx, p, strings.TrimSpace(a.Query), a.Page, a.Size)
			if err != nil {
				return actool.Errorf("checkinquirefailed: " + err.Error() + "；ifprompttokenorforeheaddegreeissue，pleaseletoperation员in「settings-assetsurveying」check"), nil
			}
			var sb strings.Builder
			fmt.Fprintf(&sb, "%s checkinquire %s th %d page（eachpage %d）：hit %d item，thispage %d item\n",
				survey.Label(p), res.Query, res.Page, res.Size, res.Total, res.Count)
			for i, r := range res.Records {
				fmt.Fprintf(&sb, "\n%d. %s:%s\n", i+1, r.IP, r.Port)
				if r.Host != "" || r.Domain != "" {
					fmt.Fprintf(&sb, "   host=%s domain=%s\n", r.Host, r.Domain)
				}
				if r.URL != "" {
					fmt.Fprintf(&sb, "   url=%s\n", r.URL)
				}
				if r.Title != "" {
					fmt.Fprintf(&sb, "   title=%s server=%s protocol=%s\n", r.Title, r.Server, r.Protocol)
				}
				loc := strings.TrimSpace(strings.Join(nonEmpty(r.Country, r.Province, r.City), " "))
				if loc != "" || r.Org != "" || r.OS != "" {
					fmt.Fprintf(&sb, "   %s org=%s os=%s updated=%s\n", loc, r.Org, r.OS, r.Updated)
				}
				if r.Banner != "" {
					fmt.Fprintf(&sb, "   banner: %s\n", clipStr(r.Banner, 400))
				}
			}
			sb.WriteString("\n")
			if res.Count == 0 {
				fmt.Fprintf(&sb, "（thispagenoresult。emptyresult ≠ targetnot existin；checklanguageway：%s；switchmorewideofitemitemorremovespecifyagain试）\n", survey.Syntax(p))
			} else if int64(res.Page*res.Size) < res.Total {
				fmt.Fprintf(&sb, "stillhavemoremultipleresult：use page=%d getbelowonepage\n", res.Page+1)
			}
			if res.Quota != "" {
				fmt.Fprintf(&sb, "foreheaddegree：%s\n", res.Quota)
			}
			if res.EvidencePath != "" {
				fmt.Fprintf(&sb, "originalresponsealreadywriteenter：%s\n", res.EvidencePath)
			}
			return actool.Text(vulnPreview(sb.String(), 12000)), nil
		})
}

func nonEmpty(vs ...string) []string {
	var out []string
	for _, v := range vs {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func clipStr(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func (t *ToolSet) surveyTools() []actool.CoreTool {
	if t.surveySvc == nil {
		return nil
	}
	return []actool.CoreTool{t.surveyTool(survey.Fofa), t.surveyTool(survey.Quake), t.surveyTool(survey.Hunter)}
}
