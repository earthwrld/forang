package server

// batch_campaign.go — batchvolumeassetpenetration（collectbecometotaskmodule）：
//   intaskpagecreatetask抽屉herecut「batchvolumemode」→ multiple URL → eachtargetcreatestandardtask
//
//   POST /api/batch/create          createbatchvolume（multipletarget→fingerprint→task，taskappearinstandardtaskcolumntable）
//   GET  /api/batch/{id}            战役details（taskenterdegree+discoverysummary）

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

// ensureBatchTables 幂etcbuildtable。
func (s *Server) ensureBatchTables() {
	_, _ = s.m.PG().Exec(`CREATE TABLE IF NOT EXISTS batch_campaigns (
		id BIGSERIAL PRIMARY KEY,
		name TEXT NOT NULL DEFAULT '',
		goal_template TEXT NOT NULL DEFAULT '',
		targets JSONB NOT NULL DEFAULT '[]',
		status TEXT NOT NULL DEFAULT 'pending',
		created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
}

// BatchTarget batchvolumetarget。
type BatchTarget struct {
	URL         string `json:"url"`
	Fingerprint string `json:"fingerprint,omitempty"`
	TaskID      *int64 `json:"task_id,omitempty"`
	Status      string `json:"status"`
}

// POST /api/batch/create — batchvolumecreatetask（eachtargetonecountstandardtask，appearintaskcolumntable）。
func (s *Server) batchCreate(w http.ResponseWriter, r *http.Request) {
	s.ensureBatchTables()
	var b struct {
		Name         string   `json:"name"`
		Targets      []string `json:"targets"`
		GoalTemplate string   `json:"goal_template"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if len(b.Targets) == 0 {
		writeErr(w, 400, "targets cannotisempty")
		return
	}
	if len(b.Targets) > 100 {
		writeErr(w, 400, "singlesecondarymostmultiple 100 counttarget")
		return
	}
	if b.Name == "" {
		b.Name = fmt.Sprintf("batchvolume %s（%d target）", time.Now().Format("01-02 15:04"), len(b.Targets))
	}
	if b.GoalTemplate == "" {
		b.GoalTemplate = `fortarget {URL} enterrowpenetration testing，尽cancanmultiplegrounddiscoveryhighdangervulnerability。
fingerprint：{FINGERPRINT}
excellentfirstcheckunauthorizedaccess/defaultcredential/alreadyknowvulnerability。discoveryofvulnerabilityuse report_finding submit。`
	}

	// andsendfingerprinting
	type fpResult struct {
		idx int
		fp  string
	}
	ch := make(chan fpResult, len(b.Targets))
	sem := make(chan struct{}, 10)
	targets := make([]BatchTarget, 0, len(b.Targets))
	for _, u := range b.Targets {
		u = strings.TrimSpace(u)
		if u != "" {
			targets = append(targets, BatchTarget{URL: u, Status: "pending"})
		}
	}
	for i, t := range targets {
		go func(i int, url string) {
			sem <- struct{}{}
			defer func() { <-sem }()
			fp, err := s.doFingerprint(r.Context(), url)
			tag := ""
			if err == nil && fp != nil {
				tag = fp.Fingerprint
				// fingerprintthreerouteenterlibrary（and /api/tools/fingerprint onecause）：
				// assets asset + dict(fingerprint) characterclassic + KB experience
				_, _ = s.m.PG().Exec(`INSERT INTO assets (type, value, source, metadata)
					VALUES ('service', $1, 'fingerprint', $2) ON CONFLICT DO NOTHING`, url, fp.Fingerprint)
				s.fingerprintToDict(fp)
			}
			ch <- fpResult{idx: i, fp: tag}
		}(i, t.URL)
	}
	for range targets {
		res := <-ch
		targets[res.idx].Fingerprint = res.fp
	}

	// createtask：mustgo Manager.CreateTaskWithOptions + launchTask（andtaskpagecreatecompletefullonecause），
	// direct SQL INSERT onlyfalllibrarynotenterinsideexistregistertable，enginewill notexecution（tokens=0、findings=0 ofrootbecause）。
	created := 0
	for i := range targets {
		goal := strings.ReplaceAll(b.GoalTemplate, "{URL}", targets[i].URL)
		goal = strings.ReplaceAll(goal, "{FINGERPRINT}", targets[i].Fingerprint)
		taskName := fmt.Sprintf("%s [%d/%d]", b.Name, i+1, len(targets))

		t, err := s.m.CreateTaskWithOptions(targets[i].URL, goal, db.TaskCreateOptions{
			Name: taskName,
		})
		if err != nil {
			log.Printf("[batch] taskcreatefailed %s: %v", targets[i].URL, err)
			continue
		}
		// seed + afterplatformtargetdividesolve + engine.Run，and server.go createTask each othersameofbuildafterprocess。
		// admitTask selfcarryandsend槽bitcontrol，exceedoutputandsendoftaskautomaticarrangequeue。
		s.launchTask(t, targets[i].URL+" "+goal, false)

		taskID, _ := strconv.ParseInt(t.ID, 10, 64)
		targets[i].TaskID = &taskID
		targets[i].Status = "created"
		created++
	}

	// exist战役
	targetsJSON, _ := json.Marshal(targets)
	var campaignID int64
	_ = s.m.PG().QueryRow(
		`INSERT INTO batch_campaigns (name, goal_template, targets, status)
		VALUES ($1, $2, $3, 'created') RETURNING id`,
		b.Name, b.GoalTemplate, string(targetsJSON)).Scan(&campaignID)

	s.c2AuditHashed("", "", "batch_create", fmt.Sprintf("campaign:%d targets:%d created:%d", campaignID, len(targets), created))

	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"campaign_id": campaignID, "name": b.Name, "targets": targets,
		"created": created,
		"message": fmt.Sprintf("✅ alreadycreate %d counttask（total %d counttarget）", created, len(targets)),
	}})
}

// GET /api/batch — 战役columntable（taskpage「by战役filter」datasource）。
// each战役carry task_ids andeachtaskstatuscountcount；limit 100 item（够filteruse）。
func (s *Server) batchList(w http.ResponseWriter, r *http.Request) {
	s.ensureBatchTables()
	rows, err := s.m.PG().Query(
		`SELECT id, name, targets, status, created_at FROM batch_campaigns ORDER BY id DESC LIMIT 100`)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	type campaign struct {
		ID        int64   `json:"id"`
		Name      string  `json:"name"`
		TaskIDs   []int64 `json:"task_ids"`
		Total     int     `json:"total"`
		Done      int     `json:"done"`
		Findings  int     `json:"findings"`
		CreatedAt string  `json:"created_at"`
	}
	out := []campaign{}
	for rows.Next() {
		var cp campaign
		var targetsJSON []byte
		var campStatus string
		var ts time.Time
		if err := rows.Scan(&cp.ID, &cp.Name, &targetsJSON, &campStatus, &ts); err != nil {
			continue
		}
		// targets JSONB hereof status fieldandcolumnheavyname，firstparseget task_ids
		var targets []BatchTarget
		_ = json.Unmarshal(targetsJSON, &targets)
		cp.TaskIDs = []int64{}
		ids := []int64{}
		done := 0
		for _, t := range targets {
			if t.TaskID != nil {
				cp.TaskIDs = append(cp.TaskIDs, *t.TaskID)
				ids = append(ids, *t.TaskID)
				if t.Status == "done" {
					done++
				}
			}
		}
		cp.Total = len(cp.TaskIDs)
		// real-timestatusby tasks tableis准（targets JSON hereof status iscreatewhensnapshot）
		if len(ids) > 0 {
			rows2, err := s.m.PG().Query(
				`SELECT t.id, COALESCE(t.status,''), COUNT(f.id)
				 FROM tasks t LEFT JOIN findings f ON f.task_id = t.id
				 WHERE t.id = ANY($1::bigint[]) GROUP BY t.id, t.status`, ids)
			if err == nil {
				done = 0
				for rows2.Next() {
					var id int64
					var st string
					var fc int
					if err := rows2.Scan(&id, &st, &fc); err == nil {
						if st == "done" {
							done++
						}
						for i := range targets {
							if targets[i].TaskID != nil && *targets[i].TaskID == id {
								cp.Findings += fc
							}
						}
					}
				}
				rows2.Close()
			}
		}
		cp.Done = done
		cp.CreatedAt = ts.Format("01-02 15:04")
		out = append(out, cp)
	}
	writeJSON(w, 200, map[string]any{"data": out})
}

// GET /api/batch/{id} — 战役details。
func (s *Server) batchDetail(w http.ResponseWriter, r *http.Request) {
	s.ensureBatchTables()
	id := parseID(r.PathValue("id"))
	if id <= 0 {
		writeErr(w, 400, "bad id")
		return
	}
	var name, status string
	var targetsJSON []byte
	var ts sql.NullTime
	if err := s.m.PG().QueryRow(
		`SELECT name, targets, status, created_at FROM batch_campaigns WHERE id=$1`, id).
		Scan(&name, &targetsJSON, &status, &ts); err != nil {
		writeErr(w, 404, "战役not existin")
		return
	}
	var targets []BatchTarget
	_ = json.Unmarshal(targetsJSON, &targets)

	// taskstatusanddiscovery
	totalFind, totalCrit, done := 0, 0, 0
	for i := range targets {
		if targets[i].TaskID == nil {
			continue
		}
		var taskStatus string
		var fc, cc int
		_ = s.m.PG().QueryRow(`SELECT status FROM tasks WHERE id=$1`, *targets[i].TaskID).Scan(&taskStatus)
		_ = s.m.PG().QueryRow(`SELECT COUNT(*), COALESCE(SUM(CASE WHEN severity='critical' THEN 1 ELSE 0 END),0)
			FROM findings WHERE task_id=$1`, *targets[i].TaskID).Scan(&fc, &cc)
		targets[i].Status = taskStatus
		totalFind += fc
		totalCrit += cc
		if taskStatus == "done" {
			done++
		}
	}

	createdAt := ""
	if ts.Valid {
		createdAt = ts.Time.Format("2006-01-02 15:04")
	}
	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"id": id, "name": name, "status": status, "targets": targets, "created_at": createdAt,
		"summary": map[string]any{"total": len(targets), "done": done, "findings": totalFind, "critical": totalCrit},
	}})
}
