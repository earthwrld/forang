package notify

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// feishuChannel implementFeishu（contain Lark）custommachinedeviceperson，gointeractivetypecard。
//
// platformcharacteristic：
//   - add签algorithmandDingTalk**notsame**，and极易writewrong，see feishuSign comment。
//   - andDingTalkonesampletobusinesserror塞in HTTP 200 of body here（code != 0）。
//   - card header support颜色template，useleveldo not映射allocate色，letpersoninmessagecolumntablehereone眼lookoutputstrictheavyjourneydegree。
type feishuChannel struct{}

func (feishuChannel) Kind() string { return KindFeishu }

// Feishucustommachinedeviceperson约 5 secondary/second，折merge 100 secondary/minute。
func (feishuChannel) DefaultRatePerMin() int { return 100 }

// Webhook address末segmenti.e.machinedevicepersononlyoneidentify，belongcredential。
func (feishuChannel) SecretKeys() []string { return []string{"webhook", "secret"} }

// samemanage：change Webhook addressmustfornewaddressheavynewtablestatesignaturekey。
func (feishuChannel) DestinationKeys() []string { return []string{"webhook"} }

func (feishuChannel) Validate(cfg map[string]any) error {
	hook := cfgString(cfg, "webhook")
	if hook == "" {
		return errors.New("lack Webhook address")
	}
	if err := validateHTTPURL(hook); err != nil {
		return fmt.Errorf("Webhook addressinvalid: %w", err)
	}
	return nil
}

func (c feishuChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	card, kept := feishuCard(m)
	payload := map[string]any{
		"msg_type": "interactive",
		"card":     card,
	}
	// add签parameterandmessagesamelayer，andonlyinconfiguration了 secret whenappear。
	if secret := cfgString(cfg, "secret"); secret != "" {
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		payload["timestamp"] = ts
		payload["sign"] = feishuSign(ts, secret)
	}
	raw, err := doJSON(ctx, "POST", cfgString(cfg, "webhook"), nil, payload)
	if err != nil {
		return 0, err
	}
	var res struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		// someversionofFeishu hook usethissetfieldname，oneandcompatible。
		StatusCode    int    `json:"StatusCode"`
		StatusMessage string `json:"StatusMessage"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return 0, fmt.Errorf("parseFeishuresponsefailed: %w (%s)", err, snippet(raw))
	}
	if res.Code != 0 {
		return 0, Permanent(fmt.Errorf("Feishureturnerror %d: %s", res.Code, res.Msg))
	}
	if res.StatusCode != 0 {
		return 0, Permanent(fmt.Errorf("Feishureturnerror %d: %s", res.StatusCode, res.StatusMessage))
	}
	return kept, nil
}

// feishuSign byFeishuofficialwayrulethencalculatesignature。
//
// thisherespecialallow易踩坑：officialwayexampleis
//
//	hmac.new(string_to_sign.encode(), digestmod=sha256)
//
// alsothenis **key = timestamp + "\n" + secret，message isempty**，andnotisstraight觉aboveof
// 「key=secret, message=stringToSign」——thatcorrectisDingTalkofalgorithm。two边algorithm刚好reversepassedcome，
// light着otherone家ofimplementwriteinevitablesignaturecheckfailed（report 19021）。
func feishuSign(timestamp, secret string) string {
	stringToSign := timestamp + "\n" + secret
	mac := hmac.New(sha256.New, []byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// feishuSeverityTemplate tovulnerabilityleveldo not映射tocard header allocate色template。
// unknownleveldo notuse grey——no need blue，免getand low 混淆。
func feishuSeverityTemplate(severity string) string {
	switch severity {
	case "critical":
		return "red"
	case "high":
		return "orange"
	case "medium":
		return "yellow"
	case "low":
		return "blue"
	default:
		return "grey"
	}
}

// feishuMaxCardBytes iscardcontentof保守limit。Feishuforcardhavebody积limit，exceed了wholeitemby拒；
// getonecountbrightshowlowatofficialwaylimitofvalue，to JSON packageinstallopen销alsocalculateentercome。
const feishuMaxCardBytes = 24000

// feishuCard constructbuildinteractivetypecard，returncardand**practicalwriteenterofentrycount**。
// kept ofuse途same markdownBody：onlyhavetruecorrectenter了cardofentryjustthisbymarkisalreadysendreach。
func feishuCard(m Message) (map[string]any, int) {
	elements := []any{}
	kept := 0
	if m.Batch {
		// firstbywholeitemhitpackageagainspellheaddepartment：headdepartmentneedwrite「thatremaining N itemwillinbelowoneitemmessagecontinue」，
		// N mustfrompracticalinstallbelowofitemcount。
		kept = packItemCount(m.Items, feishuMaxCardBytes, markdownReservedBytes, "", byteSize, func(it Item, idx int) string {
			return feishuBatchLine(it, idx+1)
		})
		items := m.Items[:kept]
		elements = append(elements, feishuMarkdownDiv(markdownBatchIntro(m, items, len(m.Items))))
		for i, it := range items {
			elements = append(elements, feishuMarkdownDiv(feishuBatchLine(it, i+1)))
		}
		if m.HomeURL != "" {
			elements = append(elements, feishuButton("inplatforminviewall", m.HomeURL))
		}
	} else if len(m.Items) > 0 {
		kept = 1
		it := m.Items[0]
		elements = append(elements, feishuMarkdownDiv(feishuItemLines(it)))
		if it.DetailURL != "" {
			elements = append(elements, feishuButton("viewdetails", it.DetailURL))
		}
	}

	card := map[string]any{
		"config":   map[string]any{"wide_screen_mode": true},
		"header":   map[string]any{"title": map[string]any{"tag": "plain_text", "content": markdownTitle(m)}},
		"elements": elements,
	}
	if len(m.Items) > 0 {
		card["header"].(map[string]any)["template"] = feishuSeverityTemplate(m.Items[0].Severity)
	}
	return card, kept
}

func feishuMarkdownDiv(content string) map[string]any {
	return map[string]any{"tag": "div", "text": map[string]any{"tag": "lark_md", "content": content}}
}

func feishuButton(label, url string) map[string]any {
	return map[string]any{
		"tag": "action",
		"actions": []any{map[string]any{
			"tag":  "button",
			"text": map[string]any{"tag": "lark_md", "content": label},
			"url":  url,
			"type": "primary",
		}},
	}
}

// feishuItemLines rendersinglecountvulnerabilityof lark_md body。
//
// lark_md and markdown issame族oftextthisformat，samesamplesessionparsechainconnectandstrongtune，sofromexternal
// offieldonelawpassed markdownText（singlerowtransform + convertmeaning）——elsethenoneitemvulnerabilitytitlethencanin
// Feishuherechangebecomecanclickofoutsidechain。
func feishuItemLines(it Item) string {
	out := fmt.Sprintf("**%s · %s**", SeverityLabel(it.Severity), markdownText(it.Title(), 0))
	if it.IsStatusChange() {
		out += fmt.Sprintf("\n**statuschange**：%s → %s",
			markdownText(StatusLabel(it.FromStatus), 0), markdownText(StatusLabel(it.ToStatus), 0))
	}
	if it.VulnClass != "" && it.VulnClass != it.Title() {
		out += fmt.Sprintf("\n**type**：%s", markdownText(it.VulnClass, 0))
	}
	if a := assetLine(it.Assets, maxAssetsShown); a != "" {
		out += fmt.Sprintf("\n**asset**：%s", markdownText(a, 0))
	}
	if it.Summary != "" {
		if s := markdownText(it.Summary, maxSummaryRunes); s != "" {
			out += fmt.Sprintf("\n**summary**：%s", s)
		}
	}
	return out
}

// feishuBatchLine rendersummarycardhereofoneitem。
func feishuBatchLine(it Item, index int) string {
	line := fmt.Sprintf("**%d. %s · %s**", index, SeverityLabel(it.Severity), markdownText(it.Title(), 0))
	if a := assetLine(it.Assets, maxAssetsShown); a != "" {
		line += " — " + markdownText(a, 0)
	}
	return line
}
