package webshell

// privesc.go — privilege escalationfaceanalysis。
//
// iswhatnotbuilt-in Potato / various exp twoentermake：
//   - ththreeway exp ofauthorizationstatusbigmultiplenotbright，塞enter AGPL 仓librarysession污染wholecountitemeyeofdividesendauthorization；
//   - thisclasstwoentermakeis杀软ofheavypointlight顾forimage，onefallgroundbasethismustbycheck杀，reverseandlowersuccess率。
//
// thisheredoofis「totargetofcanprivilege escalationfacestructuretransform」，exchangeto Agent judgmentthisgowhichitemroute：
// tokenpermission、SUID、sudo configuration、canwritesensitivepath、servicepathintroducenumber、AlwaysInstallElevated etc。
// platformofpricevalueinjudgmentandeditarrange，notin攒 exp bigfull。
//
// allcommandallisonlyreadcheckinquire，notchangetargetanystatus；singleitemcommandfailedonlyaffectthisitemdetermine。

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// PrivescFinding oneitemprivilege escalationthreadsearch。
type PrivescFinding struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Risk     string `json:"risk"` // critical / high / medium / low / info
	Detail   string `json:"detail"`
	Evidence string `json:"evidence"`
}

// PrivescProbe oneitemoriginal采collect（便atmanualrepeatcoreand Agent twosecondaryinference）。
type PrivescProbe struct {
	Cmd    string `json:"cmd"`
	Output string `json:"output"`
	Err    string `json:"err,omitempty"`
}

// PrivescReport privilege escalationfaceanalysisresult。
type PrivescReport struct {
	OS       string           `json:"os"` // linux / windows / unknown
	User     string           `json:"user"`
	Host     string           `json:"host"`
	Summary  string           `json:"summary"`
	Findings []PrivescFinding `json:"findings"`
	Probes   []PrivescProbe   `json:"probes"`
	// 便at Agent directreadofpuretextthisviewimage
	Text string `json:"text"`
}

// singleitemcommandoutputlimit：some find session吐how manyten thousandrow，keep着onlysessiontoabovebelowtext撑爆。
const privescMaxOut = 6000

// RunPrivesc 采collectandanalysisprivilege escalationface。c mustiscanuseoftargetconnection。
func RunPrivesc(c *Client) (*PrivescReport, error) {
	rep := &PrivescReport{}
	probe := func(cmd string) string {
		res, err := c.ExecCmd(cmd)
		p := PrivescProbe{Cmd: cmd}
		if err != nil {
			p.Err = err.Error()
			rep.Probes = append(rep.Probes, p)
			return ""
		}
		if !res.OK {
			p.Err = res.Error
			p.Output = truncate(privescMaxOut, res.Output)
			rep.Probes = append(rep.Probes, p)
			return res.Output
		}
		p.Output = truncate(privescMaxOut, res.Output)
		rep.Probes = append(rep.Probes, p)
		return res.Output
	}

	// firstjudgeplatform：uname in Windows abovenot existin，backfallto ver
	osOut := strings.ToLower(probe("uname -s 2>/dev/null || ver"))
	switch {
	case strings.Contains(osOut, "linux"):
		rep.OS = "linux"
	case strings.Contains(osOut, "windows") || strings.Contains(osOut, "microsoft"):
		rep.OS = "windows"
	default:
		rep.OS = "unknown"
	}

	switch rep.OS {
	case "linux":
		analyzeLinux(rep, probe)
	case "windows":
		analyzeWindows(rep, probe)
	default:
		// unknownplatformstilltooutputbasicidentityinformation，avoidcompletefullemptyhand
		rep.User = firstLine(probe("id 2>/dev/null || whoami"))
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "unknown-os", Title: "notcanidentifytargetoperationsystem", Risk: "info",
			Detail: "uname and ver equalnovalidoutput，privilege escalationfaceanalysisnotdisplayopen。",
		})
	}

	sortFindings(rep.Findings)
	rep.Summary = summarize(rep.Findings)
	rep.Text = renderText(rep)
	return rep, nil
}

func analyzeLinux(rep *PrivescReport, probe func(string) string) {
	idOut := probe("id 2>/dev/null")
	rep.User = firstLine(idOut)
	if h := firstLine(probe("hostname 2>/dev/null")); h != "" {
		rep.Host = h
	}

	if strings.Contains(idOut, "uid=0(") {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "already-root", Title: "currentalreadyis root", Risk: "info",
			Detail:   "processby uid=0 run，no need toprivilege escalation；aftercontinueshould考虑keep驻and横towards。",
			Evidence: rep.User,
		})
	} else {
		// non root justcontinuefindprivilege escalationpath，elsethenafterfaceofdeterminenomeaningmeaning
		groups := idOut
		if strings.Contains(groups, "docker") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "docker-group", Title: "currentuserin docker group", Risk: "critical",
				Detail:   "docker groupbecome员canmountlodgemainrootdirectorystartallowdevice，etcpriceat root。",
				Evidence: rep.User,
			})
		}

		sudo := probe("sudo -n -l 2>&1")
		if strings.Contains(sudo, "NOPASSWD") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "sudo-nopasswd", Title: "sudo 免secretcanexecution", Risk: "critical",
				Detail:   "existin NOPASSWD rulethen，candirectby root executionbyauthorizationofcommand；ifauthorizationscopecontain shell explaindevicei.e.completefullprivilege escalation。",
				Evidence: truncate(1200, sudo),
			})
		} else if strings.Contains(sudo, "(ALL") || strings.Contains(sudo, "(root") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "sudo-allowed", Title: "sudo havecanuseauthorization（needpassword）", Risk: "medium",
				Detail:   "sudo -l columnoutput了canexecutionscope；ifgettocurrentuserpasswordi.e.canexploit。",
				Evidence: truncate(1200, sudo),
			})
		}

		if w := probe("test -w /etc/passwd && echo WRITABLE || echo -"); strings.Contains(w, "WRITABLE") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "passwd-writable", Title: "/etc/passwd canwrite", Risk: "critical",
				Detail:   "candirectwriteenter uid=0 ofnewaccount（orchangeappearhaveaccount shell）after su privilege escalation。",
				Evidence: "/etc/passwd writable",
			})
		}
		if w := probe("test -w /etc/shadow && echo WRITABLE || echo -"); strings.Contains(w, "WRITABLE") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "shadow-writable", Title: "/etc/shadow canwrite", Risk: "critical",
				Detail:   "canreplaceswitch root portcause哈希，randomafter su privilege escalation。",
				Evidence: "/etc/shadow writable",
			})
		} else if r := probe("test -r /etc/shadow && echo READABLE || echo -"); strings.Contains(r, "READABLE") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "shadow-readable", Title: "/etc/shadow canread", Risk: "high",
				Detail:   "can离thread爆破 root portcause哈希。",
				Evidence: "/etc/shadow readable",
			})
		}

		// SUID：hitusuallysee GTFOBins justhavemeaningmeaning，fullvolumecolumnoutputexchangetomanual
		suid := probe("find / -xdev -perm -4000 -type f 2>/dev/null | head -60")
		hits := matchGTFOBins(suid)
		if len(hits) > 0 {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "suid-gtfobins", Title: "existincanabuseof SUID journeysequence", Risk: "high",
				Detail:   "thissome SUID journeysequencein GTFOBins havealreadyknowprivilege escalationuseway（viewversionandset），excellentfirstattempt。",
				Evidence: strings.Join(hits, ", "),
			})
		} else if len(strings.Split(strings.TrimSpace(suid), "\n")) > 1 {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "suid-list", Title: "existin SUID journeysequence（notseeusuallyseeabuseitem）", Risk: "low",
				Detail:   "alreadycolumnoutput SUID file，needbyversionone by onecountcorefor GTFOBins。",
				Evidence: truncate(1200, suid),
			})
		}

		pathW := probe(`for d in $(echo "$PATH" | tr ':' ' '); do [ -n "$d" ] && [ -w "$d" ] && echo "$d"; done`)
		if strings.TrimSpace(pathW) != "" && !strings.Contains(pathW, "ERROR") {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "path-writable", Title: "PATH inexistincanwritedirectory", Risk: "high",
				Detail:   "canincanwritedirectoryputsamenamejourneysequence劫hold root scheduledtask/scriptthiscallofcommand。",
				Evidence: truncate(800, pathW),
			})
		}

		cron := probe("ls -ld /etc/cron.d /etc/cron.daily /etc/cron.hourly 2>/dev/null; crontab -l 2>/dev/null | head -20")
		if cw := writableCron(cron); cw != "" {
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: "cron-writable", Title: "scheduledtaskdirectorycanwrite", Risk: "high",
				Detail:   "caninthisdirectory投put root executionofscheduledtask。",
				Evidence: cw,
			})
		}
	}

	if s := probe("ls -l /var/run/docker.sock 2>/dev/null"); strings.Contains(s, "docker.sock") {
		risk := "medium"
		if strings.Contains(s, "rw-rw-rw") || strings.Contains(s, "rw-rw----") {
			risk = "high"
		}
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "docker-sock", Title: "existin docker.sock", Risk: risk,
			Detail:   "onlyneedcanwrite socket thencanstart特权allowdevicemountlodgemainrootdirectory。",
			Evidence: strings.TrimSpace(s),
		})
	}

	if caps := probe("getcap -r / 2>/dev/null | head -20"); strings.Contains(caps, "cap_setuid") || strings.Contains(caps, "cap_sys_admin") {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "file-caps", Title: "discoveryhighpermission file capabilities", Risk: "high",
			Detail:   "cap_setuid/cap_sys_admin canbypass SUID limitdirectprivilege escalation。",
			Evidence: truncate(1000, caps),
		})
	}

	rep.Findings = append(rep.Findings, PrivescFinding{
		ID: "kernel", Title: "insidecoreversion（supplythisgroundprivilege escalation exp match）", Risk: "info",
		Detail:   "versionthisbodynotisvulnerability，needbysendrowversionrepair丁levelcoreforcanuse exp。",
		Evidence: firstLine(probe("uname -r 2>/dev/null")),
	})
}

func analyzeWindows(rep *PrivescReport, probe func(string) string) {
	rep.User = firstLine(probe("whoami 2>nul"))
	if h := firstLine(probe("hostname 2>nul")); h != "" {
		rep.Host = h
	}

	low := strings.ToLower(rep.User)
	if strings.Contains(low, "system") || strings.Contains(low, "nt authority\\system") {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "already-system", Title: "currentalreadyis SYSTEM", Risk: "info",
			Detail:   "processby SYSTEM run，no need toprivilege escalation。",
			Evidence: rep.User,
		})
		return
	}

	// one by onerowjudgment：wholesegmentoutputhereappear Enabled notgenerationtablecertainpermissionalreadyenable
	// （SeAssignPrimaryTokenPrivilege usuallyseeis Disabled，mistakejudgesessionletpersonwhiterunone趟 Potato）
	priv := probe("whoami /priv 2>nul")
	enabled := map[string]bool{}
	for _, line := range strings.Split(priv, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasSuffix(strings.ToLower(line), "enabled") &&
			!strings.Contains(strings.ToLower(line), "enabled") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 {
			enabled[fields[0]] = true
		}
	}
	// thisgrouptokenpermissionis Potato 家族offrontmention，hitthenneedexcellentfirst考虑
	for _, p := range []struct{ name, desc string }{
		{"SeImpersonatePrivilege", "can模拟token → Potato 家族（Juicy/Rogue/PrintSpoofer）"},
		{"SeAssignPrimaryTokenPrivilege", "canreplaceswitchprocesstoken → Potato 家族"},
		{"SeBackupPrivilege", "canbackuparbitraryfile → read SAM/SYSTEM 离threadget哈希"},
		{"SeRestorePrivilege", "canrestorearbitraryfile → coveragesystemfile"},
		{"SeTakeOwnershipPrivilege", "can夺getfileall权 → replaceswitchservicetwoentermake"},
		{"SeDebugPrivilege", "candebugarbitraryprocess → injection SYSTEM process"},
		{"SeLoadDriverPrivilege", "canloaddriver → insidecorestateprivilege escalation"},
	} {
		if enabled[p.name] {
			risk := "high"
			if p.name == "SeImpersonatePrivilege" || p.name == "SeAssignPrimaryTokenPrivilege" {
				risk = "critical"
			}
			rep.Findings = append(rep.Findings, PrivescFinding{
				ID: strings.ToLower(p.name), Title: p.name, Risk: risk,
				Detail: p.desc, Evidence: p.name,
			})
		}
	}

	if g := probe("whoami /groups 2>nul"); strings.Contains(strings.ToLower(g), "administrators") {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "local-admin", Title: "currentaccountinthisgroundadmingroup", Risk: "high",
			Detail:   "if UAC notlimit，candirectprivilege escalationtohighcompleteability；allocatemergetokenpermissionmorestable。",
			Evidence: "Administrators",
		})
	}

	// AlwaysInstallElevated：twocountregistertablebitsetallis 1 when，arbitraryusercanuse msi by SYSTEM execution
	aie1 := probe(`reg query "HKLM\SOFTWARE\Policies\Microsoft\Windows\Installer" /v AlwaysInstallElevated 2>nul`)
	aie2 := probe(`reg query "HKCU\SOFTWARE\Policies\Microsoft\Windows\Installer" /v AlwaysInstallElevated 2>nul`)
	if strings.Contains(aie1, "0x1") && strings.Contains(aie2, "0x1") {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "always-install-elevated", Title: "AlwaysInstallElevated alreadyopenstart", Risk: "critical",
			Detail:   "arbitraryusersafeinstall msi i.e.by SYSTEM permissionexecution，candirectgenerateadminaccount。",
			Evidence: "HKLM+HKCU AlwaysInstallElevated=1",
		})
	}

	// notaddintroducenumberofservicepath：pathcontainemptyframeandnotintroducenumber → can劫holdintimedirectoryhereofsamename exe
	svc := probe(`wmic service get name,displayname,pathname,startmode 2>nul | findstr /i "Auto"`)
	if bad := unquotedServicePaths(svc); len(bad) > 0 {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "unquoted-service", Title: "servicepathnotaddintroducenumber", Risk: "high",
			Detail:   "pathcontainemptyframeandnotaddintroducenumber，caninintimedirectory投putsamename exe byservicebyhighpermissionload（needdirectorycanwrite）。",
			Evidence: strings.Join(bad, "\n"),
		})
	}

	if qfe := probe(`wmic qfe get HotFixID 2>nul`); strings.Count(qfe, "KB") > 0 {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "patches", Title: "repair丁情况（supply exp match）", Risk: "info",
			Detail:   fmt.Sprintf("alreadysafeinstallrepair丁entry约 %d item，needbylackloseof热修repair丁judgmentcanusethisgroundprivilege escalation exp。", strings.Count(qfe, "KB")),
			Evidence: truncate(600, qfe),
		})
	} else {
		rep.Findings = append(rep.Findings, PrivescFinding{
			ID: "patches", Title: "unable toenumerationrepair丁（wmic cancanbyremove）", Risk: "info",
			Detail: "Win10 21H1+ usuallyremove wmic，canchangeuse PowerShell Get-HotFix。",
		})
	}
}

// ---------- parse辅助 ----------

var gtfobins = []string{
	"nmap", "find", "vim", "vi", "less", "more", "bash", "sh", "dash", "zsh",
	"python", "python3", "perl", "ruby", "lua", "php", "node", "awk", "gawk",
	"tar", "cp", "mv", "install", "env", "systemctl", "journalctl", "mount",
	"umount", "docker", "pkexec", "xxd", "ed", "nano", "ftp", "strace", "gdb",
}

// matchGTFOBins from SUID columntablehere挑outputhavealreadyknowabuseofjourneysequencename。
func matchGTFOBins(suidOut string) []string {
	seen := map[string]bool{}
	var hits []string
	for _, line := range strings.Split(suidOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "/") {
			continue
		}
		base := line
		if i := strings.LastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		for _, g := range gtfobins {
			if base == g && !seen[base] {
				seen[base] = true
				hits = append(hits, line)
			}
		}
	}
	sort.Strings(hits)
	return hits
}

// writableCron from ls -ld resulthere挑outputgroup/otherpersoncanwriteofscheduledtaskdirectory。
func writableCron(out string) string {
	var hits []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "d") || len(line) < 10 {
			continue
		}
		perm := line[:10]
		// grouporotherpersonof w bit（th 6、9 countcharacter）
		if perm[5] == 'w' || perm[8] == 'w' {
			hits = append(hits, line)
		}
	}
	return strings.Join(hits, "\n")
}

var reWinExe = regexp.MustCompile(`(?i)[a-z]:\\[^"|]*?\.exe`)

// unquotedServicePaths find「pathcontainemptyframeandnotaddintroducenumber」ofservice。
// notfromrowfirstbycolumncutdivide：wmic ofcolumnwiderandomcontent浮move，displayname thisbodycancancontainemptyframe，
// bycanexecutionfilepathreversecheckmorestable。
func unquotedServicePaths(out string) []string {
	var bad []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(strings.ToLower(line), "name") {
			continue
		}
		// alreadyaddintroducenumberofskippassed
		if strings.Contains(line, `"`) {
			continue
		}
		p := reWinExe.FindString(line)
		if p == "" {
			continue
		}
		if strings.Contains(p, " ") {
			bad = append(bad, line)
		}
	}
	return bad
}

func sortFindings(fs []PrivescFinding) {
	rank := map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3, "info": 4}
	sort.SliceStable(fs, func(i, j int) bool {
		ri, ok := rank[fs[i].Risk]
		if !ok {
			ri = 9
		}
		rj, ok := rank[fs[j].Risk]
		if !ok {
			rj = 9
		}
		return ri < rj
	})
}

func summarize(fs []PrivescFinding) string {
	n := map[string]int{}
	for _, f := range fs {
		n[f.Risk]++
	}
	if len(fs) == 0 {
		return "notdiscoverybrightshowprivilege escalationface"
	}
	var parts []string
	for _, k := range []string{"critical", "high", "medium", "low", "info"} {
		if n[k] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", k, n[k]))
		}
	}
	return strings.Join(parts, " / ")
}

func renderText(rep *PrivescReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "privilege escalationfaceanalysis：%s  user=%s  host=%s\n", rep.OS, rep.User, rep.Host)
	fmt.Fprintf(&b, "conclusion：%s\n", rep.Summary)
	for _, f := range rep.Findings {
		fmt.Fprintf(&b, "\n[%s] %s\n  %s\n", strings.ToUpper(f.Risk), f.Title, f.Detail)
		if f.Evidence != "" {
			for _, l := range strings.Split(truncate(600, f.Evidence), "\n") {
				fmt.Fprintf(&b, "  > %s\n", l)
			}
		}
	}
	return b.String()
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

func truncate(n int, s string) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n…（alreadytruncate）"
}
