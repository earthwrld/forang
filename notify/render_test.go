package notify

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateBytesKeepsValidUTF8(t *testing.T) {
	// thisisthispackagemostneed紧ofoneitemnotvariable。企微by**byte**limitlong，intext 3 byte/character，
	// anybybytehardcutofimplementallsessionto汉charactercutbecome半count，produceoutputnonway UTF-8 andbyplatform拒receive。
	// uselength互质ofmultipletypein英混arrangeinputgo撞eachonecountcancanofcutpoint。
	inputs := []string{
		"intexttestcontent",
		"混merge mixed content content",
		"ainbtextctestd试e",
		"🔴🟠🟡🔵", // 4 byte emoji，cutwrongmorebrightshow
		strings.Repeat("vulnerability", 100),
	}
	for _, in := range inputs {
		for max := 1; max <= len(in)+2; max++ {
			got := TruncateBytes(in, max)
			if !utf8.ValidString(got) {
				t.Fatalf("input %q max=%d: produceoutputnonway UTF-8 %q", in, max, got)
			}
			if len(got) > max {
				t.Fatalf("input %q max=%d: result %d byteexceedoutputlimit", in, max, len(got))
			}
			// notbytruncatewhennotgetchangemovecontent。
			if len(in) <= max && got != in {
				t.Fatalf("input %q max=%d: notexceedlimityetchangemove了content -> %q", in, max, got)
			}
		}
	}
}

func TestTruncateBytesZeroMeansUnlimited(t *testing.T) {
	long := strings.Repeat("x", 10000)
	if got := TruncateBytes(long, 0); got != long {
		t.Fatal("max=0 shouldtableshownotlimit")
	}
	if got := TruncateBytes(long, -5); got != long {
		t.Fatal("max<0 shouldtableshownotlimit")
	}
}

func TestTruncateBytesEllipsisBudget(t *testing.T) {
	// max smallatomitnumberthisbodywhen，cannotbecauseisappendomitnumberandreversepassedcomeexceedlimit。
	got := TruncateBytes("abcdefgh", 1)
	if len(got) > 1 {
		t.Fatalf("max=1 whenresult %q length %d exceedlimit", got, len(got))
	}
	// correctusually情况shouldcarryomitnumber。
	if got := TruncateBytes("abcdefgh", 5); !strings.HasSuffix(got, ellipsis) {
		t.Fatalf("expectcarryomitnumber，getto %q", got)
	}
}

func TestTruncateRunesCountsCharactersNotBytes(t *testing.T) {
	// and TruncateBytes ofport径差异mustkeep：Telegram bycharacterlimitlong，
	// usebyteport径sessiontointextmessagecuttoonly剩threedivideofone。
	s := "onetwothreefourfivesixseveneightnineten"
	got := TruncateRunes(s, 5)
	if n := utf8.RuneCountInString(got); n != 5 {
		t.Fatalf("expect 5 countcharacter，getto %d count (%q)", n, got)
	}
	// samesampleofcharacterstringbybyteport径shouldbrightshowmore短。
	if utf8.RuneCountInString(TruncateBytes(s, 5)) >= 5 {
		t.Fatal("byteport径notshouldproduceoutputandcharacterport径each othersameofcharactercount")
	}
}

func TestOneLineCollapsesWhitespace(t *testing.T) {
	got := OneLine("firstrow\n\nsecondrow\tcarrymaketable   multipleemptyframe", 0)
	if strings.ContainsAny(got, "\n\t") {
		t.Fatalf("should折叠allemptywhite，getto %q", got)
	}
	if strings.Contains(got, "  ") {
		t.Fatalf("notshouldkeepcontinuousemptyframe，getto %q", got)
	}
	// truncateafterstill须canreadandmergeway。
	got = OneLine("onetwothreefourfivesixseveneightnineten", 4)
	if n := utf8.RuneCountInString(got); n != 4 {
		t.Fatalf("expect 4 character，getto %d (%q)", n, got)
	}
}

func TestTruncateHTMLNeverCutsTagInHalf(t *testing.T) {
	// directtruncate HTML sessioncutoutput `<a href="htt` thistype残片，platformsession拒receivewholeitemmessage。
	s := `<b>标题</b>正文正文正文<a href="https://example.com/very/long/path">viewdetails</a>`
	for max := 1; max <= utf8.RuneCountInString(s)+2; max++ {
		got := TruncateHTML(s, max)
		if n := utf8.RuneCountInString(got); max > 0 && n > max {
			t.Fatalf("max=%d: result %d characterexceedlimit", max, n)
		}
		// taildepartmentcannothavenot闭mergeof `<`（i.e.mostafteronesegmenthereappear `<` yetno `>`）。
		if lt := strings.LastIndex(got, "<"); lt >= 0 && !strings.Contains(got[lt:], ">") {
			t.Fatalf("max=%d: taildepartmentlabelbycutbreak -> %q", max, got)
		}
	}
}

func TestAssetLineOmitsExcess(t *testing.T) {
	if got := assetLine(nil, 3); got != "" {
		t.Fatalf("noassetshouldreturnemptystring，getto %q", got)
	}
	if got := assetLine([]string{"a", "b"}, 3); got != "a、b" {
		t.Fatalf("notexceedlimitshouldfullcolumn，getto %q", got)
	}
	// exceedoutputlimitwhenmustannotatetotalcount，elsethenreadoneunknownwaystillhavemultiple少assetnotcolumnoutputcome。
	got := assetLine([]string{"a", "b", "c", "d", "e"}, 2)
	if !strings.Contains(got, "etc 5 count") {
		t.Fatalf("shouldannotatetotalcount 5，getto %q", got)
	}
}

func TestSeverityAndStatusLabels(t *testing.T) {
	if AtLeast("", "low") {
		t.Fatal("emptyleveldo notsequencecountis 0，shouldbyanythreshold挡住")
	}
	if !AtLeast("critical", "") {
		t.Fatal("emptythresholdshouldputrow")
	}
	if got := StatusLabel("fixed"); got != "alreadyfixed" {
		t.Fatalf("unknownstatus映射，getto %q", got)
	}
	// unknownstatusas isbackshow，not臆buildlabel。
	if got := StatusLabel("weird_status"); got != "weird_status" {
		t.Fatalf("unknownstatusshouldas isbackshow，getto %q", got)
	}
}

// TestTruncateHTMLNeverCutsEntity coverageauditpointoutputofoneplace遗漏：truncatenotonlyneedavoidopen
// 半截label，stillneedavoidopenbycutbreakof HTML realbody。
//
// `&amp;` bycutbecome `&amp` ofafter，onecountonlyrecognizerealbodyofparsedevicecancan拒receive**wholeitem**message——
// andexceedlongsummarymessagethiscomethenusuallysee，generationprice太big。
func TestTruncateHTMLNeverCutsEntity(t *testing.T) {
	s := "aaaa&amp;bbbb&lt;cccc&quot;dddd"
	for max := 1; max <= utf8.RuneCountInString(s)+2; max++ {
		got := TruncateHTML(s, max)
		// taildepartmentnotgetappear「have & butnoforshould ;」ofrealbody残片。
		if amp := strings.LastIndex(got, "&"); amp >= 0 && !strings.Contains(got[amp:], ";") {
			t.Fatalf("max=%d: taildepartmentkeepbelowrealbody残片 %q", max, got[amp:])
		}
		if strings.Contains(got, "&amp\x00") {
			t.Fatalf("max=%d: appear畸shaperealbody", max)
		}
	}
}
