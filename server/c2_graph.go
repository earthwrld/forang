package server

// c2_graph.go — C2 attack chainrouteimage + AI driver（reference oktos GoalManagement + FORANG explorationimage）：
//   node=beacon/cmd/asset/cred/lateral/ai_insight，边=executed/discovered/moved/escalated
//   GET  /api/tools/c2/graph?session_id=     imagedata（nodes+edges treestructure）
//   POST /api/tools/c2/graph/node            appendnode（AI ormanual）
//   POST /api/tools/c2/graph/edge            append边
//   DELETE /api/tools/c2/graph/{session_id}  clearimage
//   POST /api/tools/c2/ai                    AI driver：self然language → planning → execution → buildnode
//   GET  /api/tools/c2/ai/suggestions        AI suggestionbelowonestep（baseatimageabovebelowtext）

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// ensureC2GraphTables 幂etcbuildtable（in schema.sql ofoutsidefallback）。
func (s *Server) ensureC2GraphTables() {
	_, _ = s.m.PG().Exec(`CREATE TABLE IF NOT EXISTS c2_graph_nodes (
		id BIGSERIAL PRIMARY KEY,
		session_id TEXT NOT NULL DEFAULT '',
		parent_id BIGINT,
		node_type TEXT NOT NULL DEFAULT 'cmd',
		label TEXT NOT NULL DEFAULT '',
		detail TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'done',
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
	_, _ = s.m.PG().Exec(`CREATE TABLE IF NOT EXISTS c2_graph_edges (
		id BIGSERIAL PRIMARY KEY,
		session_id TEXT NOT NULL DEFAULT '',
		from_node BIGINT NOT NULL,
		to_node BIGINT NOT NULL,
		edge_type TEXT NOT NULL DEFAULT 'executed'
	)`)
}

// C2GraphNode imagenode。
type C2GraphNode struct {
	ID        int64          `json:"id"`
	SessionID string         `json:"session_id"`
	ParentID  *int64         `json:"parent_id"`
	Type      string         `json:"node_type"`
	Label     string         `json:"label"`
	Detail    string         `json:"detail"`
	Status    string         `json:"status"`
	CreatedAt string         `json:"created_at"`
	Children  []*C2GraphNode `json:"children,omitempty"`
}

// GET /api/tools/c2/graph?session_id= — imagedata（treestructure + 平铺边）。
func (s *Server) c2GraphGet(w http.ResponseWriter, r *http.Request) {
	s.ensureC2GraphTables()
	sid := r.URL.Query().Get("session_id")
	if sid == "" {
		writeErr(w, 400, "session_id required")
		return
	}
	// readallnode
	rows, err := s.m.PG().Query(`SELECT id, session_id, parent_id, node_type, label, detail, status, created_at
		FROM c2_graph_nodes WHERE session_id=$1 ORDER BY id`, sid)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()
	nodeMap := map[int64]*C2GraphNode{}
	var roots []*C2GraphNode
	for rows.Next() {
		n := &C2GraphNode{}
		var pid sql.NullInt64
		var ts sql.NullTime
		if err := rows.Scan(&n.ID, &n.SessionID, &pid, &n.Type, &n.Label, &n.Detail, &n.Status, &ts); err != nil {
			continue
		}
		if pid.Valid {
			v := pid.Int64
			n.ParentID = &v
		}
		if ts.Valid {
			n.CreatedAt = ts.Time.Format("15:04:05")
		}
		nodeMap[n.ID] = n
		if n.ParentID == nil {
			roots = append(roots, n)
		}
	}
	// groupinstalltree
	for _, n := range nodeMap {
		if n.ParentID != nil {
			if p, ok := nodeMap[*n.ParentID]; ok {
				p.Children = append(p.Children, n)
			}
		}
	}
	writeJSON(w, 200, map[string]any{"data": roots})
}

// POST /api/tools/c2/graph/node — appendnode（return id）。
func (s *Server) c2GraphNodeAdd(w http.ResponseWriter, r *http.Request) {
	s.ensureC2GraphTables()
	var b struct {
		SessionID string `json:"session_id"`
		ParentID  *int64 `json:"parent_id"`
		Type      string `json:"node_type"`
		Label     string `json:"label"`
		Detail    string `json:"detail"`
		Status    string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if b.SessionID == "" {
		writeErr(w, 400, "session_id required")
		return
	}
	if b.Type == "" {
		b.Type = "cmd"
	}
	if b.Status == "" {
		b.Status = "done"
	}
	var id int64
	err := s.m.PG().QueryRow(`INSERT INTO c2_graph_nodes (session_id, parent_id, node_type, label, detail, status)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		b.SessionID, b.ParentID, b.Type, truncateStr(b.Label, 200), truncateStr(b.Detail, 4000), b.Status).Scan(&id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"data": map[string]any{"id": id}})
}

// POST /api/tools/c2/graph/edge — append边。
func (s *Server) c2GraphEdgeAdd(w http.ResponseWriter, r *http.Request) {
	s.ensureC2GraphTables()
	var b struct {
		SessionID string `json:"session_id"`
		FromNode  int64  `json:"from_node"`
		ToNode    int64  `json:"to_node"`
		EdgeType  string `json:"edge_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	if b.EdgeType == "" {
		b.EdgeType = "executed"
	}
	_, err := s.m.PG().Exec(`INSERT INTO c2_graph_edges (session_id, from_node, to_node, edge_type)
		VALUES ($1,$2,$3,$4)`, b.SessionID, b.FromNode, b.ToNode, b.EdgeType)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// DELETE /api/tools/c2/graph/{session_id} — clearimage。
func (s *Server) c2GraphClear(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("session_id")
	if sid == "" {
		writeErr(w, 400, "bad session_id")
		return
	}
	_, _ = s.m.PG().Exec("DELETE FROM c2_graph_edges WHERE session_id=$1", sid)
	_, _ = s.m.PG().Exec("DELETE FROM c2_graph_nodes WHERE session_id=$1", sid)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---- AI driver ----

// c2AISystemPrompt AI driver C2 ofsystempromptword。
const c2AISystemPrompt = `youis C2 afterpenetration AI point挥official。rootaccording tocurrentattack chainrouteimageabovebelowtextanduserinstruction，planningbelowonesteprowmove。

rulethen：
1. outputstrictof JSON countgroup，each元素isoneitemneedexecutionofcommandandthatimagenodeinformation：
[{"cmd":"needexecutionofcommand","label":"简短label","type":"cmd|asset|cred|lateral|ai_insight","reason":"iswhatexecutionthisitem"}]
2. mostmultiple 3 itemcommand（保守execution，notneedonesecondaryfullrun）
3. baseatalreadyhaveimagenode（avoidrepeatexecutionsamesampleofreconnaissance）
4. labeluseintext，commanduse英text
5. such asresultuseraskofisanalysisabilityissue（notisneedexecutioncommand），outputemptycountgroup []

onlyoutput JSON，notneedcode围bar、notneedexplaintextthis。`

// POST /api/tools/c2/ai — AI driver：self然languageinstruction → planning → execution → buildimagenode。
func (s *Server) c2AIDrive(w http.ResponseWriter, r *http.Request) {
	s.ensureC2GraphTables()
	var b struct {
		SessionID   string `json:"session_id"`
		Instruction string `json:"instruction"` // self然languageinstruction
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil || b.SessionID == "" || b.Instruction == "" {
		writeErr(w, 400, "session_id and instruction required")
		return
	}

	// AI planning（injectionknowledge baseexperience + imageabovebelowtext）
	plan, err := s.c2AIPlanWithKB(b.SessionID, b.Instruction)
	if err != nil {
		writeErr(w, 502, "AI planningfailed: "+err.Error())
		return
	}

	// 3) executionandbuildnode
	type planItem struct {
		Cmd    string `json:"cmd"`
		Label  string `json:"label"`
		Type   string `json:"type"`
		Reason string `json:"reason"`
	}
	var items []planItem
	if err := json.Unmarshal([]byte(plan), &items); err != nil {
		// AI outputnotis JSON——as isreturn（analysisabilityissue）
		writeJSON(w, 200, map[string]any{"data": map[string]any{"ai_reply": plan, "executed": 0}})
		return
	}
	
	// Validate LLM output: enforce allowlist of command types and sanitize commands
	for i := range items {
		if !isValidCommandType(items[i].Type) {
			items[i].Type = "cmd" // Default to safe type if invalid
		}
		if !isAllowedCommand(items[i].Cmd) {
			// Log suspicious command and skip execution
			s.c2Audit(b.SessionID, "", "ai_blocked", fmt.Sprintf("Blocked suspicious command: %s", items[i].Cmd))
			items[i].Cmd = "" // Neutralize by clearing command
		}
	}

	// findrootnode（beacon node）orcreate
	rootID := s.c2GetOrCreateRoot(b.SessionID)

	type execResult struct {
		NodeID int64  `json:"node_id"`
		Cmd    string `json:"cmd"`
		Label  string `json:"label"`
		Output string `json:"output"`
		Reason string `json:"reason"`
		OK     bool   `json:"ok"`
	}
	results := []execResult{}

	for _, item := range items {
		if item.Cmd == "" {
			continue
		}
		// buildnode（pending）
		var nodeID int64
		s.m.PG().QueryRow(`INSERT INTO c2_graph_nodes (session_id, parent_id, node_type, label, detail, status)
			VALUES ($1,$2,$3,$4,'','running') RETURNING id`,
			b.SessionID, &rootID, item.Type, item.Label).Scan(&nodeID)

		// execution
		output, err := s.c2ExecAndWait(r, b.SessionID, item.Cmd)

		// updatenode
		status := "done"
		out := truncateStr(output, 4000)
		if err != nil {
			status = "failed"
			out = err.Error()
		}
		_, _ = s.m.PG().Exec("UPDATE c2_graph_nodes SET detail=$1, status=$2 WHERE id=$3",
			out, status, nodeID)

		results = append(results, execResult{NodeID: nodeID, Cmd: item.Cmd, Label: item.Label, Output: out, Reason: item.Reason, OK: err == nil})
		s.c2Audit(b.SessionID, "", "ai_exec", fmt.Sprintf("%s → %s", item.Label, item.Cmd))
		// AI analysisoutput → automaticidentifysafefullissue → submitvulnerabilityinplatform
		go s.c2AnalyzeAndReport(context.Background(), b.SessionID, "", item.Cmd, out)
	}

	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"plan": items, "executed": len(results), "results": results,
	}})
}

// c2GraphContext getimageabovebelowtextsummary（alreadyhavenodecolumntable，supply AI decision）。
func (s *Server) c2GraphContext(sessionID string) string {
	rows, err := s.m.PG().Query(`SELECT node_type, label, status, COALESCE(detail,'')
		FROM c2_graph_nodes WHERE session_id=$1 ORDER BY id DESC LIMIT 20`, sessionID)
	if err != nil {
		return "（emptyimage）"
	}
	defer rows.Close()
	var sb strings.Builder
	sb.WriteString("alreadyhaveattack chainroutenode（mostnew 20 item）：\n")
	for rows.Next() {
		var t, l, st, d string
		if rows.Scan(&t, &l, &st, &d) == nil {
			sb.WriteString(fmt.Sprintf("- [%s/%s] %s: %s\n", t, st, l, truncateStr(d, 100)))
		}
	}
	if sb.Len() < 30 {
		sb.WriteString("（yetnonode——initialranksegment）")
	}
	return sb.String()
}

// c2AIPlan tune LLM planningcommand。
func (s *Server) c2AIPlan(graphCtx, instruction string) (string, error) {
	profileID := s.reviewerProfileID()
	if profileID == 0 {
		if p, err := s.m.pg.ActiveProfile(); err == nil && p != nil {
			profileID = p.ID
		}
	}
	prov, _, ok := s.providerForProfile(profileID)
	if !ok {
		return "", fmt.Errorf("LLM notcanuse")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	// Sanitize instruction to prevent prompt injection
	sanitizedInstruction := sanitizePromptInput(instruction, 500)
	
	userPrompt := fmt.Sprintf("currentimageabovebelowtext：\n%s\n\nuserinstruction：%s\n\npleaseplanningneedexecutionofcommand：", graphCtx, sanitizedInstruction)
	return streamCollectText(ctx, prov, c2AISystemPrompt, userPrompt)
}

// c2GetOrCreateRoot getorcreate beacon rootnode。
func (s *Server) c2GetOrCreateRoot(sessionID string) int64 {
	var id int64
	err := s.m.PG().QueryRow(`SELECT id FROM c2_graph_nodes WHERE session_id=$1 AND node_type='beacon' LIMIT 1`).Scan(&id)
	if err == nil {
		return id
	}
	s.m.PG().QueryRow(`INSERT INTO c2_graph_nodes (session_id, node_type, label, detail, status)
		VALUES ($1,'beacon','Beacon session','initialconnectenterpoint','done') RETURNING id`, sessionID).Scan(&id)
	return id
}

// c2GraphAction manualfaceboardmovedoenterimage（exec/plugin/采collect/scheduledtask/networkprobe）。
// thisfrontimageonlyrecord AI automatic驾驶path——manualoperationfullnotenterimageguidecausechainrouteimage恒empty。
func (s *Server) c2GraphAction(sessionID, action, label, output string, ok bool) {
	rootID := s.c2GetOrCreateRoot(sessionID)
	status := "done"
	if !ok {
		status = "failed"
	}
	s.m.PG().QueryRow(`INSERT INTO c2_graph_nodes (session_id, parent_id, node_type, label, detail, status)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		sessionID, rootID, action, truncateStr(label, 120), truncateStr(output, 4000), status)
}

// GET /api/tools/c2/ai/suggestions?session_id= — AI suggestionbelowonestep。
func (s *Server) c2AISuggest(w http.ResponseWriter, r *http.Request) {
	s.ensureC2GraphTables()
	sid := r.URL.Query().Get("session_id")
	if sid == "" {
		writeErr(w, 400, "session_id required")
		return
	}
	ctxText := s.c2GraphContext(sid)
	prompt := fmt.Sprintf("%s\n\npleasesuggestion 3 itemmosthavepricevalueofbelowonestepcommand（formatsamerulethen）：", ctxText)
	result, err := s.c2AIPlan(ctxText, prompt)
	if err != nil {
		writeErr(w, 502, "AI failed: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"data": map[string]any{"suggestions": result}})
}

// sanitizePromptInput escapes user input to prevent LLM prompt injection attacks.
// Limits length and removes control characters / escape sequences.
func sanitizePromptInput(input string, maxLen int) string {
	if input == "" {
		return ""
	}
	if len(input) > maxLen {
		input = input[:maxLen]
	}
	// Remove newlines and common prompt injection markers
	input = strings.ReplaceAll(input, "\n", " ")
	input = strings.ReplaceAll(input, "\r", " ")
	input = strings.ReplaceAll(input, "\"", "\\\"")
	input = strings.TrimSpace(input)
	return input
}

// isValidCommandType validates that the command type is from an allowlist.
func isValidCommandType(cmdType string) bool {
	switch cmdType {
	case "cmd", "plugin", "collect", "cron", "scan", "beacon":
		return true
	default:
		return false
	}
}

// isAllowedCommand checks if a command passes basic safety filters.
// Blocks destructive patterns and commands that shouldn't be LLM-generated.
func isAllowedCommand(cmd string) bool {
	if cmd == "" {
		return false
	}
	// Deny list: destructive/dangerous patterns
	dangerous := []string{
		"rm -rf /", "rm -rf \\", "del /s /q",
		"DROP TABLE", "DROP DATABASE", "TRUNCATE",
		"mkfs", "dd if=/dev/zero",
		":(){ :|:& }:;", // Fork bomb
	}
	for _, pattern := range dangerous {
		if strings.Contains(strings.ToUpper(cmd), strings.ToUpper(pattern)) {
			return false
		}
	}
	return true
}
