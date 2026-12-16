package db

import (
	"encoding/json"
	"time"
)

// LLM retrystrategy：fivelayerretryof「secondarycount + interval」fullscopeconfiguration，see docs/LLMretrysetcount.md。
// existin settings tableofonecount JSON valuehere —— itiswholemachineoneportionofrunparameter，notvaluegetisitopenone张table；
// readgobuilt-indefaultfallback，sokeynot existin(fullnewlibrary/fromnotconfigurationpassed)whenrowisandwrite死usuallyvolumewhengenerationcompletefullonecause。

const settingLLMRetryPolicy = "llm_retry_policy"

// RetryRule is one layer's knob pair. The zero value means "unset":
//
//	Attempts   0 = usebuilt-indefaultsecondarycount; -1 = closethislayerretry; >0 = usethisvalue
//	IntervalMS 0 = usethislayeroriginalthisofintervalstrategy(passusuallyispointcountexitavoid); >0 = changeusesolidset毫secondinterval
//
// -1 is「explicitclosedrop」andnotis「0 secondary」，becauseis 0 alreadythroughby「notconfiguration」occupyuse了。
type RetryRule struct {
	Attempts   int `json:"attempts"`
	IntervalMS int `json:"interval_ms"`
}

// Interval returns the configured fixed interval, or 0 when unset (caller keeps
// its own default ladder).
func (r RetryRule) Interval() time.Duration {
	if r.IntervalMS <= 0 {
		return 0
	}
	return time.Duration(r.IntervalMS) * time.Millisecond
}

// Or returns the rule with each unset field filled in from fallback. Used to
// layer a profile override on top of the global policy field by field, so a
// profile that only pins the interval still inherits the global count.
func (r RetryRule) Or(fallback RetryRule) RetryRule {
	if r.Attempts == 0 {
		r.Attempts = fallback.Attempts
	}
	if r.IntervalMS == 0 {
		r.IntervalMS = fallback.IntervalMS
	}
	return r
}

// retry knob bounds. A count above the cap turns a blip into a token bonfire;
// an interval above an hour outlives any transient failure worth waiting out.
const (
	maxRetryAttempts   = 20
	maxRetryIntervalMS = 3600_000 // 1h
)

// Clamped returns the rule with out-of-range values pulled back into the sane
// band (attempts within [-1, 20], interval within [0, 1h]).
func (r RetryRule) Clamped() RetryRule {
	if r.Attempts < -1 {
		r.Attempts = -1
	}
	if r.Attempts > maxRetryAttempts {
		r.Attempts = maxRetryAttempts
	}
	if r.IntervalMS < 0 {
		r.IntervalMS = 0
	}
	if r.IntervalMS > maxRetryIntervalMS {
		r.IntervalMS = maxRetryIntervalMS
	}
	return r
}

// Clamped bounds a profile's override the same way the global policy is bounded,
// so a hand-crafted API payload can't land a value the CHECK constraint rejects.
func (o RetryOverride) Clamped() RetryOverride {
	o.Connect, o.Empty, o.Stream = o.Connect.Clamped(), o.Empty.Clamped(), o.Stream.Clamped()
	return o
}

// LLMRetryPolicy holds thefivelayer retry configuration. Connect/Empty/Stream are the
// per-request layers (a profile may override them, see LLMProfile.Retry);
// Breaker and Intent are process-wide by nature and live only here.
type LLMRetryPolicy struct {
	// Connect：SDK buildconnectretry(connectionreset/timeout/429/5xx，flowstartfront)。default 3 secondary、pointcountexitavoid。
	Connect RetryRule `json:"connect"`
	// Empty：SDK emptyresponseretry(completebutno content block，only openai format)。default 2 secondary、pointcountexitavoid。
	Empty RetryRule `json:"empty"`
	// Stream：same provider safefullwindowretry(notdeliveroutputfrontofbreakflowheavyput)。default 2 secondary、0.5s startpointcount(sealtop 4s)。
	Stream RetryRule `json:"stream"`
	// Breaker：roundinquire熔break。Attempts=continuoushow manysecondary瞬whenfailedtrigger熔break(default 3，-1=瞬whenfailednot熔break，
	// hardfailedsuch asremainingforeheadnotsufficient/keyinvalidstillimmediately熔break)；IntervalMS=solidset冷yetwhenlong(0=default 1/5/30min 梯degree)。
	Breaker RetryRule `json:"breaker"`
	// Intent：worker by model_error receive场afterofwholeitemintentheavyrun。default 2 secondary、solidset 3s。
	Intent RetryRule `json:"intent"`
}

// Clamped returns the policy with every rule clamped.
func (p LLMRetryPolicy) Clamped() LLMRetryPolicy {
	p.Connect, p.Empty, p.Stream = p.Connect.Clamped(), p.Empty.Clamped(), p.Stream.Clamped()
	p.Breaker, p.Intent = p.Breaker.Clamped(), p.Intent.Clamped()
	return p
}

// LLMRetryPolicy reads the global retry policy. A missing or unparseable value
// yields the zero policy — i.e. every layer on its built-in default.
func (d *DB) LLMRetryPolicy() LLMRetryPolicy {
	var p LLMRetryPolicy
	if d == nil {
		return p
	}
	raw, ok, err := d.GetSetting(settingLLMRetryPolicy)
	if err != nil || !ok || raw == "" {
		return p
	}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return LLMRetryPolicy{}
	}
	return p.Clamped()
}

// SetLLMRetryPolicy persists the global retry policy (values are clamped first).
func (d *DB) SetLLMRetryPolicy(p LLMRetryPolicy) error {
	raw, err := json.Marshal(p.Clamped())
	if err != nil {
		return err
	}
	return d.SetSetting(settingLLMRetryPolicy, string(raw))
}
