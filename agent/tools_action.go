package agent

// tools_action.go — attackmovedoenterimage：webshell / C2 / automaticupgradeleveletctoolexecutionwhen，automaticto
// movedowritebecomeexplorationimageofoneetcnode（db.KindAction），connecttogenerateitofintent
// （intent --yields--> action）。exploration pathimagebythisfrom「inferencechain」upgradelevelis
// 「inference + attackmovedo」offull景chainroute：eachonestepgetpermission/executioncommandallhaveaccording tocancheck。
//
// agreement payload：{action, summary, target?, op?, result?, cmd?, ...}
//   action  = webshell_gen / webshell_exec / auto_escalate / c2_exec / c2_beacon
//   summary = onesentenceword（imagecardandbroadcastreportboarddirectshow）
//   result  = ok / fail（supplyfrontend着色）

import (
	"github.com/Autumn-27/artex/db"
)

// recordAction writeonecountattackmovedonodeandconnecttocurrentintent（ownerNode）。
// noexplorationimageabovebelowtext（forwordmode / ownerNode notset，such as planner sidecall）whensilentskippassed；
// recordfailedalsonotaffecttoolthisbodyofbecome败——movedoenterimageisbesiderouterecord账，notistoolsemanticofonesome。
func (t *ToolSet) recordAction(action, summary string, extra map[string]any) {
	if t.ts == nil || t.ownerNode <= 0 {
		return
	}
	payload := map[string]any{
		"action":  action,
		"summary": summary,
	}
	for k, v := range extra {
		if v != nil {
			payload[k] = v
		}
	}
	id, err := t.ts.AddNode(db.KindAction, payload, 0, "done", t.worker, nil)
	if err != nil {
		return
	}
	_ = t.ts.Link(t.ownerNode, db.RelYields, id) // intent -> action
}
