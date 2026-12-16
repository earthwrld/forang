package db

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Autumn-27/artex/notify"
)

// thisfileofuseexampleallsessiontrueconnect PostgreSQL（nolibrarywhenskippassed）。thissome SQL useto了
// FOR UPDATE SKIP LOCKED、make_interval、JSONB、multiplerow IN(...) occupybit符spellconnect，
// allis「compilepasspassedbutcancanrunwhenerror」ofwriteway，mustrealrunjustcalculateverifypassed。

func notifyTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(testDSN(t))
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

// newTestChannel buildonecountchannel，testendautomaticdelete。
func newTestChannel(t *testing.T, d *DB, kind, mode string, filter string) *NotificationChannel {
	t.Helper()
	if filter == "" {
		filter = `{}`
	}
	ch := &NotificationChannel{
		Name:       "testchannel-" + t.Name(),
		Kind:       kind,
		Mode:       mode,
		Config:     json.RawMessage(`{"webhook":"https://example.com/hook"}`),
		Filter:     json.RawMessage(filter),
		RatePerMin: 100,
	}
	id, err := d.SaveNotificationChannel(context.Background(), ch)
	if err != nil {
		t.Fatalf("buildchannelfailed: %v", err)
	}
	t.Cleanup(func() { d.Exec(`DELETE FROM notification_channels WHERE id=$1`, id) })
	ch.ID = id
	return ch
}

// addTestEvent directwriteoneitemevent（notthrough finding），useattestdividesendanddelivery。
func addTestEvent(t *testing.T, d *DB, kind string, findingID int64, snap notify.Snapshot) int64 {
	t.Helper()
	snap.Kind = kind
	snap.FindingID = findingID
	id, err := d.AddNotificationEvent(context.Background(), kind, findingID, snap)
	if err != nil {
		t.Fatalf("writeeventfailed: %v", err)
	}
	t.Cleanup(func() { d.Exec(`DELETE FROM notification_events WHERE id=$1`, id) })
	return id
}

func TestNotificationAssetNamesResolvesAndPreservesOrder(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	// threeclassasseteachhaveeachofshowport径：domain、IP、URL。
	insertAsset := func(query, value string) int64 {
		t.Helper()
		var id int64
		if err := d.QueryRow(query, value).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	domID := insertAsset(`INSERT INTO assets(type, domain) VALUES('subdomain',$1) RETURNING id`, "a.example.com")
	ipID := insertAsset(`INSERT INTO assets(type, ip) VALUES('ip',$1) RETURNING id`, "10.1.2.3")
	svcID := insertAsset(`INSERT INTO assets(type, url) VALUES('service',$1) RETURNING id`, "https://a.example.com/admin")
	t.Cleanup(func() {
		d.Exec(`DELETE FROM assets WHERE id IN ($1,$2,$3)`, domID, ipID, svcID)
	})

	// passentersmoothsequence刻meaning乱sequence，andcontainonecountnot existinof id。
	got, err := d.NotificationAssetNames(ctx, []int64{svcID, 999999999, domID, ipID, svcID})
	if err != nil {
		t.Fatalf("parseassetnamefailed: %v", err)
	}
	want := []string{"https://a.example.com/admin", "a.example.com", "10.1.2.3"}
	if len(got) != len(want) {
		t.Fatalf("assetnamecountvolumenot符，expect %v getto %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("smoothsequence/getvaluenot符，expect %v getto %v", want, got)
		}
	}
}

// TestRecordNotificationEventTxUnwindsOnFailure issavepointmechanismofcoreuseexample：
// intransactionherefirstlet notification_events ofwriteenterinevitablefailed（temporaryaddonecount恒 false ofconstraint），
// assert ① thisfunctioncountreport false ② transactionnoenter aborted status，aftercontinuelanguagesentencestillcanexecution。
//
// nosavepointofword，PostgreSQL sessionletwholecounttransactiondo废，aftercontinueanylanguagesentenceallby
// "current transaction is aborted" failed——thatcorrectis「onecountpassknowtableofissueguidecause
// vulnerabilityexistnotenterlibrary」offailurepath。
//
// thishere刻meaninguse **ROLLBACK wrap upandnotis COMMIT**：ALTER TABLE in PG hereistransactionabilityof，
// one旦submit，thatcounttemporaryconstraintthensessionpermanentkeepin schema here，toaftercontinuealluseexampleonestarthithang。
// rollbackcanautomatic撤销 DDL，no need tomanualclean。assertonlyneedneed「transactionstillalive」，
// notneedneedtrueofsubmit。
func TestRecordNotificationEventTxUnwindsOnFailure(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	// defenseabilityclean：ifhistoryrunkeepbelowpassedthiscountconstraint，first摘drop。
	if _, err := d.Exec(`ALTER TABLE notification_events DROP CONSTRAINT IF EXISTS notify_test_never`); err != nil {
		t.Fatal(err)
	}

	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback() //nolint:errcheck // 撤销temporaryconstraint，seefunctioncountcomment

	// NOT VALID：onlyconstraintthisafterwriteenterofrow，not gochecklibraryherealreadyhaveofhistoryevent
	// （elsethenexistvolumerow违rulesessionguidecauseconstraintaddnotabove）。
	if _, err := tx.ExecContext(ctx, `ALTER TABLE notification_events ADD CONSTRAINT notify_test_never CHECK (false) NOT VALID`); err != nil {
		t.Fatalf("addtemporaryconstraintfailed: %v", err)
	}
	if RecordNotificationEventTx(ctx, tx, notify.EventFindingCreated, 1, notify.Snapshot{Severity: "high"}) {
		t.Fatal("ininevitablefailedofconstraintbelowstillreportwriteentersuccess")
	}
	// closekeyassert：transactionstillcanuse。
	var one int
	if err := tx.QueryRowContext(ctx, `SELECT 1`).Scan(&one); err != nil {
		t.Fatalf("transactionalreadyby污染（savepointnottake effect）: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollbackfailed: %v", err)
	}
	// confirm DDL alreadyrandomrollback撤销，nottoaftercontinueuseexamplekeep雷。
	var exists bool
	if err := d.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conname='notify_test_never')`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("temporaryconstraintnotbyrollback撤销，session污染aftercontinueuseexample")
	}
}

func TestFanOutRoutesEventsByFilter(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	all := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	onlyCritical := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{"min_severity":"critical"}`)
	sqlOnly := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{"vulnclass_include":["SQL"]}`)

	highSQL := addTestEvent(t, d, notify.EventFindingCreated, 1001, notify.Snapshot{Severity: "high", VulnClass: "SQLinjection"})
	lowXSS := addTestEvent(t, d, notify.EventFindingCreated, 1002, notify.Snapshot{Severity: "low", VulnClass: "XSS"})
	criticalXSS := addTestEvent(t, d, notify.EventFindingCreated, 1003, notify.Snapshot{Severity: "critical", VulnClass: "XSS"})

	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatalf("dividesendfailed: %v", err)
	}

	cases := []struct {
		name    string
		eventID int64
		channel int64
		want    bool
	}{
		{"fullreceivechannelreceiveto high", highSQL, all.ID, true},
		{"fullreceivechannelreceiveto low", lowXSS, all.ID, true},
		{"onlystrictheavychannelskippassed high", highSQL, onlyCritical.ID, false},
		{"onlystrictheavychannelreceiveto critical", criticalXSS, onlyCritical.ID, true},
		{"onlySQLchannelreceiveto SQL", highSQL, sqlOnly.ID, true},
		{"onlySQLchannelskippassed XSS", lowXSS, sqlOnly.ID, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var exists bool
			if err := d.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM notification_deliveries WHERE event_id=$1 AND channel_id=$2)`,
				tc.eventID, tc.channel).Scan(&exists); err != nil {
				t.Fatal(err)
			}
			if exists != tc.want {
				t.Fatalf("deliveryiselseexistin: expect %v getto %v", tc.want, exists)
			}
		})
	}

	// againdividesendonesecondarynotshouldgeneraterepeatdelivery（fanned_out 幂etc）。
	events, deliveries, err := d.FanOutPendingEvents(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if events != 0 || deliveries != 0 {
		t.Fatalf("alreadydividesendofeventnotshouldbyagainsecondaryprocess，getto events=%d deliveries=%d", events, deliveries)
	}
}

// TestFanOutMarksEventsWithNoMatchingChannel coverage「eventnothitanychannel」of情况。
// thisclasseventmustlightsamplebymarkisalreadydividesend，elsethenitsession永远keepinwaitdividesendcollectmergehere、each tick heavy扫。
func TestFanOutMarksEventsWithNoMatchingChannel(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	pick := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{"vulnclass_include":["absolutelynotmatchoftype"]}`)
	_ = pick

	ev := addTestEvent(t, d, notify.EventFindingCreated, 2001, notify.Snapshot{Severity: "high", VulnClass: "XSS"})
	_, deliveries, err := d.FanOutPendingEvents(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if deliveries != 0 {
		t.Fatalf("notthisgeneratedelivery，getto %d", deliveries)
	}
	var fanned bool
	if err := d.QueryRowContext(ctx, `SELECT fanned_out FROM notification_events WHERE id=$1`, ev).Scan(&fanned); err != nil {
		t.Fatal(err)
	}
	if !fanned {
		t.Fatal("nothitchannelofeventalsomustmarkisalreadydividesend，elsethensessionbynolimitheavy扫")
	}
}

func TestClaimRealtimeDeliveriesHonorsLeaseAndMode(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	realtime := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	digest := newTestChannel(t, d, notify.KindDingTalk, NotifyModeDigest, `{}`)

	addTestEvent(t, d, notify.EventFindingCreated, 3001, notify.Snapshot{Severity: "high", VulnClass: "XSS"})
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}

	// real-timeleadgetonlyshouldgetto realtime channelofthatitem，notthismove digest channelof。
	got, err := d.ClaimRealtimeDeliveries(ctx, realtime.ID, 10, time.Minute)
	if err != nil {
		t.Fatalf("leadgetfailed: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("shouldleadto 1 item，getto %d", len(got))
	}
	if got[0].State != NotifyStateSending || got[0].Attempts != 1 {
		t.Fatalf("leadgetaftershouldis sending and attempts=1，getto state=%s attempts=%d", got[0].State, got[0].Attempts)
	}
	// relationshiploadofrenderabovebelowtextmustcompletefull（channelconfiguration + eventsnapshot + finding id）。
	if got[0].Channel == nil || len(got[0].Channel.Config) == 0 {
		t.Fatal("leadgetresultlackchannelconfiguration，rendersessionfailed")
	}
	if got[0].FindingID != 3001 {
		t.Fatalf("finding id notfromeventcarryoutput，getto %d", got[0].FindingID)
	}

	// 租约nottoperiod，secondsecondaryleadgetshouldisempty——thisis「sameonerowwill notbytwocount dispatcher samewhendelivery」
	// of保proof。
	again, err := d.ClaimRealtimeDeliveries(ctx, realtime.ID, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("租约periodinsidenotshouldrepeatleadget，getto %d item", len(again))
	}

	// digest channelofdeliverynotshouldbyreal-timeleadget碰to。
	left, err := d.ClaimRealtimeDeliveries(ctx, digest.ID, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("real-timeleadgetnotshouldgetto digest channelofdelivery，getto %d item", len(left))
	}
}

// TestClaimExpiredLeaseRecovers coverage崩溃self愈：processindelivery途inhangdropsessionkeepbelow sending
// row，租约toperiodaftermustcanbyheavynewleadseem，elsethenthisitemdelivery永远卡住。
func TestClaimExpiredLeaseRecovers(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	addTestEvent(t, d, notify.EventFindingCreated, 4001, notify.Snapshot{Severity: "high"})
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	first, err := d.ClaimRealtimeDeliveries(ctx, ch.ID, 10, time.Minute)
	if err != nil || len(first) != 1 {
		t.Fatalf("firstsecondaryleadgetfailed: %v (%d item)", err, len(first))
	}
	// to租约manualpushtopassedgo，模拟「租约alreadyexpired」。
	if _, err := d.Exec(`UPDATE notification_deliveries SET next_attempt_at = now() - interval '1 minute' WHERE id=$1`, first[0].ID); err != nil {
		t.Fatal(err)
	}
	second, err := d.ClaimRealtimeDeliveries(ctx, ch.ID, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 1 {
		t.Fatalf("租约expiredof sending rowshouldcanbyheavynewleadget，getto %d item", len(second))
	}
	if second[0].Attempts != 2 {
		t.Fatalf("heavynewleadgetshould累addattemptsecondarycount，getto %d", second[0].Attempts)
	}
}

func TestClaimSkipsDisabledChannel(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	addTestEvent(t, d, notify.EventFindingCreated, 5001, notify.Snapshot{Severity: "high"})
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	// stopusesessiontoexistvolumewaitsenddeliveryonestartmarkis skipped。
	if err := d.SetNotificationChannelEnabled(ctx, ch.ID, false); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := d.QueryRow(`SELECT state FROM notification_deliveries WHERE channel_id=$1`, ch.ID).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != NotifyStateSkipped {
		t.Fatalf("stopusechannelofexistvolumewaitsenddeliveryshouldbymarkis skipped，getto %s", state)
	}
	got, err := d.ClaimRealtimeDeliveries(ctx, ch.ID, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("alreadystopusechannelnotshouldcanbyleadget，getto %d item", len(got))
	}
}

func TestDigestBatchDueAndStableBatchID(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeDigest, `{}`)
	for i := 0; i < 3; i++ {
		addTestEvent(t, d, notify.EventFindingCreated, int64(6000+i), notify.Snapshot{Severity: "high"})
	}
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}

	// batch刚build、year龄is 0，30 minuteofcyclebelownotthistoperiod。
	due, err := d.DigestBatchDue(ctx, ch.ID, 30*time.Minute)
	if err != nil {
		t.Fatalf("judgmentbatchtoperiodfailed: %v", err)
	}
	if due {
		t.Fatal("刚establishofbatchnotshouldimmediatelytoperiod")
	}

	// tothreeitemdeliveryofcreatewhentimeonestartpush老，模拟onecount攒够cycleofbatch。
	if _, err := d.Exec(`UPDATE notification_deliveries SET created_at = now() - interval '40 minutes' WHERE channel_id=$1`, ch.ID); err != nil {
		t.Fatal(err)
	}
	due, err = d.DigestBatchDue(ctx, ch.ID, 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !due {
		t.Fatal("exceedpassedcycleofbatchshoulddetermineistoperiod")
	}

	batch, err := d.ClaimDigestBatch(ctx, ch.ID, MaxDigestBatchSize, time.Minute)
	if err != nil {
		t.Fatalf("leadgetsummarybatchfailed: %v", err)
	}
	if len(batch) != 3 {
		t.Fatalf("summaryshouldonesecondaryleadgoall 3 item，getto %d item", len(batch))
	}
	if batch[0].BatchID == nil {
		t.Fatal("summarybatchmustwrite batch_id，elsethenhistoryherelooknotoutputthishow manyitemisonestartsendof")
	}
	firstBatchID := *batch[0].BatchID
	for _, dl := range batch {
		if dl.BatchID == nil || *dl.BatchID != firstBatchID {
			t.Fatalf("sameonebatchshouldtotalenjoy batch_id，getto %v vs %d", dl.BatchID, firstBatchID)
		}
	}

	// letthisbatch**overall**failedheavyarrangeafteragainlead，batch_id mustmaintainoriginalvalue（COALESCE ofdouse）：
	// elsethenonesecondaryretrythento「thisbatchisonestartsendof」thiscountfact抹drop了。
	//
	// mustwholebatchheavyarrangeandnotisonlyheavyarrangeoneitem——deliveryenginesendsummarymessagewhenthenisthissampleprocessof
	// （oneitemmessagegenerationtablewholebatch，become败andtotal）。onlyheavyarrangeoneitemofword，thatremainingstillin租约periodinside，
	// heavyleadself然onlygettothatoneitem。
	allIDs := make([]int64, 0, len(batch))
	for _, dl := range batch {
		allIDs = append(allIDs, dl.ID)
	}
	if err := d.RescheduleDeliveries(ctx, allIDs, time.Second, "模拟failed"); err != nil {
		t.Fatal(err)
	}
	// to租约pushtopassedgo，模拟exitavoidwhentimealreadyto。
	if _, err := d.Exec(`UPDATE notification_deliveries SET next_attempt_at = now() - interval '1 minute' WHERE channel_id=$1`, ch.ID); err != nil {
		t.Fatal(err)
	}
	reclaimed, err := d.ClaimDigestBatch(ctx, ch.ID, MaxDigestBatchSize, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(reclaimed) != 3 {
		t.Fatalf("heavyleadshouldgettoall 3 item，getto %d", len(reclaimed))
	}
	if reclaimed[0].BatchID == nil || *reclaimed[0].BatchID != firstBatchID {
		t.Fatalf("retryafter batch_id shouldmaintainoriginalvalue %d，getto %v", firstBatchID, reclaimed[0].BatchID)
	}
}

func TestDeliveryStateTransitions(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	addTestEvent(t, d, notify.EventFindingCreated, 7001, notify.Snapshot{Severity: "high"})
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	got, err := d.ClaimRealtimeDeliveries(ctx, ch.ID, 10, time.Minute)
	if err != nil || len(got) != 1 {
		t.Fatalf("leadgetfailed: %v (%d)", err, len(got))
	}
	id := got[0].ID

	if err := d.RescheduleDeliveries(ctx, []int64{id}, time.Second, "network抖move"); err != nil {
		t.Fatal(err)
	}
	var state, lastErr string
	if err := d.QueryRow(`SELECT state, last_error FROM notification_deliveries WHERE id=$1`, id).Scan(&state, &lastErr); err != nil {
		t.Fatal(err)
	}
	if state != NotifyStatePending || lastErr != "network抖move" {
		t.Fatalf("heavyarrangeaftershouldis pending andrecordreason，getto state=%s err=%q", state, lastErr)
	}

	if err := d.FailDeliveries(ctx, []int64{id}, "retry耗尽"); err != nil {
		t.Fatal(err)
	}
	if err := d.QueryRow(`SELECT state FROM notification_deliveries WHERE id=$1`, id).Scan(&state); err != nil {
		t.Fatal(err)
	}
	if state != NotifyStateFailed {
		t.Fatalf("shouldis failed，getto %s", state)
	}

	// manualheavysendneedclearzeroretrycountcountandimmediatelytoperiod，elsethensessioninheritoldoffailedpredictcalculate。
	if err := d.RetryNotificationDelivery(ctx, id); err != nil {
		t.Fatalf("heavysendfailed: %v", err)
	}
	var attempts int
	var next time.Time
	if err := d.QueryRow(`SELECT state, attempts, next_attempt_at FROM notification_deliveries WHERE id=$1`, id).Scan(&state, &attempts, &next); err != nil {
		t.Fatal(err)
	}
	if state != NotifyStatePending || attempts != 0 {
		t.Fatalf("heavysendaftershouldis pending and attempts=0，getto state=%s attempts=%d", state, attempts)
	}
	if next.After(time.Now().Add(time.Second)) {
		t.Fatal("heavysendshouldimmediatelycanlead")
	}

	// alreadysendreachofdeliverynotshouldcanbyheavysend。
	if err := d.MarkDeliveriesSent(ctx, []int64{id}); err != nil {
		t.Fatal(err)
	}
	if err := d.RetryNotificationDelivery(ctx, id); err == nil {
		t.Fatal("alreadysendreachofdeliverynotthisallowheavysend")
	}
}

func TestListNotificationDeliveriesPagingAndFilter(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	for i := 0; i < 5; i++ {
		addTestEvent(t, d, notify.EventFindingCreated, int64(8000+i), notify.Snapshot{Severity: "high", Name: "dividepagetest"})
	}
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := d.ClaimRealtimeDeliveries(ctx, ch.ID, 10, time.Minute); err != nil {
		t.Fatal(err)
	}

	page1, total, err := d.ListNotificationDeliveries(ctx, NotificationDeliveryFilter{ChannelID: ch.ID, State: NotifyStateSending}, 1, 2)
	if err != nil {
		t.Fatalf("checkinquirefailed: %v", err)
	}
	if total != 5 {
		t.Fatalf("totalcountshouldis 5，getto %d", total)
	}
	if len(page1) != 2 {
		t.Fatalf("eachpage 2 item，getto %d", len(page1))
	}
	// newofinfront：firstpagefirstitem id shouldbigatsecondpagefirstitem。
	page2, _, err := d.ListNotificationDeliveries(ctx, NotificationDeliveryFilter{ChannelID: ch.ID, State: NotifyStateSending}, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 2 || page2[0].ID >= page1[0].ID {
		t.Fatalf("dividepagesmoothsequenceshouldisnewofinfront，getto page1[0]=%d page2[0]=%d", page1[0].ID, page2[0].ID)
	}
	// renderabovebelowtextmustrandomhistoryonestartreturn，elsethencolumntableunable toshow「pushofiswhat」。
	if page1[0].ChannelName == "" || page1[0].FindingID == 0 {
		t.Fatalf("historyitemlackshowfield: %+v", page1[0])
	}

	// bystatuspassedfilter：no pending of。
	pending, totalPending, err := d.ListNotificationDeliveries(ctx, NotificationDeliveryFilter{ChannelID: ch.ID, State: NotifyStatePending}, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	if totalPending != 0 || len(pending) != 0 {
		t.Fatalf("notthishave pending delivery，getto %d item (total=%d)", len(pending), totalPending)
	}
}

func TestSetFindingStatusWithNotifyOnlyEmitsOnRealChange(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	tk, err := d.CreateTask("passknowstatuschangetest", "target", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer d.DeleteTask(tk.ID)
	es := d.Exploration(tk.ExplorationID)
	f, err := es.RecordFinding(ctx, RecordFindingInput{
		TaskID: tk.ID, Worker: "test", VulnClass: "SQLinjection", Name: "statuschangeuseexample",
		Severity: "high", Summary: "summary",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Exec(`DELETE FROM notification_events WHERE finding_id=$1`, f.FindingID) })

	// falllibrarywhenalreadyregisteroneitem finding_created event，firsttoitcountoutputcomedoisbasethread。
	var base int
	if err := d.QueryRow(`SELECT count(*) FROM notification_events WHERE finding_id=$1`, f.FindingID).Scan(&base); err != nil {
		t.Fatal(err)
	}
	if base < 1 {
		t.Fatal("vulnerabilityfalllibraryshouldinsameonetransactionhereregisteroneitempushevent")
	}

	// changebecomesameonecountstatus：notthisgenerateevent（avoidrepeatsubmit刷outputpush噪音）。
	from, found, notified, err := d.SetFindingStatusWithNotify(ctx, f.FindingID, "pending")
	if err != nil || !found {
		t.Fatalf("statussettingsfailed: found=%v err=%v", found, err)
	}
	if notified {
		t.Fatal("statusnotchangewhennotshouldregisterpushevent")
	}
	if from != "pending" {
		t.Fatalf("shouldreturnchangefrontstatus pending，getto %q", from)
	}

	// truecorrectchange：shouldregistereventandrecord from/to。
	from, found, notified, err = d.SetFindingStatusWithNotify(ctx, f.FindingID, "fixed")
	if err != nil || !found {
		t.Fatalf("statussettingsfailed: found=%v err=%v", found, err)
	}
	if !notified {
		t.Fatal("statuspracticalchangewhenshouldregisterpushevent")
	}
	if from != "pending" {
		t.Fatalf("from shouldis pending，getto %q", from)
	}
	var snapshot []byte
	if err := d.QueryRow(`SELECT snapshot FROM notification_events WHERE finding_id=$1 AND kind=$2`,
		f.FindingID, notify.EventFindingStatusChanged).Scan(&snapshot); err != nil {
		t.Fatalf("not foundstatuschangeevent: %v", err)
	}
	var snap notify.Snapshot
	if err := json.Unmarshal(snapshot, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.FromStatus != "pending" || snap.ToStatus != "fixed" {
		t.Fatalf("snapshothereofstatusflowconvertnotfor: %s → %s", snap.FromStatus, snap.ToStatus)
	}
	// snapshotneedcarryaboverenderplaceneedfield，elsethenstatuschangemessagesessionisempty壳。
	if snap.VulnClass != "SQLinjection" || snap.Severity != "high" || snap.Name != "statuschangeuseexample" {
		t.Fatalf("snapshotlackrenderfield: %+v", snap)
	}
	var status string
	if err := d.QueryRow(`SELECT status FROM findings WHERE id=$1`, f.FindingID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "fixed" {
		t.Fatalf("statusshouldalreadyupdateis fixed，getto %s", status)
	}

	// not existinofvulnerability：found=false，noterror。
	if _, found, _, err := d.SetFindingStatusWithNotify(ctx, 999999999, "fixed"); err != nil || found {
		t.Fatalf("not existinofvulnerabilityshouldreturn found=false andnowrong，getto found=%v err=%v", found, err)
	}
}

func TestNotificationStatsSnapshot(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	addTestEvent(t, d, notify.EventFindingCreated, 9001, notify.Snapshot{Severity: "high"})
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	stats, err := d.NotificationStatsSnapshot(ctx)
	if err != nil {
		t.Fatalf("systemcountfailed: %v", err)
	}
	if stats.Channels < 1 || stats.ChannelsOn < 1 {
		t.Fatalf("channelcountcountnotfor: %+v", stats)
	}
	if stats.Pending < 1 {
		t.Fatalf("shouldsystemcounttowaitsenddelivery: %+v", stats)
	}
	// 刚buildofdelivery积compressyear龄shouldclose to 0，andnotis负countor巨bigvalue。
	if stats.BacklogAgeMS < 0 || stats.BacklogAgeMS > int64(time.Hour/time.Millisecond) {
		t.Fatalf("积compressyear龄notmergeway: %d ms", stats.BacklogAgeMS)
	}
	_ = ch
}

func TestNotificationChannelCRUDRoundTrip(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	ch := &NotificationChannel{
		Name:       "CRUD 往返",
		Kind:       notify.KindEmail,
		Mode:       NotifyModeDigest,
		Config:     json.RawMessage(`{"host":"smtp.example.com","port":587,"from":"a@b.c","to":["x@y.z"]}`),
		Filter:     json.RawMessage(`{"min_severity":"medium","on_status_change":true}`),
		RatePerMin: 42,
	}
	id, err := d.SaveNotificationChannel(ctx, ch)
	if err != nil {
		t.Fatalf("createfailed: %v", err)
	}
	t.Cleanup(func() { d.Exec(`DELETE FROM notification_channels WHERE id=$1`, id) })

	got, err := d.NotificationChannelByID(ctx, id)
	if err != nil {
		t.Fatalf("readfailed: %v", err)
	}
	if got.Mode != NotifyModeDigest || got.RatePerMin != 42 || got.Name != "CRUD 往返" {
		t.Fatalf("往返fieldnotonecause: %+v", got)
	}
	if !got.IsEnabled() {
		t.Fatal("defaultshouldisenable")
	}
	var cfg map[string]any
	if err := json.Unmarshal(got.Config, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["host"] != "smtp.example.com" {
		t.Fatalf("configurationnotcorrectconfirmfalllibrary: %v", cfg)
	}
	var filter notify.Filter
	if err := json.Unmarshal(got.Filter, &filter); err != nil {
		t.Fatal(err)
	}
	if filter.MinSeverity != "medium" || !filter.OnStatusChange {
		t.Fatalf("passedfilteritemitemnotcorrectconfirmfalllibrary: %+v", filter)
	}

	// updateafteragainread。
	got.Name = "changename了"
	off := false
	got.Enabled = &off
	if _, err := d.SaveNotificationChannel(ctx, got); err != nil {
		t.Fatal(err)
	}
	after, err := d.NotificationChannelByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if after.Name != "changename了" || after.IsEnabled() {
		t.Fatalf("updatenottake effect: %+v", after)
	}

	// deleteaftershouldreport「not existin」andnotissilentsuccess。
	if err := d.DeleteNotificationChannel(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := d.NotificationChannelByID(ctx, id); err != ErrNotificationChannelNotFound {
		t.Fatalf("expect ErrNotificationChannelNotFound，getto %v", err)
	}
	if err := d.DeleteNotificationChannel(ctx, id); err != ErrNotificationChannelNotFound {
		t.Fatalf("repeatdeleteshouldreportnot existin，getto %v", err)
	}
}

// TestSaveNotificationChannelKeepsExplicitZeroRate 锁住onecountoncethroughwritewrongofgroundway：
// **0 ismergewayconfiguration，containmeaningis「notlimitflow」，cannotby db layerwhenbecome「notpointset」coveragebecomedefaultvalue**。
//
// history bug：SaveNotificationChannel herewrite了 `if RatePerMin <= 0 { getdefaultvalue }`，
// atisdocumentation、UI prompt、takeTokens allby「0=notlimitflow」explain，onlywritelibrarythisonelayer悄悄changebecome
// 20（DingTalk/企微/Telegram）or 100（Feishu）——operationonebyisputopen了limitflow、practicalby卡着，
// andandnoanyprompt。「notpointset」and「explicit 0」ofareado notonlyhaverequestbodycantablereach，
// sodefaultvaluein server layerfill（see notifyCreateChannel），db layeronly管exist。
func TestSaveNotificationChannelKeepsExplicitZeroRate(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	// explicit 0（notlimitflow）：mustas isexistbelowcome。
	unlimited := &NotificationChannel{
		Name: "notlimitflow", Kind: notify.KindDingTalk, RatePerMin: 0,
		Config: json.RawMessage(`{"webhook":"https://example.com/h"}`),
	}
	id, err := d.SaveNotificationChannel(ctx, unlimited)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Exec(`DELETE FROM notification_channels WHERE id=$1`, id) })
	got, err := d.NotificationChannelByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.RatePerMin != 0 {
		t.Fatalf("explicit 0 tableshownotlimitflow，mustas issave，getto %d", got.RatePerMin)
	}
	if got.Mode != NotifyModeRealtime {
		t.Fatalf("defaultmodeshouldis realtime，getto %s", got.Mode)
	}

	// 负valueisnonwayinput，shouldbyrejectandnotis悄悄changebecomedo notofvalue。
	bad := &NotificationChannel{
		Name: "负limitflow", Kind: notify.KindDingTalk, RatePerMin: -1,
		Config: json.RawMessage(`{"webhook":"https://example.com/h"}`),
	}
	if _, err := d.SaveNotificationChannel(ctx, bad); err == nil {
		t.Fatal("负limitflowshouldbyreject")
	}
}

// TestDeleteChannelCascadesDeliveries 锁住outsidekeyrowis：channeldeleteafterthatdeliveryhistoryoneand消lose
// （configurationallnot了，historynofromsolveread），buteventthisbodyneedkeepbelow——itcancanstillbydo notofchannelintroduceuse。
func TestDeleteChannelCascadesDeliveries(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeRealtime, `{}`)
	ev := addTestEvent(t, d, notify.EventFindingCreated, 9101, notify.Snapshot{Severity: "high"})
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	var before int
	if err := d.QueryRow(`SELECT count(*) FROM notification_deliveries WHERE channel_id=$1`, ch.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if before == 0 {
		t.Fatal("frontsetitemitemnotbecome立：notgeneratedelivery")
	}
	if err := d.DeleteNotificationChannel(ctx, ch.ID); err != nil {
		t.Fatal(err)
	}
	var after int
	if err := d.QueryRow(`SELECT count(*) FROM notification_deliveries WHERE channel_id=$1`, ch.ID).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != 0 {
		t.Fatalf("channeldeleteafterthatdeliveryshouldlevelconnectdelete，stillhave %d item", after)
	}
	var evExists bool
	if err := d.QueryRow(`SELECT EXISTS(SELECT 1 FROM notification_events WHERE id=$1)`, ev).Scan(&evExists); err != nil {
		t.Fatal(err)
	}
	if !evExists {
		t.Fatal("deletechannelnotshouldconnectcarrydeleteeventthisbody")
	}
}

// TestClaimDigestBatchHonorsCallerLimit coverageauditpointoutputofoneplaceportsub：
// summarychannelthisfrontcompletefullbypasstoken桶——allow by takeTokens 扣dropyetnotpersonuse，
// rate_per_min for digest mode毫nodouse。appearin limit alsojoinandconstraint。
func TestClaimDigestBatchHonorsCallerLimit(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()
	ch := newTestChannel(t, d, notify.KindDingTalk, NotifyModeDigest, `{}`)
	for i := 0; i < 10; i++ {
		addTestEvent(t, d, notify.EventFindingCreated, int64(7000+i), notify.Snapshot{Severity: "high"})
	}
	if _, _, err := d.FanOutPendingEvents(ctx, 100); err != nil {
		t.Fatal(err)
	}
	// get limit=3：onlycanleadto 3 item，thatremainingkeepinlibraryhere。
	got, err := d.ClaimDigestBatch(ctx, ch.ID, 3, time.Minute)
	if err != nil {
		t.Fatalf("leadgetfailed: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("shouldbycallwaylimitflowforeheaddegreeonlylead 3 item，getto %d", len(got))
	}
	// limit=0 tableshowthisroundforeheaddegreeuse尽：oneitemallnotthislead，alsonotthiserror。
	if got, err := d.ClaimDigestBatch(ctx, ch.ID, 0, time.Minute); err != nil || len(got) != 0 {
		t.Fatalf("foreheaddegreeis 0 whenshouldlead 0 itemandnoterror，getto %d item err=%v", len(got), err)
	}
}

// TestFinishFindingRetestEmitsStatusChange coverageauditpointoutputofoneplacecompleteabilitylackport：
// retestconclusionis「alreadyfixed」when，statusconfirmrealchange了，butthatitem UPDATE isdirectwritelibraryof、
// bypass了carrypassknowofversion——atisallocate了 on_status_change ofchannelforthistypestatusflowconvert
// completefullreceivenottopush，boundaryfaceabovestatus悄悄change了，运维needopenplatformjustknow。
//
// thisitemuseexample锁住「allchangestatusofpathallneedregisterstatuschangeevent」。
func TestFinishFindingRetestEmitsStatusChange(t *testing.T) {
	d := notifyTestDB(t)
	ctx := context.Background()

	tk, err := d.CreateTask("retestpushtest", "target", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer d.DeleteTask(tk.ID)
	es := d.Exploration(tk.ExplorationID)
	f, err := es.RecordFinding(ctx, RecordFindingInput{
		TaskID: tk.ID, Worker: "test", VulnClass: "SQLinjection", Name: "retesttarget",
		Severity: "high", Summary: "summary",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Exec(`DELETE FROM notification_events WHERE finding_id=$1`, f.FindingID) })

	// buildoneitemretestrecordanddirectpushtocompletestate。
	rt, _, _, err := d.CreateFindingRetest(ctx, f.FindingID, "repeatcore")
	if err != nil {
		t.Fatal(err)
	}
	if rt.ConversationID == nil {
		t.Fatal("retestshouldrelationshiponecountsession")
	}
	// retestmustfirstenter running justcanfallconclusion（andrealprocessonecause）。
	if ok, err := d.StartFindingRetest(ctx, rt.ID); err != nil || !ok {
		t.Fatalf("startretestfailed: ok=%v err=%v", ok, err)
	}
	if err := d.RecordFindingRetestResult(ctx, *rt.ConversationID, "fixed", "alreadyfixed", "evidence"); err != nil {
		t.Fatal(err)
	}
	if err := d.FinishFindingRetest(rt.ID, "completed", ""); err != nil {
		t.Fatalf("endretestfailed: %v", err)
	}

	var status string
	if err := d.QueryRow(`SELECT status FROM findings WHERE id=$1`, f.FindingID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != FindingFixed {
		t.Fatalf("retestjudgealreadyfixedafterstatusshouldis fixed，getto %s", status)
	}

	// closekeyassert：musthaveoneitemstatuschangeevent，and from/to correctconfirm。
	var snapshot []byte
	err = d.QueryRow(`SELECT snapshot FROM notification_events WHERE finding_id=$1 AND kind=$2 ORDER BY id DESC LIMIT 1`,
		f.FindingID, notify.EventFindingStatusChanged).Scan(&snapshot)
	if err != nil {
		t.Fatalf("retestjudgealreadyfixedshouldregisterstatuschangepushevent（elsethenallocate了 on_status_change ofchannelreceivenotto）: %v", err)
	}
	var snap notify.Snapshot
	if err := json.Unmarshal(snapshot, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.FromStatus != "pending" || snap.ToStatus != FindingFixed {
		t.Fatalf("snapshotofstatusflowconvertnotfor: %s → %s", snap.FromStatus, snap.ToStatus)
	}
	// snapshotneedcarryrenderplaceneedfield，elsethenpushoutputcomeisempty壳。
	if snap.Name != "retesttarget" || snap.Severity != "high" {
		t.Fatalf("snapshotlackrenderfield: %+v", snap)
	}
}
