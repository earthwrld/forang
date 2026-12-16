package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// thisfileisdeliverytaskofleadgetandstatusflowconvert。
//
// leadgetuse「租约」andnonlongtransaction：torowsetis sending andto next_attempt_at pushtonotcomedois
// 租约toperiodwhentime，submittransactionafteragaingodonetworkdelivery。thissampledeliveryperiodtimenotholdhavedatabase锁——
// networkrequestcancan耗whencountsecond（customerendtimeout 15 second），occupy着row锁notputsession拖垮samelibraryofthatitwriteoperation。
//
// generationpriceisprocessifindelivery途in崩溃，rowsessionstopin sending。thisis**canself愈**of：租约toperiodafter
// next_attempt_at fallenterpassedgo，belowoneroundleadgetsessiontosameonerowheavynew捞seem（seeleadgetitemitemhereof
// state IN ('pending','sending')）。retrycountcountinleadgetwhenthenalready +1，so崩溃will notbuildbecome
// nolimitretry——MaxNotifyAttempts secondarymachinesessionusecompleteafterfallenter failed etcmanualprocess。

// MaxNotifyAttempts isoneitemdeliveryofmostbigattemptsecondarycount（containfirstsecondary）。
// defineinthishereandnondeliveryenginehere：itisstatusmachineitselfofstrategy，engineonlyisexecutionone。
const MaxNotifyAttempts = 3

// MaxDigestBatchSize issinglecountsummarybatchonesecondarymostmultiplemergeandmultiple少itemdelivery。
//
// existinofmanagebyis资source：onecountsummarycycleinsidesuch asresult扫outputhow manyten thousandcountvulnerability（completefullcancan——onesecondaryfullvolumescan
// thencandoto），notsetaboveboundaryofwordleadgetsessiontoallrowreadenterinsideexist、renderbecomeoneitemexceedlongmessage，
// 然afterbychanneloflengthlimit截dropbig半——since浪费insideexist，又**silentloselose**by截dropofthatsomevulnerability。
// setaboveboundaryafter，exceedoutputofsomekeepinlibraryherebecomeisbelowonecountbatch，belowcountcycleself然sendoutputgo，will notlose。
//
// get 500 ofrelyaccording to：itisrenderbecomemessageafterin企微 4096 bytelimitinsidestill"havecontentcanread"ofvolumelevel；
// againbigalsoonlyislettruncatehappeninmorerelyafterofbitsetandalready。
const MaxDigestBatchSize = 500

// NotificationDelivery isoneitemdeliverytask，containrenderplaceneedofchannelconfigurationandeventsnapshot。
type NotificationDelivery struct {
	ID            int64           `json:"id"`
	EventID       int64           `json:"event_id"`
	ChannelID     int64           `json:"channel_id"`
	State         string          `json:"state"`
	Attempts      int             `json:"attempts"`
	NextAttemptAt time.Time       `json:"next_attempt_at"`
	LastError     string          `json:"last_error"`
	BatchID       *int64          `json:"batch_id,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	SentAt        *time.Time      `json:"sent_at,omitempty"`
	Snapshot      json.RawMessage `json:"snapshot,omitempty"`
	// connectmergeloadofrenderabovebelowtext，notenter JSON（by server layergroupinstall DTO）。
	Channel *NotificationChannel `json:"-"`
	// FindingID/EventKind fromeventcarryoutput，supplyhistorycolumntabledirectskipconvertvulnerabilitydetails。
	FindingID int64  `json:"finding_id,string"`
	EventKind string `json:"event_kind"`
	// ChannelName/ChannelKind iscolumntableshowuseof冗remainingfield，省dropfrontendtwosecondarycheckinquire。
	ChannelName string `json:"channel_name"`
	ChannelKind string `json:"channel_kind"`
}

const notificationDeliveryCols = `d.id, d.event_id, d.channel_id, d.state, d.attempts, d.next_attempt_at,
       d.last_error, d.batch_id, d.created_at, d.sent_at`

// joinedDeliveryQuery isdeliveryrowofsystemonereadshape：delivery + eventsnapshot + channelconfiguration。
// renderoneitemmessagethreeonelackonenotcan，divideopenchecksessionwriteoutputthreesecondary往返。
const joinedDeliveryQuery = `SELECT ` + notificationDeliveryCols + `,
       e.snapshot, e.kind, e.finding_id,
       c.id, c.name, c.kind, c.enabled, c.config, c.mode, c.filter, c.rate_per_min
FROM notification_deliveries d
JOIN notification_events e ON e.id = d.event_id
JOIN notification_channels c ON c.id = d.channel_id`

func scanNotificationDelivery(sc interface{ Scan(...any) error }) (*NotificationDelivery, error) {
	var (
		dl        NotificationDelivery
		lastErr   sql.NullString
		batchID   sql.NullInt64
		sentAt    sql.NullTime
		snapshot  []byte
		eventKind string
		channel   NotificationChannel
		chEnabled bool
	)
	if err := sc.Scan(&dl.ID, &dl.EventID, &dl.ChannelID, &dl.State, &dl.Attempts, &dl.NextAttemptAt,
		&lastErr, &batchID, &dl.CreatedAt, &sentAt,
		&snapshot, &eventKind, &dl.FindingID,
		&channel.ID, &channel.Name, &channel.Kind, &chEnabled, &channel.Config, &channel.Mode, &channel.Filter, &channel.RatePerMin); err != nil {
		return nil, err
	}
	dl.LastError = lastErr.String
	if batchID.Valid {
		dl.BatchID = &batchID.Int64
	}
	if sentAt.Valid {
		dl.SentAt = &sentAt.Time
	}
	dl.Snapshot = json.RawMessage(snapshot)
	dl.EventKind = eventKind
	dl.ChannelName = channel.Name
	dl.ChannelKind = channel.Kind
	channel.Enabled = &chEnabled
	dl.Channel = &channel
	return &dl, nil
}

// claimQuery descriptiononesecondaryleadget：firstby sel selectoutput候selectandadd锁，againtoit们setis sending and
// 延long租约。sel hereof lease bitsetbycallwayuse $n occupybitandselfrowpassjoin。
type claimQuery struct {
	sql  string
	args []any
}

// ClaimRealtimeDeliveries leadget某channelonebatchtoperiodofreal-timedelivery，mostmultiple limit item。
//
// 刻meaningby**singlecountchannel**leadgetandnotis「fullscopeleadonebatchagain挑着send」：limitflow闸indeliveryengineherebychannel
// 维护，onlyhavefirstknowthiscountchannelthisoneroundstillcansendhow manyitem、againgoleadsamesamplemultipleofrow，limitflowjustwill not消耗
// retrysecondarycount。ifreversepassedcomefirstleadafter弃，bylimitflow挡belowofrowalreadythroughbycountpassedonesecondary attempts，
// 3 secondarypredictcalculatesessionbypure粹ofetcwait耗光，mostafterfallenter failed。
//
// itemitemcontain「租约alreadyexpiredof sending」——thatis崩溃self愈offallpoint。lease mustobviousbigatsinglesecondary
// deliveryofmost坏耗when（channel HTTP customerendtimeout 15 second），elsethensameonerowsessionbytwocount dispatcher
// samewhendelivery。samewhen挡dropalreadystopusechannel：stopuseoperationalreadytoexistvolumedeliverymarkis skipped，
// thishereagain拦oneway，avoidstopuseandleadgetandsendwhenof漏net。
func (d *DB) ClaimRealtimeDeliveries(ctx context.Context, channelID int64, limit int, lease time.Duration) ([]*NotificationDelivery, error) {
	if limit <= 0 {
		return nil, nil
	}
	return d.claimDeliveries(ctx, lease, claimQuery{
		sql: `SELECT dd.id FROM notification_deliveries dd
JOIN notification_channels c ON c.id = dd.channel_id
WHERE dd.channel_id = $1 AND dd.state IN ($2,$3) AND dd.next_attempt_at <= now()
  AND c.enabled AND c.mode = $4
ORDER BY dd.next_attempt_at, dd.id
FOR UPDATE OF dd SKIP LOCKED
LIMIT $5`,
		args: []any{channelID, NotifyStatePending, NotifyStateSending, NotifyModeRealtime, limit},
	}, nil)
}

// DigestBatchDue reportthischanneliselsealready攒够onecounttoperiodbatch：existinwaitsenddelivery，and**most老ofthatitem**
// year龄alreadyreachtosummarycycle。
//
// determinerelyaccording toismost老deliveryofyear龄andnon墙abovewhen钟：thissample刚build好ofchannelwill notbecauseisforcompletetowholepointand
// 立刻吐outputoneitemonlyhaveoneitemof「summary」，积compress很久ofbatchalsowill notagainwhiteetconeround。
//
// and ClaimDigestBatch divideopenisbecauseissemanticnotsame：thisfunctioncountonlybackanswer「thisnotthissend」，
// andleadgetneedgetgothischannel**all**waitsendrow（includeyetnotfullyear龄ofthatsome）——elsethenonecountcycle
// sessionbysplitbecomemultipleitemmessage，summarythenlosegomeaningmeaning了。
func (d *DB) DigestBatchDue(ctx context.Context, channelID int64, minAge time.Duration) (bool, error) {
	var due bool
	err := d.QueryRowContext(ctx, `SELECT EXISTS (
  SELECT 1 FROM notification_deliveries d
  JOIN notification_channels c ON c.id = d.channel_id
  WHERE d.channel_id = $1 AND d.state IN ($2,$3) AND c.enabled
  GROUP BY d.channel_id
  HAVING min(d.created_at) <= now() - make_interval(secs => $4)
)`, channelID, NotifyStatePending, NotifyStateSending, int64(minAge.Seconds())).Scan(&due)
	return due, err
}

// ClaimDigestBatch leadget某channelcurrenttoperiodofwaitsenddelivery，doisonecountsummarybatch，
// singlebatchmostmultiple MaxDigestBatchSize item。
//
// samebatchofalldeliverytotalenjoy batch_id，usecollectmergehereofmostsmall id dobatchnumber（stableset、canread、
// no need toforeheadoutsidesequencecolumn）。retrywhenuse COALESCE keeporiginalbatchnumber，use「thisbatch N itemisonestartsendof」
// inmultiplesecondaryretryafterstillbecome立。
//
// by id upgradesequencegetfront N itemandnonrandommachineget：most早generateofdeliverymostfirstsendoutputgo，积compresswhenwill notappear
// 「newvulnerabilityfirstsend、老vulnerability永远arrangeinafterface」of饥饿。
func (d *DB) ClaimDigestBatch(ctx context.Context, channelID int64, limit int, lease time.Duration) ([]*NotificationDelivery, error) {
	if limit <= 0 {
		return nil, nil
	}
	// limit is**insideexistaboveboundary**，callwaypass MaxDigestBatchSize；thishereagain夹oneway，
	// 防止callwaypassenteronecountmorebigofvalue。
	//
	// 刻meaningnotconnectreceive「limitflowforeheaddegree」充whenbatchsize：limitflowofsinglebitismessageitemcount——onecountbatchonlysend
	// oneitemmessage、消耗onecounttoken，by server layerof takeTokens 扣除——and「onebatchinstallhow manyitem
	// vulnerability」istwocountnotsameofvolume纲。oncethroughis了let rate_per_min for digest take effectandtoeachround
	// requestpredictcalculatepassentercomewhenbatchsize，result rate=20/min ofchanneleachbatchonlyinstall 1 itemvulnerability，
	// digest exittransformbecomecarrysummarytext案ofreal-timepush。needchangelimitflowpleasechange takeTokens of want，
	// notneedmovethishere。
	if limit > MaxDigestBatchSize {
		limit = MaxDigestBatchSize
	}
	out, err := d.claimDeliveries(ctx, lease, claimQuery{
		sql: `SELECT dd.id FROM notification_deliveries dd
JOIN notification_channels c ON c.id = dd.channel_id
WHERE dd.channel_id = $1 AND dd.state IN ($2,$3) AND dd.next_attempt_at <= now() AND c.enabled
ORDER BY dd.id
FOR UPDATE OF dd SKIP LOCKED
LIMIT $4`,
		args: []any{channelID, NotifyStatePending, NotifyStateSending, limit},
	}, func(tx *sql.Tx, ids []int64) error {
		batchID := ids[0]
		for _, id := range ids {
			if id < batchID {
				batchID = id
			}
		}
		ph, idArgs := placeholders(2, ids)
		_, err := tx.ExecContext(ctx, `UPDATE notification_deliveries SET batch_id = COALESCE(batch_id, $1)
WHERE id IN (`+ph+`)`, append([]any{batchID}, idArgs...)...)
		return err
	})
	return out, err
}

// claimDeliveries execution「selectget + set sending 延long租约 + readcompleterow」，fullinonecounttransactionhere。
// postClaim isoptionalofadditionalstep（summarybatchuseitwriteenter batch_id）。
func (d *DB) claimDeliveries(ctx context.Context, lease time.Duration, cq claimQuery, postClaim func(*sql.Tx, []int64) error) ([]*NotificationDelivery, error) {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // submitsuccessafteris no-op

	ids, err := selectForClaim(ctx, tx, cq.sql, cq.args...)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, tx.Commit()
	}
	// set sending andto next_attempt_at pushtonotcome：thiscountnotcomewhen刻i.e.租约toperiodwhentime，
	// 「租约nottoperiod」and「nottoretrywhentime」thereforetotalusesameonecountitemitemtablereach，notneedneednewcolumn。
	ph, idArgs := placeholders(3, ids)
	if _, err := tx.ExecContext(ctx, `UPDATE notification_deliveries
SET state=$1, attempts=attempts+1, next_attempt_at=now()+make_interval(secs => $2)
WHERE id IN (`+ph+`)`,
		append([]any{NotifyStateSending, lease.Seconds()}, idArgs...)...); err != nil {
		return nil, err
	}
	if postClaim != nil {
		if err := postClaim(tx, ids); err != nil {
			return nil, err
		}
	}
	out, err := loadDeliveriesTx(ctx, tx, ids)
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

func selectForClaim(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func loadDeliveriesTx(ctx context.Context, tx *sql.Tx, ids []int64) ([]*NotificationDelivery, error) {
	ph, args := placeholders(1, ids)
	rows, err := tx.QueryContext(ctx, joinedDeliveryQuery+` WHERE d.id IN (`+ph+`) ORDER BY d.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*NotificationDelivery{}
	for rows.Next() {
		dl, err := scanNotificationDelivery(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, dl)
	}
	return out, rows.Err()
}

// MarkDeliveriesSent toonebatchdeliverymarkisalreadysendreach。
func (d *DB) MarkDeliveriesSent(ctx context.Context, ids []int64) error {
	ph, args := placeholders(2, ids)
	if len(args) == 0 {
		return nil
	}
	_, err := d.ExecContext(ctx, `UPDATE notification_deliveries
SET state=$1, sent_at=now(), last_error='' WHERE id IN (`+ph+`)`, append([]any{NotifyStateSent}, args...)...)
	return err
}

// RescheduleDeliveries toonebatchdeliveryexitback pending andpushafterretrywhentime。
//
// exitback pending andnotisintroduceenternewofintimestatus，isis了let「still剩how manysecondarymachinesession」onlybyonecountgroundway
// tablereach（MaxNotifyAttempts），avoidstatusmachineofdivide支randomretrystrategy膨胀。
func (d *DB) RescheduleDeliveries(ctx context.Context, ids []int64, delay time.Duration, errMsg string) error {
	ph, args := placeholders(4, ids)
	if len(args) == 0 {
		return nil
	}
	_, err := d.ExecContext(ctx, `UPDATE notification_deliveries
SET state=$1, next_attempt_at=now()+make_interval(secs => $2), last_error=$3
WHERE id IN (`+ph+`)`,
		append([]any{NotifyStatePending, delay.Seconds(), truncateNotifyError(errMsg)}, args...)...)
	return err
}

// DeferDeliveries toonebatchdeliveryexitback pending、immediatelycanagainlead，and**撤销leadgetwhencountofthatonesecondaryattempt**。
//
// use途onlyhaveonecount：summarymessagebychannellengthlimitsegmentsendwhen，notinstallenterthisitemofentryneedkeeptobelowonebatch。
// thatnotisfailed，sonotthis消耗retrypredictcalculate——leadgetwhen attempts alreadythrough乐观ground +1 了，
// thisheremust减backgo。elsethenonecount 500 itemof积compresssessionbyeachsegment 20 itemcutbecome 25 segment，
// taildepartmententryinth 3 segmentthenby MaxNotifyAttempts judgebecome failed，andit们fromnotoutputpassedanywrong。
//
// GREATEST(...,0) 兜住「havepersonmanualheavysendto attempts clearzeroafter又gotothishere」of情况，
// notletcountcountchangebecome负count。
func (d *DB) DeferDeliveries(ctx context.Context, ids []int64, reason string) error {
	ph, args := placeholders(3, ids)
	if len(args) == 0 {
		return nil
	}
	_, err := d.ExecContext(ctx, `UPDATE notification_deliveries
SET state=$1, attempts=GREATEST(attempts-1, 0), next_attempt_at=now(), last_error=$2
WHERE id IN (`+ph+`)`,
		append([]any{NotifyStatePending, truncateNotifyError(reason)}, args...)...)
	return err
}

// FailDeliveries toonebatchdeliverymarkisfinalfailed，etcwaitmanualindeliveryhistoryhereheavysend。
func (d *DB) FailDeliveries(ctx context.Context, ids []int64, errMsg string) error {
	// occupybit符from $3 start：$1 is state、$2 is last_error。
	ph, args := placeholders(3, ids)
	if len(args) == 0 {
		return nil
	}
	_, err := d.ExecContext(ctx, `UPDATE notification_deliveries SET state=$1, last_error=$2 WHERE id IN (`+ph+`)`,
		append([]any{NotifyStateFailed, truncateNotifyError(errMsg)}, args...)...)
	return err
}

// RetryNotificationDelivery manualheavysendoneitemdelivery：resetis pending、clearzeroretrycountcount、
// immediatelytoperiod。clearcountcountis刻meaningof——manualpoint「heavysend」meaning味着fronthow manysecondaryfailedofreasonalreadybyprocess，
// againgetoldcountcountlimititnoreason。
func (d *DB) RetryNotificationDelivery(ctx context.Context, id int64) error {
	res, err := d.ExecContext(ctx, `UPDATE notification_deliveries
SET state=$2, attempts=0, next_attempt_at=now(), last_error=''
WHERE id=$1 AND state IN ($3,$4)`, id, NotifyStatePending, NotifyStateFailed, NotifyStateSkipped)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("delivery %d not existinorcurrentstatusnotallowheavysend", id)
	}
	return nil
}

// NotificationDeliveryFilter isdeliveryhistoryofcheckinquireitemitem。
type NotificationDeliveryFilter struct {
	ChannelID int64
	State     string
	EventKind string
}

func (f NotificationDeliveryFilter) where() (string, []any) {
	var conds []string
	var args []any
	if f.ChannelID > 0 {
		args = append(args, f.ChannelID)
		conds = append(conds, fmt.Sprintf("d.channel_id=$%d", len(args)))
	}
	if f.State != "" {
		args = append(args, f.State)
		conds = append(conds, fmt.Sprintf("d.state=$%d", len(args)))
	}
	if f.EventKind != "" {
		args = append(args, f.EventKind)
		conds = append(conds, fmt.Sprintf("e.kind=$%d", len(args)))
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// ListNotificationDeliveries dividepagereturndeliveryhistory，newofinfront。
func (d *DB) ListNotificationDeliveries(ctx context.Context, f NotificationDeliveryFilter, page, pageSize int) ([]*NotificationDelivery, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}
	where, args := f.where()

	var total int
	if err := d.QueryRowContext(ctx, `SELECT count(*) FROM notification_deliveries d
JOIN notification_events e ON e.id = d.event_id`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := fmt.Sprintf("%s%s ORDER BY d.id DESC LIMIT $%d OFFSET $%d",
		joinedDeliveryQuery, where, len(args)+1, len(args)+2)
	rows, err := d.QueryContext(ctx, q, append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []*NotificationDelivery{}
	for rows.Next() {
		dl, err := scanNotificationDelivery(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, dl)
	}
	return out, total, rows.Err()
}

// truncateNotifyError toerrorinformation截tocolumncanconnectreceiveoflength。channelreturnofresponsebodycancan很long
// （passuse Webhook hittoselfbuildservicewhen尤甚），nottruncatesessionlethistorycolumntableofpayload膨胀。
func truncateNotifyError(msg string) string {
	const max = 500
	if len(msg) <= max {
		return msg
	}
	// bycharacterboundarybackexit，avoidkeepbelow半count UTF-8 characterletfrontendshowbecome乱code。
	cut := max
	for cut > 0 && !isUTF8Start(msg[cut]) {
		cut--
	}
	return msg[:cut] + "…"
}

func isUTF8Start(b byte) bool { return b&0xC0 != 0x80 }

// placeholders generatefrom start startof $n occupybitstringandforshouldparameter，supply IN (...) useuse。
// examplesuch as start=3, ids=[7,8] → "$3,$4", [7,8]。
func placeholders(start int, ids []int64) (string, []any) {
	ph := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		ph = append(ph, fmt.Sprintf("$%d", start+i))
		args = append(args, id)
	}
	return strings.Join(ph, ","), args
}
