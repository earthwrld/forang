package agent

import (
	"strings"
	"testing"
)

// poc_packet_test.go — POC requestpackagereturnonetransform/checkbackreturn：modelusuallyseeof坏inputshapestate
// （curl / naked URL / lackversion / lackemptyrow / descriptiontextcharacter）allmustby救backorclarifyreject。

func TestNormalizeCurlToRaw(t *testing.T) {
	got := NormalizePocPacket(`curl -X POST 'http://127.0.0.1:18992/api/login' -H 'Content-Type: application/json' -d '{"user":"admin","pass":"123"}'`)
	want := "POST /api/login HTTP/1.1\nHost: 127.0.0.1:18992\nContent-Type: application/json\n\n{\"user\":\"admin\",\"pass\":\"123\"}\n"
	if got != want {
		t.Fatalf("curl convertswitchfailed:\n got: %q\nwant: %q", got, want)
	}
}

func TestNormalizeBareURL(t *testing.T) {
	got := NormalizePocPacket("http://target.com/a/b?x=1")
	want := "GET /a/b?x=1 HTTP/1.1\nHost: target.com\n"
	if got != want {
		t.Fatalf("naked URL convertswitchfailed:\n got: %q\nwant: %q", got, want)
	}
}

func TestNormalizeMissingBlankLine(t *testing.T) {
	got := NormalizePocPacket("POST /x HTTP/1.1\nHost: a.com\nContent-Type: application/x-www-form-urlencoded\nuser=admin&pass=1")
	if validatePocPacket(got) != "" || got == "" {
		t.Fatalf("lackemptyrowshouldbyautomaticrepaircompleteandcheckpasspassed: %q", got)
	}
	// headbodybetweenmusthaveemptyrow（Repeater straight粘require）
	if !containsBlankLine(got) {
		t.Fatalf("returnonetransformafterheadbodytimestillnoemptyrow: %q", got)
	}
}

func TestValidateRejectsProse(t *testing.T) {
	if msg := validatePocPacket("thisinterfaceexistin SQL injection，parameter orderId notpassedfilter"); msg == "" {
		t.Fatal("descriptiontextcharactermustbyreject（returnformatinstruction）")
	}
	if msg := validatePocPacket(""); msg != "" {
		t.Fatal("empty packet（non HTTP vulnerabilityomit）mustputrow")
	}
}

func TestValidateGoodPacketPasses(t *testing.T) {
	pkt := "GET /api/order/detail?orderId=1%27 HTTP/1.1\nHost: 127.0.0.1:18992\n"
	if msg := validatePocPacket(pkt); msg != "" {
		t.Fatalf("standard GET packageshouldpasspassed: %s", msg)
	}
	pkt2 := "POST /api/order/cancel HTTP/1.1\nHost: 127.0.0.1:18992\nContent-Type: application/x-www-form-urlencoded\nContent-Length: 9\n\norderId=1"
	if msg := validatePocPacket(pkt2); msg != "" {
		t.Fatalf("standard POST packageshouldpasspassed: %s", msg)
	}
}

func containsBlankLine(s string) bool {
	lines := pocSplitLines(s)
	for i := 1; i < len(lines); i++ { // skippassedrequestrow
		if lines[i] == "" {
			return true
		}
	}
	return false
}

func pocSplitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

func TestExtractFromEvidence(t *testing.T) {
	ev := "verifycommand（Repeater originalreporttextheavyput）：\n```\nGET /?cmd=id HTTP/1.1\nHost: 127.0.0.1:18992\nUser-Agent: curl/8.5.0\n\n```\nbackshow uid=0(root)。"
	got := ExtractPacketFromEvidence(ev)
	if got == "" || !strings.Contains(got, "GET /?cmd=id HTTP/1.1") || !strings.Contains(got, "Host: 127.0.0.1:18992") {
		t.Fatalf("evidence mentiongetfailed: %q", got)
	}
	// nopackagetextthisshouldreturnempty
	if ExtractPacketFromEvidence("interfaceexistininjection，suggestionfixed") != "" {
		t.Fatal("nooriginalpackageof evidence notshouldmentiongetoutputcontent")
	}
}
