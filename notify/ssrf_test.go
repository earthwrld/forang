package notify

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// thisfilecoveragetwoitemeach othercloseofhardening：
//   ① deliveryaddressnotgettoserviceendwhenskipboardhitintranet / 云元data（SSRF）
//   ② addresscheckoferrorinformationnotgetcarryoutputaddresshereofcredential
//
// abouttestenvironment：thispackagebigvolumeuseexampleuse 127.0.0.1 aboveof httptest falsereceiveend，守卫defaultsession拦below
// it们。so TestMain heresystemoneopen AllowLocalTargetsEnv，andbelowfaceeach SSRF useexampleall
// explicittoitcleardrop，byassert**defaultreject**ofrowis。

func TestMain(m *testing.M) {
	// letusuallyruleuseexamplecanconnectthisgroundoffalsereceiveend；SSRF useexamplesessionselfselftemporaryclear。
	_ = os.Setenv(AllowLocalTargetsEnv, "1")
	os.Exit(m.Run())
}

// TestDialGuardRejectsLoopbackByDefault is SSRF protectionofcoreassert：
// defaultconfigurationbelow，deliveryto环backaddressmustby**connectionlayer**reject。
func TestDialGuardRejectsLoopbackByDefault(t *testing.T) {
	var hit bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hit = true
		_, _ = io.WriteString(w, `{"errcode":0}`)
	}))
	defer srv.Close()

	t.Setenv(AllowLocalTargetsEnv, "") // closedrop逃generateport = defaultrowis
	_, err := (dingTalkChannel{}).Send(context.Background(),
		map[string]any{"webhook": srv.URL + "/robot/send"}, Message{Items: []Item{{Severity: "high"}}})
	if err == nil {
		t.Fatal("defaultnotshouldallowdeliveryto环backaddress")
	}
	if hit {
		t.Fatal("requestalreadythroughhitto了thismachineservice——守卫nottake effect")
	}
	// errorinformationneedcanpointguideuserhowputopen（thismachine SMTP in继ismergewayconfiguration）。
	if !strings.Contains(err.Error(), AllowLocalTargetsEnv) {
		t.Errorf("rejectinformationshouldinstructionsuch as何explicitputopen: %v", err)
	}
}

// TestDialGuardAllowsLoopbackWhenOptedIn reverseuseexample：explicitopenaftermustcanuse，
// elsethenthismachine postfix / intranetin继thisclassmergewaydeploysessionbyone刀cut废drop。
func TestDialGuardAllowsLoopbackWhenOptedIn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	defer srv.Close()

	t.Setenv(AllowLocalTargetsEnv, "1")
	if _, err := (dingTalkChannel{}).Send(context.Background(),
		map[string]any{"webhook": srv.URL + "/robot/send"}, Message{Items: []Item{{Severity: "high"}}}); err != nil {
		t.Fatalf("explicitputopenaftershouldcandelivery: %v", err)
	}
}

func TestIsBlockedDialIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.1.2.3", "::1",
		"169.254.169.254", // 云元dataendpoint——thisfunctioncountexistinofmainneedmanageby
		"169.254.1.1", "fe80::1",
		"0.0.0.0", "::",
		"224.0.0.1", "ff02::1",
		"::ffff:127.0.0.1", // IPv4-mapped formmustrestoreafteragainjudge，elsethenisbypassport
		"",
	}
	for _, s := range blocked {
		if !isBlockedDialIP(net.ParseIP(s)) {
			t.Errorf("%s shouldbyreject", s)
		}
	}
	// RFC1918 私net**刻meaningputrow**：intranetselfbuild Mattermost / SMTP in继isusuallyseemergewayuseway。
	// thisitemasserttothiscountget舍solidsetbelowcome——iffuturehavepersonsmoothhandaddabove私netjudgment，thisheresessionfailed，
	// fromand逼outputonesecondaryhavemeaning识ofdecideset（andnotissilent废droponebatchdeploy）。
	allowed := []string{"10.0.0.5", "172.16.3.4", "192.168.1.10", "8.8.8.8", "2606:4700::1111"}
	for _, s := range allowed {
		if isBlockedDialIP(net.ParseIP(s)) {
			t.Errorf("%s shouldbyputrow（私netisusuallyseeofmergewaydeliverytarget）", s)
		}
	}
}

// TestValidateHTTPURLRejectsLiteralPrivateTargets coverageconfigurationranksegmentoffrontsetprompt：
// characterface IP insavewhenthenthisby拒，andnotisetcfirstsecondarydeliveryfailed。
func TestValidateHTTPURLRejectsLiteralPrivateTargets(t *testing.T) {
	t.Setenv(AllowLocalTargetsEnv, "")
	for _, raw := range []string{
		"http://127.0.0.1:8080/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]:8080/hook",
	} {
		if err := validateHTTPURL(raw); err == nil {
			t.Errorf("%s shouldinconfigurationranksegmentbyreject", raw)
		}
	}
	// publicnetaddressand私netaddresslightusuallypasspassed（私netkeepto拨numberranksegment，thatherenot拦）。
	for _, raw := range []string{"https://oapi.dingtalk.com/robot/send", "http://10.0.0.9/hook"} {
		if err := validateHTTPURL(raw); err != nil {
			t.Errorf("%s shouldpasspassedcheck: %v", raw, err)
		}
	}
}

// TestValidateHTTPURLErrorNeverLeaksCredentials isauditpointoutput我aboveoneround遗漏ofdivide支。
//
// url.Parse **failed**whensessionreturn *url.Error，that Error() containcompleteoriginaladdress。aboveoneround我only
// 脱敏了 http.Client.Do ofreturnerror，漏了thishere；andwhenwhenrepairof「permanentfailedpath」useexample
// （file://、gopher://、ftp://）thatrealallcanby url.Parse parsesuccess、goofis scheme divide支，
// sofull绿alsoproofcannotthisitempathsafefull——isfalse保proof。
func TestValidateHTTPURLErrorNeverLeaksCredentials(t *testing.T) {
	cases := []string{
		"http://127.0.0.1/%zz?access_token=" + leakProbeToken,         // nonwayhundreddividenumberconvertmeaning
		"https://a.example.com:port/x?access_token=" + leakProbeToken, // portnoncountcharacter
		"http://[::1?access_token=" + leakProbeToken,                  // 括numbernotallocatefor
	}
	for _, raw := range cases {
		// firstconfirmthiscountinput**confirmreal**let url.Parse failed。notdothisonestepofword，useexamplecancanin
		// 毫no察觉of情况belowgotodo notofdivide支（aboveoneroundoffalse保proofthenisthis么comeof）。
		if _, err := url.Parse(raw); err == nil {
			t.Errorf("%q thisshouldparsefailed，elsethenthisitemuseexamplenocoveragetotargetdivide支", raw)
			continue
		}
		err := validateHTTPURL(raw)
		if err == nil {
			t.Errorf("%q shouldcheckfailed", raw)
			continue
		}
		assertNoSecret(t, err.Error(), leakProbeToken)
	}
	// confirmchannellayerofpackageinstallalsonotoaddresscarryoutputgo。
	t.Setenv(AllowLocalTargetsEnv, "")
	err := (dingTalkChannel{}).Validate(map[string]any{"webhook": cases[0]})
	if err == nil {
		t.Fatal("nonwayaddressshouldcheckfailed")
	}
	assertNoSecret(t, err.Error(), leakProbeToken)
}

// TestEmailDialGuardRejectsLoopbackByDefault coverage SMTP channelof拨number守卫。
//
// 邮itemchanneloncethroughuseofisnaked net.Dialer，iswholeset SSRF protectionhereonlyoneoflackport：host fillbecome
// 169.254.169.254 or 127.0.0.1 candirectconnectabove，and smtp.NewClient 握handfailedwhensessionto
// forendreturnofthatonerowpackageentererror、through last_error bydeliveryhistoryinterfacebackshow——correctisthatitchannel
// alreadythroughclosedropof半盲readoriginallanguage；「connectionby拒 vs timeout」of耗when差异stillcanusecomeprobeport。
//
// thispackageof TestMain fullscopeopen了 AllowLocalTargetsEnv（bigvolumeuseexampleuse 127.0.0.1 aboveof
// falsereceiveend），sothiscountuseexamplemustselfselftoitcleardrop——elsethen守卫innotinallsessionpasspassed，
// thisalsocorrectislackportwhenbeginningnotbyanytestdiscoveryofreason。
func TestEmailDialGuardRejectsLoopbackByDefault(t *testing.T) {
	f := newFakeSMTP(t)
	cfg := emailCfg(t, f, nil)

	t.Setenv(AllowLocalTargetsEnv, "") // closedrop逃generateport = defaultrowis
	_, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil {
		t.Fatal("defaultnotshouldallowto邮itemdeliveryto环backaddress")
	}
	// connectionrootthisnotthisestablish：守卫in Control 钩subhere拦below，EHLO 永远sendnotoutputgo。
	if f.sawCommand("EHLO") || f.sawCommand("HELO") {
		t.Fatal("SMTP sessionalreadythroughestablish——守卫nottake effect")
	}
	// errorinformationneedcanpointguideuserhowputopen（thismachine postfix in继ismergewayconfiguration）。
	if !strings.Contains(err.Error(), AllowLocalTargetsEnv) {
		t.Errorf("rejectinformationshouldinstructionsuch as何explicitputopen: %v", err)
	}
}

// TestEmailDialGuardAllowsLoopbackWhenOptedIn isallocateforofreverseuseexample：explicitopenafter
// mustcancorrectusuallydelivery。intranetselfbuild SMTP / thismachinein继isnonusuallyusuallyseeofdeploy，守卫cannotone刀cut。
func TestEmailDialGuardAllowsLoopbackWhenOptedIn(t *testing.T) {
	f := newFakeSMTP(t)
	cfg := emailCfg(t, f, nil)

	t.Setenv(AllowLocalTargetsEnv, "1")
	if _, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg()); err != nil {
		t.Fatalf("explicitputopenafterthismachine SMTP shouldcandelivery: %v", err)
	}
	if !f.sawCommand("EHLO") {
		t.Fatal("notlookto EHLO——sessionnottruecorrectestablish")
	}
}
