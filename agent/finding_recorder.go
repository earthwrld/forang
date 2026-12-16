package agent

import (
	"context"

	"github.com/Autumn-27/artex/db"
)

// FindingRecorder is injected by the host; agents never synthesize or copy
// evidence bodies themselves. Its implementation owns the atomic write.
type FindingRecorder interface {
	Record(context.Context, db.RecordFindingInput, []db.TrafficRef) (*db.RecordedFinding, error)
	// AppendFindingEvidence appenddiscoveryevidence（screenshot/commandoutput）to finding_evidence table。
	// reportattachrecordand Word embedimagereadthistable，is「screenshotenterreport」ofbind环节。
	AppendFindingEvidence(findingID int64, e db.FindingEvidence) error
}

// Tool-use guidance is appended without replacing the user's editable prompt.
// It does not require capture or claim that unavailable traffic tools exist.
const findingTrafficGuidance = "\n\n**vulnerabilitytrafficevidence（optional）**：call report_finding abovereportvulnerabilitywhen，such ashavealreadyviewandconfirmsupportvulnerabilityconclusionof HTTP request/response，canuse traffic_refs byrepeatappearsmoothsequencebindreal ID；domainandwhentimeonlydo候selectfilter，notpushsetrelationship。TCP etcnon HTTP vulnerability、not采collectornoconfirmcutmatchwhenomitorpass []，in evidence keepcommandoutput、logetcothercanverifyevidence，suggestioninstructionnotbindreason。notneed猜test ID，alsonotneedonlyisrepairpackagerepeatprobe。"

func (t *ToolSet) SetFindingRecorder(r FindingRecorder)   { t.findingRecorder = r }
func (w *Worker) SetFindingRecorder(r FindingRecorder)    { w.findingRecorder = r }
func (p *Planner) SetFindingRecorder(r FindingRecorder)   { p.findingRecorder = r }
func (m *MainAgent) SetFindingRecorder(r FindingRecorder) { m.findingRecorder = r }
