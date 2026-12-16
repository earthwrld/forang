package db

import (
	"fmt"
	"testing"
	"time"
)

// InsertSettingIfAbsent is auth.password_hash offallback：callwayof GetSetting checkcancan
// becauseisdatabaseerrorandinvalid，alsocancanbyandsendrequest插queue（bcrypt needrunhow manyten毫second），so"onlyfirstsecondary
// canset"of保proofmustfallinmainkeyconstraintabove，andnotisabovelayerof if judgment。
func TestInsertSettingIfAbsentDoesNotOverwrite(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	defer d.Close()

	// usetest专belong key，absolutelynot碰opensendlibraryhererealof auth.password_hash。
	key := fmt.Sprintf("test.insert_if_absent.%d", time.Now().UnixNano())
	defer func() { _, _ = d.Exec(`DELETE FROM settings WHERE key=$1`, key) }()

	inserted, err := d.InsertSettingIfAbsent(key, "first")
	if err != nil {
		t.Fatal(err)
	}
	if !inserted {
		t.Fatal("firstsecondarywriteentershouldreturn inserted=true")
	}

	inserted, err = d.InsertSettingIfAbsent(key, "second")
	if err != nil {
		t.Fatal(err)
	}
	if inserted {
		t.Fatal("keyalready existswhenshouldreturn inserted=false")
	}

	got, ok, err := d.GetSetting(key)
	if err != nil || !ok {
		t.Fatalf("GetSetting: ok=%v err=%v", ok, err)
	}
	if got != "first" {
		t.Fatalf("valuebycoveragebecome %q，shouldmaintain %q", got, "first")
	}
}
