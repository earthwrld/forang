package server

// report_findings.go — vulnerabilityinplatformreport：baseat findings table（andnonexplorationimageoldchainroute）generate
// penetration testingreport。Word versionembedded finding_evidence hereofscreenshot（repeater_capture /
// web_screenshot / droid screenshot），andattachreview CVSS andconclusion。

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

var sevOrder = map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3, "info": 4}

// GET /api/tasks/{id}/report/markdown — vulnerabilityinplatformattachrecord Markdown（findings tablediscovery）。
func (s *Server) taskReportMarkdown(w http.ResponseWriter, r *http.Request) {
	md := s.findingsAppendixMarkdown(r.PathValue("id"))
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(md))
}

func sortFindingsBySeverity(fs []*db.DBFinding) {
	sort.Slice(fs, func(i, j int) bool {
		return sevOrder[fs[i].Severity] < sevOrder[fs[j].Severity]
	})
}

func (s *Server) buildFindingsDocx(t *Task, fs []*db.DBFinding) (doc *Docx) {
	doc = NewDocx()
	doc.Heading(1, "penetration testingreport")
	doc.Paragraph("targetsystem: " + firstNonEmpty(cleanCoverName(t.Description), "targetsystem"))
	doc.Paragraph("generatewhentime: " + time.Now().Format("2006-01-02 15:04:05"))
	doc.Paragraph(fmt.Sprintf("discoverytotalcount: %d", len(fs)))

	// systemcounttable
	counts := map[string]int{}
	for _, f := range fs {
		counts[f.Severity]++
	}
	rows := make([][]string, 0, 5)
	for _, sev := range []string{"critical", "high", "medium", "low", "info"} {
		label := map[string]string{"critical": "strictheavy", "high": "highdanger", "medium": "indanger", "low": "lowdanger", "info": "information"}[sev]
		rows = append(rows, []string{label, strconv.Itoa(counts[sev])})
	}
	doc.Heading(2, "风险systemcount（byreviewafteretclevel）")
	doc.Table([]string{"etclevel", "countvolume"}, rows)

	for i, f := range fs {
		doc.PageBreak()
		title := f.Name
		if title == "" {
			title = f.VulnClass
		}
		doc.Heading(2, fmt.Sprintf("%d. %s", i+1, title))

		// review/CVSS information
		upg, uerr := s.GetFindingUpgrade(f.ID)
		rev := ""
		cvssTxt := "notreview"
		if uerr == nil && upg != nil {
			if upg.Cvss > 0 {
				cvssTxt = fmt.Sprintf("CVSS %.1f（%s）", upg.Cvss, upg.CvssVector)
			}
			if upg.Review != nil && upg.Review.State == "done" {
				tag := "reviewpasspassed"
				if upg.Review.Dubious {
					tag = "reviewexist疑（evidencelackport，etclevelalreadysealtopindanger）"
				}
				rev = fmt.Sprintf("%s：%s", tag, upg.Review.Reason)
			}
		}
		statusLabel := map[string]string{"pending": "pending", "in_progress": "processing", "confirmed": "alreadyconfirm",
			"resolved": "processed", "fixed": "alreadyfixed", "false_positive": "mistakereport", "ignored": "ignore",
			"duplicate": "repeat", "risk_accepted": "风险connectreceive"}[f.Status]
		doc.Paragraph(fmt.Sprintf("etclevel: %s ｜ %s ｜ status: %s ｜ discoveryone: %s ｜ whentime: %s",
			strings.ToUpper(f.Severity), cvssTxt, statusLabel, f.Worker, f.CreatedAt.Format("2006-01-02 15:04")))
		if rev != "" {
			doc.Paragraph("reviewconclusion: " + rev)
		}
		if f.Summary != "" {
			doc.Heading(3, "description")
			writeSummaryDocx(doc, parseSummary(f.Summary))
		}
		if _, ec, _ := finalizeFindingForReport(f.Packet, f.Evidence); ec != "" {
			doc.Heading(3, "verifyconclusion")
			doc.Paragraph(plainVerdict(f))
			doc.Heading(3, "verifypassedjourney")
			doc.CodeBlock(ec)
		}
		// structuretransformevidence（screenshotembedimage / commandoutput）
		if evs, err := s.ListFindingEvidence(f.ID); err == nil {
			var shots []db.FindingEvidence
			for _, e := range evs {
				if e.Kind == "screenshot" {
					shots = append(shots, e)
					continue
				}
				var blk strings.Builder
				if e.Command != "" {
					blk.WriteString("command: " + e.Command + "\n")
				}
				if e.Output != "" {
					blk.WriteString("output:\n" + e.Output)
				}
				if blk.Len() > 0 {
					doc.Heading(3, "evidence: "+firstNonEmpty(e.Note, e.Kind))
					doc.CodeBlock(blk.String())
				}
			}
			for _, e := range shots {
				if _, err := os.Stat(e.Path); err != nil {
					continue
				}
				caption := firstNonEmpty(e.Note, "evidencescreenshot")
				doc.Heading(3, "evidencescreenshot: "+caption)
				doc.Image(e.Path, caption)
			}
		}
		// trafficsamplethis（alreadybindof HTTP evidence）
		if len(f.TrafficBindings) > 0 {
			doc.Heading(3, "trafficevidence")
			for _, b := range f.TrafficBindings {
				doc.Paragraph(fmt.Sprintf("[%s] %s %s", b.Role, b.Snapshot.Method, b.Snapshot.URL))
				if b.Snapshot.ReqHead != "" {
					doc.CodeBlock("> " + b.Snapshot.ReqHead)
				}
			}
		}
	}
	return doc
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// findingsAppendixMarkdown vulnerabilityinplatformattachrecord：thistask findings tablediscovery。
// 2026-11-23 heavyarrangeversion（userfeedback"exportof md formatnot太美观"）：
//   - reporthead：title + task元information + 风险systemcounttable + directory（HTML anchorpoint，renderdevicenoclose）
//   - etcleveluse emoji 徽mark（🔴 strictheavy…），statusintexttransform
//   - CVSS andreviewconclusionsplitopen：setlevelrowonlykeepdividecount，conclusionstandalonebecomeintroduceusechunk
//   - verifypassedjourneyhereof A/B forlight矩阵（| openheadrow）automaticmentionoutputcodechunkrenderbecometruetableframe
//   - screenshotchainconnectspellconnect public_base_url（exportafterplatformoutsidecanlook）
func (s *Server) findingsAppendixMarkdown(tID string) string {
	pid, err := strconv.ParseInt(tID, 10, 64)
	if err != nil || pid <= 0 {
		return ""
	}
	fs, err := s.m.pg.ListFindingsForExport(db.FindingFilter{}, nil)
	if err != nil {
		return ""
	}
	var own []*db.DBFinding
	for _, f := range fs {
		if f.TaskID != nil && *f.TaskID == pid {
			own = append(own, f)
		}
	}
	// 0 findings buthaveattackmovedooftask（purescanclass）alsoneedoutputmovedokeep痕attachrecord。
	actionMD := s.taskActionRowsMarkdown(pid)
	if len(own) == 0 {
		return actionMD
	}
	sortFindingsBySeverity(own)

	sevLabel := map[string]string{
		"critical": "🔴 strictheavy", "high": "🟠 highdanger", "medium": "🟡 indanger",
		"low": "🔵 lowdanger", "info": "⚪ information",
	}
	statusLabel := map[string]string{"pending": "pending", "in_progress": "processing", "confirmed": "alreadyconfirm",
		"resolved": "processed", "fixed": "alreadyfixed", "false_positive": "mistakereport", "ignored": "ignore",
		"duplicate": "repeat", "risk_accepted": "风险connectreceive"}
	baseURL := s.notifyPublicBaseURL()

	var sb strings.Builder
	sb.WriteString("# vulnerabilityinplatform · penetration testingreport\n\n")
	if t := s.taskMetaLine(pid); t != "" {
		sb.WriteString(t + "\n\n")
	}

	// 风险systemcount
	counts := map[string]int{}
	for _, f := range own {
		counts[f.Severity]++
	}
	sb.WriteString("## 风险systemcount\n\n")
	sb.WriteString("| etclevel | countvolume |\n|---|---|\n")
	for _, sev := range []string{"critical", "high", "medium", "low", "info"} {
		fmt.Fprintf(&sb, "| %s | %d |\n", sevLabel[sev], counts[sev])
	}
	fmt.Fprintf(&sb, "| **mergecount** | **%d** |\n\n", len(own))

	// directory（anchorpointuse <a id>，notdependencyrenderdeviceofintextanchorpointrulethen）
	sb.WriteString("## directory\n\n")
	for i, f := range own {
		title := f.Name
		if title == "" {
			title = f.VulnClass
		}
		fmt.Fprintf(&sb, "%d. [%s](#f%d) `%s`\n", i+1, clipRunes(title, 60), i+1, sevLabel[strings.ToLower(f.Severity)])
	}
	sb.WriteString("\n---\n\n")

	for i, f := range own {
		title := f.Name
		if title == "" {
			title = f.VulnClass
		}
		sev := strings.ToLower(f.Severity)
		fmt.Fprintf(&sb, "<a id=\"f%d\"></a>\n\n### %d. %s %s\n\n", i+1, i+1, sevLabel[sev], title)

		// 元informationtable
		cvssTxt := "notreview"
		review := ""
		if upg, uerr := s.GetFindingUpgrade(f.ID); uerr == nil && upg != nil {
			if upg.Cvss > 0 {
				cvssTxt = fmt.Sprintf("CVSS %.1f（%s）", upg.Cvss, upg.CvssVector)
			}
			if upg.Review != nil && upg.Review.Reason != "" {
				tag := "reviewconclusion"
				if upg.Review.Dubious {
					tag = "reviewexist疑（etclevelsealtopindanger）"
				}
				review = fmt.Sprintf("**%s**：%s", tag, upg.Review.Reason)
			}
		}
		worker := f.Worker
		if worker == "" {
			worker = "-"
		}
		sb.WriteString("| etclevel | setlevel | status | discoveryone | whentime |\n|---|---|---|---|---|\n")
		fmt.Fprintf(&sb, "| %s | %s | %s | %s | %s |\n\n",
			sevLabel[sev], cvssTxt, statusLabel[f.Status], worker, f.CreatedAt.Format("01-02 15:04"))
		if review != "" {
			fmt.Fprintf(&sb, "> %s\n\n", review)
		}
		if f.Summary != "" {
			sb.WriteString("**description**\n\n")
			fmt.Fprintf(&sb, "%s\n\n", reformatSummary(f.Summary))
		}
		pktClean, evClean, pktSynth := finalizeFindingForReport(f.Packet, f.Evidence)
		if pkt := strings.TrimSpace(pktClean); pkt != "" {
			fmt.Fprintf(&sb, "**POC requestpackage**（copyenter Yakit/Burp Repeater repeatappear）：\n\n```http\n%s\n```\n\n", pkt)
		} else if pkt := strings.TrimSpace(pktSynth); pkt != "" {
			fmt.Fprintf(&sb, "**POC requestpackage**（byverifycommandconvertswitch，candirectheavyput）：\n\n```http\n%s\n```\n\n", pkt)
		}
		if evClean != "" {
			sb.WriteString("**verifypassedjourneyandoutput**\n\n")
			writeEvSegments(&sb, evClean)
		}
		if evs, eerr := s.ListFindingEvidence(f.ID); eerr == nil {
			for _, e := range evs {
				if e.Kind == "screenshot" && e.Path != "" {
					u := "/api/evidence/file?path=" + url.QueryEscape(e.Path)
					if baseURL != "" {
						u = baseURL + u
					}
					fmt.Fprintf(&sb, "![evidencescreenshot](%s)\n\n*evidencescreenshot：%s*\n\n", u, firstNonEmpty(e.Note, "repeater 捕获"))
				}
			}
		}
		if i < len(own)-1 {
			sb.WriteString("---\n\n")
		}
	}
	sb.WriteString("\n")
	if rows := s.taskActionRowsMarkdown(pid); rows != "" {
		sb.WriteString(rows)
	}
	return sb.String()
}

// writeEvSegments toverifypassedjourneytextthissegmentrender：| openheadofcontinuousrowis A/B forlight矩阵，
// mentionoutputcodechunkby markdown tableframerender（thisfrontwholesegmentpackagein ``` here，tableframeshowispuretextthis）。
func writeEvSegments(sb *strings.Builder, ev string) {
	lines := strings.Split(ev, "\n")
	var codeBuf, tableBuf []string
	flushCode := func() {
		if len(codeBuf) > 0 {
			fmt.Fprintf(sb, "```\n%s\n```\n\n", strings.Join(codeBuf, "\n"))
			codeBuf = nil
		}
	}
	flushTable := func() {
		if len(tableBuf) > 0 {
			// tablebodysecondrowifnotis |---| divide隔row，byfirstrowcolumncountautomaticrepair（elsethenrendernotoutputtableframe）
			if len(tableBuf) > 1 && !strings.HasPrefix(strings.TrimSpace(tableBuf[1]), "|---") {
				cols := strings.Count(tableBuf[0], "|") - 1
				if cols < 1 {
					cols = 1
				}
				sep := "|"
				for k := 0; k < cols; k++ {
					sep += "---|"
				}
				tableBuf = append(tableBuf[:1], append([]string{sep}, tableBuf[1:]...)...)
			}
			sb.WriteString(strings.Join(tableBuf, "\n") + "\n\n")
			tableBuf = nil
		}
	}
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "|") {
			flushCode()
			tableBuf = append(tableBuf, l)
		} else {
			flushTable()
			codeBuf = append(codeBuf, l)
		}
	}
	flushCode()
	flushTable()
}

// clipRunes bycharactercounttruncate（intextsafefull）。
func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// summaryParts is finding descriptionofstructuretransformdecompose（md/word totaluse）。
type summaryParts struct {
	Core   string   // coreconclusion（onesentence）
	Body   []string // mainbodyneedpoint
	Chain  []string // attack chainstep
	Advice []string // fixedsuggestion
	Audit  []string // audit细节（md 折叠 / word smallcharacter灰segment）
}

// parseSummary to agent ofmachinedeviceauditbodylongdescriptionsplitbecome summaryParts。
// agent writewayhavesolidsetmode（"upgradelevelchain：A → B"、"fixedsuggestion：①…②…"、auditsetword），
// bymarkwordmentionget；mainbodylongsentencebyfull角dividenumbersplit；conclusionabilitymoststrong（containproof/setabilitymoveword）of
// sentencesubdocore；<200 characterof短descriptionnot折腾，Core as is。
func parseSummary(s string) summaryParts {
	var p summaryParts
	if len([]rune(s)) < 200 {
		p.Core = s
		return p
	}
	if i := strings.Index(s, "upgradelevelchain"); i >= 0 {
		seg := sentenceFrom(s[i:])
		if c := strings.TrimPrefix(strings.TrimPrefix(seg, "upgradelevelchain"), "："); c != seg {
			p.Chain = splitChain(c)
			s = strings.Replace(s, seg, "", 1)
		}
	}
	if i := strings.Index(s, "fixedsuggestion"); i >= 0 {
		seg := sentenceFrom(s[i:])
		if c := strings.TrimPrefix(strings.TrimPrefix(seg, "fixedsuggestion"), "："); c != seg {
			p.Advice = splitCircled(c)
			s = strings.Replace(s, seg, "", 1)
		}
	}
	// mainbody：firstbysentencenumbersplit，exceedlongsentenceagainbyfull角dividenumbersplit
	var sents []string
	for _, sent := range splitSentences(s) {
		if len([]rune(sent)) > 120 && strings.Contains(sent, "；") {
			sents = append(sents, strings.Split(sent, "；")...)
		} else {
			sents = append(sents, sent)
		}
	}
	coreScore := func(t string) int {
		score := 0
		for _, kw := range []string{"proof", "etcpriceat", "setability", "constructbecome", "returnbusiness", "shapebecomeforlight", "success:true"} {
			if strings.Contains(t, kw) {
				score++
			}
		}
		return score
	}
	best, bestScore := -1, -1
	for idx, t := range sents {
		if isAuditLine(strings.TrimSpace(t)) {
			continue
		}
		if sc := coreScore(t); sc > bestScore {
			best, bestScore = idx, sc
		}
	}
	for idx, t := range sents {
		t = strings.TrimRight(strings.TrimSpace(t), "；;")
		if t == "" {
			continue
		}
		if isAuditLine(t) {
			p.Audit = append(p.Audit, t)
		} else if idx == best {
			p.Core = t
		} else {
			p.Body = append(p.Body, t)
		}
	}
	if p.Core == "" && len(p.Body) > 0 {
		p.Core = p.Body[0]
		p.Body = p.Body[1:]
	}
	return p
}

// sentenceFrom getfrom s openheadtofirstcountsentencenumber（contain）offragment；nosentencenumbergetwholestring。
func sentenceFrom(s string) string {
	if i := strings.Index(s, "。"); i >= 0 {
		return s[:i+1]
	}
	return s
}

// splitChain to "A → B → C" splitbecomestepslice。
func splitChain(s string) []string {
	s = strings.TrimRight(strings.TrimSpace(s), "。")
	parts := strings.Split(s, "→")
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// splitCircled bycarry圈serial number（①②③…）splititem。
func splitCircled(s string) []string {
	markers := []string{"①", "②", "③", "④", "⑤", "⑥", "⑦", "⑧"}
	start := -1
	for _, m := range markers {
		if i := strings.Index(s, m); i >= 0 && (start < 0 || i < start) {
			start = i
		}
	}
	if start < 0 {
		return []string{strings.TrimSpace(s)}
	}
	rest := s[start:]
	var out []string
	for _, m := range markers {
		i := strings.Index(rest, m)
		if i < 0 {
			continue
		}
		end := len(rest)
		for _, m2 := range markers {
			if j := strings.Index(rest[i+len(m):], m2); j >= 0 {
				if k := i + len(m) + j; k < end {
					end = k
				}
			}
		}
		out = append(out, strings.TrimSpace(rest[i+len(m):end]))
	}
	return out
}

// splitSentences bysentencenumbercutsentence（keepsentencenumber）。
func splitSentences(s string) []string {
	var out []string
	for _, part := range strings.Split(s, "。") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		out = append(out, part+"。")
	}
	return out
}

// isAuditLine distinguishaudit/红thread/exchangeconnectclasslanguagesentence（personclass阅readwhencan折叠/弱transform）。
func isAuditLine(t string) bool {
	for _, kw := range []string{"fulljourneyonlydistinguish", "红thread遵守", "红thread", "occupybit", "keeppointexchange", "alreadytowards running", "exchangeconnect",
		"predictcalculate耗尽", "not触碰", "notsubmitany", "probetotal", "zerowriteenter", "no traffic ID", "trafficlibrarynorecord", "trafficevidenceinstruction", "besideproof"} {
		if strings.Contains(t, kw) {
			return true
		}
	}
	return false
}

// reformatSummary render md version（structuretransformdecompose → markdown）。
func reformatSummary(s string) string {
	p := parseSummary(s)
	var sb strings.Builder
	if p.Core != "" {
		fmt.Fprintf(&sb, "**core**：%s\n\n", p.Core)
	}
	for _, b := range p.Body {
		fmt.Fprintf(&sb, "- %s\n", b)
	}
	if len(p.Body) > 0 {
		sb.WriteString("\n")
	}
	if len(p.Chain) > 0 {
		sb.WriteString("**attack chain**\n\n")
		for i, step := range p.Chain {
			if i < len(p.Chain)-1 {
				fmt.Fprintf(&sb, "%s **→**\n", step)
			} else {
				fmt.Fprintf(&sb, "**%s**\n", step)
			}
		}
		sb.WriteString("\n")
	}
	if len(p.Advice) > 0 {
		sb.WriteString("**fixedsuggestion**\n\n")
		for _, a := range p.Advice {
			fmt.Fprintf(&sb, "- %s\n", a)
		}
		sb.WriteString("\n")
	}
	if len(p.Audit) > 0 {
		sb.WriteString("<details>\n<summary>技术distinguish细节（audituse）</summary>\n\n")
		for _, a := range p.Audit {
			fmt.Fprintf(&sb, "- %s\n", a)
		}
		sb.WriteString("\n</details>\n\n")
	}
	return sb.String()
}

// writeSummaryDocx tostructuretransformdescriptionrenderenter Word：coreconclusion + needpoint + attack chain +
// fixedsuggestion；audit细节usecodechunksmallcharacter呈appear（弱transformbutkeepcanauditability）。
func writeSummaryDocx(doc *Docx, p summaryParts) {
	if p.Core != "" {
		doc.FieldLine("coreconclusion", p.Core)
	}
	for _, b := range p.Body {
		// 2026-12-02：singleitemneedpointexceedpassed 100 characterwhenbysentencecutopendividepoint（as isstraight灌 = onewholechunk）。
		for _, seg := range splitLongBullet(b) {
			doc.Paragraph("· " + seg)
		}
	}
	if len(p.Chain) > 0 {
		doc.Heading(4, "attack chain")
		for i, step := range p.Chain {
			if i < len(p.Chain)-1 {
				doc.Paragraph(step + " →")
			} else {
				doc.Paragraph(step)
			}
		}
	}
	if len(p.Advice) > 0 {
		doc.Heading(4, "fixedsuggestion")
		for _, a := range p.Advice {
			doc.Paragraph("· " + a)
		}
	}
	if len(p.Audit) > 0 {
		doc.Heading(4, "技术distinguish细节（audituse）")
		var b strings.Builder
		for _, a := range p.Audit {
			b.WriteString(a + "\n")
		}
		doc.CodeBlock(b.String())
	}
}

// taskMetaLine reporthead元information（taskname/target/whentime）。
func (s *Server) taskMetaLine(pid int64) string {
	var name, goal string
	if err := s.m.PG().QueryRow(`SELECT name, COALESCE(goal,'') FROM tasks WHERE id=$1`, pid).Scan(&name, &goal); err != nil {
		return ""
	}
	if name == "" {
		name = "notlifenametask"
	}
	out := fmt.Sprintf("**task**：%s（#%d） · **generatewhentime**：%s", name, pid, time.Now().Format("2006-01-02 15:04"))
	if goal != "" {
		out += fmt.Sprintf(" · **target**：%s", clipRunes(goal, 80))
	}
	return out
}

// taskActionRowsMarkdown attackmovedokeep痕（markdown version）：bytask id checkexplorationimage
// kind=action node，outputand Word reportsamesourceofwhentimethreadtableframe。
func (s *Server) taskActionRowsMarkdown(pid int64) string {
	var expID int64
	if err := s.m.PG().QueryRow(`SELECT exploration_id FROM tasks WHERE id=$1`, pid).Scan(&expID); err != nil {
		return ""
	}
	t := &Task{ExpID: expID}
	rows := s.taskActionRows(t)
	if len(rows) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("## attackmovedokeep痕\n\n")
	fmt.Fprintf(&sb, "thistaskexecutionchainrouteaboveofclosekeyattackmovedo（automatickeep痕），total %d item：\n\n", len(rows))
	sb.WriteString("| whentime | movedotype | movedocontent | target | result |\n|---|---|---|---|---|\n")
	for _, r := range rows {
		summary := strings.ReplaceAll(r.Summary, "|", "\\|")
		detail := strings.ReplaceAll(r.Detail, "|", "\\|")
		fmt.Fprintf(&sb, "| %s | %s | %s | %s | %s |\n", r.TS, r.Type, summary, detail, r.Result)
	}
	sb.WriteString("\n")
	return sb.String()
}

// evidenceFile serviceevidencefile：GET /api/evidence/file?path=...
// limit data directoryinside + extensionnamewhitenamesingle（screenshot/textthisclass），杜absolutelypath穿越。
func (s *Server) evidenceFile(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	if p == "" {
		writeErr(w, 400, "path required")
		return
	}
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		writeErr(w, 400, "path nonway")
		return
	}
	root, rerr := filepath.Abs(s.m.dir)
	if rerr != nil || !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		writeErr(w, 400, "path 越boundary")
		return
	}
	ext := strings.ToLower(filepath.Ext(abs))
	allowed := map[string]string{
		".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
		".html": "text/html; charset=utf-8", ".txt": "text/plain; charset=utf-8",
		".log": "text/plain; charset=utf-8",
	}
	ct, ok := allowed[ext]
	if !ok {
		writeErr(w, 400, "notsupportofevidencetype")
		return
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		writeErr(w, 404, "evidencefilenot existin")
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(data)
}

// splitLongBullet topassedlongofneedpointbysentencesubcutopen，singleitemexceed 100 characterjustmove，短sentenceas isreturn。
func splitLongBullet(text string) []string {
	text = strings.TrimSpace(text)
	if len([]rune(text)) <= 100 {
		return []string{text}
	}
	var out []string
	for _, seg := range splitSentences(text) {
		seg = strings.TrimSpace(seg)
		if seg != "" {
			out = append(out, seg)
		}
	}
	if len(out) == 0 {
		return []string{text}
	}
	return out
}
