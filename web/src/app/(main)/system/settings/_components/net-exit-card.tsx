"use client";

// net-exit-card.tsx — testnetworkoutputport（intranet/互connectnetdividethread）：
//   netthreadstraightconnectintranettestenterport → outputporttype direct（systemroutebyautomaticgoforNIC），point「selfinspect」verifyconnectpass；
//   platformnotinintranet → outputportchange socks5/http proxy（such as frp reverse SOCKS5 / skipboardproxy）；
//   netsegmentrulethendecidesettargetgowhichitemthread（192.168/10/172.16 → intranettest，thatremaining → 互connectnetdefaultoutputport）。
//   platformnativetool（port/directoryscan、fingerprint、Webshell）byrulethenselectoutputport；agent Bash gofullscopeproxysettings。
import * as React from "react";

import { CableIcon, PlusIcon, Trash2Icon, ZapIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import type { NetExit, NetExitConfig, NetRoute } from "@/lib/types";

const TYPES: [NetExit["type"], string][] = [
  ["direct", "straightconnect（NIC/systemrouteby）"],
  ["socks5", "SOCKS5 proxy"],
  ["http", "HTTP proxy"],
];

export function NetExitCard() {
  const [cfg, setCfg] = React.useState<NetExitConfig>({ exits: [], routes: [], default_exit: "" });
  const [checking, setChecking] = React.useState("");
  const [result, setResult] = React.useState<Record<string, string>>({});

  const load = React.useCallback(() => {
    api.netExitsGet().then(setCfg).catch(() => undefined);
  }, []);
  React.useEffect(() => { load(); }, [load]);

  const patchExit = (i: number, p: Partial<NetExit>) =>
    setCfg((c) => ({ ...c, exits: c.exits.map((e, j) => (j === i ? { ...e, ...p } : e)) }));
  const patchRoute = (i: number, p: Partial<NetRoute>) =>
    setCfg((c) => ({ ...c, routes: c.routes.map((r, j) => (j === i ? { ...r, ...p } : r)) }));

  const save = () => {
    api.netExitsSet(cfg)
      .then(() => toast.success("testnetworkoutputportalreadysave（5 secondinsidetake effect）"))
      .catch((e) => toast.error(e.message));
  };

  const check = (name: string) => {
    setChecking(name);
    api.netExitCheck(name)
      .then((r) => {
        setResult((s) => ({ ...s, [name]: r.ok ? `✅ ${r.detail ?? "connectpass"}` : `❌ ${r.error ?? "failed"}` }));
        if (r.ok) toast.success(`${name} connectpass（${r.ms}ms）`);
        else toast.error(`${name} notpass：${r.error}`);
      })
      .catch((e) => toast.error(e.message))
      .finally(() => setChecking(""));
  };

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2"><CableIcon className="size-4" /> testnetworkoutputport（intranet / 互connectnetdividethread）</CardTitle>
        <CardDescription>
          bytargetnetsegmentselectoutputport：port/directoryscan、fingerprinting、Webshell connectionautomaticgoroutebyhitofoutputport。
          netthreadstraightconnectintranettestenterportwhenuse「straightconnect」i.e.can（systemroutebyautomaticgoforNIC）；platformnotinintranetwhenchange SOCKS5/HTTP proxyoutputport。
          Agent of Bash toolgo「fullscopeproxy」settings，twoone互repair。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div>
          <Label className="mb-1 block text-sm">outputportcolumntable</Label>
          <div className="space-y-2">
            {cfg.exits.map((e, i) => (
              <div key={i} className="flex flex-wrap items-center gap-2 rounded-md border p-2">
                <Input className="h-8 w-32 shrink-0" placeholder="name" value={e.name} onChange={(ev) => patchExit(i, { name: ev.target.value })} />
                <select
                  className="h-8 w-48 shrink-0 rounded-md border bg-transparent px-2 text-sm"
                  value={e.type}
                  onChange={(ev) => patchExit(i, { type: ev.target.value as NetExit["type"] })}
                >
                  {TYPES.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
                </select>
                <Input
                  className="h-8 min-w-48 flex-1"
                  placeholder={e.type === "direct" ? "（直连no need toaddress）" : "socks5://10.0.0.1:1080 or http://ip:port"}
                  value={e.addr}
                  disabled={e.type === "direct"}
                  onChange={(ev) => patchExit(i, { addr: ev.target.value })}
                />
                <Input className="h-8 w-36 shrink-0" placeholder="note" value={e.note} onChange={(ev) => patchExit(i, { note: ev.target.value })} />
                <label className="flex items-center gap-1 text-xs">
                  <input type="radio" name="default-exit" checked={cfg.default_exit === e.name} onChange={() => setCfg((c) => ({ ...c, default_exit: e.name }))} />
                  default
                </label>
                <Input
                  className="h-8 w-36 shrink-0"
                  placeholder="selfinspecttarget IP"
                  value={e.probe_host ?? ""}
                  onChange={(ev) => patchExit(i, { probe_host: ev.target.value })}
                />
                <Input
                  className="h-8 w-20 shrink-0"
                  placeholder="port"
                  value={e.probe_port ?? ""}
                  onChange={(ev) => patchExit(i, { probe_port: Number(ev.target.value) || undefined })}
                />
                <Button size="sm" variant="outline" className="h-8" disabled={checking === e.name} onClick={() => check(e.name)}>
                  <ZapIcon className="mr-1 size-3" />{checking === e.name ? "inspecttestin…" : "selfinspect"}
                </Button>
                <Button size="sm" variant="ghost" className="h-8 px-2" onClick={() => setCfg((c) => ({ ...c, exits: c.exits.filter((_, j) => j !== i) }))}>
                  <Trash2Icon className="size-3.5" />
                </Button>
                {result[e.name] ? <span className="w-full text-xs text-muted-foreground">{result[e.name]}</span> : null}
              </div>
            ))}
            <Button size="sm" variant="outline" onClick={() => setCfg((c) => ({ ...c, exits: [...c.exits, { name: "", type: "direct", addr: "", note: "" }] }))}>
              <PlusIcon className="mr-1 size-3.5" />appendoutputport
            </Button>
          </div>
        </div>

        <div>
          <Label className="mb-1 block text-sm">netsegmentrouteby（bysequencematch，nothitgodefaultoutputport）</Label>
          <div className="space-y-2">
            {cfg.routes.map((r, i) => (
              <div key={i} className="flex flex-wrap items-center gap-2">
                <Input className="h-8 w-48" placeholder="192.168.0.0/16" value={r.cidr} onChange={(ev) => patchRoute(i, { cidr: ev.target.value })} />
                <span className="text-xs text-muted-foreground">→</span>
                <select
                  className="h-8 w-40 rounded-md border bg-transparent px-2 text-sm"
                  value={r.exit_name}
                  onChange={(ev) => patchRoute(i, { exit_name: ev.target.value })}
                >
                  {cfg.exits.map((e) => <option key={e.name} value={e.name}>{e.name || "(notlifename)"}</option>)}
                </select>
                <Button size="sm" variant="ghost" className="h-8 px-2" onClick={() => setCfg((c) => ({ ...c, routes: c.routes.filter((_, j) => j !== i) }))}>
                  <Trash2Icon className="size-3.5" />
                </Button>
              </div>
            ))}
            <Button size="sm" variant="outline" onClick={() => setCfg((c) => ({ ...c, routes: [...c.routes, { cidr: "", exit_name: c.default_exit ?? "" }] }))}>
              <PlusIcon className="mr-1 size-3.5" />appendnetsegment
            </Button>
          </div>
        </div>

        <div className="flex flex-wrap items-end gap-2">
          <p className="text-xs text-muted-foreground">
            eachoutputportof「selfinspecttarget IP/port」randomconfigurationsave：互connectnetoutputportkeepempty探publicnet DNS；intranetoutputportfillnetcloseaddress（such as 192.168.1.1:80）verifyintranetthread。
          </p>
          <Button onClick={save}>saveoutputportconfiguration</Button>
        </div>
      </CardContent>
    </Card>
  );
}
