package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/notify"
)

// fullscopesettingskey（existin settings keyvaluetablehere，no need tobuildtable）。
const (
	// settingNotifyEnabled ispushtotalopenclose。defaultopen：ituseat维护periodonekey止血，
	// andnotisfeatureofenableitemitem——truecorrectofenableitemitemis「havenoallocatechannel」。
	settingNotifyEnabled = "notify_enabled"
	// settingNotifyPublicBaseURL isgeneratevulnerabilitydetailsbackchainofexternalaccessaddress
	// （such as https://artex.example.com）。keepemptythenmessageherenotcarrybackchainbutton。
	// itemeyeherenocanrepeatuseofexternaladdressconfiguration，sothisherenewoneitem。
	settingNotifyPublicBaseURL = "notify_public_base_url"
	// settingNotifyDigestMinutes issummarymodeofcycle（minute）。
	settingNotifyDigestMinutes = "notify_digest_interval_min"
)

const (
	// notifyTick isdeliveryengineofroundinquireinterval。3 secondisthisenginereal-timeabilityoflimit，
	// alsois「vulnerabilityfalllibrary」to「messagetoreach IM」betweenofmainneeddelaysource。
	notifyTick = 3 * time.Second
	// notifyLease isleadgetdeliverywhenof租约whenlong。mustobviousbigatsinglesecondarydeliveryofmost坏耗when
	// （notify packageof HTTP customerendtimeout 15 second），elsethensessionappearsameonerowbytwocount
	// dispatcher samewhendelivery。
	notifyLease = 3 * time.Minute
	// notifyFanOutPerTick limiteachrounddividesendofeventcount，avoidfirstsecondaryenablechannelwhen
	// onesecondaryabilitytohistory积compressalldisplayopenbecomedeliverytask。
	notifyFanOutPerTick = 200
	// notifyDefaultDigestMinutes issummarycycleofdefaultvalue。
	notifyDefaultDigestMinutes = 30
	// notifyUnlimitedBurstPerTick ischannelnotsetlimitflowwhenofeachrounddeliverylimit。
	// existinofmeaningmeaningis防止「onecountchannelallocatebecomenotlimitflow + onesecondary扫outputabovethousanditemvulnerability」to
	// singleround循环拖becomelongwhentime阻塞。
	notifyUnlimitedBurstPerTick = 50
	// notifyMaxSendsPerChannelPerTick issinglechanneleachroundmostmultipledeliveryhow manyitem。
	//
	// thiscountlimitby**租约whenlong**倒push：leadgetwhentorowhitofis租约（notifyLease = 3 minute），
	// ifoneroundherestringrowdeliveryofitemcountmultipletomost坏耗whenexceedpassed租约，afterhow manyitemstillnotsendcomplete租约thenexpired了。
	// singleprocessinsidenoso-called（Run issinglecount goroutine stringrowrun，tick will notheavyenter），but**twocount
	// processconnectsameonecountlibrary**when，forendsessionto租约expiredofrowheavynewleadgoandrepeatsend，stillsessionto
	// attempts doubleportion递increase、inoriginalprocessstillindeliverywhenthenjudgebecomefailed。
	//
	// getvalue：3 minute租约 / 30 secondsinglesecondarytimeout = 6 is**刚好usefull租约**、zeroremainingvolume，
	// cannotget；get 5 letmost坏耗when 150 secondkeepoutput 30 secondremainingvolume。thiscountclose系by
	// TestNotifyTickBudgetFitsWithinLease 钉死——change notifyLease、
	// notifySendTimeout orthisvalueinofarbitraryonecountallsessionletthatitemassertfailed。
	notifyMaxSendsPerChannelPerTick = 5
	// notifySendTimeout issinglesecondarydeliveryoftimeout。itsamewhendecidesetaboveoneitemusuallyvolumeofgetvalue，
	// twooneeach other乘cannotexceedpassed notifyLease，see TestNotifyTickBudgetFitsWithinLease。
	notifySendTimeout = 30 * time.Second
)

// notifyBackoff isfailedretryofexitavoidsequencecolumn，belowmarkisalreadyattemptsecondarycount。
// 3 secondarymachinesession（containfirstsecondary）and db.MaxNotifyAttempts forshould，twoonemustonestartchange。
var notifyBackoff = []time.Duration{
	time.Second,
	5 * time.Second,
	30 * time.Second,
}

// Notifier isvulnerabilitypushofdeliveryengine。
//
// and Scheduler andcolumn，doisstandalone goroutine run（see server.New）。刻meaningnotrepeatuse
// Scheduler of tick：pushofreal-timeabilityrequire（3 second）andtriggerdeviceofbusiness节奏notsame，
// andtwooneoffailed互not牵connect——push卡住notthisaffect agent trigger。
type Notifier struct {
	s  *Server
	pg *db.DB

	// mu protect buckets。channelcountvolume少、竞争low，oneto互斥锁enough，
	// notvaluegetisitintroduceentermore细粒degreeofstructure。
	mu      sync.Mutex
	buckets map[int64]*notifyBucket
}

// notifyBucket issinglechanneloftoken桶。
//
// usetoken桶andnotis「eachminutecountcountafterclearzero」of滑movewindow，isbecauseisafteroneofboundary效should很糟：
// inwindow末tailsendfull 20 item、belowone瞬timeagainsend 20 item，forplatformcome说isonesecondinside 40 item，
// sessionbylimitflow；token桶by恒set速率supplement，day然avoidthistype突send。
type notifyBucket struct {
	tokens   float64
	lastFill time.Time
}

func newNotifier(s *Server) *Notifier {
	return &Notifier{s: s, pg: s.m.pg, buckets: map[int64]*notifyBucket{}}
}

// Run 循环straightto ctx end。by server.New startonesecondary。
func (n *Notifier) Run(ctx context.Context) {
	if n.pg == nil {
		return
	}
	t := time.NewTicker(notifyTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n.step(ctx)
		}
	}
}

// step runoneround：firstdividesendnewevent，againdeliverytoperiodoftask。
//
// anyonestepfailedallonlyrecordlog、notinbreak循环——passknowsystemoffailureabsolutelycannotupgradelevelbecomeprocesslevelissue。
// each tick allisstandaloneof，belowoneroundsessionself然retry。
func (n *Notifier) step(ctx context.Context) {
	if !n.enabled() {
		return
	}
	if _, _, err := n.pg.FanOutPendingEvents(ctx, notifyFanOutPerTick); err != nil {
		log.Printf("[notify] dividesendeventfailed: %v", err)
		return
	}
	channels, err := n.pg.ListNotificationChannels(ctx)
	if err != nil {
		log.Printf("[notify] readchannelfailed: %v", err)
		return
	}
	baseURL := n.publicBaseURL()
	for _, ch := range channels {
		if !ch.IsEnabled() {
			continue
		}
		// token桶ofcountvolumesinglebitis**messageitemcount**（etcpriceat HTTP requestcount），notisvulnerabilityitemcount。
		// real-timemodebelowtwooneeach othersame（oneitemvulnerabilityoneitemmessage）；summarymodebelowonewholebatchvulnerabilitymergebecome
		// oneitemmessage，soonly消耗onecounttoken。
		//
		// twotypemodeallfirstasktoken桶、againbyforeheaddegreegolead——smoothsequencecannotreverse，elsethenbylimitflow挡belowof
		// deliveryalreadythrough消耗passedretrysecondarycount。
		now := time.Now()
		if ch.Mode == db.NotifyModeDigest {
			tokens, claimLimit := digestTickPlan()
			if n.takeTokens(ch.ID, ch.RatePerMin, tokens, now) <= 0 {
				continue
			}
			n.stepDigest(ctx, ch, claimLimit, baseURL)
			continue
		}
		allow := n.takeTokens(ch.ID, ch.RatePerMin, notifyMaxSendsPerChannelPerTick, now)
		if allow <= 0 {
			continue
		}
		n.stepRealtime(ctx, ch, allow, baseURL)
	}
}

// digestTickPlan returnsummarychannelthisroundoftoken消耗andbatchsizeaboveboundary。
//
// twocountreturnvalueis**twocountnotsameofvolume纲**，thiscorrectisstandalonebecomefunctioncountofmanageby：
//
//   - tokens ismessageitemcount。onebatchvulnerabilitymergebecomeoneitemmessage、sendonesecondary HTTP request，so恒is 1。
//     rate_per_min thereforestillfor digest take effect（eachminutemostmultiplethis么multipleitemsummarymessage）。
//   - claimLimit isthisonebatchmostmultipleinstallhow manyitemvulnerability。itonlyreceiveinsideexistaboveboundaryconstraint，andrequestpredictcalculatenoclose。
//
// oncethroughis了let rate_per_min for digest take effect，toeachroundrequestpredictcalculate
// （notifyMaxSendsPerChannelPerTick，by租约倒pushandcome）directwhenbatchsizepassbelowgo。
// afterresultis rate_per_min=20 ofchannelin 3 secondof tick hereonlyrepairto 1 counttoken，atiseachsummary
// messageonlyinstall 1 countvulnerability——digest exittransformbecome「carrysummarytext案ofreal-timepush」，readonereceivetoofisonestring
// 「near 30 minutenew 1 countvulnerability」，and db.MaxDigestBatchSize 永notcanreach。
//
// thiscount症状inendtoendtestherenotallow易discovery（appearhaveuseexampleallmanualpassonecount够bigof limit to
// stepDigest，bypass了 step hereofforeheaddegreecalculate），sotodecisionreceiveinthishereby
// TestDigestTickPlanDecouplesBatchSizeFromSendBudget direct钉住。
func digestTickPlan() (tokens, claimLimit int) {
	return 1, db.MaxDigestBatchSize
}

// stepRealtime leadgetanddelivery某channelofreal-timetask，oneitemvulnerabilityoneitemmessage。
func (n *Notifier) stepRealtime(ctx context.Context, ch *db.NotificationChannel, allow int, baseURL string) {
	deliveries, err := n.pg.ClaimRealtimeDeliveries(ctx, ch.ID, allow, notifyLease)
	if err != nil {
		log.Printf("[notify] leadgetreal-timedeliveryfailed channel=%d: %v", ch.ID, err)
		return
	}
	if len(deliveries) == 0 {
		return
	}
	channel, cfg, ok := n.adapt(ch)
	if !ok {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), fmt.Sprintf("channeltype %q notregister", ch.Kind))
		return
	}
	for _, dl := range deliveries {
		msg, err := n.renderSingle(ctx, dl, baseURL)
		if err != nil {
			// renderfailedisthisgrounddataissue，retrywill notchange好。
			_ = n.pg.FailDeliveries(ctx, []int64{dl.ID}, err.Error())
			continue
		}
		n.send(ctx, channel, cfg, msg, []*db.NotificationDelivery{dl})
	}
}

// stepDigest inbatchtoperiodwhento某channelofwaitsenddelivery聚mergebecomeoneitemmessagesendoutput。
func (n *Notifier) stepDigest(ctx context.Context, ch *db.NotificationChannel, allow int, baseURL string) {
	window := n.digestInterval()
	due, err := n.pg.DigestBatchDue(ctx, ch.ID, window)
	if err != nil {
		log.Printf("[notify] judgmentsummarybatchfailed channel=%d: %v", ch.ID, err)
		return
	}
	if !due {
		return
	}
	deliveries, err := n.pg.ClaimDigestBatch(ctx, ch.ID, allow, notifyLease)
	if err != nil {
		log.Printf("[notify] leadgetsummarybatchfailed channel=%d: %v", ch.ID, err)
		return
	}
	if len(deliveries) == 0 {
		return
	}
	channel, cfg, ok := n.adapt(ch)
	if !ok {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), fmt.Sprintf("channeltype %q notregister", ch.Kind))
		return
	}
	msg, included, err := n.renderBatch(ctx, deliveries, baseURL, int(window.Minutes()))
	if err != nil {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), err.Error())
		return
	}
	// snapshot坏drop、notcanentermessageofthatsomedeliveryneedexplicitjudgefailed。notthis么doofwordit们sessionkeepin
	// included ofoutside、sincenotentermessagealsonotenterfailedcolumntable——sendsuccesswhenit们ofstatussessionby
	// ofafterofbatchvolumemark漏drop，永远stopin sending straightto租约expiredbyreverserepeatleadget。
	if skipped := excludeDeliveries(deliveries, included); len(skipped) > 0 {
		reason := "eventsnapshotunable toparse，thisitemvulnerabilityunable torenderbecomemessage"
		if fErr := n.pg.FailDeliveries(ctx, deliveryIDs(skipped), reason); fErr != nil {
			log.Printf("[notify] mark坏snapshotdeliveryfailed channel=%s ids=%v: %v", ch.Kind, deliveryIDs(skipped), fErr)
		}
		log.Printf("[notify] skippassed %d itemsnapshotunable toparseofdelivery channel=%d", len(skipped), ch.ID)
	}
	// onlytoenter了messageofthatsomeexchangeto send：included[i] and msg.Items[i] strictforshould，
	// send dependencythiscountforshouldclose系to「channelbackreportinstallbelow了front K item」falltocorrectconfirmofdeliveryrowabove。
	n.send(ctx, channel, cfg, msg, included)
}

// send deliveryandbyresultflowconvertstatus。
//
// sameonebatchdelivery（summarymodebelowcancanhow manytenitem）totalenjoyonecountsendresult：eithersendreach、eitherwholebatchretry。
// notdoone by oneitemretry——summarymessageisoneitem，heavysendthatinonesomesessionletbatchsemanticwrong乱。
//
// onlyoneofexampleoutsideis**channellengthlimitguidecauseofsegment**：channelbackreportpracticalonlyinstallbelow了front K item，
// that么th K+1 itemstartmustkeeptobelowonebatch，andnotisfollow着onestartbymarksuccess。elsethenby截dropof
// thatsomevulnerabilitysincenotinmessagehere、alsonotinfailedcolumntablehere，彻底消lose。
func (n *Notifier) send(ctx context.Context, channel notify.Channel, cfg map[string]any, msg notify.Message, deliveries []*db.NotificationDelivery) {
	// singlesecondarydeliverysetlimit，avoidcertainchannel卡住tothisoneroundremainingchannelall拖住。
	sendCtx, cancel := context.WithTimeout(ctx, notifySendTimeout)
	defer cancel()
	delivered, err := channel.Send(sendCtx, cfg, msg)
	if err == nil && delivered > 0 {
		if delivered > len(deliveries) {
			// channelbackreportofitemcountnotcancanexceedpasseddeliverycount；truehappen了instructionrenderlayercalculatewrong了，
			// byallsendreachprocessandtoissuerecordbelowcome，total好passedtorecordwrite乱。
			log.Printf("[notify] channelbackreportsendreachitemcount %d exceedpasseddeliverycount %d channel=%s，byallsendreachprocess",
				delivered, len(deliveries), channel.Kind())
			delivered = len(deliveries)
		}
		sent, rest := deliveries[:delivered], deliveries[delivered:]
		if err := n.pg.MarkDeliveriesSent(ctx, deliveryIDs(sent)); err != nil {
			log.Printf("[notify] markalreadysendreachfailed channel=%s ids=%v: %v", channel.Kind(), deliveryIDs(sent), err)
		}
		if len(rest) > 0 {
			// thisitemmessagealreadyreachchannellengthlimit：剩belowof立刻backqueue，bybelowonecount tick continuesend。
			// use DeferDeliveries andnon RescheduleDeliveries —— thisnotisfailed，
			// notthis消耗retrypredictcalculate（leadgetwhenalreadythrough乐观 +1 了，thatheresession减backgo）。
			if err := n.pg.DeferDeliveries(ctx, deliveryIDs(rest),
				fmt.Sprintf("thisitemmessagealreadyreachchannellengthlimit，onlysendreachfront %d item，thatremainingkeepwaitbelowonebatch", delivered)); err != nil {
				log.Printf("[notify] segmentcontinuesendarrangequeuefailed channel=%s ids=%v: %v", channel.Kind(), deliveryIDs(rest), err)
			}
		}
		return
	}
	if err == nil {
		// channelsincenoterroralsonot说sendreach了multiple少item。byfailedprocess（goexitavoid），
		// 免getthisitemdeliverybyreverserepeatleadgetyet永远marknotdrop。
		err = fmt.Errorf("channelnotreportsendreachitemcount（delivered=%d）", delivered)
	}

	// failedplaceset**one by oneitem**decideset，andnotisgetwholebatchofmostbigattemptsecondarycountdojudgment。
	//
	// oncethroughis `if maxAttempts(deliveries) >= MaxNotifyAttempts` wholebatchjudge死，butbatchhere
	// eachitemofattemptsecondarycountandnoteach othersame：onecountalreadythroughretrytwosecondaryof老delivery（attempts=2）sessiontosameonebatchhere
	// fullnewofdelivery（attempts=1）onestart拖enter failed——newvulnerabilityoneitemretryallnotuseabovethenpermanentlose了，
	// and「notlet老row拖newrowbelow水」ofbeginning衷correct好each otherreverse。
	permanent := notify.IsPermanent(err)
	var failIDs, exhaustedIDs []int64
	byDelay := map[time.Duration][]int64{}
	for _, dl := range deliveries {
		switch {
		case permanent:
			failIDs = append(failIDs, dl.ID)
		case dl.Attempts >= db.MaxNotifyAttempts:
			exhaustedIDs = append(exhaustedIDs, dl.ID)
		default:
			delay := notifyBackoff[min(dl.Attempts, len(notifyBackoff)-1)]
			byDelay[delay] = append(byDelay[delay], dl.ID)
		}
	}

	if len(failIDs) > 0 {
		if fErr := n.pg.FailDeliveries(ctx, failIDs, err.Error()); fErr != nil {
			log.Printf("[notify] markfailedstatuserror channel=%s ids=%v: %v", channel.Kind(), failIDs, fErr)
		}
	}
	if len(exhaustedIDs) > 0 {
		reason := fmt.Sprintf("retry %d secondaryafterstillfailed: %s", db.MaxNotifyAttempts, err)
		if fErr := n.pg.FailDeliveries(ctx, exhaustedIDs, reason); fErr != nil {
			log.Printf("[notify] markfailedstatuserror channel=%s ids=%v: %v", channel.Kind(), exhaustedIDs, fErr)
		}
	}
	// bydelaydividegroupheavyarrange：onlyhave 3 档exitavoid，dividegroupcountday然很small，notmustiseachsinglealonesendonesecondary
	// UPDATE（thatsessionletonecount 500 itemofbatchgenerate 500 secondary往返）。
	for delay, group := range byDelay {
		if rErr := n.pg.RescheduleDeliveries(ctx, group, delay, err.Error()); rErr != nil {
			log.Printf("[notify] heavyarrangedeliveryfailed channel=%s ids=%v: %v", channel.Kind(), group, rErr)
		}
	}
	if len(failIDs)+len(exhaustedIDs) > 0 {
		log.Printf("[notify] deliveryfailed channel=%d kind=%s permanentfailed=%d retry耗尽=%d waitretry=%d: %s",
			deliveries[0].ChannelID, channel.Kind(), len(failIDs), len(exhaustedIDs), len(byDelay), err)
	}
}

// excludeDeliveries return all innotin keep hereofthatsome（bypointeridentitycompare）。
// useatfindoutput「notcanentermessage」ofdelivery——it们mustbyexplicitplaceset，cannotkeepin灰色groundcarry。
func excludeDeliveries(all, keep []*db.NotificationDelivery) []*db.NotificationDelivery {
	inKeep := make(map[*db.NotificationDelivery]bool, len(keep))
	for _, dl := range keep {
		inKeep[dl] = true
	}
	var out []*db.NotificationDelivery
	for _, dl := range all {
		if !inKeep[dl] {
			out = append(out, dl)
		}
	}
	return out
}

// adapt getchannelimplementandparsethatconfiguration。
// return ok=false tableshowtypenotregister，deliveryshoulddirectjudgefailedandnotisnolimitretry。
func (n *Notifier) adapt(ch *db.NotificationChannel) (notify.Channel, map[string]any, bool) {
	channel, ok := notify.Get(ch.Kind)
	if !ok {
		return nil, nil, false
	}
	var cfg map[string]any
	if len(ch.Config) > 0 {
		// configurationparsefailedwhentoonecountempty map：channelitselfof Validate sessionreportoutput「lackwhichcountfield」，
		// thatcounterrorcompare JSON parseerrormorecanpointguideuserfixed。
		_ = json.Unmarshal(ch.Config, &cfg)
	}
	if cfg == nil {
		cfg = map[string]any{}
	}
	return channel, cfg, true
}

// renderSingle rendersingleitemvulnerabilitymessage。
func (n *Notifier) renderSingle(ctx context.Context, dl *db.NotificationDelivery, baseURL string) (notify.Message, error) {
	snap, err := parseSnapshot(dl)
	if err != nil {
		return notify.Message{}, err
	}
	item, err := n.itemFor(ctx, snap, baseURL)
	if err != nil {
		return notify.Message{}, err
	}
	return notify.Message{Items: []notify.Item{item}, HomeURL: baseURL}, nil
}

// renderBatch rendersummarymessage。one by oneitemparsesnapshot——singleitem坏了onlyskippassedthatoneitem，
// notletittowholebatchsummary拖not。
//
// returnvalue included and msg.Items **strictoneoneforshould**（th i countdelivery ↔ th i countentry）。
// thiscountforshouldclose系ishardrequire：callwayby「channelbackreportinstallbelow了front K item」comedecidesetfront K countdelivery
// markalreadysendreach。ifthishereskippassed了坏snapshotyetnottoskippassedofdeliveryfrom included here剔除，
// belowmarkthensessionwrongbit——thisthisfailedof坏entrysessionbymarkbecomealreadysendreach，and好entrybymistakejudgeisnotsendreach。
// 坏dropofthatsomebycallwayexplicitmarkfailed，see stepDigest。
func (n *Notifier) renderBatch(ctx context.Context, deliveries []*db.NotificationDelivery, baseURL string, windowMinutes int) (notify.Message, []*db.NotificationDelivery, error) {
	items := make([]notify.Item, 0, len(deliveries))
	included := make([]*db.NotificationDelivery, 0, len(deliveries))
	for _, dl := range deliveries {
		snap, err := parseSnapshot(dl)
		if err != nil {
			// 坏snapshotnotentermessage，alsonotenter included——itofplacesetbycallway负责
			// （explicitmarkfailed，andnotis混in「alreadysendreach」here蒙混passedclose）。
			log.Printf("[notify] summarybatchinskippassedunable toparseofsnapshot delivery=%d: %v", dl.ID, err)
			continue
		}
		item, err := n.itemFor(ctx, snap, baseURL)
		if err != nil {
			return notify.Message{}, nil, err
		}
		items = append(items, item)
		included = append(included, dl)
	}
	if len(items) == 0 {
		return notify.Message{}, nil, fmt.Errorf("summarybatch %d itemdeliveryallunable toparse", len(deliveries))
	}
	return notify.Message{
		Items:         items,
		Batch:         true,
		WindowMinutes: windowMinutes,
		HomeURL:       baseURL,
	}, included, nil
}

// itemFor toeventsnapshotrenderbecomewaitpushentry，smoothcarryparseassetnameanddetailsbackchain。
func (n *Notifier) itemFor(ctx context.Context, snap notify.Snapshot, baseURL string) (notify.Item, error) {
	assets, err := n.pg.NotificationAssetNames(ctx, snap.AssetIDs)
	if err != nil {
		// assetnameparsefailednotthis阻止push：readnottonamecharactercomparereceivenottopassknow轻getmultiple，
		// messagehere少onerowassetandalready。
		log.Printf("[notify] parseassetnamefailed finding=%d: %v", snap.FindingID, err)
	}
	item := notify.Item{
		FindingID:  snap.FindingID,
		Name:       snap.Name,
		VulnClass:  snap.VulnClass,
		Severity:   snap.Severity,
		Summary:    snap.Summary,
		Assets:     assets,
		FromStatus: snap.FromStatus,
		ToStatus:   snap.ToStatus,
	}
	if baseURL != "" {
		// detailspageroutebysee web/src/app/(main)/function/findings/detail/page.tsx，
		// itfrom query parameter id readvulnerability id。
		item.DetailURL = fmt.Sprintf("%s/function/findings/detail?id=%d", baseURL, snap.FindingID)
	}
	return item, nil
}

// takeTokens fromchanneltoken桶heregetgo**mostmultiple want count**token，returnpracticalgettoofcountvolume。
//
// onecounttoken = oneitemmessage（onesecondary HTTP request）。real-timemodebelowcallwayneedhow manyitemthenpasshow manyitem；
// summarymodebelowonewholebatchvulnerabilityonlysendoneitemmessage，pass 1。
//
// 桶allowvolumeisthischanneleachminutelimit，by恒set速率supplement。ratePerMin<=0 tableshownotlimitflow，
// returnonecounthavelimitbutenoughbigofvalue，防止singleround循环bynolimit积compress拖住。
//
// want thiscountlimitismustneedof：noitthenonlycanto桶wholecount抽empty，andcallwayselfselfstillhaveeachroundlimit，
// multiplegetoftokensinceusenotabove、又inbelowsecondarysupplementfront凭empty消lose——攒belowcomeof突sendallowvolume永远notcanreach，
// connect「thisoneroundnoanywaitsenddelivery」allsessionlight扣one笔。
func (n *Notifier) takeTokens(channelID int64, ratePerMin, want int, now time.Time) int {
	if want <= 0 {
		return 0
	}
	if ratePerMin <= 0 {
		return min(want, notifyUnlimitedBurstPerTick)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	b := n.buckets[channelID]
	if b == nil {
		b = &notifyBucket{tokens: float64(ratePerMin), lastFill: now}
		n.buckets[channelID] = b
	}
	// bythroughpassedoftruereal-timetimesupplement，速率is ratePerMin/60 eachsecond。
	if elapsed := now.Sub(b.lastFill).Seconds(); elapsed > 0 {
		b.tokens = minF(float64(ratePerMin), b.tokens+elapsed*float64(ratePerMin)/60)
		b.lastFill = now
	}
	// addonecount极small epsilon againgetwhole：tokencountis浮point累addoutputcomeof，dividetwosecondaryrepairfullwhen
	// 0.5 + 0.5 cancangetto 0.9999999999，direct int() sessionby截become 0——
	// count学abovealreadyfullof桶yetgetnotoutputtoken。1e-9 远smallatonecounttoken，will notputpassedtruecorrectof欠forehead。
	take := min(int(b.tokens+1e-9), want)
	if take <= 0 {
		return 0
	}
	b.tokens -= float64(take)
	return take
}

// enabled readtotalopenclose。
func (n *Notifier) enabled() bool {
	return n.pg.GetBool(settingNotifyEnabled, true)
}

// publicBaseURL returnbackchainuseofexternaladdress，removetaildepartment斜杠。
func (n *Notifier) publicBaseURL() string {
	v, ok, err := n.pg.GetSetting(settingNotifyPublicBaseURL)
	if err != nil || !ok {
		return ""
	}
	return trimTrailingSlash(v)
}

// digestInterval returnsummarycycle，nonwayornotconfigurationwhenbackfalltodefaultvalue。
func (n *Notifier) digestInterval() time.Duration {
	v, ok, err := n.pg.GetSetting(settingNotifyDigestMinutes)
	if err != nil || !ok {
		return time.Duration(notifyDefaultDigestMinutes) * time.Minute
	}
	m := 0
	if _, err := fmt.Sscanf(v, "%d", &m); err != nil || m <= 0 {
		return time.Duration(notifyDefaultDigestMinutes) * time.Minute
	}
	return time.Duration(m) * time.Minute
}

// parseSnapshot parsedeliveryforshouldeventofsnapshot。
func parseSnapshot(dl *db.NotificationDelivery) (notify.Snapshot, error) {
	var snap notify.Snapshot
	if len(dl.Snapshot) == 0 {
		return snap, fmt.Errorf("delivery %d ofeventsnapshotisempty", dl.ID)
	}
	if err := json.Unmarshal(dl.Snapshot, &snap); err != nil {
		return snap, fmt.Errorf("parsedelivery %d ofeventsnapshotfailed: %w", dl.ID, err)
	}
	if snap.Kind == "" {
		// eventtypebyeventrowis准，snapshotherethatportioncancanbyoldversionwritepassed。
		snap.Kind = dl.EventKind
	}
	return snap, nil
}

func deliveryIDs(deliveries []*db.NotificationDelivery) []int64 {
	out := make([]int64, 0, len(deliveries))
	for _, dl := range deliveries {
		out = append(out, dl.ID)
	}
	return out
}

func trimTrailingSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
