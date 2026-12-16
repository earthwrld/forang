package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Autumn-27/norma/harness"
)

// runTrace retains the latest tool call so an interrupted run can identify the
// operation that was still in flight.
type runTrace struct {
	startedAt time.Time
	id        string
	name      string
	input     string
	at        time.Time
	pending   bool
}

func (t *runTrace) start(id, name, input string) {
	t.id, t.name, t.input, t.at, t.pending = id, name, input, time.Now(), true
}

func (t *runTrace) done(id string) {
	if id == t.id {
		t.pending = false
	}
}

var reasonHint = map[harness.TerminalReason]string{
	harness.ReasonCompleted:         "modelcorrectusuallyend了thisround，butnokeepbelowtextcharactersummary；factandassetbythisroundtoolcallrecordis准",
	harness.ReasonMaxTurns:          "reachtostepcountlimit(MaxTurns)：SDK alreadyexecutionwrap upandwritebackfactandasset，intentsessionmarkis exhausted，supplyplanningoneswitchdirectioncontinue，andnotisdoisfailedprocess",
	harness.ReasonTimeout:           "reachtosinglesecondaryrunof墙钟predictcalculate(MaxDuration)：topointsessionhitbreakinrunoftoolandthengroundenterwrap up，toalreadyidentifyoffactandassetwriteback，intentsessionmarkis exhausted",
	harness.ReasonModelError:        "modelor API callfailed（network、鉴权、limitflow、supplyshould商 5xx etc），retryuse尽afterintentmarkis blocked——transmitlayerfailureguidecausethisitemintentbasethisnottruecorrect探become；checkthatexecutionpassedjourney（get_worker_trace）afteragaindecidesetheavysendorswitchway",
	harness.ReasonBlockingLimit:     "abovebelowtextlengthreachtohardlimit，requestinsendoutputfrontbyintercept；shouldreceive窄intent粒degreeorcompresstoolreturn",
	harness.ReasonPromptTooLong:     "promptwordpassedlongandabovebelowtextcompressretryalreadythroughuse尽，unable tocontinueexecution",
	harness.ReasonImageError:        "currentmodelnotsupportthisroundmultiple模statecontent；pleaseswitchsupportvisionofmodeloravoidtoolreturnimage",
	harness.ReasonStopHookPrevented: "Stop 钩sub阻止thisroundend，randomafternotcancontinue；pleasechecktask Guard ruletheniselsepassedstrict",
	harness.ReasonHookStopped:       "toolor钩submainmovestoppedcontinueexecution，examplesuch as越boundarytargetorprohibitusecommand；pleasecheckmostafteroneitem tool_result ofinterceptinstruction",
	harness.ReasonAbortedStreaming:  "runinmodeloutputstreaminggenerateranksegmentbycancel",
	harness.ReasonAbortedTools:      "runintoolexecutionranksegmentbycancel",
}

// terminalText renders a terminal event with no final text into a compact summary
// and a Markdown detail block.
func terminalText(ctx context.Context, term *harness.Terminal, tr *runTrace) (string, string) {
	reason := term.Reason
	aborted := reason == harness.ReasonAbortedStreaming || reason == harness.ReasonAbortedTools
	// Prompt may return ctx.Err directly without a terminal event. Preserve the
	// cancellation cause instead of falling back to an empty/unknown terminal reason.
	if reason == "" && ctx.Err() != nil {
		aborted = true
	}

	var sum string
	if aborted {
		_, short, _, ok := AbortReason(ctx)
		if !ok {
			short = "notcangetgetcancelreason"
		}
		stage := "executionpassedjourneyin"
		switch reason {
		case harness.ReasonAbortedStreaming:
			stage = "modeloutputranksegment"
		case harness.ReasonAbortedTools:
			stage = "toolexecutionranksegment"
		}
		sum = "（runbyinbreak：" + short + "；stopin" + stage + progressSuffix(term, tr) + "，notcomplete）"
	} else if reason == harness.ReasonMaxTurns || reason == harness.ReasonTimeout {
		sum = "（reachtorunpredictcalculatelimit(" + string(reason) + ")，alreadywrap upwritebackfact" + progressSuffix(term, tr) + "；thissecondarynotextcharactersummary）"
	} else {
		hint := terminalReasonHint(reason)
		sum = "（notextcharactersummary，final state " + terminalReasonLabel(reason) + "：" + firstLine(hint, 80) + "）"
	}

	var b strings.Builder
	b.WriteString(sum)
	b.WriteString("\n\n")
	displayReason := terminalReasonLabel(reason)
	fmt.Fprintf(&b, "- **final state**: `%s` - %s\n", displayReason, terminalReasonHint(reason))
	if aborted {
		code, _, why, ok := AbortReason(ctx)
		if ok {
			fmt.Fprintf(&b, "- **inbreakreason** (`%s`): %s\n", code, why)
		} else {
			b.WriteString("- **inbreakreason**: unable togetget；cancelwaycancannopasspassed context.WithCancelCause additionaltoolnamereason\n")
		}
	}
	if term.Err != nil {
		fmt.Fprintf(&b, "- **底layererror**: `%v`\n", term.Err)
	}
	if aborted && strings.TrimSpace(term.Text) != "" {
		b.WriteString("- **cancelfrontalreadygenerateofsomeoutput**:\n\n")
		b.WriteString(term.Text)
		b.WriteString("\n\n")
	}
	if term.Turns > 0 {
		fmt.Fprintf(&b, "- **alreadyexecution**: %d roundmodelbackmerge\n", term.Turns)
	}
	if !tr.startedAt.IsZero() {
		fmt.Fprintf(&b, "- **thissecondaryrun耗when**: %s\n", roundDur(time.Since(tr.startedAt)))
	}
	if u := term.Usage; u.InputTokens+u.OutputTokens+u.CacheReadTokens+u.CacheWriteTokens > 0 {
		fmt.Fprintf(&b, "- **累count token**: input %d / output %d / bufferexistread %d / bufferexistwrite %d\n",
			u.InputTokens, u.OutputTokens, u.CacheReadTokens, u.CacheWriteTokens)
	}
	if tr.name == "" {
		b.WriteString("- **toolcall**: thissecondaryrunstillnosendoutputtoolcallthenend了\n")
	} else if tr.pending {
		fmt.Fprintf(&b, "- **inbreakwhencorrectinexecutionoftool**: `%s`（alreadyrun %s，**notreturnresult**）\n\n  ```json\n  %s\n  ```\n",
			tr.name, roundDur(time.Since(tr.at)), firstLine(tr.input, 300))
	} else {
		fmt.Fprintf(&b, "- **inbreakfrontmostafteronecounttool**: `%s`（alreadycorrectusuallyreturn）\n", tr.name)
	}
	return sum, b.String()
}

func terminalReasonLabel(reason harness.TerminalReason) string {
	if reason == "" {
		return "context_canceled"
	}
	return string(reason)
}

func terminalReasonHint(reason harness.TerminalReason) string {
	if hint := reasonHint[reason]; hint != "" {
		return hint
	}
	if reason == "" {
		return "runof context alreadycancel，but底layernogenerate Terminal event"
	}
	return "unknownfinal state；harness cancannew了 TerminalReason，pleasesupplement reasonHint"
}

func progressSuffix(term *harness.Terminal, tr *runTrace) string {
	var parts []string
	if term.Turns > 0 {
		parts = append(parts, fmt.Sprintf("%d round", term.Turns))
	}
	if !tr.startedAt.IsZero() {
		parts = append(parts, roundDur(time.Since(tr.startedAt)))
	}
	if len(parts) == 0 {
		return ""
	}
	return "，alreadyrun " + strings.Join(parts, " / ")
}

func roundDur(d time.Duration) string {
	switch {
	case d < time.Minute:
		return d.Round(100 * time.Millisecond).String()
	case d < time.Hour:
		return d.Round(time.Second).String()
	default:
		return d.Round(time.Minute).String()
	}
}
