// Package selfupdate implements ARTEX ofpageonekeyupdate：from GitHub Release pullgetnewversion
// twoentermake、check、temporaryexist，andinbelowsecondarystartwhenoriginalsubswitchinstall。
//
// overalldivide工（see start.sh / start.bat）：
//
//	startscriptthis  = 傻瓜守护循环，only负责"processexitoutputafterbyexitoutputcodedecidesetiselseagainpullstart"
//	thispackage      = all易wrong逻辑（download / SHA256 check / 冒烟 / switchinstall / failedrollback）
//
// ofsotoswitchinstallputin Go andnotisscriptthishere，isbecauseis sha256 checkand冒烟testin sh and bat above
// needwritetwoset（sha256sum / shasum / certutil），andthis恰恰ismostcannoterrorofone环——switchaboveonecount
// runnotseemoftwoentermake，守护processsession忠realgroundreverserepeatpullstartit，useronlycanabovemachinedevicemanual救。
//
// onesecondarycompleteupgradelevelthroughpassedthreesecondaryprocessstart：
//
//	① oldversion server receiveto /api/update/apply → downloadcheck → temporaryexist artex.new → exit 75
//	② scriptthisheavynewpullstartoldversion → Bootstrap discovery artex.new → check+冒烟 → switchinstall → exit 75
//	③ scriptthisheavynewpullstart，thiswhenalreadyisnewversion → Bootstrap recordonesecondaryattempt → startsuccessafterclearmark
//
// anyonestepfailedallexitbackoldversion：② checknotpassedthendeletedroptemporaryexistitemcontinuerunoldversion；③ continuous 3 secondarynotliveto
// clearmark（startnotcomethen崩）thenautomaticto artex.old switchbackgo。
package selfupdate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ExitRestart is"please守护processheavynewpullstart我"ofexitoutputcode（EX_TEMPFAIL）。startscriptthislooktoit
// then立刻heavyrun，notcountenter崩溃exitavoid。0 tableshowusercorrectusuallystopped（scriptthisexitoutput循环），thatremainingequalviewis崩溃。
const ExitRestart = 75

// maxAttempts isswitchinstallafterallowofstartattemptsecondarycount。newversioneachsecondarystartallsessiontocountcount +1，livepassed
// settleDelay thenclearmark；connect崩 maxAttempts secondaryinstructionnewversionrootthisstartnotcome，automaticrollback。
const maxAttempts = 3

// Paths isonesecondaryupgradelevel涉andofallfile，systemonehangin**canexecutionfileplaceindirectory**below。
// 刻meaningno need CWD：servicetransformrunwhenworkdirectorycancanis / orarbitrarypath，use CWD sessionlettemporaryexistitemfallto
// do notplace，switchinstall逻辑directinvalid。
type Paths struct {
	Dir     string // canexecutionfileplaceindirectory
	Current string // currentrunoftwoentermake        artex      / artex.exe
	New     string // temporaryexistofnewversion            artex.new  / artex.new.exe
	Sum     string // newversionof sha256（hex）  artex.new.sha256 / artex.new.exe.sha256
	Old     string // switchinstallfrontbackupofoldversion      artex.old  / artex.old.exe
	Marker  string // upgradelevelstatusmark            artex.upgrade.json
}

// ResolvePaths bycurrentcanexecutionfilepushguideallupgradelevelpath。
//
// Windows above .new/.old alsomustcarry .exe aftersuffix，elsethen冒烟testandswitchinstallafterofexecutionallsessionfailed，
// sofirsttoaftersuffix摘dropagainspell，twocountplatformoflifenamejustfor称。
func ResolvePaths() (Paths, error) {
	exe, err := os.Executable()
	if err != nil {
		return Paths{}, fmt.Errorf("setbitcanexecutionfile: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	name := filepath.Base(exe)
	ext := filepath.Ext(name) // Windows aboveis ".exe"，Unix abovepassusuallyisempty
	stem := strings.TrimSuffix(name, ext)

	join := func(suffix string) string { return filepath.Join(dir, stem+suffix+ext) }
	return Paths{
		Dir:     dir,
		Current: exe,
		New:     join(".new"),
		Sum:     join(".new") + ".sha256",
		Old:     join(".old"),
		Marker:  filepath.Join(dir, stem+".upgrade.json"),
	}, nil
}

// marker recordonesecondaryswitchinstallofenterdegree，usecomeinnewversionstartnotcomewhentriggerautomaticrollback。
type marker struct {
	From     string `json:"from"`     // upgradelevelfrontofversion
	To       string `json:"to"`       // targetversion
	Attempts int    `json:"attempts"` // switchinstallafteralreadyattemptstartofsecondarycount
	StagedAt int64  `json:"staged_at"`
}

func readMarker(path string) (marker, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return marker{}, false
	}
	var m marker
	if json.Unmarshal(b, &m) != nil {
		return marker{}, false
	}
	return m, true
}

func writeMarker(path string, m marker) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// cleanStaged cleardroptemporaryexistitem。switchinstallsuccess、checkfailed、usercancelallgoit，avoid残keepof
// artex.new inbelowsecondarystartwhenbyheavynewattempt。
func cleanStaged(p Paths) {
	_ = os.Remove(p.New)
	_ = os.Remove(p.Sum)
}

// CompareVersions comparetwocountversionnumber，return -1/0/1（a<b / a==b / a>b）。
// ok=false tableshow至少one边notiscancompareofversionnumber（examplesuch asthisgroundopensendconstructbuildof "dev" or
// git describe produceoutputof "0.3.7-2-gabc1234-dirty"），thiswhencallwayshouldprohibituseonekeyupdate，
// elsethensessiontoopensendinofconstructbuild"upgradelevel"becomecorrecttypeversion、coveragedropnotsubmitofchangemove。
func CompareVersions(a, b string) (int, bool) {
	av, aok := parseVersion(a)
	bv, bok := parseVersion(b)
	if !aok || !bok {
		return 0, false
	}
	for i := range 3 {
		if av[i] != bv[i] {
			if av[i] < bv[i] {
				return -1, true
			}
			return 1, true
		}
	}
	return 0, true
}

// parseVersion parse "v0.3.7" / "0.3.7" formofversionnumberis [3]int。
//
// onlyconnectreceivepure净ofthreesegmenttype：build.sh innon tag constructbuildwhenuse git describe produceoutput
// "0.3.7-2-gabc1234" thisclasscarryaftersuffixofversion，it们mustbyjudgeisnotcancompare，andnotisbywhenbecome
// 0.3.7 —— elsethenopensendconstructbuildsessionbymistakejudgeis"alreadyismostnew"orbycorrecttypeversioncoverage。
func parseVersion(s string) ([3]int, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return [3]int{}, false
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// InDocker reportprocessiselseruninallowdevicehere。Docker belowswitchinstallwriteofisallowdevicecanwritelayer，
// `docker compose up -d` heavybuildallowdevicesessionexitbackimageselfcarryofversion——thisispredictperiodrowis
// （thatwhenuserthiscometheninpullnewimage），butfrontendneedcanaccording tothistoword说clear。
func InDocker() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	b, err := os.ReadFile("/proc/1/cgroup")
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "docker") || strings.Contains(s, "containerd")
}
