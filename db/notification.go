package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Autumn-27/artex/notify"
)

// thisfileis IM pushofchannelconfigurationandeventlayer。deliverytaskofleadgetandstatusflowconvertsee
// db/notification_delivery.go。
//
// twoitemnotvariable，changethiscountfilewhen务mustmaintain：
//
//  1. writevulnerabilityoftransaction(RecordFindingTx)onlycall InsertNotificationEventTx doonesecondary盲插，
//     notreadanypassknoweach othercloseoftable、notdopassedfiltermatch。anyinthishereintroduceenterofreadoperationallcancanbecauseis
//     userallocatewrongofpassedfilteritemitemand污染甚至in止vulnerabilitywriteentertransaction。
//  2. passedfiltermatch永noterror：configuration畸shapeonelawby「hit」process(see notify.Match)。宁canmultiplepush，
//     notcan漏push。

// ErrNotificationChannelNotFound channelnot existin。
var ErrNotificationChannelNotFound = errors.New("passknowchannelnot existin")

// deliverystatus。
const (
	NotifyStatePending = "pending" // waitsend
	NotifyStateSending = "sending" // alreadybycertain dispatcher leadget，租约nottoperiod
	NotifyStateSent    = "sent"    // alreadysendreach
	NotifyStateFailed  = "failed"  // retry耗尽orpermanentfailed，canmanualheavysend
	NotifyStateSkipped = "skipped" // channelalreadystopuse，notagainsend
)

// pushmode。
const (
	NotifyModeRealtime = "realtime"
	NotifyModeDigest   = "digest"
)

// ValidNotifyMode whitenamesinglecheckpushmode（and findings.status samemanage：no need DB CHECK，
// 便ataftercontinueextension）。
func ValidNotifyMode(m string) bool {
	return m == NotifyModeRealtime || m == NotifyModeDigest
}

// NotificationChannel isonecountchannelrealexampleconfiguration。Config and Filter maintainoriginal JSON，
// parseexchangeto notify package——db layernotunderstandit们offieldcontainmeaning。
type NotificationChannel struct {
	ID     int64           `json:"id"`
	Name   string          `json:"name"`
	Kind   string          `json:"kind"`
	Mode   string          `json:"mode"`
	Config json.RawMessage `json:"config"`
	Filter json.RawMessage `json:"filter"`
	// Enabled usepointerisis了areadivide「notpassthiscountfield」and「explicitpass false」——
	// frontendopenclosecontrolitemonlysubmitbychangemoveoffield。
	Enabled    *bool     `json:"enabled,omitempty"`
	RatePerMin int       `json:"rate_per_min"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	// 健康巡inspect（notify_health.go each 6h probe）：HealthOk is nil tableshowfromnot巡inspect。
	HealthOk  *bool     `json:"health_ok,omitempty"`
	HealthAt  time.Time `json:"health_at,omitempty"`
	HealthErr string    `json:"health_err,omitempty"`
}

// IsEnabled returnchanneliselseenable；Enabled is nil（notload）whenbyenableprocess。
func (c *NotificationChannel) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }

// NotificationEvent isoneitemeventfact。
type NotificationEvent struct {
	ID        int64           `json:"id"`
	Kind      string          `json:"kind"`
	FindingID int64           `json:"finding_id"`
	Snapshot  json.RawMessage `json:"snapshot"`
	CreatedAt time.Time       `json:"created_at"`
}

const notificationChannelCols = `id, name, kind, enabled, config, mode, filter, rate_per_min, created_at, updated_at,
COALESCE(health_ok::text, '') AS health_ok, COALESCE(health_at::text, '') AS health_at, COALESCE(health_err, '') AS health_err`

func scanNotificationChannel(sc interface{ Scan(...any) error }) (*NotificationChannel, error) {
	var c NotificationChannel
	var enabled bool
	var hOk, hAt string
	if err := sc.Scan(&c.ID, &c.Name, &c.Kind, &enabled, &c.Config, &c.Mode, &c.Filter, &c.RatePerMin, &c.CreatedAt, &c.UpdatedAt, &hOk, &hAt, &c.HealthErr); err != nil {
		return nil, err
	}
	c.Enabled = &enabled
	// health_ok/health_at by COALESCE becomecharacterstring：'' = fromnot巡inspect，true/false = already巡inspect
	if hOk == "true" || hOk == "false" {
		v := hOk == "true"
		c.HealthOk = &v
		if t, err := time.Parse("2006-01-02 15:04:05.999999-07", strings.TrimSpace(hAt)); err == nil {
			c.HealthAt = t
		}
	}
	return &c, nil
}

// ListNotificationChannels returnallchannelrealexample，enableofarrangeinfrontface、samelevelby id。
// arrangesequenceputin SQL hereisis了let UI and dispatcher looktosameonecountstablesetsmoothsequence。
func (d *DB) ListNotificationChannels(ctx context.Context) ([]*NotificationChannel, error) {
	rows, err := d.QueryContext(ctx, `SELECT `+notificationChannelCols+` FROM notification_channels
ORDER BY enabled DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*NotificationChannel{}
	for rows.Next() {
		c, err := scanNotificationChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// NotificationChannelByID getsinglecountchannel。
func (d *DB) NotificationChannelByID(ctx context.Context, id int64) (*NotificationChannel, error) {
	row := d.QueryRowContext(ctx, `SELECT `+notificationChannelCols+` FROM notification_channels WHERE id=$1`, id)
	c, err := scanNotificationChannel(row)
	if err == sql.ErrNoRows {
		return nil, ErrNotificationChannelNotFound
	}
	return c, err
}

// SaveNotificationChannel createorupdateonecountchannel。
//
// updatewhenonlycoveragecallwayexplicittooutputoffield（non nil / nonempty），thissamplefrontendcanbysubmitscopedepartment
// modifyof抽屉tablesingle，andnotmustbackpass config herethatsomeitnotshowoffield——backpassreverseandsessionbuildbecome
// 「covercodevaluetorealkeycoveragedrop」of事故。
func (d *DB) SaveNotificationChannel(ctx context.Context, c *NotificationChannel) (int64, error) {
	if c.Mode == "" {
		c.Mode = NotifyModeRealtime
	}
	// thishere刻meaning**not**for 0 doanyadd工：0 ismergewayconfiguration，containmeaningis「notlimitflow」。
	//
	// oncethroughwritebecome `if c.RatePerMin <= 0 { c.RatePerMin = defaultvalue }`，thismeaningis「notpointscheduled
	// tocountsafefulldefault」，butthatto「explicitsetbecome 0」alsoonestart吞drop了——documentation、UI promptand
	// takeTokens allto 0 explainisnotlimitflow，onlythishere悄悄changebecome 20（DingTalk/企微/Telegram）
	// or 100（Feishu），operationonebyisputopen了limitflow、practicalby 20/minute卡着andnoanyprompt。
	//
	// 「notpointset」and「explicit 0」ofareado notonlyhavecallwayknow（requestbodyherefielddefault vs clarifypass 0），
	// sodefaultvalueby server layerinfielddefaultwhenfill，see notifyCreateChannel。
	if c.RatePerMin < 0 {
		return 0, errors.New("limitflowvaluecannotis负")
	}
	if c.Config == nil {
		c.Config = json.RawMessage(`{}`)
	}
	if c.Filter == nil {
		c.Filter = json.RawMessage(`{}`)
	}
	enabled := c.IsEnabled()

	if c.ID == 0 {
		var id int64
		err := d.QueryRowContext(ctx, `INSERT INTO notification_channels(name,kind,enabled,config,mode,filter,rate_per_min)
VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
			c.Name, c.Kind, enabled, string(c.Config), c.Mode, string(c.Filter), c.RatePerMin).Scan(&id)
		return id, err
	}
	res, err := d.ExecContext(ctx, `UPDATE notification_channels
SET name=$2, kind=$3, enabled=$4, config=$5, mode=$6, filter=$7, rate_per_min=$8
WHERE id=$1`,
		c.ID, c.Name, c.Kind, enabled, string(c.Config), c.Mode, string(c.Filter), c.RatePerMin)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return 0, ErrNotificationChannelNotFound
	}
	return c.ID, nil
}

// SetNotificationChannelEnabled switchstartstop。
//
// stopuseonecountchannelwhen，toityetnotsendoutputofdeliveryoneandmarkis skipped：elsethenheavynewenableafter
// session突然receivetoonebatch「stopuseperiodtime积compress」ofoldvulnerability，when效alreadyloseandallow易mistakejudgeisnew。
func (d *DB) SetNotificationChannelEnabled(ctx context.Context, id int64, enabled bool) error {
	return d.WithEvidenceTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE notification_channels SET enabled=$2 WHERE id=$1`, id, enabled)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotificationChannelNotFound
		}
		if !enabled {
			if _, err := tx.ExecContext(ctx, `UPDATE notification_deliveries SET state=$2, last_error=$3
WHERE channel_id=$1 AND state IN ($4,$5)`,
				id, NotifyStateSkipped, "channelalreadystopuse", NotifyStatePending, NotifyStateSending); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteNotificationChannel deletechannel。thatdeliveryhistoryrandomoutsidekeylevelconnectdelete
// （channelconfigurationallnot了，historynofromsolveread）。
func (d *DB) DeleteNotificationChannel(ctx context.Context, id int64) error {
	res, err := d.ExecContext(ctx, `DELETE FROM notification_channels WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotificationChannelNotFound
	}
	return nil
}

// RecordNotificationEventTx incallwayoftransactionhere**尽力**writeenteroneitempushevent。
//
// thisisvulnerabilitywriteenterpathaboveonlyoneofpassknoweach otherclosechangemove：onesecondary INSERT，notreadanytable、notknowchannel、
// notrunpassedfilter。transactionsubmiti.e.保proof「vulnerabilityfalllibrary」and「pushtaskexistin」originalsubonecause，
// not existinsubmitsuccessyetnotenterqueue、messagepermanentloseloseofwindow。
//
// twocountclosekeysetcount，allnotisrandomhandwriteof：
//
//  1. **iswhatuse SAVEPOINT**：PostgreSQL heretransactioninside任onelanguagesentenceerrorsessionletwholecounttransactionenter
//     aborted status，thisafteralllanguagesentence（contain COMMIT）onelawfailed。so「ignorethisitem INSERT
//     oferror、letcallwaycontinuesubmit」in PG hereisdonottoof——除nonusesavepointtoerror隔离in
//     thisoneitemlanguagesentenceabove。nosavepoint，thenonly剩「whole笔rollback」thisonecountoption。
//
//  2. **iswhatwhole笔rollbackiswrongof**：pushis便利feature，vulnerabilityrecordjustisproductthisbody。onecountpassknow
//     tableofissue（oldlibrarynot迁move、磁disk瞬whenfailure）notthislethighdangervulnerabilityexistnotenterlibrary。sothishere隔离
//     error、recordlog、return false，letvulnerabilitywriteenterlightusuallysubmit——generationpriceislosedropthisoneitempush。
//     return bool andnon error is刻meaningof：callwaynotthistoitwhendosessionaffectwriteenterbecome败oferror。
func RecordNotificationEventTx(ctx context.Context, tx *sql.Tx, kind string, findingID int64, snap notify.Snapshot) bool {
	raw, err := json.Marshal(snap)
	if err != nil {
		log.Printf("[notify] sequencecolumntransformpusheventfailed finding=%d: %v", findingID, err)
		return false
	}
	if _, err := tx.ExecContext(ctx, `SAVEPOINT notify_event`); err != nil {
		log.Printf("[notify] establishsavepointfailed finding=%d: %v", findingID, err)
		return false
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO notification_events(kind,finding_id,snapshot) VALUES($1,$2,$3)`,
		kind, findingID, string(raw)); err != nil {
		log.Printf("[notify] writeenterpusheventfailed finding=%d（vulnerabilityrecordnotreceiveaffect）: %v", findingID, err)
		// rollbacktosavepoint，totransactionfrom aborted statushere救backcome。
		if _, rbErr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT notify_event`); rbErr != nil {
			log.Printf("[notify] rollbacktosavepointfailed finding=%d: %v", findingID, rbErr)
		}
		return false
	}
	// releasesavepoint，avoidlongtransactionhere积攒nouseofsavepoint。
	_, _ = tx.ExecContext(ctx, `RELEASE SAVEPOINT notify_event`)
	return true
}

// AddNotificationEvent is InsertNotificationEventTx ofstandalonetransactionversion，supplynotin
// sincehavetransactionhereofcallpointuseuse（such aschannelof「sendtestmessage」，itnoreal finding）。
func (d *DB) AddNotificationEvent(ctx context.Context, kind string, findingID int64, snap notify.Snapshot) (int64, error) {
	raw, err := json.Marshal(snap)
	if err != nil {
		return 0, fmt.Errorf("sequencecolumntransformpassknoweventsnapshotfailed: %w", err)
	}
	var id int64
	err = d.QueryRowContext(ctx, `INSERT INTO notification_events(kind,finding_id,snapshot) VALUES($1,$2,$3) RETURNING id`,
		kind, findingID, string(raw)).Scan(&id)
	return id, err
}

// FanOutPendingEvents toyetnotdividesendofvulnerabilityeventbycurrentenableofchanneldisplayopenbecomedeliverytask，
// returnthisroundprocessofeventcountandcreateofdeliverycount。
//
// wholeroundoperationinonecounttransactionhere：eventuse FOR UPDATE SKIP LOCKED leadget，multipleprocesssamewhenrun
// alsorespectiveleadtonotsameofrow（itemeyeherearchivequeuecolumnofleadgetuseofissameonesethandway，see
// db/task_archives.go of completeNextArchiveJob）。
//
// passedfiltermatch刻meaningputin Go sideandnon SQL：channelofpassedfilteritemitemisonegroupoptionalfieldof JSONB，
// use SQL tablereachsixtypegroupmergeofmatchsessionletcheckinquire难by维护，andchannelcountvolumeis「personhandallocateofhow manyitem」，
// fullvolumeloadafterininsideexisthereone by oneitemcompareformore快alsobettertest。
//
// nothitanychannelofeventsamesamplesessionbymark fanned_out ——elsethenitsession永远keepinwaitdividesendcollectmergehere，
// each tick byheavy扫one遍。
func (d *DB) FanOutPendingEvents(ctx context.Context, limit int) (eventCount, deliveryCount int, err error) {
	if limit <= 0 {
		limit = 200
	}
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback() //nolint:errcheck // submitsuccessafteris no-op

	channels, err := listEnabledNotificationChannelsTx(ctx, tx)
	if err != nil {
		return 0, 0, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, kind, finding_id, snapshot FROM notification_events
WHERE NOT fanned_out ORDER BY id FOR UPDATE SKIP LOCKED LIMIT $1`, limit)
	if err != nil {
		return 0, 0, err
	}
	var (
		events      []NotificationEvent
		parsedSnaps []notify.Snapshot
	)
	for rows.Next() {
		var ev NotificationEvent
		if err := rows.Scan(&ev.ID, &ev.Kind, &ev.FindingID, &ev.Snapshot); err != nil {
			rows.Close()
			return 0, 0, err
		}
		var snap notify.Snapshot
		// snapshotis我们selfselfwriteof，theoryabovemustsetcanparse；parsefailednot阻breakdeliveryprocess，
		// butthisitemeventsessionbecausefieldfullemptyandbyallcarrypassedfilteritemitemofchannelskippassed——宁can少pushoneitem
		// alsonotletonecount坏row卡死wholecountqueuecolumn。
		_ = json.Unmarshal(ev.Snapshot, &snap)
		// kind byrowinsidevalueis准：snapshotherethatportionisrenderuseof副this，cancanbyoldversionwritepassed。
		snap.Kind = ev.Kind
		events = append(events, ev)
		parsedSnaps = append(parsedSnaps, snap)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}
	if len(events) == 0 {
		return 0, 0, tx.Commit()
	}

	type pending struct {
		eventID   int64
		channelID int64
	}
	var toInsert []pending
	for i, snap := range parsedSnaps {
		for _, ch := range channels {
			if !notify.Match(notify.ParseFilter(ch.Filter), snap) {
				continue
			}
			toInsert = append(toInsert, pending{eventID: events[i].ID, channelID: ch.ID})
		}
	}
	if len(toInsert) > 0 {
		var (
			vals []string
			args []any
		)
		for _, p := range toInsert {
			vals = append(vals, fmt.Sprintf("($%d,$%d)", len(args)+1, len(args)+2))
			args = append(args, p.eventID, p.channelID)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO notification_deliveries(event_id,channel_id) VALUES `+strings.Join(vals, ","), args...); err != nil {
			return 0, 0, err
		}
	}

	// markthisroundeventalreadydividesend。nothitanychannelofeventalsoonestartmark（seefunctioncountcomment）。
	ids := make([]string, 0, len(events))
	markArgs := make([]any, 0, len(events))
	for _, ev := range events {
		markArgs = append(markArgs, ev.ID)
		ids = append(ids, fmt.Sprintf("$%d", len(markArgs)))
	}
	if _, err := tx.ExecContext(ctx, `UPDATE notification_events SET fanned_out=true WHERE id IN (`+strings.Join(ids, ",")+`)`, markArgs...); err != nil {
		return 0, 0, err
	}
	return len(events), len(toInsert), tx.Commit()
}

// listEnabledNotificationChannelsTx intransactionheregetenableinofchannel。countvolume很少，
// notdodividepagealsonotaddbufferexist——bufferexistsessionintroduceenter「change了configuration何whentake effect」thiscountforeheadoutsideofwhensequenceissue。
func listEnabledNotificationChannelsTx(ctx context.Context, tx *sql.Tx) ([]*NotificationChannel, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, name, kind, config, mode, filter, rate_per_min
FROM notification_channels WHERE enabled ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*NotificationChannel{}
	for rows.Next() {
		var c NotificationChannel
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &c.Config, &c.Mode, &c.Filter, &c.RatePerMin); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

// NotificationAssetNames toasset id parsebecome简短showname，supplypushmessageuseuse。
//
// returnsmoothsequenceandenterjoinonecause、lengthcancansmallatenterjoin（not existinof id byskippassed）。maintainenterjoinsmoothsequenceis
// is了letsameoneitemvulnerabilityofmessageinmultiplesecondarydeliveryhereassetsmoothsequencestableset——elsethenretryafterreceivetoofmessagehere
// assetsecondarysequencechange了，sessionbymistakereadbecome「assetchange了」。
func (d *DB) NotificationAssetNames(ctx context.Context, ids []int64) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	ph, args := placeholders(1, ids)
	rows, err := d.QueryContext(ctx, `SELECT id, type, domain, ip, url, app_name, bundle_id FROM assets WHERE id IN (`+ph+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	labels := map[int64]string{}
	for rows.Next() {
		var (
			id                int64
			typ               string
			domain, ip, url   sql.NullString
			appName, bundleID sql.NullString
		)
		if err := rows.Scan(&id, &typ, &domain, &ip, &url, &appName, &bundleID); err != nil {
			return nil, err
		}
		labels[id] = assetDisplayName(typ, domain.String, ip.String, url.String, appName.String, bundleID.String)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ids))
	seen := map[int64]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		if label, ok := labels[id]; ok && label != "" {
			out = append(out, label)
		}
	}
	return out, nil
}

// assetDisplayName byassettype挑selectmosttool辨识degreeofidentify。
// fallbackreturnemptystring，bycallwaydecidesethow呈appear「namecharactergetnottoofasset」——thisfunctioncountnot臆buildoccupybit符，
// elsethen「asset#42」thistype噪音session混enterpushmessagehere，readonestillbyisisrealdomain。
func assetDisplayName(typ, domain, ip, url, appName, bundleID string) string {
	pick := func(vals ...string) string {
		for _, v := range vals {
			if strings.TrimSpace(v) != "" {
				return v
			}
		}
		return ""
	}
	switch typ {
	case "root_domain", "subdomain":
		return domain
	case "ip":
		return ip
	case "app":
		return pick(appName, bundleID)
	case "service", "endpoint":
		return pick(url, domain, ip)
	default:
		return pick(domain, ip, url, appName)
	}
}

// SetFindingStatusWithNotify updatevulnerabilityplacesetstatus，andinsameonetransactionhereregisteroneitemstatuschange
// pushevent。
//
// return from=changefrontofstatus；found=vulnerabilityiselseexistin；notified=eventiselseregistersuccess。
//
// threeitem刻meaningofrowis：
//   - statusnotpracticalchangewhennotregisterevent。frontend抽屉repeatsubmitsameonecountvalue、orautomationscriptthis
//     幂etcheavyput，allnotthisproduceoutputpush噪音。
//   - vulnerabilitynot existinwhenreturn found=false andnotdoanywriteenter，bycallway翻译become 404。
//   - eventregisterfailednotaffectstatusupdate（see RecordNotificationEventTx ofsavepointinstruction），
//     so notified=false whenstatusalreadythroughchangesuccess了，callwaynotshouldthereforeerror。
func (d *DB) SetFindingStatusWithNotify(ctx context.Context, id int64, status string) (from string, found bool, notified bool, err error) {
	err = d.WithEvidenceTx(ctx, func(tx *sql.Tx) error {
		var txErr error
		from, found, _, notified, txErr = SetFindingStatusTx(ctx, tx, id, status)
		return txErr
	})
	return from, found, notified, err
}

// SetFindingStatusTx in**callwayoftransaction**insideupdatevulnerabilitystatusandregisterstatuschangepushevent。
//
// 抽becometransactionlevelfunctioncountisis了letallchangestatusofpathtotalusesameonesetsemantic——thisfrontonlyhave
// patchFinding gocarrypassknowofversion，and**retestconclusionis「alreadyfixed」when**（finding_retests
// herethatitem `UPDATE findings SET status=...`）isdirectwritelibraryof，atisallocate了
// `on_status_change` ofchannelforthisclassstatusflowconvertcompletefullreceivenottopush：boundaryfaceabovestatus悄悄change了，
// 运维needtoopenplatformjustdiscovery。
//
// return from=changefrontstatus、found=vulnerabilityiselseexistin、changed=statusiselsetrueofchange了、
// notified=eventiselseregistersuccess（registerfailednotaffectstatusupdate，see RecordNotificationEventTx）。
func SetFindingStatusTx(ctx context.Context, tx *sql.Tx, id int64, status string) (from string, found bool, changed bool, notified bool, err error) {
	var (
		vulnclass, name, severity, summary string
		taskID                             sql.NullInt64
		assetIDs                           []byte
	)
	scanErr := tx.QueryRowContext(ctx, `SELECT vulnclass, name, severity, summary, task_id, asset_ids, status
FROM findings WHERE id=$1 FOR UPDATE`, id).
		Scan(&vulnclass, &name, &severity, &summary, &taskID, &assetIDs, &from)
	if scanErr == sql.ErrNoRows {
		return "", false, false, false, nil
	}
	if scanErr != nil {
		return "", false, false, false, scanErr
	}
	found = true
	if from == status {
		// statusnotrueofchangethennotregisterevent：repeatsubmitsameonecountvalue、幂etcheavyputallnotthis
		// generatepush噪音。
		return from, true, false, false, nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE findings SET status=$2 WHERE id=$1`, id, status); err != nil {
		return from, true, false, false, err
	}
	var assets []int64
	_ = json.Unmarshal(assetIDs, &assets)
	notified = RecordNotificationEventTx(ctx, tx, notify.EventFindingStatusChanged, id, notify.Snapshot{
		Kind:       notify.EventFindingStatusChanged,
		FindingID:  id,
		TaskID:     taskID.Int64,
		VulnClass:  vulnclass,
		Name:       name,
		Severity:   severity,
		Summary:    summary,
		AssetIDs:   assets,
		FromStatus: from,
		ToStatus:   status,
	})
	return from, true, true, notified, nil
}

// NotificationStats ispassknowpagetopdepartmentof概览countcount。
type NotificationStats struct {
	Channels     int   `json:"channels"`
	ChannelsOn   int   `json:"channels_on"`
	Pending      int   `json:"pending"`
	Failed       int   `json:"failed"`
	SentToday    int   `json:"sent_today"`
	BacklogAgeMS int64 `json:"backlog_age_ms"` // most老ofwaitsenddelivery距今毫secondcount
}

// NotificationStatsSnapshot summarypassknowsystemof健康degree。
// BacklogAgeMS is「pushisnotis卡住了」mostdirectofmetric——compare pending countcounthaveusegetmultiple，
// becauseis积compress 3 itemand积compress 3 itemof差do notcanbyisfrom 3 secondto 3 hour。
func (d *DB) NotificationStatsSnapshot(ctx context.Context) (*NotificationStats, error) {
	var s NotificationStats
	if err := d.QueryRowContext(ctx, `SELECT
    (SELECT count(*) FROM notification_channels),
    (SELECT count(*) FROM notification_channels WHERE enabled),
    (SELECT count(*) FROM notification_deliveries WHERE state IN ($1,$2)),
    (SELECT count(*) FROM notification_deliveries WHERE state=$3),
    (SELECT count(*) FROM notification_deliveries WHERE state=$4 AND sent_at >= date_trunc('day', now())),
    COALESCE((SELECT EXTRACT(EPOCH FROM (now() - min(created_at))) * 1000 FROM notification_deliveries WHERE state=$1), 0)::bigint`,
		NotifyStatePending, NotifyStateSending, NotifyStateFailed, NotifyStateSent).
		Scan(&s.Channels, &s.ChannelsOn, &s.Pending, &s.Failed, &s.SentToday, &s.BacklogAgeMS); err != nil {
		return nil, err
	}
	return &s, nil
}
