package notify

import "testing"

func TestParseFilterMalformedFallsBackToMatchAll(t *testing.T) {
	// 畸shape JSON、emptyinput、typenotforoffield——allmustexittransformiszerovalue Filter，
	// i.e.「notpassedfilter」。thisitemnotvariableis「宁canmultiplepushnotcan漏push」offallpoint：
	// one旦thisherechangebecomeerroror半parse，userallocatewrongonecountcharacterthensessionsilentlosedropallhighdangerpassknow。
	cases := []struct {
		name string
		raw  string
	}{
		{"emptyinput", ""},
		{"nonway JSON", `{not json`},
		{"truncateof JSON", `{"min_severity":`},
		{"typenotmatch", `{"min_severity": 123, "task_ids": "abc"}`},
		{"toplayeriscountgroup", `[1,2,3]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := ParseFilter([]byte(tc.raw))
			if f.MinSeverity != "" || len(f.TaskIDs) != 0 || len(f.AssetIDs) != 0 {
				t.Fatalf("畸shapeconfigurationshouldexittransformiszerovalue Filter，getto %+v", f)
			}
			// zerovalue Filter musthitarbitraryevent。
			ev := Snapshot{Kind: EventFindingCreated, Severity: "low", VulnClass: "XSS"}
			if !Match(f, ev) {
				t.Fatal("zerovalue Filter shouldhitallevent")
			}
		})
	}
}

func TestMatchSeverityThreshold(t *testing.T) {
	ev := func(sev string) Snapshot {
		return Snapshot{Kind: EventFindingCreated, Severity: sev}
	}
	cases := []struct {
		min    string
		sev    string
		expect bool
	}{
		{"", "low", true},
		{"", "critical", true},
		{"high", "critical", true},
		{"high", "high", true},
		{"high", "medium", false},
		{"high", "low", false},
		{"critical", "high", false},
		{"critical", "critical", true},
		// unknownleveldo notsequencecountis 0，shouldbyanynonemptythreshold挡住（exist疑whennotpush）。
		{"low", "", false},
		{"low", "unknown", false},
		{"", "", true},
	}
	for _, tc := range cases {
		got := Match(Filter{MinSeverity: tc.min}, ev(tc.sev))
		if got != tc.expect {
			t.Errorf("min=%q sev=%q: expect %v getto %v", tc.min, tc.sev, tc.expect, got)
		}
	}
}

func TestMatchScopeRestrictions(t *testing.T) {
	ev := Snapshot{
		Kind:      EventFindingCreated,
		Severity:  "high",
		TaskID:    7,
		AssetIDs:  []int64{10, 20},
		VulnClass: "SQLinjection",
	}
	cases := []struct {
		name   string
		filter Filter
		expect bool
	}{
		{"emptyscope=notlimit", Filter{}, true},
		{"taskhit", Filter{TaskIDs: []int64{7}}, true},
		{"tasknothit", Filter{TaskIDs: []int64{8}}, false},
		{"taskmultipleselectcontainhit", Filter{TaskIDs: []int64{8, 7}}, true},
		{"assethaveexchangecollect", Filter{AssetIDs: []int64{20, 99}}, true},
		{"assetnoexchangecollect", Filter{AssetIDs: []int64{99}}, false},
		{"taskandassetsamewhenhit", Filter{TaskIDs: []int64{7}, AssetIDs: []int64{10}}, true},
		{"taskhitbutassetnothit", Filter{TaskIDs: []int64{7}, AssetIDs: []int64{99}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Match(tc.filter, ev); got != tc.expect {
				t.Errorf("expect %v getto %v", tc.expect, got)
			}
		})
	}
}

func TestMatchVulnClassKeywords(t *testing.T) {
	ev := func(class string) Snapshot {
		return Snapshot{Kind: EventFindingCreated, Severity: "high", VulnClass: class}
	}
	cases := []struct {
		name   string
		filter Filter
		class  string
		expect bool
	}{
		{"include isempty=fullreceive", Filter{}, "arbitrarytype", true},
		{"include hit", Filter{VulnClassInclude: []string{"SQL"}}, "SQLinjection", true},
		{"include nothit", Filter{VulnClassInclude: []string{"commandexecution"}}, "SQLinjection", false},
		{"include multipleword任onehit", Filter{VulnClassInclude: []string{"commandexecution", "SQL"}}, "SQLinjection", true},
		{"sizewritenotsensitive", Filter{VulnClassInclude: []string{"sql"}}, "SQLinjection", true},
		{"exclude hiti.e.exclude", Filter{VulnClassExclude: []string{"informationleak"}}, "informationleak", false},
		{"exclude nothitthenputrow", Filter{VulnClassExclude: []string{"informationleak"}}, "SQLinjection", true},
		// excludeexcellentfirstatpackagecontain：samewhenhitwhenshouldwhenoutputscope。
		{"excludeexcellentfirstatpackagecontain", Filter{
			VulnClassInclude: []string{"SQL"},
			VulnClassExclude: []string{"injection"},
		}, "SQLinjection", false},
		// pureemptywhiteclosekeywordshouldbyignore，elsethensessionexittransformbecome「matchallcontainemptyframeofcharacterstring」。
		{"emptywhiteclosekeywordbyignore", Filter{VulnClassInclude: []string{"", "  "}}, "SQLinjection", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Match(tc.filter, ev(tc.class)); got != tc.expect {
				t.Errorf("expect %v getto %v", tc.expect, got)
			}
		})
	}
}

func TestMatchStatusChangeRequiresOptIn(t *testing.T) {
	ev := Snapshot{Kind: EventFindingStatusChanged, Severity: "critical", FromStatus: "pending", ToStatus: "fixed"}
	// defaultclose：absolutelybigmultiplecountperson说of「pushvulnerability」pointdiscoverynewvulnerability，notisstatusflow水账。
	if Match(Filter{MinSeverity: "low"}, ev) {
		t.Fatal("statuschangeeventinnotopenstartwhenshouldbyskippassed")
	}
	if !Match(Filter{OnStatusChange: true}, ev) {
		t.Fatal("openstart on_status_change afterstatuschangeeventshouldhit")
	}
	// createeventnotreceive on_status_change affect。
	created := Snapshot{Kind: EventFindingCreated, Severity: "critical"}
	if !Match(Filter{MinSeverity: "low"}, created) {
		t.Fatal("createeventnotshoulddependency on_status_change")
	}
}
