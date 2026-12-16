// knowledge base —— taskfinal stateautomatic蒸馏沉淀 + crosstasksearchrepeatuse（portself AI-PENTEST knowledge module）。
// 左：summarycolumntable（search/status/systemcount）；右：selectinsummary markdown details + heavynewgenerate。
// agent sidesamesourcecapabilityis kb_search tool（opennewtaskfrontcheckpassed往沉淀）。
"use client";

import React from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, type DictEntry, type KBSummary, type KBSummaryDetail } from "@/lib/api";
import { BookOpen, PlayIcon, RefreshCw, DownloadIcon, PlusIcon, TrashIcon } from "lucide-react";

export default function KnowledgePage() {
  const [mod, setMod] = React.useState<"summaries" | "dicts">("summaries");
  return (
    <div className="space-y-4 p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="flex items-center gap-2 text-xl font-semibold tracking-tight">
          <BookOpen className="size-5" /> knowledge base
        </h1>
        <div className="flex gap-1 rounded border p-0.5 text-sm">
          {([["summaries", "experiencesummary"], ["dicts", "characterclassicinheart"]] as const).map(([k, label]) => (
            <button
              key={k}
              className={`rounded px-3 py-1 ${mod === k ? "bg-muted font-semibold" : "text-muted-foreground hover:bg-muted/50"}`}
              onClick={() => setMod(k)}
            >
              {label}
            </button>
          ))}
        </div>
      </div>
      {mod === "summaries" ? <SummariesModule /> : <DictsModule />}
    </div>
  );
}

function SummariesModule() {
  const [q, setQ] = React.useState("");
  const [list, setList] = React.useState<KBSummary[]>([]);
  const [ov, setOv] = React.useState<{ total: number; done: number; failed: number; vulns: number; chunks: number } | null>(null);
  const [cur, setCur] = React.useState<KBSummaryDetail | null>(null);
  const [busy, setBusy] = React.useState(false);
  const searchDeb = React.useRef<ReturnType<typeof setTimeout> | null>(null);

  const load = React.useCallback(async (query?: string) => {
    try {
      const [o, l] = await Promise.all([api.kbOverview(), api.kbSummaries(query)]);
      setOv(o);
      setList(l.data || []);
    } catch {
      /* ignore */
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  const onSearch = (v: string) => {
    setQ(v);
    if (searchDeb.current) clearTimeout(searchDeb.current);
    searchDeb.current = setTimeout(() => load(v.trim() || undefined), 300);
  };

  const openDetail = async (taskId: number) => {
    try {
      const r = await api.kbSummaryDetail(taskId);
      setCur(r.data || null);
    } catch (e) {
      window.alert(e instanceof Error ? e.message : "loadfailed");
    }
  };

  const regen = async (taskId: number) => {
    if (!window.confirm(`heavynewgeneratetask #${taskId} ofknowledgesummary？（LLM truerun，约 30-120 second）`)) return;
    setBusy(true);
    try {
      await api.kbRegenerate(taskId);
      window.alert("alreadysubmitheavynewgenerate，稍afterrefreshview");
      setTimeout(() => load(q.trim() || undefined), 5000);
    } catch (e) {
      window.alert("failed: " + (e instanceof Error ? e.message : String(e)));
    } finally {
      setBusy(false);
    }
  };

  const statusColor = (st: string) =>
    st === "done" ? "bg-green-500/15 text-green-600" : st === "failed" ? "bg-red-500/15 text-red-500" : "bg-amber-500/15 text-amber-500";

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center justify-end gap-2">
        <div className="flex items-center gap-2 text-xs text-muted-foreground">
          {ov && (
            <>
              <span className="rounded bg-muted px-2 py-1">summary {ov.total}（success {ov.done} / lowerlevel {ov.failed}）</span>
              <span className="rounded bg-muted px-2 py-1">沉淀vulnerability {ov.vulns}</span>
              <span className="rounded bg-muted px-2 py-1">searchintroducechunk {ov.chunks}</span>
            </>
          )}
          <Button variant="outline" size="sm" onClick={() => load(q.trim() || undefined)}>
            <RefreshCw className="mr-1 size-4" /> refresh
          </Button>
        </div>
      </div>

      <div className="rounded border bg-muted/30 p-3 text-xs text-muted-foreground">
        mechanism：taskfinal state（done/failed/timeout）automatic蒸馏becomefour章knowledgesummary —— execution概况 / vulnerabilityandcanrepeatusehandway（containtargetand
        PoC）/ experience教训 / belowsecondarysuggestion；LLM failedautomaticlowerleveltemplate。蒸馏samewhento findings/facts hereofpath、credential、parametername沉淀entercharacterclassicinheart；agent canuse kb_search / dict_query searchrepeatuse。
      </div>

      <div className="grid gap-3 md:grid-cols-3">
        <Card className="md:col-span-1">
          <CardHeader className="py-2">
            <CardTitle className="text-sm">
              <Input className="h-7 text-xs" placeholder="searchtitle/body…" value={q} onChange={(e) => onSearch(e.target.value)} />
            </CardTitle>
          </CardHeader>
          <CardContent className="max-h-[620px] space-y-1 overflow-auto p-2">
            {list.length === 0 && (
              <div className="py-8 text-center text-xs text-muted-foreground">
                temporarynosummary。taskcomplete结after 30 secondinsideautomatic蒸馏；alsocanindetailspagepointheavynewgenerate。
              </div>
            )}
            {list.map((it) => (
              <div
                key={it.task_id}
                className={`cursor-pointer rounded border p-2 text-xs hover:bg-muted/60 ${cur?.task_id === it.task_id ? "border-primary bg-muted" : ""}`}
                onClick={() => openDetail(it.task_id)}
              >
                <div className="flex items-center justify-between gap-1">
                  <span className="truncate font-medium">{it.title || `task #${it.task_id}`}</span>
                  <span className={`shrink-0 rounded px-1 ${statusColor(it.status)}`}>{it.status}</span>
                </div>
                <div className="mt-0.5 flex items-center gap-2 text-[10px] text-muted-foreground">
                  <span>#{it.task_id}</span>
                  <span>vulnerability {it.vuln_count}</span>
                  <span>memory {it.fact_count}</span>
                  <span>{it.updated_at}</span>
                  {it.source === "manual" && <span className="rounded bg-blue-500/15 px-1 text-blue-500">manual</span>}
                </div>
              </div>
            ))}
          </CardContent>
        </Card>

        <Card className="md:col-span-2">
          <CardHeader className="flex flex-row items-center justify-between py-2">
            <CardTitle className="text-sm">{cur ? cur.title || `task #${cur.task_id}` : "summarydetails"}</CardTitle>
            {cur && (
              <Button variant="outline" size="sm" onClick={() => regen(cur.task_id)} disabled={busy}>
                <PlayIcon className="mr-1 size-4" /> heavynewgenerate
              </Button>
            )}
          </CardHeader>
          <CardContent className="p-2">
            {!cur && <div className="py-16 text-center text-sm text-muted-foreground">（左sideselectoneitemsummaryview）
              {list.length === 0 ? (
                <div className="mt-4 rounded-md border border-dashed p-3 text-left text-xs text-muted-foreground">
                  <p className="mb-1.5 font-medium text-foreground">stillnoknowledge沉淀 —— threetypewaystart：</p>
                  <ol className="list-decimal space-y-1 pl-4">
                    <li>runcompleteonecountpenetrationtask，final stateautomatic蒸馏four章节summary（execution概况/canrepeatusehandway/experience教训/belowsecondarysuggestion）</li>
                    <li>forwordherelet Agent use <code className="rounded bg-muted px-1">kb_search</code> repeatusehistoryexperience、<code className="rounded bg-muted px-1">dict_query</code> checkgeneratelongcharacterclassic</li>
                    <li>taskreportdeliverafter，sameclasstargetagaintestwhenautomaticcarryabovethissomeexperience，越use越准</li>
                  </ol>
                </div>
              ) : null}</div>}
            {cur && (
              <>
                {cur.status === "failed" && cur.error && (
                  <div className="mb-2 rounded border border-amber-500/40 bg-amber-500/10 p-2 text-xs text-amber-600">
                    LLM 蒸馏failedalreadylowerleveltemplate：{cur.error}
                  </div>
                )}
                <pre className="max-h-[580px] overflow-auto whitespace-pre-wrap rounded bg-muted/40 p-3 font-mono text-xs leading-relaxed">
                  {cur.summary_md || "（emptysummary）"}
                </pre>
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

// ==================== characterclassicinheart ====================

const DICT_KINDS: { key: string; label: string }[] = [
  { key: "path", label: "path/directory/API" },
  { key: "user", label: "username" },
  { key: "pass", label: "password" },
  { key: "param", label: "sensitiveparameter" },
  { key: "subdomain", label: "subdomain" },
];

function DictsModule() {
  const [kind, setKind] = React.useState("path");
  const [q, setQ] = React.useState("");
  const [entries, setEntries] = React.useState<DictEntry[]>([]);
  const [counts, setCounts] = React.useState<Record<string, number>>({});
  const [addOpen, setAddOpen] = React.useState(false);
  const [addValues, setAddValues] = React.useState("");
  const [addNote, setAddNote] = React.useState("");
  const searchDeb = React.useRef<ReturnType<typeof setTimeout> | null>(null);

  const load = React.useCallback(async (k: string, query?: string) => {
    try {
      const r = await api.kbDicts(k, query);
      setEntries(r.data || []);
      setCounts(r.counts || {});
    } catch {
      /* ignore */
    }
  }, []);

  React.useEffect(() => {
    load(kind);
  }, [kind, load]);

  const onSearch = (v: string) => {
    setQ(v);
    if (searchDeb.current) clearTimeout(searchDeb.current);
    searchDeb.current = setTimeout(() => load(kind, v.trim() || undefined), 300);
  };

  const add = async () => {
    if (!addValues.trim()) return;
    try {
      const r = await api.kbDictCreate({ kind, values: addValues, note: addNote });
      setAddOpen(false);
      setAddValues("");
      setAddNote("");
      load(kind, q.trim() || undefined);
      window.alert(`alreadyappend ${r.added} item`);
    } catch (e) {
      window.alert("failed: " + (e instanceof Error ? e.message : String(e)));
    }
  };

  const remove = async (id: number) => {
    if (!window.confirm("deletethisentry？（built-intypesubnotcandelete）")) return;
    try {
      await api.kbDictDelete(id);
      load(kind, q.trim() || undefined);
    } catch (e) {
      window.alert("failed: " + (e instanceof Error ? e.message : String(e)));
    }
  };

  const exportDict = async () => {
    try {
      const token = localStorage.getItem("forang_token") || "";
      const resp = await fetch(api.kbDictExportUrl(kind), { headers: { Authorization: `Bearer ${token}` } });
      const blob = await resp.blob();
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = `dict-${kind}.txt`;
      a.click();
      URL.revokeObjectURL(a.href);
    } catch (e) {
      window.alert("exportfailed: " + (e instanceof Error ? e.message : String(e)));
    }
  };

  return (
    <div className="space-y-3">
      <div className="rounded border bg-muted/30 p-3 text-xs text-muted-foreground">
        fiveclasscharacterclassic沉淀repeatuse：<b>path/directory/API</b>（directoryand API sameconstruct，systemoneisoneclass）、username、password、sensitiveparameter、subdomain。
        threeroute沉淀：task蒸馏automaticmentionget findings/facts hereofpathandcredential；directoryscanhitautomaticback灌（hitsecondarycount越刷越high）；
        agent use dict_add mainmoverecord。directoryscandefaultconnectusethischaracterclassic（hitmultipleofpathexcellentfirsttest）。export txt candirect喂 hydra / dirsearch / Intruder。
      </div>

      <div className="flex flex-wrap items-center gap-2">
        {DICT_KINDS.map((k) => (
          <button
            key={k.key}
            className={`rounded px-2.5 py-1 text-sm ${kind === k.key ? "bg-muted font-semibold" : "text-muted-foreground hover:bg-muted/50"}`}
            onClick={() => setKind(k.key)}
          >
            {k.label}（{counts[k.key] || 0}）
          </button>
        ))}
        <div className="ml-auto flex items-center gap-2">
          <Input
            className="h-8 w-44 text-xs"
            placeholder="searchvalue/instruction/abovebelowtext…"
            value={q}
            onChange={(e) => onSearch(e.target.value)}
          />
          <Button variant="outline" size="sm" onClick={() => setAddOpen(!addOpen)}>
            <PlusIcon className="mr-1 size-4" /> append
          </Button>
          <Button variant="outline" size="sm" onClick={exportDict}>
            <DownloadIcon className="mr-1 size-4" /> export
          </Button>
        </div>
      </div>

      {addOpen && (
        <Card>
          <CardContent className="space-y-2 p-3 text-sm">
            <div className="text-xs text-muted-foreground">
              batchvolumeappendto「{DICT_KINDS.find((k) => k.key === kind)?.label}」：eachrowoneitem
            </div>
            <textarea
              className="h-28 w-full rounded border bg-transparent p-2 font-mono text-xs"
              value={addValues}
              onChange={(e) => setAddValues(e.target.value)}
              placeholder={kind === "path" ? "/actuator/env\n/admin/login" : "admin\ntest"}
            />
            <Input className="text-xs" placeholder="instruction（optional，such as：nacos defaultportcause）" value={addNote} onChange={(e) => setAddNote(e.target.value)} />
            <Button size="sm" onClick={add}>submit</Button>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardContent className="p-2">
          <table className="w-full text-xs">
            <thead>
              <tr className="border-b text-left text-muted-foreground">
                <th className="py-1.5">value</th>
                <th className="w-14">hit</th>
                {kind === "path" && <th className="w-14">status</th>}
                <th className="w-20">source</th>
                <th className="w-32">abovebelowtext</th>
                <th className="w-28">instruction</th>
                <th className="w-24">update</th>
                <th className="w-8" />
              </tr>
            </thead>
            <tbody>
              {entries.length === 0 && (
                <tr>
                  <td colSpan={8} className="py-6 text-center text-muted-foreground">
                    temporarynoentry
                  </td>
                </tr>
              )}
              {entries.map((e) => (
                <tr key={e.id} className="border-b border-border/40">
                  <td className="py-1 font-mono">
                    {kind === "path" ? "/" + e.value.replace(/^\/+/, "") : e.value}
                  </td>
                  <td className={e.hit_count > 1 ? "font-semibold text-green-600" : "text-muted-foreground"}>{e.hit_count}</td>
                  {kind === "path" && (
                    <td>
                      {e.last_status > 0 && (
                        <span
                          className={`rounded px-1 ${
                            e.last_status < 300
                              ? "bg-green-500/15 text-green-600"
                              : e.last_status < 400
                                ? "bg-amber-500/15 text-amber-500"
                                : "bg-orange-500/15 text-orange-500"
                          }`}
                        >
                          {e.last_status}
                        </span>
                      )}
                    </td>
                  )}
                  <td>
                    <span className="rounded bg-muted px-1 text-[10px] text-muted-foreground">{e.source}</span>
                  </td>
                  <td className="truncate text-muted-foreground" title={e.context}>{e.context || "-"}</td>
                  <td className="truncate text-muted-foreground" title={e.note}>{e.note || "-"}</td>
                  <td className="text-muted-foreground">{e.updated_at}</td>
                  <td>
                    {e.source !== "builtin" && (
                      <button title="delete" onClick={() => remove(e.id)}>
                        <TrashIcon className="size-3.5 text-red-400" />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>
    </div>
  );
}
