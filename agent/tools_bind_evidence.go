package agent

// tools_bind_evidence.go — bind_finding_evidence：to repeater_capture / web_screenshot
// produceoutputofscreenshot（orcommandoutput）bindisvulnerability（findings table）ofcorrecttypeevidence。
// reportattachrecordand Word embedimageallread finding_evidence table——thisis"screenshotenterreport"ofbind环节。

import (
	"strconv"
	"context"
	"encoding/json"
	"os"
	"strings"

	"github.com/Autumn-27/artex/db"
	actool "github.com/Autumn-27/norma/tool"
)

func (t *ToolSet) bindFindingEvidence() actool.CoreTool {
	return writeTool("bind_finding_evidence",
		"toevidencefile（screenshot PNG / outputtextthis）bindisvulnerabilityofcorrecttypeevidence。useusescenario：repeater_capture or web_screenshot generatescreenshotafter，first report_finding submitvulnerabilitygetto finding_id，againcallthistooltoscreenshotbindtothisvulnerability——bindofscreenshotsessionautomaticembeddedvulnerabilityinplatformreport（Markdown attachrecordand Word）。kind onlysupport screenshot / command / file。",
		obj(map[string]any{
			"finding_id": idp("vulnerability ID（report_finding returnof finding_id）"),
			"kind":       str("evidencetype：screenshot / command / file"),
			"path":       str("fileabsolutelyforpath（such as repeater_capture returnof PNG path）"),
			"note":       str("evidenceinstruction（onesentenceword，such as：unauthorizedusercolumntableinterfaceresponse）"),
			"command":    str("optional：generatethisevidenceofcommand"),
			"output":     str("optional：command/interfaceoutputtextthis"),
		}, "finding_id", "kind", "path", "note"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				FindingID int64  `json:"finding_id"`
				Kind      string `json:"kind"`
				Path      string `json:"path"`
				Note      string `json:"note"`
				Command   string `json:"command"`
				Output    string `json:"output"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if a.FindingID <= 0 {
				return actool.Errorf("finding_id required"), nil
			}
			if a.Kind != "screenshot" && a.Kind != "command" && a.Kind != "file" {
				return actool.Errorf("kind onlysupport screenshot/command/file"), nil
			}
			if strings.TrimSpace(a.Note) == "" {
				return actool.Errorf("note required：onesentencewordinstructionevidencecontent"), nil
			}
			if strings.TrimSpace(a.Path) != "" {
				if _, err := os.Stat(a.Path); err != nil {
					return actool.Errorf("filenot existin: " + a.Path), nil
				}
			} else if a.Kind == "screenshot" || a.Kind == "file" {
				return actool.Errorf("screenshot/file typemustmentionsupply path"), nil
			}
			if t.findingRecorder == nil {
				return actool.Errorf("evidenceexist储notcanuse（this agent notconnectpass findingRecorder）"), nil
			}
			if err := t.findingRecorder.AppendFindingEvidence(a.FindingID, db.FindingEvidence{
				Kind: a.Kind, Command: a.Command, Output: a.Output, Path: a.Path, Note: a.Note,
			}); err != nil {
				return actool.Errorf("bindfailed: " + err.Error()), nil
			}
			return actool.Text("✅ evidencealreadybindtovulnerability " + itoa64(a.FindingID) +
				"（" + a.Kind + "）。thisscreenshotwillappearinvulnerabilityinplatformattachrecordand Word reportin。"), nil
		})
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }


