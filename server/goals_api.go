package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Autumn-27/artex/db"
)

// total览「targetmanage」ofmanual CRUD interface。and agent sideof set_goals toolwritesameonebatch goal node,
// butenterportispersonclassin UI abovedirectincreasedeletechange;new/modifyafterrepeatuse「repeatlivetask」逻辑(admitTask resume:
// final state→running、solve除paused、mustneedwhenarrangequeue),deletenotrepeatlive(byproductdecision)。eachchange handler allgo
// beginTaskOperation/decInflight,avoidandtaskdelete竞state(andintent CRUD onecause)。

// listGoals returnthistaskofalltarget(text/vulnclass/state split好),supplytargetmanagecardrender。
func (s *Server) listGoals(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	goals, err := t.Store.ListByKind(db.KindGoal, 10000)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"goals": goalDTOs(goals)})
}

// addGoal manualnewonecounttarget:falllibrary(hangtotaskroot spawns below)→ recordoneitem「new了target」triggerawake
// planner → repeatlivetask,letplanningoneaccording tonewtargetheavyjudgeiselsereachbecome。
func (s *Server) addGoal(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	if !s.engine.beginTaskOperation(t.ID) {
		writeErr(w, 409, "taskcorrectindelete,unable tonewtarget")
		return
	}
	defer s.engine.decInflight(t.ID)

	var body struct {
		Text      string `json:"text"`
		VulnClass string `json:"vulnclass"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid JSON")
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		writeErr(w, 400, "targetcontentcannotisempty")
		return
	}
	payload := map[string]any{"text": text}
	if vc := strings.TrimSpace(body.VulnClass); vc != "" {
		payload["vulnclass"] = vc
	}
	id, err := t.Store.AddGoal(payload, "human")
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if of, _ := t.Store.OriginFactID(); of > 0 && id > 0 {
		_ = t.Store.Link(of, db.RelSpawns, id) // goal descends from the task root (origin fact)
	}
	t.NotifyGoal([]string{text}) // record「personnew了target:…」triggerandawake planner
	s.reviveTask(t)              // tocompleted/pausedoftaskpullbackrunstatecontinuerun
	node, _ := t.Store.GetNode(id)
	if node == nil {
		writeErr(w, 500, "targetwriteenterafterreadfailed")
		return
	}
	writeJSON(w, 200, goalDTO(node))
}

// editGoal manualmodifyonecounttargettextthis(and vulnclass):changelibrary → record「usermodify了targetby old changeis new」
// triggerawake planner → repeatlivetask,letplanningoneaccording tonewtargettunewholedirection。
func (s *Server) editGoal(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	if !s.engine.beginTaskOperation(t.ID) {
		writeErr(w, 409, "taskcorrectindelete,unable tomodifytarget")
		return
	}
	defer s.engine.decInflight(t.ID)

	gid, err := strconv.ParseInt(r.PathValue("gid"), 10, 64)
	if err != nil || gid <= 0 {
		writeErr(w, 400, "bad goal id")
		return
	}
	var body struct {
		Text      string `json:"text"`
		VulnClass string `json:"vulnclass"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid JSON")
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		writeErr(w, 400, "targetcontentcannotisempty")
		return
	}
	node, err := t.Store.GetNode(gid)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if node == nil || node.Kind != db.KindGoal {
		writeErr(w, 404, "targetnot existin")
		return
	}
	oldText := goalDTO(node).Text
	if err := t.Store.UpdateGoalPayload(gid, text, strings.TrimSpace(body.VulnClass)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	t.NotifyGoalEdited(oldText, text) // record「personmodify了targetby old changeis new」triggerandawake planner
	s.reviveTask(t)                   // andnewonecause:repeatlivetaskaccording tonewtargetheavyjudge
	updated, _ := t.Store.GetNode(gid)
	if updated == nil {
		writeErr(w, 500, "targetupdateafterreadfailed")
		return
	}
	writeJSON(w, 200, goalDTO(updated))
}

// deleteGoal manualdeleteonecounttarget(harddelete,levelconnectdelete边/anchorpoint):deletelibrary → record「userdelete了thistarget X」
// triggerawake planner according tothisheavyjudgeremainingtarget。byproductdecision,delete【not】repeatlivetask。
func (s *Server) deleteGoal(w http.ResponseWriter, r *http.Request) {
	t, ok := s.m.Task(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "task not found")
		return
	}
	if !s.engine.beginTaskOperation(t.ID) {
		writeErr(w, 409, "taskcorrectindelete,unable todeletetarget")
		return
	}
	defer s.engine.decInflight(t.ID)

	gid, err := strconv.ParseInt(r.PathValue("gid"), 10, 64)
	if err != nil || gid <= 0 {
		writeErr(w, 400, "bad goal id")
		return
	}
	node, err := t.Store.GetNode(gid)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if node == nil || node.Kind != db.KindGoal {
		writeErr(w, 404, "targetnot existin")
		return
	}
	text := goalDTO(node).Text
	if err := t.Store.DeleteGoal(gid); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	t.NotifyGoalDeleted(text) // record「persondelete了thistarget:…」triggerandawake planner(notrepeatlivetask)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
