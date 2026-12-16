package server

import (
	"database/sql"
	"net/http"
	"time"
)

// approvalsystemcount聚merge（守dooraudit）：intercept率、bystatus/source/tooldistribute、modeldetermine平equal耗when。
// datasource = intercept_pending（historyandin途approvalsametable）；耗when = decided_at - created_at。

// InterceptStats isapprovalrecordpagetopdepartmentof聚mergeviewimage。
type InterceptStats struct {
	Total          int            `json:"total"`
	Allowed        int            `json:"allowed"`
	Denied         int            `json:"denied"`
	Pending        int            `json:"pending"`
	Timeout        int            `json:"timeout"`
	DenyRate       float64        `json:"deny_rate"` // denied/(allowed+denied+timeout)
	BySource       map[string]int `json:"by_source"` // rule / model / unknown
	ByTool         map[string]int `json:"by_tool"`   // top 10 tools by decisions
	ModelDecisions int            `json:"model_decisions"`
	ModelAvgMs     int64          `json:"model_avg_ms"`
	WindowHours    int            `json:"window_hours"`
	CallTotal      int64          `json:"call_total"`     // windowinsidealltoolcall（realport径divide母）
	TrueDenyRate   float64        `json:"true_deny_rate"` // denied/call_total：realintercept率
}

func (s *Server) interceptStats(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	window := parseWindowHours(r.URL.Query().Get("hours"))
	// window=0 semanticis「all」：notcarrywhentimepassedfilter。thisfront since=now let WHERE created_at>=now
	// 恒empty——pagenotpass hours whensystemcount卡full 0 andtableframehavedata（realtest踩坑）。
	var rows *sql.Rows
	var err error
	if window > 0 {
		since := time.Now().Add(-time.Duration(window) * time.Hour)
		rows, err = pg.Query(`
			SELECT status,
			       COALESCE(NULLIF(decision_source,''),
			        CASE WHEN rule_id IS NOT NULL THEN 'rule'
			             WHEN reason LIKE '[model]%' THEN 'model' ELSE 'unknown' END) AS src,
			       tool_name,
			       CASE WHEN decided_at IS NOT NULL
			            THEN EXTRACT(EPOCH FROM (decided_at - created_at)) * 1000 END AS ms
			FROM intercept_pending
			WHERE created_at >= $1`, since)
	} else {
		rows, err = pg.Query(`
			SELECT status,
			       COALESCE(NULLIF(decision_source,''),
			        CASE WHEN rule_id IS NOT NULL THEN 'rule'
			             WHEN reason LIKE '[model]%' THEN 'model' ELSE 'unknown' END) AS src,
			       tool_name,
			       CASE WHEN decided_at IS NOT NULL
			            THEN EXTRACT(EPOCH FROM (decided_at - created_at)) * 1000 END AS ms
			FROM intercept_pending`)
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer rows.Close()

	st := InterceptStats{
		WindowHours: window,
		BySource:    map[string]int{},
		ByTool:      map[string]int{},
	}
	var modelMsSum, modelMsN int64
	for rows.Next() {
		var status, src, tool string
		var ms *float64
		if err := rows.Scan(&status, &src, &tool, &ms); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		st.Total++
		switch status {
		case "allowed":
			st.Allowed++
		case "denied":
			st.Denied++
		case "pending":
			st.Pending++
		case "timeout":
			st.Timeout++
		}
		st.BySource[src]++
		if len(st.ByTool) < 10 || st.ByTool[tool] > 0 {
			st.ByTool[tool]++
		}
		if src == "model" {
			st.ModelDecisions++
			if ms != nil {
				modelMsSum += int64(*ms)
				modelMsN++
			}
		}
	}
	if err := rows.Err(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	decided := st.Allowed + st.Denied + st.Timeout
	if decided > 0 {
		st.DenyRate = float64(st.Denied) / float64(decided)
	}
	if modelMsN > 0 {
		st.ModelAvgMs = modelMsSum / modelMsN
	}
	// realintercept率port径：denied / windowinsidealltoolcall（activity kind='tool_use'）。
	// DenyRate onlyis「keep痕determinehereof拒proportion」——judge enablefrontnothitrulethenofputrow
	// callnotenter intercept_pending，history allowed strictheavy欠采sample，DenyRate session虚high
	// （realtestonceshow 77%，real <1%）。CallTotal/TrueDenyRate justis运营port径。
	if calls := s.statsWindowToolCalls(window); calls > 0 {
		st.CallTotal = calls
		st.TrueDenyRate = float64(st.Denied) / float64(calls)
	}
	writeJSON(w, 200, map[string]any{"stats": st})
}

// statsWindowToolCalls systemcountwindowinsidealltoolcallsecondarycount（activity table tool_use event，
// containall agent：planner/worker/main）。window=0 tableshowallwhentime。
func (s *Server) statsWindowToolCalls(window int) int64 {
	pg := s.m.PG()
	if pg == nil {
		return 0
	}
	q := `SELECT COUNT(*) FROM activity WHERE kind='tool_use'`
	var args []any
	if window > 0 {
		q += ` AND created_at >= $1`
		args = append(args, time.Now().Add(-time.Duration(window)*time.Hour))
	}
	var n int64
	if err := pg.QueryRow(q, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

func parseWindowHours(raw string) int {
	switch raw {
	case "24":
		return 24
	case "168":
		return 168
	case "720":
		return 720
	}
	return 0 // all
}
