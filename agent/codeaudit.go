package agent

// codeaudit.go — source codeauditmode（bytasktake effect，portself CodeScan-Artex oftoolfacereceiveportthought）：
//   FORANG ispenetrationplatform，cannot像pureauditplatformthatsamplefullscopedeleteoutputnet/executiontool；audittaskpasspassed
//   tasks.audit_mode mark，worker/planner installallocatetoolwhenby黑namesinglepassedfilter——audittaskhere agent
//   onlyhavethisgroundfiletool（Read/Grep/Glob/LS/Write/Edit）+ platformregistertool（report_finding/
//   insert_assets/record_fact/kb_search etc），onecutconclusionbysource codeevidence支撑，notoutputnetnotexecution。
//
//   determineenterportispackagelevel resolver（server startwheninjection，check tasks.audit_mode），
//   worker.Execute by taskID checkonesecondaryandbufferexistto ToolSet。

import (
	"strings"

	actool "github.com/Autumn-27/norma/tool"
)

// auditDeniedTools audittasktool黑namesingle（smallwrite；carry * frontsuffixmatch）。
// andpenetrationtoolfaceof差collect = audittaskherebyremoveofcapability：commandexecution、outputnet、traffic、
// webshell/C2/scan/模拟device/frida/automaticupgradelevel/screenshotkeepproof（auditnotneedneedhittarget）。
var auditDeniedTools = []string{
	// SDK：commandexecution / outputnet / subproxy（session递returncarrybackabove述capability）
	"bash", "shell", "shell_session", "sleep", "monitor",
	"webfetch", "websearch", "web_search", "fetch", "curl", "wget",
	"task", "taskoutput", "taskstop", "tasklist",
	// platformpenetrationtool
	"mcp__*",
	"traffic_*",
	"repeater_*", "web_screenshot",
	"webshell_gen", "webshell_exec", "webshell_privesc", "webshell_plugin", "auto_escalate", "fingerprint",
	"port_scan", "dir_scan",
	"c2_*",
	"droid_*", "frida_*",
	// selfbuildcanexecutioncapabilityand MCP manage
	"command", "script",
	"create_custom_tool", "update_custom_tool", "create_mcp", "update_mcp", "test_custom_tool",
}

// auditModeResolver by server injection：taskID → iselseaudittask。
var auditModeResolver func(taskID int64) bool

// SetAuditModeResolver server startwheninjection（forcomplete SetTargetProxy mode）。
func SetAuditModeResolver(f func(taskID int64) bool) { auditModeResolver = f }

// taskIsAudit determinetaskiselseauditmode（resolver default = else）。
func taskIsAudit(taskID int64) bool {
	if auditModeResolver == nil {
		return false
	}
	return auditModeResolver(taskID)
}

// auditDenied hit黑namesinglei.e.剔除。
func auditDenied(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	for _, p := range auditDeniedTools {
		if strings.HasSuffix(p, "*") {
			if strings.HasPrefix(n, strings.TrimSuffix(p, "*")) {
				return true
			}
			continue
		}
		if n == p {
			return true
		}
	}
	return false
}

// FilterAuditTools passedfiltertoolcolumntable（audittaskinstallallocatewhencall）。
func FilterAuditTools(tools []actool.CoreTool) []actool.CoreTool {
	out := make([]actool.CoreTool, 0, len(tools))
	for _, t := range tools {
		if auditDenied(t.Name()) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// auditSystemBlock audittaskofsystempromptappendchunk：source codebitset + staticaudit纪law。
// sourceRel istasksource codedirectoryeach otherfor data rootofpath（tasks/<id>/source）；worker of
// workdirectoryis tasks/<id>/i<intent>，sosameleveleach otherforpath ../source i.e.source coderoot。
func auditSystemBlock(sourceRel string) string {
	b := "\n\n━━ source codeauditmode（thistaskisstaticcodeaudit）━━\n"
	b += "- by审source codealreadysolvecompressin ../source（i.e. " + sourceRel + "）：first LS ../source lookclearstructure，again Glob findenterport（**/*Controller.java、**/routes/*.js、**/urls.py、**/*.php etc），Grep 搜mode，Read 精read——firstsetbitagain精read，notneedwholelibrary乱read。\n"
	b += "- onlydostaticanalysis：notinitiateanynetworkrequest、notexecutionanycommand、notdorunwhenverify（thissometoolthistaskherenot existin）。conclusionmustbysource codeevidence支撑：vulnerabilityneedto file:rownumber + codefragment。\n"
	b += "- interfaceclearpointuse insert_assets（type=endpoint）：url/method/params/permission（publicopen/registeruser/loginuser/adminpermission/insidedepartmentinterface/other，determinerelyaccording to：鉴权注solve>interceptdevice/intimeitem>routebydividegroup）。\n"
	b += "- dataflowthreestepjustcalculatedefect：① enterportparametercancontrol ② intimecheckconfirmreallacklose ③ toreachdanger Sink（SQL/command/reversesequencecolumntransform/path/SSRF）。only「use了spellconnect」or「dependencyversionhit CVE」notcalculate——recordisexist疑facti.e.can。\n"
	b += "- adversarialtypeselfinspect：each疑似vulnerabilityfirstswitchoneitemevidencechainprooffakeonesecondary（parametertruecancontrol？checktruelacklose？pathtruecanreach？），passed了again report_finding。\n"
	b += "- onlyread纪law：notmodify ../source belowanyfile（Write/Edit onlyuseatselfselfofworkartifact）。\n"
	return b
}
