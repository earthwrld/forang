// channelfieldtableandconfigurationvalueofparsetool。
//
// andpagesplitopenisbecauseisthisoneportionis**data**andnotisviewimage：itdescriptioneachtypechannelhavewhichsomefield、
// respectivethisusewhatcontrolitem，byandtablesingletextthistoconfigurationvalue（JSON）ofdoubletowardsconvertswitch。
// singlealoneputonecountfileafter，newchannelonlyneedneedmovethishere，pagethisbodynotmustchange。
// channeltypeofshownameand简介。putinfrontendisbecauseisitonlyaffecttext案，afterendnotneedneedknow。
export const KIND_LABEL: Record<string, string> = {
  dingtalk: "DingTalk",
  feishu: "Feishu",
  wecom: "enterprise微信",
  webhook: "passuse Webhook",
  telegram: "Telegram",
  email: "邮item",
};

// eachchannelofconfigurationfielddefine。
//
// thishere刻meaningkeeponeportionfrontendfieldtable，andnotisletafterendbelowsend schema：afterendonly负责
// Validate（required/format），UI needneedofisclothscopeandcontrolitemtype，twooneclose注ofnotissameoneitem事。
// onlyoneof耦mergepointis secret_keys —— whichsomefieldthisrenderbecomepasswordframebyafterendtooutput，
// becauseisonlyhavechannelimplementselfselfclearwhichsomevaluecalculatecredential（enterprise微信ofwholecount Webhook theniscredential，
// andDingTalkofonlyisthatinonecount secret）。newchannelwhenthishere少onecountentryonlysessionlettablesinglechangeemptywhite，
// will notsilenterror（belowfaceof hasFields sessionprompt）。
export type FieldKind = "text" | "password" | "number" | "select" | "textarea" | "switch" | "kv" | "list";
export interface FieldDef {
  key: string;
  label: string;
  kind: FieldKind;
  placeholder?: string;
  help?: string;
  options?: { value: string; label: string }[];
}
export const CHANNEL_FIELDS: Record<string, FieldDef[]> = {
  dingtalk: [
    {
      key: "webhook",
      label: "Webhook address",
      kind: "text",
      placeholder: "https://oapi.dingtalk.com/robot/send?access_token=...",
    },
    {
      key: "secret",
      label: "add签key",
      kind: "password",
      help: "machinedevicepersonsafefullsettingsselect「add签」whenfillwrite；select「customclosekeyword」ornotopenstartsafefullsettingsthenkeepempty",
    },
  ],
  feishu: [
    {
      key: "webhook",
      label: "Webhook address",
      kind: "text",
      placeholder: "https://open.feishu.cn/open-apis/bot/v2/hook/...",
    },
    { key: "secret", label: "signaturecheckkey", kind: "password", help: "machinedevicepersonopenstart「signaturecheck」whenfillwrite，elsethenkeepempty" },
  ],
  wecom: [
    {
      key: "webhook",
      label: "Webhook address",
      kind: "text",
      placeholder: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...",
    },
  ],
  webhook: [
    { key: "url", label: "target URL", kind: "text", placeholder: "https://your-endpoint.example.com/hook" },
    {
      key: "method",
      label: "requestwayway",
      kind: "select",
      options: [
        { value: "POST", label: "POST（carryrequestbody）" },
        { value: "PUT", label: "PUT（carryrequestbody）" },
        { value: "PATCH", label: "PATCH（carryrequestbody）" },
        { value: "GET", label: "GET（notcarryrequestbody）" },
      ],
    },
    { key: "headers", label: "customrequesthead", kind: "kv", help: "eachrow KEY=VALUE，examplesuch as Authorization=Bearer xxx" },
    {
      key: "body_template",
      label: "requestbodytemplate",
      kind: "textarea",
      help:
        "keepemptyusebuilt-indefaulttemplate。variable：{{.Title}} {{.Batch}} {{.Count}} {{.HomeURL}} {{.SentAt}}，" +
        "byand range .Items belowof .Name/.VulnClass/.Severity/.Summary/.Assets/.DetailURL/.StatusLabel。" +
        "插entercharacterstringpleaseuse {{json .Xxx}} andnotis {{.Xxx}}，elsethentitlehereofintroducenumbersessionbreak JSON。",
    },
  ],
  telegram: [
    { key: "bot_token", label: "Bot Token", kind: "password", placeholder: "123456:ABC-DEF..." },
    { key: "chat_id", label: "Chat ID", kind: "text", placeholder: "-1001234567890" },
    {
      key: "base_url",
      label: "API address",
      kind: "text",
      placeholder: "https://api.telegram.org",
      help: "keepemptyuseofficialwayaddress；selfbuild Bot API reversegenerationwhenfillwrite",
    },
  ],
  email: [
    { key: "host", label: "SMTP servicedevice", kind: "text", placeholder: "smtp.example.com" },
    {
      key: "port",
      label: "port",
      kind: "number",
      placeholder: "587",
      help: "587 go STARTTLS；465 pleaseto「隐type TLS」open",
    },
    { key: "username", label: "account", kind: "text" },
    { key: "password", label: "password / authorizationcode", kind: "password" },
    { key: "from", label: "senditemperson", kind: "text", placeholder: "forang@example.com" },
    { key: "to", label: "receiveitemperson", kind: "list", help: "multipleaddressuse逗numberdivide隔" },
    { key: "tls", label: "隐type TLS", kind: "switch", help: "465 portopen；587 maintainclose（sessionautomatic STARTTLS）" },
  ],
};

export const SEVERITY_OPTIONS = [
  { value: "", label: "notlimit" },
  { value: "low", label: "lowdangerandbyabove" },
  { value: "medium", label: "indangerandbyabove" },
  { value: "high", label: "highdangerandbyabove" },
  { value: "critical", label: "onlystrictheavy" },
];

export type ChannelForm = {
  name: string;
  kind: string;
  mode: "realtime" | "digest";
  enabled: boolean;
  ratePerMin: string;
  config: Record<string, unknown>;
  minSeverity: string;
  includeText: string;
  excludeText: string;
  taskIDsText: string;
  assetIDsText: string;
  onStatusChange: boolean;
};

export const emptyForm = (kind: string): ChannelForm => ({
  name: "",
  kind,
  mode: "realtime",
  enabled: true,
  ratePerMin: "",
  config: {},
  minSeverity: "",
  includeText: "",
  excludeText: "",
  taskIDsText: "",
  assetIDsText: "",
  onStatusChange: false,
});

// parseKV parse「eachrow KEY=VALUE」oftextthisdomain。
export function parseKV(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const line of text.split("\n")) {
    const t = line.trim();
    if (!t) continue;
    const i = t.indexOf("=");
    if (i > 0) out[t.slice(0, i).trim()] = t.slice(i + 1).trim();
  }
  return out;
}
// parseIDs parse逗number/emptywhitedivide隔of id columntable。
export function parseIDs(text: string): number[] {
  return text
    .split(/[\s,，]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .map((s) => Number(s))
    .filter((n) => Number.isFinite(n) && n > 0);
}
// parseKeywords parserow/逗numberdivide隔ofclosekeywordcolumntable（vulnerabilitytypenamecancancontainemptyframe，sobyrowor逗numbercut）。
export function parseKeywords(text: string): string[] {
  return text
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}
