package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/notify"
)

// thisfilecoveragepushfeatureofendtoendrowis：vulnerabilityfalllibrary → event → dividesend → truesend HTTP。
//
// onecountsafefullaboveof注meaningpoint：thissomeuseexample**notcallfullscopeof Notifier.step()**，onlyforselfselfcreateof
// channelcall stepRealtime/stepDigest。reasonis step() session遍历libraryhereallenablechannel——
// inonecountalreadyallocate好realDingTalk/企微machinedevicepersonofopensendlibraryaboveruntest，fullscope step sessiontotestperiodtime
// generateofvulnerabilitytruepushtothatsome群here。one by onechannelcalltoaffectfacestrictlimitintestselfbuildoffalsereceiveendabove。
//
// clean：useexampleendwhendeletedropthisuseexamplegenerateofevent（levelconnectdeletedelivery）andchannel，nottorealchannelkeep积compress。
//
// assertport径：stepRealtime/stepDigest notreturnvalue、insidedepartmentrecordlog，thereforethishereassertofis
// **can观testofexternalrowis**（falsereceiveendreceiveto了what、deliveryrowfalltowhatstatus），andnotisfunctioncountof
// returnvalue——thiscompareforreturnvaluehit桩moreclose torealcallpath。

// notifyFixture isthisfileuseexampleofpublictotalinstallset。
type notifyFixture struct {
	s       *Server
	pg      *db.DB
	request func(method, path, body string) *httptest.ResponseRecorder
	n       *Notifier
	// selfbuildof task/exploration：useexampletovulnerabilityrecordtothishere，rather thanituseexampleofdata隔离。
	taskID int64
	expID  int64
	// cleanupMark ofaftergenerateofeventincleanwhenoneanddelete。
	cleanupMark int64
}

func newNotifyFixture(t *testing.T) *notifyFixture {
	t.Helper()
	// thisfileofallfalsereceiveendallrunin 127.0.0.1 above，anddeliverydefaultreject环backaddress
	// （防 SSRF hittosamemachineserviceand云元data）。testexplicitopenthiscountopenclose；
	// 守卫「defaultreject」ofrowisby notify packageof ssrf_test.go coverage。
	t.Setenv(notify.AllowLocalTargetsEnv, "1")
	s, _, request := trafficEvidenceServer(t)
	pg := s.m.pg

	// selfbuildonecount task：totalenjoyinstallset trafficEvidenceServer buildof task getnotto exploration id，
	// andrecordvulnerabilitymustmentionsupplyit。
	task, err := s.m.CreateTask("passknowpushtest", "pushrowisverify", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	taskID, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pg.Exec(`DELETE FROM tasks WHERE id=$1`, taskID) })

	var mark int64
	if err := pg.QueryRow(`SELECT COALESCE(max(id),0) FROM notification_events`).Scan(&mark); err != nil {
		t.Fatal(err)
	}
	// letinstallsetselfbecome闭环：tobuild fixture offrontthenexistinofeventonesecondaryabilitymarkisalreadydividesend。
	//
	// iswhatmustdo：FanOutPendingEvents is**fullscope**of，sessiontolibraryhereallnotdividesendevent
	// displayopentoallmatchchannelabove。andtotalenjoyinstallset trafficEvidenceServer selfselfthensessionrecordoneitemvulnerability
	// （correctisitreturnofthatcountinitial finding），thatituseexamplealsocancanhave残keep。not隔离ofword，
	// thissome杂散eventsessionbydividesendtothisuseexampleofchannelabove，let「shouldhave N itemdelivery」thisclassassert
	// whenforwhenwrong——andandwrongwaygetdecideatuseexampleexecutionsmoothsequence，comparedirectfailedmore难check。
	if _, err := pg.Exec(`UPDATE notification_events SET fanned_out = true WHERE id <= $1 AND NOT fanned_out`, mark); err != nil {
		t.Fatal(err)
	}

	f := &notifyFixture{s: s, pg: pg, request: request, n: newNotifier(s), taskID: taskID, expID: task.ExpID, cleanupMark: mark}
	t.Cleanup(func() {
		if _, err := pg.Exec(`DELETE FROM notification_events WHERE id > $1`, f.cleanupMark); err != nil {
			t.Logf("cleanpassknoweventfailed: %v", err)
		}
	})
	// totalopenclosemustisopenof（thatituseexamplecancanclosepassedit）。
	if err := pg.SetBool(settingNotifyEnabled, true); err != nil {
		t.Fatal(err)
	}
	return f
}

// record gorealofevidencewriteenterpathfalloneitemvulnerability，return finding id。
// thisitemroutesessionin**sameonetransaction**hereregisterpushevent——correctisthisfeatureofhangpoint。
func (f *notifyFixture) record(t *testing.T, vulnclass, severity string) int64 {
	t.Helper()
	out, err := f.s.evidenceStore().Record(context.Background(), db.RecordFindingInput{
		TaskID:        f.taskID,
		ExplorationID: f.expID,
		Worker:        "test",
		VulnClass:     vulnclass,
		Name:          vulnclass,
		Severity:      severity,
		Summary:       vulnclass + " ofsummary",
		Evidence:      "poc",
	}, nil)
	if err != nil {
		t.Fatalf("recordvulnerabilityfailed: %v", err)
	}
	return out.FindingID
}

// channel readbackchannelconfiguration（supplyone by onechannelcall stepX useuse）。
func (f *notifyFixture) channel(t *testing.T, id int64) *db.NotificationChannel {
	t.Helper()
	ch, err := f.pg.NotificationChannelByID(context.Background(), id)
	if err != nil {
		t.Fatalf("readchannelfailed: %v", err)
	}
	return ch
}

// deliver dividesendeventandonlyforpointsetchannelrunonerounddelivery。
func (f *notifyFixture) deliver(t *testing.T, chID int64, baseURL string) {
	t.Helper()
	ctx := context.Background()
	if _, _, err := f.pg.FanOutPendingEvents(ctx, 500); err != nil {
		t.Fatalf("dividesendfailed: %v", err)
	}
	f.n.stepRealtime(ctx, f.channel(t, chID), 50, baseURL)
}

// createChannel passpassed HTTP interfacebuildchannel，smoothcarrycoverageinterfaceitselfofcheckpath。
func (f *notifyFixture) createChannel(t *testing.T, payload map[string]any) int64 {
	t.Helper()
	raw, _ := json.Marshal(payload)
	r := f.request("POST", "/api/notify/channels", string(raw))
	if r.Code != 200 {
		t.Fatalf("buildchannelfailed %d: %s", r.Code, r.Body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &res); err != nil || res.ID == 0 {
		t.Fatalf("buildchannelreturnexception: %s (%v)", r.Body, err)
	}
	t.Cleanup(func() { f.pg.Exec(`DELETE FROM notification_channels WHERE id=$1`, res.ID) })
	return res.ID
}

// fakeWebhook isrecordreceivetoofrequestbodyoffalsereceiveend。
type fakeWebhook struct {
	*httptest.Server
	mu     sync.Mutex
	bodies []map[string]any
}

func newFakeWebhook(t *testing.T) *fakeWebhook {
	t.Helper()
	f := &fakeWebhook{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		f.bodies = append(f.bodies, body)
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeWebhook) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.bodies)
}

func (f *fakeWebhook) body(t *testing.T, i int) map[string]any {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if i >= len(f.bodies) {
		t.Fatalf("falsereceiveendonlyreceiveto %d itemrequest，getnottoth %d item", len(f.bodies), i)
	}
	return f.bodies[i]
}

func (f *fakeWebhook) last(t *testing.T) map[string]any {
	t.Helper()
	if f.count() == 0 {
		t.Fatal("falsereceiveendnoreceivetoanyrequest")
	}
	return f.body(t, f.count()-1)
}

// markdownText fromrequestbodyheregetoutputbody，compatibleeach家offieldname差异：
// DingTalk markdown use `text`、ActionCard use `text`、enterprise微信 markdown use `content`。
func markdownText(t *testing.T, body map[string]any) string {
	t.Helper()
	for _, key := range []string{"markdown", "actionCard"} {
		section, ok := body[key].(map[string]any)
		if !ok {
			continue
		}
		for _, field := range []string{"text", "content"} {
			if s, ok := section[field].(string); ok && s != "" {
				return s
			}
		}
	}
	t.Fatalf("requestbodyherenocanidentifyofbody: %v", body)
	return ""
}

// agePendingBatch tothischannelofwaitsenddelivery催老，useattestsummarybatchtoperiod。
func (f *notifyFixture) agePendingBatch(t *testing.T, chID int64) {
	t.Helper()
	if _, err := f.pg.Exec(`UPDATE notification_deliveries SET created_at = now() - interval '2 hours'
WHERE channel_id=$1 AND state=$2`, chID, db.NotifyStatePending); err != nil {
		t.Fatal(err)
	}
}

func TestNotifyEndToEndRealtimeDelivery(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "real-timepush",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
	})
	f.record(t, "SQLinjection", "high")
	f.deliver(t, chID, "")

	if hook.count() != 1 {
		t.Fatalf("shouldsendoutput 1 itemmessage，practical %d", hook.count())
	}
	text := markdownText(t, hook.last(t))
	for _, want := range []string{"SQLinjection", "highdanger", "summary"} {
		if !strings.Contains(text, want) {
			t.Fatalf("messagebodylack %q:\n%s", want, text)
		}
	}
	// deliveryshouldflowconvertis sent。
	var pending int
	if err := f.pg.QueryRow(`SELECT count(*) FROM notification_deliveries WHERE channel_id=$1 AND state <> $2`,
		chID, db.NotifyStateSent).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("deliveryafterstillhave %d itemnotmark sent", pending)
	}
}

func TestNotifyChannelAPIMasksSecretsAndPreservesOnUpdate(t *testing.T) {
	f := newNotifyFixture(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "covercodeuseexample",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": "https://oapi.dingtalk.com/robot/send?access_token=abc123456", "secret": "SECabcdef123456"},
	})

	r := f.request("GET", "/api/notify/channels", "")
	if r.Code != 200 {
		t.Fatalf("columnchannelfailed %d: %s", r.Code, r.Body)
	}
	if strings.Contains(r.Body.String(), "abc123456") || strings.Contains(r.Body.String(), "SECabcdef123456") {
		t.Fatalf("interfacebackshowleak了credential: %s", r.Body)
	}
	var listed struct {
		Channels []struct {
			ID         int64          `json:"id"`
			Config     map[string]any `json:"config"`
			SecretKeys []string       `json:"secret_keys"`
		} `json:"channels"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	var mine *struct {
		ID         int64          `json:"id"`
		Config     map[string]any `json:"config"`
		SecretKeys []string       `json:"secret_keys"`
	}
	for i := range listed.Channels {
		if listed.Channels[i].ID == chID {
			mine = &listed.Channels[i]
		}
	}
	if mine == nil {
		t.Fatal("createofchannelnotappearincolumntablehere")
	}
	if !notify.IsMasked(fmt.Sprint(mine.Config["webhook"])) || !notify.IsMasked(fmt.Sprint(mine.Config["secret"])) {
		t.Fatalf("credentialfieldshouldiscovercodevalue: %v", mine.Config)
	}
	if len(mine.SecretKeys) == 0 {
		t.Fatal("interfaceshould告knowfrontendwhichsomefieldiscredential")
	}

	// PATCH onlychangename + backpasscovercodecredential：truecredentialmustas iskeep。
	body, _ := json.Marshal(map[string]any{
		"name":   "changenameafter",
		"config": map[string]any{"webhook": fmt.Sprint(mine.Config["webhook"]), "secret": fmt.Sprint(mine.Config["secret"])},
	})
	if r := f.request("PATCH", fmt.Sprintf("/api/notify/channels/%d", chID), string(body)); r.Code != 200 {
		t.Fatalf("updatefailed %d: %s", r.Code, r.Body)
	}
	cfg := f.channelConfig(t, chID)
	if cfg["webhook"] != "https://oapi.dingtalk.com/robot/send?access_token=abc123456" {
		t.Fatalf("covercodebackpasstotruecredentialcoverage了: %v", cfg["webhook"])
	}
	if cfg["secret"] != "SECabcdef123456" {
		t.Fatalf("covercodebackpassto secret coverage了: %v", cfg["secret"])
	}
	if f.channel(t, chID).Name != "changenameafter" {
		t.Fatal("namecharacternotupdate")
	}

	// explicitclear secret shouldtake effect（areado notat「backpasscovercode=maintainnotchange」）。
	body, _ = json.Marshal(map[string]any{"config": map[string]any{"secret": ""}})
	if r := f.request("PATCH", fmt.Sprintf("/api/notify/channels/%d", chID), string(body)); r.Code != 200 {
		t.Fatalf("clear secret failed %d: %s", r.Code, r.Body)
	}
	if _, still := f.channelConfig(t, chID)["secret"]; still {
		t.Fatal("emptystringshouldclear secret")
	}
}

func (f *notifyFixture) channelConfig(t *testing.T, id int64) map[string]any {
	t.Helper()
	var cfg map[string]any
	if err := json.Unmarshal(f.channel(t, id).Config, &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestNotifyChannelAPICreateValidation(t *testing.T) {
	f := newNotifyFixture(t)
	cases := []struct {
		name    string
		payload map[string]any
		wantSub string
	}{
		{"typenonway", map[string]any{"name": "x", "kind": "nope", "config": map[string]any{}}, "channeltypeinvalid"},
		{"缺名称", map[string]any{"kind": notify.KindDingTalk, "config": map[string]any{"webhook": "https://e.com/h"}}, "lackchannelname"},
		{"lack webhook", map[string]any{"name": "x", "kind": notify.KindDingTalk, "config": map[string]any{}}, "Webhook"},
		{"webhook 协议非法", map[string]any{"name": "x", "kind": notify.KindDingTalk, "config": map[string]any{"webhook": "file:///etc/passwd"}}, "Webhook addressinvalid"},
		{"模式非法", map[string]any{"name": "x", "kind": notify.KindDingTalk, "mode": "sometimes", "config": map[string]any{"webhook": "https://e.com/h"}}, "pushmodeinvalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, _ := json.Marshal(tc.payload)
			r := f.request("POST", "/api/notify/channels", string(raw))
			if r.Code != 400 {
				t.Fatalf("shouldreturn 400，getto %d: %s", r.Code, r.Body)
			}
			if !strings.Contains(r.Body.String(), tc.wantSub) {
				t.Fatalf("errorinformationshouldmentionto %q，getto %s", tc.wantSub, r.Body)
			}
		})
	}
	if r := f.request("DELETE", "/api/notify/channels/99999999", ""); r.Code != 404 {
		t.Fatalf("deletenot existinofchannelshould 404，getto %d", r.Code)
	}
}

func TestNotifyFilterBlocksBelowThreshold(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "onlystrictheavy",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
		"filter": map[string]any{"min_severity": "critical"},
	})
	f.record(t, "lowdangerissue", "low")
	if _, _, err := f.pg.FanOutPendingEvents(context.Background(), 500); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := f.pg.QueryRow(`SELECT count(*) FROM notification_deliveries WHERE channel_id=$1`, chID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("lowat阈valueofvulnerabilitynotthisgeneratedelivery，getto %d item", n)
	}
	f.n.stepRealtime(context.Background(), f.channel(t, chID), 50, "")
	if hook.count() != 0 {
		t.Fatal("bypassedfilterofvulnerabilitynotshouldsendoutputmessage")
	}
}

func TestNotifyDigestBatchesMultipleFindingsIntoOneMessage(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "summarypush",
		"kind":   notify.KindDingTalk,
		"mode":   db.NotifyModeDigest,
		"config": map[string]any{"webhook": hook.URL},
	})
	for i := 0; i < 3; i++ {
		f.record(t, fmt.Sprintf("summaryvulnerability%d", i+1), "high")
	}
	ctx := context.Background()
	if _, _, err := f.pg.FanOutPendingEvents(ctx, 500); err != nil {
		t.Fatal(err)
	}
	ch := f.channel(t, chID)

	// nottoperiod：notsend。
	f.n.stepDigest(ctx, ch, 50, "")
	if hook.count() != 0 {
		t.Fatal("summarybatchnottoperiodthensend了")
	}

	// 催老batchafter：threeitemmergebecomeoneitemmessage。
	f.agePendingBatch(t, chID)
	f.n.stepDigest(ctx, ch, 50, "")
	if got := hook.count(); got != 1 {
		t.Fatalf("threeitemshouldsummarybecomeoneitemmessage，practicalsend了 %d item", got)
	}
	text := markdownText(t, hook.last(t))
	if !strings.Contains(text, "near") || !strings.Contains(text, "3 countvulnerability") {
		t.Fatalf("summarymessagelackitemcount/whentime窗text案:\n%s", text)
	}
	for i := 1; i <= 3; i++ {
		if !strings.Contains(text, fmt.Sprintf("summaryvulnerability%d", i)) {
			t.Fatalf("summarymessagelackth %d item:\n%s", i, text)
		}
	}
	// sameonebatchshouldtotalenjoy batch_id。
	var distinct, total int
	if err := f.pg.QueryRow(`SELECT count(DISTINCT batch_id), count(*) FROM notification_deliveries WHERE channel_id=$1`, chID).Scan(&distinct, &total); err != nil {
		t.Fatal(err)
	}
	if total != 3 || distinct != 1 {
		t.Fatalf("threeitemdeliveryshouldtotalenjoyonecount batch_id，getto distinct=%d total=%d", distinct, total)
	}
}

func TestNotifyDisabledChannelDoesNotSend(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":    "stopusechannel",
		"kind":    notify.KindDingTalk,
		"enabled": false,
		"config":  map[string]any{"webhook": hook.URL},
	})
	f.record(t, "stopuseperiodtimeofvulnerability", "critical")
	if _, _, err := f.pg.FanOutPendingEvents(context.Background(), 500); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := f.pg.QueryRow(`SELECT count(*) FROM notification_deliveries WHERE channel_id=$1`, chID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("stopusechannelnotthisgeneratedelivery，getto %d item", n)
	}
}

func TestNotifyStatusChangeDelivery(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "statuschange订阅",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
		"filter": map[string]any{"on_status_change": true},
	})
	finding := f.record(t, "statuschangeuseexample", "high")
	r := f.request("PATCH", fmt.Sprintf("/api/exploration/findings/%d", finding), `{"status":"fixed"}`)
	if r.Code != 200 {
		t.Fatalf("changestatusfailed %d: %s", r.Code, r.Body)
	}
	f.deliver(t, chID, "")

	// shouldhavetwoitem：fixed thatoneitemisstatuschange；finding_created thatitemalsocancaninsameoneroundsendoutput。
	// statuschangeofpracticalabovemore晚create，butnotdependencysmoothsequence，fullvolumefind。
	found := false
	for i := 0; i < hook.count(); i++ {
		text := markdownText(t, hook.body(t, i))
		if strings.Contains(text, "statuschange") && strings.Contains(text, "alreadyfixed") {
			found = true
		}
	}
	if !found {
		t.Fatalf("noreceivetocontain「statuschange → alreadyfixed」ofmessage（total %d item）", hook.count())
	}
}

func TestNotifyStatusChangeSuppressedByDefault(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "not订阅statuschange",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
	})
	finding := f.record(t, "not订阅change", "high")
	if r := f.request("PATCH", fmt.Sprintf("/api/exploration/findings/%d", finding), `{"status":"false_positive"}`); r.Code != 200 {
		t.Fatalf("changestatusfailed %d: %s", r.Code, r.Body)
	}
	if _, _, err := f.pg.FanOutPendingEvents(context.Background(), 500); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := f.pg.QueryRow(`SELECT count(*) FROM notification_deliveries d
JOIN notification_events e ON e.id = d.event_id
WHERE d.channel_id=$1 AND e.kind=$2`, chID, notify.EventFindingStatusChanged).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("not订阅statuschangeofchannelnotthisreceivetostatuschangedelivery，getto %d item", n)
	}
}

func TestNotifyTestMessageEndpoint(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "testsend",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
	})
	if r := f.request("POST", fmt.Sprintf("/api/notify/channels/%d/test", chID), ""); r.Code != 200 {
		t.Fatalf("testsendfailed %d: %s", r.Code, r.Body)
	}
	if hook.count() != 1 {
		t.Fatalf("falsereceiveendshouldreceiveto 1 itemtestmessage，getto %d", hook.count())
	}
	// testmessagemustone眼canlookoutputistest，cannotbymistakewhenbecomerealvulnerability。
	if text := markdownText(t, hook.last(t)); !strings.Contains(text, "test") {
		t.Fatalf("testmessageshouldmarkbrightistest: %s", text)
	}
	// configuration坏dropwhenshouldtochanneloforiginalerrorsuch asrealbacktouser。
	badID := f.createChannel(t, map[string]any{
		"name":   "坏address",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": "http://127.0.0.1:1/hook"},
	})
	if r := f.request("POST", fmt.Sprintf("/api/notify/channels/%d/test", badID), ""); r.Code != 502 {
		t.Fatalf("deliveryfailedshouldback 502，getto %d: %s", r.Code, r.Body)
	}
}

func TestNotifyDeliveriesHistoryAndRetry(t *testing.T) {
	f := newNotifyFixture(t)
	// point toinevitablefailedofaddress，produce failed delivery。
	chID := f.createChannel(t, map[string]any{
		"name":   "failedretry",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": "http://127.0.0.1:1/hook"},
	})
	f.record(t, "sessionfailedofpush", "high")
	ctx := context.Background()
	if _, _, err := f.pg.FanOutPendingEvents(ctx, 500); err != nil {
		t.Fatal(err)
	}
	ch := f.channel(t, chID)
	// connect投to耗尽retrypredictcalculate。
	for i := 0; i < db.MaxNotifyAttempts; i++ {
		f.n.stepRealtime(ctx, ch, 50, "")
		if _, err := f.pg.Exec(`UPDATE notification_deliveries SET next_attempt_at = now() - interval '1 minute' WHERE channel_id=$1`, chID); err != nil {
			t.Fatal(err)
		}
	}
	var state string
	if err := f.pg.QueryRow(`SELECT state FROM notification_deliveries WHERE channel_id=$1`, chID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != db.NotifyStateFailed {
		t.Fatalf("retry耗尽aftershouldis failed，getto %s", state)
	}

	r := f.request("GET", fmt.Sprintf("/api/notify/deliveries?channel_id=%d&state=failed", chID), "")
	if r.Code != 200 {
		t.Fatalf("checkhistoryfailed %d: %s", r.Code, r.Body)
	}
	var hist struct {
		Deliveries []struct {
			ID        int64  `json:"id"`
			State     string `json:"state"`
			LastError string `json:"last_error"`
			Attempts  int    `json:"attempts"`
			Title     string `json:"title"`
		} `json:"deliveries"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &hist); err != nil {
		t.Fatal(err)
	}
	if hist.Total != 1 || len(hist.Deliveries) != 1 {
		t.Fatalf("shouldcheckto 1 itemfaileddelivery，getto total=%d len=%d", hist.Total, len(hist.Deliveries))
	}
	if hist.Deliveries[0].LastError == "" {
		t.Fatal("historyhereshouldcarryabovefailedreason，elsethenuserunable toarrangecheck")
	}
	if hist.Deliveries[0].Attempts < db.MaxNotifyAttempts {
		t.Fatalf("attemptsecondarycountshouldbyrecord，getto %d", hist.Deliveries[0].Attempts)
	}
	if hist.Deliveries[0].Title != "sessionfailedofpush" {
		t.Fatalf("historyshouldcarryoutputvulnerabilitytitle，getto %q", hist.Deliveries[0].Title)
	}

	// manualheavysend：shouldbackto pending andclearzerocountcount。
	if r := f.request("POST", fmt.Sprintf("/api/notify/deliveries/%d/retry", hist.Deliveries[0].ID), ""); r.Code != 200 {
		t.Fatalf("heavysendfailed %d: %s", r.Code, r.Body)
	}
	var attempts int
	if err := f.pg.QueryRow(`SELECT state, attempts FROM notification_deliveries WHERE id=$1`, hist.Deliveries[0].ID).Scan(&state, &attempts); err != nil {
		t.Fatal(err)
	}
	if state != db.NotifyStatePending || attempts != 0 {
		t.Fatalf("heavysendaftershouldis pending and attempts=0，getto %s/%d", state, attempts)
	}
}

func TestNotifyMetaAndSettingsRoundTrip(t *testing.T) {
	f := newNotifyFixture(t)
	r := f.request("GET", "/api/notify/meta", "")
	if r.Code != 200 {
		t.Fatalf("meta failed: %s", r.Body)
	}
	var meta struct {
		Kinds []struct {
			Kind       string   `json:"kind"`
			SecretKeys []string `json:"secret_keys"`
		} `json:"kinds"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if len(meta.Kinds) != len(notify.Kinds()) {
		t.Fatalf("meta shouldcolumnoutputall %d countchannel，getto %d", len(notify.Kinds()), len(meta.Kinds))
	}
	for _, k := range meta.Kinds {
		if len(k.SecretKeys) == 0 {
			t.Errorf("channel %s notabovereportcredentialfield", k.Kind)
		}
	}

	// threeitemfullscopesettings往返。taildepartment斜杠shouldbyrule范transformdrop，elsethenbackchainsessionspelloutput "//function/..."。
	if r := f.request("PUT", "/api/settings", `{"notify_public_base_url":"https://artex.example.com/","notify_digest_interval_min":15,"notify_enabled":true}`); r.Code != 200 {
		t.Fatalf("writesettingsfailed %d: %s", r.Code, r.Body)
	}
	t.Cleanup(func() {
		f.pg.Exec(`DELETE FROM settings WHERE key IN ($1,$2)`, settingNotifyPublicBaseURL, settingNotifyDigestMinutes)
	})
	payload := f.s.settingsPayload()
	if payload["notify_public_base_url"] != "https://artex.example.com" {
		t.Fatalf("backchainaddressnotrule范transform: %v", payload["notify_public_base_url"])
	}
	if payload["notify_digest_interval_min"] != 15 {
		t.Fatalf("summarycyclenottake effect: %v", payload["notify_digest_interval_min"])
	}

	// nonwayvalueshouldby拒。
	for _, body := range []string{
		`{"notify_public_base_url":"ftp://x"}`,
		`{"notify_digest_interval_min":0}`,
		`{"notify_digest_interval_min":99999}`,
	} {
		if r := f.request("PUT", "/api/settings", body); r.Code != 400 {
			t.Errorf("%s shouldreturn 400，getto %d", body, r.Code)
		}
	}
}

// TestNotifyDeepLinkUsesPublicBaseURL coveragebackchainspellconnect：allocate了 public_base_url when
// singleitemmessagemustusecarrybuttonof ActionCard，andchainconnectpoint tovulnerabilitydetailspage。
func TestNotifyDeepLinkUsesPublicBaseURL(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "backchain",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
	})
	finding := f.record(t, "carrybackchainofvulnerability", "high")
	f.deliver(t, chID, "https://artex.example.com")

	body := hook.last(t)
	card, _ := body["actionCard"].(map[string]any)
	if card == nil {
		t.Fatalf("havebackchainwhenshoulduse ActionCard，getto msgtype=%v", body["msgtype"])
	}
	want := fmt.Sprintf("https://artex.example.com/function/findings/detail?id=%d", finding)
	if card["singleURL"] != want {
		t.Fatalf("backchainnotfor\nexpect %s\ngetto %v", want, card["singleURL"])
	}
}

// TestNotifyNoDeepLinkWithoutBaseURL reversecoverage：notallocateexternaladdresswhennotthisgenerate坏chainconnect
// （comparesuch aspoint to localhost oreach otherforpath），shouldexitbackpure markdown。
func TestNotifyNoDeepLinkWithoutBaseURL(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	chID := f.createChannel(t, map[string]any{
		"name":   "nobackchain",
		"kind":   notify.KindDingTalk,
		"config": map[string]any{"webhook": hook.URL},
	})
	f.record(t, "nobackchainofvulnerability", "high")
	f.deliver(t, chID, "")

	body := hook.last(t)
	if body["msgtype"] != "markdown" {
		t.Fatalf("notallocateexternaladdresswhenshouldsend markdown，getto %v", body["msgtype"])
	}
	if text := markdownText(t, body); strings.Contains(text, "viewdetails") {
		t.Fatalf("notallocateexternaladdresswhennotthisappeardetailschainconnect:\n%s", text)
	}
}

// TestNotifyDigestSegmentsAndDefersRemainder is「silentloselose」fixedofendtoendevidence。
//
// summarymessagereceivechannellengthlimitconstraint（企微 4096 byte），onebatchinstallnotbelowwhenmust**bywholeitem**cutdivide：
// installenterthisitemofthatsomemarkalreadysendreach，thatremainingbacktoqueuecolumnetcbelowoneitem。oncethroughofimplementistowholebatchmark
// success——by截dropofthatsomesincenotinmessagehere、alsonotinfailedcolumntablehere，deliveryhistorystillshowsuccess，
// vulnerabilitythenthis么not了。
//
// assertfouritem事：① onlymark了practicalinstallbelowofitemcount ② thatremainingstilliswaitsend ③ bypush迟ofentry
// **no消耗retrysecondarycount** ④ againrunoneroundcanto剩belowofsendoutputgo（will not卡死）。
func TestNotifyDigestSegmentsAndDefersRemainder(t *testing.T) {
	f := newNotifyFixture(t)
	hook := newFakeWebhook(t)
	// useenterprise微信：markdown limit 4096 byte，issixcountchannelheremost紧of。
	chID := f.createChannel(t, map[string]any{
		"name":   "segmentsummary",
		"kind":   notify.KindWeCom,
		"mode":   db.NotifyModeDigest,
		"config": map[string]any{"webhook": hook.URL},
	})
	const total = 60
	// titlegetlongonepoint，保proof 60 item远exceed 4096 byte，inevitablesegment。
	longName := strings.Repeat("exceedlongvulnerabilityname", 6)
	for i := 0; i < total; i++ {
		f.record(t, longName+strconv.Itoa(i+1), "high")
	}
	ctx := context.Background()
	if _, _, err := f.pg.FanOutPendingEvents(ctx, 500); err != nil {
		t.Fatal(err)
	}
	f.agePendingBatch(t, chID)
	ch := f.channel(t, chID)

	f.n.stepDigest(ctx, ch, 50, "")
	if hook.count() != 1 {
		t.Fatalf("shouldonlysendoutputoneitemmessage，getto %d", hook.count())
	}

	var sent, pending int
	if err := f.pg.QueryRow(`SELECT
    count(*) FILTER (WHERE state=$2),
    count(*) FILTER (WHERE state=$3)
  FROM notification_deliveries WHERE channel_id=$1`, chID, db.NotifyStateSent, db.NotifyStatePending).
		Scan(&sent, &pending); err != nil {
		t.Fatal(err)
	}
	if sent == 0 {
		t.Fatal("shouldhaveentrybymarkisalreadysendreach")
	}
	if pending == 0 {
		t.Fatalf("onebatch %d itemnotcancanfullinstallenter 4096 byte，shouldhaveremainingwaitsend；sent=%d", total, sent)
	}
	if sent+pending != total {
		t.Fatalf("entrycountfornotabove：sent=%d pending=%d total=%d（sincenotsendreachalsonotwaitsend=loselose）", sent, pending, total)
	}
	// messagebodymustsuch asreal告knowstillhavemultiple少itemnotpackagecontaininthisitemhere。
	if text := markdownText(t, hook.last(t)); !strings.Contains(text, "thatremaining") {
		t.Fatalf("messageshouldinstructionstillhaveentrynotpackagecontaininthisitem:\n%.400s", text)
	}

	// bypush迟ofentrynotget消耗retrypredictcalculate：leadgetwhen attempts already乐观 +1，push迟whenneed减backgo。
	var maxAttempts int
	if err := f.pg.QueryRow(`SELECT COALESCE(max(attempts),0) FROM notification_deliveries
WHERE channel_id=$1 AND state=$2`, chID, db.NotifyStatePending).Scan(&maxAttempts); err != nil {
		t.Fatal(err)
	}
	if maxAttempts > 0 {
		t.Fatalf("bypush迟ofentrynotthis消耗retrysecondarycount（elsethenhow manyitemofafterthensessionbyjudgefailed），getto attempts=%d", maxAttempts)
	}

	// reverserepeatrunstraighttoreceive敛。assertofis**finalallsendreach**andin途confirmrealdivide了multipleround——
	// thiscompare「secondroundsendcomplete」morestrong：itproofsegmentwill not卡死、alsowill nottoremainingentrylosedrop。
	rounds := 0
	for {
		var undelivered int
		if err := f.pg.QueryRow(`SELECT count(*) FROM notification_deliveries
WHERE channel_id=$1 AND state <> $2 AND state <> $3`, chID, db.NotifyStateSent, db.NotifyStateFailed).
			Scan(&undelivered); err != nil {
			t.Fatal(err)
		}
		if undelivered == 0 {
			break
		}
		rounds++
		if rounds > total+5 {
			t.Fatalf("segmentdeliverynotreceive敛：run了 %d roundstillhave %d item悬andnotdecide", rounds, undelivered)
		}
		before := hook.count()
		f.n.stepDigest(ctx, ch, 50, "")
		if hook.count() == before {
			t.Fatalf("th %d roundnoanyenterdisplay，remaining %d itemsessionpermanent卡住", rounds, undelivered)
		}
	}
	if rounds < 2 {
		t.Fatalf("oneitem 4096 byteofmessageinstallnotbelow %d itemlongtitlevulnerability，shoulddividemultipleroundsendoutput，practicalonlyuse了 %d round", total, rounds)
	}
	// firstroundofafterofeachoneroundallshouldis**purecontinuesend**，not existinbychannelrejectofentry。
	var failed int
	if err := f.pg.QueryRow(`SELECT count(*) FROM notification_deliveries WHERE channel_id=$1 AND state=$2`,
		chID, db.NotifyStateFailed).Scan(&failed); err != nil {
		t.Fatal(err)
	}
	if failed != 0 {
		t.Fatalf("falsereceiveend始终returnsuccess，notthishavefailedentry，getto %d", failed)
	}
}

// TestNotifyBackoffTableMatchesAttemptBudget is防漂moveassert。
//
// retrypredictcalculate（db.MaxNotifyAttempts）andexitavoidsequencecolumntable（notifyBackoff）divide居twocountpackage：
// frontoneisstatusmachineofstrategy、afteroneisengineofexecution节拍。ifonlychangethatinonecount——comparesuch astopredictcalculatementionto 5
// secondaryand忘了addexitavoid档bit——codewill noterror，onlysessionletth 4、5 secondaryretry沿usemostafterone档interval，
// tableappearis「retry节奏莫namechange慢」，arrangecheckwhen很难associationtoisthishere。
// asserttwoonelengthonecause，letthistype漂movein CI herethen暴露。
func TestNotifyBackoffTableMatchesAttemptBudget(t *testing.T) {
	if len(notifyBackoff) != db.MaxNotifyAttempts {
		t.Fatalf("exitavoid档bitcount(%d)andmostbigattemptsecondarycount(%d)notonecause——changeonecountmustsamewhenchangeotheronecount",
			len(notifyBackoff), db.MaxNotifyAttempts)
	}
	// exitavoidintervalmustsingletunenot减，elsethenretrysession越试越急，reverseandadd剧limitflow。
	for i := 1; i < len(notifyBackoff); i++ {
		if notifyBackoff[i] < notifyBackoff[i-1] {
			t.Fatalf("exitavoidintervalmustsingletunenot减：th %d 档 %v < th %d 档 %v",
				i, notifyBackoff[i], i-1, notifyBackoff[i-1])
		}
	}
}

// TestNotifyRateLimitDoesNotConsumeRetryBudget 锁住「firstgettokenagainleadget」ofsmoothsequence。
// ifreverse了（firstleadafter弃），bylimitflow挡belowofdeliveryalreadythroughcountpassedonesecondary attempts，
// predictcalculatesessionbypure粹ofetcwait耗光，mostafterfallenter failed。
func TestNotifyRateLimitDoesNotConsumeRetryBudget(t *testing.T) {
	// onlytesttoken桶thisbody，notneedneed Server（alsonotthisisitbuildonecount）。
	n := &Notifier{buckets: map[int64]*notifyBucket{}}
	now := time.Now()
	// eachminute 1 item：full桶whenmostmultiple 1 item。
	if got := n.takeTokens(1, 1, notifyMaxSendsPerChannelPerTick, now); got != 1 {
		t.Fatalf("full桶wheneachminute 1 itemshouldget 1 counttoken，getto %d", got)
	}
	if got := n.takeTokens(1, 1, notifyMaxSendsPerChannelPerTick, now.Add(time.Millisecond)); got != 0 {
		t.Fatalf("token耗尽aftershouldimmediatelyreturn 0，getto %d", got)
	}
	if got := n.takeTokens(1, 1, notifyMaxSendsPerChannelPerTick, now.Add(30*time.Second)); got != 0 {
		t.Fatalf("半journeynotshouldrepairfullonecounttoken，getto %d", got)
	}
	if got := n.takeTokens(1, 1, notifyMaxSendsPerChannelPerTick, now.Add(time.Minute)); got != 1 {
		t.Fatalf("fullonecountcycleshouldrepairback 1 counttoken，getto %d", got)
	}
	// notlimitflowchannelgohavelimitlimit，avoidsingleroundbynolimit积compress拖住。
	if got := n.takeTokens(2, 0, notifyUnlimitedBurstPerTick+10, now); got != notifyUnlimitedBurstPerTick {
		t.Fatalf("notlimitflowshouldreturneachroundlimit %d，getto %d", notifyUnlimitedBurstPerTick, got)
	}
	// channelbetweenoftoken桶互each otherstandalone。
	if got := n.takeTokens(1, 1, notifyMaxSendsPerChannelPerTick, now.Add(time.Millisecond)); got != 0 {
		t.Fatalf("channel 1 of桶shouldstillisempty，getto %d", got)
	}
}

// TestNotifyTakeTokensKeepsUnusedTokens 锁住「onlyget want count」ofsemantic。
//
// oncethroughofimplementto桶wholecount抽emptyafterjustbycallwaytruncate，atis rate=100/min ofchannel攒full桶、
// oneroundonlyuse 5 item，剩below 95 counttokendirectdiscard；channelthisoneroundnowaitsenddeliverywhensamesamplelight扣。
// resultiscomment声称of「积compresswhencanbyonesecondaryability冲 rate_per_min item」inany情况belowalldonotto。
func TestNotifyTakeTokensKeepsUnusedTokens(t *testing.T) {
	n := &Notifier{buckets: map[int64]*notifyBucket{}}
	now := time.Now()
	// 桶initialisfull（100），thisroundonlyneed 5 count。
	if got := n.takeTokens(1, 100, 5, now); got != 5 {
		t.Fatalf("want=5 whenshould恰好get 5 counttoken，getto %d", got)
	}
	// closekeyassert：remainingbelowof 95 countmuststillin桶here，andnotisby抽emptydiscard。
	// notpushenterwhentime，ensuregettoofonlycancanfromexistvolumeandnonsupplement。
	if got := n.takeTokens(1, 100, 95, now); got != 95 {
		t.Fatalf("remainingtokenshouldstillcangetuse（expect 95），getto %d——桶bywholeround抽empty了", got)
	}
	if got := n.takeTokens(1, 100, 1, now); got != 0 {
		t.Fatalf("桶alreadyget尽，shouldreturn 0，getto %d", got)
	}
	// want<=0 notshould扣减anytoken（emptyroundnotreceive费）。
	n2 := &Notifier{buckets: map[int64]*notifyBucket{}}
	if got := n2.takeTokens(1, 20, 0, now); got != 0 {
		t.Fatalf("want=0 shouldreturn 0，getto %d", got)
	}
	if got := n2.takeTokens(1, 20, 20, now); got != 20 {
		t.Fatalf("want=0 ofthatsecondarynotthis消耗token，shouldstillcangetfull 20，getto %d", got)
	}
}

// TestDigestTickPlanDecouplesBatchSizeFromSendBudget 钉住summarymodeoftwocountvolume纲。
//
// summarybatchofsizeone旦followeachroundrequestpredictcalculatehangabove，rate_per_min=20 ofchannelthenonlycanineach
// 3 second tick hererepairto 1 counttoken，atiseachsummarymessageonlyinstall 1 countvulnerability——featureaboveetcatno
// summary，andmessageheaddepartmentstillwrite着「near 30 minutenew 1 countvulnerability」。thiscountexittransformwill noterror，
// appearhaveofendtoenduseexamplealsolooknotoutputcome（it们manualto stepDigest passonecount够bigof limit，
// bypass了 step hereofforeheaddegreecalculate），sointhisheredirectassertdecisionthisbody。
func TestDigestTickPlanDecouplesBatchSizeFromSendBudget(t *testing.T) {
	tokens, claimLimit := digestTickPlan()
	// onebatch = oneitemmessage = onesecondaryrequest = onecounttoken。tokenofsinglebitismessage，notisvulnerability。
	if tokens != 1 {
		t.Fatalf("summaryonebatchonlysendoneitemmessage，should恰好消耗 1 counttoken，getto %d", tokens)
	}
	if claimLimit != db.MaxDigestBatchSize {
		t.Fatalf("summarybatchsizeshouldisinsideexistaboveboundary db.MaxDigestBatchSize=%d，getto %d",
			db.MaxDigestBatchSize, claimLimit)
	}
	// closekeyclose系：batchsizemust远bigateachroundrequestpredictcalculate。twooneone旦samevolumelevel，
	// instruction又to「sendhow manyitemmessage」and「onebatchinstallhow manyitemvulnerability」混become了onecountcount。
	if claimLimit <= notifyMaxSendsPerChannelPerTick {
		t.Fatalf("summarybatchsize %d notshouldreceiveeachroundrequestpredictcalculate %d constraint——"+
			"requestpredictcalculateisby租约倒pushof「sendhow manysecondaryrequest」，and「onebatchinstallhow manyitemvulnerability」istwocountvolume纲",
			claimLimit, notifyMaxSendsPerChannelPerTick)
	}
}

// TestNotifyTickBudgetFitsWithinLease is又oneitem防漂moveassert。
//
// singlechanneleachroundofdeliveryitemcountlimit（notifyMaxSendsPerChannelPerTick）isfrom租约whenlong倒pushof：
// oneroundherestringrowdeliveryofmost坏耗whenmust < 租约，elsethenafterhow manyitemstillnotsendcomplete租约thenexpired，
// multiplerealexampledeploywhenforendsessiontoit们heavynewleadgo、repeatsend。thisthreecountusuallyvolumedivideplacenotsamebitset，
// changearbitraryonecountallcancanhit破close系andwill nothaveanyerror——sointhishere钉死。
func TestNotifyTickBudgetFitsWithinLease(t *testing.T) {
	worst := time.Duration(notifyMaxSendsPerChannelPerTick) * notifySendTimeout
	if worst >= notifyLease {
		t.Fatalf("singlechanneloneroundofmost坏耗when %v notshouldreachtoorexceedpassed租约 %v"+
			"（notifyMaxSendsPerChannelPerTick=%d × notifySendTimeout=%v）——"+
			"changethisthreecountusuallyvolumeinofarbitraryonecountallneedsynccheckotheroutsidetwocount",
			worst, notifyLease, notifyMaxSendsPerChannelPerTick, notifySendTimeout)
	}
}
