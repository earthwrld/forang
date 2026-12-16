"use client";

// platformcollectbecomesettings卡（sentinelportbatch）：assetsurveying（FOFA/Quake/Hunter）、Webhook passknow、
// Tavily number池、interceptfrontsuffixwhitenamesingle。allstandaloneload，互not阻塞。
import * as React from "react";

import { FlaskConicalIcon, GlobeIcon, BellRingIcon, KeySquareIcon, ShieldCheckIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { api } from "@/lib/api";
import type { SurveyPlatform, TavilyKeyRow } from "@/lib/types";

const PLATFORMS: [string, string][] = [["fofa", "FOFA"], ["quake", "360 Quake"], ["hunter", "奇safe信 Hunter"]];

function SurveyCard() {
  const [cfg, setCfg] = React.useState<Record<string, SurveyPlatform>>({});
  const [keys, setKeys] = React.useState<Record<string, string>>({});
  const [bases, setBases] = React.useState<Record<string, string>>({});
  const [testing, setTesting] = React.useState("");

  const load = React.useCallback(() => {
    api.surveyConfig().then((r) => {
      setCfg(r);
      const k: Record<string, string> = {};
      const b: Record<string, string> = {};
      for (const [p] of PLATFORMS) {
        k[p] = "";
        b[p] = r[p]?.base_url ?? "";
      }
      setKeys(k);
      setBases(b);
    }).catch(() => undefined);
  }, []);
  React.useEffect(() => { load(); }, [load]);

  const save = (p: string, enabled: boolean) => {
    api.surveySet(p, { enabled, key: keys[p] || undefined, base_url: bases[p] ?? "" })
      .then((v) => { setCfg((c) => ({ ...c, [p]: v })); setKeys((k) => ({ ...k, [p]: "" })); toast.success(`alreadysave ${p}（saveafterautomaticverify）`); })
      .catch((e) => toast.error(e.message));
  };
  const test = (p: string) => {
    setTesting(p);
    api.surveyTest(p, keys[p] ?? "", bases[p] ?? "").then((r) => {
      if (r.ok) toast.success(`${p} verifypasspassed：${r.quota}`);
      else toast.error(`${p} verifyfailed：${r.error}`);
      load();
    }).catch((e) => toast.error(e.message)).finally(() => setTesting(""));
  };

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><GlobeIcon className="size-4" />assetsurveying</CardTitle>
        <CardDescription>
          FOFA / 360 Quake / 奇safe信 Hunter publicnetsurveying。onlyhave「alreadyenable + alreadyallocate Key + verifypasspassed」ofplatformjustsessionfor agent mount fofa_search / quake_search / hunter_search tool；checkinquireoriginalresponsefall evidence/survey/，flow水containfailed（failedalso耗foreheaddegree）。BaseURL canfillreversegenerationfrontsuffix。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {PLATFORMS.map(([p, label]) => {
          const c = cfg[p];
          return (
            <div key={p} className="rounded-md border p-3">
              <div className="mb-2 flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-medium">
                  {label}
                  {c && <span className={`text-xs ${c.usable ? "text-green-600" : "text-muted-foreground"}`}>
                    {c.usable ? `canuse · ${c.status_quota || "alreadyverify"}` : c.has_key ? (c.status_ok ? "alreadyverify（notenable）" : `notverify${c.status_error ? `：${c.status_error.slice(0, 40)}` : ""}`) : "notconfiguration"}
                  </span>}
                </div>
                <div className="flex items-center gap-2">
                  <Button variant="outline" size="sm" disabled={testing === p} onClick={() => test(p)}>
                    {testing === p ? "verifyin…" : "verify"}
                  </Button>
                  <Switch checked={!!c?.enabled} onCheckedChange={(v) => save(p, v)} />
                </div>
              </div>
              <div className="grid gap-2 sm:grid-cols-2">
                <div>
                  <Label className="text-xs">API Key{c?.has_key ? `（alreadyexist …${c.key_tail}，keepemptymaintain）` : ""}</Label>
                  <Input type="password" value={keys[p] ?? ""} onChange={(e) => setKeys((k) => ({ ...k, [p]: e.target.value }))} placeholder={c?.has_key ? "keepemptymaintainnotchange" : "粘贴platform API Key"} />
                </div>
                <div>
                  <Label className="text-xs">BaseURL（optionalreversegenerationfrontsuffix，keepemptyofficialway）</Label>
                  <Input value={bases[p] ?? ""} onChange={(e) => setBases((b) => ({ ...b, [p]: e.target.value }))} placeholder={`https://your-proxy/${p}`} />
                </div>
              </div>
              {c?.syntax && <p className="mt-1 text-xs text-muted-foreground">languageway：{c.syntax}</p>}
              <Button size="sm" variant="outline" className="mt-2" onClick={() => save(p, !!c?.enabled)}>save</Button>
            </div>
          );
        })}
      </CardContent>
    </Card>
  );
}

function NotifyCard() {
  // 2026-11-23：oldversionDingTalk/Feishu webhook configurationalreadybelowthread。itandnewpassknowinheart（/system/notify）
  // istwosetandrowsystem，onceguidecause「inthisheresave了 webhook buttest/pushgoofyetisotheroneset」of
  // configuration漂move事故。this卡changeisenterportintroduceguide；oldconfigurationkey settings.notify.config notagainread。
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><BellRingIcon className="size-4" />passknowpush</CardTitle>
        <CardDescription>highdangervulnerabilityreviewconfirm、waitapprovaloperationetceventpushtoDingTalk / Feishu / enterprise微信 / Telegram / 邮item</CardDescription>
      </CardHeader>
      <CardContent>
        <Button size="sm" onClick={() => (window.location.href = "/system/notify")}>
          front往passknowinheartconfigurationchannel
        </Button>
      </CardContent>
    </Card>
  );
}


function TavilyPoolCard() {
  const [keys, setKeys] = React.useState<TavilyKeyRow[]>([]);
  const [draft, setDraft] = React.useState({ label: "", key: "" });
  const load = React.useCallback(() => { api.tavilyPool().then((r) => setKeys(r.keys ?? [])).catch(() => undefined); }, []);
  React.useEffect(() => { load(); }, [load]);

  const save = (list: { id: string; label: string; key?: string; enabled: boolean }[]) =>
    api.tavilyPoolSet(list).then(() => { load(); toast.success("number池alreadysave"); }).catch((e) => toast.error(e.message));
  const add = () => {
    if (!draft.key.trim()) return toast.warning("pleasefillenter Key");
    const next: { id: string; label: string; key?: string; enabled: boolean }[] = keys.map((k) => ({ id: k.id, label: k.label, enabled: k.enabled }));
    next.push({ id: "", label: draft.label || `Key ${keys.length + 1}`, key: draft.key.trim(), enabled: true });
    setDraft({ label: "", key: "" });
    save(next);
  };

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><KeySquareIcon className="size-4" />Tavily number池</CardTitle>
        <CardDescription>
          multiple Key byremainingforeheaddegree择excellent（60s /usage bufferexist，401/403 automaticskipoutput）。needsamewhenin「networksearch」select tavily afterend；othermentionsupply web_extract bodycatchgettool。SDK singlesecondarycallinsidenotin途switch Key。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        {keys.map((k, i) => (
          <div key={k.id || i} className="flex items-center gap-2 rounded-md border p-2 text-sm">
            <Switch checked={k.enabled} onCheckedChange={(v) => save(keys.map((x, j) => (j === i ? { id: x.id, label: x.label, enabled: v } : { id: x.id, label: x.label, enabled: x.enabled })))} />
            <span className="font-medium">{k.label}</span>
            <span className="text-xs text-muted-foreground">…{k.key_tail}</span>
            {k.usage && (
              <span className={`text-xs ${k.usage.dead ? "text-red-500" : "text-muted-foreground"}`}>
                {k.usage.dead ? "Key invalid" : k.usage.remaining > 1e12 ? "foreheaddegreenotlimit" : `remaining ${Math.round(k.usage.remaining)}`}
              </span>
            )}
            <Button variant="ghost" size="sm" className="ml-auto text-destructive"
              onClick={() => save(keys.filter((_, j) => j !== i).map((x) => ({ id: x.id, label: x.label, enabled: x.enabled })))}>delete</Button>
          </div>
        ))}
        <div className="grid gap-2 sm:grid-cols-[1fr_2fr_auto]">
          <Input placeholder="label（such as mainnumber）" value={draft.label} onChange={(e) => setDraft({ ...draft, label: e.target.value })} />
          <Input type="password" placeholder="tvly-…" value={draft.key} onChange={(e) => setDraft({ ...draft, key: e.target.value })} />
          <Button size="sm" onClick={add}>append</Button>
        </div>
      </CardContent>
    </Card>
  );
}

function PrefixCard() {
  const [v, setV] = React.useState("");
  React.useEffect(() => { api.interceptPrefixes().then((r) => setV(r.prefixes ?? "")).catch(() => undefined); }, []);
  const save = () => api.interceptPrefixesSet(v).then(() => toast.success("frontsuffixwhitenamesinglealreadysave")).catch((e) => toast.error(e.message));
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><ShieldCheckIcon className="size-4" />commandfrontsuffixwhitenamesingle</CardTitle>
        <CardDescription>逗numberdivide隔ofcommandfirstword（such as nmap,nuclei,httpx）：rulethennothitandnonrepeatmergecommand（&&/||/;/pipe/replaceswitch）whendirectputrow，notenter AI approval。</CardDescription>
      </CardHeader>
      <CardContent className="flex gap-2">
        <Input value={v} onChange={(e) => setV(e.target.value)} placeholder="nmap,nuclei,httpx,subfinder" />
        <Button size="sm" onClick={save}>save</Button>
      </CardContent>
    </Card>
  );
}

function authHeaders(): Record<string, string> {
  const token = typeof window !== "undefined" ? window.localStorage.getItem("forang_token") : "";
  return token ? { Authorization: `Bearer ${token}` } : {};
}

export function IntegrationsCards() {
  return (
    <>
      <SurveyCard />
      <NotifyCard />
      <TavilyPoolCard />
      <PrefixCard />
    </>
  );
}

export { FlaskConicalIcon };

