package notify

import (
	"net/url"
	"testing"
	"time"
)

// signaturebenchmarkvalueby OpenSSL standalonecalculateoutput，notisusethispackageselfselfofimplementgenerateof——
// elsethenonlycanproof「codenotchange」，proofcannot「algorithmfor」。
//
//	TS=1700000000000, SECRET=SECtest123
//	DingTalk: printf '%s\n%s' "$TS" "$SECRET" | openssl dgst -sha256 -hmac "$SECRET" -binary | openssl base64 -A
//	      -> w3RMHXzixTMdzr8OHJUmVLS4IoPJVdu+Ut1LE48MePE=
//	Feishu: printf '' | openssl dgst -sha256 -hmac "$(printf '%s\n%s' "$TS" "$SECRET")" -binary | openssl base64 -A
//	      -> Hd4xFWQU6R6ad4nzy4ETIznzlqebqH7xcTFVmONTudo=
const (
	signTestTSMillis = int64(1700000000000)
	signTestSecret   = "SECtest123"
	dingTalkExpected = "w3RMHXzixTMdzr8OHJUmVLS4IoPJVdu+Ut1LE48MePE="
	feishuExpected   = "Hd4xFWQU6R6ad4nzy4ETIznzlqebqH7xcTFVmONTudo="
)

func TestDingTalkSignMatchesReference(t *testing.T) {
	got, err := dingTalkSignedURL("https://oapi.dingtalk.com/robot/send?access_token=tok", signTestSecret, time.UnixMilli(signTestTSMillis))
	if err != nil {
		t.Fatalf("signaturefailed: %v", err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("produceoutputaddressnotcanparse: %v", err)
	}
	q := u.Query()
	if q.Get("sign") != dingTalkExpected {
		t.Errorf("signaturenot符\nexpect %s\ngetto %s", dingTalkExpected, q.Get("sign"))
	}
	if q.Get("timestamp") != "1700000000000" {
		t.Errorf("whentime戳shouldis毫secondandas iscarryabove，getto %q", q.Get("timestamp"))
	}
	// originalhave query parameter（access_token）cannotbysignaturecoveragedrop。
	if q.Get("access_token") != "tok" {
		t.Errorf("originalhave query parameterloselose，getto %q", q.Get("access_token"))
	}
}

func TestFeishuSignMatchesReference(t *testing.T) {
	got := feishuSign("1700000000000", signTestSecret)
	if got != feishuExpected {
		t.Errorf("signaturenot符\nexpect %s\ngetto %s", feishuExpected, got)
	}
}

// TestSignAlgorithmsDiffer 锁住two家ofalgorithm差异。it们刚好互isforwayofparametersmoothsequence
// （DingTalk key=secret，Feishu key=wait签string），lightotherone家抄inevitablecheckfailed，
// thisitemuseexampleensurefutureheavyconstructwill nottotwoonemergeandbecomesameonecountfunctioncount。
func TestSignAlgorithmsDiffer(t *testing.T) {
	ts := "1700000000000"
	dingURL, err := dingTalkSignedURL("https://example.com/hook", signTestSecret, time.UnixMilli(signTestTSMillis))
	if err != nil {
		t.Fatal(err)
	}
	dq, _ := url.Parse(dingURL)
	if dq.Query().Get("sign") == feishuSign(ts, signTestSecret) {
		t.Fatal("DingTalkandFeishusignatureeach othersame，instructionthatinone家ofalgorithmimplementwrong了")
	}
}

func TestDingTalkNoSecretLeavesURLUntouched(t *testing.T) {
	// notopenstartadd签ofmachinedeviceperson：notget凭emptyappend timestamp/sign parameter。
	const hook = "https://oapi.dingtalk.com/robot/send?access_token=tok"
	got, err := dingTalkSignedURL(hook, "", time.UnixMilli(signTestTSMillis))
	if err != nil {
		t.Fatal(err)
	}
	if got != hook {
		t.Fatalf("notconfiguration secret whenaddressnotshouldchangemove，getto %q", got)
	}
}

func TestValidateHTTPURL(t *testing.T) {
	ok := []string{"https://example.com/hook", "http://10.0.0.1:8080/x?y=1"}
	for _, s := range ok {
		if err := validateHTTPURL(s); err != nil {
			t.Errorf("%q shouldbyconnectreceive: %v", s, err)
		}
	}
	// file:// ofclassnotshouldputrow——http.Client forit们ofprocessexceedoutputpredictperiodscope。
	bad := []string{"", "file:///etc/passwd", "ftp://example.com", "https://", "gopher://x"}
	for _, s := range bad {
		if err := validateHTTPURL(s); err == nil {
			t.Errorf("%q shouldbyreject", s)
		}
	}
}
