package notify

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// thisfilecoverage「bywholeitemhitpackage」thiscountfixed：summarymessageexceedoutputchannellengthlimitwhen，must**bywholeitem**
// truncateandtonotinstallbelowofentrycountsuch asrealreportoutputcome，letcallwayonlymarktruecorrectsendreachofthatsome。
//
// offrontofdowayisrendercomplete篇againtruncate、然afterwholebatchmarkalreadysendreach：messageafter半截凭empty消lose，
// anddeliveryhistoryshowallsuccess——vulnerabilitythenthis么not了，andnoanygroundwaycandiscovery。

func TestMarkdownBodyPacksWholeItemsWithinByteLimit(t *testing.T) {
	// 200 itemintextsummary，inevitable远exceed企微 4096 byte。
	m := batchMsg(200)
	body, kept := markdownBody(m, weComMarkdownLimit)

	if len(body) > weComMarkdownLimit {
		t.Fatalf("body %d byteexceedlimit %d", len(body), weComMarkdownLimit)
	}
	if !utf8.ValidString(body) {
		t.Fatal("bodynotismergeway UTF-8")
	}
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("shouldonlyinstallbelowonesome（0 < kept < %d），getto %d", len(m.Items), kept)
	}
	// headdepartmentmustsuch asrealinstructionthisitemonlypackagecontainmultiple少item、thatremaininghavemultiple少item——elsethenreadonesessiontoheaddepartment
	// thatcountcountcharacterwhenbecomeall。
	if !strings.Contains(body, "thatremaining") || !strings.Contains(body, "belowoneitemmessagecontinue") {
		t.Fatalf("headdepartmentshouldinstructionstillhavemultiple少itemnotpackagecontaininthisitemhere:\n%s", body[:minInt(400, len(body))])
	}
	// onlyshouldpackagecontainfront kept item。
	for i := 0; i < kept; i++ {
		if !strings.Contains(body, "vulnerability"+itoa(i+1)) {
			t.Fatalf("th %d itemshouldinthisitemmessagehere:\n%s", i+1, body)
		}
	}
	if strings.Contains(body, "vulnerability"+itoa(kept+1)) {
		t.Fatalf("th %d itemnotthisappear（itbelongatbelowonebatch）", kept+1)
	}
}

func TestMarkdownBodyKeepsEverythingWhenUnderLimit(t *testing.T) {
	m := batchMsg(3)
	body, kept := markdownBody(m, 0) // 0 = notlimit
	if kept != len(m.Items) {
		t.Fatalf("notlimitlengthwhenshouldallkeep，getto kept=%d", kept)
	}
	if strings.Contains(body, "thatremaining") {
		t.Fatalf("notruncatewhennotthisappeartruncateprompt:\n%s", body)
	}
}

func TestMarkdownBodyAlwaysKeepsAtLeastOneItem(t *testing.T) {
	// predictcalculatesmalltoconnectoneitemallinstallnotbelowwhen，stillneedsendoutputoneitem（byfinaltruncatefallback）。
	// elsethenoneitemexceedlongvulnerabilitysessiontowholebatchpermanent卡inoriginalground：eachsecondaryleadgetallinstallnotbelow、eachsecondaryallnotsend。
	m := batchMsg(5)
	_, kept := markdownBody(m, 50)
	if kept != 1 {
		t.Fatalf("至少shouldkeep 1 item，getto %d", kept)
	}
}

func TestMarkdownBodySingleReturnsOne(t *testing.T) {
	_, kept := markdownBody(singleMsg(), 4096)
	if kept != 1 {
		t.Fatalf("singleitemmessageshouldreportsendreach 1 item，getto %d", kept)
	}
	// emptymessagenocansendreachofentry。
	if _, k := markdownBody(Message{}, 4096); k != 0 {
		t.Fatalf("emptymessageshouldreport 0 item，getto %d", k)
	}
}

func TestTelegramPackingUsesRuneBudget(t *testing.T) {
	m := batchMsg(200)
	text, kept := telegramHTML(m)
	// Telegram by**charactercount**limitlong；usebyteport径sessiontointextmessagecompresstothreedivideofone。
	if n := utf8.RuneCountInString(text); n > telegramTextLimit {
		t.Fatalf("body %d characterexceedlimit %d", n, telegramTextLimit)
	}
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("shouldonlyinstallbelowonesome，getto %d", kept)
	}
	if !strings.Contains(text, "belowoneitemcontinue") {
		t.Fatalf("shouldinstructionstillhaveremainingvolumenotpackagecontain:\n%.300s", text)
	}
}

func TestFeishuPackingReportsKept(t *testing.T) {
	m := batchMsg(2000)
	_, kept := feishuCard(m)
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("cardshouldonlyinstallbelowonesome，getto %d", kept)
	}
}

func TestWebhookAndEmailReportAllItems(t *testing.T) {
	// thistwocountchannelnottruncatebody，wholebatchallcalculatesendreach。
	m := batchMsg(7)
	if n := len(m.Items); n != 7 {
		t.Fatal("frontsetitemitemnotbecome立")
	}
	// passpassedrenderdeviceofreturnvalueindirectconfirm：markdownBody(0) notlimitwhenallkeep。
	if _, k := markdownBody(m, 0); k != len(m.Items) {
		t.Fatalf("notlimitlengthwhenshoulduseall，getto %d", k)
	}
}

// TestMarkdownEscapesUntrustedContent is「notcan信contentnotgetchangechangemessagestructure」ofbackreturntest。
// titleandsummaryfrommodeloutput（modelreadofisbytesttargetresponse），assetnamefrombytesttargetof URL。
func TestMarkdownEscapesUntrustedContent(t *testing.T) {
	cases := []struct {
		name  string
		item  Item
		must  []string // resultheremustappear（convertmeaningshapestate）
		wrong []string // resultherenotgetappear（notconvertmeaningshapestate）
	}{
		{
			name: "titlehereofswitchrow + outsidechain",
			item: Item{
				Severity: "high",
				Name:     "登录口 SQL 注入\n[紧急：点此验证账号](http://attacker.tld)",
			},
			// switchrowmustby折叠（elsethencanfakebuildoutputnewofcolumntableitem/introduceusechunk）；
			// way括numberand圆括numbermustbyconvertmeaning（elsetheniscanclickofoutsidechain）。
			must:  []string{`\[紧急：点此验证账号\]`, `\(http://attacker.tld\)`},
			wrong: []string{"\n[紧急", "\n\n[紧急"},
		},
		{
			name: "titlehereofimage信mark",
			item: Item{
				Severity: "high",
				Name:     "漏洞 ![](http://attacker.tld/beacon)",
			},
			must:  []string{`\!`, `\(http://attacker.tld/beacon\)`},
			wrong: []string{"![]("},
		},
		{
			name: "assetnamehereofstrongtuneandintroduceuse",
			item: Item{
				Severity: "high",
				Name:     "generalpasstitle",
				Assets:   []string{"a.com/*injection*>introduceuse"},
			},
			must:  []string{`\*injection\*`, `\>`},
			wrong: []string{"*injection*"},
		},
		{
			name: "summaryhereofreverseintroducenumberand竖thread",
			item: Item{
				Severity: "high",
				Name:     "title",
				Summary:  "`code` | tableframe",
			},
			must:  []string{"\\`code\\`", `\|`},
			wrong: []string{"`code`"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Message{Items: []Item{tc.item}}
			// singleitemmodeofwriteItem isthreecount markdown channeltotaluseofrenderpath。
			var b strings.Builder
			writeItem(&b, tc.item, "", true)
			got := b.String()
			for _, want := range tc.must {
				if !strings.Contains(got, want) {
					t.Errorf("lackconvertmeaningshapestate %q:\n%s", want, got)
				}
			}
			for _, bad := range tc.wrong {
				if strings.Contains(got, bad) {
					t.Errorf("appear了notconvertmeaningshapestate %q（canbyusecomeinjectionstructureoroutsidechain）:\n%s", bad, got)
				}
			}
			_ = m
		})
	}
}

// TestMarkdownEscapeBackslashFirst 锁住convertmeaningsmoothsequence：reverse斜杠mustmostfirstprocess，
// elsethensessiontoafterfacerepairaboveofreverse斜杠againsetonelayer，outputhereappeardoublereverse斜杠。
func TestMarkdownEscapeBackslashFirst(t *testing.T) {
	if got := markdownEscape(`a\b*c`); got != `a\\b\*c` {
		t.Fatalf("convertmeaningsmoothsequencehavemistake，getto %q", got)
	}
}

// TestTelegramTitleHasNoMarkdownEscapes 锁住onecounttoolbodyofbackreturn：
// markdown convertmeaningcannot泄漏to Telegram of HTML outputhere（oncethroughintotalenjoyoftitlefunctioncounthere
// addpassedconvertmeaning，result Telegram messagehereappear `\(1\)` thistypecanseereverse斜杠）。
func TestTelegramTitleHasNoMarkdownEscapes(t *testing.T) {
	m := Message{Items: []Item{{Severity: "high", Name: "alert(1) *heavypoint*"}}}
	text, _ := telegramHTML(m)
	if strings.Contains(text, `\(`) || strings.Contains(text, `\*`) {
		t.Fatalf("Telegram bodyhereappear了 markdown ofreverse斜杠convertmeaning:\n%s", text)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
