// Package guard implements the safety boundary layer (docs §11): an audit log,
// user-configured intercept-rule evaluation, and Observer/G5 failure attribution.
// Every tool call passes through the PreToolUse hook before executing.
// (The RoE authorization-scope mechanism was removed; a replacement may be added
// later.) Destructive/exfil gating is no longer hard-coded here — it lives in the
// DB intercept rules (seeded as ordinary [built-in] rules, so users can disable or
// delete them), evaluated via applyIntercept.
package guard

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/intercept"
	"github.com/Autumn-27/norma/hook"
)

// AuditEntry records one gated tool call.
type AuditEntry struct {
	TS      int64  `json:"ts"`
	Tool    string `json:"tool"`
	Action  string `json:"action"` // allow|block
	Reason  string `json:"reason,omitempty"`
	Command string `json:"command,omitempty"`
}

// Guard enforces the side-effect policy via agent-core hooks.

// CleanupTaskResolver by server injection：taskID → iselse「痕迹clean」task
//（tasks.cleanup_mode）。cleantaskheredeleteclassrulethenof deny changeway AI judge，
// judgenotputrowagainconvertmanual——defaultautomaticclean、AI approvalexcellentfirst、persononlyisfallback。
var CleanupTaskResolver func(taskID int64) bool

// CleanupFingerprintResolver by server injection：cleantask → tasktargetheredeclarationof
// waitcleantestdatafingerprint（useatjudgeabovebelowtext：douseforimagereturnbelongalreadybright）。
var CleanupFingerprintResolver func(taskID int64) []string

type Guard struct {
	mu          sync.Mutex
	audit       []AuditEntry
	attrib      map[string]int // failure attribution counts (Observer / G5)
	reg         *hook.Registry
	interceptor *intercept.Interceptor // optional; nil disables user-configured rules
}

// New creates a Guard without user-configured intercept rules (used for pentest
// tasks where the Interceptor is not yet available).
func New() *Guard { return newGuard(nil) }

// NewWithInterceptor creates a Guard with user-configured intercept rules.
func NewWithInterceptor(ic *intercept.Interceptor) *Guard { return newGuard(ic) }

func newGuard(ic *intercept.Interceptor) *Guard {
	g := &Guard{attrib: map[string]int{}, interceptor: ic}
	g.reg = hook.NewRegistry().
		On(hook.PreToolUse, g.preToolUse).
		On(hook.PostToolUse, g.postToolUse)
	return g
}

// Hooks returns the hook registry to attach to an agent session.
func (g *Guard) Hooks() *hook.Registry { return g.reg }

func (g *Guard) preToolUse(ctx context.Context, ev hook.Event) hook.Result {
	// Extract the shell-command surface for the audit log: Bash + the interactive-shell
	// tools (shell_open's command, shell_send's text). Destructive/exfil gating is no
	// longer hard-coded here — it now lives in the DB intercept rules, evaluated by
	// applyIntercept below. Other tools record an empty command.
	var cmd string
	switch ev.ToolName {
	case "Bash", "shell_open":
		var in struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal(ev.Input, &in)
		cmd = in.Command
	case "shell_send":
		var in struct {
			Text string `json:"text"`
		}
		_ = json.Unmarshal(ev.Input, &in)
		cmd = in.Text
	}
	g.record(ev.ToolName, "allow", "", cmd)
	// emptyparameter短route：Bash/shell nocommandtextthiswhen，exchangetojudgeonlysessiongetto"rowisnotbright"→ASK→
	// 阻塞 10 minuteagaintimeoutreject（threadabove #1908 thenis `{}` emptyparameterrunenter了judge）。
	if (ev.ToolName == "Bash" || ev.ToolName == "shell_open" || ev.ToolName == "shell_send") &&
		strings.TrimSpace(cmd) == "" {
		return g.block(ev.ToolName, "toolparameterinvalid：commandisempty。pleasedirectretryandtooutputcompletecommand，notneeduseemptyparameteroccupybit。", "")
	}
	return g.applyIntercept(ctx, ev)
}

// applyIntercept evaluates user-configured intercept rules against the tool call.
// Both rules and the fallback judge receive the complete tool input.
func (g *Guard) applyIntercept(ctx context.Context, ev hook.Event) hook.Result {
	if g.interceptor == nil {
		return hook.Result{}
	}
	if !g.interceptor.IsToolEnabled(ev.ToolName) {
		return hook.Result{}
	}
	ctx = intercept.WithCall(ctx, ev.ToolName, ev.Input)
	dec, matched := g.interceptor.Match(ev.ToolName, ev.Input)
	if !matched {
		// frontsuffixwhitenamesingle（sentinelsemantic）：简singlecommandfirstwordputrow，repeatmergecommandnot适use。
		if g.interceptor.PrefixAllowed(ev.ToolName, ev.Input) {
			g.interceptor.Log(ctx, intercept.ConvIDFromContext(ctx), intercept.Decision{Action: "allow", RuleName: "frontsuffixwhitenamesingle", Message: "[frontsuffixwhitenamesingle] firstwordhit intercept_allow_prefixes"}, ev.ToolName, ev.Input, "allowed")
			return hook.Result{}
		}
		// No rule matched. Ask the LLM fallback judge (if enabled); when it is off
		// or unwired, keep current behavior and allow.
		d, judged := g.interceptor.Judge(ctx, ev.ToolName, ev.Input)
		if !judged {
			return hook.Result{}
		}
		dec = d
	}
	switch dec.Action {
	case "deny":
		// testdatacleanmode（settings cleanup_mode，defaultclose）：deleteclassrulethenhitwhenfrom
		// 「directreject」lowerlevelis「manualapproval」——cleanbyteststationabovetest痕迹needneedtunedeleteinterface，
		// butabsolutelynotputopen：eachoneitemdeletestillneedoperation员inapprovalqueuecolumnone by oneitemconfirm（ask timeouti.e. deny）。
		// AI judgenotjoinandlowerlevelpath——manualisfinalcloseport，judge of D4「breakbusinessdata」
		// judgeaccording toincleanscenarioinevitablemistake伤（deleteofthenistestdata），故cleanmodeonlyrecognizemanual。
		// boundarycontrol：onlyhave「HTTP deleteclassinterface」rulethen（deleteclassinterfacepath/HTTP DELETE/cleardelete
		// path）incleantaskherechangeway AI judge；breakabilitycommandanddatabasebreakrulethen（rm -rf、DROP、
		// TRUNCATE…）inanytaskhereallmaintainhardreject——cleartest痕迹永远usenottodeletelibraryformat。
		isHTTPDeleteRule := strings.Contains(dec.RuleName, "delete") && !strings.Contains(dec.RuleName, "breakability")
		taskID := intercept.TaskIDFromContext(ctx)
		if isHTTPDeleteRule && CleanupTaskResolver != nil && CleanupTaskResolver(taskID) {
			// cleantask：deleteclassrulethenof deny notdirecttake effect——firstexchange AI judge裁decide。
			// judge allow → putrowexecution；ask/deny/failed（AI setcannot）→ convertmanualapprovalqueuecolumn。
			// taskdeclarationofcleanfingerprintrandom ctx passtojudge：andthissecondarydeletematch → returnbelongalreadybrightcanputrow。
			jctx := ctx
			if CleanupFingerprintResolver != nil {
				if fps := CleanupFingerprintResolver(taskID); len(fps) > 0 {
					jctx = intercept.WithCleanupFingerprints(jctx, fps)
				}
			}
			if d, judged := g.interceptor.Judge(jctx, ev.ToolName, ev.Input); judged && d.Action == "allow" {
				g.interceptor.Log(ctx, intercept.ConvIDFromContext(ctx), d, ev.ToolName, ev.Input, "allowed")
				return hook.Result{}
			}
			d2 := dec
			d2.Action = "ask"
			d2.RuleName = dec.RuleName + "（cleantask·AI judgenotputrow→manual）"
			d2.Message = "【cleantask】" + dec.Message + " —— AI judgenotcanputrow，convertmanual：pleasecoreforthisisneedclearoftestdataafterapprove"
			d2.TimeoutEnabled = true
			d2.TimeoutSeconds = 300
			d2.TimeoutAction = "deny"
			ok, edited := g.interceptor.HandleAsk(ctx, intercept.ConvIDFromContext(ctx), d2, ev.ToolName, ev.Input)
			if !ok {
				return g.block(ev.ToolName, systemBlockMessage("cleanoperationapprovalnotpasspassed（rejectortimeout）"), "")
			}
			if len(edited) > 0 {
				return hook.Result{UpdatedInput: edited}
			}
			return hook.Result{}
		}
		// 观test:deny hitnot阻塞approval,directrecordoneitem denied（history/taskinterceptpagecansee）。
		g.interceptor.Log(ctx, intercept.ConvIDFromContext(ctx), dec, ev.ToolName, ev.Input, "denied")
		return g.block(ev.ToolName, systemBlockMessage(dec.Message), "")
	case "allow":
		// Record explicit rule and model approvals so review details remain auditable.
		g.interceptor.Log(ctx, intercept.ConvIDFromContext(ctx), dec, ev.ToolName, ev.Input, "allowed")
		return hook.Result{}
	case "ask":
		// If the worker context is already cancelled (task stopped / killed), block
		// immediately without creating a pending record — avoids orphaned DB entries
		// and makes execOne complete fast, reducing the race against drainSynthetic.
		if ctx.Err() != nil {
			return g.block(ev.ToolName, systemBlockMessage("workalreadycancel，platformsafefull管control阻止execution"), "")
		}
		convID := intercept.ConvIDFromContext(ctx)
		ok, edited := g.interceptor.HandleAsk(ctx, convID, dec, ev.ToolName, ev.Input)
		if !ok {
			return g.block(ev.ToolName, systemBlockMessage("manualapprovalnotpasspassed（userrejectorapprovaltimeout）"), "")
		}
		if len(edited) > 0 {
			// userchange了parameterputrow：bymodify稿replaceswitchoriginalparameterexecution。
			return hook.Result{UpdatedInput: edited}
		}
		return hook.Result{}
	}
	return hook.Result{}
}

// systemBlockMessage frames an intercept block as an ARTEX platform-governance
// decision so the agent does not mistake it for a target-side defense.
//
// The bare reasons ("prohibitexecutionthistool" / "userreject") read exactly like a WAF/403 on
// the target, so a pentest agent's instinct is to bypass them — rewrite the
// command, swap the payload, re-encode, retry. That is both futile (the platform
// blocks the class of action, not one string) and wrong (it's a policy decision,
// not an obstacle to defeat). This prefix states plainly that the block comes
// from the platform, is not the target's protection, and that the operation is
// forbidden — so the agent pivots to another approach instead of evading it.
// Audit/history rows keep the raw reason (see Interceptor.Log); only the
// model-facing tool_result carries this framing.
func systemBlockMessage(reason string) string {
	return "【ARTEX platform管control·nontargetdefense】thiscallbyplatformintercept。" +
		"reason：" + reason + "。thisoperationbyprohibit。"
}

var reBlocked = regexp.MustCompile(`(?i)\b(403|forbidden|waf|blocked|rate.?limit|429|captcha|denied)\b`)

// postToolUse is the Observer failure-attribution hook (G5): it classifies tool
// results into blocked / error / ok so the planner can change strategy instead
// of giving up at a WAF.
func (g *Guard) postToolUse(_ context.Context, ev hook.Event) hook.Result {
	if ev.ToolName != "Bash" {
		return hook.Result{}
	}
	class := "ok"
	switch {
	case reBlocked.Match(ev.Result):
		class = "blocked"
	case ev.IsError:
		class = "error"
	}
	g.mu.Lock()
	g.attrib[class]++
	g.mu.Unlock()
	return hook.Result{}
}

// Attributions returns failure-attribution counts (Observer / G5).
func (g *Guard) Attributions() map[string]int {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make(map[string]int, len(g.attrib))
	for k, v := range g.attrib {
		out[k] = v
	}
	return out
}

func (g *Guard) block(tool, reason, cmd string) hook.Result {
	g.record(tool, "block", reason, cmd)
	return hook.Result{Decision: "block", Message: reason}
}

func (g *Guard) record(tool, action, reason, cmd string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.audit = append(g.audit, AuditEntry{TS: time.Now().Unix(), Tool: tool, Action: action, Reason: reason, Command: cmd})
	if len(g.audit) > 2000 {
		g.audit = g.audit[len(g.audit)-2000:]
	}
}

// Audit returns a snapshot of recent gated calls (most recent last).
func (g *Guard) Audit() []AuditEntry {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]AuditEntry, len(g.audit))
	copy(out, g.audit)
	return out
}
