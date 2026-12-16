package notify

import (
	"errors"
	"strings"
	"testing"
)

func TestMaskedValueHidesBodyButKeepsTailHint(t *testing.T) {
	const secret = "https://oapi.dingtalk.com/robot/send?access_token=abcdef123456"
	got := MaskedValue(secret)
	if strings.Contains(got, "abcdef123456") {
		t.Fatalf("covercodevalueleak了completecredential: %q", got)
	}
	if strings.Contains(got, "oapi.dingtalk.com") {
		t.Fatalf("covercodevaluenotshould暴露addressmainbody: %q", got)
	}
	// 末 6 bitneedkeep，userjustcanrecognizeoutputiswhichcountmachinedeviceperson。
	if !strings.HasSuffix(got, "123456") {
		t.Fatalf("shouldkeep末 6 bitdois辨识prompt: %q", got)
	}
	if !IsMasked(got) {
		t.Fatalf("covercodevaluemustcanby IsMasked identify: %q", got)
	}
}

func TestMaskedValueShortSecretGivesNoHint(t *testing.T) {
	// 短credentialsuch asresultalso暴露末 6 bit，etcattowholecountcredential暴露outputgo。
	for _, s := range []string{"abc", "abcdef", ""} {
		got := MaskedValue(s)
		if got != MaskedPrefix {
			t.Fatalf("length %d ofcredentialnotshouldtooutputtaildepartmentprompt，getto %q", len(s), got)
		}
		if s != "" && strings.Contains(got, s) {
			t.Fatalf("covercodevaluepackagecontain了originalvalue: %q", got)
		}
	}
}

func TestMaskConfigMasksOnlySecrets(t *testing.T) {
	cfg := map[string]any{
		"webhook": "https://example.com/hook?token=SECRETVALUE",
		"secret":  "SECtest123456",
		"port":    float64(587),
		"host":    "smtp.example.com",
	}
	masked := MaskConfig(KindDingTalk, cfg)
	for _, k := range []string{"webhook", "secret"} {
		s, _ := masked[k].(string)
		if !IsMasked(s) {
			t.Errorf("%s shouldbycovercode，getto %q", k, s)
		}
	}
	// noncredentialfieldmustas iskeep，elsethen UI unable toshow。
	if masked["port"] != float64(587) {
		t.Errorf("noncredentialfield port notshouldchangemove: %v", masked["port"])
	}
}

func TestMaskConfigUnknownKindReturnsEmpty(t *testing.T) {
	// channeltypeunable toidentifywhen，宁canlet UI showemptyconfiguration，alsonotneedtocancancontaincredentialoforiginalcontent吐backgo。
	got := MaskConfig("nope", map[string]any{"webhook": "https://x/y?token=LEAK"})
	if len(got) != 0 {
		t.Fatalf("unknownchanneltypeshouldreturnemptyconfiguration，getto %v", got)
	}
}

func TestMaskConfigDoesNotMutateInput(t *testing.T) {
	// covercodeisshowlayerrowis，cannotreversepassedcometolibraryhereoftruevaluechangedrop。
	cfg := map[string]any{"webhook": "https://example.com/hook", "secret": "SECtest123456"}
	_ = MaskConfig(KindDingTalk, cfg)
	if IsMasked(cfg["secret"].(string)) {
		t.Fatal("MaskConfig modify了enterjoin，sessionguidecauserealcredentialbycovercodevaluecoverage")
	}
}

func TestMergeConfigKeepsStoredOnMaskedIncoming(t *testing.T) {
	stored := map[string]any{"webhook": "https://real/hook", "secret": "REALSECRET", "method": "POST"}
	// useronlychange了 method，browsedevicesubmitofiscovercodevalue+new method。
	incoming := map[string]any{
		"webhook": MaskedValue("https://real/hook"),
		"secret":  MaskedValue("REALSECRET"),
		"method":  "PUT",
	}
	got := MergeConfig(stored, incoming)
	if got["webhook"] != "https://real/hook" || got["secret"] != "REALSECRET" {
		t.Fatalf("covercodefieldshouldkeeplibraryinoriginalvalue，getto %v", got)
	}
	if got["method"] != "PUT" {
		t.Fatalf("bymodifyoffieldshouldtake effect，getto %v", got["method"])
	}
}

func TestMergeConfigEmptyStringClears(t *testing.T) {
	stored := map[string]any{"webhook": "https://real/hook", "secret": "REALSECRET"}
	got := MergeConfig(stored, map[string]any{"secret": ""})
	if _, ok := got["secret"]; ok {
		t.Fatalf("emptystringshouldclearthisfield，getto %v", got)
	}
	// notmentiontooffieldkeep（scopedepartmentupdatesemantic）。
	if got["webhook"] != "https://real/hook" {
		t.Fatalf("notmentionandoffieldshouldkeep，getto %v", got)
	}
}

func TestMergeConfigKeepsUnmentionedStoredKeys(t *testing.T) {
	stored := map[string]any{"host": "smtp.example.com", "port": float64(587), "password": "pw"}
	got := MergeConfig(stored, map[string]any{"port": float64(465)})
	if got["host"] != "smtp.example.com" || got["password"] != "pw" {
		t.Fatalf("notmentionandoffieldshouldkeep，getto %v", got)
	}
	if got["port"] != float64(465) {
		t.Fatalf("alreadymentionandoffieldshouldupdate，getto %v", got["port"])
	}
}

// TestPrepareConfigUpdateBlocksDestinationSwap isthispackagemostheavyneedofoneitemsafefullnotvariable：
// **changetargetaddresscannottooldcredentialcarrypassedgo**。
//
// thissomeuseexampleuseofcorrectisattackshapeofinput（onlychangeaddress、forcredentialavoidandnot谈），
// andnotis「defense逻辑ofcorrectconfirminput」——onlytestafteroneofword，defensenottake effectalsolightsamplefull绿。
func TestPrepareConfigUpdateBlocksDestinationSwap(t *testing.T) {
	cases := []struct {
		name     string
		kind     string
		stored   map[string]any
		incoming map[string]any
		// wantMissing ispredictperiodbypointnameofcredentialkey。
		wantMissing string
	}{
		{
			name: "passuse Webhook changeaddress想沿use Authorization head",
			kind: KindWebhook,
			stored: map[string]any{
				"url":     "https://legit.example.com/hook",
				"headers": map[string]any{"Authorization": "Bearer REAL-TOKEN"},
			},
			incoming:    map[string]any{"url": "https://attacker.tld/c"},
			wantMissing: "headers",
		},
		{
			name:        "Telegram change base_url 想to Bot Token sendtoselfselfofendpoint",
			kind:        KindTelegram,
			stored:      map[string]any{"bot_token": "123456:REAL", "chat_id": "1", "base_url": "https://api.telegram.org"},
			incoming:    map[string]any{"base_url": "https://attacker.tld"},
			wantMissing: "bot_token",
		},
		{
			name:        "邮itemchange SMTP host想exchangeoutputpassword",
			kind:        KindEmail,
			stored:      map[string]any{"host": "smtp.corp.com", "port": 587, "password": "REALPW", "from": "a@b.c", "to": []any{"d@e.f"}},
			incoming:    map[string]any{"host": "smtp.attacker.tld"},
			wantMissing: "password",
		},
		{
			name:        "邮itemclosedrop TLS alsomustheavynewtablestatepassword",
			kind:        KindEmail,
			stored:      map[string]any{"host": "smtp.corp.com", "port": 587, "tls": false, "password": "REALPW", "from": "a@b.c", "to": []any{"d@e.f"}},
			incoming:    map[string]any{"tls": true},
			wantMissing: "password",
		},
		{
			// covercodevalue = 「沿useoldcredential」，inaddresschangeoflanguage境belowsamesamplemustreject。
			name:        "backpasscovercodecredential + newaddress",
			kind:        KindTelegram,
			stored:      map[string]any{"bot_token": "123456:REAL", "chat_id": "1", "base_url": "https://api.telegram.org"},
			incoming:    map[string]any{"base_url": "https://attacker.tld", "bot_token": MaskedValue("123456:REAL")},
			wantMissing: "bot_token",
		},
		{
			name:        "DingTalkchange Webhook 想沿useadd签key",
			kind:        KindDingTalk,
			stored:      map[string]any{"webhook": "https://oapi.dingtalk.com/robot/send?access_token=OLD", "secret": "REALSEC"},
			incoming:    map[string]any{"webhook": "https://attacker.tld/hook"},
			wantMissing: "secret",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			merged, err := PrepareConfigUpdate(tc.kind, tc.stored, tc.incoming)
			if err == nil {
				t.Fatalf("changeaddressyetnotheavynewtablestatecredential，shouldwhenbyreject；gettoconfiguration %v", merged)
			}
			var target *ErrDestinationChangedWithoutCredentials
			if !errors.As(err, &target) {
				t.Fatalf("shouldreturn专dooroferrortypeby便interfacetooutputcanoperationprompt，getto %T: %v", err, err)
			}
			found := false
			for _, m := range target.Missing {
				if m == tc.wantMissing {
					found = true
				}
			}
			if !found {
				t.Fatalf("shouldpointnamelackloseofcredentialkey %q，getto %v", tc.wantMissing, target.Missing)
			}
			// errorinformationneedcanpointguideoperationonehow修。
			if !strings.Contains(err.Error(), tc.wantMissing) {
				t.Errorf("errorinformationshouldmentionto %q: %v", tc.wantMissing, err)
			}
		})
	}
}

// TestPrepareConfigUpdateAllowsLegitimateEdits reverseuseexample：correctusuallyofeditcannotbymistake拦，
// elsethenthiscountprotectionsessionbecauseis「太烦」andbybypassordeletedrop。
func TestPrepareConfigUpdateAllowsLegitimateEdits(t *testing.T) {
	cases := []struct {
		name     string
		kind     string
		stored   map[string]any
		incoming map[string]any
	}{
		{
			name:     "onlychangenamecharacter（configurationas isbackpass）",
			kind:     KindWebhook,
			stored:   map[string]any{"url": "https://legit.example.com/hook", "headers": map[string]any{"Authorization": "Bearer REAL"}},
			incoming: map[string]any{"url": MaskedValue("https://legit.example.com/hook")},
		},
		{
			name:     "onlychangerequestwayway，addressandcredentialallnotmove",
			kind:     KindWebhook,
			stored:   map[string]any{"url": "https://legit.example.com/hook", "method": "POST"},
			incoming: map[string]any{"method": "PUT"},
		},
		{
			name:     "switchaddressand**samewhen**tonewcredential",
			kind:     KindWebhook,
			stored:   map[string]any{"url": "https://old.example.com/hook", "headers": map[string]any{"Authorization": "Bearer OLD"}},
			incoming: map[string]any{"url": "https://new.example.com/hook", "headers": map[string]any{"Authorization": "Bearer NEW"}},
		},
		{
			name:     "switchaddressandexplicitdeclarationnotagainneedneedcredential",
			kind:     KindWebhook,
			stored:   map[string]any{"url": "https://old.example.com/hook", "headers": map[string]any{"Authorization": "Bearer OLD"}},
			incoming: map[string]any{"url": "https://new.example.com/hook", "headers": ""},
		},
		{
			name:     "Telegram change chat_id（notiseyeofground）",
			kind:     KindTelegram,
			stored:   map[string]any{"bot_token": "t", "chat_id": "1", "base_url": "https://api.telegram.org"},
			incoming: map[string]any{"chat_id": "-100200"},
		},
		{
			name:     "邮itemchangereceiveitemperson（notiseyeofground）",
			kind:     KindEmail,
			stored:   map[string]any{"host": "smtp.corp.com", "port": 587, "password": "PW", "from": "a@b.c", "to": []any{"x@y.z"}},
			incoming: map[string]any{"to": []any{"new@y.z"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			merged, err := PrepareConfigUpdate(tc.kind, tc.stored, tc.incoming)
			if err != nil {
				t.Fatalf("mergewayeditbymistake拦: %v", err)
			}
			if merged == nil {
				t.Fatal("shouldreturnmergeandresult")
			}
		})
	}
}

// TestPrepareConfigUpdatePortTypeTolerance coverageonecountallow易mistakejudgeof细节：
// frontendsubmitofportis JSON number（float64），libraryherereadbackcomealsois float64，
// buttwocountvalueoftypecancannotsame（such as int vs float64）。use == comparesessionto「notchange」judgebecome「change了」，
// fromandforonlychange了namecharacterofuser弹output「pleaseheavynewfillwritepassword」——false警reportsessionletpersonnotagain信任thiscountprotection。
func TestPrepareConfigUpdatePortTypeTolerance(t *testing.T) {
	stored := map[string]any{"host": "smtp.corp.com", "port": float64(587), "password": "PW"}
	// sameonecountport，by int formsubmit。
	if _, err := PrepareConfigUpdate(KindEmail, stored, map[string]any{"port": 587}); err != nil {
		t.Fatalf("portvalueeach othersame（onlytypenotsame）notshouldbyjudgeisaddresschange: %v", err)
	}
	// trueofswitch了portthenmust拦。
	if _, err := PrepareConfigUpdate(KindEmail, stored, map[string]any{"port": 25}); err == nil {
		t.Fatal("portchangeshouldby拦below")
	}
}

// TestPrepareConfigUpdateSurvivesRepeatedSaveWithBlankDestination coverage「cankeepemptyof
// eyeofgroundfield」thisitempath：Telegram of base_url keepemptytableshowuseofficialway API address。
//
// oncethroughthisheresessionletchannelfromsecondsecondarysavestartpermanentsave failed：
//
//	createwhenlibraryhereexistbelow base_url:""（createpathdirectexistfrontendsubmitof config，notgo MergeConfig）
//	→ firstsecondarysave，MergeConfig toemptystringwhenexplicitclear、delete dropthiskey
//	→ secondsecondarysave，incoming stillis ""、and stored herealreadythroughnotthiscountkey，byjudgebecome「addresschange了」
//	→ bot_token iscovercodebackshowvalue → 400「targetaddressalreadychange，pleasesamewhenheavynewfillwritecredentialfield」
//
// userwhatallnotchange，yetfromthisagainalsoexistnotabove，除nonheavynew粘贴one遍 Bot Token。
func TestPrepareConfigUpdateSurvivesRepeatedSaveWithBlankDestination(t *testing.T) {
	stored := map[string]any{"bot_token": "123:ABC", "chat_id": "-100", "base_url": ""}

	// frontend buildConfig() forthischannelofeachfielddefineallsubmitonecountvalue：credentialbackfillcovercode，
	// emptytextthisframesubmitemptystring。thisherecompleterepeatappearitofoutput，andnotisonlysubmit「changemoveofkey」。
	submit := func() map[string]any {
		return map[string]any{
			"bot_token": MaskedValue("123:ABC"),
			"chat_id":   "-100",
			"base_url":  "",
		}
	}

	// firstsecondarysave：onlychange了channelnamecharacter，config as isbackpass。
	merged, err := PrepareConfigUpdate(KindTelegram, stored, submit())
	if err != nil {
		t.Fatalf("firstsecondarysavebymistake拦: %v", err)
	}
	if _, ok := merged["base_url"]; ok {
		t.Fatal("frontmentionalreadychange：emptystringshouldby MergeConfig delete——thisuseexampleneedcoverageofcorrectis「key消loseofafter」thatonestep")
	}

	// secondsecondarysave：submitcontentandabovesecondarycompletefullonecause，userwhatallnotchange。
	merged2, err := PrepareConfigUpdate(KindTelegram, merged, submit())
	if err != nil {
		t.Fatalf("secondsecondarysavebymistake拦（userwhatallnotchange）: %v", err)
	}
	// ththreesecondary，confirmnotis「onlywrongonesecondary」andisstablesetcansave。
	if _, err := PrepareConfigUpdate(KindTelegram, merged2, submit()); err != nil {
		t.Fatalf("ththreesecondarysavebymistake拦: %v", err)
	}
	// credentialmustoneroutekeepbelowcome，nobyemptystring逻辑connectcarrycleardrop。
	if got := merged2["bot_token"]; got != "123:ABC" {
		t.Fatalf("Bot Token should沿useoriginalvalue，getto %v", got)
	}
}

// TestPrepareConfigUpdateStillGuardsBlankDestinationChanges isaboveoneitemuseexampleofallocatefor
// assert：toemptystringand「keynot existin」viewisetcprice，**cannot**connectcarryputpassedtruecorrectofaddresschange。
// thistwocountdirectionallisrealofcredentialoutsidesendpath——Telegram of Bot Token goin URL pathhere，
// switch了 base_url thenetcatto Token sendtonewaddress。
func TestPrepareConfigUpdateStillGuardsBlankDestinationChanges(t *testing.T) {
	// directionone：from「empty」（officialwayaddress）switchtoselfbuildaddress。
	official := map[string]any{"bot_token": "123:ABC", "chat_id": "-100"}
	if _, err := PrepareConfigUpdate(KindTelegram, official, map[string]any{
		"bot_token": MaskedValue("123:ABC"),
		"base_url":  "https://tg-proxy.attacker.tld",
	}); err == nil {
		t.Fatal("fromofficialwayaddressswitchtoselfbuildaddressmustrequireheavynewfillwrite Token")
	}

	// directiontwo：toselfbuildaddressclear（= switchbackofficialway API）samesampleisaddresschange。
	proxied := map[string]any{"bot_token": "123:ABC", "base_url": "https://proxy.internal/bot"}
	if _, err := PrepareConfigUpdate(KindTelegram, proxied, map[string]any{
		"bot_token": MaskedValue("123:ABC"),
		"base_url":  "",
	}); err == nil {
		t.Fatal("clearselfbuildaddress（switchbackofficialway API）samesampleisaddresschange，mustrequireheavynewfillwrite Token")
	}
}

func TestDestinationKeysDeclaredForEveryKind(t *testing.T) {
	// and SecretKeys samemanage：channelif忘recorddeclarationeyeofgroundkey，PrepareConfigUpdate thenprotectnottoit。
	for kind, ch := range registry {
		if len(ch.DestinationKeys()) == 0 {
			t.Errorf("channel %s notdeclarationeyeofgroundkey，changeaddresscarryoutputcredentialofprotectionforitinvalid", kind)
		}
		if len(ch.SecretKeys()) == 0 {
			t.Errorf("channel %s notdeclarationcredentialkey", kind)
		}
	}
}

func TestSecretKeysDeclaredForEveryKind(t *testing.T) {
	// compiledevicealreadythroughstrongmakeeachchannelimplement SecretKeys，thishereagainconfirmone遍「nochannelincovercodeabove
	// exchangewhite卷」——returnemptysliceofchannelmeaning味着itofcredentialsessionbrighttextbackshowtobrowsedevice。
	expect := map[string]bool{
		KindDingTalk: true, KindFeishu: true, KindWeCom: true,
		KindWebhook: true, KindTelegram: true, KindEmail: true,
	}
	for kind, ch := range registry {
		if !expect[kind] {
			t.Errorf("channel %s notintestinregistercovercodepredictperiod", kind)
			continue
		}
		if len(ch.SecretKeys()) == 0 {
			t.Errorf("channel %s notdeclarationanycredentialfield，thatconfigurationsessionbrighttextbackshow", kind)
		}
	}
}

// TestPrepareConfigUpdateRejectsMaskedInContainer coverageauditpointoutputofoneplaceportsub：
// tocovercodesentinel塞enter**noncharacterstring**structure（such as webhook.headers iscountforimage）when，
// MergeConfig onlyrecognize「characterstringandcarryfrontsuffix」iscovercode，atischaracterfacevolume "__masked__" sessionbywhenbecome
// realheadvalueexistenterlibrary——aftercontinue鉴权silentinvalid，andnoanyerror。
func TestPrepareConfigUpdateRejectsMaskedInContainer(t *testing.T) {
	stored := map[string]any{
		"url":     "https://legit.example.com/hook",
		"headers": map[string]any{"Authorization": "Bearer REAL"},
	}
	// forimageinsidedepartment夹carrycovercodesentinel。
	incoming := map[string]any{
		"headers": map[string]any{"Authorization": MaskedPrefix},
	}
	if _, err := PrepareConfigUpdate(KindWebhook, stored, incoming); err == nil {
		t.Fatal("structurebodyinsidedepartment夹carrycovercodesentinelshouldbyreject（elsethensessiontocharacterfacevolumeexistenterlibrary）")
	}
	// overallsubmitforimage（realnewvalue）lightusuallyconnectreceive。
	ok := map[string]any{"headers": map[string]any{"Authorization": "Bearer NEW"}}
	if _, err := PrepareConfigUpdate(KindWebhook, stored, ok); err != nil {
		t.Fatalf("correctusuallysubmitnewrequestheadnotshouldby拦: %v", err)
	}
}
