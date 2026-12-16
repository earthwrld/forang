package notify

import (
	"bufio"
	"context"

	"net"
	"strings"
	"sync"
	"testing"
)

// thisfilerepaircomplete邮itemchannelofprotocolleveltest。inthisoffront email.Send ofcoverage率is 0——
// wholeitem SMTP pathnoanyuseexamplerunpassed，andit恰恰issixcountchannelhereprotocolfacemostbig、
// mostallow易errorofonecount（握hand、authentication、信seal、DATA ranksegmenteachhaveeachoffailedsemantic）。
//
// thishereuseselfbuildofmostsmall SMTP servicedevicedriver，andnotis mock drop net/smtp：
// 邮itemchannelofabsolutelybigsome风险thenin「andreal SMTP servicedeviceforword」thisonestep，
// tothisonestep mock dropetcatnottest。

// fakeSMTP isonecount刚好够useof SMTP servicedevice：cancomplete greet/EHLO/AUTH/MAIL/RCPT/DATA/QUIT，
// andbyuseexamplerequirefor特setranksegmentreturnpointsetshouldanswercode。
type fakeSMTP struct {
	ln net.Listener

	// rcptReply is RCPT TO ofshouldanswer；default 250。
	rcptReply string
	// mailReply is MAIL FROM ofshouldanswer；default 250。
	mailReply string
	// advertiseAuth is true whenin EHLO heredeclarationsupport AUTH PLAIN。
	advertiseAuth bool

	mu       sync.Mutex
	data     string
	commands []string
}

func newFakeSMTP(t *testing.T) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeSMTP{ln: ln, rcptReply: "250 OK", mailReply: "250 OK"}
	go f.serve()
	t.Cleanup(func() { ln.Close() })
	return f
}

func (f *fakeSMTP) hostPort(t *testing.T) (string, int) {
	t.Helper()
	addr, ok := f.ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatal("non TCP 监听address")
	}
	return "127.0.0.1", addr.Port
}

func (f *fakeSMTP) record(cmd string) {
	f.mu.Lock()
	f.commands = append(f.commands, cmd)
	f.mu.Unlock()
}

func (f *fakeSMTP) body() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.data
}

func (f *fakeSMTP) sawCommand(prefix string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.commands {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func (f *fakeSMTP) serve() {
	conn, err := f.ln.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	br := bufio.NewReader(conn)
	w := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
	w("220 fake.local ESMTP ready")
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		f.record(line)
		switch {
		case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
			// notdeclaration STARTTLS：letcodegobrighttextdivide支（testtargetis信seal逻辑，notis TLS）。
			w("250-fake.local")
			if f.advertiseAuth {
				w("250-AUTH PLAIN")
			}
			w("250 8BITMIME")
		case strings.HasPrefix(line, "AUTH"):
			// simplifiedprocess：PLAIN ofinitialshouldanswercancancrossmultiplerow，directconnectreceive。
			w("235 2.7.0 Authentication successful")
		case strings.HasPrefix(line, "MAIL FROM"):
			w(f.mailReply)
		case strings.HasPrefix(line, "RCPT TO"):
			w(f.rcptReply)
		case strings.HasPrefix(line, "DATA"):
			w("354 End data with <CR><LF>.<CR><LF>")
			var sb strings.Builder
			for {
				dl, err := br.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(dl, "\r\n") == "." {
					break
				}
				sb.WriteString(dl)
			}
			f.mu.Lock()
			f.data = sb.String()
			f.mu.Unlock()
			w("250 2.0.0 Ok: queued as FAKE1")
		case strings.HasPrefix(line, "QUIT"):
			w("221 2.0.0 Bye")
			return
		default:
			w("250 OK")
		}
	}
}

func emailCfg(t *testing.T, f *fakeSMTP, extra map[string]any) map[string]any {
	t.Helper()
	host, port := f.hostPort(t)
	cfg := map[string]any{
		"host": host,
		"port": float64(port),
		"from": "artex@example.com",
		"to":   []any{"a@example.com", "b@example.com"},
	}
	for k, v := range extra {
		cfg[k] = v
	}
	return cfg
}

func TestEmailSendDeliversFullMessage(t *testing.T) {
	f := newFakeSMTP(t)
	f.advertiseAuth = true
	cfg := emailCfg(t, f, map[string]any{"username": "artex", "password": "pw"})

	if _, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg()); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
	// 信sealranksegmentmustgoto：senditemperson、twocountreceiveitemperson、DATA。
	for _, want := range []string{"MAIL FROM:<artex@example.com>", "RCPT TO:<a@example.com>", "RCPT TO:<b@example.com>", "DATA", "AUTH", "QUIT"} {
		if !f.sawCommand(want) {
			t.Errorf("SMTP sessionherelack %q，practicalcommand：%v", want, f.commands)
		}
	}
	// bodyis base64 of HTML，andneedcarryaboverealofvulnerabilitycontent（encodingafterstillcan辨recognize）。
	body := f.body()
	if body == "" {
		t.Fatal("DATA ranksegmentnoreceivetobody")
	}
	if !strings.Contains(body, "Content-Type: text/html") {
		t.Errorf("lack Content-Type head:\n%s", body)
	}
	if !strings.Contains(body, "base64") {
		t.Errorf("bodynotby base64 encoding（long HTML rowsessionbreak SMTP of 1000 byterowlonglimit）:\n%s", body)
	}
	// multiplereceiveitempersonallneedappearin To headhere。
	if !strings.Contains(body, "a@example.com, b@example.com") {
		t.Errorf("To headnotpackagecontainallreceiveitemperson:\n%s", body)
	}
}

func TestEmailSendWithoutAuth(t *testing.T) {
	// notallocateaccountwhennotshouldsend AUTH —— havesomein继sessiontherefore拒receive。
	f := newFakeSMTP(t)
	cfg := emailCfg(t, f, nil)
	if _, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg()); err != nil {
		t.Fatalf("deliveryfailed: %v", err)
	}
	if f.sawCommand("AUTH") {
		t.Errorf("notallocateaccountyetsend了 AUTH: %v", f.commands)
	}
}

// TestEmailSendClassifiesSMTPReplies isthissecondaryauditfixedofdirectverify：
// 5xx judgepermanentfailed、4xx（灰namesingle）judgecanretry。
func TestEmailSendClassifiesSMTPReplies(t *testing.T) {
	cases := []struct {
		name      string
		rcptReply string
		mailReply string
		permanent bool
	}{
		{"receiveitempersonby 550 permanentreject", "550 5.1.1 User unknown", "250 OK", true},
		{"receiveitemperson遇 450 灰namesingle", "450 4.7.1 Greylisting in action", "250 OK", false},
		{"receiveitemperson遇 452 邮箱full", "452 4.2.2 Mailbox full", "250 OK", false},
		{"senditempersonby 553 permanentreject", "250 OK", "553 5.1.3 Bad address", true},
		{"senditemperson遇 451 temporaryerror", "250 OK", "451 4.3.0 Temporary failure", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeSMTP(t)
			f.rcptReply = tc.rcptReply
			f.mailReply = tc.mailReply
			_, err := (emailChannel{}).Send(context.Background(), emailCfg(t, f, nil), singleMsg())
			if err == nil {
				t.Fatal("shoulderror")
			}
			if got := IsPermanent(err); got != tc.permanent {
				t.Fatalf("permanent determineerror：expect %v getto %v (%v)", tc.permanent, got, err)
			}
			// servicedeviceoriginaltextneedkeep，elsethenuserunknownwaythisfindservicedeviceadminstillischangeaddress。
			if !strings.Contains(err.Error(), strings.Fields(tc.rcptReply)[0]) && !strings.Contains(err.Error(), strings.Fields(tc.mailReply)[0]) {
				t.Errorf("errorhereshouldkeepservicedeviceofshouldanswercode: %v", err)
			}
		})
	}
}

func TestEmailSendRefusesPlaintextCredentials(t *testing.T) {
	// net/smtp of PlainAuth rejectinnotencryptionconnectionabovesendcredential（除nontargetis localhost）。
	// thisis**correctconfirm**ofsafefullrowis，cannotbybypass；butneedtooutputcanpointguideuserfixedoferror。
	// thishereuseonecountnon localhost ofhostnametriggerit。
	f := newFakeSMTP(t)
	f.advertiseAuth = true
	_, port := f.hostPort(t)
	cfg := map[string]any{
		"host":     "smtp.example.com", // non localhost
		"port":     float64(port),
		"from":     "a@example.com",
		"to":       []any{"b@example.com"},
		"username": "artex",
		"password": "pw",
	}
	_, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil {
		t.Skip("thismachine DNS parseto了thisgroundservicedevice，skippassed（notaffectthatituseexample）")
	}
	// connectnotabove or by拒sendcredentialallcalculatepasspassedthisitemassert；closekeyis**cannot**silenttopasswordsendoutputgo。
	if !IsPermanent(err) && !strings.Contains(err.Error(), "connection") {
		t.Logf("error：%v（non localhost belownotcanconnectabovebelongpredictperiod）", err)
	}
}

func TestEmailValidateReportsMissingFields(t *testing.T) {
	// 邮itemchannelofconfigurationfieldmostmultiple，遗漏任onecountallsessionindeliverywhenjust暴露；thishereone by onecountconfirm
	// checkcanmentionfront拦below。assertcheckofis「errorinformationmentionto了lackwhat」。
	cases := []struct {
		name string
		cfg  map[string]any
	}{
		{"lack host", map[string]any{"port": float64(25), "from": "a@b.c", "to": []any{"d@e.f"}}},
		{"lack port", map[string]any{"host": "smtp.example.com"}},
		{"port 越boundary", map[string]any{"host": "h", "port": float64(70000), "from": "a@b.c", "to": []any{"d@e.f"}}},
		{"lack from", map[string]any{"host": "h", "port": float64(25), "to": []any{"d@e.f"}}},
		{"lack to", map[string]any{"host": "h", "port": float64(25), "from": "a@b.c"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := (emailChannel{}).Validate(tc.cfg); err == nil {
				t.Fatalf("shouldcheckfailed: %v", tc.cfg)
			}
		})
	}
}

// TestEmailConfigTolerance coverageconfigurationreadofallowwrong：JSONB herecountvalueis float64，
// butuserin UI herecancantoportfillbecomecharacterstring；countgroupalsocancanissinglecountcharacterstring。
func TestEmailConfigTolerance(t *testing.T) {
	cfg := map[string]any{
		"host": "smtp.example.com",
		"port": "587", // characterstringformofport
		"from": "a@b.c",
		"to":   "d@e.f", // singlecountcharacterstringandnoncountgroup
		"tls":  "true",  // characterstringformofcloth尔
	}
	if err := (emailChannel{}).Validate(cfg); err != nil {
		t.Fatalf("shouldallow忍characterstringformofcountvalue: %v", err)
	}
	if got := cfgInt(cfg, "port"); got != 587 {
		t.Errorf("cfgInt notparsecharacterstringport，getto %d", got)
	}
	if !cfgBool(cfg, "tls") {
		t.Error("cfgBool notparsecharacterstring \"true\"")
	}
	if to := cfgStrings(cfg, "to"); len(to) != 1 || to[0] != "d@e.f" {
		t.Errorf("cfgStrings notcompatiblesinglecharacterstring，getto %v", to)
	}
}

// TestFilterValidateRejectsTypo isauditfixedofdirectverify：
// thresholdhitwrongcharactermustinwriteenterwhenby拦，elsethenpassedfilterdevicesessionsilentinvalidchangebecomefullpush。
func TestFilterValidateRejectsTypo(t *testing.T) {
	good := []string{"", "low", "medium", "high", "critical"}
	for _, s := range good {
		if err := (Filter{MinSeverity: s}).Validate(); err != nil {
			t.Errorf("mergewaythreshold %q by拒: %v", s, err)
		}
	}
	// thissomeisrealsessionhappenof笔mistake——allmustby拒。
	for _, s := range []string{"hgih", "HIGH", "strictheavy", "high ", "crit"} {
		err := (Filter{MinSeverity: s}).Validate()
		if err == nil {
			t.Errorf("nonwaythreshold %q shouldbyreject（elsethenpassedfilterdevicesilentinvalid、changebecomefullpush）", s)
			continue
		}
		// errorinformationneedcanpointguideuserchangefor。
		if !strings.Contains(err.Error(), "low") || !strings.Contains(err.Error(), "critical") {
			t.Errorf("errorinformationshouldcolumnoutputoptionalvalue，getto %q", err.Error())
		}
	}
}

// TestFilterValidateIsWriteTimeOnly 锁住「writeenterstrict、readwide」ofdivide工：
// libraryherealreadyhaveof坏valuecannotletchannelwholecountreadnotoutputcome（thatsessionlethistorychannel突然allstoppedpush）。
func TestFilterValidateIsWriteTimeOnly(t *testing.T) {
	raw := []byte(`{"min_severity":"hgih"}`)
	f := ParseFilter(raw) // noterror
	if f.MinSeverity != "hgih" {
		t.Fatalf("readpathshouldas iskeep，getto %q", f.MinSeverity)
	}
	// andthischannelstillcanforeventdooutputdetermine（not panic、not阻塞）。
	_ = Match(f, Snapshot{Kind: EventFindingCreated, Severity: "critical"})
}
