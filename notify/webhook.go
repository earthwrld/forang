package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"text/template"
	"time"
)

// webhookChannel ispassuse Webhook 适allocatedevice：userselfset URL、wayway、requestheadand JSON template。
// itofexistinletthisfeaturenotmustis Slack / Mattermost / Discord / selfbuildsystemeachwriteonecountimplement——
// thatsomeplatformallcanbyonecountcanallocatetemplatecoverage。
type webhookChannel struct{}

func (webhookChannel) Kind() string { return KindWebhook }

// passuse Webhook noofficialwaylimit，return 0 tableshowdefaultnotlimitflow，byuseuseonebyforendcapabilityselfset。
func (webhookChannel) DefaultRatePerMin() int { return 0 }

// covercode url and headers：targetaddressthisbodyusuallycarry token，customheadherepassusuallyput着鉴权credential，
// twooneallsessionappearininterfacebackshowhere，soallneed挡。
// generationpriceiseditwhenif想changemovethatinonecounthead，needneedheavynewfillwholegrouphead（covercodevaluesessionbyexplainis「maintainoriginalvalue」）——
// thiscountget舍is刻meaningof：宁canmultiplefillonesecondary，alsonottocredentialbackshowtobrowsedevice。
func (webhookChannel) SecretKeys() []string { return []string{"url", "headers"} }

// eyeofgroundis url。change url whenmustheavynewtablestate headers —— elsethenoriginal Authorization head
// sessionbyas issendtonewaddress，thiscorrectiscovercodebypassofmainpath。
func (webhookChannel) DestinationKeys() []string { return []string{"url"} }

// webhookDefaultTemplate isnotfilltemplatewhenoffallbackrequestbody：onecountstraightwhiteof JSON structure，
// coverageabsolutelybigmultiplecount「receiveoneitem JSON enterlibrary」ofselfbuildreceiveend。
const webhookDefaultTemplate = `{
  "title": {{json .Title}},
  "batch": {{.Batch}},
  "count": {{.Count}},
  "items": [
{{- range $i, $it := .Items}}
{{- if $i}},{{end}}
    {
      "finding_id": {{$it.FindingID}},
      "name": {{json $it.Name}},
      "vulnclass": {{json $it.VulnClass}},
      "severity": {{json $it.Severity}},
      "summary": {{json $it.Summary}},
      "assets": {{json $it.Assets}},
      "detail_url": {{json $it.DetailURL}}
    }
{{- end}}
  ]
}`

// webhookTemplateData is暴露tousertemplateofabovebelowtext。
type webhookTemplateData struct {
	Title   string
	Batch   bool
	Count   int
	Items   []webhookItem
	HomeURL string
	// SentAt isthissecondarydeliverywhentime（RFC3339），supplyreceiveendrecord。
	SentAt string
}

type webhookItem struct {
	FindingID     int64
	Name          string
	VulnClass     string
	Severity      string
	SeverityLabel string
	Summary       string
	Assets        []string
	DetailURL     string
	FromStatus    string
	ToStatus      string
	// StatusLabel isstatuschangeofcanreaddescription，such as「pending → alreadyfixed」；nonstatuschangewhenisempty。
	StatusLabel string
}

func (webhookChannel) Validate(cfg map[string]any) error {
	raw := cfgString(cfg, "url")
	if raw == "" {
		return errors.New("lacktarget URL")
	}
	if err := validateHTTPURL(raw); err != nil {
		return fmt.Errorf("target URL invalid: %w", err)
	}
	if m := strings.ToUpper(cfgString(cfg, "method")); m != "" && m != http.MethodGet && m != http.MethodPost && m != http.MethodPut && m != http.MethodPatch {
		return fmt.Errorf("notsupportofwayway %s（canuse GET/POST/PUT/PATCH）", m)
	}
	if tpl := cfgString(cfg, "body_template"); tpl != "" {
		if _, err := parseWebhookTemplate(tpl); err != nil {
			return fmt.Errorf("requestbodytemplatelanguagewayerror: %w", err)
		}
	}
	return nil
}

func (c webhookChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	method := strings.ToUpper(cfgString(cfg, "method"))
	if method == "" {
		method = http.MethodPost
	}

	// GET notcarryrequestbody：tocontent塞enter query exceedoutputtemplatecapabilityscope，alsonot符merge GET semantic，
	// so GET only适merge「hiti.e.trigger钩sub」thisclassreceiveend。
	var payload any
	if method != http.MethodGet {
		body, err := renderWebhookBody(cfgString(cfg, "body_template"), m)
		if err != nil {
			return 0, Permanent(err)
		}
		// templaterenderoutputofischaracterstringformof JSON，thishereconvertbecome json.RawMessage as issendoutput，
		// avoidtwosecondaryconvertmeaningtouser精heartconstructbuildofstructuresetenteronecount JSON characterstringhere。
		if !json.Valid([]byte(body)) {
			return 0, Permanent(errors.New("requestbodytemplaterenderresultnotismergeway JSON"))
		}
		payload = json.RawMessage(body)
	}

	headers := cfgMap(cfg, "headers")
	if ct := cfgString(cfg, "content_type"); ct != "" {
		// allowcoverage，butputin headers ofaftershoulduse，保proofexplicitconfigurationexcellentfirst。
		if headers == nil {
			headers = map[string]string{}
		}
		headers["Content-Type"] = ct
	}
	if _, err := doJSON(ctx, method, cfgString(cfg, "url"), headers, payload); err != nil {
		return 0, err
	}
	// passuse Webhook nottruncatebody（receiveendisuserselfselfofservice，body积by body_template decideset），
	// thereforewholebatchallcalculatesendreach。
	return len(m.Items), nil
}

// renderWebhookBody useusertemplate（ordefaulttemplate）renderrequestbody。
func renderWebhookBody(tpl string, m Message) (string, error) {
	if strings.TrimSpace(tpl) == "" {
		tpl = webhookDefaultTemplate
	}
	t, err := parseWebhookTemplate(tpl)
	if err != nil {
		return "", fmt.Errorf("requestbodytemplatelanguagewayerror: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, newWebhookTemplateData(m)); err != nil {
		return "", fmt.Errorf("renderrequestbodytemplatefailed: %w", err)
	}
	return buf.String(), nil
}

// parseWebhookTemplate parsetemplate。
//
// missingkey=zero letlackloseof map keyrenderbecomezerovalueandnotiserror——butthisfileofabovebelowtextisstructurebody，
// mainneeddouseislet .Items isemptywhen range noterror。truecorrectneedneed防ofis .Items is nil。
func parseWebhookTemplate(tpl string) (*template.Template, error) {
	return template.New("body").Funcs(webhookTemplateFuncs).Option("missingkey=zero").Parse(tpl)
}

// webhookTemplateFuncs is暴露totemplateof辅助functioncount。
var webhookTemplateFuncs = template.FuncMap{
	// json toarbitraryvaluesequencecolumntransformbecome JSON。
	//
	// thiscountfunctioncountnotis锦above添花andismustneedof：省goit，useronlycanwrite {{.Title}} direct插value，
	// andvulnerabilitytitlehereonlyneedhaveintroducenumberorswitchrow，wholesegmentrequestbodythennotagainismergeway JSON——receiveendsession
	// 拒receive，anderrorinformationpoint to「JSON parsefailed」，completefullassociationnottoistitleherehavecountintroducenumber。
	"json": func(v any) (string, error) {
		raw, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(raw), nil
	},
	// jsons useatto JSON fragmentembedenterotheronesegment JSON characterstringvalueinsidedepartment（doonelayercharacterstringconvertmeaning）。
	"jsons": func(v any) (string, error) {
		raw, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		quoted, err := json.Marshal(string(raw))
		if err != nil {
			return "", err
		}
		// removeoutsidelayerintroducenumber：callwayselfselfdecidesetneednotneedaddintroducenumber。
		return string(quoted[1 : len(quoted)-1]), nil
	},
}

func newWebhookTemplateData(m Message) webhookTemplateData {
	d := webhookTemplateData{
		Title:   markdownTitle(m),
		Batch:   m.Batch,
		Count:   len(m.Items),
		HomeURL: m.HomeURL,
		SentAt:  time.Now().Format(time.RFC3339),
		Items:   make([]webhookItem, 0, len(m.Items)),
	}
	for _, it := range m.Items {
		wi := webhookItem{
			FindingID:     it.FindingID,
			Name:          it.Name,
			VulnClass:     it.VulnClass,
			Severity:      it.Severity,
			SeverityLabel: SeverityLabel(it.Severity),
			Summary:       it.Summary,
			Assets:        append([]string{}, it.Assets...),
			DetailURL:     it.DetailURL,
			FromStatus:    it.FromStatus,
			ToStatus:      it.ToStatus,
		}
		if it.IsStatusChange() {
			wi.StatusLabel = StatusLabel(it.FromStatus) + " → " + StatusLabel(it.ToStatus)
		}
		d.Items = append(d.Items, wi)
	}
	return d
}
