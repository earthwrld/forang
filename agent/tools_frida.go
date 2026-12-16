package agent

// tools_frida.go — Android frida dynamicdebugtoolcollect（portselffullchainsentinel frida-tool.ts，MIT）。
// scriptthisoriginaltextinsideembedat frida_scripts/*.js（sentineloriginalversion JS，notchangemove）。
// passway：lodgehost adb forward tcp:27042 → device frida-server；frida CLI inlodgehostrun。
// outputmechanismlight抄：eachinsidebuildscriptthisinjection prelude parameter + ===== sentinel: name ===== banner，
// toolby banner divide节，eachscriptthisoutputpredictcalculate 6000 character。

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	actool "github.com/Autumn-27/norma/tool"
)

//go:embed frida_scripts/okhttp_log.js
var fsOkhttp string

//go:embed frida_scripts/ssl_pinning_bypass.js
var fsSslPinning string

//go:embed frida_scripts/root_detection_bypass.js
var fsRootBypass string

//go:embed frida_scripts/crypto_log.js
var fsCryptoLog string

//go:embed frida_scripts/native_ssl_bypass.js
var fsNativeSsl string

//go:embed frida_scripts/flutter_bypass.js
var fsFlutter string

//go:embed frida_scripts/anti_frida_bypass.js
var fsAntiFrida string

//go:embed frida_scripts/dex_dump.js
var fsDexDump string

//go:embed frida_scripts/summaries.json
var fridaSummariesRaw string

var fridaSources = map[string]string{
	"okhttp_log":         fsOkhttp,
	"ssl_pinning_bypass": fsSslPinning,
	"root_detection_bypass": fsRootBypass,
	"crypto_log":         fsCryptoLog,
	"native_ssl_bypass":  fsNativeSsl,
	"flutter_bypass":     fsFlutter,
	"anti_frida_bypass":  fsAntiFrida,
	"dex_dump":           fsDexDump,
}

var fridaSummaries map[string]string

func init() {
	_ = json.Unmarshal([]byte(fridaSummariesRaw), &fridaSummaries)
}

// FridaScriptCatalog insidebuildscriptthisclearsingle（tomodellook）。
func FridaScriptCatalog() string {
	var sb strings.Builder
	names := []string{"anti_frida_bypass", "root_detection_bypass", "ssl_pinning_bypass", "native_ssl_bypass",
		"flutter_bypass", "okhttp_log", "crypto_log", "dex_dump"}
	for _, n := range names {
		fmt.Fprintf(&sb, "- %s：%s\n", n, fridaSummaries[n])
	}
	return sb.String()
}

const fridaHost = "127.0.0.1:27042"

// fridaParseSpec parse name / name?key=value&…（sentinel parseScriptSpec）。
func fridaParseSpec(spec string) (name string, params map[string]string) {
	i := strings.Index(spec, "?")
	if i < 0 {
		return spec, nil
	}
	name = spec[:i]
	params = map[string]string{}
	for _, pair := range strings.Split(spec[i+1:], "&") {
		eq := strings.Index(pair, "=")
		if eq <= 0 {
			continue
		}
		k := strings.TrimSpace(pair[:eq])
		v, err := url.QueryUnescape(strings.TrimSpace(pair[eq+1:]))
		if err != nil {
			v = pair[eq+1:]
		}
		params[k] = v
	}
	return name, params
}

// fridaResolveScript insidebuildname → prelude+banner+source code；thatremainingviewisworkdirectorypath。
func (t *ToolSet) fridaResolveScript(dir, spec string) (string, string, error) {
	name, params := fridaParseSpec(spec)
	src, ok := fridaSources[name]
	if !ok {
		if strings.Contains(spec, "?") {
			return "", "", fmt.Errorf("unknowninsidebuildscriptthis: %s（canuse: %s）", name, strings.Join(fridaNames(), ", "))
		}
		p := spec
		if strings.Contains(p, "..") {
			return "", "", fmt.Errorf("customscriptthispathnotallowpackagecontain ..: %s", p)
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		if _, err := os.Stat(p); err != nil {
			return "", "", fmt.Errorf("scriptthissincenotisinsidebuildnamealsonotisworkdirectoryinsidefile: %s", spec)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return "", "", err
		}
		return name, string(b), nil
	}
	pj, _ := json.Marshal(params)
	prelude := "var SENTINEL_PARAMS = " + string(pj) + ";\nfunction sp(k, d) { return SENTINEL_PARAMS[k] !== undefined ? SENTINEL_PARAMS[k] : d; }\n"
	return name, prelude + "console.log(\"\\n===== sentinel: " + name + " =====\");\n" + src, nil
}

func fridaNames() []string {
	return []string{"anti_frida_bypass", "root_detection_bypass", "ssl_pinning_bypass", "native_ssl_bypass",
		"flutter_bypass", "okhttp_log", "crypto_log", "dex_dump"}
}

// fridaForward adb forward 27042（幂etc）。
func fridaForward(device string) error {
	pre, err := droidSerial(device)
	if err != nil {
		return err
	}
	out, err := droidRun(context.Background(), 15, append(append([]string{}, pre...), "forward", "tcp:27042", "tcp:27042")...)
	if err != nil {
		return fmt.Errorf("adb forward failed: %v %s", err, strings.TrimSpace(out))
	}
	return nil
}

// frida-server 17.x injectioni.e.崩，16.7.19 realtestcanuse；CLI and server versionmustallocatefor）。
func fridaBin() string {
	for _, p := range []string{os.Getenv("ARTEX_FRIDA_BIN"), "/opt/frida16/bin/frida", "frida"} {
		if p == "" {
			continue
		}
		if filepath.IsAbs(p) {
			if _, err := os.Stat(p); err == nil {
				return p
			}
			continue
		}
		if _, err := exec.LookPath(p); err == nil {
			return p
		}
	}
	return ""
}

// fridaRun inlodgehostrun frida CLI（timeout fallbackwrap up，groupmergeoutput）。
func fridaRun(secs int, args ...string) (string, error) {
	bin := fridaBin()
	if bin == "" {
		return "", fmt.Errorf("lodgehostnotsafeinstall frida CLI（模拟devicescenariosuggestion /opt/frida16 allocate frida-server 16.x）")
	}
	if secs < 5 {
		secs = 5
	}
	// stdin use sleeper 撑住：-q modebelow stdin EOF sessionlet REPL immediatelyexitoutput（resume afterscriptthis
	// scheduleddeviceallfallempty、spawn subprocessbyconnectcarry杀drop），睡fullwhenlongaftersend exit correctusuallywrap up。
	cmd := exec.Command("sh", "-c", fmt.Sprintf("(sleep %d; echo exit) | timeout %d '%s' %s 2>&1", secs, secs+5, bin, shellJoin(args)))
	out, _ := cmd.CombinedOutput() // timeout topointby杀iscorrectusuallywrap up，notcalculateerror
	return string(out), nil
}

func shellJoin(args []string) string {
	var parts []string
	for _, a := range args {
		if strings.ContainsAny(a, " '\"") {
			parts = append(parts, "'"+strings.ReplaceAll(a, "'", "'\\''")+"'")
		} else {
			parts = append(parts, a)
		}
	}
	return strings.Join(parts, " ")
}

// fridaSectionOutput by banner divide节裁剪（sentinel sectionOutput：each节 6000，节front噪声 2000，total 12000）。
func fridaSectionOutput(output string) string {
	bannerRe := regexp.MustCompile(`(?m)^===== sentinel: (\S+) =====`)
	locs := bannerRe.FindAllStringSubmatchIndex(output, -1)
	if len(locs) == 0 {
		return vulnPreview(output, 12000)
	}
	var sb strings.Builder
	if locs[0][0] > 200 {
		sb.WriteString(vulnPreview(output[:locs[0][0]], 2000) + "\n")
	}
	for i, loc := range locs {
		name := output[loc[2]:loc[3]]
		end := len(output)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		section := strings.TrimSpace(output[loc[0]:end])
		fmt.Fprintf(&sb, "── %s ──\n%s\n\n", name, vulnPreview(section, 6000))
	}
	return vulnPreview(sb.String(), 12000)
}

func (t *ToolSet) fridaTools() []actool.CoreTool {
	return []actool.CoreTool{t.fridaSetupTool(), t.fridaPsTool(), t.fridaRunTool(), t.fridaUnpackTool()}
}

func (t *ToolSet) fridaSetupTool() actool.CoreTool {
	return writeTool("droid_frida_setup",
		"initialtransformdevice frida environment：adb forward 27042 → check/startdeviceaboveof frida-server → use frida-ps verifyconnectpass。local_path optional（workdirectoryinside frida-server twoentermake，will push to /data/local/tmp/ andby root start）；deviceabovealreadyhave server whendirectrepeatuse。",
		obj(map[string]any{
			"device":     str("optional，device serial"),
			"local_path": str("optional，lodgemainworkdirectoryinside frida-server filepath（root deviceuseitpush）"),
		}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			device := droidString(in, "device")
			if err := fridaForward(device); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			pre, err := droidSerial(device)
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			local := droidString(in, "local_path")
			if local != "" {
				if !filepath.IsAbs(local) {
					local = filepath.Join(t.droidDir, local)
				}
				if _, err := os.Stat(local); err != nil {
					return actool.Errorf("local_path filenot existin: " + local), nil
				}
				if out, err := droidRun(ctx, 300, append(append([]string{}, pre...), "push", local, "/data/local/tmp/frida-server")...); err != nil {
					return actool.Errorf("push failed: " + strings.TrimSpace(out)), nil
				}
				_, _ = droidRun(ctx, 30, append(append([]string{}, pre...), "shell", "su", "-c", "chmod 755 /data/local/tmp/frida-server")...)
			}
			// alreadyinrun？
			out, _ := droidRun(ctx, 20, append(append([]string{}, pre...), "shell", "su", "-c", "pgrep -l frida-server | head -2")...)
			if !strings.Contains(out, "frida-server") {
				if local == "" {
					if out2, _ := droidRun(ctx, 20, append(append([]string{}, pre...), "shell", "su", "-c", "ls /data/local/tmp/frida-server")...); strings.Contains(out2, "No such") {
						return actool.Errorf("设备上没有 frida-server：请把对应架构的 frida-server 放到工作目录后传 local_path（下载地址 https://github.com/frida/frida/releases，select android-arm64），orselfrowpushto /data/local/tmp/frida-server"), nil
					}
				}
				_, _ = droidRun(ctx, 30, append(append([]string{}, pre...), "shell", "su", "-c", "nohup /data/local/tmp/frida-server >/dev/null 2>&1 &")...)
				time.Sleep(2 * time.Second)
			}
			ps, err := fridaRun(20, "-H", fridaHost)
			if err != nil {
				return actool.Errorf("frida CLI notcanuse: " + err.Error()), nil
			}
			if strings.Contains(ps, "Failed to connect") || strings.Contains(ps, "unable to connect") {
				return actool.Errorf("frida-server not监听（root iselsecanuse？）: " + vulnPreview(ps, 400)), nil
			}
			return actool.Text("✅ frida environmentthen绪（forward 27042 + server inrun + frida-ps connectpass）。canuseinsidebuildscriptthis：\n" + FridaScriptCatalog()), nil
		})
}

func (t *ToolSet) fridaPsTool() actool.CoreTool {
	return readTool("droid_frida_ps",
		"columnoutputdeviceaboveofprocess（frida-ps -H）。applications=true whencolumnoutputcan spawn ofshouldusepackagename。",
		obj(map[string]any{"device": str("optional"), "applications": str("optional，true=columnshoulduse（-ai）")}),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if err := fridaForward(droidString(in, "device")); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			args := []string{"-H", fridaHost}
			if strings.EqualFold(droidString(in, "applications"), "true") {
				args = append(args, "-ai")
			}
			out, err := fridaRun(30, args...)
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			return actool.Text(vulnPreview(out, 8000)), nil
		})
}

func (t *ToolSet) fridaRunTool() actool.CoreTool {
	return writeTool("droid_frida",
		"fortarget app injection frida scriptthisrun。scripts eachitemis name or name?key=value（insidebuildscriptthiscancarryparameter）orworkdirectoryinsidecustom .js path，1-4 countbysequenceinjection。app passpackagename（spawn default，can mode=attach byprocessnameadditional）orpurecountcharacter PID。app havereversedebug/inspecttest frida whento anti_frida_bypass putfirstcount。\ninsidebuildscriptthis：\n"+FridaScriptCatalog(),
		obj(map[string]any{
			"app":     str("target：packagename（spawn）/processname（mode=attach）/purecountcharacter PID"),
			"scripts": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1-4 countscriptthis spec"},
			"mode":    str("optional：spawn（default）/ attach"),
			"seconds": intp("optional，runsecondcount，default 20，5-300"),
			"device":  str("optional"),
		}, "app", "scripts"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			var a struct {
				App     string   `json:"app"`
				Scripts []string `json:"scripts"`
				Mode    string   `json:"mode"`
				Seconds int      `json:"seconds"`
				Device  string   `json:"device"`
			}
			if err := json.Unmarshal(in, &a); err != nil || a.App == "" || len(a.Scripts) == 0 {
				return actool.Errorf("app and scripts required"), nil
			}
			if len(a.Scripts) > 4 {
				a.Scripts = a.Scripts[:4]
			}
			if a.Seconds < 5 {
				a.Seconds = 20
			}
			if a.Seconds > 300 {
				a.Seconds = 300
			}
			if err := fridaForward(a.Device); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			scriptDir := filepath.Join(dir, "frida")
			if err := os.MkdirAll(scriptDir, 0o755); err != nil {
				return actool.Errorf("buildscriptthisdirectoryfailed: " + err.Error()), nil
			}
			var args []string
			for i, spec := range a.Scripts {
				name, src, rerr := t.fridaResolveScript(dir, spec)
				if rerr != nil {
					return actool.Errorf(rerr.Error()), nil
				}
				p := filepath.Join(scriptDir, fmt.Sprintf("%s-%d.js", name, i))
				if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
					return actool.Errorf("writescriptthisfailed: " + err.Error()), nil
				}
				args = append(args, "-l", p)
			}
			// targetshapestate：purecountcharacter=PID；mode=attach=-n；default spawn=-f。
			if regexp.MustCompile(`^\d+$`).MatchString(a.App) {
				args = append(args, "--pid", a.App)
			} else if a.Mode == "attach" {
				args = append(args, "-n", strings.Trim(a.App, `"'`))
			} else {
				args = append(args, "-f", a.App)
			}
			args = append(args, "-q")
			out, _ := fridaRun(a.Seconds+5, append([]string{"-H", fridaHost}, args...)...)
			return actool.Text(fridaSectionOutput(out)), nil
		})
}

func (t *ToolSet) fridaUnpackTool() actool.CoreTool {
	return writeTool("droid_unpack",
		"insideexist脱壳：spawn target app injection dex_dump scaninsideexistinof DEX andfalldisk，randomafterto /data/local/tmp/sentinel-unpack hitpackagepullbackworkdirectory（droid/unpack/<packagename>.tar andsolveopen）。适mergehardening壳（爱encryption/360/腾讯乐solidetc）；抽get壳 dump outputofwaywaybodycancanstillis nop。app havereverse frida whensuggestionfirst droid_frida carry anti_frida_bypass 试探。",
		obj(map[string]any{
			"app":     str("target app packagename"),
			"seconds": intp("optional，injectionrunsecondcount，default 30，10-120"),
			"device":  str("optional"),
		}, "app"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			app := droidString(in, "app")
			if app == "" {
				return actool.Errorf("app required"), nil
			}
			secs := droidInt(in, "seconds", 30)
			if secs < 10 {
				secs = 10
			}
			if secs > 120 {
				secs = 120
			}
			device := droidString(in, "device")
			if err := fridaForward(device); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			pre, err := droidSerial(device)
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			// 1) clearoldartifact + spawn injection dex_dump
			_, _ = droidRun(ctx, 20, append(append([]string{}, pre...), "shell", "su", "-c", "rm -rf /data/local/tmp/sentinel-unpack")...)
			_, src, _ := t.fridaResolveScript(dir, "dex_dump")
			scriptDir := filepath.Join(dir, "frida")
			_ = os.MkdirAll(scriptDir, 0o755)
			p := filepath.Join(scriptDir, "dex_dump-run.js")
			if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
				return actool.Errorf("writescriptthisfailed: " + err.Error()), nil
			}
			out, _ := fridaRun(secs+10, "-H", fridaHost, "-f", app, "-l", p, "-q")
			// 2) hitpackagepullback
			_, _ = droidRun(ctx, 60, append(append([]string{}, pre...), "shell", "su", "-c",
				"cd /data/local/tmp && tar cf unpack.tar sentinel-unpack 2>/dev/null; chmod 644 unpack.tar; ls sentinel-unpack | wc -l")...)
			dst := filepath.Join(dir, "droid", "unpack")
			_ = os.MkdirAll(dst, 0o755)
			tarPath := filepath.Join(dst, app+".tar")
			if pout, err := droidRun(ctx, 300, append(append([]string{}, pre...), "pull", "/data/local/tmp/unpack.tar", tarPath)...); err != nil {
				return actool.Errorf("脱壳artifactpullgetfailed（deviceaboveiselsegenerate了 sentinel-unpack？）: " + vulnPreview(pout, 300) + "\nfrida output:\n" + fridaSectionOutput(out)), nil
			}
			_ = exec.Command("tar", "-xf", tarPath, "-C", dst).Run()
			entries, _ := os.ReadDir(filepath.Join(dst, "sentinel-unpack"))
			return actool.Text(fmt.Sprintf("脱壳complete：%d count dex alreadyfallto %s（tar: %s）。\nfrida output节select：\n%s",
				len(entries), filepath.Join(dst, "sentinel-unpack"), tarPath, fridaSectionOutput(out))), nil
		})
}
