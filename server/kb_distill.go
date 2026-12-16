package server

// kb_distill.go — knowledge蒸馏（portself AI-PENTEST app/knowledge/distill.py）：
// taskfinal state（done/failed/timeout）aftercollect data → LLM 蒸馏becomefour章 markdown summary →
// kb_summaries table（UPSERT）+ cutchunkenter kb_chunks searchsearchintroduce。
// LLM failed/timeout/emptyreturn → templatelowerlevel（status='failed'），保proofeachtaskmusthavesummary。
// trigger：afterplatformroundinquire（forcomplete reviewer.go of Pick mode，no need侵entertaskfinal statepath）+ manualheavybuild。

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"log"
	"math"
	"net/url"
	"runtime/debug"
	"sort"
	"strings"
	"time"
)

const kbDistillInterval = 30 * time.Second

// kbSystemPrompt 蒸馏promptword（forcomplete aipentest DISTILL_SYS_PROMPT offour章structure）。
const kbSystemPrompt = `youispenetration testingknowledgemanage专家。toonesecondarypenetration testingtaskoforiginalrecord蒸馏becomeoneportionstructuretransform markdown knowledgesummary，supplyteamcrosstask沉淀repeatuse。

hardabilityrequire：
1. onlybaseattosetdata，strictprohibiteditbuildvulnerability/data；某classdatalacklosewhensuch asrealwrite「thissecondaryno」。
2. vulnerabilityentrymustkeepcanrepeatappearneed素：target、payload/POC、CVE editnumber（ifhave）。
3. experience教训needcanexecution（"belowsecondary遇to X shouldfirstdo Y"），notneedemptywordsetword。
4. directoutput markdown body（notneedusecode围barpackage裹fulltext），oneleveltitleuse「# {title}」，ofaftersolidsetfour章：
## execution概况
## vulnerabilityandcanrepeatusehandway
## experience教训
## belowsecondarysuggestion`

// startKBDistillLoop roundinquirefinal statetask → 蒸馏。幂etc（processinsideoneportion）。
func (s *Server) startKBDistillLoop() {
	go func() {
		t := time.NewTicker(kbDistillInterval)
		defer t.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-t.C:
				if s.m == nil || s.m.pg == nil {
					continue
				}
				ids, err := s.pickKBPendingTasks(3)
				if err != nil {
					continue
				}
				for _, id := range ids {
					s.distillTask(id, "auto")
				}
			}
		}
	}()
}

// pickKBPendingTasks final stateandno done summary（orarrangequeuein）oftask，old→new。
func (s *Server) pickKBPendingTasks(limit int) ([]int64, error) {
	rows, err := s.m.PG().Query(`
SELECT t.id FROM tasks t
WHERE t.status IN ('done','failed','timeout')
  AND NOT EXISTS (
    SELECT 1 FROM kb_summaries k WHERE k.task_id = t.id AND k.status IN ('done','running')
  )
ORDER BY t.id ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			out = append(out, id)
		}
	}
	return out, nil
}

type kbTaskInfo struct {
	ID     int64
	Name   string
	Goal   string
	Descr  string
	Status string
}

// kbFinding 蒸馏datasourcehereofoneitemvulnerability。Target field承载originalrequestpackage（packet column）。
type kbFinding struct {
	Vulnclass, Summary, Severity, Target, Evidence string
	Cvss                                           float64
}

// distillTask collecttaskknowledgedata → LLM 蒸馏 → UPSERT kb_summaries + cutchunksearchintroduce。
func (s *Server) distillTask(taskID int64, source string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[kb] task %d panic: %v\n%s", taskID, r, debug.Stack())
			s.setKBSummaryFailed(taskID, fmt.Sprint(r))
		}
	}()
	db := s.m.PG()

	// occupybit防andsendheavyenter（sameonetasksamewhenonly蒸馏onesecondary）
	res, err := db.Exec(`INSERT INTO kb_summaries (task_id, status, source) VALUES ($1,'running',$2)
		ON CONFLICT (task_id) DO UPDATE SET status='running', source=$2, updated_at=now()
		WHERE kb_summaries.status NOT IN ('running')`, taskID, source)
	if err != nil {
		log.Printf("[kb] task %d occupybitfailed: %v", taskID, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return // alreadyinrun
	}

	var t kbTaskInfo
	var goal, descr sql.NullString
	err = db.QueryRow(`SELECT id, COALESCE(name,''), goal, description, status FROM tasks WHERE id=$1`, taskID).
		Scan(&t.ID, &t.Name, &goal, &descr, &t.Status)
	if err != nil {
		s.setKBSummaryFailed(taskID, "tasknot existin: "+err.Error())
		return
	}
	t.Goal, t.Descr = goal.String, descr.String

	// findings（by task_id，severity arrangesequence）。targetcolumnnot existin——targetabovebelowtextby task.Descr mentionsupply。
	finds := []kbFinding{}
	frows, err := db.Query(`SELECT COALESCE(vulnclass,''), COALESCE(CASE WHEN name <> '' THEN name ELSE summary END,''),
		COALESCE(severity,''), COALESCE(packet,''), COALESCE(evidence,''), COALESCE(cvss,0)
		FROM findings WHERE task_id=$1
		ORDER BY CASE severity WHEN 'critical' THEN 0 WHEN 'high' THEN 1 WHEN 'medium' THEN 2
		WHEN 'low' THEN 3 ELSE 4 END, created_at DESC LIMIT 60`, taskID)
	if err == nil {
		for frows.Next() {
			var f kbFinding
			if frows.Scan(&f.Vulnclass, &f.Summary, &f.Severity, &f.Target, &f.Evidence, &f.Cvss) == nil {
				finds = append(finds, f)
			}
		}
		frows.Close()
	}

	// facts（explorationimage kind='fact' node payload.summary+detail = testmemory）
	facts := []string{}
	factRows, err := db.Query(`
SELECT COALESCE(en.payload->>'summary','') || CASE WHEN COALESCE(en.payload->>'detail','') <> ''
	THEN ' — ' || en.payload->>'detail' ELSE '' END
FROM exploration_nodes en
JOIN tasks t ON t.exploration_id = en.exploration_id
WHERE t.id = $1 AND en.kind='fact' ORDER BY en.id DESC LIMIT 50`, taskID)
	if err == nil {
		for factRows.Next() {
			var body sql.NullString
			if factRows.Scan(&body) == nil && strings.TrimSpace(body.String) != "" {
				facts = append(facts, truncateStr(body.String, 300))
			}
		}
		factRows.Close()
	}

	// worker intentclearsingle（taskdo了what）：intent payload of summary/goal textthis
	intents := []string{}
	irows, err := db.Query(`
SELECT COALESCE(en.payload->>'summary', COALESCE(en.payload->>'goal', en.payload->>'text', ''))
FROM exploration_nodes en
JOIN tasks t ON t.exploration_id = en.exploration_id
WHERE t.id = $1 AND en.kind='intent' ORDER BY en.id LIMIT 30`, taskID)
	if err == nil {
		for irows.Next() {
			var body sql.NullString
			if irows.Scan(&body) == nil && strings.TrimSpace(body.String) != "" {
				intents = append(intents, truncateStr(body.String, 160))
			}
		}
		irows.Close()
	}

	// ---- constructbuilddatastring ----
	var parts []string
	parts = append(parts, "## task元information",
		"- task_id: "+fmt.Sprintf("%d", taskID),
		"- taskname: "+t.Name,
		"- targetdescription: "+truncateStr(t.Descr, 300),
		"- tasktarget: "+truncateStr(t.Goal, 500),
		"- final state: "+t.Status)
	if len(intents) > 0 {
		parts = append(parts, fmt.Sprintf("\n## executionintent（%d item）", len(intents)))
		for _, i := range intents {
			parts = append(parts, "- "+i)
		}
	}
	if len(finds) > 0 {
		parts = append(parts, fmt.Sprintf("\n## Findings（%d item，strictheavydegreelowersequence）", len(finds)))
		for _, f := range finds {
			parts = append(parts, fmt.Sprintf("- [%s/%s] %s\n  target: %s  CVSS: %.1f\n  description: %s\n  PoC: %s",
				f.Severity, f.Vulnclass, f.Summary, f.Target, f.Cvss,
				truncateStr(f.Summary, 200), truncateStr(f.Evidence, 200)))
		}
	} else {
		parts = append(parts, "\n## Findings\n（thissecondaryno finding enterlibrary）")
	}
	if len(facts) > 0 {
		parts = append(parts, fmt.Sprintf("\n## testmemory/facts（%d item）", len(facts)))
		for _, m := range facts {
			parts = append(parts, "- "+m)
		}
	} else {
		parts = append(parts, "\n## testmemory\n（thissecondarynotestmemory）")
	}
	dataStr := strings.Join(parts, "\n")
	if len(dataStr) > 60000 {
		dataStr = dataStr[:60000] + "\n…（alreadytruncate）"
	}

	title := t.Name
	if title == "" {
		title = fmt.Sprintf("task-%d", taskID)
	}

	// ---- LLM 蒸馏（failedlowerleveltemplate）----
	summaryMD, model, derr := s.kbCallLLM(title, dataStr)
	if derr != nil {
		log.Printf("[kb] task %d LLM 蒸馏failed，templatelowerlevel: %v", taskID, derr)
		summaryMD = kbFallbackMarkdown(t, finds, facts, intents, derr)
	} else if strings.TrimSpace(summaryMD) == "" {
		derr = fmt.Errorf("LLM returnempty")
		summaryMD = kbFallbackMarkdown(t, finds, facts, intents, derr)
	}

	status := "done"
	errMsg := ""
	if derr != nil {
		status = "failed"
		errMsg = truncateStr(derr.Error(), 4000)
	}

	// ---- characterclassic沉淀（knowledge basetwoperiod）：findings evidence/facts hereofpath、credential、parametername ----
	host := ""
	if u, err := url.Parse(strings.TrimSpace(t.Descr)); err == nil && u.Host != "" {
		host = u.Host
	}
	texts := make([]string, 0, len(finds)+len(facts))
	for _, f := range finds {
		texts = append(texts, f.Target, f.Evidence, f.Summary)
	}
	texts = append(texts, facts...)
	s.dictExtractTexts(taskID, host, texts)

	// ---- UPSERT + cutchunksearchintroduce ----
	_, _ = db.Exec(`INSERT INTO kb_summaries (task_id, title, task_status, status, source, model,
		vuln_count, fact_count, summary_md, error, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10, now())
ON CONFLICT (task_id) DO UPDATE SET title=$2, task_status=$3, status=$4, source=$5, model=$6,
	vuln_count=$7, fact_count=$8, summary_md=$9, error=$10, updated_at=now()`,
		taskID, title, t.Status, status, source, model, len(finds), len(facts), summaryMD, errMsg)
	s.indexKBSummary(taskID, summaryMD)
	log.Printf("[kb] task %d 蒸馏complete status=%s vulns=%d facts=%d source=%s", taskID, status, len(finds), len(facts), source)
}

// kbCallLLM useplatformcurrent（or reviewer）modelrun蒸馏。
func (s *Server) kbCallLLM(title, dataStr string) (string, string, error) {
	profileID := s.reviewerProfileID()
	if profileID == 0 {
		if p, err := s.m.pg.ActiveProfile(); err == nil && p != nil {
			profileID = p.ID
		}
	}
	prov, cfg, ok := s.providerForProfile(profileID)
	if !ok {
		return "", "", fmt.Errorf("model profile notcanuse")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	text, err := streamCollectText(ctx, prov, kbSystemPrompt,
		"summarytitle："+title+"\n\npleasebaseatbybelowdatagenerateknowledgesummary：\n\n"+dataStr)
	if err != nil {
		return "", cfg.Model, err
	}
	return text, cfg.Model, nil
}

func (s *Server) setKBSummaryFailed(taskID int64, reason string) {
	_, _ = s.m.PG().Exec(`INSERT INTO kb_summaries (task_id, status, error, updated_at)
		VALUES ($1,'failed',$2, now())
		ON CONFLICT (task_id) DO UPDATE SET status='failed', error=$2, updated_at=now()`,
		taskID, truncateStr(reason, 4000))
}

// kbFallbackMarkdown templatelowerlevel：保底systemcount + originalentry罗column（forcomplete aipentest _fallback_markdown）。
func kbFallbackMarkdown(t kbTaskInfo, finds []kbFinding, facts, intents []string, err error) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s（templatelowerlevelversion）\n\n> 注：LLM 蒸馏failed（%s），thissummarybytemplateautomaticgenerate（onlyoriginalsystemcount），caninknowledge basepagepoint「heavynewgenerate」。\n", t.Name, err)
	b.WriteString("\n## execution概况\n")
	fmt.Fprintf(&b, "- task_id: `%d`  final state: %s\n", t.ID, t.Status)
	fmt.Fprintf(&b, "- target: %s\n", truncateStr(t.Descr, 300))
	if len(intents) > 0 {
		fmt.Fprintf(&b, "- executionintent %d item\n", len(intents))
	}
	b.WriteString("\n## vulnerabilityandcanrepeatusehandway\n")
	if len(finds) > 0 {
		for _, f := range finds {
			fmt.Fprintf(&b, "- **[%s/%s] %s** — target `%s`，CVSS %.1f，PoC: %s\n",
				f.Severity, f.Vulnclass, f.Summary, f.Target, f.Cvss, truncateStr(f.Evidence, 120))
		}
	} else {
		b.WriteString("thissecondaryno finding enterlibrary。\n")
	}
	b.WriteString("\n## experience教训\n")
	if len(facts) > 0 {
		for i, m := range facts {
			if i >= 30 {
				break
			}
			fmt.Fprintf(&b, "- %s\n", m)
		}
	} else {
		b.WriteString("thissecondarynotestmemory。\n")
	}
	b.WriteString("\n## belowsecondarysuggestion\n\n- LLM 蒸馏failed，suggestioninknowledge basepagepoint「heavynewgenerate」getcompleteanalysis。\n")
	return b.String()
}

// ============ searchsearchintroduce（bigram BOW，forcomplete aipentest rag.py fallbackpassway思route） ============

const (
	kbChunkSize    = 600
	kbChunkOverlap = 80
	kbBowDim       = 1024
)

// chunkKBText bysegmentfall聚mergecutchunk：excellentfirstwholesegmententerchunk，exceedlongsegmenthardcut，each other邻chunkheavy叠。
func chunkKBText(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var chunks []string
	var buf strings.Builder
	flush := func() {
		if strings.TrimSpace(buf.String()) != "" {
			chunks = append(chunks, strings.TrimSpace(buf.String()))
		}
		buf.Reset()
	}
	for _, p := range strings.Split(text, "\n") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		for len([]rune(p)) > kbChunkSize {
			flush()
			r := []rune(p)
			chunks = append(chunks, string(r[:kbChunkSize]))
			p = string(r[kbChunkSize-kbChunkOverlap:])
		}
		if buf.Len()+len(p)+1 > kbChunkSize {
			flush()
		}
		if buf.Len() > 0 {
			buf.WriteByte('\n')
		}
		buf.WriteString(p)
	}
	flush()
	// mergeandpassed短tailchunk（<80 characterandenterfrontchunk）
	merged := []string{}
	for _, c := range chunks {
		if len(merged) > 0 && len([]rune(c)) < 80 {
			merged[len(merged)-1] += "\n" + c
		} else {
			merged = append(merged, c)
		}
	}
	return merged
}

// kbBow 稀疏 bigram BOW：unicode doublecharacter → crc32 → 1024 维桶 → L2 returnonetransform。
func kbBow(text string) map[int]float64 {
	r := []rune(strings.ToLower(text))
	if len(r) < 2 {
		if len(r) == 1 {
			return map[int]float64{int(crc32.ChecksumIEEE([]byte(string(r))) % kbBowDim): 1}
		}
		return nil
	}
	m := map[int]float64{}
	for i := 0; i+1 < len(r); i++ {
		dim := int(crc32.ChecksumIEEE([]byte(string(r[i:i+2]))) % kbBowDim)
		m[dim]++
	}
	var norm float64
	for _, v := range m {
		norm += v * v
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for k := range m {
			m[k] /= norm
		}
	}
	return m
}

// indexKBSummary summarycutchunkenter kb_chunks（heavybuildtype：firstdeleteoldchunk）。
func (s *Server) indexKBSummary(taskID int64, summaryMD string) {
	db := s.m.PG()
	if _, err := db.Exec("DELETE FROM kb_chunks WHERE task_id=$1", taskID); err != nil {
		return
	}
	for seq, chunk := range chunkKBText(summaryMD) {
		bow, _ := json.Marshal(kbBow(chunk))
		_, _ = db.Exec(`INSERT INTO kb_chunks (task_id, seq, text, bow) VALUES ($1,$2,$3,$4)
			ON CONFLICT (task_id, seq) DO UPDATE SET text=$3, bow=$4`, taskID, seq, chunk, string(bow))
	}
}

// KBSearchResult oneitemsearchhit。
type KBSearchResult struct {
	TaskID int64   `json:"task_id"`
	Title  string  `json:"title"`
	Score  float64 `json:"score"`
	Text   string  `json:"text"`
}

// kbSearchRetrieval searchenterport（agent tooland UI totaluse）：bigram remaining弦 + wordface LIKE addbecome。
func (s *Server) kbSearchRetrieval(query string, topK int) ([]KBSearchResult, int, error) {
	if strings.TrimSpace(query) == "" {
		return nil, 0, fmt.Errorf("query isempty")
	}
	if topK <= 0 || topK > 20 {
		topK = 5
	}
	rows, err := s.m.PG().Query(`
SELECT c.task_id, c.text, c.bow, COALESCE(k.title,'')
FROM kb_chunks c LEFT JOIN kb_summaries k ON k.task_id = c.task_id
ORDER BY c.id DESC LIMIT 4000`)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	qBow := kbBow(query)
	qLower := strings.ToLower(query)
	var all []KBSearchResult
	total := 0
	for rows.Next() {
		var taskID int64
		var text, bowJSON string
		var title sql.NullString
		if err := rows.Scan(&taskID, &text, &bowJSON, &title); err != nil {
			continue
		}
		total++
		score := 0.0
		var bow map[int]float64
		if json.Unmarshal([]byte(bowJSON), &bow) == nil {
			for d, w := range qBow {
				if v, ok := bow[d]; ok {
					score += w * v
				}
			}
		}
		// wordfacehitaddbecome（title/bodycontaincheckinquireword，粗粒degree）
		if strings.Contains(strings.ToLower(text), qLower) || strings.Contains(strings.ToLower(title.String), qLower) {
			score += 0.15
		}
		if score > 0.01 {
			all = append(all, KBSearchResult{TaskID: taskID, Title: title.String, Score: score, Text: text})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Score > all[j].Score })
	if len(all) > topK {
		all = all[:topK]
	}
	return all, total, nil
}
