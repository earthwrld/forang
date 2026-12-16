package server

// report_nsformat.go — FORANG penetration testingreport（joinlightrow业delivertemplate：sealfacetable + directorydomain +
// page眉secretlevel + pagescriptpage number + 品牌色title + etclevelallocate色风险small节 + 风险summarytable + attackmovedokeep痕）。
// structureforcompleterealdeliverreport：targetinformation → testcontent（fiveclasswayway论）→ vulnerabilityinformation（summary+one by oneitem）→
// attackmovedo痕迹 → suggestionsummary。noththreeway品牌identify。

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

var sevLabelCN = map[string]string{"critical": "strictheavy", "high": "high", "medium": "in", "low": "low", "info": "information"}

// buildNSReport groupinstallrow业templateformatof Word report。
func (s *Server) buildNSReport(t *Task, fs []*db.DBFinding) *Docx {
	doc := NewDocx()

	target := t.Description
	// reportassetcolumntableuse净transformvalue：taskdescriptionusuallybyplatforminjectionuploadattachitemchunk（path+worker pointintroduce），
	// insidedepartmentpathnotshouldappearindeliverreporthere（threadabovefeedback）。
	targetAsset := cleanAssetDesc(target)
	// sealfaceneed素canallocate（settingspage「reportsealface」卡）：org=machineconstruct署name、secretlevel、editnumberfrontsuffix。
	org := "FORANG selfmainpenetration testingplatform"
	classification := "insidedepartment资料"
	prefix := "FORANG"
	if v, ok, _ := s.m.pg.GetSetting("report.cover_org"); ok && strings.TrimSpace(v) != "" {
		org = strings.TrimSpace(v)
	}
	if v, ok, _ := s.m.pg.GetSetting("report.cover_classification"); ok && strings.TrimSpace(v) != "" {
		classification = strings.TrimSpace(v)
	}
	if v, ok, _ := s.m.pg.GetSetting("report.cover_prefix"); ok && strings.TrimSpace(v) != "" {
		prefix = strings.TrimSpace(v)
	}
	sysName := cleanCoverName(cleanAssetDesc(target))
	if sysName == "" {
		sysName = "targetsystem"
	}
	doc.SetHeader("secretlevel：" + classification)
	doc.CoverPage(sysName, "penetration testingreport", [][2]string{
		{"documentationeditnumber", prefix + "-" + t.ID + "-" + time.Now().Format("20060102")},
		{"secretlevel", classification},
		{"versioneditnumber", "V1.0"},
		{"日period", time.Now().Format("2006-01-02")},
	}, "© "+time.Now().Format("2006")+" "+org)

	// ===== directory =====
	doc.TOCPage()

	// ===== one. targetinformation =====
	doc.Heading(1, "1. targetinformation")
	doc.Heading(2, "1.1 assetcolumntable")
	doc.Table([]string{"serial number", "asset"}, [][]string{{"1", targetAsset}})
	if t.Goal != "" {
		doc.Heading(2, "1.2 testscopeandtarget")
		goalLines(doc, t.Goal)
	}

	// ===== two. testcontent =====
	doc.Heading(1, "2. testcontent")
	doc.Paragraph("thissecondarytestjoinlight OWASP Testing Guide wayway论，coveragebybelowfivebigclasstestitem：")
	contents := [][2]string{
		{"2.1 configurationmanagetest", "basicconfigurationmanagetest、shouldusemanageboundaryfacetest、HTTPwaywaytest、SSL/TLStest、shoulduseconfigurationmanagetest、expired/backuppagetest"},
		{"2.2 authenticationtest", "authenticationmodebypasstest、userenumerationtest、暴力破solvetest、竞争itemitemtest、imageshapeverifycodetest、passwordmodifypointtest、passwordresetpointtest、userregisterpointtest、注销logintest"},
		{"2.3 sessionmanagetest", "Cookietest、sessionsolidsettest、sessionvariableleaktest、CSRFtest"},
		{"2.4 authorizationtest", "bypassauthorizationmodetest、privilege escalationtest、path遍历test、business逻辑test"},
		{"2.5 dataverifytest", "SQLinjectiontest、XSStest、commandexecutiontest、fileupload/downloadtest、informationleaktest"},
	}
	for _, c := range contents {
		doc.Heading(2, c[0])
		doc.Paragraph(c[1])
	}

	// ===== three. vulnerabilityinformation（summary + one by oneitem）=====
	sorted := append([]*db.DBFinding(nil), fs...)
	sort.Slice(sorted, func(i, j int) bool {
		return sevOrder[sorted[i].Severity] < sevOrder[sorted[j].Severity]
	})
	doc.Heading(1, "3. vulnerabilityinformation")

	// 3.1 风险概览：etcleveldistributetable
	doc.Heading(2, "3.1 风险概览")
	dist := map[string]int{}
	for _, f := range sorted {
		sev := sevLabelCN[f.Severity]
		if sev == "" {
			sev = f.Severity
		}
		dist[sev]++
	}
	order := []string{"strictheavy", "high", "in", "low", "information"}
	var distRows [][]CellSpec
	total := 0
	for _, sev := range order {
		if dist[sev] > 0 {
			distRows = append(distRows, []CellSpec{
				{Text: sev, Color: sevColorOf(sev), Bold: true},
				{Text: fmt.Sprintf("%d", dist[sev])},
			})
			total += dist[sev]
		}
	}
	doc.TableRich([]string{"dangeretclevel", "countvolume"}, distRows)
	doc.Paragraph(fmt.Sprintf("totaldiscovery **%d** itemsafefullissue，bydangeretclevelsummarysuch asabove，one by oneitemdetailsseebelow。", total))

	// 3.2 vulnerabilitysummarytable
	doc.Heading(2, "3.2 vulnerabilitysummary")
	var sumRows [][]CellSpec
	for i, f := range sorted {
		sev := sevLabelCN[f.Severity]
		if sev == "" {
			sev = f.Severity
		}
		title := f.Name
		if title == "" {
			title = f.VulnClass
		}
		url := firstURL(f)
		if len(url) > 60 {
			url = url[:60] + "…"
		}
		sumRows = append(sumRows, []CellSpec{
			{Text: fmt.Sprintf("3.%d", i+3)}, // summarytableis 3.2，one by oneitemsmall节from 3.3 start
			{Text: title},
			{Text: sev, Color: sevColorOf(sev), Bold: true},
			{Text: url},
		})
	}
	doc.TableRich([]string{"editnumber", "vulnerabilityname", "dangeretclevel", "each othercloseURL"}, sumRows)

	// one by oneitemvulnerabilitysmall节（3.3 start，eachitemstandalonedividepage）
	for i, f := range sorted {
		doc.PageBreak()
		s.buildNSVulnSection(doc, i+3, f)
	}

	// ===== four. attackmovedo痕迹 =====
	doc.PageBreak()
	doc.Heading(1, "4. attackmovedo痕迹")
	actions := s.taskActionRows(t)
	if len(actions) == 0 {
		doc.Paragraph("thistasknorecordin案ofattackmovedo（purereconnaissance/manualverifyclasstask）。")
	} else {
		doc.Paragraph(fmt.Sprintf("bybelowisthistaskexecutionchainrouteaboveofclosekeyattackmovedo（exploration pathimageautomatickeep痕，contain webshell fallground/commandexecution/C2 point挥/scanreconnaissanceetc），total %d item，bywhentimearrangecolumn：", len(actions)))
		rows := make([][]string, 0, len(actions))
		for _, a := range actions {
			rows = append(rows, []string{a.TS, a.Type, a.Summary, a.Detail, a.Result})
		}
		doc.Table([]string{"whentime", "movedotype", "movedocontent", "target", "result"}, rows)
	}

	// ===== five. suggestionsummary =====
	doc.PageBreak()
	doc.Heading(1, "5. suggestionsummary")
	doc.Paragraph("针forthissecondarytestdiscoveryofsafefullissue，suggestionfrombybelowwayfacestrengthensystemsafefullprotection：")
	doc.Paragraph("1. andwhenfixedthisreportcolumnoutputofeachvulnerabilityitem，excellentfirstprocesshighdangerandstrictheavyetclevelissue；for涉anddefaultcredential、unauthorizedaccessofservice，immediatelyreceive紧accesscontrolandroundswitcheach otherclosecredential。")
	doc.Paragraph("2. deploy WAF/IDS etcprotectiondeviceandformanageafterplatform、运维interface（such as Actuator、Druid、Derby etc诊breakendpoint）real施access隔离，onlyallowreceive信netsegmentaccess。")
	doc.Paragraph("3. establishconfigurationbasethread：closenotuseuseof诊breakendpoint，removeorroundswitchdefaultcredential（such as serverIdentity etcframeworkdefaultidentityhead），prohibitusefrontendhardencodingportcause。")
	doc.Paragraph("4. improvelogauditandbackupstrategy，willclosekeylogoutsidesend至standalonelogservicedevice，防止singlepointbreak。")
	doc.Paragraph("注：Web vulnerabilitysessionrandomwhentimepushmoveandchange，baseatassessstrict谨ability考虑，thisreportonlypossesstwocountmonthofwhen效ability。")

	// ===== attachrecord：技术verifydetails（bodyonlyputconclusion，thishereputcompletecommandandoutput） =====
	doc.PageBreak()
	doc.Heading(1, "attachrecord. 技术verifydetails")
	doc.Paragraph("bybelowiseach风险itemofcompleteverifycommandandoriginaloutput，supply技术same事repeatappearandrepeatcore；managelayercanonlyclose注bodyeach风险itemofconclusionandsuggestion。")
	for i, f := range sorted {
		_, evClean, _ := finalizeFindingForReport(f.Packet, f.Evidence)
		if strings.TrimSpace(evClean) == "" {
			continue
		}
		title := f.Name
		if title == "" {
			title = f.VulnClass
		}
		doc.Heading(2, fmt.Sprintf("attach %d. %s", i+1, title))
		doc.CodeBlock(evClean)
	}

	return doc
}

// goalLines totasktargettextthisone by onerowrenderisstandalonesegmentfall：switchrowin Word herewill notbysinglecount <w:p>
// keep（oldversionwholesegmenthard塞guidecause 1)~6) stepfull糊becomeonesegment、character距bytwoendforcomplete撑open）。
// editnumberrow（1) 2)…/1. 2.…/-、•）add左缩enter，visionabovedivideitem。
func goalLines(doc *Docx, goal string) {
	for _, ln := range strings.Split(goal, "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		doc.GoalLine(ln)
	}
}

// findingShotCount systemcountcanembeddedofscreenshotevidencecount（fileexistinjustcalculate）。
func (s *Server) findingShotCount(f *db.DBFinding) int {
	n := 0
	if evs, err := s.ListFindingEvidence(f.ID); err == nil {
		for _, e := range evs {
			if e.Kind == "screenshot" && e.Path != "" {
				if _, serr := os.Stat(e.Path); serr == nil {
					n++
				}
			}
		}
	}
	return n
}

// firstURL getvulnerabilityfirstcounttrafficbind URL（summarytableshowuse）。
func firstURL(f *db.DBFinding) string {
	for _, b := range f.TrafficBindings {
		if b.Snapshot.URL != "" {
			return b.Snapshot.URL
		}
	}
	return "-"
}

// actionRow reporthereofattackmovedorow。
type actionRow struct {
	TS      string
	Type    string
	Summary string
	Detail  string
	Result  string
}

// actionLabelCN action type → intextlabel（andfrontend ACTION_LABELS onecause）。
var actionLabelCN = map[string]string{
	"webshell_gen":     "WebShell generate",
	"webshell_exec":    "WebShell execution",
	"webshell_privesc": "privilege escalationfaceanalysis",
	"webshell_plugin":  "WebShell plugin",
	"auto_escalate":    "automaticupgradelevel",
	"c2_exec":          "C2 point挥",
	"c2_beacon":        "C2 Beacon",
	"fingerprint":      "fingerprinting",
	"port_scan":        "portscan",
	"dir_scan":         "directoryscan",
}

// taskActionRows readthistaskexplorationimageofattackmovedonode（kind=action），bywhentimeupgradesequence。
// limit 80 item——webshell_exec secretcollecttask防tableframeout of control，exceedoutputsometruncateannotate。
func (s *Server) taskActionRows(t *Task) []actionRow {
	rows, err := s.m.PG().Query(
		`SELECT payload, created_at FROM exploration_nodes
		 WHERE exploration_id=$1 AND kind='action' ORDER BY id ASC LIMIT 80`, t.ExpID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []actionRow{}
	for rows.Next() {
		var payload []byte
		var ts time.Time
		if err := rows.Scan(&payload, &ts); err != nil {
			continue
		}
		var p struct {
			Action  string `json:"action"`
			Summary string `json:"summary"`
			Target  string `json:"target"`
			Result  string `json:"result"`
		}
		_ = json.Unmarshal(payload, &p)
		label := actionLabelCN[p.Action]
		if label == "" {
			label = p.Action
		}
		res := p.Result
		switch res {
		case "ok", "":
			res = "success"
		case "fail":
			res = "failed"
		case "pending":
			res = "enterrowin"
		}
		out = append(out, actionRow{
			TS: ts.Format("01-02 15:04:05"), Type: label,
			Summary: p.Summary, Detail: truncateStr(p.Target, 60), Result: res,
		})
	}
	return out
}

// buildNSVulnSection singlecountvulnerabilitysmall节：etclevel色title + fieldrow + POC codeframe + screenshot + suggestion。
func (s *Server) buildNSVulnSection(doc *Docx, idx int, f *db.DBFinding) {
	title := f.Name
	if title == "" {
		title = f.VulnClass
	}
	sev := sevLabelCN[f.Severity]
	if sev == "" {
		sev = f.Severity
	}
	doc.VulnHeading(idx, sev, title)

	// reviewinformation（CVSS）
	cvssLine := ""
	if upg, err := s.GetFindingUpgrade(f.ID); err == nil && upg != nil {
		if upg.Cvss > 0 {
			cvssLine = fmt.Sprintf("CVSS %.1f（%s）", upg.Cvss, upg.CvssVector)
		}
		if upg.Review != nil && upg.Review.Reason != "" {
			if cvssLine != "" {
				cvssLine += "。"
			}
			cvssLine += "reviewconclusion: " + upg.Review.Reason
		}
	}

	// reportperiodevidencewholeshape（evidence JSON solvepackage / packet splitdivideclear洗 / lacklosemergebecome）
	pktClean, evClean, pktSynth := finalizeFindingForReport(f.Packet, f.Evidence)

	// vulnerabilitydescription（2026-11-23 structuretransformheavyarrange：coreconclusion + needpoint + attack chain +
	// fixedsuggestion，audit细节smallcharacter——machinedeviceauditbodylongtextnotagainwholesegmentstraight灌）
	desc := strings.TrimSpace(f.Summary)
	if desc == "" {
		desc = evClean
	}
	writeSummaryDocx(doc, parseSummary(desc))
	if cvssLine != "" {
		doc.FieldLine("setlevelrelyaccording to：", cvssScorePart(cvssLine))
		for _, line := range bulletizeReason(cvssReasonPart(cvssLine)) {
			doc.Paragraph("· " + line)
		}
	}

	// each otherclose URL（trafficbindsnapshotgoheavy）
	urls := map[string]bool{}
	var urlList []string
	for _, b := range f.TrafficBindings {
		u := b.Snapshot.URL
		if u != "" && !urls[u] {
			urls[u] = true
			urlList = append(urlList, u)
		}
	}
	if len(urlList) > 0 { // notrafficbindofsource codeauditclassdiscoverynotoutputemptyfieldrow
		doc.FieldLine("each othercloseURL：", "")
		for _, u := range urlList {
			doc.Paragraph(u)
		}
	}

	// POC requestpackage：canstraight粘 Repeater/Burp/Yakit heavyputofcompleteoriginal HTTP request。
	// excellentfirst packet column（wholeshape：multiplerequestsplitdivide、剔除commentrow）；isemptywhenuse evidence in
	// curl commandmergebecomeofpackage（2026-11-20 realtest：约半count finding onlyhave evidence notwrite packet）。
	if pkt := strings.TrimSpace(pktClean); pkt != "" {
		doc.FieldLine("POCrequestpackage：", "bybelowiscandirectheavyputoforiginal HTTP request（wholesegmentcopyenter Yakit/Burp Repeater i.e.canrepeatappear；multiplerequestwhenbyeditnumbersmoothsequencesend）")
		doc.CodeBlock(pkt)
	} else if pkt := strings.TrimSpace(pktSynth); pkt != "" {
		doc.FieldLine("POCrequestpackage：", "bybelowrequestpackagebyverifycommandautomaticconvertswitch（candirectheavyput；multiplerequestwhenbyeditnumbersmoothsequencesend）")
		doc.CodeBlock(pkt)
	}

	// evidence呈appeardividetwolayer（2026-11-20 userfeedback：noscreenshotwhen塞 evidence fulltext，
	// leadlookto curl longtext很费劲）：
	// ① havetruescreenshot → embedimage（as is）；
	// ② noscreenshot → onlywriteonesentencepass俗conclusion + point totext末「技术verifyattachrecord」，
	//    complete curl/response细节挪toattachrecord，bodynotagainappearbigsegment技术textcharacter。
	if shotCount := s.findingShotCount(f); shotCount > 0 {
		doc.FieldLine("each otherclosescreenshot：", "")
	} else if strings.TrimSpace(f.Evidence) != "" {
		doc.FieldLine("verifyconclusion：", plainVerdict(f))
		doc.FieldLine("技术verifyattachrecord：", "seereport末tailattachrecord（containcompleteverifycommandandoriginaloutput，supply技术same事repeatappear）")
	}
	shotCount := 0
	if evs, err := s.ListFindingEvidence(f.ID); err == nil {
		for _, e := range evs {
			if e.Kind == "screenshot" && e.Path != "" {
				if _, serr := os.Stat(e.Path); serr != nil {
					continue
				}
				caption := firstNonEmpty(e.Note, "each otherclosescreenshot")
				doc.Image(e.Path, caption)
				shotCount++
			}
		}
	}

	// hardeningsuggestion
	doc.FieldLine("hardeningsuggestion：", remediationFor(f))
}

// remediationFor byvulnerabilitycategorytooutputhardeningsuggestion（classinsidepassusesuggestion + toolbodythreadsearch）。
func remediationFor(f *db.DBFinding) string {
	cls := f.VulnClass + " " + f.Name
	switch {
	case strings.Contains(cls, "unauthorized") || strings.Contains(cls, "authenticationbypass") || strings.Contains(cls, "serverIdentity"):
		return "iseach othercloseinterfaceenablestrongauthenticationandaccesscontrol；removeorroundswitchframeworkdefaultcredential（such as serverIdentity defaultidentityhead）；manageendpointonlyforreceive信netsegmentopen；foralready暴露ofcredentialimmediatelyroundswitch。"
	case strings.Contains(cls, "Actuator") || strings.Contains(cls, "heapdump") || strings.Contains(cls, "env"):
		return "closeor鉴权protect Actuator etc诊breakendpoint（only暴露 health andlimitintranet）；heapdump/env endpointprohibitforoutside；roundswitch heapdump incancanleakofdatabaseportcause、云 AK、JWT keyetcallcredential。"
	case strings.Contains(cls, "弱portcause") || strings.Contains(cls, "defaultportcause") || strings.Contains(cls, "defaultpassword"):
		return "immediatelymodifyeach othercloseaccountportcause；enableportcausecomplexdegreestrategyandloginfailed锁set；deleteorprohibitusedefaultaccount。"
	case strings.Contains(cls, "leak") || strings.Contains(cls, "key") || strings.Contains(cls, "AccessKey"):
		return "roundswitchleakofkeyandcredential；fromcodeandconfigurationinremovehardencodingcredential，changeusekeymanageservice；foralreadyleakcredentialdoaccessauditconfirmiselsebyabuse。"
	case strings.Contains(cls, "Derby") || strings.Contains(cls, "SQL"):
		return "for运维checkinquireinterfacereal施authenticationandwhitenamesinglelimit；prohibitarbitrary SQL execution；databaseandserviceprocesspermissionmostsmalltransform。"
	case strings.Contains(cls, "Druid"):
		return "is Druid monitoringplatformconfigurationstrongportcauseordirectprohibitusethatforoutside暴露；limitintranetaccess。"
	default:
		return "limiteach othercloseinterfaceofaccesspermission；forinputandoutputdostrictcheck；fixedafterenterrowretestconfirm。"
	}
}

// cleanCoverName 净transformsealfacesystemname：userbuildtaskusuallyuseportlanguage（"test xxx thiscountstationpoint"），
// sealfaceneedofissystemnameandnotisthissentenceword。strategy：mentiongetfirstcount URL → hostname；
// no URL when剥drop"test/thiscountstationpoint"etc壳word；剥completeisemptyexittransformisoriginaltext（againisemptybycallwayfallback）。
func cleanCoverName(desc string) string {
	desc = strings.TrimSpace(desc)
	if desc == "" {
		return ""
	}
	// 1) URL：mentiongethostname（first剥protocol，again截path/井number/emptywhite）
	if i := strings.Index(desc, "http"); i >= 0 {
		rest := desc[i:]
		rest = strings.TrimPrefix(strings.TrimPrefix(rest, "https://"), "http://")
		if j := strings.IndexAny(rest, "/#? \t"); j > 0 {
			rest = rest[:j]
		}
		rest = strings.TrimRight(rest, "/#?.")
		if rest != "" && strings.Contains(rest, ".") {
			return rest
		}
	}
	// 2) 剥portlanguage壳
	for _, shell := range []string{"thiscountstationpoint", "thiscountwebsite", "thiscountsystem", "thiscountstation", "stationpoint", "website",
		"testonebelow", "帮我test", "testonebelow", "test", "扫onebelow", "扫扫"} {
		desc = strings.ReplaceAll(desc, shell, "")
	}
	desc = strings.TrimSpace(desc)
	return desc
}

// cleanAssetDesc 净transformtaskdescriptionhereof"platforminsidedepartmentinjectionchunk"（attachitempath + worker useusepointintroduce）。
func cleanAssetDesc(desc string) string {
	if strings.Contains(desc, "uploadfile") || strings.Contains(desc, "/opt/mixcx/") {
		var kept []string
		for _, line := range strings.Split(desc, "\n") {
			t := strings.TrimSpace(line)
			if t == "" {
				continue
			}
			if strings.HasPrefix(t, "【uploadfile") || strings.HasPrefix(t, "worker canuse") ||
				strings.Contains(t, "/opt/mixcx/") || strings.HasPrefix(t, "- /opt") {
				continue
			}
			kept = append(kept, t)
		}
		if len(kept) > 0 {
			return strings.Join(kept, "；")
		}
	}
	return desc
}

// cvssScorePart get「CVSS 5.3（towardsvolume）」thisonesegment。
func cvssScorePart(s string) string {
	cut := len(s)
	for _, sep := range []string{"。reviewconclusion", "reviewconclusion", "。", "；"} {
		if i := strings.Index(s, sep); i > 0 && i < cut {
			cut = i
		}
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s[:cut]), "。"))
}

// cvssReasonPart getreviewconclusionbodysome。
func cvssReasonPart(s string) string {
	for _, sep := range []string{"reviewconclusion:", "reviewconclusion：", "reviewconclusion"} {
		if i := strings.Index(s, sep); i >= 0 {
			return strings.TrimSpace(s[i+len(sep):])
		}
	}
	return ""
}

// bulletizeReason toreviewmanagebysplitbecomedividepoint（圈code/serial number → sentencesub → longsentencetwosecondarycutdivide）。
func bulletizeReason(reason string) []string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil
	}
	segs := splitCircled(reason)
	if len(segs) < 2 {
		segs = splitSentences(reason)
	}
	var out []string
	for _, seg := range segs {
		seg = strings.TrimSpace(strings.Trim(seg, "。；;，,"))
		if seg == "" {
			continue
		}
		if len([]rune(seg)) > 70 {
			for _, sub := range splitSentences(seg) {
				sub = strings.TrimSpace(strings.Trim(sub, "。；;，,"))
				if sub != "" {
					out = append(out, sub)
				}
			}
			continue
		}
		out = append(out, seg)
	}
	return out
}
