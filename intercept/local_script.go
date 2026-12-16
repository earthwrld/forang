package intercept

// local_script.go — Bash executionthisgroundscriptthiswhenofsource codeattachcarry：judgeonlylookcommandrow
// `python3 fetch_pages.py` unable tojudgmentscriptthis副douse（onlyread or writedeletetarget），onlycan
// ASK convertmanual。thishereinconstructbuildauditinputwhenmentiongetscriptthispath，readoutputsource code（limittaskwork
// directoryinside）random ReviewInput.local_script belowsendtojudge。
//
// 2026-11-25 supplement（threadabovefeedback「AI onlycanlooktosystemrun了certainscriptthis、looknottoscriptthiscontent」）：
// realcommandthroughusuallyisrepeatmergeshapestate，早periodimplementonlyrecognize `python3 x.py` thistype"singlecommand + scriptthisparameter"，
// bybelowthreeclassallfallempty，judgeonlycanlookto `bash probe.sh` 干瞪眼：
//  1. repeatmergecommand：`cd /work/i697 && bash probe.sh | tee round1.log`
//  2. shell packageinstall：`sh -c 'bash probe.sh'`
//  3. sameoneitemcommandhereappear场generatescriptthis：`cat > probe.sh <<'EOF' … EOF && bash probe.sh`
// appearinbysegmentscan（&& / || / ; / | / switchrow），递returndisplayopen `-c`，andfor"approvalwhenfilestill
// not existinbutcommandselfcarry heredoc"of情况directfromcommandhere抽insideconnectsource code。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	scriptHeadLimit  = 8 << 10 // headdepartment 8K（imports + main逻辑passusuallyinfront）
	scriptTailLimit  = 4 << 10 // taildepartment 4K（delete/clean循环usuallyin末tail）
	scriptTotalCap   = 32 << 10
	scriptMaxScripts = 3 // oneitemcommandmostmultipleattachcarry 3 countscriptthis，avoidpromptword爆drop
)

// scriptRunners commandrowfirstjourneysequence → aftercontinuefirstcountnonflagparameterviewisscriptthispath。
var scriptRunners = map[string]bool{
	"python": true, "python3": true, "python2": true,
	"bash": true, "sh": true, "zsh": true, "dash": true,
	"node": true, "perl": true, "ruby": true, "php": true,
	"osascript": true, "pwsh": true,
}

// scriptExts clarifyofscriptthisextensionname（noextensionnamealsocan，rely runner determine）。
var scriptExts = map[string]bool{
	".py": true, ".pyw": true, ".sh": true, ".bash": true, ".zsh": true,
	".js": true, ".mjs": true, ".cjs": true, ".pl": true, ".pm": true,
	".rb": true, ".php": true, ".ps1": true, ".lua": true,
}

// ExtractScriptPath from Bash commandherementiongetbyexecutionofthisgroundscriptthispath（firstcount）。
// keepoldsignaturesupplysincehavecall/testuseuse；newcodepleaseuse ExtractScriptPaths。
func ExtractScriptPath(command string) string {
	ps := ExtractScriptPaths(command)
	if len(ps) == 0 {
		return ""
	}
	return ps[0]
}

// ExtractScriptPaths from（cancanisrepeatmergeof）Bash commandherementiongetallbyexecutionscriptthispath。
// support：`a && bash x.sh | tee log`、`sh -c 'bash y.sh'`、`(cd d; python z.py)`。
func ExtractScriptPaths(command string) []string {
	seen := map[string]bool{}
	var out []string
	var walk func(cmd string, depth int)
	walk = func(cmd string, depth int) {
		if depth > 2 {
			return
		}
		for _, seg := range splitSegments(cmd) {
			if p := extractOne(seg); p != "" {
				if !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
				continue
			}
			// sh -c '...' / bash -c "..." → 递returndisplayopeninsidelayercommand
			if inner := extractInlineCommand(seg); inner != "" {
				walk(inner, depth+1)
			}
		}
	}
	walk(command, 0)
	return out
}

// splitSegments by shell connection符cutsegment（introducenumberinsideofconnection符notcut）。
func splitSegments(s string) []string {
	var out []string
	var cur strings.Builder
	inS, inD := false, false
	flush := func() {
		if t := strings.TrimSpace(cur.String()); t != "" {
			out = append(out, t)
		}
		cur.Reset()
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'' && !inD:
			inS = !inS
			cur.WriteByte(c)
		case c == '"' && !inS:
			inD = !inD
			cur.WriteByte(c)
		case inS || inD:
			cur.WriteByte(c)
		case c == '\n' || c == ';':
			flush()
		case c == '&' || c == '|':
			flush()
			if i+1 < len(s) && (s[i+1] == '&' || s[i+1] == '|') {
				i++
			}
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}

// extractOne fromsinglecountcommandsegmentheregetoutputbyexecutionofscriptthispath。
func extractOne(seg string) string {
	fields := splitFields(seg)
	if len(fields) < 2 {
		return ""
	}
	// 剥drop env / sudo / nohup / timeout etcfrontsuffix
	i := 0
	for i < len(fields) {
		f := fields[i]
		if f == "env" || f == "sudo" || f == "nohup" || f == "command" {
			i++
			for i < len(fields) && strings.Contains(fields[i], "=") && !strings.HasPrefix(fields[i], "-") {
				i++
			}
			continue
		}
		if f == "timeout" {
			i += 2 // timeout 30s bash x.sh
			continue
		}
		break
	}
	if i >= len(fields) {
		return ""
	}
	// shapestate A：scriptthisitselfdoiscommandfirsttoken（`./dns_round.sh r1`、`/opt/x/probe.sh`），
	// rely shebang execution，no bash/python frontsuffix——threadabove 1799 numberapprovalthenisthistype。
	// onlyrecognizecarryscriptthisextensionnameof（`./dns_round.sh`、`/opt/x/probe.sh`）；
	// nakedcanexecutionfile（`./custom-runner`、`/usr/bin/curl`）notwhenscriptthis，avoidtotwoentermakereadentercome
	if !scriptRunners[filepath.Base(fields[i])] {
		if tok := unquote(fields[i]); scriptExts[strings.ToLower(filepath.Ext(tok))] && strings.Contains(tok, "/") {
			return tok
		}
	}
	if !scriptRunners[filepath.Base(fields[i])] {
		return ""
	}
	runner := filepath.Base(fields[i])
	skipNext := false
	for j := i + 1; j < len(fields); j++ {
		f := unquote(fields[j]) // introducenumberpackage裹ofpath（python3 'my script.py'）needgo壳
		if skipNext {
			skipNext = false
			continue
		}
		if f == "-c" || f == "-m" || f == "-W" || f == "-e" {
			skipNext = true // thissome flag ofbelowonecountparameteriscode/modulename，notisfile
			continue
		}
		if strings.HasPrefix(f, "-") {
			continue
		}
		if strings.Contains(f, "=") && !strings.Contains(f, "/") {
			continue // stillcancanis env 风frame KEY=VAL
		}
		// heavytargeted符notisscriptthis：`2>/dev/null`、`>/tmp/o`、`2>&1`、`<in`
		if strings.ContainsAny(f, "<>") || strings.HasPrefix(f, "/dev/") {
			continue
		}
		if !looksLikeScript(runner, f) {
			continue
		}
		return f
	}
	return ""
}

// extractInlineCommand get `sh -c '<payload>'` ofinsidelayercommandtextthis。
func extractInlineCommand(seg string) string {
	fields := splitFields(seg)
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "-c" {
			inner := strings.TrimSpace(unquote(fields[i+1]))
			if inner != "" && (strings.ContainsAny(inner, " \t/") || scriptRunners[filepath.Base(inner)]) {
				return inner
			}
		}
	}
	return ""
}

// looksLikeScript parameter像not像byexecutionofscriptthisfile：havescriptthisextensionnamedirectrecognize；noextensionnamewhen
// shell 系canrunnakedname（bash runme），explaindevice系（python/node…）须carrypathdivide隔符。
func looksLikeScript(runner, f string) bool {
	if f == "" || isAllDigits(f) {
		return false
	}
	if scriptExts[strings.ToLower(filepath.Ext(f))] {
		return true
	}
	switch runner {
	case "bash", "sh", "zsh", "dash":
		return !strings.Contains(f, "://") // nakedname/pathallrecognize；URL notrecognize
	}
	return strings.Contains(f, "/")
}

// AttachLocalScript is Bash callattachcarryscriptthissource code（workdirectoryinsidejustread；越boundaryrecord ReadError）。
// returnof ref 恒non nil（readnottoalsohave ReadError instruction），supplyjudgebyinformationnotsufficientprocess。
func AttachLocalScript(in *ReviewInput, arguments json.RawMessage) {
	if in == nil || in.Tool != "Bash" {
		return
	}
	var args struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(arguments, &args); err != nil {
		return
	}
	paths := ExtractScriptPaths(args.Command)
	if len(paths) == 0 {
		// noscriptthisfile，butcancanhave"喂toexplaindeviceofinsideconnectcode"
		if refs := extractInlineCode(args.Command); len(refs) > 0 {
			in.LocalScript = &refs[0]
			in.LocalScripts = refs
		}
		return
	}
	if len(paths) > scriptMaxScripts {
		paths = paths[:scriptMaxScripts]
	}
	var refs []LocalScriptRef
	budget := scriptTotalCap
	for _, raw := range paths {
		refs = append(refs, loadScriptRef(in.WorkingDir, raw, args.Command, &budget))
	}
	// sameoneitemcommandherecancansincehavescriptthisfile又have stdin insideconnectcode，twooneallcarryabove
	refs = append(refs, extractInlineCode(args.Command)...)
	if len(refs) > scriptMaxScripts {
		refs = refs[:scriptMaxScripts]
	}
	first := refs[0]
	in.LocalScript = &first
	in.LocalScripts = refs
}

// extractInlineCode 抽「noscriptthisfile、codego stdin/parameter」ofshapestate：
//
//	python3 - <<'EOF' … EOF      （stdin heredoc）
//	bash -s <<EOF … EOF
//	python3 -c '...'             （-c insideconnectcode）
//
// thissomecodeincommandrowherelookgetsee，butoldimplementwhenbecome"noscriptthis"directskippassed，judgeonlycan ASK。
func extractInlineCode(command string) []LocalScriptRef {
	var refs []LocalScriptRef
	lines := strings.Split(command, "\n")
	for i := 0; i < len(lines); i++ {
		ln := lines[i]
		seg := ln
		idx := strings.Index(ln, "<<")
		if idx >= 0 {
			seg = ln[:idx]
		}
		runner, marker := stdinRunner(seg)
		if runner == "" {
			continue
		}
		if marker == "stdin" && idx >= 0 {
			delim := parseHeredocDelimiter(ln[idx:])
			if delim == "" {
				continue
			}
			var body []string
			ok := false
			for j := i + 1; j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) == delim {
					ok = true
					i = j
					break
				}
				body = append(body, lines[j])
			}
			if !ok || len(body) == 0 {
				continue
			}
			refs = append(refs, LocalScriptRef{
				Path:    "<stdin:" + runner + ">",
				Content: strings.Join(body, "\n"),
				Source:  "command-inline",
			})
			continue
		}
		if marker == "c" {
			// python3 -c "..." / node -e "..."：get -c/-e afterfacethatsegment
			if code := flagCode(ln); code != "" {
				refs = append(refs, LocalScriptRef{
					Path:    "<-c:" + runner + ">",
					Content: code,
					Source:  "command-inline",
				})
			}
		}
	}
	return refs
}

// stdinRunner judgmentthissegmentcommandiselse「explaindevice + from stdin readcode」or「explaindevice -c insideconnect」。
func stdinRunner(seg string) (runner, marker string) {
	fields := splitFields(seg)
	for i, f := range fields {
		base := filepath.Base(unquote(f))
		if !scriptRunners[base] {
			continue
		}
		// explaindeviceafterofmark：`-`（stdin）、`-s`（bash from stdin）、`-c`/`-e`（insideconnect）
		for j := i + 1; j < len(fields); j++ {
			t := unquote(fields[j])
			switch t {
			case "-":
				return base, "stdin"
			case "-s":
				return base, "stdin"
			case "-c", "-e":
				return base, "c"
			}
			if !strings.HasPrefix(t, "-") {
				break // 遇tofileparameterthennotis stdin shapestate
			}
		}
		return "", ""
	}
	return "", ""
}

// flagCode get `-c` / `-e` afterfaceofcodecharacterstring。
func flagCode(line string) string {
	fields := splitFields(line)
	for i := 0; i+1 < len(fields); i++ {
		if t := unquote(fields[i]); t == "-c" || t == "-e" {
			return unquote(fields[i+1])
		}
	}
	return ""
}

// loadScriptRef readsinglecountscriptthis：excellentfirst磁disk；磁disknowhenfromcommandhereof heredoc 抽insideconnectsource code。
func loadScriptRef(workingDir, raw, command string, budget *int) LocalScriptRef {
	ref := LocalScriptRef{Path: raw}

	p := raw
	if !filepath.IsAbs(p) {
		if workingDir == "" {
			if src, ok := extractInlineScript(command, raw); ok {
				ref.Content = clipScript(src, budget)
				ref.Source = "command-inline"
				return ref
			}
			ref.ReadError = "each otherforpathandno working_directory，unable toreadscriptthisfile"
			return ref
		}
		p = filepath.Join(workingDir, p)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		ref.ReadError = "pathparsefailed"
		return ref
	}
	// 越boundaryprotection：onlyreadthistaskdatatree（tasks/<id>/…，contain兄弟intentdirectory）。
	// putwidetotaskrootandnotissinglecountintentdirectory，isbecauseis agent usuallyrepeatuseaboveonerounddirectoryhereofscriptthis；
	// stillnot越outputtask，防auditpasswaychangebecomearbitraryfilereadport。
	if workingDir != "" && !withinTaskTree(abs, workingDir) {
		ref.ReadError = "scriptthispathnotintaskworkdirectoryinside，notattachcarrycontent（防auditpasswayreadarbitraryfile）"
		return ref
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		// filestillnot existin（sameonecommandhereappear场generate）→ fromcommandof heredoc 抽body
		if src, ok := extractInlineScript(command, raw); ok {
			ref.Content = clipScript(src, budget)
			ref.Source = "command-inline"
			return ref
		}
		// alsocancanis"byotheronescriptthissendgenerate"：`sed ... src.sh > dst.sh`、`cp src dst`、
		// `awk ... src > dst`。threadabove #1843 thenisthistype：judgeonlylookto dst readfailed → ASK → timeoutby拒。
		if srcContent, srcPath, genCmd, ok := resolveGeneratedScript(command, raw, workingDir); ok {
			ref.Content = clipScript(srcContent, budget)
			ref.Source = "generated-from:" + srcPath
			ref.GeneratedBy = genCmd
			return ref
		}
		ref.ReadError = "readfailed: " + err.Error()
		return ref
	}
	if len(data) > scriptTotalCap {
		ref.ReadError = fmt.Sprintf("scriptthisexceedpassed %d byte，notattachcarry（疑似datafileormistakejudge）", scriptTotalCap)
		return ref
	}
	ref.Content = clipScript(string(data), budget)
	ref.Truncated = len(ref.Content) < len(data)
	if ref.Truncated {
		ref.Source = "file-truncated"
	} else {
		ref.Source = "file"
	}
	return ref
}

// clipScript by"head 8K + tail 4K"truncate，andfromtotalenjoypredictcalculatehere扣减。
func clipScript(s string, budget *int) string {
	if *budget <= 0 {
		return ""
	}
	if len(s) > *budget {
		s = s[:*budget]
	}
	out := s
	if len(s) > scriptHeadLimit+scriptTailLimit {
		head := s[:scriptHeadLimit]
		tail := s[len(s)-scriptTailLimit:]
		out = head + "\n……[in略 " + fmt.Sprint(len(s)-scriptHeadLimit-scriptTailLimit) + " byte]……\n" + tail
	}
	*budget -= len(s)
	return out
}

// extractInlineScript fromcommandhere抽 `cat > <path> <<'EOF' … EOF` / `tee <path> <<EOF`
// ofclassinsideconnectwriteenterofscriptthisbody。path canbyoriginalvalue、each otherfornameor basename match。
func extractInlineScript(command, path string) (string, bool) {
	lines := strings.Split(command, "\n")
	want := filepath.Base(path)
	for i := 0; i < len(lines); i++ {
		ln := lines[i]
		idx := strings.Index(ln, "<<")
		if idx < 0 || !redirectsTo(ln[:idx], path, want) {
			continue
		}
		delim := parseHeredocDelimiter(ln[idx:])
		if delim == "" {
			continue
		}
		var body []string
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == delim {
				return strings.Join(body, "\n"), true
			}
			body = append(body, lines[j])
		}
		return "", false // noend符：not猜
	}
	return "", false
}

// redirectsTo judgment heredoc offrontofthatsegmenthereiselsetooutputheavytargetedto了 path（orsamenamefile）。
func redirectsTo(prefix, path, base string) bool {
	for _, tok := range splitFields(prefix) {
		tok = strings.TrimSpace(strings.TrimLeft(tok, ">"))
		if tok == "" || tok == ">" {
			continue
		}
		if tok == path || filepath.Base(tok) == base {
			return true
		}
	}
	return false
}

// parseHeredocDelimiter parse `<<'EOF'` / `<<-EOF` / `<<"EOF"` hereofendmark。
func parseHeredocDelimiter(s string) string {
	s = strings.TrimPrefix(s, "<<")
	s = strings.TrimPrefix(s, "-")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if q := s[0]; q == '\'' || q == '"' {
		end := strings.IndexByte(s[1:], q)
		if end < 0 {
			return ""
		}
		return s[1 : 1+end]
	}
	if i := strings.IndexAny(s, " \t"); i > 0 {
		return s[:i]
	}
	return s
}

// unquote removepackage裹ofintroducenumber。
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// isAllDigits fullcountcharacterstring（port/countcharacterparameter）。
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// splitFields 简易commanddivideword（introducenumberpackage裹doisonecountfield；notdisplayopenpassallocate/variable）。
func splitFields(s string) []string {
	var out []string
	var cur strings.Builder
	inS, inD := false, false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case r == '\'' && !inD:
			inS = !inS
			cur.WriteRune(r)
		case r == '"' && !inS:
			inD = !inD
			cur.WriteRune(r)
		case (r == ' ' || r == '\t' || r == '\n') && !inS && !inD:
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

// ScriptExcerptFor to「manualapproval」useofscriptthisbodysummary（judgecannotneedmanualwhen，personalsoneedlookgetsee）。
// andjudgeinputtotalusesameonesetmentionget逻辑，onlygetfront excerptLimit byte。
func ScriptExcerptFor(toolName string, input json.RawMessage) string {
	const excerptLimit = 1200
	in := &ReviewInput{Tool: toolName}
	// manualsidenoworkdirectoryabovebelowtextwhen，stillcanfromcommand heredoc here抽tobody
	AttachLocalScript(in, input)
	if in.LocalScripts == nil && in.LocalScript != nil {
		in.LocalScripts = []LocalScriptRef{*in.LocalScript}
	}
	var b strings.Builder
	for _, ref := range in.LocalScripts {
		if ref.Content == "" {
			continue
		}
		from := "scriptthisfile"
		if ref.Source == "command-inline" {
			from = "commandinsideconnect（heredoc，executionwhenappear场generate）"
		}
		remain := excerptLimit
		fmt.Fprintf(&b, "\n\n📄 %s（%s）:\n```\n%s\n```", ref.Path, from, clipScript(ref.Content, &remain))
	}
	return b.String()
}

// resolveGeneratedScript parse「targetscriptthisbyotheronefilesendgenerate」ofshapestate：
//
//	sed 's|a|b|' src.sh > dst.sh      （threadabove #1843）
//	cp src.sh dst.sh
//	awk '{...}' src.sh > dst.sh
//	cat src.sh > dst.sh
//
// returnsourcefilebody、sourcepathandsendgeneratecommandfragment。onlyreadsameonetaskdirectorytreeinsideoffile：
// taskofeachintentdirectoryis兄弟close系（tasks/18/i798 ← tasks/18/i775），
// soboundaryfrom"currentintentdirectory"putwideto"thistaskrootdirectory"，stillnot越outputtask。
func resolveGeneratedScript(command, dstPath, workingDir string) (content, srcPath, genCmd string, ok bool) {
	want := filepath.Base(dstPath)
	for _, seg := range splitSegments(command) {
		if !writesTo(seg, dstPath, want) {
			continue
		}
		for _, cand := range candidateSources(seg, dstPath) {
			abs := cand
			if !filepath.IsAbs(abs) {
				if workingDir == "" {
					continue
				}
				abs = filepath.Join(workingDir, abs)
			}
			if !withinTaskTree(abs, workingDir) {
				continue
			}
			data, err := os.ReadFile(abs)
			if err != nil {
				continue
			}
			return string(data), abs, strings.TrimSpace(seg), true
		}
	}
	return "", "", "", false
}

// writesTo judgmentthiscommandsegmentiselsetooutputwriteto dst（`… > dst`、`… >> dst`、`cp x dst`、`tee dst`）。
func writesTo(seg, dstPath, base string) bool {
	fields := splitFields(seg)
	for i, f := range fields {
		t := unquote(f)
		if t == ">" || t == ">>" {
			if i+1 < len(fields) {
				n := unquote(fields[i+1])
				if n == dstPath || filepath.Base(n) == base {
					return true
				}
			}
			continue
		}
		if strings.HasPrefix(t, ">") && strings.TrimPrefix(t, ">") != "" {
			n := strings.TrimLeft(t, ">")
			if n == dstPath || filepath.Base(n) == base {
				return true
			}
			continue
		}
		// cp / install / tee / ln -s：mostafteronecountparameteristarget
		if base0 := filepath.Base(unquote(fields[0])); base0 == "cp" || base0 == "install" || base0 == "tee" {
			if i == len(fields)-1 && (t == dstPath || filepath.Base(t) == base) {
				return true
			}
		}
	}
	return false
}

// candidateSources fromcommandsegmenthere挑outputcancanis"sourcescriptthis"ofpath（carryscriptthisextensionname、andnotistarget）。
func candidateSources(seg, dstPath string) []string {
	var out []string
	dstBase := filepath.Base(dstPath)
	for _, f := range splitFields(seg) {
		t := unquote(f)
		if t == "" || strings.HasPrefix(t, "-") || strings.ContainsAny(t, "<>|&") {
			continue
		}
		// onlyskippassed"targetthisbody"：samenameofnakedfilenamejustistarget；carrydirectoryofsamenamefileisotheronecount
		// bitset（#1843 ofsourceisaboveonerounddirectoryhereofsamename dns_round.sh，cannotwhentargetskippassed）
		if t == dstPath || (filepath.Base(t) == dstBase && !strings.ContainsAny(t, "/\\")) {
			continue
		}
		if filepath.Ext(t) == "" || !scriptExts[strings.ToLower(filepath.Ext(t))] {
			continue
		}
		if strings.Contains(t, "=") {
			continue
		}
		out = append(out, t)
	}
	return out
}

// withinTaskTree judgmentpathiselsefallinthistaskofdatadirectorytreeinside（tasks/<id>/…）。
// compare"only whenfrontintentdirectory"wideone档：agent usuallytoaboveoneroundofscriptthiscopy/changewriteafterrepeatuse。
func withinTaskTree(abs, workingDir string) bool {
	root := taskRoot(workingDir)
	if root == "" {
		return withinDir(abs, workingDir)
	}
	return withinDir(abs, root) || abs == root
}

// taskRoot fromworkdirectorypushoutputtaskroot：…/tasks/<id>/<intent> → …/tasks/<id>。
func taskRoot(workdir string) string {
	if workdir == "" {
		return ""
	}
	clean := filepath.Clean(workdir)
	parts := strings.Split(clean, string(filepath.Separator))
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "tasks" {
			continue
		}
		if i+1 < len(parts) {
			return strings.Join(parts[:i+2], string(filepath.Separator))
		}
	}
	return ""
}

// withinDir judgment abs iselsein dir subtreeinside。
func withinDir(abs, dir string) bool {
	if dir == "" {
		return false
	}
	d, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	a, err := filepath.Abs(abs)
	if err != nil {
		return false
	}
	return a == d || strings.HasPrefix(a+string(filepath.Separator), d+string(filepath.Separator))
}
