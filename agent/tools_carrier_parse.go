package agent

// carrier_parse — inthreadparsecarrierfile：forword/taskhereuserdirectsendcomeof wxapkg、reversecompile
// source code zip、APK/IPA/HAR，no needfirstgocontrolplatformbuildtarget。path each otherforcurrentworkdirectory（forword
// attachitemfallin uploads/ below），alsoconnectreceiveabsolutelyforpath。need沉淀entercarrierlibrarystillincontrolplatformupload。

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Autumn-27/artex/carriers"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
)

func (t *ToolSet) carrierParse() actool.CoreTool {
	return actool.Build(actool.Spec{
		Name:        "carrier_parse",
		Description: "parsecarrierfile（wxapkg smalljourneysequencepackage / reversecompilesource code zip / APK / IPA / HAR），return appid、pageclearsingle、afterenddomain、API endpoint、hardencodingkey。userinforword/taskheresendcomecustomerendpackageaftercall；path iseach otherforcurrentworkdirectoryofpath（forwordattachitempassusuallyin uploads/ below），alsoconnectreceiveabsolutelyforpath。",
		Schema: obj(map[string]any{
			"path": str("filepath（each otherforcurrentworkdirectoryorabsolutelyforpath）"),
		}, "path"),
		ReadOnly:    func(json.RawMessage) bool { return true },
		Concurrent:  func(json.RawMessage) bool { return true },
		Permissions: func(context.Context, json.RawMessage, acperm.Context) acperm.Decision { return acperm.Allowed() },
		Run: func(ctx context.Context, in json.RawMessage, tc *actool.ToolContext) (actool.Result, error) {
			var a struct {
				Path string `json:"path"`
			}
			_ = json.Unmarshal(in, &a)
			p := strings.TrimSpace(a.Path)
			if p == "" {
				return actool.Errorf("path required"), nil
			}
			full := p
			if !filepath.IsAbs(full) {
				wd := "."
				if tc != nil && tc.WorkingDir != "" {
					wd = tc.WorkingDir
				}
				full = filepath.Join(wd, full)
			}
			kind := carriers.DetectKind(full)
			if kind == "other" {
				return actool.Errorf("unable toidentifyofcarriertype（support wxapkg / solvepackagesource code zip / apk / ipa / har / json / js；.zip pleaseconfirmisreversecompilesource codepackage）"), nil
			}
			an, err := carriers.Analyze(full, kind)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("parsefailed: %v", err)), nil
			}
			b, _ := json.Marshal(an)
			return actool.Text(string(b)), nil
		},
	})
}
