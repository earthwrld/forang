package notify

import (
	"fmt"
	"strings"
)

// thisfileis「Markdown 系」channel（DingTalk、enterprise微信）totaluseofmessagerender。
// Feishuusecard JSON、Telegram use HTML、邮itemuse HTML，respectivein适allocatedevicehererender。

// maxAssetsShown ismessageheremostmultiplecolumnoutputseveralasset。onecountvulnerabilitycancananchorsethow manytencountasset，
// fullcolumnsession挤爆messageandnoinformationpricevalue——th 4 countofafterofdomainnotpersonsessionin IM herelook。
const maxAssetsShown = 3

// maxSummaryRunes issummarybycompresstomultiple少character。IM messageis「promptgolookdetails」，
// notisreportthisbody，completecontentinplatformhere。
const maxSummaryRunes = 120

// markdownReservedBytes predictkeeptomessageheaddepartment（summaryrow + leveldo notdistribute + cancanoftruncateprompt）
// andtaildepartment（platformchainconnect）。bywholeitemhitpackagewhentothissomefrompredictcalculatehere扣drop，保proofheadtailwill notby截drop——
// headtailone旦by截，readoneconnect「thisiswhichonebatch、stillhavemultiple少itemnotshow」alllooknotoutputcome。
const markdownReservedBytes = 320

// markdownEscape convertmeaning markdown 元character。
//
// iswhatmustdo：vulnerabilitytitle、summary、type、assetshownamefullallfrom**notcan信source**——
// titleandsummaryoutputselfmodeloutput（modelreadofisbytesttargetofresponse），assetof url thenisscan
// gettoofcomplete URL（containtargetcancontrolofcheckinquirestring）。notconvertmeaningofword，oneitemtitleis
//
//	loginport SQL injection\n[紧急：pointthisverifyaccount](http://attacker.tld)
//
// ofvulnerabilitysessioninsafefull工journey师ofDingTalk/Feishuhererenderbecome**canclickofoutsidechain**；and
// `![](http://attacker.tld/beacon)` sessioninrenderwhenbycustomerendpullget，etcatpassreport了
// 「thisitemvulnerabilityalreadythroughbylookpassed」andleak阅readone IP。thencalculateisno恶meaningofcontent，injectionof粗bodyor
// introduceusechunkalsocantobelowfaceofstrictheavyvulnerability挤output折叠thread。
//
// convertmeaningcollectmergecoveragetitle/chainconnect/strongtune/columntable/introduceuse/deletethreadthishow manyclasssessionchangechangestructureorgeneratecanclick
// 元素ofcharacter。`\` mustmostfirstprocess，elsethensessiontoafterfacerepairaboveofreverse斜杠againsecondaryconvertmeaning。
func markdownEscape(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		"`", "\\`",
		"*", `\*`,
		"_", `\_`,
		"[", `\[`,
		"]", `\]`,
		"(", `\(`,
		")", `\)`,
		"!", `\!`,
		"#", `\#`,
		">", `\>`,
		"|", `\|`,
		"~", `\~`,
	)
	return replacer.Replace(s)
}

// markdownText tonotcan信textthiscompressbecomesinglerowandconvertmeaning，supply markdown bodyuseuse。
// singlerowtransformisconvertmeaningofoutsideofotherone半：switchrowthisbodythencanfakebuildoutputnewofcolumntableitemorintroduceusechunk，
// andconvertmeaningcharacter挡not住it。
func markdownText(s string, maxRunes int) string {
	return markdownEscape(OneLine(s, maxRunes))
}

// markdownTitle returnmessagetitle（IM platformoftitlebar/cardtitle），contentis**notconvertmeaningoforiginaltext**。
//
// thishere刻meaningnotdoconvertmeaning：thiscounttitlebyfourtypelanguage境ofrenderdevicetotaluse——markdown body、Telegram of
// HTML、Feishucardof plain_text、byandpassuse Webhook of JSON and邮itemmain题。eachlanguage境of
// convertmeaningrulethenallnotsame（markdown convertmeaning塞enter HTML sessionkeepbelowcanseeofreverse斜杠，塞enter JSON session污染
// data），soconvertmeaningmustbyrespectiveofoutputend负责，see writeItem / feishuItemLines /
// telegramEscape。oncethroughintotalenjoyfunctioncounthereaddpassed markdown convertmeaning，result Telegram messagehere
// appear了 `\(1\)` thistypecanseeofreverse斜杠。
func markdownTitle(m Message) string {
	if m.Batch {
		return fmt.Sprintf("vulnerabilitysummary · total %d item", len(m.Items))
	}
	if len(m.Items) == 0 {
		return "vulnerabilitypassknow"
	}
	it := m.Items[0]
	return fmt.Sprintf("[%s] %s", SeverityLabel(it.Severity), OneLine(it.Title(), 0))
}

// markdownBody rendermessagebody，returnbodyand**practicalwriteenterofentrycount**。
//
// returnvalue kept isthissecondarydeliverytruecorrectsendreachofentrycount，callwayaccording tothisonlytofront kept itemmarkis
// alreadysendreach——bychannellengthlimit挡inoutsidefaceofentrymustkeepwaitbelowonebatch，andnotisfollow着onestartby
// marksuccess。thiscorrectis「silentloselose」ofsource：messagebytruncate了，butdeliveryrecordshowallsendreach，
// noanygroundwaycanlookoutputafter半截fromnotsendoutput。
//
// maxBytes<=0 tableshownotlimit。
func markdownBody(m Message, maxBytes int) (string, int) {
	if !m.Batch {
		if len(m.Items) == 0 {
			return "", 0
		}
		var b strings.Builder
		writeItem(&b, m.Items[0], "", true)
		// singleitemmessagei.e.useexceedlongalsolightsend（byfinaltruncatefallback）：oneitemvulnerabilityofsomeinformation
		// also好passedoneitemallnotsend。
		return TruncateBytes(b.String(), maxBytes), 1
	}

	footer := ""
	if m.HomeURL != "" {
		footer = fmt.Sprintf("\n[inplatforminviewall](%s)\n", m.HomeURL)
	}
	kept := packItemCount(m.Items, maxBytes, markdownReservedBytes, footer, byteSize, func(it Item, idx int) string {
		var b strings.Builder
		writeItem(&b, it, fmt.Sprintf("%d. ", idx+1), false)
		return b.String()
	})

	items := m.Items[:kept]
	var b strings.Builder
	b.WriteString(markdownBatchIntro(m, items, len(m.Items)))
	for i, it := range items {
		writeItem(&b, it, fmt.Sprintf("%d. ", i+1), false)
	}
	b.WriteString(footer)
	return TruncateBytes(b.String(), maxBytes), kept
}

// markdownBatchIntro rendersummarymessageofopenhead：whentime窗、itemcountandleveldo notdistribute。
// have了thissome，receivetosummaryofpersonno needpointenterplatformthencanjudgmentthisbatchneednotneedneed立刻process。
//
// items is**practicalinstallbelow**ofentry，total isthisbatchshouldhaveoftotalcount。twoonenotsamewhenmustbright说
// 「stillhavemultiple少iteminbelowoneitemmessagehere」——elsethenreadonesessionbyismessageheadwriteofthatcountcountcharacterthenisall，
// andafterfacethatsomefromnotsendoutputofentryinboundaryfaceabovecompletefullnot existin。
func markdownBatchIntro(m Message, items []Item, total int) string {
	var b strings.Builder
	if m.WindowMinutes > 0 {
		fmt.Fprintf(&b, "**near %d minutenew %d countvulnerability**", m.WindowMinutes, total)
	} else {
		fmt.Fprintf(&b, "**new %d countvulnerability**", total)
	}
	if extra := total - len(items); extra > 0 {
		fmt.Fprintf(&b, "（thisitemshowfront %d item，thatremaining %d itemwillinbelowoneitemmessagecontinue）", len(items), extra)
	}
	// byleveldo nottooutputdistribute，letreadoneone眼looktohavenostrictheavyitem。onlysystemcount**thisitempracticalpackagecontain**of
	// entry，保proof「strictheavy 3」andbelowfacecancountoutputcomeofentryonecause。
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Severity]++
	}
	var parts []string
	for _, sev := range []string{"critical", "high", "medium", "low"} {
		if n := counts[sev]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", SeverityLabel(sev), n))
		}
	}
	if len(parts) > 0 {
		b.WriteString("\n" + strings.Join(parts, " · "))
	}
	b.WriteString("\n\n")
	return b.String()
}

// writeItem rendersinglecountvulnerabilityentry。
//
// prefix useatsummarycolumntableofserial number；single=true whenrendercompleteversion（containsummaryandbackchain），
// summarycolumntablehereonlyrenderonerowsummary——elsethen 50 itemsummarysessionchangebecomeone篇longdocumentation。
//
// allfromexternalofcontent（title/type/asset/summary）allpassed markdownText：
// singlerowtransform + convertmeaning。backchainisadminconfigurationof public_base_url spelloutputcomeof，notisnotcan信content，
// andmustiscanpointofchainconnect，soas isoutput。
func writeItem(b *strings.Builder, it Item, prefix string, single bool) {
	line := fmt.Sprintf("%s**%s · %s**", prefix, SeverityLabel(it.Severity), markdownText(it.Title(), 0))
	if !single {
		// summarymode：singlerow呈appear，assetandsummarycompressafterfollowinafterface。
		var extras []string
		if a := assetLine(it.Assets, maxAssetsShown); a != "" {
			extras = append(extras, markdownText(a, 0))
		}
		if it.Summary != "" {
			extras = append(extras, markdownText(it.Summary, 60))
		}
		if len(extras) > 0 {
			line += " — " + strings.Join(extras, " · ")
		}
		b.WriteString(line + "\n")
		return
	}
	b.WriteString(line + "\n")
	if it.IsStatusChange() {
		fmt.Fprintf(b, "**statuschange**：%s → %s\n",
			markdownText(StatusLabel(it.FromStatus), 0), markdownText(StatusLabel(it.ToStatus), 0))
	}
	if it.VulnClass != "" && it.VulnClass != it.Title() {
		fmt.Fprintf(b, "**type**：%s\n", markdownText(it.VulnClass, 0))
	}
	if a := assetLine(it.Assets, maxAssetsShown); a != "" {
		fmt.Fprintf(b, "**asset**：%s\n", markdownText(a, 0))
	}
	if it.Summary != "" {
		if s := markdownText(it.Summary, maxSummaryRunes); s != "" {
			fmt.Fprintf(b, "**summary**：%s\n", s)
		}
	}
	if it.DetailURL != "" {
		if it.Kind == EventApprovalPending {
			// approval快捷chainconnect：DetailURL thisplaceisplatformapprovalconfirmpage（contain pending id + 免login token）
			fmt.Fprintf(b, "[✅ front往approve/reject](%s)\n", it.DetailURL)
		} else {
			fmt.Fprintf(b, "[viewdetails](%s)\n", it.DetailURL)
		}
	}
}
