package agent

// POC 闭环onlyread/receivecontrolwriteentertool（portself AI-PENTEST platform）：
//   - match_poc       fingerprint → POC 候selectbatchvolumematch（onlyread）
//   - run_poc_verify  forsingletargetrun nuclei templateverify（write：sessionrealsendrequest，gointerceptapproval）
//   - save_poc        verifysuccessafterto AI start草oftemplateenterlibrary（write）
// verifysuccessof POC justallow save_poc；notverifysuccessnotneedexistlibrary。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	actool "github.com/Autumn-27/norma/tool"
	pgdb "github.com/Autumn-27/artex/db"
)

// SetPocStore wires the POC store (nil = poc tools unavailable).
func (t *ToolSet) SetPocStore(ps *pgdb.PocStore) { t.pocs = ps }

func (t *ToolSet) needPocs(name string, run func(context.Context, json.RawMessage) (actool.Result, error)) func(context.Context, json.RawMessage) (actool.Result, error) {
	return func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
		if t.pocs == nil {
			return actool.Errorf("POC exist储notcanuse（this agent notconnectpass poc store）"), nil
		}
		return run(ctx, in)
	}
}

func (t *ToolSet) matchPocTool() actool.CoreTool {
	return readTool("match_poc",
		"POC librarybatchvolumematch：input [{target, component}]（component isfingerprintname/closekeycharacter，such as shiro、ruoyi 4.7.1、thinkphp 5.0.23），returnhitof POC 候select（id/title/cve/severity/matchclosekeycharacter）。firstrun run_web_recon getfingerprint，againtunethistoolonesecondarybatchvolumecheckfull；然afterforeach候selectread run_poc_verify preciseverify。",
		obj(map[string]any{
			"assets": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"target":    str("target URL or host"),
						"component": str("fingerprintname/versionclosekeycharacter"),
					},
					"required": []string{"target", "component"},
				},
			},
		}, "assets"),
		t.needPocs("match_poc", func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Assets []pgdb.PocTargetMatchInput `json:"assets"`
			}
			if err := json.Unmarshal(in, &a); err != nil || len(a.Assets) == 0 {
				return actool.Text("ERROR: assets required（[{target,component}]，singlesecondarymostmultiple 500 item）"), nil
			}
			if len(a.Assets) > 500 {
				a.Assets = a.Assets[:500]
			}
			matches, err := t.pocs.MatchPocs(a.Assets)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("POC matchfailed: %v", err)), nil
			}
			if len(matches) == 0 {
				return actool.Text("（POC librarynomatch候select。canrelyaccording tofingerprintandresponse特征selfrowconstructbuild nuclei yaml，verifysuccessafteruse save_poc enterlibrary。）"), nil
			}
			out := make([]map[string]any, 0, len(matches))
			for _, m := range matches {
				out = append(out, map[string]any{
					"target": m.Target, "poc_id": m.Poc.ID, "title": m.Poc.Title,
					"cve": m.Poc.CVE, "severity": m.Poc.Severity,
					"verified": m.Poc.Verified, "matched_on": m.Reason,
				})
			}
			b, _ := json.Marshal(out)
			return actool.Text(string(b)), nil
		}))
}

func (t *ToolSet) runPocVerifyTool() actool.CoreTool {
	return writeTool("run_poc_verify",
		"POC preciseverify：forsinglecounttargetexecutionlibraryherecertain nuclei template（realsendrequest）。target fillcomplete URL。return matched/not_matched；hitafterimmediately report_finding（vulnclass=componentname/cve，evidence attach nuclei output），failedmostmultiple 3 secondary payload changebodyretryaftergive up。lodgehostnotinstall nuclei whensessionclarifyerror。",
		obj(map[string]any{
			"poc_id": idp("POC libraryentry id（match_poc returnof poc_id）"),
			"target": str("完整目标 URL，如 https://example.com"),
		}, "poc_id", "target"),
		t.needPocs("run_poc_verify", func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				PocID  int64  `json:"poc_id"`
				Target string `json:"target"`
			}
			if err := json.Unmarshal(in, &a); err != nil || a.PocID <= 0 || strings.TrimSpace(a.Target) == "" {
				return actool.Text("ERROR: poc_id and target required"), nil
			}
			if !strings.HasPrefix(a.Target, "http://") && !strings.HasPrefix(a.Target, "https://") {
				return actool.Text("ERROR: target mustiscomplete URL（http/https openhead）"), nil
			}
			p, err := t.pocs.GetPoc(a.PocID)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("read POC failed: %v", err)), nil
			}
			if p == nil {
				return actool.Text(fmt.Sprintf("ERROR: POC #%d not existin", a.PocID)), nil
			}
			if strings.TrimSpace(p.Template) == "" {
				return actool.Text("ERROR: this POC templateisempty"), nil
			}
			nuclei, err := exec.LookPath("nuclei")
			if err != nil {
				return actool.Text("ERROR: lodgehostnotsafeinstall nuclei，unable toverify。pleasepromptusersafeinstall，orchangeuseplatformotherinspecttesttool。"), nil
			}
			tmp, err := osCreateTempFile("artex-agent-poc-*.yaml", p.Template)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("writetemporarytemplatefailed: %v", err)), nil
			}
			defer osRemoveTempFile(tmp.Name())

			runCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
			defer cancel()
			cmd := exec.CommandContext(runCtx, nuclei, "-u", a.Target, "-t", tmp.Name(), "-silent", "-duc")
			var outBuf, errBuf strings.Builder
			cmd.Stdout = &outBuf
			cmd.Stderr = &errBuf
			runErr := cmd.Run()
			output := strings.TrimSpace(outBuf.String())
			if output != "" && strings.Contains(output, "flag provided but not defined") {
				_ = t.pocs.RecordVerifyResult(p.ID, a.Target, "error: nuclei parameterincompatible: "+truncateRunes(output, 200), false)
				return actool.Text("ERROR: lodgehost nuclei versionpassedold，parameterincompatible。pleaseupgradelevel nuclei afterretry。"), nil
			}
			if output != "" {
				_ = t.pocs.RecordVerifyResult(p.ID, a.Target, truncateRunes("matched: "+output, 4000), true)
				return actool.Text(fmt.Sprintf("MATCHED: POC #%d in %s hit。immediately report_finding（evidence attachbybelowoutput，勿fakebuild）：\n%s",
					p.ID, a.Target, truncateRunes(output, 3000))), nil
			}
			if runErr != nil {
				res := fmt.Sprintf("error: nuclei runfailed: %v；stderr: %s", runErr, truncateRunes(errBuf.String(), 300))
				_ = t.pocs.RecordVerifyResult(p.ID, a.Target, res, false)
				return actool.Text("NOT_MATCHED（runexception）: " + res), nil
			}
			_ = t.pocs.RecordVerifyResult(p.ID, a.Target, "not_matched", false)
			return actool.Text(fmt.Sprintf("NOT_MATCHED: POC #%d in %s nothit。analysisreason（path/parameterchangeshape/already修repair），mostmultiple 3 secondarychangebodyretry；stillfailedrecordreasonskippassed，notneednoaccording tohardhit。", p.ID, a.Target)), nil
		}))
}

func (t *ToolSet) savePocTool() actool.CoreTool {
	return writeTool("save_poc",
		"POC enterlibrary：only when run_poc_verify alreadyverifyhit（ortemplatefromcan信sourceandalreadymanualconfirm）justcall。save AI start草of nuclei yaml + fingerprintclosekeycharacter，supplyaftercontinueassetbatchvolumerepeatuse。source solidsetfill ai。",
		obj(map[string]any{
			"title":     str("POC title（vulnerabilityname+component）"),
			"component": str("fingerprintmatchclosekeycharacter，逗numberdivide隔multiple（such as ruoyi,ifrely）"),
			"cve":       str("CVE editnumber（canempty）"),
			"severity":  str("critical/high/medium/low"),
			"template":  str("nuclei yaml templatefulltext"),
		}, "title", "component", "template"),
		t.needPocs("save_poc", func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			var a struct {
				Title     string `json:"title"`
				Component string `json:"component"`
				CVE       string `json:"cve"`
				Severity  string `json:"severity"`
				Template  string `json:"template"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Text("ERROR: parameternonway"), nil
			}
			if strings.TrimSpace(a.Title) == "" || strings.TrimSpace(a.Component) == "" || strings.TrimSpace(a.Template) == "" {
				return actool.Text("ERROR: title / component / template required"), nil
			}
			p, err := t.pocs.CreatePoc(a.Title, a.Component, a.CVE, a.Severity, a.Template, "ai")
			if err != nil {
				return actool.Errorf(fmt.Sprintf("POC enterlibraryfailed: %v", err)), nil
			}
			return actool.Text(fmt.Sprintf("✅ POC #%d alreadyenterlibrary：%s（component=%s）。aftercontinue BatchMatchPoc/managepagecandirectrepeatuse。", p.ID, p.Title, p.Component)), nil
		}))
}

// ensureNucleiAuthor injects `author` into the info block when missing.
func ensureNucleiAuthor(tpl string) string {
	if strings.Contains(tpl, "author:") {
		return tpl
	}
	idx := strings.Index(tpl, "info:")
	if idx < 0 {
		return tpl
	}
	rest := tpl[idx+len("info:"):]
	nl := strings.Index(rest, "\n")
	if nl < 0 {
		return tpl + "\n  author: artex\n"
	}
	return tpl[:idx+len("info:")+nl+1] + "  author: artex\n" + rest[nl+1:]
}

func osCreateTempFile(pattern, content string) (*os.File, error) {
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		return nil, err
	}
	if _, err := f.WriteString(ensureNucleiAuthor(content)); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return f, nil
}

func osRemoveTempFile(path string) { os.Remove(path) }
