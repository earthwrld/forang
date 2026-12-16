package agent

// tools_screenshot.go — web_screenshot tool：uselodgemain Chromium headless 截gettargetpage，
// falldisktoworkdirectorysupply report_finding by kind=screenshot introduceuse。
// alsosupportpassenterthisground HTML filepath（file:// protocol）截get离threadreportpage。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	actool "github.com/Autumn-27/norma/tool"
)

func (t *ToolSet) screenshotTool() actool.CoreTool {
	return writeTool("web_screenshot",
		"截gettargetnetpagescreenshot（Chromium headless，support http/https/file protocol）。produceoutput PNG falltoworkdirectory evidence/screenshots/，returnfilepath——in report_finding of evidence columntablehereuse kind=screenshot introduceusethispathi.e.cantoscreenshotattachentervulnerabilityreport。",
		obj(map[string]any{
			"url":       str("目标 URL（http://… / https://… / file://…）"),
			"width":     intp("optional，viewportwide，default 1280"),
			"height":    intp("optional，viewporthigh，default 720"),
			"wait_ms":   intp("optional，pageloadafteretcwait毫second（let JS rendercomplete），default 3000"),
			"full_page": str("optional，true=截wholepage（cancan很long），defaultonly截viewport"),
		}, "url"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			var a struct {
				URL      string   `json:"url"`
				Width    int      `json:"width"`
				Height   int      `json:"height"`
				WaitMs   int      `json:"wait_ms"`
				FullPage string   `json:"full_page"`
				Cookies  []string `json:"cookie"`
				Headers  []string `json:"header"`
				JS       string   `json:"js"`
			}
			if err := json.Unmarshal(in, &a); err != nil || strings.TrimSpace(a.URL) == "" {
				return actool.Errorf("url required"), nil
			}
			if a.Width <= 0 {
				a.Width = 1280
			}
			if a.Height <= 0 {
				a.Height = 720
			}
			if a.WaitMs <= 0 {
				a.WaitMs = 3000
			}

			outDir := filepath.Join(dir, "evidence", "screenshots")
			if err := os.MkdirAll(outDir, 0o755); err != nil {
				return actool.Errorf("builddirectoryfailed: " + err.Error()), nil
			}
			name := fmt.Sprintf("shot-%s.png", time.Now().Format("0102-150405"))
			outPath := filepath.Join(outDir, name)

			// carryloginstate/injection JS whengo Playwright render（chromium CLI notsupportcustomrequesthead）
			if len(a.Cookies) > 0 || len(a.Headers) > 0 || strings.TrimSpace(a.JS) != "" {
				helper := filepath.Join(dir, "tools", "webshot.py")
				if err := os.WriteFile(helper, []byte(webshotScript), 0o644); err != nil {
					return actool.Errorf("release助handscriptthisfailed: " + err.Error()), nil
				}
				var pargs []string
				pargs = append(pargs, "--url", a.URL, "--out", outPath,
					"--width", strconv.Itoa(a.Width), "--height", strconv.Itoa(a.Height),
					"--wait", strconv.Itoa(a.WaitMs))
				if a.FullPage == "true" {
					pargs = append(pargs, "--full")
				}
				for _, c := range a.Cookies {
					pargs = append(pargs, "--cookie", c)
				}
				for _, h := range a.Headers {
					pargs = append(pargs, "--header", h)
				}
				if strings.TrimSpace(a.JS) != "" {
					pargs = append(pargs, "--js", a.JS)
				}
				cmd := exec.CommandContext(ctx, "python3", append([]string{helper}, pargs...)...)
				var pout strings.Builder
				cmd.Stdout, cmd.Stderr = &pout, &pout
				if err := cmd.Run(); err != nil {
					return actool.Errorf("Playwright screenshotfailed: " + err.Error() + "; " + strings.TrimSpace(pout.String())), nil
				}
				st, serr := os.Stat(outPath)
				if serr != nil || st.Size() < 1000 {
					return actool.Errorf("screenshotartifactexception（not existinor <1KB）"), nil
				}
				return actool.Text("screenshotalreadysave（carryloginstate）: " + outPath + "。use bind_finding_evidence 绑tovulnerability，reportattachrecordand Word automaticembedimage。"), nil
			}
			args := []string{
				"--headless", "--disable-gpu", "--no-sandbox",
				"--hide-scrollbars",
				fmt.Sprintf("--window-size=%d,%d", a.Width, a.Height),
				fmt.Sprintf("--virtual-time-budget=%d", a.WaitMs),
				fmt.Sprintf("--screenshot=%s", outPath),
			}
			if a.FullPage == "true" {
				// Chromium headless full-page: useexceedbighighdegree模拟
				args = append(args, fmt.Sprintf("--window-size=%d,%d", a.Width, 10000))
			}
			args = append(args, a.URL)

			cmd := exec.CommandContext(ctx, "chromium", args...)
			var out strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &out
			if err := cmd.Run(); err != nil {
				return actool.Errorf(fmt.Sprintf("screenshotfailed: %v\n%s", err, vulnPreview(out.String(), 300))), nil
			}
			st, serr := os.Stat(outPath)
			if serr != nil || st.Size() < 1000 {
				return actool.Errorf("screenshotartifactexception（not existinor <1KB）"), nil
			}
			return actool.Text(fmt.Sprintf("✅ screenshotalreadysave: %s（%d KB）\nin report_finding evidence hereuse {\"kind\":\"screenshot\",\"path\":\"%s\"} introduceuse。", outPath, st.Size()/1024, outPath)), nil
		})
}
