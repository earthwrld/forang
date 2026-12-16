// Package notify implementvulnerabilitydiscoveryof IM / 邮itempushchannel适allocatelayer。
//
// dividelayer：thispackageis**叶subpackage**，onlydependencystandardlibrary。itnotknowdatabase、notknow server。channelconfiguration
// by map[string]any passenter（forshould notification_channels.config thisone JSONB column），
// waitpushcontentby Message passenter。thissamplesplitopenof好placeis：signaturecalculate、UTF-8 truncate、passedfiltermatchthissome
// truecorrectallow易errorofgroundwaycanby脱离 PostgreSQL singletest，lodgemainonlyneedin server sidedoeditarrange。
//
// andsendagreement：Channel ofimplementmust**nostatus**。sameonecount Channel realexamplesessionbymultiplechannelconfiguration
// （甚至sameonechannelofmultiplemachinedevicepersonrealexample）andsendrepeatuse，allcredentialonelawfrom cfg parameterpassenter，
// notallowto webhook URL ofclassof东西bufferexistenterimplementitselfoffield。
package notify

// channeltypeidentify。getvaluesamewhenis notification_channels.kind ofmergewaycollectmerge，by server side
// whitenamesinglecheck（and findings.status samemanage，no need DB CHECK，way便aftercontinueaddchannel）。
const (
	KindDingTalk = "dingtalk" // DingTalkcustommachinedeviceperson
	KindFeishu   = "feishu"   // Feishu(contain Lark)custommachinedeviceperson
	KindWeCom    = "wecom"    // enterprise微信群machinedeviceperson
	KindWebhook  = "webhook"  // passuse Webhook：customwayway/head/JSON template
	KindTelegram = "telegram" // Telegram Bot API
	KindEmail    = "email"    // SMTP 邮item
)

// eventtype，forshould notification_events.kind。
const (
	EventFindingCreated       = "finding_created"
	EventFindingStatusChanged = "finding_status_changed"

	// EventApprovalPending waitmanualapprovalevent（interceptor HandleAsk generate）。
	// non finding event：Severity setempty → AtLeast putrow（min isemptyjustpasspassed，
	// channelifset了 min_severity sessionbyfilterdrop——thisisdocumentationtransformrowis：strictchannelonlyreceivevulnerability）。
	EventApprovalPending = "approval_pending"
)

// InitKind is config hereisemptyof kind offallbackvalue。
const InitKind = KindDingTalk

// severityRank tovulnerabilityleveldo not映射becomecancompareofsequencecount。unknownleveldo notreturn 0，thereforeany
// min_severity settingsallsessiontounknownleveldo not挡inoutsideface——exist疑whennotpush，avoidmistakereport刷屏。
var severityRank = map[string]int{
	"low":      1,
	"medium":   2,
	"high":     3,
	"critical": 4,
}

// SeverityRank returnleveldo notofsequencecount；unknownleveldo notreturn 0。
func SeverityRank(severity string) int { return severityRank[severity] }

// SeverityLabel returncarry emoji ofintextleveldo notname，useatmessagetitleandcardallocate色。
// unknownleveldo notas isbackshow，not臆build。
func SeverityLabel(severity string) string {
	switch severity {
	case "critical":
		return "🔴 strictheavy"
	case "high":
		return "🟠 highdanger"
	case "medium":
		return "🟡 indanger"
	case "low":
		return "🔵 lowdanger"
	default:
		return severity
	}
}

// StatusLabel toplacesetstatus翻译becomeintext，useatstatuschangemessage。
func StatusLabel(status string) string {
	switch status {
	case "pending":
		return "pending"
	case "in_progress":
		return "processing"
	case "confirmed":
		return "alreadyconfirm"
	case "resolved":
		return "processed"
	case "fixed":
		return "alreadyfixed"
	case "false_positive":
		return "mistakereport"
	case "ignored":
		return "ignore"
	case "duplicate":
		return "repeat"
	case "risk_accepted":
		return "风险connectreceive"
	default:
		return status
	}
}

// AtLeast judgment severity iselsereachto min threshold。min isemptytableshownotsetthreshold，onelawpasspassed。
// 注meaningunknown severity ofsequencecountis 0，sessionbyanynonempty min 拒drop（see severityRank comment）。
func AtLeast(severity, min string) bool {
	if min == "" {
		return true
	}
	return SeverityRank(severity) >= SeverityRank(min)
}
