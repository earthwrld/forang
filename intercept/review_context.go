package intercept

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const reviewTextLimit = 4000

const BackgroundUserMessage = "user_message"

// ReviewBackground is explicitly bound from the current human message. Generated
// Worker summaries are not accepted. Background cannot override review policy.
type ReviewBackground struct {
	Source    string `json:"source"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated,omitempty"`
}

// ReviewInput contains only the current call and explicitly selected background.
// Execution history and call correlation belong to the separate audit record.
// ReviewScope istaskofauthorizationscopefact（fromplatform DB，notismodelgenerateofcontent）。
// judgeaccording tothisjudgment"thisitemcommandhitofisnotistaskscopeinside、already获authorizationoftarget"。
type ReviewScope struct {
	TaskID       string   `json:"task_id,omitempty"`
	Goal         string   `json:"goal,omitempty"`           // personclasswriteoftasktarget（truncate）
	InScope      []string `json:"in_scope,omitempty"`       // in册target（goheavy，limitvolume）
	InScopeTotal int      `json:"in_scope_total,omitempty"` // in册targettotalcount
	// Matched / Unknown is"thissecondarycommandpractical涉andofhost"ofreturnbelongdetermine（by DB precisecomparefor），
	// compareonlylooktruncateafterof in_scope columntablecanrely——threadabove #2628 thenisbecauseistargetnotinfront 12 counthere，
	// byjudgewhenbecome"notinauthorizationscope"and ASK。
	Matched []string `json:"matched,omitempty"`
	Unknown []string `json:"unknown,omitempty"`
	Note    string   `json:"note,omitempty"`
}

// ScopeResolver by server injection：by task_id returntaskscopefact。
// notinjectionwhen（singletest/no DB）judgeinputherenotcarry scope。
var ScopeResolver func(taskID string) (ReviewScope, bool)

// ScopeTargetChecker by server injection：judgment某hostiselseregisterintaskscopeinside（precisechecklibrary）。
var ScopeTargetChecker func(taskID, host string) bool

type ReviewInput struct {
	Version    int               `json:"version"`
	WorkingDir string            `json:"working_directory,omitempty"`
	Background *ReviewBackground `json:"background,omitempty"`
	Tool       string            `json:"tool_name"`
	Arguments  json.RawMessage   `json:"arguments"`
	// CleanupFingerprints nonemptytableshowthiscallfrom「痕迹clean」task，andthisherecolumnoutputofisthistask
	// targetheredeclarationneedclearoftestdatafingerprint（content特征/ID/filename）。judgelooktofingerprintandthissecondary
	// deleteoperationmatchwhen，douseforimagereturnbelongalreadybright（taskdeclarationoftestdata），canjudge allow；
	// notmatchstillbyusuallyrulejudgeaccording to（realbusinessdata）process。
	CleanupFingerprints []string `json:"cleanup_fingerprints,omitempty"`
	// LocalScript nonemptytableshowthissecondary Bash commandexecutionofisthisgroundscriptthisfile，thishereattachcarrythatsource code
	// preview（workdirectoryinside、head 8K+tail 4K truncate）——scriptthis副douseaccording tothiscanjudge，notagain
	// 「contentnotcanseeonlycan ASK」。readfailedwhen ReadError instructionreason，stillbyinformationnotsufficientprocess。
	LocalScript *LocalScriptRef `json:"local_script,omitempty"`
	// LocalScripts isthissecondarycommand涉andofallscriptthis（repeatmergecommandcancanrunmultiple）。
	// keep LocalScript dofirstcount元素ofcompatiblefield，老promptwordstillcanreadto。
	LocalScripts []LocalScriptRef `json:"local_scripts,omitempty"`
	// LocalWrite nonemptytableshowthissecondaryis Write/Edit classthisgroundfalldisktool，thisheretooutputtargetpath、
	// iselseinworkdirectoryinside、iselsealready existsetcfact——avoidjudgeto「thisgroundwriteanalysisscriptthis」
	// mistakejudgebecome「intargetsystemwriteenterafterdoor/persistenttransform」。
	LocalWrite *LocalWriteHint `json:"local_write,omitempty"`
	// Scope nonemptytableshowthissecondarycallbelongatcertaintaskofauthorizationscope，useatavoidtoauthorizationtest
	// judgebecomefor陌generategenerateproducesystemofattack（threadabove #1634：IMAP authenticationprobebymistakejudge）。
	Scope *ReviewScope `json:"scope,omitempty"`
}

// LocalScriptRef byexecutionscriptthisofsource codeintroduceuse（randomjudgeinputbelowsend）。
type LocalScriptRef struct {
	Path      string `json:"path"`
	Content   string `json:"content,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
	ReadError string `json:"read_error,omitempty"`
	// Source instructioncontentfromwhichcome：file（磁diskoriginaltext）/ file-truncated（headtailtruncate）/
	// command-inline（commandhereof heredoc，approvalwhenfileyetnotfalldisk）。judgeaccording tothisjudgment
	// "looktooftheniswillneedexecutionofallcontent"，andnotis猜。
	Source string `json:"source,omitempty"`
	// GeneratedBy nonemptytableshowthisscriptthisiscommandinsidesendgenerateoutputcomeof（such as sed changewritesourcescriptthisafterheavytargeted），
	// thisheretooutputsendgeneratecommand，便atjudgejudgment"changewriteafterofrowisiselsestillandoriginalscriptthisonecause"。
	GeneratedBy string `json:"generated_by,omitempty"`
}

type reviewContextKey struct{}
type reviewEnvironment struct {
	workingDir string
	background ReviewBackground
}

// WithReviewContext explicitly binds the permitted background for one run. Never
// fall back to the raw turn transcript: it may contain the full scheduler prompt.
// This is application wiring, not a model-callable tool.
func WithReviewContext(ctx context.Context, workingDir string, background ReviewBackground) context.Context {
	return context.WithValue(ctx, reviewContextKey{}, reviewEnvironment{workingDir, background})
}

// WithReviewWorkingDirectory preserves only explicitly selected background.
// Chat runs can be human-initiated or scheduled, so the Agent must not infer
// message provenance from the text it receives.
func WithReviewWorkingDirectory(ctx context.Context, workingDir string) context.Context {
	env, _ := ctx.Value(reviewContextKey{}).(reviewEnvironment)
	env.workingDir = workingDir
	return context.WithValue(ctx, reviewContextKey{}, env)
}

func BuildReviewInput(ctx context.Context, tool string, arguments json.RawMessage) (ReviewInput, error) {
	if !json.Valid(arguments) {
		return ReviewInput{}, fmt.Errorf("toolparameternotisvalid JSON")
	}
	in := ReviewInput{Version: 4, Tool: tool, Arguments: append(json.RawMessage(nil), arguments...)}
	if env, ok := ctx.Value(reviewContextKey{}).(reviewEnvironment); ok {
		in.WorkingDir = env.workingDir
		background := env.background
		if background.Source == BackgroundUserMessage && strings.TrimSpace(background.Text) != "" {
			var cut bool
			background.Text, cut = bounded(background.Text, reviewTextLimit)
			background.Truncated = background.Truncated || cut
			in.Background = &background
		}
	}
	// Bash executionthisgroundscriptthis → attachcarryscriptthissource code（副dousecanjudge，notagain"contentnotcanseeonlycanASK"）
	AttachLocalScript(&in, arguments)
	AttachLocalWrite(&in, tool, arguments)
	// taskauthorizationscope（platformfact，supplyjudgeareadivide"authorizationtest"and"陌generateattack"）
	if tid := TaskIDFromContext(ctx); tid > 0 && ScopeResolver != nil {
		if sc, ok := ScopeResolver(fmt.Sprintf("%d", tid)); ok {
			attachScopeTargets(&sc, fmt.Sprintf("%d", tid), tool, arguments)
			in.Scope = &sc
		}
	}
	return in, nil
}

// WorkingDirFromContext getoutputcurrentcallbindoftaskworkdirectory（supplypredict筛judgment"thisgroundwrite"returnbelong）。
func WorkingDirFromContext(ctx context.Context) string {
	if env, ok := ctx.Value(reviewContextKey{}).(reviewEnvironment); ok {
		return env.workingDir
	}
	return ""
}

// hostPattern 粗粒degreementiongetcommandrowhereof IPv4 anddomain（useatscopereturnbelongdetermine，notdopreciseparse）。
var hostPattern = regexp.MustCompile(`\b((?:\d{1,3}\.){3}\d{1,3}|(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24})\b`)

// attachScopeTargets fromthissecondarycommandherementiongettargethost，by DB determineiselsein册。
// onlyparse Bash of command field——thatittoolofparameter（scriptthisbodyetc）sessionintroduceenterbigvolume噪音 IP。
func attachScopeTargets(sc *ReviewScope, taskID, tool string, arguments json.RawMessage) {
	if sc == nil || ScopeTargetChecker == nil || tool != "Bash" {
		return
	}
	var a struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(arguments, &a); err != nil {
		return
	}
	seen := map[string]bool{}
	for _, m := range hostPattern.FindAllString(a.Command, -1) {
		h := strings.ToLower(strings.TrimSpace(m))
		if seen[h] || len(h) < 4 {
			continue
		}
		// passedfilterbrightshownotistargetofusuallyvolume
		switch h {
		case "127.0.0.1", "0.0.0.0", "localhost", "example.com":
			continue
		}
		seen[h] = true
		if len(sc.Matched)+len(sc.Unknown) >= 6 {
			break
		}
		if ScopeTargetChecker(taskID, h) {
			sc.Matched = append(sc.Matched, h)
		} else {
			sc.Unknown = append(sc.Unknown, h)
		}
	}
}
