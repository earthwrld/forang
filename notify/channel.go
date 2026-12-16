package notify

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Channel isonecountpassknowchannelof适allocatedevice。implementmust**nostatus**：sameonecountrealexamplesessionbymultiplechannel
// configurationandsendrepeatuse，credentialonelawfrom cfg parameterpassenter。
type Channel interface {
	// Kind returnchanneltypeidentify，须andregistertableofkeyonecause。
	Kind() string
	// Validate insaveconfigurationwhencall，checkrequiredfieldandformat。returnoferrorsessiondirectshowto
	// configurationone，sotext案needinstruction「lackwhichcountfield」andnotis泛泛of「configurationinvalid」。
	Validate(cfg map[string]any) error
	// Send deliveryonesecondarymessage，return**practicalsendreachofentrycount**anderror。
	//
	// iswhatneedreturnitemcount：eachplatformallhavemessagelengthlimit，summarymessageinstallnotbelowwholebatchwhensessionbytruncate。
	// ifcallwaynoitemitemtowholebatchmarkisalreadysendreach，by截dropofthatsomeentrythen消lose了——messageherelooknotto、
	// deliveryhistoryherealsoshowsuccess，noanygroundwaycandiscoveryvulnerabilityfromnotsendoutput。return kept after，
	// callwayonlymarkfront kept item，thatremainingkeepwaitbelowonebatch。
	//
	// returnerrortableshowdeliveryfailed，thatin *PermanentError tableshownotthisretry。
	// failedwhen kept nomeaningmeaning，callwayshouldignoreit。
	Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
	// DefaultRatePerMin returnthischannelofficialwaysuggestionofeachminutedeliverylimit，doiscreatechannelrealexample
	// whenofdefaultlimitflowvalue。return 0 tableshownoalreadyknowlimit。
	DefaultRatePerMin() int
	// SecretKeys returnthischannelconfigurationherebelongatcredentialofkeyname。API backshowwhenthissomekeyofvaluesessionbycovercode，
	// updatewhenreceivetocovercodevaluethenkeeplibraryinoforiginalvalue。onlyhaveimplementselfselfclearwhichsomefieldcalculatecredential
	// （enterprise微信ofwholecount Webhook addresstheniscredential，andDingTalkofonlyisthatinof secret），
	// sothiscountknowledgemustbychannelmentionsupply，cannotbyabovelayer猜test。
	SecretKeys() []string
	// DestinationKeys returnthischannelconfigurationheredecideset「messagesend往whichhere」ofkeyname。
	//
	// and SecretKeys onesampleissafefulleach othercloseof东西：targetaddressandcredentialistwosetstandalonefield，
	// ifallow「onlychangeaddress、credentialas iskeep」，anycanchangechannelconfigurationofpersonallcantolibraryhereoftruecredential
	// sendtoselfselfcontrolofservicedevice，channelconfigurationofcovercodethencompletefulllosegomeaningmeaning。
	// 详see PrepareConfigUpdate。
	DestinationKeys() []string
}

// registry ischannelregistertable。刻meaninguseexplicitcharacterfacevolumeandnotis init() selfregister：thissample「havewhichsomechannel」
// inonecountgroundwaythencanlookfull，andnewchannelsessionincompileperiod暴露遗漏，andnotisrelyrunwhen副douse。
var registry = map[string]Channel{
	KindDingTalk: dingTalkChannel{},
	KindFeishu:   feishuChannel{},
	KindWeCom:    weComChannel{},
	KindWebhook:  webhookChannel{},
	KindTelegram: telegramChannel{},
	KindEmail:    emailChannel{},
}

// Get bytypegetchannelimplement。
func Get(kind string) (Channel, bool) {
	c, ok := registry[kind]
	return c, ok
}

// ValidKind report kind iselseisreceivesupportofchanneltype。
func ValidKind(kind string) bool {
	_, ok := registry[kind]
	return ok
}

// Kinds returnallreceivesupportofchanneltype，bycharacterclassicsequencearrangecolumn（supply UI belowpullstablesetshow）。
func Kinds() []string {
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// PermanentError markonecountnotthisretryofdeliveryfailed：credentialerror、targetreject、requestbodynonwayetc。
// retryonlyfor瞬whenfailure（network抖move、limitflow、forend 5xx）havemeaningmeaning；forpermanentfailedreverserepeatexitavoidretry
// sincewill notsuccess，又sessiontotruecorrectoferror刷notinretryloghere。
type PermanentError struct{ Err error }

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

// Permanent to err markispermanentfailed。err is nil whenreturn nil，
// way便writebecome `return Permanent(someCheck())`。
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &PermanentError{Err: err}
}

// IsPermanent report err chainaboveiselsecarryhavepermanentfailedmark。
func IsPermanent(err error) bool {
	var pe *PermanentError
	return errors.As(err, &pe)
}

// ---- configurationreadhelper ----
//
// channelconfigurationfromdatabaseof JSONB column，through encoding/json reversesequencecolumntransformafteris map[string]any，
// countvalueonelawis float64、countgroupis []any。belowfacethissome helper systemonethislayerconvertswitch，andallow忍user
// in UI herekeepemptyguidecauseoftype偏差（such astoportfillbecomecharacterstring）。

// cfgString getcharacterstringconfigurationitem，frontafteremptywhiteonelaw裁drop——fromnetpagetablesinglecopy粘贴很allow易carryabove。
func cfgString(cfg map[string]any, key string) string {
	v, ok := cfg[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

// cfgInt getwholecountconfigurationitem，compatible float64（JSON default）andcharacterstringtwotypesource。
func cfgInt(cfg map[string]any, key string) int {
	switch v := cfg[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0
		}
		return n
	default:
		return 0
	}
}

// cfgBool getcloth尔configurationitem，compatiblecharacterstring "true"/"1"。
func cfgBool(cfg map[string]any, key string) bool {
	switch v := cfg[key].(type) {
	case bool:
		return v
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "true" || s == "1" || s == "yes"
	default:
		return false
	}
}

// cfgStrings getcharacterstringcountgroupconfigurationitem，automatic裁emptywhiteanddiscardemptystring。
func cfgStrings(cfg map[string]any, key string) []string {
	raw, ok := cfg[key].([]any)
	if !ok {
		// alsoconnectreceivesinglecountcharacterstring，way便onlyhaveonecountvaluewhenoftablesinglesubmit。
		if s := cfgString(cfg, key); s != "" {
			return []string{s}
		}
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// cfgMap getcharacterstring映射configurationitem（such ascustom HTTP head），keyvalueall裁emptywhite，discardemptykey。
func cfgMap(cfg map[string]any, key string) map[string]string {
	raw, ok := cfg[key].(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		s, ok := v.(string)
		if !ok {
			continue
		}
		out[k] = s
	}
	return out
}
