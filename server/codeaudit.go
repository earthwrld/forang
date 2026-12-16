package server

// codeaudit.go — source codeaudit（portself CodeScan-Artex ofuploadandsolvecompresssafefullsetcount）：
//   POST /api/codeaudit/upload        uploadsource code zip（streamingfalldisk + safefullsolvecompressto staging）
//   GET  /api/codeaudit/uploads       notuseuseofuploadcolumntable（refreshnotlose）
//   DELETE /api/codeaudit/uploads/{id} give upupload
//   POST /api/codeaudit/task          消费upload → createaudittask（audit_mode + source codedirectory迁move）
//
// bigpackage考虑：multipart streamingreceive（MaxBytesReader limit 2GiB），边receive边writenotenterinsideexist；
// solvecompress防 zip bomb（totalcount 6GiB/30 ten thousandfilelimit）+ 防path穿越 + skippassed符numberchainconnect/devicefile。
// uploadfirstfall data/code_uploads/<id>/{orig.zip,source/}，buildtaskwhenoverall搬enter
// data/tasks/<taskID>/source——not消费ofuploadnot污染anytask，heavystartafterstillcanuse。

import (
	"archive/zip"

	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/Autumn-27/artex/db"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	caMaxUploadBytes  = 2 << 30 // 2 GiB：upload zip limit（big仓librarysource codepackage）
	caMaxExtractBytes = 6 << 30 // 6 GiB：solvecompressaftertotalvolumelimit（zip bomb fallback）
	caMaxExtractFiles = 300000  // solvecompressfileitemcountlimit
	caUploadDir       = "code_uploads"
)

// ensureCodeAuditTables 幂etcbuildtable（uploads account + tasks auditmarkcolumn）。
func (s *Server) ensureCodeAuditTables() {
	_, _ = s.m.PG().Exec(`CREATE TABLE IF NOT EXISTS code_uploads (
		id TEXT PRIMARY KEY,
		filename TEXT NOT NULL,
		zip_path TEXT NOT NULL,
		source_path TEXT NOT NULL,
		file_count BIGINT NOT NULL DEFAULT 0,
		total_bytes BIGINT NOT NULL DEFAULT 0,
		consumed_by BIGINT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
	_, _ = s.m.PG().Exec(`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS audit_mode BOOLEAN NOT NULL DEFAULT false`)
	_, _ = s.m.PG().Exec(`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS source_path TEXT NOT NULL DEFAULT ''`)
}

func newUploadID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return time.Now().Format("20060102150405") + hex.EncodeToString(b)
}

// caSanitizeName clear洗uploadfilename（onlykeepsafefullcharacter，防pathinjection）。
func caSanitizeName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '.' || r == '-' || r == '_' || r == '(' || r == ')' {
			return r
		}
		return '_'
	}, name)
	if len(name) > 120 {
		name = name[len(name)-120:]
	}
	return name
}

// caSafeZipPath check zip entryname：rejectabsolutelyforpath/../ 穿越，returncleanafterofeach otherforpath。
func caSafeZipPath(name string) (string, bool) {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimPrefix(name, "/")
	if name == "" || strings.Contains(name, "..") {
		return "", false
	}
	cleaned := filepath.ToSlash(filepath.Clean(name))
	if strings.HasPrefix(cleaned, "../") || cleaned == ".." || strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	return cleaned, true
}

// caExtractZip safefullsolvecompress：防穿越/符numberchainconnect/exceedlimit，return (filecount, totalbyte, toplayerentry)。
func caExtractZip(src, dest string) (files, total int64, entries []string, err error) {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("notismergewayof zip file（%v）", err)
	}
	defer zr.Close()
	if len(zr.File) > caMaxExtractFiles {
		return 0, 0, nil, fmt.Errorf("compresspackageinsidefilecountexceedpassed %d", caMaxExtractFiles)
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return 0, 0, nil, err
	}
	top := map[string]bool{}
	for _, f := range zr.File {
		rel, ok := caSafeZipPath(f.Name)
		if !ok || rel == "" {
			continue
		}
		if i := strings.IndexByte(rel, '/'); i > 0 {
			top[rel[:i]] = true
		} else {
			top[rel] = true
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(filepath.Join(dest, filepath.FromSlash(rel)), 0o755)
			continue
		}
		// 符numberchainconnect/device/pipeonelawskippassed：source codeauditusenotto，solveoutputcomeonlyhave风险。
		if f.Mode()&os.ModeSymlink != 0 || f.Mode()&os.ModeDevice != 0 || f.Mode()&os.ModeNamedPipe != 0 {
			continue
		}
		if total+int64(f.UncompressedSize64) > caMaxExtractBytes {
			return 0, 0, nil, fmt.Errorf("solvecompressaftertotalsizeexceedpassedlimit（%d GiB）", caMaxExtractBytes>>30)
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return 0, 0, nil, err
		}
		rc, oerr := f.Open()
		if oerr != nil {
			continue
		}
		out, oerr := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if oerr != nil {
			_ = rc.Close()
			continue
		}
		n, cperr := io.Copy(out, io.LimitReader(rc, caMaxExtractBytes))
		_ = rc.Close()
		_ = out.Close()
		if cperr == nil {
			files++
			total += n
		}
	}
	for k := range top {
		if len(entries) < 20 {
			entries = append(entries, k)
		}
	}
	return files, total, entries, nil
}

// caUploadDTO uploadviewimage（notleakserviceendabsolutelyforpath）。
type caUploadDTO struct {
	ID         string   `json:"id"`
	Filename   string   `json:"filename"`
	FileCount  int64    `json:"file_count"`
	TotalBytes int64    `json:"total_bytes"`
	Entries    []string `json:"entries,omitempty"`
	CreatedAt  string   `json:"created_at"`
	TaskID     *int64   `json:"task_id,omitempty"`     // already消费whenpoint toaudittask
	TaskStatus string   `json:"task_status,omitempty"` // thistaskcurrentstatus（done/running/…）
}

// POST /api/codeaudit/upload — multipart field file，.zip source codepackage，streamingreceive。
func (s *Server) caUpload(w http.ResponseWriter, r *http.Request) {
	s.ensureCodeAuditTables()
	r.Body = http.MaxBytesReader(w, r.Body, caMaxUploadBytes+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		writeErr(w, 400, "requestnotismergewayoffileupload")
		return
	}
	id := newUploadID()
	dir := filepath.Join(s.m.dir, caUploadDir, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, 500, "createuploaddirectoryfailed: "+err.Error())
		return
	}
	cleanup := func() { _ = os.RemoveAll(dir) }

	var savedName string
	for {
		part, perr := mr.NextPart()
		if errors.Is(perr, io.EOF) {
			break
		}
		if perr != nil {
			cleanup()
			writeErr(w, 400, "readuploadcontentfailed（filepassedbigornetworkinbreak）: "+perr.Error())
			return
		}
		if part.FormName() != "file" || part.FileName() == "" {
			_ = part.Close()
			continue
		}
		savedName = caSanitizeName(part.FileName())
		if !strings.HasSuffix(strings.ToLower(savedName), ".zip") {
			_ = part.Close()
			cleanup()
			writeErr(w, 400, "onlysupport .zip source codecompresspackage")
			return
		}
		zipPath := filepath.Join(dir, savedName)
		f, ferr := os.Create(zipPath)
		if ferr != nil {
			_ = part.Close()
			cleanup()
			writeErr(w, 500, "saveuploadfilefailed: "+ferr.Error())
			return
		}
		_, cerr := io.Copy(f, part) // streamingfalldisk，bigpackagenotoccupyinsideexist
		_ = f.Close()
		_ = part.Close()
		if cerr != nil {
			cleanup()
			writeErr(w, 400, "saveuploadfilefailed（cancanexceedpassedsizelimit）: "+cerr.Error())
			return
		}
		break
	}
	if savedName == "" {
		cleanup()
		writeErr(w, 400, "notreceivetofile（tablesinglefieldnameshouldis file）")
		return
	}

	sourceDir := filepath.Join(dir, "source")
	files, total, entries, xerr := caExtractZip(filepath.Join(dir, savedName), sourceDir)
	if xerr != nil {
		cleanup()
		writeErr(w, 400, "solvecompressfailed: "+xerr.Error())
		return
	}
	if files == 0 {
		cleanup()
		writeErr(w, 400, "compresspackageinsidenocansolvecompressoffile")
		return
	}
	_, _ = s.m.PG().Exec(
		`INSERT INTO code_uploads (id, filename, zip_path, source_path, file_count, total_bytes)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		id, savedName, filepath.Join(dir, savedName), sourceDir, files, total)
	log.Printf("[codeaudit] upload %s ← %s（%d file / %.1f MB）", id, savedName, files, float64(total)/(1<<20))
	writeJSON(w, 201, caUploadDTO{ID: id, Filename: savedName, FileCount: files, TotalBytes: total,
		Entries: entries, CreatedAt: time.Now().Format("01-02 15:04")})
}

// GET /api/codeaudit/uploads — mostnear 50 countnot消费upload。
func (s *Server) caUploadsList(w http.ResponseWriter, r *http.Request) {
	s.ensureCodeAuditTables()
	rows, err := s.m.PG().Query(
		`SELECT u.id, u.filename, u.file_count, u.total_bytes, to_char(u.created_at,'MM-DD HH24:MI'),
		        u.consumed_by, COALESCE(t.status,'')
		 FROM code_uploads u LEFT JOIN tasks t ON t.id = u.consumed_by
		 ORDER BY u.created_at DESC LIMIT 50`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	out := []caUploadDTO{}
	for rows.Next() {
		var d caUploadDTO
		var consumed sql.NullInt64
		var taskStatus string
		if err := rows.Scan(&d.ID, &d.Filename, &d.FileCount, &d.TotalBytes, &d.CreatedAt, &consumed, &taskStatus); err == nil {
			if consumed.Valid {
				d.TaskID = &consumed.Int64
				d.TaskStatus = taskStatus
			}
			out = append(out, d)
		}
	}
	writeJSON(w, 200, map[string]any{"data": out})
}

// DELETE /api/codeaudit/uploads/{id} — give upnot消费ofupload。
func (s *Server) caUploadDelete(w http.ResponseWriter, r *http.Request) {
	s.ensureCodeAuditTables()
	id := strings.TrimSpace(r.PathValue("id"))
	var consumed sql.NullInt64
	err := s.m.PG().QueryRow(`SELECT consumed_by FROM code_uploads WHERE id=$1`, id).Scan(&consumed)
	if err == sql.ErrNoRows {
		writeErr(w, 404, "uploadnot existin")
		return
	}
	if consumed.Valid {
		writeErr(w, 400, "thisuploadalreadybytaskuseuse")
		return
	}
	_, _ = s.m.PG().Exec(`DELETE FROM code_uploads WHERE id=$1`, id)
	_ = os.RemoveAll(filepath.Join(s.m.dir, caUploadDir, id))
	writeJSON(w, 200, map[string]any{"deleted": id})
}

// caAuditGoal audittaskoftargettemplate（聚焦optional）。
const caAuditGoal = `foralreadysolvecompressin tasks/%s/source ofsource codedostaticcodeaudit（onlyread，notoutputnetnotexecution）。
bysequencepushenter：
1) 摸structure：LS/Glob lookcleardirectoryandconstructbuildfile（pom.xml/package.json/requirements.txt/go.mod etc），confirmlanguageandframework；
2) enterportclearpoint：findallforoutsideenterport（Controller/Router/API），use insert_assets registeris endpoint asset（url/method/params/permission，permission by鉴权注solve>interceptdevice>routebydividegroupdetermine）；
3) highdangerfaceaudit：excellentfirstcheck SQL injection、commandexecution、unauthorizedaccess（permission=insidedepartmentinterface/publicopenbut涉敏）、path穿越、SSRF、reversesequencecolumntransform、hardencodingcredential；
4) dataflowconfirm：each疑似defectgothreestep（enterportparametercancontrol→checkconfirmreallacklose→toreach Sink），to file:rownumber+codefragment，report_finding submit；
5) adversarialselfinspect：eachvulnerabilityswitchoneitemevidencechainrepeatcoreonesecondaryagainsubmit；exist疑ofrecord fact notreportvulnerability；
6) wrap up：record_fact summaryauditscopeandconclusion。%s`

// POST /api/codeaudit/task — {upload_id, focus?} 消费uploadandcreateaudittask。
func (s *Server) caCreateTask(w http.ResponseWriter, r *http.Request) {
	s.ensureCodeAuditTables()
	var b struct {
		UploadID string `json:"upload_id"`
		Focus    string `json:"focus"`
	}
	if err := decodeJSONBody(r, &b); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	var filename, sourcePath string
	var consumed sql.NullInt64
	err := s.m.PG().QueryRow(
		`SELECT filename, source_path, consumed_by FROM code_uploads WHERE id=$1`, b.UploadID).
		Scan(&filename, &sourcePath, &consumed)
	if err == sql.ErrNoRows {
		writeErr(w, 404, "uploadnot existinoralreadyexpired，pleaseheavynewupload")
		return
	}
	if consumed.Valid {
		writeErr(w, 400, fmt.Sprintf("thisuploadalreadybytask #%d useuse", consumed.Int64))
		return
	}
	fi, serr := os.Stat(sourcePath)
	if serr != nil || !fi.IsDir() {
		writeErr(w, 400, "uploadofsource codedirectoryalreadyloselose，pleaseheavynewupload")
		return
	}

	focus := strings.TrimSpace(b.Focus)
	focusBlock := ""
	if focus != "" {
		focusBlock = "\nheavypointclose注：" + focus
	}
	goal := fmt.Sprintf(caAuditGoal, "%s", focusBlock) // occupybitincreateafterrepairtask id
	taskName := "source codeaudit：" + filename
	if focus != "" {
		taskName += "（" + truncateStr(focus, 20) + "）"
	}

	t, terr := s.m.CreateTaskWithOptions(filename, goal, db.TaskCreateOptions{Name: taskName})
	if terr != nil {
		writeErr(w, 500, "createtaskfailed: "+terr.Error())
		return
	}
	// repairfull goal hereoftask id occupybit（source pathdependencytask id）。
	goal = fmt.Sprintf(caAuditGoal, t.ID, focusBlock)
	_, _ = s.m.PG().Exec(`UPDATE tasks SET goal=$2 WHERE id=$1`, mustInt64(t.ID), goal)
	// source codedirectory迁move：staging → data/tasks/<id>/source。
	dest := filepath.Join(s.m.dir, "tasks", t.ID, "source")
	_ = os.MkdirAll(filepath.Dir(dest), 0o755)
	if rerr := os.Rename(sourcePath, dest); rerr != nil {
		// crossdiskexittransformiscopy
		if cerr := caCopyDir(sourcePath, dest); cerr != nil {
			writeErr(w, 500, "source code迁movefailed: "+cerr.Error())
			return
		}
		_ = os.RemoveAll(sourcePath)
	}
	rel := "tasks/" + t.ID + "/source"
	if _, err := s.m.PG().Exec(
		`UPDATE tasks SET audit_mode=true, source_path=$2 WHERE id=$1`, mustInt64(t.ID), rel); err != nil {
		writeErr(w, 500, "markaudittaskfailed: "+err.Error())
		return
	}
	// 消费mark（originalsub抢occupy：防twocountrequestsamewhenusesameoneupload）。
	res, _ := s.m.PG().Exec(
		`UPDATE code_uploads SET consumed_by=$2 WHERE id=$1 AND consumed_by IS NULL`, b.UploadID, mustInt64(t.ID))
	if n, _ := res.RowsAffected(); n == 0 {
		writeErr(w, 409, "thisuploadalreadybyothertaskuseuse")
		return
	}
	log.Printf("[codeaudit] upload %s → audittask #%s（source code %s）", b.UploadID, t.ID, rel)
	s.launchTask(t, goal, false)
	writeJSON(w, 201, map[string]any{"task_id": t.ID, "name": taskName, "source": rel})
}

// mustInt64 task id convert int64（createpathhereinevitablemergeway）。
func mustInt64(s string) int64 {
	var n int64
	fmt.Sscan(s, &n)
	return n
}

// caCopyDir 递returncopydirectory（Rename crossdiskfallback）。
func caCopyDir(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(src, p)
		if rerr != nil {
			return rerr
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		in, ierr := os.Open(p)
		if ierr != nil {
			return ierr
		}
		defer in.Close()
		out, oerr := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if oerr != nil {
			return oerr
		}
		defer out.Close()
		_, oerr = io.Copy(out, in)
		return oerr
	})
}
