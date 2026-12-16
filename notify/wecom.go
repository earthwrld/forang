package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// weComMarkdownLimit is企微群machinedeviceperson markdown content ofhardlimit（byte，noncharacter）。
// thisisallsixcountchannelheremost紧oflimit，alsois TruncateBytes existinofmainneedreason。
const weComMarkdownLimit = 4096

// weComChannel implemententerprise微信群machinedeviceperson。
//
// platformcharacteristic：
//   - onlyonepasspassed URL aboveof key 鉴权，notsupportadd签——so webhook addressthisbodythenisallcredential。
//   - markdown content limit 4096 **byte**，exceedlongwholeitemby拒（notistruncate）。intext 3 byte/character，
//     meaning味着bodyonlyhaveonethousandmultiplecharactercanwrite，mustcustomerendtruncate。
//   - limitflow 20 item/minute，samesamplerelycustomerendlimitflow兜住。
type weComChannel struct{}

func (weComChannel) Kind() string { return KindWeCom }

func (weComChannel) DefaultRatePerMin() int { return 20 }

// enterprise微信onlyhave Webhook oneplacecredential（URL aboveof key），anditnotsupportadd签——
// wholecountaddressthenisallcredential，nodo notoffieldneedneedcovercode。
func (weComChannel) SecretKeys() []string { return []string{"webhook"} }

// 企微onlyhave Webhook oneplacefield，itsinceiseyeofgroundalsoiscredential，thereforeno「changeaddressafter残keepofcredential」can言。
func (weComChannel) DestinationKeys() []string { return []string{"webhook"} }

func (weComChannel) Validate(cfg map[string]any) error {
	hook := cfgString(cfg, "webhook")
	if hook == "" {
		return errors.New("lack Webhook address")
	}
	if err := validateHTTPURL(hook); err != nil {
		return fmt.Errorf("Webhook addressinvalid: %w", err)
	}
	return nil
}

func (c weComChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	// summarybatchcancan很long（50 item × eachonerow + frontsuffix），4096 byte很allow易exceed。
	// truncateinthisheredoandnotisrelyplatformerror：by拒meaning味着thisonebatchfulllose，andtruncate至少sendreachfrontif干item。
	content, kept := markdownBody(m, weComMarkdownLimit)
	payload := map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]any{"content": content},
	}
	raw, err := doJSON(ctx, "POST", cfgString(cfg, "webhook"), nil, payload)
	if err != nil {
		return 0, err
	}
	var res struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return 0, fmt.Errorf("parseenterprise微信responsefailed: %w (%s)", err, snippet(raw))
	}
	if res.ErrCode != 0 {
		// 45009 isinterfacecallexceedpassedlimit——platformoflimitflowwindowsession滚move，exitavoidafterretryisvalidof，
		// soexplicitreturniscanretry。gotothishereinstructioncustomerend rate_per_min allocategetpassedat激enter，
		// retryonlyisfallback，truecorrectof修wayistunelowthischanneloflimitflowvalue。
		if res.ErrCode == 45009 {
			return 0, fmt.Errorf("enterprise微信limitflow %d: %s", res.ErrCode, res.ErrMsg)
		}
		// 93000 is webhook key invalid——permanentfailed，retrywill notself愈。
		return 0, Permanent(fmt.Errorf("enterprise微信returnerror %d: %s", res.ErrCode, res.ErrMsg))
	}
	return kept, nil
}
