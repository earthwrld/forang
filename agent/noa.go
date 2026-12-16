package agent

import (
	"log"
	"path/filepath"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/noaadapter"
)

// noaWarn returns a diagnostics sink tagging non-fatal noa messages with the
// session, routed through the package logger (agents have no per-instance one).
func noaWarn(session string) func(string) {
	return func(msg string) { log.Printf("[noa] %s: %s", session, msg) }
}

// noa is norma v0.4.0 introduceenterof「modeldriverabovebelowtextcompress」mechanism,doisplatformexperimentfeaturebyuserin
// systemsettingsinopenclose。itandbuilt-in compaction 互斥:noaadapter.Enable isonlyoneenterport,onesecondaryhangabove
// abovebelowtextconnect管device(Compactor)、Compress toolandthreesegmentusually驻promptword,notcall Enable i.e.isclose
// (built-in compaction lightusuallywork)。openclosebyeach agent injectionof noaEnabledFn parse,each run read
// onesecondary,故switchonlyaffectofafterstartof run,no need toheavybuild agent。

// enableNoa inparsedevicereportopenstartwhento noa connectenter opts。archiveRoot iscompressoriginaltextofpersistenttransformbasedirectory
// (getfullscope workDir,each agent systemonefallin <workDir>/noa below,notrandomtask/intentdirectorydivide散),sessionID
// lifenamethatbelowofarchivesubdirectory(fullscopeonlyone,故sameonebasedirectoryinsidenot冲突)。contextLimit passthis agent thisround
// practicalmodelofabovebelowtextwindow(tokencount,from profile of context_window_k,andbuilt-incompresssameoneparsedevice)；
// 0 = unknown,adapter backexit保守default 200k——ifmodelrealwindowonlyhave 32k/128k,200k sessionletpressure阈value
// 迟迟nottrigger,compresscomenotandthenfirst溢output,故eachconnectthreadpointallshould尽力passrealvalue。
//
// noa isexperimentfeature:connectenterfailednotgetinbreakrealtask。happenerrorwhenthrough onWarn abovereportandbackexitbuilt-incompress。
// enablesuccesswhencleardrop opts.Compaction,avoid agentcore because「twocountabovebelowtextmanagedevicesamewhensettings」alert。
func enableNoa(opts *agentcore.Options, enabled func() bool, archiveRoot, sessionID string, onWarn func(string), contextLimit int) {
	if enabled == nil || !enabled() {
		return
	}
	if opts.OnWarn == nil {
		opts.OnWarn = onWarn
	}
	if err := noaadapter.Enable(opts, noaadapter.Options{
		ArchiveBaseDir:    filepath.Join(archiveRoot, "noa"),
		SessionID:         sessionID,
		OnWarn:            onWarn,
		ModelContextLimit: contextLimit,
	}); err != nil {
		if onWarn != nil {
			onWarn("noa compressenablefailed,backexitbuilt-incompress:" + err.Error())
		}
		return
	}
	// Compactor coverage Compaction,buttwooneandexistwhen agentcore eachsecondarysessionalert;clarifycleardrop。
	opts.Compaction = nil
	log.Printf("[noa] session=%s alreadyconnectenter (model_context_limit=%d, 0=default200k)", sessionID, contextLimit)
}
