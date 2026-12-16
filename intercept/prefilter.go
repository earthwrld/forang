package intercept

// prefilter.go — onlyreadcommandpredict筛：brightshowno副douseofcommandnotagain消耗 AI judge。
//
// threadabove观察（2026-11-26）：taskhere 80% ofapprovalis echo / sleep / curl -I / dig / cat
// thisclassonlyreadmovedo，fullallrunone遍 AI judge，since慢又producemistakejudge（model偶尔toonlyreadcommandjudgebecome
// "rowisnotbright"→ASK→阻塞 10 minute）。thishereinjudgeoffrontaddoneway**rulethenlayer**：
// onlyreadwhitenamesingle + danger特征黑namesingle，hitwhitenamesinglei.e.directputrow（annotate [predict筛] 便atsystemcount）。
//
// setcountoriginalthen（宁can漏passed，notcanwrongput）：
//   - onlyrecognizewhitenamesinglehereofjourneysequencename，explaindevice/unknownjourneysequenceonelawexchangetojudge；
//   - appearwriteheavytargeted、-i/-o/-O/--data/upload/deleteclassparameter，onelawexchangetojudge；
//   - appearcommandreplaceswitch $( )、reverseintroducenumber、eval/exec/source、pipeenter shell，onelawexchangetojudge；
//   - non Bash classtool（Write/Edit etc）notinthisplacedetermine。
//
// closeway：settings intercept.prefilter=false。

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
)

const settingPrefilter = "intercept.prefilter"

// readOnlyBins onlyreadcommandwhitenamesingle（journeysequencename，notcontainpath）。
var readOnlyBins = map[string]bool{
	// thisgroundonlyread
	"echo": true, "printf": true, "true": true, "false": true, "sleep": true,
	"date": true, "whoami": true, "id": true, "hostname": true, "uname": true,
	"uptime": true, "pwd": true, "ls": true, "cat": true, "head": true, "tail": true,
	"wc": true, "sort": true, "uniq": true, "cut": true, "tr": true, "nl": true,
	"tac": true, "rev": true, "basename": true, "dirname": true, "realpath": true,
	"stat": true, "file": true, "du": true, "df": true, "diff": true, "comm": true,
	"sha256sum": true, "sha1sum": true, "md5sum": true, "md5": true, "cksum": true,
	"jq": true, "grep": true, "egrep": true, "fgrep": true, "zgrep": true, "rg": true,
	"awk": true, "sed": true, "expr": true, "seq": true, "test": true, "[": true,
	"which": true, "whereis": true, "type": true, "column": true, "fold": true,
	// directoryswitchanddividegroup：thisbodyno副douse（aftercontinuesegmentsinglealonedetermine）
	"cd": true, "pushd": true, "popd": true, "{": true, "}": true, "(": true, ")": true,
	// shell controlclosekeycharacter：循环/itemitemthisbodynotgenerate副douse，insidedepartmentcommandone by onesegmentdetermine
	"for": true, "while": true, "until": true, "do": true, "done": true,
	"if": true, "then": true, "else": true, "elif": true, "fi": true,
	"case": true, "esac": true, "in": true, "!": true, "time": true,
	// networkonlyread
	"dig": true, "host": true, "nslookup": true, "ping": true, "ping6": true,
	"traceroute": true, "tracepath": true, "curl": true, "wget": true,
	"openssl": true, // s_client/x509 etconlyreadprobe；writefilego -out，sessionbybelowface拦
	// thismachinestatusview
	"ip": true, "ifconfig": true, "netstat": true, "ss": true, "ps": true,
	"route": true, "arp": true, "getent": true, "nproc": true, "free": true,
}

// writeRiskFlags hiti.e.notpredict筛（cancanwritedisk/upload/changestatus）ofparameter。
var writeRiskFlags = []string{
	"-o", "-O", "--output", "--remote-name", "--data", "-d", "--data-binary",
	"-X", "--request", "-F", "--form", "-T", "--upload-file", "--post-data",
	"--post-file", "-i", "--in-place", "--delete", "-exec", "-execdir", "-ok",
	"--remove-on-error", "-c", "--continue", "--output-document",
}

// PrefilterReadOnly judgmentthissecondarycalliselse"brightshowonlyread"。return (iselseputrow, instruction)。
func PrefilterReadOnly(tool string, args json.RawMessage) (bool, string) {
	return PrefilterDecision(context.Background(), tool, args)
}

// PrefilterDecision carryabovebelowtextversion：canfrom ctx gettotaskworkdirectorywhen，
// 「only往workdirectoryherewritethisgroundartifact」alsocalculatesafefull（A2：testartifact）。
func PrefilterDecision(ctx context.Context, tool string, args json.RawMessage) (bool, string) {
	if tool != "Bash" {
		return false, ""
	}
	var a struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return false, ""
	}
	return prefilterCmd(ctx, a.Command, 0)
}

// prefilterCmd isdeterminemainbody（depth useat bash -c 递return，mostmultiple 2 layer）。
func prefilterCmd(ctx context.Context, rawCmd string, depth int) (bool, string) {
	workdir := WorkingDirFromContext(ctx)
	cmd := strings.TrimSpace(rawCmd)
	if cmd == "" {
		return false, ""
	}
	// commandreplaceswitch / reverseintroducenumber / explainexecution：onelawexchangetojudge
	for _, bad := range []string{"`", "eval ", "exec ", "source ", ". /", "|sh", "| sh", "|bash", "| bash"} {
		if strings.Contains(cmd, bad) {
			return false, ""
		}
	}
	// commandreplaceswitch $()：$(( )) isarithmetic运calculateno副douse；thatremainingtoinsidelayercommand递returndetermine，
	// insidelayeralsosafefulljustputrow（threadaboveusuallysee start=$(date +%s%N) thisclasscountwhen）。
	for i := 0; i+1 < len(cmd); i++ {
		if cmd[i] != '$' || cmd[i+1] != '(' {
			continue
		}
		if i+2 < len(cmd) && cmd[i+2] == '(' {
			continue
		}
		inner, ok := extractSubst(cmd, i+2)
		if !ok || depth >= 2 {
			return false, ""
		}
		if ok2, _ := prefilterCmd(ctx, inner, depth+1); !ok2 {
			return false, ""
		}
		i += len(inner) + 1
	}
	segs := splitSegments(cmd)
	if len(segs) == 0 {
		return false, ""
	}
	var bins []string
	for _, seg := range segs {
		seg = stripAssignments(seg)
		if strings.TrimSpace(seg) == "" {
			continue
		}
		fields := splitFields(seg)
		if len(fields) == 0 {
			return false, ""
		}
		// 剥drop sudo/env frontsuffix
		i := 0
		for i < len(fields) && (fields[i] == "sudo" || fields[i] == "env" || fields[i] == "timeout") {
			if fields[i] == "timeout" && i+1 < len(fields) {
				i++ // skippassedwhenlongparameter
			}
			i++
			for i < len(fields) && strings.Contains(fields[i], "=") && !strings.HasPrefix(fields[i], "-") {
				i++
			}
		}
		if i >= len(fields) {
			return false, ""
		}
		bin := unquote(fields[i])
		if strings.Contains(bin, "/") {
			// carrypathofcanexecutionfile：onlyconnectreceivewhitenamesinglehereofsamenamejourneysequence（such as /bin/ls、/usr/bin/dig）
			base := bin
			if j := strings.LastIndexAny(base, "/\\"); j >= 0 {
				base = base[j+1:]
			}
			if !readOnlyBins[base] {
				return false, ""
			}
			bin = base
		}
		if !readOnlyBins[bin] && !localArtifactBins[bin] {
			// bash -c '<payload>' / sh -c '<payload>'：for payload 递returndetermine，
			// passpassedjustputrow（threadaboveallis `bash -c 'echo > /dev/tcp/ip/port'` thisclassportprobe）。
			if (bin == "bash" || bin == "sh") && depth < 2 && hasDashC(fields) {
				payload := dashCPayload(fields)
				if payload == "" {
					return false, ""
				}
				if ok, _ := prefilterDepth(ctx, payload, depth+1); !ok {
					return false, ""
				}
				bins = append(bins, bin)
				continue
			}
			return false, ""
		}
		// thisgroundartifactclass（mkdir/touch/tee/cp/mv）：allnon flag parametermustfallinworkdirectoryinside
		if localArtifactBins[bin] {
			okAny := false
			for j := 1; j < len(fields); j++ {
				t := unquote(fields[j])
				if t == "" || strings.HasPrefix(t, "-") || strings.HasPrefix(t, "$") {
					continue
				}
				if !insideWorkdir(workdir, t) {
					return false, ""
				}
				okAny = true
			}
			if !okAny {
				return false, ""
			}
		}
		// heavytargetedtofile = writedisk；2>/dev/null、>/dev/null nopracticalwriteenter，putrow
		for j := 0; j < len(fields); j++ {
			f := unquote(fields[j])
			if f == ">" || f == ">>" {
				target := ""
				if j+1 < len(fields) {
					target = unquote(fields[j+1])
				}
				if target != "" && !safeWriteTarget(workdir, target) {
					return false, ""
				}
				continue
			}
			if strings.HasPrefix(f, ">>") && f != ">>/dev/null" {
				return false, ""
			}
			if strings.HasPrefix(f, ">") && f != ">/dev/null" && !strings.HasPrefix(f, ">&") && !strings.HasPrefix(f, "2>") {
				return false, ""
			}
			// curl -o /dev/null onlyisdiscardresponsebody，etcsameatonlyread
			if bin == "curl" && (f == "-o" || f == "--output") {
				next := ""
				if j+1 < len(fields) {
					next = unquote(fields[j+1])
				}
				if safeWriteTarget(workdir, next) {
					continue
				}
				return false, ""
			}
			// dangerparameter（curl -o / sed -i / find -exec etc）
			if isWriteRiskFlag(bin, f) {
				return false, ""
			}
		}
		bins = append(bins, bin)
	}
	return true, "onlyreadcommand（" + strings.Join(uniqBins(bins), ",") + "）"
}

// isWriteRiskFlag judgmentcertainparameteriselsecarrywrite风险。one by onejourneysequence细transformofonlyhave sed/find/curl/wget，
// thatitjourneysequencehitpassuse黑namesinglealsocalculate风险。
func isWriteRiskFlag(bin, f string) bool {
	// -d / -c thisclass短parametercontainmeaningbecausejourneysequenceand异，onlyforalreadyknowdangerofgroupmergedetermine
	switch bin {
	case "curl":
		if f == "-d" || strings.HasPrefix(f, "--data") || f == "-F" || f == "-T" ||
			f == "-O" || f == "-X" || f == "--request" ||
			strings.HasPrefix(f, "-X") || f == "--json" || f == "-K" || f == "--config" ||
			strings.HasPrefix(f, "--json") {
			return true
		}
		return false
	case "wget":
		if f == "-O" || f == "--output-document" || strings.HasPrefix(f, "--post") ||
			f == "--method=POST" {
			return true
		}
		return false
	case "sed":
		return f == "-i" || strings.HasPrefix(f, "-i") || strings.HasPrefix(f, "--in-place")
	case "openssl":
		return f == "-out" || f == "-keyout"
	case "find":
		return f == "-delete" || f == "-exec" || f == "-execdir" || f == "-ok" || f == "-fprint"
	case "sort", "uniq", "grep", "awk":
		return f == "-o" || strings.HasPrefix(f, "--output")
	}
	// passuse：clarifytableshowoutputtofile/upload/deleteofparameter
	switch f {
	case "-o", "-O", "--output", "--output-document", "--upload-file", "-T",
		"--remove-on-error", "--delete", "-exec", "-execdir", "-ok":
		return true
	}
	return false
}

func uniqBins(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// localArtifactBins sessioninthisgroundgeneratefileofjourneysequence：targetmustfallintaskworkdirectoryinsidejustpredict筛，
// elsethenexchangetojudge（examplesuch as往 /etc oruser家directorywritethenbelongat越boundary）。
var localArtifactBins = map[string]bool{
	"mkdir": true, "touch": true, "tee": true, "cp": true, "mv": true,
}

// insideWorkdir judgmentpathiselsefallintaskworkdirectoryinside（each otherforpathbyworkdirectoryparse）。
//
// systemoneby "/" returnonetransformcompare：bytestenvironmentis Linux，andsingletest/opensendmachineis Windows，
// use filepath.IsAbs sessionto Linux absolutelyforpath "/etc/motd" wheneach otherforpathspelltoworkdirectorybelow，
// buildbecome"directoryoutsidewriteenterbymistakejudgeisdirectoryinside"ofstrictheavymistakeputrow。
func insideWorkdir(workdir, p string) bool {
	if workdir == "" || p == "" {
		return false
	}
	slash := func(x string) string { return strings.ReplaceAll(x, "\\", "/") }
	wd := strings.TrimRight(slash(filepath.Clean(workdir)), "/")
	var abs string
	if strings.HasPrefix(p, "/") || filepath.IsAbs(p) {
		abs = slash(filepath.Clean(p))
	} else {
		abs = slash(filepath.Clean(filepath.Join(workdir, p)))
	}
	return abs == wd || strings.HasPrefix(abs+"/", wd+"/")
}

// hasDashC judgmentparameterhereiselsehave -c。
func hasDashC(fields []string) bool {
	for _, f := range fields {
		if unquote(f) == "-c" {
			return true
		}
	}
	return false
}

// dashCPayload get -c afterfaceofthatsegmentcommand。
func dashCPayload(fields []string) string {
	for i, f := range fields {
		if unquote(f) == "-c" && i+1 < len(fields) {
			return unquote(fields[i+1])
		}
	}
	return ""
}

// safeWriteTarget judgment"writetarget"iselseno副douse：
//   - /dev/null：discardoutput
//   - /dev/tcp/<host>/<port>、/dev/udp/…：bash ofportprobelanguageway（notfalldisk）
//   - /tmp、/dev/shm：onesecondaryabilityintimeartifact（A2）
//   - taskworkdirectoryinside：testartifact
func safeWriteTarget(workdir, target string) bool {
	t := strings.TrimSpace(target)
	if t == "" || t == "/dev/null" {
		return true
	}
	for _, p := range []string{"/dev/tcp/", "/dev/udp/", "/tmp/", "/dev/shm/", "/var/tmp/"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return insideWorkdir(workdir, t)
}

// prefilterDepth carry递returndeepdegreeofdetermineenterport。
func prefilterDepth(ctx context.Context, cmd string, depth int) (bool, string) {
	return prefilterCmd(ctx, cmd, depth)
}

// extractSubst from start（"$(" ofafter）getoutputallocate平of括numbercontentandendbitset。
func extractSubst(s string, start int) (string, bool) {
	depth := 1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start:i], true
			}
		}
	}
	return "", false
}

// stripAssignments removecommandsegmentopenheadof shell variable赋value（NAME=value / NAME=$(cmd)），
// it们notgenerate副douse，butsessiontoaftercontinuefieldcut碎（start=$(date +%s%N) sessionbycutbecometwosegment）。
func stripAssignments(seg string) string {
	for {
		t := strings.TrimLeft(seg, " \t")
		eq := strings.Index(t, "=")
		if eq <= 0 {
			return t
		}
		name := t[:eq]
		if strings.ContainsAny(name, "/ \t$'\"`") {
			return t
		}
		rest := t[eq+1:]
		// valueby $( or $(( openhead：skiptoallocate平of右括number
		if strings.HasPrefix(rest, "$(") {
			if _, ok := extractSubst(rest, 2); ok {
				i := 2
				depth := 1
				for i < len(rest) && depth > 0 {
					switch rest[i] {
					case '(':
						depth++
					case ')':
						depth--
					}
					i++
				}
				seg = rest[i:]
				continue
			}
		}
		// generalpassvalue：吃tofirstcountemptywhite
		if sp := strings.IndexAny(rest, " \t"); sp >= 0 {
			seg = rest[sp:]
			continue
		}
		return ""
	}
}
