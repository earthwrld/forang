package server

import (
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

// retrystrategyofserviceendparse，see docs/LLMretrysetcount.md。fivelayerhere：
//   - buildconnect / emptyresponse / same provider safefullwindow is「follow着endpointgo」of，each LLM configurationcanbycoverage
//     fullscopedefault（profile of某itemkeepemptytheninheritfullscope，fullscopealsonotallocatethenusebuilt-indefault）；
//   - 熔break / intentheavyrun isprocesslevelof，onlyhavefullscopeoneportion。
//
// fullscopestrategyreadonesecondary DB onerow settings，callpointallinlow频path（constructbuild provider、work wrap up、
// saveconfiguration），notvaluegetagainaddonelayerbufferexist；熔breakparameterisexampleoutside——itinfailedpathaboveeachsecondaryallneedread，so
// by applyRetryPolicy pushto Registry save。

// retryPolicy reads the global policy; a nil DB yields the zero policy (all
// layers on their built-in defaults).
func (s *Server) retryPolicy() db.LLMRetryPolicy {
	if s.m == nil || s.m.pg == nil {
		return db.LLMRetryPolicy{}
	}
	return s.m.pg.LLMRetryPolicy()
}

// resolveRetry layers one profile's override on top of the global policy and
// converts the result into the form agent.Config carries. Rules combine field by
// field, so a profile that only pins an interval still inherits the global count.
func resolveRetry(o db.RetryOverride, pol db.LLMRetryPolicy) agent.RetryConfig {
	connect := o.Connect.Or(pol.Connect)
	empty := o.Empty.Or(pol.Empty)
	stream := o.Stream.Or(pol.Stream)
	return agent.RetryConfig{
		// secondarycountinthisheremaintain「0=default / 负=close」oforiginalsemantic:SDK of MaxRetries /
		// EmptyResponseRetries andofcompletefullsameconstruct,exchangetoitselfselfparsei.e.can。
		ConnectAttempts: connect.Attempts, ConnectInterval: connect.Interval(),
		EmptyAttempts: empty.Attempts, EmptyInterval: empty.Interval(),
		StreamAttempts: stream.Attempts, StreamInterval: stream.Interval(),
	}
}

// applyProfileRetry fills cfg.Retry for a profile read from the DB.
func (s *Server) applyProfileRetry(cfg *agent.Config, p *db.LLMProfile) {
	if p == nil {
		return
	}
	cfg.Retry = resolveRetry(p.Retry, s.retryPolicy())
}

// 熔break(roundinquire冷yet)ofdefaultvalue,and llmpool built-inofonecause —— thishereonlyin「userallocate了value」whenjustcoverage。
// intentheavyrunofdefaultvaluesee engine.go of modelErrorRetries / modelErrorRetryBackoff。

// applyRetryPolicy pushes the process-wide layers of the policy into the objects
// that consume them on a hot path: the circuit-breaker registry. Called at
// startup and whenever the policy is saved.
func (s *Server) applyRetryPolicy() {
	pol := s.retryPolicy()
	if s.llmHealth != nil {
		s.llmHealth.SetPolicy(pol.Breaker.Attempts, pol.Breaker.Interval())
	}
}

// modelErrorRetryPolicy resolves the intent-level replay knobs (layer ⑤): how
// many times a model_error work is re-run and how long to back off between runs.
func (e *Engine) modelErrorRetryPolicy() (retries int, backoff time.Duration) {
	retries, backoff = modelErrorRetries, modelErrorRetryBackoff
	if e == nil || e.m == nil || e.m.pg == nil {
		return retries, backoff
	}
	rule := e.m.pg.LLMRetryPolicy().Intent
	if rule.Attempts != 0 {
		retries = max(rule.Attempts, 0)
	}
	if d := rule.Interval(); d > 0 {
		backoff = d
	}
	return retries, backoff
}

// emptyTurnNudgeLimit resolves how many empty-turn continuations one work may
// inject (see steerHooks.Stop). It deliberately reuses layer ②'s knob —— 「emptyresponse
// retrysecondarycount」:twooneissameoneitem事oftwotypehandsegment。SDK thatlayer管「onecountcontentchunkallno」，handsegmentisto
// sameonecountrequestas isheavysend;thishere管「onlyhavethink、sincenobodyalsonotool」，handsegmentisappendoneiteminstructionlet
// modelcarry着alreadyhavethinkconnect着do(as isheavysendforthistypebyabovebelowtextshapedecidesetofemptyconvertnomeaningmeaning)。judgeemptyport径
// notsameisbecauseis SDK by「haveno yield passedevent」is准，andthinkincreasevolumethisbodythenisevent——butuserallocate
// 「emptyresponseretryhow manysecondary」when想tablereachofis「modelnotproduceoutputreal质contentthenagaincomeonesecondary」，twolayertotaluseonecountsecondarycount
// justforgetabovethiscountheart智。
//
// readfullscopestrategyandnotiscertain profile ofcoverage:onecount run in途cancanbecausefailuretransferswitch profile，andthis
// iswholeitemintentoftotalvolume闸，notthisfollow着switchendpointandchange。semanticand SDK of emptyRetries() sameconstruct:
// 0 = default defaultEmptyTurnNudges;-1(负) = closeemptyconvertcontinuerun;>0 = usethisvalue。
func (e *Engine) emptyTurnNudgeLimit() int {
	if e == nil || e.m == nil || e.m.pg == nil {
		return defaultEmptyTurnNudges
	}
	switch n := e.m.pg.LLMRetryPolicy().Empty.Attempts; {
	case n == 0:
		return defaultEmptyTurnNudges
	case n < 0:
		return 0
	default:
		return n
	}
}
