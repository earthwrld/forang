"use client";

// c2-tunnel-panel.tsx — C2 intranet穿透faceboard（SOCKS5 + multiplelayerchainroutecanviewtransform）：
//   singlelayer：beacon → socat → platform SOCKS5 → browsedeviceenterintranet
//   multiplelayer：beacon A(DMZ) → beacon B(intranet1) → beacon C(intranet2) → chaintypetunnel
import React from "react";
import { api } from "@/lib/api";
import { GlobeIcon, LayersIcon, PlayIcon, SquareIcon, RefreshCw, ArrowRightIcon, ZapIcon } from "lucide-react";

interface TunnelEntry {
  session_id: string;
  hostname: string;
  internal_ip: string;
  remote_port: number;
  status: string;
  chain: string[];
  created_at: string;
}

interface TunnelState {
  socks_port: number;
  socks_running: boolean;
  tunnels: TunnelEntry[];
}

export default function C2TunnelPanel({ beaconId, hostname, internalIP }: { beaconId: string; hostname: string; internalIP: string }) {
  const [state, setState] = React.useState<TunnelState | null>(null);
  const [busy, setBusy] = React.useState(false);
  const [msg, setMsg] = React.useState("");
  const [aiResults, setAiResults] = React.useState<{ step: string; detail: string; output?: string; ok: boolean }[]>([]);
  const [aiBusy, setAiBusy] = React.useState(false);
  const [socksPort, setSocksPort] = React.useState(11080);

  const load = React.useCallback(async () => {
    try {
      const r = await fetch("/api/tools/c2/tunnel/status", {
        headers: { Authorization: `Bearer ${localStorage.getItem("forang_token") || ""}` },
      });
      const j = await r.json() as { data?: TunnelState };
      setState(j.data || null);
    } catch { /* ignore */ }
  }, []);
  React.useEffect(() => { load(); }, [load]);

  const aiAuto = async () => {
    setAiBusy(true);
    setAiResults([]);
    setMsg("AI onekey穿透in…（informationcollect → AI analysis → automaticbuildtunnel → intranetprobe）");
    try {
      const r = await fetch("/api/tools/c2/tunnel/auto", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${localStorage.getItem("forang_token") || ""}` },
        body: JSON.stringify({ session_id: beaconId, hostname, internal_ip: internalIP }),
      });
      const j = await r.json() as { data?: { step: string; detail: string; output?: string; ok: boolean }[] };
      setAiResults(j.data || []);
      const last = (j.data || []).slice(-1)[0];
      if (last?.ok) setMsg(last.detail);
      load();
    } catch (e) {
      setMsg("AI 穿透failed: " + (e instanceof Error ? e.message : String(e)));
    } finally { setAiBusy(false); }
  };

  const start = async () => {
    setBusy(true);
    setMsg("establishin…（SOCKS5 + targetend socat）");
    try {
      const r = await fetch("/api/tools/c2/tunnel/start", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${localStorage.getItem("forang_token") || ""}` },
        body: JSON.stringify({ session_id: beaconId, hostname, internal_ip: internalIP, socks_port: socksPort }),
      });
      const j = await r.json() as { data?: { message?: string }; error?: string };
      setMsg(j.data?.message || j.error || "complete");
      load();
    } catch (e) {
      setMsg("failed: " + (e instanceof Error ? e.message : String(e)));
    } finally { setBusy(false); }
  };

  const stop = async () => {
    setBusy(true);
    try {
      await fetch("/api/tools/c2/tunnel/stop", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${localStorage.getItem("forang_token") || ""}` },
        body: "{}",
      });
      setMsg("tunnelalreadyallstopped");
      load();
    } finally { setBusy(false); }
  };

  // mostbigchainroutedeepdegree
  const maxDepth = Math.max(...(state?.tunnels || []).map((t) => t.chain.length), 0);

  return (
    <div className="flex h-full flex-col text-[11px]">
      {/* toolbar */}
      <div className="flex flex-wrap items-center gap-1 border-b border-zinc-800 px-2 py-1">
        <GlobeIcon className="size-3.5 text-blue-400" />
        <span className="font-semibold text-zinc-300">intranet穿透</span>
        <span className={`rounded px-1.5 text-[9px] ${state?.socks_running ? "bg-green-500/20 text-green-400" : "bg-muted text-zinc-500"}`}>
          SOCKS5 {state?.socks_running ? `:${state.socks_port}` : "notstart"}
        </span>
        <span className="text-zinc-500">{state?.tunnels?.length || 0} itemtunnel</span>
        <input
          type="number"
          className="ml-2 w-16 rounded border border-zinc-700 bg-zinc-800 px-1 py-0.5 text-zinc-200"
          value={socksPort}
          onChange={(e) => setSocksPort(Number(e.target.value) || 11080)}
          placeholder="port"
        />
        <button
          className="flex items-center gap-1 rounded border border-purple-500 bg-purple-500/10 px-2.5 py-0.5 font-semibold text-purple-300 hover:bg-purple-500/20 disabled:opacity-40"
          onClick={aiAuto}
          disabled={aiBusy}
        >
          <ZapIcon className={`size-3 ${aiBusy ? "animate-pulse" : ""}`} /> {aiBusy ? "AI 穿透in…" : "⚡ AI onekey穿透"}
        </button>
        <button
          className="flex items-center gap-1 rounded border border-blue-500 bg-blue-500/10 px-2 py-0.5 text-blue-300 hover:bg-blue-500/20 disabled:opacity-40"
          onClick={start}
          disabled={busy}
        >
          <PlayIcon className="size-3" /> manualestablish
        </button>
        <button
          className="flex items-center gap-1 rounded border border-red-800 bg-red-950/50 px-2 py-0.5 text-red-300 hover:bg-red-900/50 disabled:opacity-40"
          onClick={stop}
          disabled={busy || !state?.socks_running}
        >
          <SquareIcon className="size-3" /> allstopped
        </button>
        <button className="ml-auto rounded border border-zinc-700 bg-zinc-800 px-1.5 py-0.5 hover:bg-zinc-700" onClick={load}>
          <RefreshCw className="size-3" />
        </button>
      </div>

      {/* message */}
      {msg && (
        <div className="border-b border-zinc-800 bg-blue-950/30 px-2 py-1 text-[10px] text-blue-300">{msg}</div>
      )}
      {aiResults.length > 0 && (
        <div className="max-h-40 overflow-auto border-b border-zinc-800 bg-black/30">
          {aiResults.map((r, i) => (
            <div key={i} className={`flex items-start gap-1.5 px-2 py-0.5 ${r.ok ? "text-zinc-300" : "text-red-400"}`}>
              <span className="shrink-0">{r.ok ? "✓" : "✗"}</span>
              <span className="font-semibold text-blue-300">{r.step}</span>
              <span className="text-zinc-400">{r.detail}</span>
              {r.output && <span className="font-mono text-[9px] text-zinc-600">{r.output.slice(0, 80)}</span>}
            </div>
          ))}
        </div>
      )}

      {/* chainroutecanviewtransform */}
      <div className="min-h-0 flex-1 overflow-auto p-3">
        {state?.tunnels?.length ? (
          <div className="space-y-3">
            {/* chainroute拓扑image */}
            <div className="rounded border border-zinc-700 bg-black/30 p-3">
              <div className="mb-2 flex items-center gap-1 text-[10px] font-semibold text-zinc-400">
                <LayersIcon className="size-3" /> chainroute拓扑
              </div>
              {state.tunnels.map((t, i) => (
                <div key={i} className="mb-2 flex items-center gap-1">
                  <span className="rounded bg-zinc-700 px-1.5 py-0.5 text-[10px]">browsedevice/proxy</span>
                  <ArrowRightIcon className="size-3 text-zinc-500" />
                  <span className="rounded bg-blue-900/50 px-1.5 py-0.5 text-[10px] text-blue-300">
                    SOCKS5 :{state.socks_port}
                  </span>
                  {t.chain.map((hop, j) => (
                    <React.Fragment key={j}>
                      <ArrowRightIcon className="size-3 text-zinc-500" />
                      <span className={`rounded px-1.5 py-0.5 text-[10px] ${j === t.chain.length - 1 ? "bg-green-900/50 text-green-300" : "bg-purple-900/50 text-purple-300"}`}>
                        {hop}
                        {j > 0 && <span className="ml-0.5 text-[8px] opacity-60">L{j + 1}</span>}
                      </span>
                    </React.Fragment>
                  ))}
                  <ArrowRightIcon className="size-3 text-zinc-500" />
                  <span className="rounded bg-zinc-800 px-1.5 py-0.5 text-[10px] text-zinc-400">intranet</span>
                </div>
              ))}
              {maxDepth > 1 && (
                <div className="mt-1 text-[9px] text-amber-400">
                  ⚡ multiplelayer穿透（{maxDepth} layer）——canaccessmostdeeplayer beacon placeinnetsegment
                </div>
              )}
            </div>

            {/* tunneldetailstable */}
            <table className="w-full">
              <thead className="text-zinc-500">
                <tr className="text-left border-b border-zinc-800">
                  <th className="py-1 pl-2">host</th>
                  <th>intranet IP</th>
                  <th>远journeyport</th>
                  <th>chainroute</th>
                  <th>status</th>
                  <th>whentime</th>
                </tr>
              </thead>
              <tbody>
                {state.tunnels.map((t, i) => (
                  <tr key={i} className="border-b border-zinc-800/60">
                    <td className="py-0.5 pl-2 font-semibold text-blue-400">{t.hostname}</td>
                    <td className="font-mono text-zinc-300">{t.internal_ip}</td>
                    <td className="font-mono text-zinc-400">:{t.remote_port}</td>
                    <td className="text-zinc-400">{t.chain.join(" → ")}</td>
                    <td>
                      <span className={`rounded px-1 ${t.status === "active" ? "bg-green-500/15 text-green-400" : "bg-red-500/15 text-red-400"}`}>
                        {t.status}
                      </span>
                    </td>
                    <td className="text-zinc-500">{t.created_at}</td>
                  </tr>
                ))}
              </tbody>
            </table>

            {/* useuseinstruction */}
            <div className="rounded border border-zinc-700 bg-zinc-800/50 p-2 text-[10px] text-zinc-400">
              <div className="mb-1 font-semibold">useusewayway</div>
              <div>1. 浏览device/代理tool（Burp/curl/浏览device）connection <code className="rounded bg-zinc-900 px-1">socks5://127.0.0.1:{state.socks_port}</code></div>
              <div>2. alltrafficwillthroughpassedtargetmachineenterthatintranet</div>
              <div>3. multiplelayerscenario：firstfor DMZ layer beacon buildtunnel，againforintranet beacon buildtunnel（chaintype）</div>
            </div>
          </div>
        ) : (
          <div className="flex h-full items-center justify-center">
            <div className="text-center text-zinc-500">
              <GlobeIcon className="mx-auto mb-2 size-10 opacity-20" />
              <div className="text-sm">temporarynotunnel</div>
              <div className="mt-1 text-[10px] opacity-50">
                point「establishtunnel」——SOCKS5 inplatformstart + targetmachine socat bounce back<br/>
                完成after浏览device连 socks5://127.0.0.1:{socksPort} i.e.can穿透intranet
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
