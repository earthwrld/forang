"use client";

// mumu-panel.tsx — MuMu 模拟deviceonekeystart + connectmovepenetration：
//   configuration：物managemachine MuMu startpath（userinput，existserviceend settings）+ agent address/token
//   onekeystart：agent bypathpullstart MuMu → etc Android ready → platformside adb connect
//   connectmovepenetration：then绪afteronekeycreate APP dynamictesttask（droid toolstraightconnect模拟device）
import React from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api } from "@/lib/api";
import { SmartphoneIcon, PlayIcon, RefreshCw, SettingsIcon, ZapIcon } from "lucide-react";

export default function MumuPanel() {
  const [st, setSt] = React.useState<{ agent_online?: boolean; android_started?: boolean; process_started?: boolean; launch_path?: string; manager?: string; error?: string } | null>(null);
  const [cfg, setCfg] = React.useState<{ agent_url?: string; token_masked?: string; launch_path?: string }>({});
  const [path, setPath] = React.useState("");
  const [cfgOpen, setCfgOpen] = React.useState(false);
  const [cfgUrl, setCfgUrl] = React.useState("");
  const [cfgToken, setCfgToken] = React.useState("");
  const [busy, setBusy] = React.useState(false);
  const [log, setLog] = React.useState("");

  const load = React.useCallback(async () => {
    try {
      const [s, c] = await Promise.all([api.mumuStatus(), api.mumuConfig()]);
      setSt(s.data || {});
      setCfg(c || {});
      setPath(c?.launch_path || "");
    } catch { /* ignore */ }
  }, []);
  React.useEffect(() => { load(); }, [load]);

  const append = (s: string) => setLog((o) => `${o}${o ? "\n" : ""}[${new Date().toLocaleTimeString()}] ${s}`);

  const savePath = async () => {
    try {
      await api.mumuConfigSet({ launch_path: path, agent_url: cfgUrl || undefined, token: cfgToken || undefined });
      append(`alreadysavestartpath：${path || "（empty，agent usedefault）"}`);
      load();
    } catch (e) {
      append("save failed: " + (e instanceof Error ? e.message : String(e)));
    }
  };

  const launch = async () => {
    if (!path.trim() && !cfg.launch_path) return void window.alert("pleasefirstinput MuMu startpath（物managemachinesafeinstalldirectoryor MuMuManager.exe completepath）andsave");
    setBusy(true);
    setLog("");
    append("onekeystartin：agent pullstart MuMu andetcwait Android then绪（约 30-60 second）…");
    try {
      const r = await api.mumuLaunch();
      const d = r.data as { launch?: Record<string, unknown>; adb?: Record<string, unknown> };
      const L = d.launch || {};
      append(`MuMu：${String(L.message || "")}（android=${L.android_started}）`);
      const A = d.adb || {};
      if (A.error) append(`adb：${A.error}`);
      else append(`adb connect ${A.target} → ${A.connect}`);
      if (A.devices) append(`device：\n${A.devices}`);
      load();
    } catch (e) {
      append("startfailed: " + (e instanceof Error ? e.message : String(e)));
    } finally { setBusy(false); }
  };

  const connectAdb = async () => {
    setBusy(true);
    try {
      const r = await api.mumuConnect();
      const A = r.data as Record<string, unknown>;
      if (A.error) append(`adb：${A.error}`);
      else append(`adb connect ${A.target} → ${A.connect}\n${A.devices}`);
    } finally { setBusy(false); }
  };

  // connectmovepenetration：create APP dynamictesttask（droid toolstraightconnect模拟device）
  const startPentest = async () => {
    const host = (cfg.agent_url || "").replace(/^https?:\/\//, "").split(":")[0] || "192.168.17.1";
    const goal = [
      "for MuMu 模拟deviceinsideofmovemove APP enterrowdynamicpenetration testing（authorizationtestenvironment）。",
      `step：1) droid_connect connectiondevice ${host}:16384（alreadybyplatformonekeystartand adb connect）；`,
      "2) droid_devices confirmdevice；droid_shell checkalreadysafeinstallshoulduse（pm list packages -3）gettargetpackagename；",
      "3) relyaccording totarget APP typeexecution：exportcomponentcheck（dumpsys package）、logsensitiveinformation（logcat）、",
      "trafficcatchget（canwill droid_proxy point toplatformproxy 127.0.0.1:8788）；",
      "4) discoveryofeachvulnerabilityuse report_finding submit，screenshot/loguse bind_finding_evidence bind；",
      "5) summaryoutputtestconclusion。红thread：模拟deviceinsideisselfbuildtestenvironment，canexecutionusuallyruledynamicanalysis，notdobreakabilityoperation。",
    ].join("\n");
    try {
      const r = await fetch("/api/tasks", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${localStorage.getItem("forang_token") || ""}` },
        body: JSON.stringify({
          name: `MuMu APP dynamictest（${new Date().toLocaleDateString()}）`,
          goal,
          description: `MuMu 模拟device ${host}:16384`,
          category: "App",
        }),
      });
      const j = await r.json() as { id?: number; error?: string };
      if (j.id) {
        append(`connectmovetaskalreadycreate：#${j.id}，skipconverttaskdetails…`);
        window.open(`/function/tasks/detail?id=${j.id}`, "_self");
      } else append("buildtaskfailed: " + (j.error || r.status));
    } catch (e) {
      append("buildtaskfailed: " + (e instanceof Error ? e.message : String(e)));
    }
  };

  const ready = st?.android_started;

  return (
    <div className="mx-auto max-w-3xl space-y-3">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between py-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <SmartphoneIcon className="size-5 text-blue-500" /> MuMu 模拟device
          </CardTitle>
          <div className="flex items-center gap-2 text-xs">
            <span className={`rounded px-2 py-1 ${st?.agent_online ? "bg-green-500/15 text-green-600" : "bg-red-500/15 text-red-500"}`}>
              {st?.agent_online ? "agent inthread" : "agent notcanreach"}
            </span>
            <span className={`rounded px-2 py-1 ${ready ? "bg-green-500/15 text-green-600" : "bg-muted text-muted-foreground"}`}>
              {ready ? "Android alreadythen绪" : st?.process_started ? "startin…" : "notstart"}
            </span>
            <Button variant="outline" size="sm" onClick={() => setCfgOpen(!cfgOpen)}><SettingsIcon className="mr-1 size-3.5" /> advanced</Button>
            <Button variant="outline" size="sm" onClick={load}><RefreshCw className="size-3.5" /></Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-3 text-sm">
          <div>
            <div className="mb-1 text-xs text-muted-foreground">MuMu startpath（物managemachinesafeinstalldirectoryor MuMuManager.exe completepath，such as D:\Program Files\Netease\MuMu Player 12）</div>
            <div className="flex gap-2">
              <Input placeholder="D:\sectools\app\MuMu Player 12" value={path} onChange={(e) => setPath(e.target.value)} />
              <Button variant="outline" size="sm" onClick={savePath}>savepath</Button>
            </div>
            {st?.manager && <div className="mt-1 font-mono text-[10px] text-muted-foreground">agent parse：{st.manager}</div>}
          </div>

          {cfgOpen && (
            <div className="space-y-2 rounded border bg-muted/30 p-2">
              <div className="text-xs font-semibold">advancedconfiguration（passusuallyno need tomodify）</div>
              <div className="flex gap-2">
                <Input className="font-mono text-xs" placeholder="agent URL（http://192.168.17.1:18911）" value={cfgUrl} onChange={(e) => setCfgUrl(e.target.value)} />
                <Input className="font-mono text-xs" placeholder="agent token（keepemptynotchange）" value={cfgToken} onChange={(e) => setCfgToken(e.target.value)} />
              </div>
              <div className="text-[10px] text-muted-foreground">current：{cfg.agent_url} · token {cfg.token_masked || "default"}（token onlyexistserviceend）</div>
            </div>
          )}

          <div className="flex flex-wrap gap-2">
            <Button onClick={launch} disabled={busy}>
              <PlayIcon className="mr-1 size-4" /> {busy ? "startin…" : "onekeystart"}
            </Button>
            <Button variant="outline" onClick={connectAdb} disabled={busy}>
              <RefreshCw className="mr-1 size-4" /> adb connect
            </Button>
            <Button variant="secondary" onClick={startPentest} disabled={!ready || busy}>
              <ZapIcon className="mr-1 size-4" /> connectmovepenetration（create APP testtask）
            </Button>
          </div>
          <div className="text-xs text-muted-foreground">
            onekeystart = agent byabove述pathpullstart MuMu → etcwait Android then绪 → automatic adb connect（模拟deviceport 16384）。
            then绪afterpoint「connectmovepenetration」automaticcreate droid tooltask，for模拟deviceinside APP dodynamictest。
          </div>
          {log && (
            <pre className="max-h-52 overflow-auto whitespace-pre-wrap rounded bg-muted/40 p-2 font-mono text-[11px]">{log}</pre>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
