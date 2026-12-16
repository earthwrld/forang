package agent

// tools_repeater.go — tool箱 Repeater of agent sidetool：originalreporttextsendandcarrywhentime
// getproofscreenshot。andplatform「tool箱」Repeater pagetotaluse repeater packageinsidecore；screenshot（request|response|
// 北京whentimegetprooffaceboard）fall <workdirectory>/evidence/repeater/，pathcandirect绑enter
// report_finding ofevidenceorreport。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Autumn-27/artex/repeater"
	actool "github.com/Autumn-27/norma/tool"
)

// repeaterSend sendoriginalreporttextandreturnresponse（notscreenshot）——debug/verifyuse。
func (t *ToolSet) repeaterSend() actool.CoreTool {
	return writeTool("repeater_send",
		"sendoriginal HTTP reporttext（TCP straightwrite、忠realheavyput），returnstatusrow/responsehead/responsebody。andtool箱 Repeater pagesameoneinsidecore。raw iscompleteoriginalreporttext；switchrow \\n automaticrepairbecome \\r\\n。",
		obj(map[string]any{
			"raw":             str("completeoriginalrequestreporttext（requestrow+head[+body]）"),
			"force_https":     map[string]any{"type": "boolean", "description": "strongmake https（default false）"},
			"follow_redirect": map[string]any{"type": "boolean", "description": "followrandom 3xx heavytargeted（default true，mostmultiple 5 skip）"},
			"max_body_kb":     intp("responsetruncatelimit KB（default 1024）"),
			"timeout":         intp("timeoutsecond（default 30）"),
		}, "raw"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Raw            string `json:"raw"`
				ForceHTTPS     bool   `json:"force_https"`
				FollowRedirect *bool  `json:"follow_redirect"`
				MaxBodyKB      int    `json:"max_body_kb"`
				Timeout        int    `json:"timeout"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if strings.TrimSpace(a.Raw) == "" {
				return actool.Errorf("raw required"), nil
			}
			opt := repeater.DefaultOptions()
			opt.ForceHTTPS = a.ForceHTTPS
			if a.FollowRedirect != nil {
				opt.FollowRedirect = *a.FollowRedirect
			}
			if a.MaxBodyKB > 0 {
				opt.MaxBodyKB = a.MaxBodyKB
			}
			if a.Timeout > 0 {
				opt.TimeoutSec = a.Timeout
			}
			res, err := repeater.Send(a.Raw, opt)
			if err != nil {
				return actool.Errorf("sendfailed: " + err.Error()), nil
			}
			f := res.Final
			var sb strings.Builder
			fmt.Fprintf(&sb, "%s://%s:%d\n%s（%d ms）\n\n%s", res.Scheme, res.Host, res.Port, f.StatusLine, f.ElapsedMS, f.Headers)
			if f.Body != "" {
				fmt.Fprintf(&sb, "\n\n%s", vulnPreview(f.Body, 4000))
			}
			if len(res.Hops) > 1 {
				fmt.Fprintf(&sb, "\n\n（followrandomheavytargeted %d skip）", len(res.Hops))
			}
			if f.Err != "" {
				fmt.Fprintf(&sb, "\n\n[error] %s", f.Err)
			}
			return actool.Text(sb.String()), nil
		})
}

// repeaterCapture sendreporttextand截getcarrywhentimegetproofpage（request|response|北京whentimefaceboard），PNG fall
// evidence/repeater/。reportkeepproofuse：pathcandirectintroduceuseenter report_finding evidenceor Word report。
func (t *ToolSet) repeaterCapture() actool.CoreTool {
	return writeTool("repeater_capture",
		"reportkeepproofscreenshot：sendoriginal HTTP reporttextand截getcarrywhentimegetproofpage（request|response|北京whentimegetprooffaceboard），PNG exist evidence/repeater/。use途：operation员requirescreenshot、vulnerabilityreportneedneedallocateimagewhencall；probe/debugpleaseuse repeater_send or Bash curl。raw iscompleteoriginalreporttext（\\n automaticrepair \\r\\n）。note required（writebrightscreenshotproofwhat，showingetprooffaceboard）。",
		obj(map[string]any{
			"raw":         str("completeoriginalrequestreporttext"),
			"note":        str("this张screenshotneedproofwhat（showingetprooffaceboardandaudithere）"),
			"force_https": map[string]any{"type": "boolean", "description": "strongmake https（default false）"},
			"max_body_kb": intp("responsetruncatelimit KB（default 1024）"),
		}, "raw", "note"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Raw        string `json:"raw"`
				Note       string `json:"note"`
				ForceHTTPS bool   `json:"force_https"`
				MaxBodyKB  int    `json:"max_body_kb"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if strings.TrimSpace(a.Raw) == "" {
				return actool.Errorf("raw required：completeoriginalrequestreporttext"), nil
			}
			if strings.TrimSpace(a.Note) == "" {
				return actool.Errorf("note cannotisempty：writebrightthis张screenshotproofwhat"), nil
			}
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			opt := repeater.DefaultOptions()
			opt.ForceHTTPS = a.ForceHTTPS
			if a.MaxBodyKB > 0 {
				opt.MaxBodyKB = a.MaxBodyKB
			}
			res, err := repeater.Send(a.Raw, opt)
			if err != nil {
				return actool.Errorf("sendfailed: " + err.Error()), nil
			}
			sent := res.Final.RequestSent
			resp := res.Final.StatusLine
			if res.Final.Headers != "" {
				resp += "\r\n" + res.Final.Headers
			}
			if res.Final.Body != "" {
				resp += "\r\n\r\n" + res.Final.Body
			}
			if res.Final.Err != "" {
				resp += "\n\n[send/readerror] " + res.Final.Err
			}
			target := fmt.Sprintf("%s://%s:%d", res.Scheme, res.Host, res.Port)
			stamp := time.Now().Format("0102-150405")
			outDir := filepath.Join(dir, "evidence", "repeater")
			htmlPath := filepath.Join(outDir, "capture-"+stamp+".html")
			pngPath := filepath.Join(outDir, "capture-"+stamp+".png")
			html := repeater.RenderEvidenceHTML(repeater.EvidenceInput{
				RawSent:  sent,
				Response: resp,
				Target:   target,
				Note:     a.Note,
				Capture:  time.Now(),
			})
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				return actool.Errorf("builddirectoryfailed: " + err.Error()), nil
			}
			if err := os.WriteFile(htmlPath, []byte(html), 0o644); err != nil {
				return actool.Errorf("writegetproofpagefailed: " + err.Error()), nil
			}
			size, err := repeater.CaptureScreenshot(htmlPath, pngPath, 1600, 1000)
			if err != nil {
				return actool.Errorf("screenshotfailed: " + err.Error()), nil
			}
			return actool.Text(fmt.Sprintf(
				"✅ keepproofscreenshot: %s（%d KB）\neyeof: %s\nresult: %s（%d ms）\nin report_finding evidencehereuse {\"kind\":\"screenshot\",\"path\":\"%s\"} introduceuse。",
				pngPath, size/1024, a.Note, res.Final.StatusLine, res.Final.ElapsedMS, pngPath)), nil
		})
}

func (t *ToolSet) repeaterTools() []actool.CoreTool {
	return []actool.CoreTool{t.repeaterSend(), t.repeaterCapture()}
}
