package server

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Autumn-27/artex/selfupdate"
)

// releaseCache isprotect GitHub allocateforeheadofthatonelayer：notauthenticationof API onlyhave 60 secondary/hour/IP，
// andtopbarof"havenewversion"prompteachsecondarywholepageloadallsessioncheckonesecondary。bufferexistone旦invalid，usermultipleopenseveral
// labelpagethensessiontoallocateforehead耗光，ofaftertrue想updatereverseandchecknotmove。

func newTestCache(fetch func(context.Context, *http.Client) (*selfupdate.Release, error)) *releaseCache {
	return &releaseCache{fetch: fetch}
}

func TestReleaseCacheServesFromCache(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return &selfupdate.Release{TagName: "v0.3.8"}, nil
	})

	for range 5 {
		rel, err := c.get(t.Context(), nil, false)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if rel.TagName != "v0.3.8" {
			t.Fatalf("TagName = %q", rel.TagName)
		}
	}
	if calls != 1 {
		t.Errorf("5 secondarycheckinquireonlyshouldbacksource 1 secondary，practical %d secondary", calls)
	}
}

func TestReleaseCacheForceBypasses(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return &selfupdate.Release{TagName: "v0.3.8"}, nil
	})

	if _, err := c.get(t.Context(), nil, false); err != nil {
		t.Fatal(err)
	}
	// userpoint「checkupdate」mustgettoreal-timeresult，elsethen刚sendclothofversionneedetcbufferexistexpiredjustlookgetsee。
	if _, err := c.get(t.Context(), nil, true); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("force shouldbypassbufferexist，expectbacksource 2 secondary，practical %d secondary", calls)
	}
}

func TestReleaseCacheExpiresAfterTTL(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return &selfupdate.Release{TagName: "v0.3.8"}, nil
	})

	if _, err := c.get(t.Context(), nil, false); err != nil {
		t.Fatal(err)
	}
	// tofalllibrarywhentime往front拨to刚expired，模拟 TTL topoint。
	c.at = time.Now().Add(-releaseTTL - time.Second)
	if _, err := c.get(t.Context(), nil, false); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Errorf("TTL expiredaftershouldheavynewbacksource，expect 2 secondary，practical %d secondary", calls)
	}
}

func TestReleaseCacheUsesShorterTTLForErrors(t *testing.T) {
	calls := 0
	c := newTestCache(func(context.Context, *http.Client) (*selfupdate.Release, error) {
		calls++
		return nil, errors.New("github notcanreach")
	})

	if _, err := c.get(t.Context(), nil, false); err == nil {
		t.Fatal("expectreturnerror")
	}
	// failedresultalsoneedbufferexistonesession儿，elsethen GitHub notcanreachwheneachsecondarypageloadallwhiteetconesecondarytimeout。
	if _, err := c.get(t.Context(), nil, false); err == nil {
		t.Fatal("expectreturnerror")
	}
	if calls != 1 {
		t.Errorf("errorshould短whenbufferexist，expectbacksource 1 secondary，practical %d secondary", calls)
	}

	// buterrorof TTL mustbrightshow短atsuccessof，networkrestoreafterneedcan很快self愈。
	if releaseErrTTL >= releaseTTL {
		t.Fatalf("error TTL(%v) must短atsuccess TTL(%v)", releaseErrTTL, releaseTTL)
	}
	c.at = time.Now().Add(-releaseErrTTL - time.Second)
	if _, err := c.get(t.Context(), nil, false); err == nil {
		t.Fatal("expectreturnerror")
	}
	if calls != 2 {
		t.Errorf("error TTL expiredaftershouldretry，expect 2 secondary，practical %d secondary", calls)
	}
}

func TestReleaseCacheDoesNotPoisonOnCallerCancel(t *testing.T) {
	good := &selfupdate.Release{TagName: "v0.3.8"}
	c := newTestCache(func(ctx context.Context, _ *http.Client) (*selfupdate.Release, error) {
		return good, nil
	})
	if _, err := c.get(t.Context(), nil, false); err != nil {
		t.Fatal(err)
	}

	// 访客closedroplabelpagesessioncancelrequest。thatnotgenerationtable GitHub haveissue，absolutelycannotto"alreadycancel"
	// writeenterbufferexist——elsethenconnectbelowcome 30 minuteinsideeach访客allsessionreceivetooneitem莫namethat妙oferror。
	c.fetch = func(ctx context.Context, _ *http.Client) (*selfupdate.Release, error) {
		return nil, ctx.Err()
	}
	c.at = time.Now().Add(-releaseTTL - time.Second) // letbufferexistexpired，逼itbacksource

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.get(ctx, nil, false); err == nil {
		t.Fatal("callwayalreadycancelwhenshouldtoerror透passtoit")
	}

	// closekeynotvariable：bycancelofthatonesecondarynotkeepbelowany痕迹——bufferexistheresinceno"alreadycancel"thiscounterror，
	// alsostill保着aboveonesecondaryof好result。
	if c.err != nil {
		t.Fatalf("cancelerrornotshouldwriteenterbufferexist，getto %v", c.err)
	}
	if c.rel == nil || c.rel.TagName != "v0.3.8" {
		t.Fatalf("bufferexistshouldkeepaboveonesecondaryof好result，getto %+v", c.rel)
	}

	// thatsecondarycancelnotswitchcomeanynewdata，sobelowonecount访客manageshouldheavynewbacksource——andandcancorrectusuallygettoresult，
	// will notbyaboveonesecondaryofcancelconnect累。
	c.fetch = func(context.Context, *http.Client) (*selfupdate.Release, error) {
		return good, nil
	}
	rel, err := c.get(t.Context(), nil, false)
	if err != nil {
		t.Fatalf("cancelofafterofcorrectusuallyrequestnotshoulderror: %v", err)
	}
	if rel == nil || rel.TagName != "v0.3.8" {
		t.Fatalf("shouldgettocorrectusuallyresult，getto %+v", rel)
	}
}
