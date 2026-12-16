package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/Autumn-27/artex/selfupdate"
)

// pageonekeyupdateof HTTP face。truecorrectofdownload/check/switchinstall逻辑fullin selfupdate packagehere，
// thishereonly负责鉴权boundary、andsend互斥、enterdegree广broadcast，byandto"thisexitoutput了"告诉 main。
//
// heavystartnotbythisprocesscomplete：temporaryexist好newversionafterprocessby selfupdate.ExitRestart exitoutput，
// by守护scriptthis（start.sh / start.bat，Docker belowis ENTRYPOINT）heavynewpullstart。

// restartCh inupgradelevelthen绪orrollbackcompleteafterclose，main receivetoafterby ExitRestart exitoutput。
var (
	restartOnce sync.Once
	restartCh   = make(chan struct{})
)

// RestartRequested returnonecountin"pleaseexitoutputandlet守护processheavynewpullstart我"whencloseof channel。
func RestartRequested() <-chan struct{} { return restartCh }

func requestRestart() { restartOnce.Do(func() { close(restartCh) }) }

// bootState isthissecondarystartwhen selfupdate.Bootstrap ofconclusion（upgradelevelsuccess / 刚rollback /
// temporaryexistitembydiscard），by main injection，supply /api/update/check such asreal告诉frontendaboveonesecondaryupgradelevelofbelow场。
var (
	bootStateMu sync.Mutex
	bootState   selfupdate.State
)

// SetBootUpdateState by main instartwhencallonesecondary。
func SetBootUpdateState(st selfupdate.State) {
	bootStateMu.Lock()
	defer bootStateMu.Unlock()
	bootState = st
}

func bootUpdateState() selfupdate.State {
	bootStateMu.Lock()
	defer bootStateMu.Unlock()
	return bootState
}

// releaseCache bufferexist GitHub ofmostnewversioncheckinquireresult。
//
// topbarof"havenewversion"promptsessionineachsecondarywholepageloadwhencheckonesecondary，andnotauthenticationof GitHub API is
// each IP eachhour 60 secondary——notbufferexistofword，multipleopenseverallabelpageor刷how manysecondarypagethentoallocateforehead耗光了，
// ofaftertrue想updatewhenreverseandchecknotmove。userexplicitpoint"checkupdate"whencanby force bypassbufferexist。
type releaseCache struct {
	mu  sync.Mutex
	rel *selfupdate.Release
	err error
	at  time.Time
	// fetch isgetcountfunctioncount，onlyistestkeepofinjectionpoint；is nil whengotruecorrectof GitHub checkinquire。
	fetch func(context.Context, *http.Client) (*selfupdate.Release, error)
}

const (
	releaseTTL = 30 * time.Minute
	// failedresultalsobufferexistonesmallsession儿，elsethen GitHub notcanreachwheneachsecondarypageloadallneed干etconesecondarytimeout；
	// but TTL need短，networkrestoreafter很快thencanselfself好。
	releaseErrTTL = 2 * time.Minute
	// checkinquireuseoftimeout。NewClient of 30 minutetimeoutistodownloadwholepackageuseof，checkversioncannotetcthat么久。
	releaseTimeout = 20 * time.Second
)

var relCache = &releaseCache{}

// get returnmostnew Release，hitbufferexistthennotaccessnetwork。
//
// getcountperiodtimeonestraightholdhave锁：andsendrequestsessionarrangequeueetcsameonesecondarycheckinquireofresult，andnotisrespectivegohit GitHub
// （page刚loadwhenmultiplelabelpagesamewhencomecheck，correctismostallow易triggerlimitflowofwhen刻）。
func (c *releaseCache) get(ctx context.Context, client *http.Client, force bool) (*selfupdate.Release, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !force {
		ttl := releaseTTL
		if c.err != nil {
			ttl = releaseErrTTL
		}
		if !c.at.IsZero() && time.Since(c.at) < ttl {
			return c.rel, c.err
		}
	}

	fetch := c.fetch
	if fetch == nil {
		fetch = selfupdate.FetchLatest
	}
	ctx, cancel := context.WithTimeout(ctx, releaseTimeout)
	defer cancel()
	rel, err := fetch(ctx, client)
	// requestbycancel（userclose了labelpage）notgenerationtable GitHub haveissue，do nottoitwriteenterbufferexist，
	// elsethenbelowonecount访客sessiongettooneitem莫namethat妙of"alreadycancel"error。
	if err != nil && ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
		return c.rel, err
	}
	c.rel, c.err, c.at = rel, err, time.Now()
	return rel, err
}

// updateProgress ispushtofrontendofoneitementerdegree。
type updateProgress struct {
	Phase   selfupdate.Phase `json:"phase"`
	Percent int              `json:"percent"` // onlydownloadranksegmenthavemeaningmeaning；thatremainingis -1
	Message string           `json:"message"`
	Version string           `json:"version,omitempty"`
	Error   string           `json:"error,omitempty"`
}

// updateHub holdhaveonesecondaryupgradelevelofenterdegreeand广broadcastto SSE 订阅one。
//
// running samewhen充when互斥：upgradelevelperiodtimeagainsecondary POST /api/update/apply direct 409，
// avoidtwocount goroutine samewhen往sameonecount artex.new write。
type updateHub struct {
	mu      sync.Mutex
	running bool
	cur     updateProgress
	subs    map[chan updateProgress]struct{}
}

var updHub = &updateHub{
	cur:  updateProgress{Phase: selfupdate.PhaseIdle, Percent: -1},
	subs: map[chan updateProgress]struct{}{},
}

// begin 抢occupyupgradelevelpermission，alreadyinenterrowinthenreturn false。
func (h *updateHub) begin(version string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.running {
		return false
	}
	h.running = true
	h.cur = updateProgress{Phase: selfupdate.PhaseDownload, Percent: 0, Message: "准备in…", Version: version}
	h.fanout(h.cur)
	return true
}

// finish endonesecondaryupgradelevel。err is nil tableshowtemporaryexistsuccess，etcwaitheavystart。
func (h *updateHub) finish(err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.running = false
	if err != nil {
		h.cur = updateProgress{Phase: selfupdate.PhaseFailed, Percent: -1, Message: "updatefailed", Error: err.Error(), Version: h.cur.Version}
	} else {
		h.cur = updateProgress{Phase: selfupdate.PhaseStaged, Percent: 100, Message: "newversionalreadythen绪，correctinheavystart…", Version: h.cur.Version}
	}
	h.fanout(h.cur)
}

func (h *updateHub) publish(ph selfupdate.Phase, pct int, msg string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.cur = updateProgress{Phase: ph, Percent: pct, Message: msg, Version: h.cur.Version}
	h.fanout(h.cur)
}

// fanout mustinholdhave h.mu whencall。订阅one channel ishavebufferof，full了thenlose——
// enterdegreeiscandiscardof瞬wheninformation，absolutelycannotletonecount卡住of SSE connection阻塞upgradelevelthisbody。
func (h *updateHub) fanout(p updateProgress) {
	for ch := range h.subs {
		select {
		case ch <- p:
		default:
		}
	}
}

func (h *updateHub) snapshot() (updateProgress, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.cur, h.running
}

func (h *updateHub) subscribe() (<-chan updateProgress, func()) {
	ch := make(chan updateProgress, 64)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs, ch)
			h.mu.Unlock()
			close(ch)
		})
	}
}

// updateCheck checkinquire GitHub aboveofmostnewcorrecttypeversionandandcurrentversioncompare。
//
// frontendalsosessionstraightconnect api.github.com（GitHub of CORS is *），but**bythisinterfaceis准**：
// downloadisafterenddoof，onlyhaveafterendcanaccess GitHub just谈getaboveupdate。browsedevicecanconnect、servicedeviceconnectnotabove
// of情况很usuallysee（servicedeviceinintranet、orproxyonlyallocateinbrowsedeviceabove），thatwhenpointupdateinevitablefailed，
// notsuch asincheckthisonestepthensuch asrealerror。
func (s *Server) updateCheck(w http.ResponseWriter, r *http.Request) {
	current := BuildVersion
	mode := "binary"
	if selfupdate.InDocker() {
		mode = "docker"
	}
	boot := bootUpdateState()
	out := map[string]any{
		"current":     current,
		"mode":        mode,
		"os":          runtime.GOOS,
		"arch":        runtime.GOARCH,
		"has_backup":  selfupdate.HasBackup(),
		"repo":        selfupdate.Repo,
		"boot_notice": boot.Detail,
		"rolled_back": boot.RolledBack,
	}

	// topbarpromptgobufferexist（default）；userpoint"checkupdate"whencarry force=1 strongmakebacksource。
	force := r.URL.Query().Get("force") != ""
	client := selfupdate.NewClient(s.m.GlobalProxy())
	rel, err := relCache.get(r.Context(), client, force)
	if err != nil {
		out["error"] = err.Error()
		writeJSON(w, 200, out)
		return
	}

	latest := rel.TagName
	out["latest"] = latest
	out["notes"] = rel.Body
	out["html_url"] = rel.HTMLURL
	if !rel.PublishedAt.IsZero() {
		out["published_at"] = rel.PublishedAt.Format(time.RFC3339)
	}

	// newlifename forang-*；checknottowhenfallbackoldlifename artex-*（rollback/upgradelevelto ≤v0.5.21 ofhistorysendcloth）。
	asset := selfupdate.AssetName(latest, runtime.GOOS, runtime.GOARCH)
	if _, ok := rel.FindAsset(asset); !ok {
		if legacy := selfupdate.LegacyAssetName(latest, runtime.GOOS, runtime.GOARCH); legacy != asset {
			if _, ok := rel.FindAsset(legacy); ok {
				asset = legacy
			}
		}
	}
	out["asset"] = asset
	if a, ok := rel.FindAsset(asset); ok {
		out["asset_available"] = true
		out["size"] = a.Size
	} else {
		out["asset_available"] = false
	}

	cmp, comparable := selfupdate.CompareVersions(current, latest)
	out["comparable"] = comparable
	out["has_update"] = comparable && cmp < 0
	if !comparable {
		// opensendconstructbuild（dev / git describe carryaftersuffix）nocancompareofversionnumber。putrowonlysession
		// usecorrecttypeversioncoveragedropthisgroundcorrectindebugoftwoentermake，sodirectnottoupdate。
		out["reason"] = fmt.Sprintf("currentversion %q notiscorrecttypesendclothversion，alreadyprohibituseonekeyupdate", current)
	}
	writeJSON(w, 200, out)
}

// updateApply downloadandtemporaryexistnewversion，completeafterletprocessexitoutputexchangeto守护scriptthisheavystart。
//
// 立刻return 202，practicalworkinafterplatform goroutine aboverun：wholepackagedownloadcancanneedhow manyminute，
// hanginrequestabovesessionbyreversegenerationtimeout掐break。enterdegreego /api/update/stream。
func (s *Server) updateApply(w http.ResponseWriter, r *http.Request) {
	current := BuildVersion

	// gobufferexist：ensureinstallaboveofthenisuserinboundaryfaceabovelooktoandconfirmofthatcountversion。
	client := selfupdate.NewClient(s.m.GlobalProxy())
	rel, err := relCache.get(r.Context(), client, false)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	cmp, comparable := selfupdate.CompareVersions(current, rel.TagName)
	if !comparable {
		writeErr(w, 400, fmt.Sprintf("currentversion %q notiscorrecttypesendclothversion，alreadyprohibituseonekeyupdate", current))
		return
	}
	if cmp >= 0 {
		writeErr(w, 400, fmt.Sprintf("currentalreadyismostnewversion %s", current))
		return
	}
	if !updHub.begin(rel.TagName) {
		writeErr(w, 409, "alreadyhaveonecountupdatecorrectinenterrowin")
		return
	}

	go func() {
		// 刻meaninguse s.ctx andnotisrequestof ctx：HTTP responseonereturnrequestthenend了，
		// hanginitabovefacedownloadsession立刻bycancel。
		err := selfupdate.Stage(s.ctx, client, rel, current, func(ph selfupdate.Phase, pct int, msg string) {
			updHub.publish(ph, pct, msg)
		})
		updHub.finish(err)
		if err != nil {
			log.Printf("[update] updatefailed：%v", err)
			return
		}
		log.Printf("[update] %s → %s alreadytemporaryexist，coming soonexitoutputbycompleteswitchinstall", current, rel.TagName)
		// keeponepointwhentimetomostafteroneitementerdegreepushtofrontend，againtriggerexitoutput。
		time.Sleep(1500 * time.Millisecond)
		requestRestart()
	}()

	writeJSON(w, 202, map[string]any{"ok": true, "target": rel.TagName})
}

// updateRollback mainmoveexitbackaboveoneversion（switchinstallfrontbackupof artex.old）。
func (s *Server) updateRollback(w http.ResponseWriter, r *http.Request) {
	if _, running := updHub.snapshot(); running {
		writeErr(w, 409, "updatecorrectinenterrowin，unable torollback")
		return
	}
	if err := selfupdate.Rollback(); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	log.Printf("[update] alreadymanualrollbacktoaboveoneversion，coming soonexitoutputbycompleteswitch")
	writeJSON(w, 202, map[string]any{"ok": true})
	go func() {
		time.Sleep(500 * time.Millisecond)
		requestRestart()
	}()
}

// updateStream by SSE pushupdateenterdegree。
func (s *Server) updateStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsub := updHub.subscribe()
	defer unsub()

	send := func(p updateProgress) {
		b, _ := json.Marshal(p)
		fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	}
	// firstrepaironeitemcurrentstatus，pagerefreshaftercan立刻looktoenterrowinofupgradelevel。
	cur, _ := updHub.snapshot()
	send(cur)

	ctx := r.Context()
	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case p, ok := <-ch:
			if !ok {
				return
			}
			send(p)
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}
