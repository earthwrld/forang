"use client";

// LLM retryconfigurationoftotaluseitem：fivelayerretryrespectiveof「secondarycount + interval」。
//
// fivelayerfrominsidetooutside：buildconnect(SDK) → emptyresponse(SDK) → same provider safefullwindow → roundinquire熔break → intentheavyrun。
// frontthreelayerfollow着endpointgo，soeachmodelconfigurationallcancoveragefullscopedefault；aftertwolayerisprocesslevelof，onlyhavefullscopeoneportion。
//
// allinputall遵循sameoneset「keepempty = notconfiguration」semantic，andafterend db.RetryRule onecause：
//   secondarycount   empty/0 = usebuilt-indefault | -1 = closethislayerretry | >0 = usethiscountsecondarycount
//   interval   empty/0 = usethislayeroriginalthisofpointcountexitavoid | >0 = changeusethiscountsolidset毫secondinterval

import * as React from "react";

import { Loader2Icon, SaveIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import type { LLMRetryOverride, LLMRetryPolicy, LLMRetryRule } from "@/lib/types";

export const ZERO_RULE: LLMRetryRule = { attempts: 0, interval_ms: 0 };
export const ZERO_OVERRIDE: LLMRetryOverride = {
  connect: ZERO_RULE,
  empty: ZERO_RULE,
  stream: ZERO_RULE,
};
const ZERO_POLICY: LLMRetryPolicy = {
  ...ZERO_OVERRIDE,
  breaker: ZERO_RULE,
  intent: ZERO_RULE,
};

type LayerMeta = {
  title: string;
  /** thislayerretryhappeninwhich、by谁execution */
  where: string;
  /** whatsampleoferrorsessiongotothislayer——toolbodytostatuscode，do notletperson猜 */
  trigger: string;
  /** longget像but【not】gothislayeroferror，省getfill了notreverseshouldstillbyisis bug */
  skips?: string;
  desc: string;
  attemptsLabel: string;
  /** secondarycountkeepemptywhenofdefaultvalue，useatoccupybit符 */
  defAttempts: number;
  /** intervalkeepemptywhenofdefaultstrategy，useatoccupybit符 */
  defInterval: string;
  /** secondarycountfill -1 ofcontainmeaning */
  offHint: string;
};

export const RETRY_LAYERS = {
  connect: {
    title: "buildconnectretry",
    where: "SDK · getto 200 offront",
    trigger:
      "connectnotaboveorstillnotgetto 200：connectionreset / readwritetimeout / DNS failedetcnetworklayererror，byand HTTP 408、429、500、502、503、504。",
    skips: "thatremainingstatuscode（400 / 401 / 403 / 404 / 413 / 422 etc）allisconfirmabilityreject，heavysendalsoonesamplefailed，directabove抛。",
    desc: "as isheavysendsameonecountrequest。flowone旦start（alreadythroughgetto 200），in途breakopenthennotreturnthislayer管了。",
    attemptsLabel: "retrysecondarycount",
    defAttempts: 3,
    defInterval: "0.5s→1s→2s pointcount（sealtop 8s）",
    offHint: "-1 = onesecondaryallnotretry，failed立刻above抛",
  },
  empty: {
    title: "emptyresponseretry",
    where: "SDK · only openai format",
    trigger:
      "HTTP 200、finish_reason iscorrectusually stop，butwholeitemresponseonecountcontentchunkallno——netcloseempty帧、thinkfieldlose帧、采samplehit嗝allsessionlongthissample。",
    skips: "because max_tokens truncateandnocontentofnotcalculate（thatneedrelytunehighoutputlimitresolve，heavysendonlysessionagain撞onesecondary）。",
    desc: "heavysendwholecount prompt，soinlongabovebelowtextabovecompare贵，secondarycountnot宜tobig。",
    attemptsLabel: "retrysecondarycount",
    defAttempts: 2,
    defInterval: "0.5s→1s→2s pointcount（sealtop 8s）",
    offHint: "-1 = emptyresponsedirectas isexchangeoutput",
  },
  stream: {
    title: "same provider safefullwindowretry",
    where: "thisitemeye · notdeliveroutputfront",
    trigger:
      "flowalreadythroughestablish（getto 200）ofafterjustoutputissue：connectionin途breakopen、supplyshould商 overloaded、flowinsideof 429 / 5xx errorevent——andonecount token allstillnotexchangetocallway。",
    skips:
      "foreheaddegree耗尽（402 / insufficient_quota，exchangetoroundinquireswitchconfiguration）、abovebelowtextpassedlong（413 / context length，exchangetocompress）、400 / 401 / 403 / 404 / 422 confirmabilityreject，allnotretry。",
    desc: "insameonecountconfigurationaboveheavyputsameonecountrequest。becauseisstillnotdeliveranyoutput，heavyputwill notrepeatmodeloutputortoolexecution。",
    attemptsLabel: "retrysecondarycount",
    defAttempts: 2,
    defInterval: "0.5s→1s pointcount（sealtop 4s）",
    offHint: "-1 = breakflowdirectexchangetooutsidelayerofintentheavyrun",
  },
  breaker: {
    title: "roundinquire熔break",
    where: "thisitemeye · processlevel，fullscopeoneportion",
    trigger:
      "瞬whenfailed（429、5xx、networkerror）continuous累countto阈valuewhen熔break；remainingforeheadnotsufficient（402）、keyinvalid（401 / 403）、modelnot existin（404）thisclassconfirmabilityfailednotlook阈value，firstsecondarythen熔break。",
    skips: "successonesecondaryi.e.clearzero，so偶尔抽风ofconfigurationwill notby慢慢攒to熔break。",
    desc: "熔breakafterenter冷yet，冷yetperiodinsideroundinquiredirectskippassedthiscountconfiguration。statusfalllibrary，heavystartnotlose。",
    attemptsLabel: "continuousfailedhow manysecondary熔break",
    defAttempts: 3,
    defInterval: "1min→5min→30min 梯degree",
    offHint: "-1 = 瞬whenfailed永not熔break（confirmabilityfailedstill熔break）",
  },
  intent: {
    title: "intentheavyrun",
    where: "thisitemeye · processlevel，fullscopeoneportion",
    trigger:
      "frontfacehow manylayerallnot兜住：worker by model_error receive场——insidelayerretryalluse尽，oroneflowalreadythroughstartdeliveroutputafterjustbreakdrop（thatwhenheavyputnotsafefull，onlycanwholeitemheavycome）。",
    skips: "foreheaddegree耗尽alreadythroughbyroundinquireswitchconfigurationprocess，notinthishereheavyrun；taskbypaused / 终止 / enterwrap upwhenimmediatelyletbit，notoccupyuseexitavoidwhentime。",
    desc: "wholeitemintentfromheadagainrunone遍。itismostoutsidelayer，onesecondaryheavyrunmeaning味着herefacehow manylayerofsecondarycountsessionagain乘one遍。",
    attemptsLabel: "heavyrunsecondarycount",
    defAttempts: 2,
    defInterval: "solidset 3s",
    offHint: "-1 = notheavyrun，thisintentdirectjudgeis blocked",
  },
} satisfies Record<string, LayerMeta>;

type LayerKey = keyof typeof RETRY_LAYERS;

/** 毫secondofpersonword，onlyuseatininputframebesidebackshow，免getcountzero。 */
function humanMs(ms: number) {
  if (!Number.isFinite(ms) || ms <= 0) return "";
  if (ms < 1000) return `${ms}ms`;
  if (ms < 60_000) return `${Number((ms / 1000).toFixed(2))}s`;
  return `${Number((ms / 60_000).toFixed(2))}min`;
}

/** receivecontrolcountcharacterinput：emptystring ↔ 0，intimestate（"-"、"1e"）as iskeepinthisground，nothit扰fatherlevel。 */
function NumField({
  id,
  value,
  onChange,
  placeholder,
  min,
}: {
  id: string;
  value: number;
  onChange: (n: number) => void;
  placeholder: string;
  min: number;
}) {
  const [text, setText] = React.useState(value === 0 ? "" : String(value));
  // fatherlevelswitch了onewholesetvalue（readtostrategy、switchconfiguration）whenfollowabove；selfself敲characterwhenwill notgotothishere，
  // becauseisthatwhen value alreadythroughetcatthisgroundtextthis parse afterofresult。
  React.useEffect(() => {
    const incoming = value === 0 ? "" : String(value);
    setText((cur) => (Number(cur || 0) === value ? cur : incoming));
  }, [value]);
  return (
    <Input
      id={id}
      type="number"
      min={min}
      className="w-28 shrink-0"
      value={text}
      placeholder={placeholder}
      onChange={(e) => {
        setText(e.target.value);
        const n = Number(e.target.value);
        onChange(e.target.value.trim() === "" || !Number.isFinite(n) ? 0 : Math.trunc(n));
      }}
    />
  );
}

/** onelayerretryoftwocount旋钮。idPrefix usecomeinsameonepageappearmultiplesecondarywhen保住 label of htmlFor。 */
export function RetryRuleFields({
  layer,
  idPrefix,
  value,
  onChange,
  compact,
}: {
  layer: LayerKey;
  idPrefix: string;
  value: LLMRetryRule;
  onChange: (r: LLMRetryRule) => void;
  /** true = configuration抽屉hereof紧凑version：省dropdisplayopeninstruction，onlykeep「whaterrorsessiongotothislayer」thisonesentence */
  compact?: boolean;
}) {
  const meta = RETRY_LAYERS[layer];
  const human = humanMs(value.interval_ms);
  return (
    <div className={compact ? "grid gap-2" : "grid gap-3 rounded-lg border p-3"}>
      <div className="grid gap-0.5">
        <div className="flex flex-wrap items-baseline gap-2">
          <Label className="text-sm">{meta.title}</Label>
          <span className="text-muted-foreground text-xs">{meta.where}</span>
        </div>
        {/* whichsomeerrorsessiongotothislayer，toolbodytostatuscode——fill了旋钮yetlooknotto效result，multiple半iserrorcompressrootnotfallinthislayer。 */}
        <p className="text-muted-foreground text-xs">
          <span className="font-medium text-foreground">trigger</span>：{meta.trigger}
        </p>
        {!compact && meta.skips && (
          <p className="text-muted-foreground text-xs">
            <span className="font-medium text-foreground">notgothislayer</span>：{meta.skips}
          </p>
        )}
        {!compact && <p className="text-muted-foreground text-xs">{meta.desc}</p>}
      </div>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
        <div className="flex items-center gap-2">
          <Label htmlFor={`${idPrefix}-${layer}-n`} className="text-muted-foreground text-xs">
            {meta.attemptsLabel}
          </Label>
          <NumField
            id={`${idPrefix}-${layer}-n`}
            min={-1}
            value={value.attempts}
            placeholder={`default ${meta.defAttempts}`}
            onChange={(n) => onChange({ ...value, attempts: n })}
          />
        </div>
        <div className="flex items-center gap-2">
          <Label htmlFor={`${idPrefix}-${layer}-ms`} className="text-muted-foreground text-xs">
            interval ms
          </Label>
          <NumField
            id={`${idPrefix}-${layer}-ms`}
            min={0}
            value={value.interval_ms}
            placeholder="defaultexitavoid"
            onChange={(n) => onChange({ ...value, interval_ms: n })}
          />
          <span className="text-muted-foreground text-xs">{human ? `solidset ${human}` : meta.defInterval}</span>
        </div>
      </div>
      {!compact && <p className="text-muted-foreground text-xs">keepempty = usedefault；{meta.offHint}。</p>}
    </div>
  );
}

/** modelconfiguration抽屉hereofthreelayercoverage（follow着endpointgoofthatthreelayer）。 */
export function ProfileRetryFields({
  value,
  onChange,
}: {
  value: LLMRetryOverride;
  onChange: (o: LLMRetryOverride) => void;
}) {
  return (
    <div className="grid gap-3 rounded-lg border p-3">
      <div className="grid gap-0.5">
        <Label className="text-sm">retrycoverage</Label>
        <p className="text-muted-foreground text-xs">
          onlyforthiscountconfigurationtake effect，coverage「retryandexitavoid」hereoffullscopedefault。eachframekeepempty = followrandomfullscope；secondarycountfill -1 = closedropthislayerretry；
          intervalfill了thenusesolidsetintervalgetgenerationpointcountexitavoid。熔breakandintentheavyrunisprocesslevelof，onlycaninfullscopethatpagetune。
        </p>
      </div>
      {(["connect", "empty", "stream"] as const).map((k) => (
        <div key={k} className="border-t pt-3 first:border-t-0 first:pt-0">
          <RetryRuleFields
            compact
            layer={k}
            idPrefix="pf"
            value={value[k]}
            onChange={(r) => onChange({ ...value, [k]: r })}
          />
        </div>
      ))}
    </div>
  );
}

/** 「retryandexitavoid」tab：fivelayeroffullscopedefaultvalue。 */
export function RetryPolicyPanel() {
  const [policy, setPolicy] = React.useState<LLMRetryPolicy>(ZERO_POLICY);
  const [loading, setLoading] = React.useState(true);
  const [saving, setSaving] = React.useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const p = await api.llmRetryPolicy();
      setPolicy({ ...ZERO_POLICY, ...p });
    } catch (e) {
      toast.error(`readretrystrategyfailed：${(e as Error).message}`);
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    void load();
  }, [load]);

  async function save() {
    if (saving) return;
    setSaving(true);
    try {
      // afterendsessionto越boundaryvalue夹backareatimeandbackpass，directusebackpassvaluerefresh，placeseei.e.placeexist。
      const saved = await api.saveLLMRetryPolicy(policy);
      setPolicy({ ...ZERO_POLICY, ...saved });
      toast.success("alreadysave，i.e.whentake effect（correctinrunofthisoneroundcallstilluseoldparameter）");
    } catch (e) {
      toast.error(`save failed：${(e as Error).message}`);
    } finally {
      setSaving(false);
    }
  }

  const set = (k: LayerKey) => (r: LLMRetryRule) => setPolicy((p) => ({ ...p, [k]: r }));

  if (loading) {
    return (
      <div className="flex items-center gap-2 rounded-lg border border-dashed p-10 text-muted-foreground text-sm">
        <Loader2Icon className="size-4 animate-spin" /> readretrystrategy…
      </div>
    );
  }

  return (
    <div className="grid gap-4">
      <div className="rounded-lg border bg-muted/30 p-3 text-muted-foreground text-xs leading-relaxed">
        onesecondarymodelcalloffailedsessionrelysecondarythroughpassedfivelayerretry，byinsidetooutside：
        <span className="text-foreground"> buildconnect → emptyresponse → same provider safefullwindow → roundinquire熔break → intentheavyrun</span>
        。insidelayeruse尽justroundtooutsidelayer，sosecondarycountis
        <span className="text-foreground">each other乘</span>
        of——toeachlayerallpullfull，onesecondary抖movecan烧drophow manytensecondaryrequest。
        allkeepemptyi.e.currentdefaultvalue，andnothispagewhenofrowiscompletefullonecause。frontthreelayercanbyineachmodelconfigurationheresinglealonecoverage。
      </div>

      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        {(Object.keys(RETRY_LAYERS) as LayerKey[]).map((k) => (
          <RetryRuleFields key={k} layer={k} idPrefix="gl" value={policy[k]} onChange={set(k)} />
        ))}
      </div>

      <div className="flex gap-2">
        <Button onClick={save} disabled={saving}>
          {saving ? <Loader2Icon className="animate-spin" /> : <SaveIcon />}
          save
        </Button>
        <Button variant="outline" onClick={() => setPolicy(ZERO_POLICY)} disabled={saving}>
          allrestoredefault
        </Button>
      </div>
    </div>
  );
}
