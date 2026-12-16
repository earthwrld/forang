package agent

import (
	"context"
	"errors"
	"fmt"
)

// AbortCause names why an agent run's context was cancelled. Every cancellation
// site should attach one so the activity trace can report the real initiator.
type AbortCause struct {
	Code  string
	Short string
	Text  string
}

func (c *AbortCause) Error() string { return c.Text }

func cause(code, short, text string) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: text}
}

// Causef builds a cause that includes runtime-specific detail.
func Causef(code, short, format string, args ...any) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: fmt.Sprintf(format, args...)}
}

var (
	// Task-level execution context.
	AbortPausedByUser = cause("paused_by_user", "userpaused了task",
		"userpasspassedtaskcontrolinterface（POST /api/tasks/{id}/control，action=pause）paused了task。thissecondary Planner/Worker runbymainmovecancel；runningofintentsessionexitback frontier(open)，restoretaskafterheavynewleadgetandfromheadexecution")
	AbortPausedByOrchestrator = cause("paused_by_orchestrator", "editarrange Agent paused了task",
		"editarrange Agent call了 pause_task toolpausedthistask。thissecondary Planner/Worker runbymainmovecancel；runningofintentsessionexitback frontier(open)，restoreafterheavynewexecution")
	AbortTaskDeleted = cause("task_deleted", "taskbydelete",
		"taskcorrectindelete（DELETE /api/tasks/{id}），delete屏障alreadycancelthistaskcorrectinrunof Planner、Worker andmain Agent；thissecondaryrunresultwill notagainbyuseuse")
	AbortPausedOnReload = cause("paused_on_reload", "afterendrestore了taskofpausedstatus",
		"afterendstartwhenrootaccording todatabaseinpersistenttransformofstatusrestore了taskpaused。thissecondaryrunbycancel；correctusually情况belowrestoreranksegmentnocorrectinrunof Agent")
	AbortGoalMet = cause("goal_met", "planningonedeterminetasktargetalreadyreachbecome",
		"planningonedeterminetasktargetalreadyreachbecomeandwilltasksetis done，randomaftercancelstillinrunof Worker；thissomeintentsessionmarkis stopped，andnotisfailed")
	AbortSettleDrainTimeout = cause("settle_drain_timeout", "tasktimeoutwrap upofetcwaitwhentimealreadyuse尽",
		"tasktoreach timeout afteretcwaitcorrectinrunof Worker excellent雅wrap up，but 90 second drain widelimitstillnotsufficient，thereforeexecutionhardcancel；intentsessionmarkis exhausted，wrap upranksegmentalreadythroughwriteenteroffactandassetsessionkeep")

	// Per-work context.
	AbortKilledByPlanner = cause("killed_by_planner", "planningone终止了thisitemintent",
		"planningonecall kill_work mainmove终止了thisitemintent，passusuallytableshowdirectionrun偏oralreadynocontinuepricevalue；intentsessionmarkis stopped，will notautomaticheavynewleadget")
	AbortWorkPausedByUser = cause("work_paused_by_user", "userpaused了thisitem Worker intent",
		"userpaused了correctinrunof Worker。thissecondarycallbycancel，intentconvertis paused；alreadythroughregisterofintent、fact、vulnerabilityandlivemoverecordallkeep，restoreafterfromheadheavynewexecution")
	AbortWorkCancelledByUser = cause("work_cancelled_by_user", "userdelete了thisitem Worker intent",
		"userdelete了correctinrunof Worker。thissecondarycallbycancel；Worker exitoutputwriteenterareaafter，serviceendbyuserselectofdeletemodeprocessthisintent——falsedeleteonlymarkisalreadydeleteandkeepallproduceoutput，truedeletesessionlevelconnectremovethisintentandonlybyit支撑ofbelow游node")
	AbortWorkFinished = cause("work_finished", "Worker alreadycorrectusuallyendandrelease context",
		"Worker alreadycorrectusuallyend，enginein detachWork inreleasethat context 资source。thisnotisrunningbreak；ifitappearininbreakmessagein，instructioncancelandreceive场eventhappen了竞state")
	AbortPausedRaceGuard = cause("paused_race_guard", "taskpausedperiodtimerejectstartnewrun",
		"taskplaceatpausedstatuswhen，enginerejectsendoutputnewofexecution context，useat防止 claim andpausedbetweenof竞stateguidecause Worker continuestart；alreadyleadgetofintentsessionexitback frontier")

	// Main Agent and standalone conversation contexts.
	AbortChatStoppedByUser = cause("chat_stopped_by_user", "userstopped了thisroundforword",
		"userclick了stopped，mainmovein止thisroundmain Agent orsession Agent run。alreadythroughgenerateoflivemoverecordsessionkeep，canbycontinuesendbelowoneitemmessage")
	AbortChatPausedWithTask = cause("chat_paused_with_task", "taskpausedandin止了main Agent forword",
		"userpausedtaskwhen，correctinrunofmain Agent forwordalsobysynccancel。alreadythroughgenerateoflivemoverecordsessionkeep；restoretaskafterwill notautomaticheavyputthisroundmessage")
	AbortChatTurnFinished = cause("chat_turn_finished", "thisroundforwordalreadycorrectusuallyendandrelease context",
		"thisroundforwordalreadycorrectusuallyend，serviceendcorrectinreleasethisround context 资source。thisnotisrunningbreak；ifitappearininbreakmessagein，instructioncancelandreceive场eventhappen了竞state")

	// Process-level and per-run hard backstop.
	AbortShutdown = cause("shutdown", "afterendprocesscorrectinclose",
		"afterendprocessreceiveto SIGINT or SIGTERM，correctinheavystart、updateorclose。allrunningof Agent sessionbycancel；heavystartafter残keepof running intentsessionresetis open andheavynewexecution")
	AbortRunHardTimeout = cause("run_hard_timeout", "singlesecondaryrunofhardtimeoutfallbackalreadytrigger",
		"singlesecondaryrunexceedpassed软墙钟predictcalculateandforeheadoutsidewidelimit，instructionmodelrequestorcertaintoollongwhentimenoreturn，guidecausecorrectusuallyofbackmergeboundarywrap upunable toexecution。pleaseheavypointcheckinbreakfrontmostafteronecountnotreturnoftoolcall")
)

// AbortReason resolves the named cause attached to a cancelled run context.
func AbortReason(ctx context.Context) (code, short, text string, ok bool) {
	c := context.Cause(ctx)
	if c == nil {
		return "", "", "", false
	}
	var ac *AbortCause
	if errors.As(c, &ac) {
		return ac.Code, ac.Short, ac.Text, true
	}
	switch {
	case errors.Is(c, context.DeadlineExceeded):
		return "deadline_exceeded", "above游 context toreach deadline",
			"above游 context toreach deadline，butsettingswaynopasspassed WithTimeoutCause additionaltoolnamereason: " + c.Error(), true
	case errors.Is(c, context.Canceled):
		return "canceled_no_cause", "cancelwaynotadditionaltoolnamereason",
			"above游 context bycancel，butcancelwaynopasspassed context.WithCancelCause additionaltoolnamereason；pleasein agent/cancelcause.go registerreasonandconnectenterthiscancelpoint", true
	default:
		return "other", firstLine(c.Error(), 80), c.Error(), true
	}
}
