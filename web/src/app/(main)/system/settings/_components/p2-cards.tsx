"use client";

// P2 batchsettings卡（sentinelportwrap up）：隐bodyenterport / point挥itemcause / taskallowdevicetransform / plugininheart。
import * as React from "react";

import { BoxIcon, EyeOffIcon, PuzzleIcon, ScrollTextIcon, UploadIcon } from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";

function authHeaders(): Record<string, string> {
  const token = typeof window !== "undefined" ? window.localStorage.getItem("forang_token") : "";
  const h: Record<string, string> = { "Content-Type": "application/json" };
  if (token) h.Authorization = `Bearer ${token}`;
  return h;
}

function GateCard() {
  const [cfg, setCfg] = React.useState<{ enabled: boolean; token: string }>({ enabled: false, token: "" });
  const load = React.useCallback(() => {
    fetch("/api/gate", { headers: authHeaders() }).then((r) => r.json()).then(setCfg).catch(() => undefined);
  }, []);
  React.useEffect(() => { load(); }, [load]);
  const set = (body: object) =>
    fetch("/api/gate", { method: "PUT", headers: authHeaders(), body: JSON.stringify(body) })
      .then((r) => r.json()).then((d) => { setCfg(d); toast.success("alreadysave"); })
      .catch(() => toast.error("save failed"));
  const origin = typeof window !== "undefined" ? window.location.origin : "";
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><EyeOffIcon className="size-4" />隐bodyenterport</CardTitle>
        <CardDescription>
          enableafter，除 /api/health outside，notaccesspassedenterport URL ofonecutrequest（containloginpage）onelawnaked 404——surveyingenginecatchnottoanyfingerprint。enterport URL enablewhengenerate，roundswitchi.e.fullvolumeinvalid。intranetdeploycannotopen。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        <div className="flex items-center gap-2">
          <Switch checked={cfg.enabled} onCheckedChange={(v) => set({ enabled: v })} />
          <span className="text-sm">{cfg.enabled ? "alreadyenable" : "alreadyclose"}</span>
          <Button size="sm" variant="outline" className="ml-auto"
            onClick={() => { if (window.confirm("roundswitch token willuseallalreadyenterportofbrowsedeviceinvalid，continue？")) set({ rotate: true }); }}>roundswitch token</Button>
        </div>
        {cfg.token ? (
          <div className="rounded-md border p-2 text-xs">
            <div className="mb-1 text-muted-foreground">enterport URL（receive藏/dividesend）：</div>
            <code className="break-all font-mono">{origin}/{cfg.token}</code>
          </div>
        ) : null}
      </CardContent>
    </Card>
  );
}

interface Doctrine { id: string; name: string; text: string; builtin: boolean }

function DoctrinesCard() {
  const [items, setItems] = React.useState<Doctrine[]>([]);
  const [editing, setEditing] = React.useState<string | null>(null);
  const [draft, setDraft] = React.useState({ name: "", text: "" });
  const load = React.useCallback(() => {
    fetch("/api/doctrines", { headers: authHeaders() }).then((r) => r.json()).then((d) => setItems(d.items ?? [])).catch(() => undefined);
  }, []);
  React.useEffect(() => { load(); }, [load]);
  const save = () => {
    if (!draft.name.trim() || !draft.text.trim()) { toast.warning("nameandbodyallrequired"); return; }
    const url = editing ? `/api/doctrines/${editing}` : "/api/doctrines";
    fetch(url, { method: editing ? "PUT" : "POST", headers: authHeaders(), body: JSON.stringify(draft) })
      .then(async (r) => { const d = await r.json(); if (!r.ok) throw new Error(d.error || "save failed"); return d; })
      .then(() => { toast.success(editing ? "itemcausealreadyupdate（forofafterstartofruntake effect）" : "itemcausealreadycreate，forwordpagemodeselectdeviceoptionaluse"); setEditing(null); setDraft({ name: "", text: "" }); load(); })
      .catch((e) => toast.error(e.message));
  };
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><ScrollTextIcon className="size-4" />point挥itemcause</CardTitle>
        <CardDescription>
          UI caneditofdo战way针template：inforwordpagemodeselectdevicehereby「⚡itemcausename」appear（andpredictsetsamepipeinjection，itemcauseonly叠way针notswitchidentity）。built-in「attack and defenseWebpenetrationhitpoint」fromfullchainsentinel。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        {items.map((d) => (
          <div key={d.id} className="rounded-md border p-2 text-sm">
            <div className="flex items-center gap-2">
              <span className="font-medium">⚡{d.name}</span>
              {d.builtin ? <Badge variant="outline">built-in</Badge> : null}
              <div className="ml-auto flex gap-1">
                <Button size="sm" variant="ghost" onClick={() => { setEditing(d.id); setDraft({ name: d.name, text: d.text }); }}>edit</Button>
                {!d.builtin ? (
                  <Button size="sm" variant="ghost" className="text-destructive"
                    onClick={() => { if (window.confirm(`deleteitemcause「${d.name}」？`)) fetch(`/api/doctrines/${d.id}`, { method: "DELETE", headers: authHeaders() }).then(load); }}>delete</Button>
                ) : null}
              </div>
            </div>
            {editing !== d.id ? <pre className="mt-1 max-h-24 overflow-y-auto whitespace-pre-wrap text-xs text-muted-foreground">{d.text}</pre> : null}
          </div>
        ))}
        <div className="space-y-2 rounded-md border border-dashed p-2">
          <div className="text-xs text-muted-foreground">{editing ? "edititemcause" : "createitemcause"}</div>
          <Input placeholder="itemcausename（such as 红queueexcellentfirstRCE）" value={draft.name} onChange={(e) => setDraft({ ...draft, name: e.target.value })} />
          <Textarea rows={4} placeholder="itemcausebody（do战way针、excellentfirstlevel、红thread…）" value={draft.text} onChange={(e) => setDraft({ ...draft, text: e.target.value })} />
          <div className="flex gap-2">
            <Button size="sm" onClick={save}>{editing ? "savemodify" : "create"}</Button>
            {editing ? <Button size="sm" variant="ghost" onClick={() => { setEditing(null); setDraft({ name: "", text: "" }); }}>cancel</Button> : null}
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

function ContainerCard() {
  const [cfg, setCfg] = React.useState<{ enabled: boolean; image: string; network: string }>({ enabled: false, image: "kalilinux/kali-rolling:latest", network: "host" });
  React.useEffect(() => { fetch("/api/task-container", { headers: authHeaders() }).then((r) => r.json()).then(setCfg).catch(() => undefined); }, []);
  const save = (patch: object) =>
    fetch("/api/task-container", { method: "PUT", headers: authHeaders(), body: JSON.stringify(patch) })
      .then((r) => r.json()).then((d) => { setCfg(d); toast.success("alreadysave"); });
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><BoxIcon className="size-4" />taskallowdevicetransform</CardTitle>
        <CardDescription>
          openstartaftertaskinsideof Bash ineachtask专belong Kali allowdevicehereexecution（docker exec，懒create，platformdatasamepathmount），scan/爆破/installtoolof污染notagainfallinlodgemain VM。forwordnotallowdevicetransform（needneedlodgemain adb etcdevicetool）。allowdeviceinsidetoolselfrow apt install。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        <div className="flex items-center gap-2">
          <Switch checked={cfg.enabled} onCheckedChange={(v) => save({ enabled: v })} />
          <span className="text-sm">{cfg.enabled ? "alreadyenable" : "alreadyclose"}</span>
        </div>
        <div className="grid gap-2 sm:grid-cols-2">
          <div>
            <Label className="text-xs">image（cancarryimagesourcefrontsuffix）</Label>
            <Input value={cfg.image} onChange={(e) => setCfg({ ...cfg, image: e.target.value })} onBlur={() => save({ image: cfg.image })} />
          </div>
          <div>
            <Label className="text-xs">network</Label>
            <div className="flex gap-2">
              {["host", "bridge"].map((n) => (
                <Button key={n} size="sm" variant={cfg.network === n ? "default" : "outline"} onClick={() => save({ network: n })}>{n}</Button>
              ))}
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}

interface PluginEntry { id: string; name: string; description: string; capabilities: string[]; enabled: boolean }

function PluginsCard() {
  const [items, setItems] = React.useState<PluginEntry[]>([]);
  const [busy, setBusy] = React.useState(false);
  const load = React.useCallback(() => {
    fetch("/api/plugins", { headers: authHeaders() }).then((r) => r.json()).then((d) => setItems(d.items ?? [])).catch(() => undefined);
  }, []);
  React.useEffect(() => { load(); }, [load]);
  const upload = (file: File) => {
    setBusy(true);
    const fd = new FormData();
    fd.append("package", file);
    const token = typeof window !== "undefined" ? window.localStorage.getItem("forang_token") : "";
    fetch("/api/plugins", { method: "POST", headers: token ? { Authorization: `Bearer ${token}` } : {}, body: fd })
      .then(async (r) => { const d = await r.json(); if (!r.ok) throw new Error(d.error || "uploadfailed"); toast.success(`plugin ${d.name} alreadysafeinstall（notenable）`); load(); })
      .catch((e) => toast.error(e.message))
      .finally(() => setBusy(false));
  };
  const toggle = (id: string, enabled: boolean) =>
    fetch(`/api/plugins/${id}`, { method: "PUT", headers: authHeaders(), body: JSON.stringify({ enabled }) })
      .then(async (r) => { const d = await r.json(); if (!r.ok) throw new Error(d.error || "operationfailed"); return d; })
      .then(() => { toast.success(enabled ? "alreadyenable（MCP alreadyregister，forofafterofsessiontake effect）" : "alreadystopuse"); load(); })
      .catch((e) => toast.error(e.message));
  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base"><PuzzleIcon className="size-4" />plugininheart</CardTitle>
        <CardDescription>
          plugin = zip（rootoronelayersubdirectoryinside plugin.json：name/description/capabilities/mcp + randompackagefile）。enableafterdeclarationof MCP serviceby plugin-&lt;id&gt;-&lt;name&gt; register，toolgosincehave MCP passroutehangto agent；stdio each otherforcommandbyplugindirectoryparse。
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-2">
        {items.map((p) => (
          <div key={p.id} className="flex flex-wrap items-center gap-2 rounded-md border p-2 text-sm">
            <span className="font-medium">{p.name}</span>
            <span className="max-w-64 truncate text-xs text-muted-foreground">{p.description}</span>
            {p.capabilities && p.capabilities.length > 0 ? <Badge variant="outline">{p.capabilities.join("/")}</Badge> : null}
            <div className="ml-auto flex items-center gap-2">
              <Switch checked={p.enabled} onCheckedChange={(v) => toggle(p.id, v)} />
              <Button size="sm" variant="ghost" className="text-destructive"
                onClick={() => { if (window.confirm(`deleteplugin「${p.name}」andthat MCP register？`)) fetch(`/api/plugins/${p.id}`, { method: "DELETE", headers: authHeaders() }).then(load); }}>delete</Button>
            </div>
          </div>
        ))}
        <label className="flex cursor-pointer items-center justify-center gap-2 rounded-md border border-dashed p-3 text-sm text-muted-foreground hover:bg-muted/50">
          <UploadIcon className="size-4" />
          {busy ? "uploadparsein…" : "uploadplugin zip"}
          <input type="file" accept=".zip" className="hidden" disabled={busy}
            onChange={(e) => { const f = e.target.files && e.target.files[0]; if (f) upload(f); e.target.value = ""; }} />
        </label>
      </CardContent>
    </Card>
  );
}

export function P2IntegrationCards() {
  return (
    <>
      <GateCard />
      <DoctrinesCard />
      <ContainerCard />
      <PluginsCard />
    </>
  );
}
