package notify

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// thisfileisnotvariabletest：**any**fromchannelimplementhere冒outputcomeoferrortextthisallnotget携carrycredential。
//
// iswhatsinglealonepullonecountfile：mostbeginningofchanneluseexampleonlycoverage了successpathandplatformbusinesserror，
// completefullnotlooktransmitlayerfailed。and恰恰istransmitlayererror（connectionby拒/DNS failed/timeout）mostdanger——
// http.Client.Do returnof *url.Error sessionto**complete URL** hitentererrortextthis，andthisfeature
// thishow many家ofcredentialthenin URL here。credentialsmooth着thisitemstringflowto了fourcountoutputport：
//
//	notification_deliveries.last_error  → brighttextfalllibrary
//	GET /api/notify/deliveries response     → bypasschannelconfigurationofcovercode，backshowtobrowsedevice
//	serviceendlog                          → usuallybyoutsidesendkeepexist
//	testsendinterfaceof 502 response             → direct弹infrontend
//
// sothisherenotonlytestonecountfunctioncount，andisone by onecountchanneltruesendonesecondaryinevitablefailedofrequest，asserterrortextthis
// herefindnottothatcountcredential。

// credentialCases coverageall「credentialin URL here」ofchannelshapestate：
// DingTalk/企微in query，Feishuinpath末segment，Telegram inpathinsegment。
var credentialCases = []struct {
	name   string
	ch     Channel
	cfg    map[string]any
	secret string
}{
	{
		name:   "DingTalk access_token in query",
		ch:     dingTalkChannel{},
		cfg:    map[string]any{"webhook": "http://127.0.0.1:1/robot/send?access_token=" + leakProbeToken},
		secret: leakProbeToken,
	},
	{
		name:   "enterprise微信 key in query",
		ch:     weComChannel{},
		cfg:    map[string]any{"webhook": "http://127.0.0.1:1/cgi-bin/webhook/send?key=" + leakProbeToken},
		secret: leakProbeToken,
	},
	{
		name:   "Feishu hook id inpath末segment",
		ch:     feishuChannel{},
		cfg:    map[string]any{"webhook": "http://127.0.0.1:1/open-apis/bot/v2/hook/" + leakProbeToken},
		secret: leakProbeToken,
	},
	{
		name:   "Telegram bot token inpathinsegment",
		ch:     telegramChannel{},
		cfg:    map[string]any{"bot_token": leakProbeToken, "chat_id": "1", "base_url": "http://127.0.0.1:1"},
		secret: leakProbeToken,
	},
	{
		name:   "DingTalkadd签key",
		ch:     dingTalkChannel{},
		cfg:    map[string]any{"webhook": "http://127.0.0.1:1/robot/send", "secret": leakProbeToken},
		secret: leakProbeToken,
	},
}

// leakProbeToken isonecountabsolutelynotcancanisrealcredentialofsentinelvalue，useatinerrortextthishere搜it。
const leakProbeToken = "LEAKPROBE0123456789abcdef"

// TestChannelErrorsNeverLeakCredentials iscorenotvariable。
func TestChannelErrorsNeverLeakCredentials(t *testing.T) {
	for _, tc := range credentialCases {
		t.Run(tc.name, func(t *testing.T) {
			// inevitablefailedofforend：127.0.0.1:1 noperson监听，goofisconnectionby拒thisitempath。
			_, err := tc.ch.Send(context.Background(), tc.cfg, Message{
				Items: []Item{{FindingID: 1, Severity: "high", Name: "leakprobe"}},
			})
			if err == nil {
				t.Fatal("fornotcanreachaddressshoulderror")
			}
			assertNoSecret(t, err.Error(), tc.secret)
		})
	}
}

// TestChannelErrorsNeverLeakCredentialsInPermanentPath coveragepermanentfaileddivide支：
// URL checkfailed、platformbusinesserroretcalsosessiontoerrortextthisoutsidepass，samesamplecannotcarrycredential。
func TestChannelErrorsNeverLeakCredentialsInPermanentPath(t *testing.T) {
	cases := []struct {
		name string
		ch   Channel
		cfg  map[string]any
	}{
		// addressherecarrycredentialbutformatnonway → trigger validateHTTPURL / url.Parse divide支。
		{"钉钉地址非法", dingTalkChannel{}, map[string]any{"webhook": "file:///" + leakProbeToken}},
		{"企微地址非法", weComChannel{}, map[string]any{"webhook": "gopher://" + leakProbeToken}},
		{"飞书地址非法", feishuChannel{}, map[string]any{"webhook": "ftp://" + leakProbeToken + "/hook"}},
		{"Telegram API 地址非法", telegramChannel{}, map[string]any{"bot_token": "tok", "chat_id": "1", "base_url": "file://" + leakProbeToken}},
		{"passuse Webhook addressnonway", webhookChannel{}, map[string]any{"url": "javascript:" + leakProbeToken}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.ch.Send(context.Background(), tc.cfg, Message{Items: []Item{{Severity: "high"}}})
			if err == nil {
				t.Fatal("nonwayconfigurationshoulderror")
			}
			assertNoSecret(t, err.Error(), leakProbeToken)
		})
	}
}

func assertNoSecret(t *testing.T, text, secret string) {
	t.Helper()
	if strings.Contains(text, secret) {
		t.Fatalf("errortextthisleak了credential %q:\n    %s", secret, text)
	}
}

func TestRedactRequestTargetKeepsOnlySchemeAndHost(t *testing.T) {
	cases := map[string]string{
		"https://oapi.dingtalk.com/robot/send?access_token=S1":    "https://oapi.dingtalk.com/…",
		"https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=S2": "https://qyapi.weixin.qq.com/…",
		"https://open.feishu.cn/open-apis/bot/v2/hook/S3":         "https://open.feishu.cn/…",
		"https://api.telegram.org/botS4/sendMessage":              "https://api.telegram.org/…",
		"http://10.0.0.5:8080/hook":                               "http://10.0.0.5:8080/…",
	}
	for in, want := range cases {
		got := redactRequestTarget(in)
		if got != want {
			t.Errorf("redactRequestTarget(%q) = %q，expect %q", in, got, want)
		}
		// 脱敏resultthisbodynotgetagaincontainhaveoriginaladdressofanypath/checkinquirefragment。
		if parts := strings.SplitN(in, "://", 2); len(parts) == 2 {
			if hostAndRest := strings.SplitN(parts[1], "/", 2); len(hostAndRest) == 2 && hostAndRest[1] != "" {
				if strings.Contains(got, hostAndRest[1]) {
					t.Errorf("脱敏afterstillcontainpath/checkinquirefragment %q: %q", hostAndRest[1], got)
				}
			}
		}
	}
	// notcanparseofinputabsolutelynotbackshoworiginalstring。
	for _, bad := range []string{"", "://", "not a url", "http://"} {
		if got := redactRequestTarget(bad); strings.Contains(got, bad) && bad != "" {
			t.Errorf("notcanparseinput %q bybackshowis %q", bad, got)
		}
	}
}

// TestRedactTransportErrorStripsURL direct盯住 *url.Error thiscounttoolbodytype：
// itis http.Client.Do ofreturntype，alsoisleakoffirstappear场。
func TestRedactTransportErrorStripsURL(t *testing.T) {
	inner := errors.New("dial tcp 127.0.0.1:1: connect: connection refused")
	uerr := &url.Error{
		Op:  "Post",
		URL: "https://api.telegram.org/bot" + leakProbeToken + "/sendMessage",
		Err: inner,
	}
	got := redactTransportError(uerr)
	assertNoSecret(t, got, leakProbeToken)
	if !strings.Contains(got, "api.telegram.org") {
		t.Errorf("shouldkeep host by便arrangecheck，getto %q", got)
	}
	if !strings.Contains(got, "connection refused") {
		t.Errorf("shouldkeep底layerreasonby便arrangecheck，getto %q", got)
	}
	// Op alsoneedkeep（POST stillis GET forarrangecheckhavemeaningmeaning）。
	if !strings.Contains(got, "Post") {
		t.Errorf("shouldkeepoperationname，getto %q", got)
	}
}

// TestRedactURLsInTextHandlesFallback fallbackpath：non *url.Error ofcustomerror
// （such asheavytargetedstrategyreturnoferror）hereofaddresssamesampleneedby摘drop。
func TestRedactURLsInTextHandlesFallback(t *testing.T) {
	in := fmt.Sprintf("拒绝跨主机重定向（a.example → http://b.example/bot%s/send）", leakProbeToken)
	got := redactURLsInText(in)
	assertNoSecret(t, got, leakProbeToken)
	if !strings.Contains(got, "http://b.example/…") {
		t.Errorf("shouldtoaddressreplaceswitchis脱敏shapestate，getto %q", got)
	}
	// notcontainaddressoftextthisas iskeep。
	if plain := "dial tcp: connection refused"; redactURLsInText(plain) != plain {
		t.Error("notcontainaddressoftextthisnotshouldbychangemove")
	}
}

// TestCrossHostRedirectRefused coverage「credentialin URL here + followrandomcrosshostskipconvert = exchangeoutputcredential」。
// httptest oftwocountservice监听in 127.0.0.1 ofnotsameport，portnotsamei.e. Host notsame，
// correct好constructbecomecrosshostskipconvert。
func TestCrossHostRedirectRefused(t *testing.T) {
	var hit bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hit = true
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/robot/send?access_token="+leakProbeToken, http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()

	_, err := (dingTalkChannel{}).Send(context.Background(),
		map[string]any{"webhook": redirector.URL + "/robot/send?access_token=" + leakProbeToken},
		Message{Items: []Item{{Severity: "high"}}})
	if err == nil {
		t.Fatal("crosshostheavytargetedshouldbyreject")
	}
	if hit {
		t.Fatal("skipconverttargetbyaccess了——credentialalreadyrandomheavytargetedoutside泄")
	}
	assertNoSecret(t, err.Error(), leakProbeToken)
}

// TestSameHostRedirectAllowed reverseuseexample：samehostskipconvert（such as末tailrepair斜杠）muststillcanuse，
// elsethensessiontocorrectusuallyworkflowonestart挡drop。
func TestSameHostRedirectAllowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robot/send" {
			// samehost、sameportofskipconvert。
			http.Redirect(w, r, "/robot/send/", http.StatusTemporaryRedirect)
			return
		}
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	defer srv.Close()

	if _, err := (dingTalkChannel{}).Send(context.Background(),
		map[string]any{"webhook": srv.URL + "/robot/send"},
		Message{Items: []Item{{Severity: "high"}}}); err != nil {
		t.Fatalf("samehostheavytargetednotshouldbyreject: %v", err)
	}
}
