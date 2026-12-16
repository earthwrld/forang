package notify

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

// singleMsg constructbuildoneitemcarryintroducenumberandswitchrowofsinglesendmessage。刻meaningusecontain `"` and `\n` oftitle/summary：
// thiscorrectistemplate插valuemostallow易produceoutputofnonway JSON ofinput。
func singleMsg() Message {
	return Message{
		Items: []Item{{
			FindingID: 42,
			Name:      `loginplace "SQLinjection" 风险`,
			VulnClass: "SQLinjection",
			Severity:  "high",
			Summary:   "parameter id\nnotpassedfilter guidecauseinjection",
			Assets:    []string{"a.example.com", "b.example.com"},
			DetailURL: "https://artex.local/function/findings/detail?id=42",
		}},
	}
}

// batchMsg constructbuildonebatchsummarymessage。
func batchMsg(n int) Message {
	m := Message{Batch: true, WindowMinutes: 30, HomeURL: "https://artex.local/function/findings"}
	for i := 0; i < n; i++ {
		m.Items = append(m.Items, Item{
			FindingID: int64(i + 1),
			Name:      "vulnerability" + itoa(i+1),
			VulnClass: "XSS",
			Severity:  "medium",
			Summary:   "reflection型crossstationscriptthis",
			Assets:    []string{"target.example.com"},
		})
	}
	return m
}

// capturePost startonecountfalsereceiveend，toreceivetoofrequestbodyandheadbackpasstoassertfunctioncount。
func capturePost(t *testing.T, respBody string, assert func(t *testing.T, body map[string]any, r *http.Request)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("requestbodynotismergeway JSON: %v\noriginaltext: %s", err, raw)
			}
		}
		if assert != nil {
			assert(t, body, r)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, respBody)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDingTalkSendsActionCardWhenLinkPresent(t *testing.T) {
	srv := capturePost(t, `{"errcode":0,"errmsg":"ok"}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		if body["msgtype"] != "actionCard" {
			t.Fatalf("havebackchainwhenshouldsend actionCard，getto %v", body["msgtype"])
		}
		card, _ := body["actionCard"].(map[string]any)
		if card["singleURL"] != "https://artex.local/function/findings/detail?id=42" {
			t.Errorf("backchainloselose: %v", card["singleURL"])
		}
	})
	if _, err := (dingTalkChannel{}).Send(context.Background(), map[string]any{"webhook": srv.URL}, singleMsg()); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
}

func TestDingTalkFallsBackToMarkdownForBatch(t *testing.T) {
	srv := capturePost(t, `{"errcode":0,"errmsg":"ok"}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		if body["msgtype"] != "markdown" {
			t.Fatalf("summarymessageshouldsend markdown，getto %v", body["msgtype"])
		}
		md, _ := body["markdown"].(map[string]any)
		if !strings.Contains(md["text"].(string), "near 30 minute") {
			t.Errorf("summarybodylackwhentime窗: %v", md["text"])
		}
	})
	if _, err := (dingTalkChannel{}).Send(context.Background(), map[string]any{"webhook": srv.URL}, batchMsg(3)); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
}

// TestDingTalkBusinessErrorIsPermanent 锁住「HTTP 200 but errcode non 0」ofdetermine。
// notcheck errcode sessiontodeliveryfailedrecordbecomesuccess——thisiseach家国inside IM platformtotalhaveof坑。
func TestDingTalkBusinessErrorIsPermanent(t *testing.T) {
	srv := capturePost(t, `{"errcode":310000,"errmsg":"keywords not in content"}`, nil)
	_, err := (dingTalkChannel{}).Send(context.Background(), map[string]any{"webhook": srv.URL}, singleMsg())
	if err == nil {
		t.Fatal("errcode non 0 shoulderror")
	}
	if !IsPermanent(err) {
		t.Fatalf("closekeywordnotmatchbelongatconfigurationerror，shouldmarkispermanentfailed，getto %v", err)
	}
	if !strings.Contains(err.Error(), "310000") {
		t.Errorf("errorinformationshouldcarryaboveplatformerrorcode，getto %v", err)
	}
}

func TestWeComTruncatesCJKWithinByteLimit(t *testing.T) {
	var contentLen int
	srv := capturePost(t, `{"errcode":0,"errmsg":"ok"}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		md, _ := body["markdown"].(map[string]any)
		content, _ := md["content"].(string)
		contentLen = len(content)
		if !utf8.ValidString(content) {
			t.Fatal("truncateafternotismergeway UTF-8——企微sessionwholeitem拒receive")
		}
	})
	// buildonebatchenoughlongofintextsummary，inevitableexceedpassed 4096 byte。
	m := batchMsg(200)
	if _, err := (weComChannel{}).Send(context.Background(), map[string]any{"webhook": srv.URL}, m); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
	if contentLen > weComMarkdownLimit {
		t.Fatalf("body %d byteexceedoutput企微limit %d", contentLen, weComMarkdownLimit)
	}
	if contentLen == 0 {
		t.Fatal("bodyisempty")
	}
}

func TestWeComRateLimitIsRetryableButKeyErrorIsPermanent(t *testing.T) {
	limited := capturePost(t, `{"errcode":45009,"errmsg":"api freq out of limit"}`, nil)
	_, err := (weComChannel{}).Send(context.Background(), map[string]any{"webhook": limited.URL}, singleMsg())
	if err == nil || IsPermanent(err) {
		t.Fatalf("45009 is滚movewindowlimitflow，shouldcanretry，getto %v", err)
	}

	badKey := capturePost(t, `{"errcode":93000,"errmsg":"invalid webhook url"}`, nil)
	_, err = (weComChannel{}).Send(context.Background(), map[string]any{"webhook": badKey.URL}, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("93000 is key invalid，retrywill notself愈，shouldispermanentfailed，getto %v", err)
	}
}

func TestFeishuCardStructureAndSign(t *testing.T) {
	const secret = "SECtest123"
	srv := capturePost(t, `{"code":0,"msg":"success"}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		if body["msg_type"] != "interactive" {
			t.Fatalf("shouldsendinteractivetypecard，getto %v", body["msg_type"])
		}
		card, _ := body["card"].(map[string]any)
		header, _ := card["header"].(map[string]any)
		if header["template"] != "orange" {
			t.Errorf("high leveldo notshouldis orange allocate色，getto %v", header["template"])
		}
		// allocate了 secret thenmustcarryadd签parameter，elsethenFeishusessionby 19021 拒receive。
		if body["sign"] == nil || body["timestamp"] == nil {
			t.Fatalf("lackadd签parameter: %v", body)
		}
		// card元素hereshouldpackagecontainonecountbutton，that url point tovulnerabilitydetails。
		elements, _ := card["elements"].([]any)
		foundButton := false
		for _, e := range elements {
			em, _ := e.(map[string]any)
			if em["tag"] != "action" {
				continue
			}
			actions, _ := em["actions"].([]any)
			for _, a := range actions {
				am, _ := a.(map[string]any)
				if am["url"] == "https://artex.local/function/findings/detail?id=42" {
					foundButton = true
				}
			}
		}
		if !foundButton {
			t.Fatal("cardherenopoint todetailspageofbutton")
		}
	})
	cfg := map[string]any{"webhook": srv.URL, "secret": secret}
	if _, err := (feishuChannel{}).Send(context.Background(), cfg, singleMsg()); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
}

func TestFeishuWithoutSecretOmitsSign(t *testing.T) {
	srv := capturePost(t, `{"code":0,"msg":"success"}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		if body["sign"] != nil || body["timestamp"] != nil {
			t.Fatalf("notconfiguration secret whennotshouldcarryadd签parameter: %v", body)
		}
	})
	if _, err := (feishuChannel{}).Send(context.Background(), map[string]any{"webhook": srv.URL}, singleMsg()); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
}

func TestTelegramEscapesHTMLInUntrustedContent(t *testing.T) {
	var text string
	srv := capturePost(t, `{"ok":true}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		text, _ = body["text"].(string)
		if body["parse_mode"] != "HTML" {
			t.Fatalf("shoulduseuse HTML parsemode，getto %v", body["parse_mode"])
		}
	})
	m := Message{Items: []Item{{
		Severity: "high",
		// titleandsummaryfrombytesttarget/modeloutput，isnotcan信content。
		Name:    `<script>alert(1)</script>`,
		Summary: "a & b < c",
	}}}
	if _, err := (telegramChannel{}).Send(context.Background(),
		map[string]any{"bot_token": "tok", "chat_id": "1", "base_url": srv.URL}, m); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
	if strings.Contains(text, "<script>") {
		t.Fatalf("notconvertmeaning HTML，existininjection: %q", text)
	}
	if !strings.Contains(text, "&lt;script&gt;") {
		t.Fatalf("expectconvertmeaningafterofrealbody，getto %q", text)
	}
	if !strings.Contains(text, "a &amp; b") {
		t.Fatalf("& notconvertmeaning，getto %q", text)
	}
}

func TestTelegramErrorClassification(t *testing.T) {
	rateLimited := capturePost(t, `{"ok":false,"error_code":429,"description":"Too Many Requests"}`, nil)
	_, err := (telegramChannel{}).Send(context.Background(),
		map[string]any{"bot_token": "tok", "chat_id": "1", "base_url": rateLimited.URL}, singleMsg())
	if err == nil || IsPermanent(err) {
		t.Fatalf("429 shouldcanretry，getto %v", err)
	}

	forbidden := capturePost(t, `{"ok":false,"error_code":403,"description":"bot was blocked by the user"}`, nil)
	_, err = (telegramChannel{}).Send(context.Background(),
		map[string]any{"bot_token": "tok", "chat_id": "1", "base_url": forbidden.URL}, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("403 isconfigurationissue，shouldispermanentfailed，getto %v", err)
	}
}

func TestWebhookDefaultTemplateProducesValidJSON(t *testing.T) {
	// thisitemisdefaulttemplateexistinofmeaningmeaning：titleherecarryintroducenumberandswitchrowwhen，any朴素of
	// `"title": "{{.Title}}"` writewayallsessionproduceoutputnonway JSON。{{json .}} justwill not。
	srv := capturePost(t, `{"ok":true}`, func(t *testing.T, body map[string]any, _ *http.Request) {
		if body["title"] != `[🟠 highdanger] loginplace "SQLinjection" 风险` {
			t.Errorf("titlenotcorrectconfirmrestore: %v", body["title"])
		}
		items, _ := body["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("items countvolumeshouldis 1，getto %d", len(items))
		}
		it, _ := items[0].(map[string]any)
		if it["summary"] != "parameter id\nnotpassedfilter guidecauseinjection" {
			t.Errorf("summarynotcorrectconfirmrestore: %v", it["summary"])
		}
		// countvaluemustis JSON countcharacterandnotischaracterstring（json:"...,string" ofclassofwritewaysession踩this坑）。
		if _, ok := it["finding_id"].(float64); !ok {
			t.Errorf("finding_id shouldiscountcharacter，getto %T", it["finding_id"])
		}
	})
	if _, err := (webhookChannel{}).Send(context.Background(), map[string]any{"url": srv.URL}, singleMsg()); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
}

func TestWebhookCustomTemplateAndHeaders(t *testing.T) {
	srv := capturePost(t, `{"ok":true}`, func(t *testing.T, body map[string]any, r *http.Request) {
		if r.Header.Get("X-Token") != "s3cret" {
			t.Errorf("customheadloselose: %v", r.Header)
		}
		if body["msg"] != "3 item" {
			t.Errorf("customtemplaterenderhavemistake: %v", body["msg"])
		}
		if body["first"] != "vulnerability1" {
			t.Errorf("range mentiongethavemistake: %v", body["first"])
		}
	})
	cfg := map[string]any{
		"url":           srv.URL,
		"headers":       map[string]any{"X-Token": "s3cret"},
		"body_template": `{"msg": {{json (printf "%d item" .Count)}}, "first": {{json (index .Items 0).Name}}}`,
	}
	if _, err := (webhookChannel{}).Send(context.Background(), cfg, batchMsg(3)); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
}

func TestWebhookRejectsNonJSONRenderResult(t *testing.T) {
	cfg := map[string]any{"url": "https://example.com/hook", "body_template": `not json at all`}
	_, err := (webhookChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("renderresultnon JSON shouldispermanentfailed（templatewritewrong了，retrynouse），getto %v", err)
	}
}

func TestWebhookValidateCatchesBadConfigEarly(t *testing.T) {
	bad := []map[string]any{
		{},
		{"url": "file:///etc/passwd"},
		{"url": "https://example.com", "method": "DELETE"},
		{"url": "https://example.com", "body_template": `{{.Items.`},
	}
	for i, cfg := range bad {
		if err := (webhookChannel{}).Validate(cfg); err == nil {
			t.Errorf("th %d groupconfigurationshouldbyreject: %v", i, cfg)
		}
	}
}

func TestEmailMessageIsWellFormed(t *testing.T) {
	msg, err := buildEmailMessage("artex@example.com", []string{"a@example.com", "b@example.com"}, singleMsg())
	if err != nil {
		t.Fatalf("groupinstall邮itemfailed: %v", err)
	}
	if !strings.HasPrefix(msg, "From: artex@example.com\r\n") {
		t.Fatalf("From headhavemistake:\n%s", msg)
	}
	if !strings.Contains(msg, "To: a@example.com, b@example.com\r\n") {
		t.Fatalf("To headhavemistake:\n%s", msg)
	}
	// intextmain题must RFC 2047 encoding，elsethencustomerendshowbecome乱code。
	if !strings.Contains(msg, "Subject: =?utf-8?") {
		t.Fatalf("main题notdo RFC 2047 encoding:\n%s", msg)
	}
	if dec, err := new(mime.WordDecoder).DecodeHeader(mustExtractHeader(t, msg, "Subject")); err != nil {
		t.Fatalf("main题unable tosolvecode: %v", err)
	} else if !strings.Contains(dec, "SQLinjection") {
		t.Fatalf("main题solvecodeaftercontenthavemistake: %q", dec)
	}

	// bodyis base64，solveoutputcomeshouldismergeway HTML。
	parts := strings.SplitN(msg, "\r\n\r\n", 2)
	if len(parts) != 2 {
		t.Fatal("邮itemlackhead/bodydivide隔")
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(strings.TrimSpace(parts[1]), "\r\n", ""))
	if err != nil {
		t.Fatalf("body base64 solvecodefailed: %v", err)
	}
	html := string(decoded)
	if !strings.HasPrefix(html, "<div") {
		t.Fatalf("bodynotis HTML: %.80s", html)
	}
	// titleas isappearintextthisbitset：HTML textthiscontenthereofdoubleintroducenumberismergewaycharacter，no need toconvertmeaning。
	// thishereassert「as iskeep」isis了防止futurehavepersonmistakeaddonelayerintroducenumberconvertmeaning，letintextintroducenumber
	// showbecome &quot;。
	if !strings.Contains(html, `"SQLinjection"`) {
		t.Fatalf("titleinofintroducenumberintextthisbitsetshouldas iskeep: %.200s", html)
	}
}

// TestEmailEscapesStructuralInjection coverage邮itembodytruecorrectneedneed防ofinjection：
// vulnerabilitytitleandsummaryfrombytesttargetandmodeloutput，isnotcan信content。textthisbitsetmustconvertmeaning
// & < >（elsethencanbyinjectionlabel），belongabilitybitsetstillmustconvertmeaningintroducenumber（elsethencanby闭merge href）。
func TestEmailEscapesStructuralInjection(t *testing.T) {
	m := Message{
		Items: []Item{{
			Severity:  "high",
			Name:      `<script>alert(1)</script>`,
			Summary:   "a & b > c",
			DetailURL: `https://artex.local/x?a="onmouseover=alert(1)`,
		}},
	}
	html := htmlBody(m, 0)
	if strings.Contains(html, "<script>") {
		t.Fatalf("titlenotconvertmeaning，caninjectionlabel: %s", html)
	}
	if !strings.Contains(html, "&lt;script&gt;") {
		t.Fatalf("expectconvertmeaningafterofrealbody: %s", html)
	}
	if !strings.Contains(html, "a &amp; b &gt; c") {
		t.Fatalf("& and > notconvertmeaning: %s", html)
	}
	// backchainisadmincanallocateof public_base_url，thisbodycan信degree较high，butbelongabilitybitsetstillmust
	// convertmeaningintroducenumber——elsethenonecountcarryintroducenumberofaddresssession闭merge href andinjectioneventprocessdevice。
	if strings.Contains(html, `onmouseover=alert(1)">`) {
		t.Fatalf("href belongabilitynotcorrectconfirmconvertmeaning: %s", html)
	}
	if !strings.Contains(html, "&quot;") {
		t.Fatalf("belongabilitybitsetofintroducenumbershouldbyconvertmeaning: %s", html)
	}
}

func mustExtractHeader(t *testing.T, msg, name string) string {
	t.Helper()
	for _, line := range strings.Split(msg, "\r\n") {
		if strings.HasPrefix(line, name+": ") {
			return strings.TrimPrefix(line, name+": ")
		}
	}
	t.Fatalf("not found %s head", name)
	return ""
}

func TestChannelValidateReportsMissingFields(t *testing.T) {
	// checkerrorsessiondirectshowtoconfigurationone，must说clearlackwhat，andnotis泛泛of「configurationinvalid」。
	cases := []struct {
		kind   string
		cfg    map[string]any
		substr string
	}{
		{KindDingTalk, map[string]any{}, "Webhook"},
		{KindFeishu, map[string]any{}, "Webhook"},
		{KindWeCom, map[string]any{}, "Webhook"},
		{KindTelegram, map[string]any{}, "Bot Token"},
		{KindTelegram, map[string]any{"bot_token": "t"}, "Chat ID"},
		{KindEmail, map[string]any{}, "SMTP"},
		{KindEmail, map[string]any{"host": "h"}, "port"},
		{KindEmail, map[string]any{"host": "h", "port": 587, "from": "f"}, "receiveitemperson"},
	}
	for _, tc := range cases {
		ch, ok := Get(tc.kind)
		if !ok {
			t.Fatalf("channel %s notregister", tc.kind)
		}
		err := ch.Validate(tc.cfg)
		if err == nil {
			t.Errorf("%s configuration %v shouldcheckfailed", tc.kind, tc.cfg)
			continue
		}
		if !strings.Contains(err.Error(), tc.substr) {
			t.Errorf("%s oferrorinformationshouldmentionto %q，getto %q", tc.kind, tc.substr, err.Error())
		}
	}
}

// TestEmailSMTPErrorClassification 锁住 SMTP 4xx/5xx ofsemanticareadivide。
// ifto 4xx alsojudgebecomepermanentfailed，onecountenable灰namesingleof邮itemservicedevicesessionleteachpushallinfirstsecondary
// attemptafterfallenter failed —— and灰namesingle恰恰isautomaticretrymostthissend挥douseofscenario。
func TestEmailSMTPErrorClassification(t *testing.T) {
	cases := []struct {
		reply     string
		permanent bool
	}{
		{"450 4.7.1 Greylisting in action, please come back later", false},
		{"451 4.3.0 Temporary system failure", false},
		{"452 4.2.2 Mailbox full", false},
		{"550 5.1.1 User unknown", true},
		{"553 5.1.3 Bad address syntax", true},
		{"554 5.7.1 Relay access denied", true},
		// getnottoshouldanswercodewhenby「canretry」process：宁canmultiple试onesecondary，alsonotneedtocancanof瞬when
		// failurejudge死。
		{"unexpected EOF", false},
		{"", false},
	}
	for _, tc := range cases {
		err := smtpStageError("receiveitempersonby拒", errors.New(tc.reply))
		if got := IsPermanent(err); got != tc.permanent {
			t.Errorf("shouldanswer %q: expect permanent=%v getto %v", tc.reply, tc.permanent, got)
		}
		// no论howcategory，originaltextallneedkeeptouseuseonearrangecheck。
		if tc.reply != "" && !strings.Contains(err.Error(), tc.reply) {
			t.Errorf("shouldanswer %q oforiginaltextbydiscard: %v", tc.reply, err)
		}
	}
}

func TestRegistryCoversAllKinds(t *testing.T) {
	// sixcountchannellackonenotcan——少onecountsessionin UI belowpullheresilent消lose。
	want := []string{KindDingTalk, KindEmail, KindFeishu, KindTelegram, KindWebhook, KindWeCom}
	got := Kinds()
	if len(got) != len(want) {
		t.Fatalf("channelcountvolumeshouldis %d，getto %d: %v", len(want), len(got), got)
	}
	for _, k := range want {
		if !ValidKind(k) {
			t.Errorf("channel %s notregister", k)
		}
		if ch, ok := Get(k); !ok || ch.Kind() != k {
			t.Errorf("channel %s of Kind() andregisterkeynotonecause", k)
		}
	}
	if ValidKind("nope") {
		t.Error("notregisteroftypenotshouldpasspassedcheck")
	}
}

func TestPermanentErrorUnwrap(t *testing.T) {
	base := &permanentSentinel{}
	err := Permanent(base)
	if !IsPermanent(err) {
		t.Fatal("shouldidentifyispermanentfailed")
	}
	if !strings.Contains(err.Error(), "sentinel") {
		t.Fatalf("errorinformationshould透pass底layer: %v", err)
	}
	if Permanent(nil) != nil {
		t.Fatal("Permanent(nil) mustreturn nil")
	}
	if IsPermanent(nil) {
		t.Fatal("nil notispermanentfailed")
	}
}

type permanentSentinel struct{}

func (*permanentSentinel) Error() string { return "sentinel" }
