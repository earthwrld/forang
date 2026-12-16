package selfupdate

import (
	"archive/zip"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// testPaths buildonecount隔离ofupgradeleveldirectory。cannotdirectuse ResolvePaths()——thatsessionpoint totest
// twoentermakethisbody，onerunthento go test ofcanexecutionfilechangename了。
func testPaths(t *testing.T) Paths {
	t.Helper()
	dir := t.TempDir()
	return Paths{
		Dir:     dir,
		Current: filepath.Join(dir, "artex"),
		New:     filepath.Join(dir, "artex.new"),
		Sum:     filepath.Join(dir, "artex.new.sha256"),
		Old:     filepath.Join(dir, "artex.old"),
		Marker:  filepath.Join(dir, "artex.upgrade.json"),
	}
}

// fakeBin writeonecountcanexecutionof壳scriptthis冒充 artex。smokeTest onlyisuse -h pullstartitlookexitoutputcode，
// scriptthiscompletefull够use，andandcomparecompileonecounttruetwoentermake快getmultiple。
func fakeBin(t *testing.T, path, marker string, exitCode int) {
	t.Helper()
	script := "#!/bin/sh\necho " + marker + "\nexit " + itoa(exitCode) + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writeenterfalsetwoentermake %s: %v", path, err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	return string(rune('0' + n))
}

// stage to bin clothsetbecome"alreadytemporaryexistwaitswitchinstall"ofsamplesub：write好 artex.new anditofcheckand。
func stage(t *testing.T, p Paths, marker string, exitCode int) {
	t.Helper()
	fakeBin(t, p.New, marker, exitCode)
	sum, err := fileSHA256(p.New)
	if err != nil {
		t.Fatalf("calculatecheckand: %v", err)
	}
	if err := os.WriteFile(p.Sum, []byte(sum), 0o644); err != nil {
		t.Fatalf("writeentercheckand: %v", err)
	}
}

func readAll(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func requireUnix(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("falsetwoentermakeuseofis sh scriptthis，Windows aboveruncannot")
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b       string
		want       int
		comparable bool
	}{
		{"0.3.7", "0.3.8", -1, true},
		{"0.3.8", "0.3.7", 1, true},
		{"0.3.7", "0.3.7", 0, true},
		{"v0.3.7", "0.3.8", -1, true}, // build.sh remove v，tag carry v，two边allneedrecognize
		{"0.3.7", "v0.3.7", 0, true},
		{"0.9.0", "0.10.0", -1, true}, // bycountcharactercompareandnotischaracterclassicsequence
		{"1.0.0", "0.99.99", 1, true},
		// opensendconstructbuildmustjudgeisnotcancompare，elsethensessionbycorrecttypeversioncoveragedropnotsubmitofchangemove。
		{"dev", "0.3.8", 0, false},
		{"0.3.7-2-gabc1234", "0.3.8", 0, false},
		{"0.3.7-dirty", "0.3.8", 0, false},
		{"0.3", "0.3.8", 0, false},
		{"", "0.3.8", 0, false},
	}
	for _, c := range cases {
		got, ok := CompareVersions(c.a, c.b)
		if ok != c.comparable {
			t.Errorf("CompareVersions(%q,%q) comparable=%v, expect %v", c.a, c.b, ok, c.comparable)
			continue
		}
		if ok && got != c.want {
			t.Errorf("CompareVersions(%q,%q)=%d, expect %d", c.a, c.b, got, c.want)
		}
	}
}

func TestResolvePathsNaming(t *testing.T) {
	p, err := ResolvePaths()
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	// closekeynotvariable：allupgradelevelfileallandcanexecutionfilesamedirectory。fallto CWD sessionletservicetransformrun
	// （workdirectorycancanis /）whenofswitchinstall彻底invalid。
	for name, path := range map[string]string{"New": p.New, "Sum": p.Sum, "Old": p.Old, "Marker": p.Marker} {
		if filepath.Dir(path) != p.Dir {
			t.Errorf("%s notincanexecutionfiledirectorybelow: %s (expect %s)", name, path, p.Dir)
		}
	}
	// Windows above .new/.old mustkeep .exe，elsethen冒烟testandswitchinstallafterofexecutionallsessionfailed。
	if runtime.GOOS == "windows" {
		if !strings.HasSuffix(p.New, ".exe") || !strings.HasSuffix(p.Old, ".exe") {
			t.Errorf("Windows above .new/.old mustby .exe 结tail: new=%s old=%s", p.New, p.Old)
		}
	}
}

func TestVerifyStagedRejectsTamperedBinary(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	stage(t, p, "new", 0)

	// checkandwrite好ofafteragainchangemovefile，模拟download损坏 / bydroppackage。
	fakeBin(t, p.New, "tampered", 0)
	if err := verifyStaged(p); err == nil {
		t.Fatal("expect SHA256 notmatchbyreject，yetpasspassed了")
	}
}

func TestVerifyStagedRejectsUnrunnableBinary(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	stage(t, p, "broken", 1) // canexecutionbutexitoutputcodenon 0

	if err := verifyStaged(p); err == nil {
		t.Fatal("expect冒烟testfailedbyreject，yetpasspassed了")
	}
}

func TestApplyStagedHappyPath(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "old", 0)
	stage(t, p, "new", 0)
	if err := writeMarker(p.Marker, marker{From: "0.3.7", To: "0.3.8"}); err != nil {
		t.Fatalf("writemark: %v", err)
	}

	action, st := applyStaged(p)
	if action != Restart {
		t.Fatalf("expect Restart，getto %v", action)
	}
	if !st.Pending {
		t.Error("switchinstallafterstatusshouldis Pending")
	}
	if !strings.Contains(readAll(t, p.Current), "new") {
		t.Error("artex shouldalreadybyreplaceswitchisnewversion")
	}
	if !strings.Contains(readAll(t, p.Old), "old") {
		t.Error("oldversionshouldbackupto artex.old")
	}
	if _, err := os.Stat(p.New); !os.IsNotExist(err) {
		t.Error("switchinstallafter artex.new shouldalready消lose")
	}
	if _, err := os.Stat(p.Sum); !os.IsNotExist(err) {
		t.Error("switchinstallaftercheckandfileshouldalreadyclean")
	}
	// markmustkeep着，belowonesecondarystart（runofisnewversion）relyitcountcount、mustneedwhenrollback。
	if _, ok := readMarker(p.Marker); !ok {
		t.Error("switchinstallafterupgradelevelmarkshouldkeep")
	}
}

func TestApplyStagedKeepsCurrentWhenVerifyFails(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "old", 0)
	stage(t, p, "new", 0)
	fakeBin(t, p.New, "tampered", 0) // breakcheckand

	action, st := applyStaged(p)
	if action != Continue {
		t.Fatalf("checkfailedwhenexpect Continue，getto %v", action)
	}
	if !st.FailedStage {
		t.Error("statusshouldmarkis FailedStage")
	}
	if !strings.Contains(readAll(t, p.Current), "old") {
		t.Fatal("checkfailedwhenabsolutelycannotmovecurrentversion")
	}
	if _, err := os.Stat(p.New); !os.IsNotExist(err) {
		t.Error("checkfailedoftemporaryexistitemshouldbyclean，elsethenbelowsecondarystartsessionagain试one遍")
	}
}

func TestSwapOverwritesPreviousBackup(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "v2", 0)
	fakeBin(t, p.Old, "v1", 0) // aboveoneroundupgradelevelkeepbelowofbackup
	stage(t, p, "v3", 0)

	if err := swap(p); err != nil {
		t.Fatalf("swap: %v", err)
	}
	if !strings.Contains(readAll(t, p.Current), "v3") {
		t.Error("shouldswitchinstallto v3")
	}
	if !strings.Contains(readAll(t, p.Old), "v2") {
		t.Error("backupshouldupdateis刚byswitchbelowof v2")
	}
}

func TestConfirmCountsAttemptsThenRollsBack(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "broken-new", 0)
	fakeBin(t, p.Old, "good-old", 0)
	m := marker{From: "0.3.7", To: "0.3.8"}

	// front maxAttempts secondarystartonly累countcountcount，letnewversionhavemachinesessionselfselfstationstable。
	for i := 1; i <= maxAttempts; i++ {
		action, st := confirmOrRollback(p, m)
		if action != Continue {
			t.Fatalf("th %d secondaryattemptexpect Continue，getto %v", i, action)
		}
		if !st.Pending {
			t.Errorf("th %d secondaryattemptstatusshouldis Pending", i)
		}
		got, ok := readMarker(p.Marker)
		if !ok || got.Attempts != i {
			t.Fatalf("th %d secondaryattemptafter attempts=%d（ok=%v），expect %d", i, got.Attempts, ok, i)
		}
		m = got
	}

	// again崩onesecondarythenexceedlimit，automatictooldversionswitchbackcome。
	action, st := confirmOrRollback(p, m)
	if action != Restart {
		t.Fatalf("exceedpassedattemptlimitwhenexpect Restart，getto %v", action)
	}
	if !st.RolledBack {
		t.Error("statusshouldmarkis RolledBack")
	}
	if !strings.Contains(readAll(t, p.Current), "good-old") {
		t.Fatal("shouldalreadyrollbacktooldversion")
	}
	if _, err := os.Stat(p.Marker); !os.IsNotExist(err) {
		t.Error("rollbackaftermarkshouldclear，elsethensessionnolimitrollback")
	}
	// startnotcomeofthatcountversionkeepdoarrangecheck，notdirectdelete。
	if _, err := os.Stat(p.Current + ".failed"); err != nil {
		t.Error("failedofversionshouldkeepis .failed supplyarrangecheck")
	}
}

func TestManualRollbackIsReversible(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "v2", 0)
	fakeBin(t, p.Old, "v1", 0)

	// Rollback() go ResolvePaths()，thisheredirecttest底layerofexchangeswitchsemantic。
	tmp := p.Current + ".swap"
	if err := os.Rename(p.Current, tmp); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(p.Old, p.Current); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, p.Old); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(readAll(t, p.Current), "v1") {
		t.Error("rollbackaftercurrentversionshouldis v1")
	}
	if !strings.Contains(readAll(t, p.Old), "v2") {
		t.Error("rollbackafterbackupshouldchangebecome v2，thissamplestillcanagain滚backgo")
	}
}

func TestParseSums(t *testing.T) {
	const (
		linuxSum = "1111111111111111111111111111111111111111111111111111111111111111"
		winSum   = "ABCDEF0000000000000000000000000000000000000000000000000000000000"
	)
	// sha256sum outputisdoubleemptyframedivide隔；shasum -a 256 intwoentermakemodebelowsessiontofilenameadd *。
	raw := linuxSum + "  artex-0.3.8-linux-amd64.zip\n" +
		winSum + " *artex-0.3.8-windows-amd64.zip\n" +
		"\n" +
		"garbage line\n" + // 恰好twocountfield，butfirstcountnotissummary
		"deadbeef  artex-0.3.8-darwin-arm64.zip\n" // summarylengthnotfor

	out := parseSums(raw)
	if out["artex-0.3.8-linux-amd64.zip"] != linuxSum {
		t.Errorf("linux entryparseerror: %v", out)
	}
	// summarysystemonesmallwrite，compareforwhenjustwill notbecausesizewritemistakejudgeisnotmatch。
	if got := out["artex-0.3.8-windows-amd64.zip"]; got != strings.ToLower(winSum) {
		t.Errorf("windows entryerror（* frontsuffixshould剥离、summaryshouldconvertsmallwrite）: %q", got)
	}
	if len(out) != 2 {
		t.Errorf("shouldignoreemptyrow、nonsummaryrowandlengthnotforofrow，getto %v", out)
	}
}

func TestExtractBinaryFindsNestedEntry(t *testing.T) {
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "release.zip")

	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	// realsendclothpackageofstructure：forang-<version>-<os>-<arch>/forang（v0.5.22 start），outsideaddif干干扰file。
	for name, body := range map[string]string{
		"forang-0.5.22-linux-amd64/README.md":           "readme",
		"forang-0.5.22-linux-amd64/skills/a.md":         "skill",
		"pkg/forang" + exe:              "#!/bin/sh\nexit 0\n",
		"forang-0.5.22-linux-amd64/config.example.json": "{}",
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	dst := filepath.Join(dir, "out")
	if err := extractBinary(zipPath, dst); err != nil {
		t.Fatalf("extractBinary: %v", err)
	}
	if got := readAll(t, dst); !strings.Contains(got, "exit 0") {
		t.Errorf("solvecompressoutputcomeofnotis artex canexecutionfile: %q", got)
	}
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Error("solvecompressoutputoftwoentermakemustcarryexecutionbit")
	}
}

func TestExtractBinaryMissingEntry(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "release.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("artex-0.3.8-linux-amd64/README.md")
	_, _ = w.Write([]byte("readme"))
	_ = zw.Close()
	f.Close()

	if err := extractBinary(zipPath, filepath.Join(dir, "out")); err == nil {
		t.Fatal("packageinsidenocanexecutionfilewhenshoulderror")
	}
}

func TestCheckURLRejectsNonGitHub(t *testing.T) {
	bad := []string{
		"http://github.com/x",           // non HTTPS
		"https://evil.com/artex.zip",    // domainnotinwhitenamesingle
		"https://github.com.evil.com/x", // aftersuffixfakeinstall
		"https://raw.githubusercontent.com.evil.com/x",
	}
	for _, raw := range bad {
		u := mustParse(t, raw)
		if err := checkURL(u); err == nil {
			t.Errorf("checkURL(%q) shouldwhenreject", raw)
		}
	}
	good := []string{
		"https://api.github.com/repos/x/releases/latest",
		"https://objects.githubusercontent.com/blah",
		"https://GitHub.com/x", // domainsizewritenotsensitive
	}
	for _, raw := range good {
		u := mustParse(t, raw)
		if err := checkURL(u); err != nil {
			t.Errorf("checkURL(%q) shouldwhenputrow，yeterror: %v", raw, err)
		}
	}
}

func TestAssetNameMatchesBuildScript(t *testing.T) {
	// build.sh of package_binary useofis forang-<version>-<os>-<arch>.zip（v0.5.22 start，
	// ≤v0.5.21 historyassetis artex-*），andversionnumberremove了 v frontsuffix。thishereforwrongonecountcharacter，
	// allplatformofonekeyupdateallsessionfindnottoasset。
	if got := AssetName("v0.3.8", "linux", "amd64"); got != "forang-0.3.8-linux-amd64.zip" {
		t.Errorf("AssetName = %q", got)
	}
	if got := AssetName("0.3.8", "windows", "amd64"); got != "forang-0.3.8-windows-amd64.zip" {
		t.Errorf("AssetName = %q", got)
	}
	if got := LegacyAssetName("v0.5.21", "linux", "amd64"); got != "artex-0.5.21-linux-amd64.zip" {
		t.Errorf("LegacyAssetName = %q", got)
	}
}

func mustParse(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}
	return u
}

func TestSettleClearsMarkerAndStopsRollback(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "new", 0)
	fakeBin(t, p.Old, "old", 0)
	if err := writeMarker(p.Marker, marker{From: "0.3.7", To: "0.3.8", Attempts: 2}); err != nil {
		t.Fatal(err)
	}

	settle(p)

	if _, err := os.Stat(p.Marker); !os.IsNotExist(err) {
		t.Fatal("confirmstablesetafterupgradelevelmarkmustclear")
	}
	// marknot了，aftercontinuecorrectusuallyheavystartthenwill notagain累countsecondarycount、alsowill notmistaketriggerrollback。
	if _, ok := readMarker(p.Marker); ok {
		t.Error("markreadshouldfailed")
	}
	// backupneedkeep着，userstillcanmanualrollback。
	if _, err := os.Stat(p.Old); err != nil {
		t.Error("confirmstablesetafterstillshouldkeepaboveoneversionbackup")
	}
}

func TestSettleIsNoopWithoutMarker(t *testing.T) {
	requireUnix(t)
	p := testPaths(t)
	fakeBin(t, p.Current, "cur", 0)
	settle(p) // generalpassstartpath，notthis panic alsonotthismoveanyfile
	if _, err := os.Stat(p.Current); err != nil {
		t.Error("nomarkwhen settle notshouldaffectanyfile")
	}
}

// TestExtractBinaryLegacyName fallback：rollbackto ≤v0.5.21 ofhistorypackage（insidename artex）alsocansolveoutput。
func TestExtractBinaryLegacyName(t *testing.T) {
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "legacy.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("pkg/artex" + exe)
	_, _ = w.Write([]byte("#!/bin/sh\nlegacy-ok\n"))
	_ = zw.Close()
	f.Close()

	dst := filepath.Join(dir, "out")
	if err := extractBinary(zipPath, dst); err != nil {
		t.Fatalf("oldlifenamepackageshouldcansolveoutput: %v", err)
	}
	if got := readAll(t, dst); !strings.Contains(got, "legacy-ok") {
		t.Errorf("solvecompresscontentnotfor: %q", got)
	}
}

// TestExtractBinaryPrefersNewName doublenameandexistwhenmustselect forang（防notcomepackageinsidemeaningoutsidedoublename）。
func TestExtractBinaryPrefersNewName(t *testing.T) {
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "both.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("pkg/artex" + exe)
	_, _ = w.Write([]byte("legacy-body"))
	// 故meaningtooldnameputfrontface：forang hiti.e.终select，notreceiveappearsmoothsequenceaffect
	w2, _ := zw.Create("pkg/forang" + exe)
	_, _ = w2.Write([]byte("new-body"))
	_ = zw.Close()
	f.Close()

	dst := filepath.Join(dir, "out")
	if err := extractBinary(zipPath, dst); err != nil {
		t.Fatalf("extractBinary: %v", err)
	}
	if got := readAll(t, dst); got != "new-body" {
		t.Errorf("shouldexcellentfirst forang lifename, got %q", got)
	}
}
