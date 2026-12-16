package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// thisfilecoverage doJSON of HTTP layererrordividelevel。
//
// iswhatneedsinglealonetest：eachchannel适allocatedeviceonly管platformselfselfofbusinesserrorcode（DingTalk errcode、
// Feishu code、Telegram ok field），and**HTTP layer**ofdividelevelis doJSON systemonedoof，
// twooneistwowaystandaloneof防thread。少了thisway，onecountreturn 503 ofinconvertnetclosesessionbywhenbecomepermanentfailed、
// directgive upretry；andonecount 403 sessionbywhenbecomecanretry、whitewhiteexitavoidthreeround。

func replyServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDoJSONClassifiesHTTPStatus(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		permanent bool
	}{
		{"200 successnotcalculateerror", 200, false},
		{"429 limitflowcanretry", 429, false},
		{"408 requesttimeoutcanretry", 408, false},
		{"500 serviceenderrorcanretry", 500, false},
		{"502 netcloseerrorcanretry", 502, false},
		{"503 servicenotcanusecanretry", 503, false},
		{"400 invalid parameterpermanentfailed", 400, true},
		{"401 鉴权failedpermanentfailed", 401, true},
		{"403 prohibitaccesspermanentfailed", 403, true},
		{"404 addressnot existinpermanentfailed", 404, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := replyServer(t, tc.status, `{"detail":"upstream says no"}`)
			_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
			if tc.status < 300 {
				if err != nil {
					t.Fatalf("2xx notshoulderror: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("non 2xx shoulderror")
			}
			if got := IsPermanent(err); got != tc.permanent {
				t.Fatalf("HTTP %d of permanent determineerror：expect %v getto %v (%v)",
					tc.status, tc.permanent, got, err)
			}
			// statuscodemustappearinerrorhere，elsethenusernofromjudgmentisselfselfallocatewrong了stillisforendhang了。
			// assertcountcharacterandnotis Go of英text StatusText：thispackageoftext案isintextof
			// （anditemeyethatitsomeonecause），countcharacterjustislanguagenoclose、canstablesetassertofsome。
			if !strings.Contains(err.Error(), strconv.Itoa(tc.status)) {
				t.Errorf("errorinformationshouldcarryabove HTTP statuscode %d，getto %v", tc.status, err)
			}
		})
	}
}

// TestDoJSONIncludesResponseSnippet coverage snippet：forendreturnoferrorinstructionneedcarrybackcome，
// elsethenuseronlyknow「failed了」，unknownwayforendiswhatreject。
func TestDoJSONIncludesResponseSnippet(t *testing.T) {
	srv := replyServer(t, 400, `{"error":"invalid webhook token"}`)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("shoulderror")
	}
	if !strings.Contains(err.Error(), "invalid webhook token") {
		t.Errorf("errorinformationshouldcarrybackforendofinstruction，getto %v", err)
	}
}

// TestDoJSONSnippetIsSingleLineAndBounded constraint snippet ofshapestate：
// itforendresponsesessionas isenter last_error columnandfrontendtableframe，multiplerow/exceedlongsessionbreakarrangeversionandpayload。
func TestDoJSONSnippetIsSingleLineAndBounded(t *testing.T) {
	// carryswitchrow、maketable符and 5000 characterexceedlongcontentofresponse。
	long := strings.Repeat("x", 5000)
	srv := replyServer(t, 500, "line1\nline2\r\n\tline3 "+long)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("shoulderror")
	}
	msg := err.Error()
	if strings.ContainsAny(msg, "\r\n\t") {
		t.Errorf("errorinformationshouldcompressbecomesinglerow，getto %q", msg)
	}
	// snippet limit 200 character + solidsetfrontsuffix，totalvolumemust远smallatoriginalresponse。
	if len(msg) > 400 {
		t.Errorf("errorinformationpassedlong（%d byte），shouldby snippet truncate: %q", len(msg), msg)
	}
}

// TestDoJSONRejectsOversizedResponse confirmreadhavelimit：forendexceptionreturnexceedbigcontentwhen
// cannottowholecountresponsereadenterinsideexist（deliveryhistoryhereeachoneitemallsessionexistoneportion last_error）。
func TestDoJSONRejectsOversizedResponse(t *testing.T) {
	huge := strings.Repeat("A", 1<<20) // 1 MiB
	srv := replyServer(t, 400, huge)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("shoulderror")
	}
	if len(err.Error()) > 400 {
		t.Errorf("exceedbigresponseshouldbylimitlongreadandtruncate，errorinformationlength %d", len(err.Error()))
	}
}
