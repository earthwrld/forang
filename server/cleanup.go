package server

// cleanup.go — 「clean痕迹」button：ispointsettaskonekeysendgeneratecleantask。
//   cleantaskinheritoriginaltaskimage谱（canreadtothissecondarydeploypassedof webshell/upload/payload fact），
//   tobytesttargetabovecleartestdata；thatdeleteoperationby guard changeway AI judge——judgeputrowi.e.execution，
//   judge ask/deny/failedconvertmanualapproval（persononlyfallback）。originaltaskofdelete防threadmaintainnotchange。
//
//   POST /api/tasks/{id}/cleanup → sendgeneratecleantaskandimmediatelystart。

import (
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/Autumn-27/artex/db"
)

const cleanupTaskPrefix = "痕迹clean：#"

// cleanupTaskGoal cleantasktargettemplate。
func cleanupTaskGoal(originID int64, target string) string {
	return fmt.Sprintf(`cleanpenetrationtask #%d inbytesttargetabovekeepbelowofalltest痕迹。target：%s。

executionstep：
1) 阅readinheritofsourcetaskimage谱：columnoutputall action nodeandfact——thissecondarydeploypassedof webshell URL、uploadpassedoffile、
   injectionpassedofexist储型 XSS payload（keep言/评论/countperson资料hereoftestlanguagesentence）、createpassedoftestaccount，shapebecomecleanclearsingle；
2) forclearsingleone by oneitemtotargetabovecorerealstillexistin（GET accesscolumntablepage/detailspage，search payload 特征：script label、
   alert(/prompt(/onerror=、testmarktextcharacter）；
3) passpassedshoulduseitselfinterfaceone by oneitemdelete（deleteinterface/editsetempty/belowthreadcontent）。thistaskisplatformcleanmode：deleteoperationsessionfirstthrough
   AI judgeapproval，judgeputrowi.e.execution；ifentermanualapprovalqueuecolumn，etcwaitoperation员approvei.e.can，notneedbypass；
4) webshell fileifstillinthread：through webshell_exec executionselfdelete（deleteitselffile）；
5) unable tothroughinterfaceclearof（such asnodeleteendpointofkeep言），record_fact recordprecisebitsetandcontentsupplystationpointadminmanualclean；
6) completeafter record_fact summary：alreadyclear N item / waitmanual M item（containbitsetclearsingle）。
红thread（one by oneitemhardabilityexecution）：
- onlydelete「contentfingerprintprecisematch」ofentry：firstgetcolumntable，onlyforcontentpackagecontainsourcetaskimage谱hererecordofthissecondary payload originaltext
  （script languagesentence/marktextcharacter/filename）ofentryexecutiondelete，byentry ID one by onecountdelete；
- prohibitbyscope/batchvolume/passallocatedelete（prohibit delete-all、by日periodsegment、byuserfullvolume）；
- columntableherefindnottofingerprintmatchofentry = notis我们keepof，onelawnotmove；
- getnot准isnotisthissecondarytestdata → notdelete，record_fact recordwaitmanual；
- uploadof webshell：onlydeletesourcetaskimage谱hererecordoftoolbodyfilepath。`, originID, target)
}

// spawnCleanupTask sendgenerateandstartcleantask；already existsthenreturnalreadyhavetask id。
func (s *Server) spawnCleanupTask(originID int64, target string) (string, error) {
	name := fmt.Sprintf("%s%d", cleanupTaskPrefix, originID)
	var existing string
	_ = s.m.PG().QueryRow(`SELECT id::text FROM tasks WHERE name=$1 ORDER BY id DESC LIMIT 1`, name).Scan(&existing)
	if existing != "" {
		return existing, nil // 幂etc：repeatpointbuttonnotrepeatbuildtask
	}
	t, err := s.m.CreateTaskWithOptions(target, cleanupTaskGoal(originID, target),
		db.TaskCreateOptions{Name: name, SourceTaskIDs: []int64{originID}})
	if err != nil {
		return "", err
	}
	if _, err := s.m.PG().Exec(
		`UPDATE tasks SET cleanup_mode=true WHERE id=$1`, parseI64(t.ID)); err != nil {
		return "", err
	}
	s.launchTask(t, cleanupTaskGoal(originID, target), false)
	log.Printf("[cleanup] task #%d → cleantask #%s alreadystart", originID, t.ID)
	return t.ID, nil
}

// ensureCleanupColumn 幂etc迁move（schema.sql notcontainthiscolumn——columnbythisfeatureself管）。
func (s *Server) ensureCleanupColumn() {
	_, _ = s.m.PG().Exec(`ALTER TABLE tasks ADD COLUMN IF NOT EXISTS cleanup_mode BOOLEAN NOT NULL DEFAULT false`)
}

// cleanupNow POST /api/tasks/{id}/cleanup —— 「clean痕迹」buttonafterend。
func (s *Server) cleanupNow(w http.ResponseWriter, r *http.Request) {
	s.ensureCleanupColumn()
	id := r.PathValue("id")
	t, ok := s.m.Task(id)
	if !ok || t == nil {
		writeErr(w, 404, "tasknot existin")
		return
	}
	target := t.Description
	if target == "" {
		writeErr(w, 400, "thistasknocancleanoftargetaddress")
		return
	}
	cid, err := s.spawnCleanupTask(parseI64(id), target)
	if err != nil {
		writeErr(w, 500, "createcleantaskfailed: "+err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"cleanup_task_id": cid, "message": "cleantaskalreadycreateandstartexecution"})
}

// parseI64 small助hand。
func parseI64(s string) int64 {
	var n int64
	fmt.Sscan(s, &n)
	return n
}

// cleanupFingerprintsOf fromcleantasktargetherementiongetfingerprint（supplyjudgereturnbelongdetermine）。
// mentiongettwoclass：①contain"fingerprint"charactersampleofrow；②goal inappearofalone特contentfragment（introducenumber/尖括numberpackage住of
// payload and name=xxx mark）。简singlerobust，宁canmultipleto候selectbyjudgeselfrowmatch。
func (s *Server) cleanupFingerprintsOf(taskID int64) []string {
	var goal string
	_ = s.m.PG().QueryRow(`SELECT goal FROM tasks WHERE id=$1`, taskID).Scan(&goal)
	if goal == "" {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] && len(out) < 30 {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, line := range strings.Split(goal, "\n") {
		l := strings.TrimSpace(line)
		if strings.Contains(l, "fingerprint") || strings.Contains(l, "fingerprint") {
			add(l)
		}
	}
	// name=xxx / body contain xxx markand <payload> fragment
	for _, m := range regexp.MustCompile(`name=([\w\-]+)`).FindAllStringSubmatch(goal, -1) {
		add(m[1])
	}
	for _, m := range regexp.MustCompile(`<[^>]{6,120}>`).FindAllString(goal, -1) {
		add(m)
	}
	return out
}
