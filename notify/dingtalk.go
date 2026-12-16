package notify

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"
)

// dingTalkChannel implementDingTalkcustommachinedeviceperson。
//
// platformcharacteristic（decideset了thishereofimplementget舍）：
//   - singlemachinedevicepersonlimitflow 20 item/minute，exceedsendsessionbysilentdiscard（HTTP stillcancan 200），
//     solimitflowmustincustomerenddo，see DefaultRatePerMin。
//   - safefullsettingsthreeselectone：add签 / customclosekeyword / IP whitenamesingle。add签isonlyonenotdependency
//     messagecontentofsolution，soonlysupportadd签（alsosupportthreeoneallnotopenofnaked webhook）。
//   - success/failedallreturn HTTP 200，rely body hereof errcode areadivide——notcheck errcode
//     sessiontodeliveryfailedrecordbecomesuccess。
type dingTalkChannel struct{}

func (dingTalkChannel) Kind() string { return KindDingTalk }

func (dingTalkChannel) DefaultRatePerMin() int { return 20 }

// DingTalkof Webhook addressherecarry access_token，thisbodytheniscredential，thereforeoverallcovercode。
func (dingTalkChannel) SecretKeys() []string { return []string{"webhook", "secret"} }

// targetisDingTalkof Webhook addressthisbody；changeaddressmustsamewhenfornewaddressheavynewtablestateadd签key。
func (dingTalkChannel) DestinationKeys() []string { return []string{"webhook"} }

func (dingTalkChannel) Validate(cfg map[string]any) error {
	hook := cfgString(cfg, "webhook")
	if hook == "" {
		return errors.New("lack Webhook address")
	}
	if err := validateHTTPURL(hook); err != nil {
		return fmt.Errorf("Webhook addressinvalid: %w", err)
	}
	return nil
}

// Send deliveryonesecondarymessage。havebackchainandissingleitemwhenuse ActionCard（carrybutton），elsethenuse markdown。
func (c dingTalkChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	hook := cfgString(cfg, "webhook")
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	endpoint, err := dingTalkSignedURL(hook, cfgString(cfg, "secret"), time.Now())
	if err != nil {
		return 0, Permanent(err)
	}

	title := markdownTitle(m)
	// DingTalk markdown bodynoclarifybytelimit，butstilldolimitprotect，avoidevidencefieldexception膨胀。
	text, kept := markdownBody(m, 20000)

	var payload any
	if !m.Batch && len(m.Items) == 1 && m.Items[0].DetailURL != "" {
		payload = map[string]any{
			"msgtype": "actionCard",
			"actionCard": map[string]any{
				"title":          title,
				"text":           text,
				"btnOrientation": "0",
				"singleTitle":    "viewdetails",
				"singleURL":      m.Items[0].DetailURL,
			},
		}
	} else {
		payload = map[string]any{
			"msgtype":  "markdown",
			"markdown": map[string]any{"title": title, "text": text},
		}
	}

	raw, err := doJSON(ctx, "POST", endpoint, nil, payload)
	if err != nil {
		return 0, err
	}
	// DingTalktobusinesserror藏in 200 responsehere。
	var res struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return 0, fmt.Errorf("parseDingTalkresponsefailed: %w (%s)", err, snippet(raw))
	}
	if res.ErrCode != 0 {
		// 301000 issignaturecheckfailed、310000 isclosekeywordnotmatch——allisconfigurationerror，
		// retrywill notself愈。
		return 0, Permanent(fmt.Errorf("DingTalkreturnerror %d: %s", res.ErrCode, res.ErrMsg))
	}
	return kept, nil
}

// dingTalkSignedURL byofficialwayadd签rulethento webhook append timestamp and sign parameter。
//
// rulethen：wait签string = timestamp + "\n" + secret，HMAC-SHA256 of**keyalsois secret**，
// result base64 after URL encoding。timestamp is毫second。secret isemptywhenas isreturn，
// bysupportnotopenstartadd签ofmachinedeviceperson。
func dingTalkSignedURL(hook, secret string, now time.Time) (string, error) {
	if secret == "" {
		return hook, nil
	}
	ts := strconv.FormatInt(now.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "\n" + secret))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	u, err := url.Parse(hook)
	if err != nil {
		// not透pass err：url.Parse oferrortextthisherecarrycompleteaddress（contain access_token）。
		return "", fmt.Errorf("parse Webhook addressfailed: %s", redactRequestTarget(hook))
	}
	q := u.Query()
	q.Set("timestamp", ts)
	q.Set("sign", sign)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// validateHTTPURL checkaddresscanuse、protocolreceivesupport，andforcharacterface IP targetdointranetjudgment。
//
// twopoint讲究：
//
//  1. **errorinformationmust脱敏**。url.Parse selfselfreturnofis *url.Error，itof Error() carry
//     **completeoriginaladdress**，andthisfeaturethishow many家ofaddressherethenembed着credential（DingTalk access_token、
//     企微 key、Telegram of bot token、Feishu hook id）。oncethroughthisheredirect `return err`，
//     atis「addressformatnonway」thisitemerrorthentocredentialcarry了outputgo，flowtowardstestinterfaceof 400 response、
//     eachsecondarydeliveryfalllibraryof last_error、serviceendloganddeliveryhistoryinterface。
//
//  2. **characterface IP directjudgeintranet**，domainkeepto拨numberranksegmentjudge（blockInternalDial justisfinal
//     take effectpoint，alsocancoverage DNS heavybind）。thisheredoonesecondaryisis了letsaveconfigurationwhenthencangettoprompt，
//     andnotisetctofirstsecondarydeliveryfailed。
//
// limitprotocolisdefenseabilityof：file:///gopher:// ofclasssessionlet http.Client generatemeaning料ofoutsideof
// rowis（althoughalreadyby scheme check挡below，butnomanagebyputopenthiscountface）。
func validateHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("addressunable toparse（%s）", redactRequestTarget(raw))
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("onlysupport http/https，receiveto %q", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("lackhostname")
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && isBlockedDialIP(ip) && !allowLocalTargets() {
		return fmt.Errorf("rejectdeliverytothismachine/chainroutethisgroundaddress %s（such asconfirmneeddeliverytothismachineservice，settings %s=1）", ip, AllowLocalTargetsEnv)
	}
	return nil
}
