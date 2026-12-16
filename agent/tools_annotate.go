package agent

// tools_annotate.go — droid_annotate：in APP/netpagescreenshotaboveannotateclickbitset（红圈+label），
// proof"pointofiswhichcountbitset"。annotateafterof PNG can bind_finding_evidence 绑entervulnerabilityreport。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	actool "github.com/Autumn-27/norma/tool"
)

func (t *ToolSet) annotateTool() actool.CoreTool {
	return writeTool("droid_annotate",
		"inscreenshotaboveannotateclick/operationbitset（红圈+tencharacter准星+label），proof\"pointofiswhichcountbutton、whichcountinputframe\"。useusescenario：droid_screencap 截 APP pageafterannotateclick坐mark（uiautomator dump cangetto元素坐mark）；netpagescreenshotalsocanannotate。inputisalready existsofscreenshotpath，outputannotateversion PNG tosamedirectory evidence/repeater/ ororiginalimagebeside。",
		obj(map[string]any{
			"img":   str("originalimagescreenshotpath（absolutelyforpath，such as droid_screencap returnofpath）"),
			"x":     intp("click/targetof X 坐mark（screenshot像素坐mark，uiautomator dump bounds inheart）"),
			"y":     intp("click/targetof Y 坐mark"),
			"label": str("annotatetextcharacter（such as：click「login」button）"),
			"note":  str("optional：底departmentcomment（such as：越权operation演showstep 2/3）"),
		}, "img", "x", "y", "label"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Img   string `json:"img"`
				X     int    `json:"x"`
				Y     int    `json:"y"`
				Label string `json:"label"`
				Note  string `json:"note"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("parameterparsefailed: " + err.Error()), nil
			}
			if strings.TrimSpace(a.Img) == "" || a.X <= 0 || a.Y <= 0 {
				return actool.Errorf("img/x/y required"), nil
			}
			if _, err := os.Stat(a.Img); err != nil {
				return actool.Errorf("screenshotnot existin: " + a.Img), nil
			}
			dir, derr := t.needDroidDir()
			if derr != nil {
				return actool.Errorf(derr.Error()), nil
			}
			// releaseannotate助handscriptthis
			helperDir := filepath.Join(dir, "tools")
			_ = os.MkdirAll(helperDir, 0o755)
			helper := filepath.Join(helperDir, "annotate.py")
			if err := os.WriteFile(helper, []byte(annotateScript), 0o644); err != nil {
				return actool.Errorf("releaseannotatescriptthisfailed: " + err.Error()), nil
			}
			out := strings.TrimSuffix(a.Img, filepath.Ext(a.Img)) + "-annotated.png"
			args := []string{helper,
				"--img", a.Img, "--out", out,
				"--x", fmt.Sprintf("%d", a.X), "--y", fmt.Sprintf("%d", a.Y),
			}
			if a.Label != "" {
				args = append(args, "--label", a.Label)
			}
			if a.Note != "" {
				args = append(args, "--note", a.Note)
			}
			probe := execPy(args...)
			if probe.err != nil {
				return actool.Errorf(fmt.Sprintf("annotatefailed: %v；%s", probe.err, probe.out)), nil
			}
			st, serr := os.Stat(out)
			if serr != nil {
				return actool.Errorf("annotateartifactlacklose"), nil
			}
			return actool.Text(fmt.Sprintf("✅ annotatecomplete: %s（%d KB）\nuse bind_finding_evidence bindtovulnerability，reportautomaticembedimage。",
				out, st.Size()/1024)), nil
		})
}

type pyResult struct {
	err error
	out string
}

func execPy(args ...string) pyResult {
	cmd := exec.CommandContext(context.Background(), "python3", args...)
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return pyResult{err: err, out: strings.TrimSpace(out.String())}
}
