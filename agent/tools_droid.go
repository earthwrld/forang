package agent

// tools_droid.go — movemovedevicedynamictesttoolcollect（APP penetrationpredictsetofexecutionlayer）。
//
// toolfaceformarkfullchainsentinelof DroidBridge（exec/pull/push/screencap/logcat/packages），
// butcarrierfrom「桥connect APK reverseconnect WebSocket」changeis adb straightconnect：platformlodgehostinstall adb，
// `droid_connect` to模拟device（MuMu default 127.0.0.1:16384，雷电 5555，truemachinego USB/
// wireless）afteri.e.candriver，no need toindeviceaboveinstallany东西。
//
// stringportselect：alltoolconnectreceiveoptional device parameter；notpasswhenif恰好oneplatforminthreaddevicethenautomaticselectin，
// multipleplatformwhenerrorcolumnoutputclearsingleletmodelpointname。connectionstatusbylodgehost adb server holdhave，connect onesecondary
// aftercontinuetooli.e.canrepeatuse。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	actool "github.com/Autumn-27/norma/tool"
)

const (
	droidAdbBin     = "adb"
	droidMaxOut     = 64 << 10  // shell/logcat/packages outputlimit
	droidMaxFile    = 200 << 20 // pull/screenshot falldisksizelimit
	droidTimeoutMax = 600       // shell timeoutlimit（second）
)

// SetDroidDir wires the local scratch dir for screencap/pull/push/install
// (usually the agent workDir). Empty = those file tools report unavailable.
func (t *ToolSet) SetDroidDir(dir string) { t.droidDir = dir }

func (t *ToolSet) needDroidDir() (string, error) {
	if t.droidDir == "" {
		return "", fmt.Errorf("fileclass droid toolnotcanuse（this agent notconnectpassworkdirectory）")
	}
	return t.droidDir, nil
}

// droidSerial resolves the target device to an explicit ["-s", serial] prefix.
func droidSerial(device string) ([]string, error) {
	if device != "" {
		return []string{"-s", device}, nil
	}
	out, err := exec.Command(droidAdbBin, "devices").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("lodgehost adb notcanuse（pleasesafeinstall android platform-tools）: %v", err)
	}
	var online []string
	for _, ln := range strings.Split(string(out), "\n")[1:] {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		parts := strings.Fields(ln)
		if len(parts) >= 2 && parts[1] == "device" {
			online = append(online, parts[0])
		}
	}
	switch len(online) {
	case 1:
		return []string{"-s", online[0]}, nil
	case 0:
		return nil, fmt.Errorf("nointhreaddevice，pleasefirst droid_connect（MuMu default 127.0.0.1:16384）")
	default:
		return nil, fmt.Errorf("multipleplatformdeviceinthread，pleaseuse device parameterpointname: %s", strings.Join(online, ", "))
	}
}

// droidRun runs adb with a per-call timeout and bounded output.
func droidRun(ctx context.Context, secs int, args ...string) (string, error) {
	if secs <= 0 {
		secs = 30
	}
	if secs > droidTimeoutMax {
		secs = droidTimeoutMax
	}
	c, cancel := context.WithTimeout(ctx, time.Duration(secs)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, droidAdbBin, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	out := buf.String()
	if len(out) > droidMaxOut {
		out = out[:droidMaxOut] + "\n…(outputtruncate)"
	}
	if err != nil {
		if c.Err() == context.DeadlineExceeded {
			return out, fmt.Errorf("adb timeout(%ds)", secs)
		}
		return out, err
	}
	return out, nil
}

func droidString(in json.RawMessage, key string) string {
	var a map[string]any
	if err := json.Unmarshal(in, &a); err != nil {
		return ""
	}
	s, _ := a[key].(string)
	return strings.TrimSpace(s)
}

func droidInt(in json.RawMessage, key string, def int) int {
	var a map[string]any
	if err := json.Unmarshal(in, &a); err != nil {
		return def
	}
	if v, ok := a[key].(float64); ok && v > 0 {
		return int(v)
	}
	return def
}

// ---------- toolcollect ----------

// droidTools byinstallallocateenter Worker / MainAgent toolclearsingle（tools_insert.go）。
func (t *ToolSet) droidTools() []actool.CoreTool {
	return []actool.CoreTool{
		t.droidDevicesTool(),
		t.droidConnectTool(),
		t.droidShellTool(),
		t.droidListPackagesTool(),
		t.droidScreencapTool(),
		t.droidUiautomatorTool(),
		t.droidPullTool(),
		t.droidPushTool(),
		t.droidInstallTool(),
		t.droidLogcatTool(),
		t.droidProxyTool(),
	}
}

func (t *ToolSet) droidDevicesTool() actool.CoreTool {
	return readTool("droid_devices",
		"columnoutput adb alreadyknowdeviceandinthreadstatus（device=inthread/offline/unauthorized）。APP dynamictestfrontfirsttunethistoolconfirmdevice；nointhreaddevicewhenuse droid_connect connection。",
		obj(map[string]any{}),
		func(_ context.Context, _ json.RawMessage) (actool.Result, error) {
			out, err := exec.Command(droidAdbBin, "devices", "-l").CombinedOutput()
			if err != nil {
				return actool.Errorf(fmt.Sprintf("lodgehost adb notcanuse: %v", err)), nil
			}
			return actool.Text(strings.TrimSpace(string(out))), nil
		})
}

func (t *ToolSet) droidConnectTool() actool.CoreTool {
	return writeTool("droid_connect",
		"connectiononeplatform模拟device/truemachine（adb connect host:port）。MuMu default 127.0.0.1:16384，雷电default 127.0.0.1:5555，networkdebugtruemachineis IP:5555。connectionsuccessafterother droid tooli.e.canuseuse。",
		obj(map[string]any{"addr": str("deviceaddress host:port，such as 127.0.0.1:16384")}, "addr"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			addr := droidString(in, "addr")
			if addr == "" {
				return actool.Errorf("addr required"), nil
			}
			out, err := droidRun(ctx, 20, "connect", addr)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("connection failed: %v\n%s", err, out)), nil
			}
			return actool.Text("connectionresult: " + strings.TrimSpace(out)), nil
		})
}

func (t *ToolSet) droidShellTool() actool.CoreTool {
	return writeTool("droid_shell",
		"indeviceaboveexecutiononeitem shell command（such as dumpsys activity top、input tap x y、settings get global http_proxy、dumpsys package <pkg>、su -c id）。outputlimit 64KB，timeoutdefault 30s limit 600s。",
		obj(map[string]any{
			"cmd":         str("needexecutionof shell command"),
			"device":      str("optional，device serial；onlyhaveoneplatforminthreadwhencanomit"),
			"timeoutSecs": intp("optional，default 30，limit 600"),
		}, "cmd"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			cmd := droidString(in, "cmd")
			if cmd == "" {
				return actool.Errorf("cmd required"), nil
			}
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			out, err := droidRun(ctx, droidInt(in, "timeoutSecs", 30),
				append(pre, "shell", cmd)...)
			if err != nil && out == "" {
				return actool.Errorf(fmt.Sprintf("executionfailed: %v", err)), nil
			}
			text := strings.TrimRight(out, "\n")
			if err != nil {
				text += "\n(adb error: " + err.Error() + ")"
			}
			return actool.Text(text), nil
		})
}

func (t *ToolSet) droidListPackagesTool() actool.CoreTool {
	return readTool("droid_list_packages",
		"columnoutputdeviceabovealreadysafeinstallofpackagename。defaultonlycolumnththreewayshoulduse（-3）；filter bysubstringpassedfilter（such as filter=bank or com.tencent）。APP testofstartpoint：firstcolumnpackageagain挑target。",
		obj(map[string]any{
			"device": str("optional，device serial"),
			"filter": str("optional，packagenamesubstringpassedfilter"),
			"system": intp("optional，1=connectsystempackageonestartcolumn（defaultonlyththreeway）"),
		}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			args := append(append([]string{}, pre...), "shell", "pm", "list", "packages")
			if droidInt(in, "system", 0) != 1 {
				args = append(args, "-3")
			}
			out, err := droidRun(ctx, 30, args...)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("columnoutputpackagefailed: %v", err)), nil
			}
			filter := droidString(in, "filter")
			lines := []string{}
			for _, ln := range strings.Split(out, "\n") {
				ln = strings.TrimSpace(strings.TrimPrefix(ln, "package:"))
				if ln == "" {
					continue
				}
				if filter == "" || strings.Contains(strings.ToLower(ln), strings.ToLower(filter)) {
					lines = append(lines, ln)
				}
			}
			sort.Strings(lines)
			if len(lines) == 0 {
				return actool.Text("（nomatchofpackage）"), nil
			}
			return actool.Text(fmt.Sprintf("total %d countpackage:\n%s", len(lines), strings.Join(lines, "\n"))), nil
		})
}

func (t *ToolSet) droidScreencapTool() actool.CoreTool {
	return readTool("droid_screencap",
		"截getdevicecurrent屏幕is PNG，savetoplatformworkdirectory（droid/ below）andreturnpath。allocatemerge droid_uiautomator lookclearboundaryfacestatus。",
		obj(map[string]any{"device": str("optional，device serial")}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			c, cancel := context.WithTimeout(ctx, 60*time.Second)
			defer cancel()
			var buf bytes.Buffer
			cmd := exec.CommandContext(c, droidAdbBin, append(append([]string{}, pre...), "exec-out", "screencap", "-p")...)
			cmd.Stdout = &buf
			if err := cmd.Run(); err != nil {
				return actool.Errorf(fmt.Sprintf("screenshotfailed: %v", err)), nil
			}
			if buf.Len() == 0 || buf.Len() > droidMaxFile {
				return actool.Errorf(fmt.Sprintf("screenshotexception（%d byte）", buf.Len())), nil
			}
			if err := os.MkdirAll(filepath.Join(dir, "droid"), 0o755); err != nil {
				return actool.Errorf(fmt.Sprintf("builddirectoryfailed: %v", err)), nil
			}
			name := "droid/scr-" + time.Now().Format("0102-150405") + ".png"
			path := filepath.Join(dir, name)
			if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
				return actool.Errorf(fmt.Sprintf("save failed: %v", err)), nil
			}
			return actool.Text(fmt.Sprintf("screenshotalreadysave: %s（%d KB）", path, buf.Len()/1024)), nil
		})
}

var (
	droidNodeRe  = regexp.MustCompile(`<node[^>]*>`)
	droidAttrRe  = regexp.MustCompile(`(\w+)="([^"]*)"`)
	droidBoundRe = regexp.MustCompile(`\[(-?\d+),(-?\d+)\]\[(-?\d+),(-?\d+)\]`)
)

func (t *ToolSet) droidUiautomatorTool() actool.CoreTool {
	return readTool("droid_uiautomator",
		"catchgetcurrentboundaryfaceofcontrolitemtree（uiautomator dump），returncanpointcontrolitemoftextthis/ID/classname/inheart坐mark。use坐markallocatemerge droid_shell of input tap complete UI driver；boundaryfacelooknotclearwhenrepair droid_screencap。",
		obj(map[string]any{"device": str("optional，device serial")}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			out, err := droidRun(ctx, 45, append(append([]string{}, pre...),
				"shell", "uiautomator dump /sdcard/artex_ui.xml")...)
			if err != nil || !strings.Contains(out, "dumped") {
				out2, _ := droidRun(ctx, 45, append(append([]string{}, pre...),
					"shell", "uiautomator dump /sdcard/artex_ui.xml")...)
				if !strings.Contains(out2, "dumped") {
					return actool.Errorf(fmt.Sprintf("uiautomator dump failed（boundaryfacecancanprohibitno障碍convert储，canchangeuse droid_screencap）: %s %s", strings.TrimSpace(out), strings.TrimSpace(out2))), nil
				}
				out = out2
			}
			xml, err := droidRun(ctx, 30, append(append([]string{}, pre...), "shell", "cat", "/sdcard/artex_ui.xml")...)
			_, _ = droidRun(ctx, 15, append(append([]string{}, pre...), "shell", "rm", "-f", "/sdcard/artex_ui.xml")...)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("readcontrolitemtreefailed: %v", err)), nil
			}
			var lines []string
			for _, node := range droidNodeRe.FindAllString(xml, -1) {
				attrs := map[string]string{}
				for _, m := range droidAttrRe.FindAllStringSubmatch(node, -1) {
					attrs[m[1]] = m[2]
				}
				clickable := attrs["clickable"] == "true"
				text, id := attrs["text"], attrs["resource-id"]
				if !clickable && text == "" {
					continue
				}
				b := droidBoundRe.FindStringSubmatch(attrs["bounds"])
				if len(b) != 5 {
					continue
				}
				x1, _ := strconv.Atoi(b[1])
				y1, _ := strconv.Atoi(b[2])
				x2, _ := strconv.Atoi(b[3])
				y2, _ := strconv.Atoi(b[4])
				mark := " "
				if clickable {
					mark = "*"
				}
				lines = append(lines, fmt.Sprintf("%s text=%q id=%s class=%s center=(%d,%d)",
					mark, text, id, attrs["class"], (x1+x2)/2, (y1+y2)/2))
				if len(lines) >= 80 {
					lines = append(lines, "…(truncate，total 80 item)")
					break
				}
			}
			if len(lines) == 0 {
				return actool.Text("（boundaryfacenocaninteractivecontrolitemconvert储，suggestion droid_screencap lookpractical画face）"), nil
			}
			return actool.Text("currentboundaryfacecontrolitem（* = canclick，center i.e. input tap 坐mark）:\n" + strings.Join(lines, "\n")), nil
		})
}

func (t *ToolSet) droidPullTool() actool.CoreTool {
	return writeTool("droid_file_pull",
		"fromdevicepullgetfiletoplatformworkdirectory（droid/ below），such as /data/app/…/base.apk（pullbackcomecanexchangethreeendcarrierparse/staticaudit）。limit 200MB。",
		obj(map[string]any{
			"device_path": str("deviceaboveofabsolutelyforpath"),
			"device":      str("optional，device serial"),
		}, "device_path"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			dp := droidString(in, "device_path")
			if dp == "" || !strings.HasPrefix(dp, "/") {
				return actool.Errorf("device_path mustisdeviceaboveofabsolutelyforpath"), nil
			}
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			if err := os.MkdirAll(filepath.Join(dir, "droid"), 0o755); err != nil {
				return actool.Errorf(fmt.Sprintf("builddirectoryfailed: %v", err)), nil
			}
			name := filepath.Base(dp)
			if name == "" || name == "/" || name == "." {
				return actool.Errorf("device_path needpoint totoolbodyfile"), nil
			}
			local := filepath.Join(dir, "droid", name)
			out, err := droidRun(ctx, 300, append(append([]string{}, pre...), "pull", dp, local)...)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("pullgetfailed: %v\n%s", err, strings.TrimSpace(out))), nil
			}
			st, serr := os.Stat(local)
			if serr != nil || st.Size() > droidMaxFile {
				os.Remove(local)
				return actool.Errorf("pullgetresultexception（not existinorexceedpassed 200MB limit）"), nil
			}
			return actool.Text(fmt.Sprintf("alreadypullget: %s（%d KB）", local, st.Size()/1024)), nil
		})
}

func (t *ToolSet) droidPushTool() actool.CoreTool {
	return writeTool("droid_file_push",
		"toplatformworkdirectoryhereoffilepushtodevice（such asmodifypassedofconfiguration/testdata），fallpointone般use /data/local/tmp/。",
		obj(map[string]any{
			"local_path":  str("platformworkdirectoryinsideofeach otherforpath（droid/…）orabsolutelyforpath"),
			"device_path": str("deviceaboveoftargetabsolutelyforpath"),
			"device":      str("optional，device serial"),
		}, "local_path", "device_path"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			lp := droidString(in, "local_path")
			dp := droidString(in, "device_path")
			if lp == "" || dp == "" || !strings.HasPrefix(dp, "/") {
				return actool.Errorf("local_path and device_path（deviceabsolutelyforpath）required"), nil
			}
			if !filepath.IsAbs(lp) {
				lp = filepath.Join(dir, lp)
			}
			st, err := os.Stat(lp)
			if err != nil || st.IsDir() {
				return actool.Errorf("thisgroundfilenot existin: " + lp), nil
			}
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			out, err := droidRun(ctx, 300, append(append([]string{}, pre...), "push", lp, dp)...)
			if err != nil {
				return actool.Errorf(fmt.Sprintf("pushfailed: %v\n%s", err, strings.TrimSpace(out))), nil
			}
			return actool.Text("pushcomplete: " + strings.TrimSpace(out)), nil
		})
}

func (t *ToolSet) droidInstallTool() actool.CoreTool {
	return writeTool("droid_install",
		"safeinstall APK todevice（adb install -r）。apk isplatformworkdirectoryinsideofpath（passusuallyisthreeendcarrieruploador droid_file_pull belowcomeof base.apk）。",
		obj(map[string]any{
			"apk":    str("APK inplatformworkdirectoryinsideofpath"),
			"device": str("optional，device serial"),
		}, "apk"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			dir, err := t.needDroidDir()
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			apk := droidString(in, "apk")
			if apk == "" {
				return actool.Errorf("apk required"), nil
			}
			if !filepath.IsAbs(apk) {
				apk = filepath.Join(dir, apk)
			}
			if st, serr := os.Stat(apk); serr != nil || st.IsDir() {
				return actool.Errorf("APK filenot existin: " + apk), nil
			}
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			out, err := droidRun(ctx, 300, append(append([]string{}, pre...), "install", "-r", apk)...)
			if err != nil || strings.Contains(out, "Failure") {
				return actool.Errorf(fmt.Sprintf("safeinstallfailed: %s", strings.TrimSpace(out))), nil
			}
			return actool.Text("safeinstallresult: " + strings.TrimSpace(out)), nil
		})
}

func (t *ToolSet) droidLogcatTool() actool.CoreTool {
	return readTool("droid_logcat",
		"readdevicelogbuffer（logcat -d -t N），filter bysubstringpassedfilter（packagename/tag）。usuallyuseatfind崩溃栈、leakofsensitivelog、interfaceerror。",
		obj(map[string]any{
			"device": str("optional，device serial"),
			"lines":  intp("optional，default 200，limit 2000"),
			"filter": str("optional，substringpassedfilter"),
		}),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			n := droidInt(in, "lines", 200)
			if n > 2000 {
				n = 2000
			}
			out, err := droidRun(ctx, 60, append(append([]string{}, pre...),
				"logcat", "-d", "-t", strconv.Itoa(n))...)
			if err != nil && out == "" {
				return actool.Errorf(fmt.Sprintf("readlogfailed: %v", err)), nil
			}
			filter := droidString(in, "filter")
			if filter != "" {
				var kept []string
				for _, ln := range strings.Split(out, "\n") {
					if strings.Contains(strings.ToLower(ln), strings.ToLower(filter)) {
						kept = append(kept, ln)
					}
				}
				out = strings.Join(kept, "\n")
			}
			if strings.TrimSpace(out) == "" {
				return actool.Text("（nomatchlog）"), nil
			}
			return actool.Text(strings.TrimRight(out, "\n")), nil
		})
}

func (t *ToolSet) droidProxyTool() actool.CoreTool {
	return writeTool("droid_proxy",
		"devicefullscope HTTP proxymanage：action=set when addr required（such as <platform-host>:8788，point toplatformtrafficproxydocatchpackage）；action=clear restorestraightconnect；action=status checkinquirecurrentproxy。HTTPS catchpackageneeddevicesafeinstalland信任proxy CA。",
		obj(map[string]any{
			"action": str("set / clear / status"),
			"addr":   str("action=set whenrequired，host:port"),
			"device": str("optional，device serial"),
		}, "action"),
		func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
			action := droidString(in, "action")
			pre, err := droidSerial(droidString(in, "device"))
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			switch action {
			case "set":
				addr := droidString(in, "addr")
				if addr == "" {
					return actool.Errorf("action=set when addr required"), nil
				}
				out, err := droidRun(ctx, 30, append(append([]string{}, pre...),
					"shell", "settings", "put", "global", "http_proxy", addr)...)
				if err != nil {
					return actool.Errorf(fmt.Sprintf("settingsproxyfailed: %v\n%s", err, strings.TrimSpace(out))), nil
				}
				return actool.Text("alreadysettingsdevicefullscope HTTP proxy → " + addr), nil
			case "clear":
				out, _ := droidRun(ctx, 30, append(append([]string{}, pre...),
					"shell", "settings", "put", "global", "http_proxy", ":0")...)
				return actool.Text("alreadycleardevicefullscope HTTP proxy\n" + strings.TrimSpace(out)), nil
			case "status":
				out, err := droidRun(ctx, 30, append(append([]string{}, pre...),
					"shell", "settings", "get", "global", "http_proxy")...)
				if err != nil {
					return actool.Errorf(fmt.Sprintf("checkinquirefailed: %v", err)), nil
				}
				v := strings.TrimSpace(out)
				if v == "" || v == "null" || v == ":0" {
					v = "（notsettings）"
				}
				return actool.Text("currentdevicefullscope HTTP proxy: " + v), nil
			default:
				return actool.Errorf("action onlysupport set/clear/status"), nil
			}
		})
}
