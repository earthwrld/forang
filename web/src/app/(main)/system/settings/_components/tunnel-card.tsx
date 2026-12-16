"use client";

import * as React from "react";

import { CheckIcon, CopyIcon, GlobeIcon, LinkIcon, RefreshCwIcon, SendIcon, TriangleAlertIcon } from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

type TunnelInfo = {
  entry: string;
  host: string;
  token: string;
  share_base: string;
  notify_base: string;
  auto_sync: boolean;
  in_sync: boolean;
  unit_active: boolean;
  entry_file: string;
};

function authHeaders(): Record<string, string> {
  const token = typeof window !== "undefined" ? window.localStorage.getItem("mixcx_token") : "";
  return token ? { Authorization: `Bearer ${token}` } : {};
}

// TunnelCard showcurrentpublicnetenterport（Cloudflare temporarytunnel），supportonekeyheavybuildandbackconnectaddresssync。
// closekeypoint：pushbackchainmustispublicnetcanreachaddress，elsethenFeishuherepointapproval/detailsinvalid。
export function TunnelCard() {
  const [info, setInfo] = React.useState<TunnelInfo | null>(null);
  const [busy, setBusy] = React.useState<"refresh" | "sync" | "notify" | null>(null);
  const [copied, setCopied] = React.useState(false);

  const load = React.useCallback(() => {
    fetch("/api/tunnel", { headers: authHeaders() })
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`))))
      .then(setInfo)
      .catch(() => undefined);
  }, []);

  React.useEffect(() => {
    load();
    const t = setInterval(load, 20000);
    return () => clearInterval(t);
  }, [load]);

  const copy = () => {
    if (!info?.entry) return;
    navigator.clipboard
      .writeText(info.entry)
      .then(() => {
        setCopied(true);
        toast.success("enterportchainconnectalreadycopy（etcsamepassword，注meaningdo notoutsidepass）");
        setTimeout(() => setCopied(false), 2000);
      })
      .catch(() => toast.error("copyfailed，pleasemanualselectincopy"));
  };

  const refresh = () => {
    if (!window.confirm("heavybuildtunnelsessiondivideallocatenewdomain，oldchainconnectimmediatelyinvalid（backconnectaddresssessionautomaticsync）。continue？")) return;
    setBusy("refresh");
    fetch("/api/tunnel/refresh", { method: "POST", headers: authHeaders() })
      .then((r) => r.json().then((d) => ({ ok: r.ok, d })))
      .then(({ ok, d }) => {
        if (!ok) throw new Error(d?.error || "heavybuildfailed");
        setInfo(d);
        toast.success(d.synced ? "newtunnelalreadythen绪，backconnectaddressalreadysync" : "newtunnelalreadythen绪，pleasepoint「syncbackconnectaddress」");
        if (d.entry) navigator.clipboard?.writeText(d.entry).catch(() => undefined);
      })
      .catch((e) => toast.error("heavybuildfailed：" + (e as Error).message))
      .finally(() => setBusy(null));
  };

  const sync = () => {
    setBusy("sync");
    fetch("/api/tunnel/sync", { method: "POST", headers: authHeaders() })
      .then((r) => r.json().then((d) => ({ ok: r.ok, d })))
      .then(({ ok, d }) => {
        if (!ok) throw new Error(d?.error || "syncfailed");
        setInfo(d);
        toast.success("backconnectaddressalreadyupdateispublicnetenterport");
      })
      .catch((e) => toast.error("syncfailed：" + (e as Error).message))
      .finally(() => setBusy(null));
  };

  const notifyFeishu = () => {
    setBusy("notify");
    fetch("/api/tunnel/notify", { method: "POST", headers: authHeaders() })
      .then((r) => r.json().then((d) => ({ ok: r.ok, d })))
      .then(({ ok, d }) => {
        if (!ok) throw new Error(d?.error || "pushfailed");
        toast.success("alreadypushtoFeishu，pleaseviewhandmachine");
      })
      .catch((e) => toast.error("pushfailed：" + (e as Error).message))
      .finally(() => setBusy(null));
  };

  const toggleAuto = (v: boolean) => {
    if (!info) return;
    setInfo({ ...info, auto_sync: v });
    fetch("/api/settings", {
      method: "PUT",
      headers: { ...authHeaders(), "Content-Type": "application/json" },
      body: JSON.stringify({ tunnel_auto_sync: v }),
    })
      .then(() => toast.success(v ? "alreadyopenstart：switchdomainwhenautomaticsyncbackconnectaddress" : "alreadycloseautomaticsync"))
      .catch(() => toast.error("save failed"));
  };

  const bad = !info?.entry || !info?.unit_active;

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <GlobeIcon className="size-4" />
          publicnetenterport
        </CardTitle>
        <CardDescription>
          handmachine/internetaccessuseoftunneladdress。pushbackchain（Feishuapproval、taskdetails）mustgothiscountaddress，elsethenpointopeninvalid。
          enterportchangewhensessionautomaticpushtoFeishu。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={info?.unit_active ? "secondary" : "destructive"}>
            {info?.unit_active ? "tunnelrunning" : "tunnelnotrun"}
          </Badge>
          {info?.entry && info.token && <Badge variant="outline">隐bodyenterportalreadyenable</Badge>}
          {info && !info.in_sync && <Badge variant="outline" className="text-amber-600">backconnectaddressnotsync</Badge>}
        </div>

        <div className="space-y-1.5">
          <Label className="text-xs">currentpublicnetchainconnect</Label>
          <div className="flex gap-2">
            <Input readOnly value={info?.entry || "（yetnotgenerate，pointbelowway「heavybuildtunnel」）"} className="font-mono text-xs" />
            <Button size="sm" variant="outline" onClick={copy} disabled={!info?.entry}>
              {copied ? <CheckIcon /> : <CopyIcon />}
            </Button>
          </div>
        </div>

        <div className="space-y-1.5">
          <Label className="text-xs">pushbackconnectaddress（Feishucardbuttonuseofbase址）</Label>
          <Input readOnly value={info?.notify_base || "（notsettings）"} className="font-mono text-xs" />
          {info && !info.in_sync && (
            <p className="flex items-start gap-1.5 text-xs text-amber-600">
              <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
              andcurrentpublicnetenterportnotonecause，Feishuherepointapproval/detailssessionhitnotopen，point「syncbackconnectaddress」修correct。
            </p>
          )}
        </div>

        <label className="flex cursor-pointer items-center gap-2 text-xs">
          <input
            type="checkbox"
            className="size-3.5 accent-primary"
            checked={info?.auto_sync ?? true}
            onChange={(e) => toggleAuto(e.target.checked)}
          />
          tunnelswitchdomainwhenautomaticsyncbackconnectaddress（recommendopenstart）
        </label>

        <div className="flex flex-wrap gap-2">
          <Button size="sm" variant="outline" onClick={sync} disabled={busy !== null || !info?.entry}>
            <LinkIcon className={busy === "sync" ? "animate-pulse" : ""} />
            {busy === "sync" ? "syncin…" : "syncbackconnectaddress"}
          </Button>
          <Button size="sm" variant="outline" onClick={refresh} disabled={busy !== null}>
            <RefreshCwIcon className={busy === "refresh" ? "animate-spin" : ""} />
            {busy === "refresh" ? "heavybuildin（约 20 second）…" : "heavybuildtunnel"}
          </Button>
          <Button size="sm" variant="ghost" onClick={notifyFeishu} disabled={busy !== null || !info?.entry}>
            <SendIcon className={busy === "notify" ? "animate-pulse" : ""} />
            sendtoFeishu
          </Button>
        </div>

        {bad && (
          <p className="text-xs text-muted-foreground">
            tunnelnotseemwhen：SSH aboveservicedeviceexecution <code className="font-mono">systemctl status mixcx-tunnel</code> looklog。
          </p>
        )}
      </CardContent>
    </Card>
  );
}
