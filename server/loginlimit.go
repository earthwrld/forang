package server

// loginlimit.go — loginlimit速（递increase锁set）。
//
// 背景：platformcancanby映射topublicnet（intranet穿透/tunnel），password爆破from"intranetnoperson管"changebecome
// real威胁；originalimplementis 15 minute滑movewindowinside 5 secondaryfailedafterrejecttowindowexpired，attackoneonlyneed
// 拖慢节奏thencanlong-term试。appearinchangeis**staircasetype锁set**：
//
//	th 1 round 5 secondaryfailed → 锁 5 minute
//	th 2 round 5 secondaryfailed → 锁 30 minute
//	th 3 roundandbyafter   → 锁 1 hour
//
// successloginclearzero；1 hournofailedthenthisroundfailedcountcountreturnzero（锁setetclevelkeep，avoid"歇session儿againcome"clear档）。
//
// twocount维degreesamewhencountcount：
//   - IP 维degree：挡住singlemachine爆破；
//   - account维degree：i.e.usecustomerendfakebuild X-Forwarded-For / CF-Connecting-IP，
//     account维degreeofcountcountrelyoldsessiontrigger锁set，avoid"switchheadi.e.bypass"。
//
// IP getvalue：onlyhavefromback环（thismachine nginx reversegeneration）ofrequestjust信任proxyhead，thatitsourceonelawuse
// TCP forendaddress，防止externaldirectfakebuild。

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	loginFailLimit = 5 // eachroundallowoffailedsecondarycount，reachtoi.e.enterbelowone档锁set
	// failedcountcountinnonewfailedwhenofself然衰减whentime
	loginFailIdleReset = time.Hour
)

// loginLockSteps 锁setstaircase：th 1 round 5 minute、th 2 round 30 minute、th 3 roundstart 1 hour。
var loginLockSteps = []time.Duration{5 * time.Minute, 30 * time.Minute, time.Hour}

type loginState struct {
	fails    int       // currentroundinsideoffailedsecondarycount
	level    int       // alreadytriggerof锁setroundcount（0 tableshowfromnot锁set）
	until    time.Time // 锁setsolve除whentime
	lastFail time.Time
}

type loginLimiter struct {
	mu sync.Mutex
	m  map[string]*loginState
}

func newLoginLimiter() *loginLimiter { return &loginLimiter{m: map[string]*loginState{}} }

// clientIP returnuseatlimit速ofcustomerend IP。
// only when TCP forendisback环（nginx reversegeneration）whenjust信任proxyhead，elsethenuse TCP forendaddress。
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = r.RemoteAddr
	}
	if host == "127.0.0.1" || host == "::1" || host == "::ffff:127.0.0.1" {
		if ip := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); ip != "" {
			return ip
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			if i := strings.IndexByte(xff, ','); i > 0 {
				xff = xff[:i]
			}
			if ip := strings.TrimSpace(xff); ip != "" {
				return ip
			}
		}
	}
	return host
}

// loginKeys returnthissecondaryloginneedcountenteroftwocount key：IP 维degreeandaccount维degree。
func loginKeys(r *http.Request, username string) (string, string) {
	return "ip|" + clientIP(r), "acct|" + strings.ToLower(strings.TrimSpace(username))
}

// allow judgmentiselseputrow；by锁whenreturnremainingetcwaitwhentime。
func (l *loginLimiter) allow(keys ...string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	var wait time.Duration
	for _, k := range keys {
		st := l.m[k]
		if st == nil {
			continue
		}
		if st.until.After(now) {
			if d := st.until.Sub(now); d > wait {
				wait = d
			}
		}
	}
	if wait > 0 {
		return false, wait
	}
	return true, 0
}

// record recordonesecondaryfailed；reachto阈valuethenbystaircase锁set。
func (l *loginLimiter) record(keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	for _, k := range keys {
		st := l.m[k]
		if st == nil {
			st = &loginState{}
			l.m[k] = st
		}
		if !st.lastFail.IsZero() && now.Sub(st.lastFail) > loginFailIdleReset {
			st.fails = 0
		}
		st.fails++
		st.lastFail = now
		if st.fails >= loginFailLimit {
			idx := st.level
			if idx >= len(loginLockSteps) {
				idx = len(loginLockSteps) - 1
			}
			st.until = now.Add(loginLockSteps[idx])
			st.level++
			st.fails = 0
		}
	}
	// fallbackclean：onlyin key countvolumeout of controlwhentriggeronesecondary
	if len(l.m) > 4096 {
		for k, v := range l.m {
			if v.until.Before(now) && now.Sub(v.lastFail) > loginFailIdleReset {
				delete(l.m, k)
			}
		}
	}
}

// remaining returnthisroundstill剩how manysecondarycanattempt（gettwocount维degreeheremorestrictof）。
func (l *loginLimiter) remaining(keys ...string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	best := loginFailLimit
	for _, k := range keys {
		st := l.m[k]
		if st == nil {
			continue
		}
		if left := loginFailLimit - st.fails; left < best {
			best = left
		}
	}
	if best < 0 {
		best = 0
	}
	return best
}

// reset successloginafterclearzero（twocount维degreeonestartclear）。
func (l *loginLimiter) reset(keys ...string) {
	l.mu.Lock()
	for _, k := range keys {
		delete(l.m, k)
	}
	l.mu.Unlock()
}
