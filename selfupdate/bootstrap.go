package selfupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

// smokeEnv letby冒烟testpullstartofsubprocessdirectskippassed Bootstrap。
//
// strictcome说notaddalsowill notoutput事：subprocessof os.Executable() is artex.new，pushexportcomeof
// allpathallcarry .new frontsuffix，碰nottotruecorrectofupgradelevelfile。butdependencythistype巧merge太脆弱，
// explicit短routeoneeye了然，also省dropsubprocessonesecondaryno谓of磁diskprobe。
const smokeEnv = "ARTEX_SELFUPDATE_SMOKE"

// Action is Bootstrap to main ofinstruction。
type Action int

const (
	// Continue：lightusuallystart server。
	Continue Action = iota
	// Restart：立刻by ExitRestart exitoutput，let守护scriptthisheavynewpullstart。
	Restart
)

// State descriptionthissecondarystartwhenofupgradelevelstatus，supply /api/update/check such asreal告诉frontend
// "aboveonesecondaryupgradelevelissuccess了stillisbyrollback了"。
type State struct {
	Pending     bool   // switchinstallafteryetnotconfirmstableset
	RolledBack  bool   // thissecondarystart刚刚executionpassedautomaticrollback
	FailedStage bool   // temporaryexistitemcheck/冒烟notpasspassed，alreadydiscard
	Detail      string // towardsuserofonesentencewordinstruction
}

// Bootstrap in main ofmostopenheadrun，mustinany监听port、opendatabaseoffrontcall。
//
// threetypescopeface：
//
//	① existintemporaryexistitem artex.new  → check + 冒烟，passpassedthenswitchinstallandrequireheavystart；notpasspassedthendiscardcontinuerunoldversion
//	② only剩markfile          → instruction刚switchinstallcomplete，累countonesecondaryattempt；continuousfailed够multiplesecondarythenrollback
//	③ whatallno            → correctusuallystart
func Bootstrap() (Action, State) {
	if os.Getenv(smokeEnv) != "" {
		return Continue, State{}
	}
	p, err := ResolvePaths()
	if err != nil {
		log.Printf("[update] skippassedself举：%v", err)
		return Continue, State{}
	}

	if _, err := os.Stat(p.New); err == nil {
		return applyStaged(p)
	}

	m, ok := readMarker(p.Marker)
	if !ok {
		return Continue, State{}
	}
	return confirmOrRollback(p, m)
}

// applyStaged process"existintemporaryexistitem"ofscopeface：checkpasspassedthenswitchinstall，failedthendiscard。
//
// thishereiswholecountupgradelevelchainrouteonlyonesessioncoveragecanexecutionfileofgroundway，alsoismostafteroneway闸door——冒烟test挡drop
// download损坏、架constructselectwrong、dynamicchainconnectlacklosethisclassissue。one旦putrowonecountrunnotseemoftwoentermake，
// 守护scriptthissessionunknown疲倦groundreverserepeatpullstartit，and Go coderootthisnotmachinesessionrun，automaticrollbackalsothennofrom谈start。
func applyStaged(p Paths) (Action, State) {
	m, _ := readMarker(p.Marker)

	if err := verifyStaged(p); err != nil {
		log.Printf("[update] temporaryexistofnewversionnotpasspassedcheck，alreadydiscard，continueruncurrentversion：%v", err)
		cleanStaged(p)
		_ = os.Remove(p.Marker)
		return Continue, State{FailedStage: true, Detail: "newversioncheckfailed，alreadydiscard：" + err.Error()}
	}

	if err := swap(p); err != nil {
		log.Printf("[update] switchinstallfailed，continueruncurrentversion：%v", err)
		cleanStaged(p)
		_ = os.Remove(p.Marker)
		return Continue, State{FailedStage: true, Detail: "switchinstallfailed：" + err.Error()}
	}

	// switchinstallsuccess。keepmark，exchangetobelowonesecondarystart（runofthenisnewversion）confirmiselsestableset。
	m.Attempts = 0
	if m.StagedAt == 0 {
		m.StagedAt = time.Now().Unix()
	}
	if err := writeMarker(p.Marker, m); err != nil {
		log.Printf("[update] writeupgradelevelmarkfailed（losegoautomaticrollbackcapability）：%v", err)
	}
	log.Printf("[update] alreadyswitchinstallto %s，exitoutputbyheavystart（exit %d）", orUnknown(m.To), ExitRestart)
	return Restart, State{Pending: true}
}

// confirmOrRollback process"switchinstallafterofstart"：累countattemptsecondarycount，exceedlimitthentooldversionswitchbackcome。
//
// countcountonlyin Go coderunseemafterjust递increase，soitcoverageofis"canexecutionbutinitialtransformwhen崩溃"
// （configurationincompatible、portbyoccupy、DB 迁move炸了）thisclassfailure；"rootthisunable to exec" byswitchinstallfrontof
// 冒烟test挡住，twoonemergeseemjustiscompleteof。
func confirmOrRollback(p Paths, m marker) (Action, State) {
	m.Attempts++
	if m.Attempts > maxAttempts {
		if err := rollback(p); err != nil {
			// rollbackallfailed了thendo notagainheavystart了，elsethensession陷enternolimitheavystart。cleardropmark，
			// letprocessbycurrentstatusstart——startnotcomeofworduser至少caninlogherelooktoreason。
			log.Printf("[update] newversioncontinuous %d secondarystartfailed，androllbackfailed：%v", maxAttempts, err)
			_ = os.Remove(p.Marker)
			return Continue, State{Detail: "newversionstartfailedandrollbackfailed：" + err.Error()}
		}
		log.Printf("[update] newversioncontinuous %d secondarystartfailed，alreadyrollbackto %s，exitoutputbyheavystart（exit %d）",
			maxAttempts, orUnknown(m.From), ExitRestart)
		_ = os.Remove(p.Marker)
		return Restart, State{RolledBack: true, Detail: fmt.Sprintf("newversionstartfailed，alreadyrollbackto %s", orUnknown(m.From))}
	}
	if err := writeMarker(p.Marker, m); err != nil {
		log.Printf("[update] updateupgradelevelmarkfailed：%v", err)
	}
	log.Printf("[update] newversionstartin（th %d/%d secondaryattempt），stablesetrunafterwillconfirmupgradelevel",
		m.Attempts, maxAttempts)
	return Continue, State{Pending: true}
}

// Settle confirmnewversionalreadystablesetrun，clearupgradelevelmark。
//
// by main in HTTP 监听seemofafterdelaycall：livepassedthissegmentwhentimejustcalculatecount，elsethenmarkkeepinoriginalground，
// belowsecondarystartcontinue累countattemptsecondarycount，straighttotriggerrollback。
func Settle() {
	p, err := ResolvePaths()
	if err != nil {
		return
	}
	settle(p)
}

func settle(p Paths) {
	if _, ok := readMarker(p.Marker); !ok {
		return // notisupgradelevelafterofstart，no事cando
	}
	if err := os.Remove(p.Marker); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("[update] clearupgradelevelmarkfailed：%v", err)
		return
	}
	log.Printf("[update] newversionrunstableset，upgradelevelcomplete（aboveoneversionkeepis %s）", p.Old)
}

// SettleDelay isdetermine"newversionlivebelowcome了"placeneedofrunwhenlong。
const SettleDelay = 30 * time.Second

// verifyStaged checktemporaryexistitem：firstcomparefor SHA256，againtruecorrecttoitpullseemrunonesecondary。
func verifyStaged(p Paths) error {
	want, err := os.ReadFile(p.Sum)
	if err != nil {
		return fmt.Errorf("readcheckand: %w", err)
	}
	got, err := fileSHA256(p.New)
	if err != nil {
		return fmt.Errorf("calculatecheckand: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(string(want)), got) {
		return errors.New("SHA256 notmatch（download损坏orby篡change）")
	}
	return smokeTest(p.New)
}

// smokeTest use -h pullstartnewtwoentermake，confirmitincurrentsystemabovetrueofcanexecution。
// thiscan挡dropdownloadtruncate、架constructselectwrong（exec format error）、lackdependencyetconebigclassissue。
func smokeTest(bin string) error {
	if err := os.Chmod(bin, 0o755); err != nil {
		return fmt.Errorf("赋予executionpermission: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, "-h")
	cmd.Env = append(os.Environ(), smokeEnv+"=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return errors.New("冒烟testtimeout（newtwoentermakenoresponse）")
	}
	if err != nil {
		snippet := strings.TrimSpace(string(out))
		if len(snippet) > 300 {
			snippet = snippet[:300] + "…"
		}
		return fmt.Errorf("冒烟testfailed: %v: %s", err, snippet)
	}
	return nil
}

// swap tocurrenttwoentermakeswitchbecometemporaryexistofnewversion。
//
// Unix and Windows allallow rename onecountcorrectinrunofcanexecutionfile（Windows prohibitofisdeleteand
// coverage，rename notinthatcolumn），sothisherenotneedneeddivideplatform，alsonotneedneedfirststopdropselfself。
func swap(p Paths) error {
	// Windows of rename will notcoveragealready existsoftarget，aboveoneroundupgradelevelkeepbelowof .old mustfirstcleardrop。
	if err := os.Remove(p.Old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cleanoldbackup %s: %w", p.Old, err)
	}
	if err := os.Rename(p.Current, p.Old); err != nil {
		return fmt.Errorf("backupcurrentversion: %w", err)
	}
	if err := os.Rename(p.New, p.Current); err != nil {
		// switchinstallfailedbutcurrentversionalreadythroughby挪go了，mustas isputbackgo，elsethenbelowsecondarystartnocanexecutionfile。
		if rerr := os.Rename(p.Old, p.Current); rerr != nil {
			return fmt.Errorf("installenternewversionfailed(%v)，andrestorecurrentversionfailed: %w", err, rerr)
		}
		return fmt.Errorf("installenternewversion: %w", err)
	}
	_ = os.Remove(p.Sum)
	return nil
}

// rollback to swap backupofoldversionswitchbackcome。
func rollback(p Paths) error {
	if _, err := os.Stat(p.Old); err != nil {
		return fmt.Errorf("nocanrollbackofbackup %s: %w", p.Old, err)
	}
	// tostartnotcomeofnewversion挪to .failed keepdoarrangecheck，andnotisdirectdeletedrop。
	failed := p.Current + ".failed"
	_ = os.Remove(failed)
	if err := os.Rename(p.Current, failed); err != nil {
		return fmt.Errorf("movegofailedofversion: %w", err)
	}
	if err := os.Rename(p.Old, p.Current); err != nil {
		return fmt.Errorf("restoreoldversion: %w", err)
	}
	return nil
}

// Rollback is /api/update/rollback ofimplement：mainmoveexitbackaboveoneversion。
// onlydoswitchinstall，heavystartsamesampleexchangeto守护scriptthis（callwayrandomafterby ExitRestart exitoutput）。
func Rollback() error {
	p, err := ResolvePaths()
	if err != nil {
		return err
	}
	if _, err := os.Stat(p.Old); err != nil {
		return errors.New("nocanrollbackofaboveoneversion（" + p.Old + " not existin）")
	}
	cleanStaged(p)
	if err := smokeTest(p.Old); err != nil {
		return fmt.Errorf("aboveoneversionunable toexecution，rejectrollback: %w", err)
	}
	// exchangeswitchcurrentandbackup：rollbackofafterstillcanagain滚backcome。
	tmp := p.Current + ".swap"
	_ = os.Remove(tmp)
	if err := os.Rename(p.Current, tmp); err != nil {
		return fmt.Errorf("movegocurrentversion: %w", err)
	}
	if err := os.Rename(p.Old, p.Current); err != nil {
		_ = os.Rename(tmp, p.Current)
		return fmt.Errorf("installenteraboveoneversion: %w", err)
	}
	if err := os.Rename(tmp, p.Old); err != nil {
		log.Printf("[update] rollbackafterwholemanagebackupfailed（notaffectrun）：%v", err)
	}
	_ = os.Remove(p.Marker)
	return nil
}

// HasBackup reportiselseexistincanrollbackofaboveoneversion，supplyfrontenddecidesetneednotneedshowrollbackbutton。
func HasBackup() bool {
	p, err := ResolvePaths()
	if err != nil {
		return false
	}
	_, err = os.Stat(p.Old)
	return err == nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknownversion"
	}
	return s
}
