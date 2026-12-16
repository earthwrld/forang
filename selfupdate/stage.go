package selfupdate

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"runtime"
	"strings"
	"time"
)

// sumsAsset is release.yml generateofcheckandclearsingle，coverage Release hereall zip。
const sumsAsset = "SHA256SUMS"

// maxBinarySize limitsolvecompressoutputcomeoftwoentermakebody积，防止畸shape zip to磁diskwritefull。
const maxBinarySize = 512 << 20 // 512 MiB

// Phase isupgradelevelpassedjourneyinofranksegment，directusedo SSE eventhereof phase field。
type Phase string

const (
	PhaseIdle     Phase = "idle"
	PhaseDownload Phase = "downloading"
	PhaseVerify   Phase = "verifying"
	PhaseExtract  Phase = "extracting"
	PhaseStaged   Phase = "staged"
	PhaseFailed   Phase = "failed"
)

// Progress bycallwaymentionsupply，usecometoenterdegreepushtofrontend。pct onlyindownloadranksegmenthavemeaningmeaning（0-100），
// thatremainingranksegmentpass -1。
type Progress func(ph Phase, pct int, msg string)

// Stage downloadpointset Release ofcurrentplatformsendclothpackage，checkaftertonewtwoentermaketemporaryexistis artex.new。
//
// goofiscomplete zip andnotisnakedtwoentermake，managebyhavetwocount：appearhave Release of SHA256SUMS thiscomethen
// onlycoverage zip，go zip notneedneedchange CI，alsocancompatiblealreadythroughsendclothoutputgoofhistoryversion；zip herestillcarry着
// skills/，isfuturesyncbuilt-in skill keep了portsub。generationpriceonlyismultipledownload skills thathow manyhundred KB。
//
// functioncountreturni.e.generationtabletemporaryexistcomplete，callwayrandomafterexcellent雅closeandby ExitRestart exitoutput。
func Stage(ctx context.Context, c *http.Client, rel *Release, currentVersion string, prog Progress) error {
	if prog == nil {
		prog = func(Phase, int, string) {}
	}
	p, err := ResolvePaths()
	if err != nil {
		return err
	}
	if err := checkWritable(p.Dir); err != nil {
		return err
	}

	// newlifename forang-* excellentfirst，lacklosewhenfallbackhistorylifename artex-*（≤v0.5.21，rollbackscenario）。
	name := AssetName(rel.TagName, runtime.GOOS, runtime.GOARCH)
	asset, ok := rel.FindAsset(name)
	if !ok {
		if legacy := LegacyAssetName(rel.TagName, runtime.GOOS, runtime.GOARCH); legacy != name {
			if a2, ok2 := rel.FindAsset(legacy); ok2 {
				name, asset, ok = legacy, a2, true
			}
		}
	}
	if !ok {
		return fmt.Errorf("thisversionnomentionsupply %s/%s ofsendclothpackage（lack %s）", runtime.GOOS, runtime.GOARCH, name)
	}

	prog(PhaseDownload, 0, "getcheckandclearsingle…")
	sums, err := fetchSums(ctx, c, rel)
	if err != nil {
		return err
	}
	want, ok := sums[name]
	if !ok {
		return fmt.Errorf("%s notreceiverecord %s，rejectsafeinstallnotthroughcheckoftwoentermake", sumsAsset, name)
	}

	// temporaryfileallfallintargetdirectoryhere，保proofmostafterof rename issameonefilesysteminsideoforiginalsuboperation
	// （crossdevice rename sessionfailed，and /tmp usuallyusuallyisstandalonemountpoint）。
	zipPath := p.New + ".zip.part"
	binPath := p.New + ".part"
	defer func() {
		_ = os.Remove(zipPath)
		_ = os.Remove(binPath)
	}()

	prog(PhaseDownload, 0, fmt.Sprintf("download %s（%s）…", name, humanSize(asset.Size)))
	got, err := download(ctx, c, asset, zipPath, prog)
	if err != nil {
		return err
	}

	prog(PhaseVerify, -1, "check SHA256…")
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("SHA256 notmatch：expect %s，practical %s（download损坏orby篡change）", short(want), short(got))
	}

	prog(PhaseExtract, -1, "solvecompressand冒烟test…")
	if err := extractBinary(zipPath, binPath); err != nil {
		return err
	}
	if err := smokeTest(binPath); err != nil {
		return fmt.Errorf("newversionunable toincurrentsystemaboverun: %w", err)
	}

	// temporaryexistitemselfselfof sha256 singlealoneexistoneportion：belowsecondarystartswitchinstallfrontstillneedagaincheckonesecondary，
	// 防止temporaryexistaftertoheavystartfrontthissegmentwhentimeherefilebychangemoveorwrite坏。
	binSum, err := fileSHA256(binPath)
	if err != nil {
		return fmt.Errorf("calculatenewtwoentermakecheckand: %w", err)
	}
	if err := os.WriteFile(p.Sum, []byte(binSum), 0o644); err != nil {
		return fmt.Errorf("writeentercheckand: %w", err)
	}
	if err := os.Rename(binPath, p.New); err != nil {
		_ = os.Remove(p.Sum)
		return fmt.Errorf("temporaryexistnewversion: %w", err)
	}

	if err := writeMarker(p.Marker, marker{
		From:     currentVersion,
		To:       strings.TrimPrefix(rel.TagName, "v"),
		StagedAt: time.Now().Unix(),
	}); err != nil {
		// markonlyaffectautomaticrollbackcapability，temporaryexistitemthisbodyalreadythenbit，notthereforeinbreakupgradelevel。
		prog(PhaseStaged, -1, "warning：writeenterupgradelevelmarkfailed，thissecondaryupgradelevelwillnoautomaticrollbackprotect")
	}

	prog(PhaseStaged, 100, "newversionalreadythen绪，correctinheavystart…")
	return nil
}

// fetchSums downloadandparse SHA256SUMS，return filename → tensixentermakesummary。
func fetchSums(ctx context.Context, c *http.Client, rel *Release) (map[string]string, error) {
	asset, ok := rel.FindAsset(sumsAsset)
	if !ok {
		return nil, fmt.Errorf("this Release no %s，unable tocheckcompleteability，rejectupgradelevel", sumsAsset)
	}
	body, err := get(ctx, c, asset.URL)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", sumsAsset, err)
	}
	defer body.Close()

	raw, err := io.ReadAll(io.LimitReader(body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", sumsAsset, err)
	}
	out := parseSums(string(raw))
	if len(out) == 0 {
		return nil, fmt.Errorf("%s contentisemptyorformatunable toidentify", sumsAsset)
	}
	return out, nil
}

// parseSums parse sha256sum 风frameofclearsingle，return filename → tensixentermakesummary。
//
// firstcountfieldmustis 64 bittensixentermakejustreceiverecord。onlyby"恰好twocountfield"judgmentisnot够of——
// arbitraryonerowtwocountsinglewordofinstructiontextcharacterallsessionbywhenbecomemergewayentry，to垃圾value塞entersummarytable，
// truecorrectofassetreverseandcancanmatchtoerrorofsummary。
func parseSums(raw string) map[string]string {
	out := map[string]string{}
	for line := range strings.Lines(raw) {
		// formatis "<sha256>  <filename>"（sha256sum usedoubleemptyframe；shasum oftwoentermake
		// modesessiontofilenameadd * frontsuffix）。
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) != 2 || !isHexSHA256(fields[0]) {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == "" {
			continue
		}
		out[name] = strings.ToLower(fields[0])
	}
	return out
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f', c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// download toassetwriteenter dst，samewhencalculate SHA256 andby Content-Length 汇reportenterdegree。
func download(ctx context.Context, c *http.Client, a Asset, dst string, prog Progress) (string, error) {
	body, err := get(ctx, c, a.URL)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", a.Name, err)
	}
	defer body.Close()

	f, err := os.Create(dst)
	if err != nil {
		return "", fmt.Errorf("createtemporaryfile: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	pw := &progressWriter{total: a.Size, prog: prog, name: a.Name, last: time.Now()}
	if _, err := io.Copy(io.MultiWriter(f, h, pw), body); err != nil {
		return "", fmt.Errorf("downloadingbreak: %w", err)
	}
	if err := f.Sync(); err != nil {
		return "", fmt.Errorf("falldiskfailed: %w", err)
	}
	if a.Size > 0 && pw.written != a.Size {
		return "", fmt.Errorf("downloadnotcomplete：expect %d byte，practical %d byte", a.Size, pw.written)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// get initiateonecountreceivewhitenamesingleconstraintof GET，returnresponsebody。
func get(ctx context.Context, c *http.Client, rawURL string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if err := checkURL(req.URL); err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "forang-selfupdate")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp.Body, nil
}

// extractBinary fromsendclothpackageheregetoutputcanexecutionfile。
//
// packageinsidestructureis forang-<version>-<os>-<arch>/forang（v0.5.22 start；≤v0.5.21 historypackageinsidename
// is artex-*）。by**basename**matchandnotisspellcompletepath：versionnumberinpackagenamehereappearpassedonesecondary，spellwrong
// onecountcharacterthenwholecountupgradelevelfailed，bybasenamefindmore耐change。tworoundfind：first forang after artex——frontone
// coveragenewpackage，afteronefallbackrollbackoldversionofhistorypackage。
func extractBinary(zipPath, dst string) error {
	want := "forang"
	legacyWant := "artex"
	if runtime.GOOS == "windows" {
		want, legacyWant = "forang.exe", "artex.exe"
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("opensendclothpackage: %w", err)
	}
	defer zr.Close()

	var matched *zip.File
	for _, entry := range zr.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		base := path.Base(entry.Name)
		if strings.EqualFold(base, want) {
			matched = entry // newlifenamehiti.e.isfinalselect
			break
		}
		if matched == nil && strings.EqualFold(base, legacyWant) {
			matched = entry // oldlifenametemporaryexist，nonewlifenamewhenfallback
		}
	}
	if matched == nil {
		return fmt.Errorf("sendclothpackageherenofindto %s（orhistorylifename %s）", want, legacyWant)
	}
	entry := matched
	rc, err := entry.Open()
	if err != nil {
		return fmt.Errorf("read %s: %w", entry.Name, err)
	}
	defer rc.Close()

	f, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return fmt.Errorf("writeoutputnewtwoentermake: %w", err)
	}
	defer f.Close()

	n, err := io.Copy(f, io.LimitReader(rc, maxBinarySize+1))
	if err != nil {
		return fmt.Errorf("solvecompress %s: %w", entry.Name, err)
	}
	if n > maxBinarySize {
		return fmt.Errorf("sendclothpackageinsideofcanexecutionfileexceedpassed %s，rejectsolvecompress", humanSize(maxBinarySize))
	}
	if n == 0 {
		return fmt.Errorf("sendclothpackageinsideof %s isemptyfile", path.Base(entry.Name))
	}
	return f.Sync()
}

// checkWritable mentionfrontconfirmdirectorycanwrite。nothisonestep，non root run、ortwoentermakebyputinsystem
// directorywhen，sessionindownloadcompletehow manyten MB ofafterjustinswitchinstallthatone刻failed。
func checkWritable(dir string) error {
	probe, err := os.CreateTemp(dir, ".forang-update-probe-*")
	if err != nil {
		return fmt.Errorf("journeysequencedirectory %s notcanwrite，unable toautomaticupdate（pleasecheckpermissionorchangeusemanualupgradelevel）: %w", dir, err)
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return nil
}

// progressWriter systemcountalreadywritebyteandlimit频汇report，avoideach 32KiB dividechunkallpushoneitem SSE。
type progressWriter struct {
	total   int64
	written int64
	name    string
	prog    Progress
	last    time.Time
}

func (w *progressWriter) Write(b []byte) (int, error) {
	w.written += int64(len(b))
	if time.Since(w.last) < 300*time.Millisecond {
		return len(b), nil
	}
	w.last = time.Now()
	pct := -1
	if w.total > 0 {
		pct = int(w.written * 100 / w.total)
	}
	w.prog(PhaseDownload, pct, fmt.Sprintf("downloading %s / %s", humanSize(w.written), humanSize(w.total)))
	return len(b), nil
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}

func short(sum string) string {
	if len(sum) > 12 {
		return sum[:12] + "…"
	}
	return sum
}
