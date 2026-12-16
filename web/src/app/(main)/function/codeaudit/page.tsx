"use client";

// codeaudit/page.tsx — source codeaudit：uploadsource code zip（XHR enterdegreeitem，supportbigpackage）→ onekeycreateaudittask。
// audittaskhere agent onlyreadsource code（Read/Grep/Glob），toolfacebytaskreceiveport：notoutputnet、notexecutioncommand。
import * as React from "react";
import Link from "next/link";

import { FileCode2Icon, FolderArchiveIcon, Loader2Icon, Trash2Icon, UploadIcon } from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { cn } from "@/lib/utils";
import type { CodeUpload } from "@/lib/types";

function fmtSize(n: number): string {
  if (n >= 1 << 30) return (n / (1 << 30)).toFixed(2) + " GB";
  if (n >= 1 << 20) return (n / (1 << 20)).toFixed(1) + " MB";
  if (n >= 1 << 10) return (n / (1 << 10)).toFixed(1) + " KB";
  return n + " B";
}

export default function CodeAuditPage() {
  const [uploads, setUploads] = React.useState<CodeUpload[]>([]);
  const [file, setFile] = React.useState<File | null>(null);
  const [progress, setProgress] = React.useState(-1); // -1=empty闲，0-100=uploading
  const [focus, setFocus] = React.useState("");
  const [creating, setCreating] = React.useState("");

  const load = React.useCallback(() => {
    api.codeUploadsList().then(setUploads).catch(() => undefined);
  }, []);
  React.useEffect(() => {
    load();
  }, [load]);

  const upload = () => {
    if (!file) return;
    setProgress(0);
    const xhr = new XMLHttpRequest();
    xhr.open("POST", "/api/codeaudit/upload");
    xhr.setRequestHeader("Authorization", `Bearer ${localStorage.getItem("forang_token") || ""}`);
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) setProgress(Math.round((e.loaded / e.total) * 100));
    };
    xhr.onload = () => {
      setProgress(-1);
      try {
        const j = JSON.parse(xhr.responseText);
        if (xhr.status >= 400) {
          toast.error(j.error || `uploadfailed（HTTP ${xhr.status}）`);
          return;
        }
        toast.success(`alreadysolvecompress ${j.file_count} countfile（${fmtSize(j.total_bytes)}）`);
        setFile(null);
        load();
      } catch {
        toast.error("uploadresponseparsefailed");
      }
    };
    xhr.onerror = () => {
      setProgress(-1);
      toast.error("uploadfailed：networkinbreak（bigpackageuploadpleaseconfirmnetworkstableset，limit 2GB）");
    };
    const fd = new FormData();
    fd.append("file", file);
    xhr.send(fd);
  };

  const createTask = (u: CodeUpload) => {
    setCreating(u.id);
    api
      .codeAuditCreateTask(u.id, focus)
      .then((r) => {
        toast.success(`audittask #${r.task_id} alreadycreateandstartexecution`);
        load();
      })
      .catch((e) => toast.error(e.message))
      .finally(() => setCreating(""));
  };

  const open = uploads.filter((u) => !u.task_id);
  const used = uploads.filter((u) => u.task_id);

  return (
    <div className="flex min-w-0 flex-1 flex-col gap-4 p-4 sm:p-6">
      <div>
        <h1 className="flex items-center gap-2 text-lg font-semibold">
          <FileCode2Icon className="size-5" /> source codeaudit
        </h1>
        <p className="text-sm text-muted-foreground">
          uploadsource code zip → AI staticaudit：interfaceclearpointandpermissiondetermine、SQL injection / commandexecution / unauthorized / path穿越 / hardencodingcredential，
          eachvulnerabilitycarry file:rownumber + codefragment。audittasknotoutputnet、notexecutioncommand，conclusionallbysource codeevidence支撑。
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base"><FolderArchiveIcon className="size-4" /> uploadsource codepackage</CardTitle>
          <CardDescription>onlysupport .zip，limit 2GB / solvecompressafter 6GB / 30 ten thousandfile。uploadafterimmediatelysolvecompress，createtaskwhen搬entertaskdirectory。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex flex-wrap items-end gap-3">
            <div className="min-w-64 flex-1">
              <Label className="text-xs">source code zip</Label>
              <Input
                type="file"
                accept=".zip"
                onChange={(e) => setFile(e.target.files?.[0] ?? null)}
                className="mt-1"
              />
              {file ? (
                <p className="mt-1 text-xs text-muted-foreground">
                  {file.name} · {fmtSize(file.size)}
                </p>
              ) : null}
            </div>
            <Button onClick={upload} disabled={!file || progress >= 0}>
              {progress >= 0 ? <Loader2Icon className="mr-1 size-4 animate-spin" /> : <UploadIcon className="mr-1 size-4" />}
              {progress >= 0 ? `uploading ${progress}%` : "uploadandsolvecompress"}
            </Button>
          </div>
          {progress >= 0 ? (
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
              <div className="h-full bg-primary transition-all" style={{ width: `${progress}%` }} />
            </div>
          ) : null}
          <div>
            <Label className="text-xs">auditheavypoint（optional，keepemptyfullfaceaudit）</Label>
            <Input
              className="mt-1"
              placeholder="such as：heavypointcheck订singleinterfaceof越权and支付金forehead篡change"
              value={focus}
              onChange={(e) => setFocus(e.target.value)}
            />
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">waitauditsource code（{open.length}）</CardTitle>
          <CardDescription>uploadaftercanrandomwhencreateaudittask；refreshpagenotloselose。</CardDescription>
        </CardHeader>
        <CardContent className="space-y-2">
          {open.length === 0 ? (
            <p className="py-6 text-center text-sm text-muted-foreground">temporarynowaitauditsource code——upload zip start。</p>
          ) : (
            open.map((u) => (
              <div key={u.id} className="flex flex-wrap items-center gap-3 rounded-md border p-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{u.filename}</p>
                  <p className="text-xs text-muted-foreground">
                    {u.file_count} file · {fmtSize(u.total_bytes)} · {u.created_at}
                    {u.entries?.length ? ` · toplayer: ${u.entries.slice(0, 5).join("、")}${u.entries.length > 5 ? "…" : ""}` : ""}
                  </p>
                </div>
                <Button size="sm" disabled={creating === u.id} onClick={() => createTask(u)}>
                  {creating === u.id ? <Loader2Icon className="mr-1 size-3.5 animate-spin" /> : <FileCode2Icon className="mr-1 size-3.5" />}
                  {creating === u.id ? "createin…" : "startaudit"}
                </Button>
                <Button size="sm" variant="ghost" onClick={() => api.codeUploadDelete(u.id).then(load).catch((e) => toast.error(e.message))}>
                  <Trash2Icon className="size-3.5" />
                </Button>
              </div>
            ))
          )}
        </CardContent>
      </Card>

      {used.length > 0 ? (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">alreadyaudit（{used.length}）</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {used.map((u) => (
              <div key={u.id} className="flex items-center gap-3 rounded-md border p-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm">{u.filename}</p>
                  <p className="text-xs text-muted-foreground">{u.file_count} file · {fmtSize(u.total_bytes)}</p>
                </div>
                {u.task_id ? (
                  <div className="flex items-center gap-2">
                    <Badge variant="outline" className={cn(
                      "text-[10px]",
                      u.task_status === "done" ? "border-green-500/40 text-green-600" : "border-blue-500/40 text-blue-600",
                    )}>
                      {u.task_status === "done" ? "auditcomplete" : u.task_status === "running" ? "auditin" : u.task_status === "failed" ? "failed" : u.task_status || "—"}
                    </Badge>
                    <Link
                      href={`/function/tasks/detail?id=${u.task_id}`}
                      className="text-sm text-primary hover:underline"
                    >
                      #{u.task_id} →
                    </Link>
                  </div>
                ) : null}
              </div>
            ))}
          </CardContent>
        </Card>
      ) : null}
    </div>
  );
}
