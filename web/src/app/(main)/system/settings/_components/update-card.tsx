"use client";

import * as React from "react";

import {
  CheckCircle2Icon,
  DownloadIcon,
  ExternalLinkIcon,
  RefreshCwIcon,
  RotateCcwIcon,
  TriangleAlertIcon,
} from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { api, sseConnect } from "@/lib/api";
import type { UpdateCheck, UpdateProgress } from "@/lib/types";

/** etcwaitnewversionabovethreadofmostlongwhentime。onesecondaryupgradelevelneedthroughpassedthreesecondaryprocessstart（temporaryexist → switchinstall → newversion），
 *  eachsecondaryallissecondlevel，threeminuteenoughcoverage慢磁diskand Docker allowdeviceheavybuild。 */
const RESTART_TIMEOUT_MS = 180_000;

function humanSize(n?: number): string {
  if (!n || n <= 0) return "";
  const units = ["B", "KB", "MB", "GB"];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

export function UpdateCard() {
  const [info, setInfo] = React.useState<UpdateCheck | null>(null);
  const [checking, setChecking] = React.useState(true);
  const [progress, setProgress] = React.useState<UpdateProgress | null>(null);
  // and progress divideopen：temporaryexistcompleteafterprocessthennot了，SSE sessionbreak，thiswhenneedcuttoroundinquire /api/health。
  const [restarting, setRestarting] = React.useState(false);
  const [busy, setBusy] = React.useState(false);

  // quiet samewhendecidesetneednotneedbypassafterendbufferexist：enterpagewhenofautomaticcheckusebufferexist（topbar刚checkpassed），
  // usermanualpoint「checkupdate」thenstrongmakebacksource，elsethen刚sendclothofversionneedetcbufferexistexpiredjustlookgetto。
  const check = React.useCallback((quiet = false) => {
    setChecking(true);
    api
      .checkUpdate(!quiet)
      .then((r) => {
        setInfo(r);
        if (!quiet) {
          if (r.error) toast.error("checkupdatefailed：" + r.error);
          else if (r.has_update) toast.success(`discoverynewversion ${r.latest}`);
          else if (r.comparable) toast.success("currentalreadyismostnewversion");
        }
      })
      .catch((e) => {
        if (!quiet) toast.error("checkupdatefailed：" + (e as Error).message);
      })
      .finally(() => setChecking(false));
  }, []);

  React.useEffect(() => {
    check(true);
  }, [check]);

  // roundinquire /api/health straighttoversionnumberchange。
  //
  // judgeaccording tomustis"versionchange了"andnotis"canconnectabove了"：switchinstallpassedjourneyinoldversionsession短temporarygroundheavynewseemonesecondary
  // （thatonesecondaryonly负责to forang.new switchabovego然after立刻exitoutput），onlylookconnectpassabilitysessionmistakejudgesuccess。
  const waitForNewVersion = React.useCallback(async (fromVersion: string) => {
    setRestarting(true);
    const deadline = Date.now() + RESTART_TIMEOUT_MS;
    while (Date.now() < deadline) {
      await sleep(2000);
      try {
        const r = await fetch("/api/health", { cache: "no-store" });
        if (r.ok) {
          const j = (await r.json()) as { version?: string };
          if (j.version && j.version !== fromVersion) {
            toast.success(`alreadyupdateto ${j.version}，correctinheavynewloadpage`);
            await sleep(800);
            window.location.reload();
            return;
          }
        }
      } catch {
        // heavystartwindowinsideconnectnotaboveispredictperiodof，continueroundinquire。
      }
    }
    setRestarting(false);
    toast.error("etcwaitserviceheavystarttimeout。pleasecheckafterendlog，orconfirm forang ispasspassed start.sh / start.bat startof。");
  }, []);

  // 订阅updateenterdegree。SSE notgo Next of /api heavywrite（thatlayersessionbuffer，eventpushnotoutputcome）。
  const openStream = React.useCallback(
    (fromVersion: string) => {
      let es: EventSource | null = null;
      sseConnect("/api/update/stream").then((s) => {
        es = s;
        s.onmessage = (ev) => {
          let p: UpdateProgress;
          try {
            p = JSON.parse(ev.data) as UpdateProgress;
          } catch {
            return;
          }
          setProgress(p);
          if (p.phase === "failed") {
            s.close();
            setBusy(false);
            toast.error("updatefailed：" + (p.error || p.message));
            return;
          }
          if (p.phase === "staged") {
            s.close();
            void waitForNewVersion(fromVersion);
          }
        };
        s.onerror = () => {
          // processexitoutputwhen SSE inevitablebreakopen。such asresultalreadythroughenteretcwaitheavystart，thisbelongatcorrectusuallyappearimage，
          // exchangeto /api/health roundinquirecontinuedeterminei.e.can。
          s.close();
        };
      });
      return () => es?.close();
    },
    [waitForNewVersion],
  );

  const doUpdate = () => {
    if (!info) return;
    const from = info.current;
    const ok = window.confirm(
      `confirmupdateto ${info.latest}？\n\n` +
        "updatesessionheavystartjourneysequence，correctinrunoftasksessionbyinbreak。\n" +
        (info.mode === "docker"
          ? "\n注meaning：allowdeviceinsideupdateonlyreplaceswitchjourneysequencethisbody，will notupdateimagehereof playwright / nmap etctoolchain；" +
            "ifnewversiondependencynewtool，pleasechangeuse docker compose pull。"
          : ""),
    );
    if (!ok) return;

    setBusy(true);
    setProgress({ phase: "downloading", percent: 0, message: "准备in…" });
    const closeStream = openStream(from);
    api.applyUpdate().catch((e) => {
      closeStream();
      setBusy(false);
      setProgress(null);
      toast.error("startupdatefailed：" + (e as Error).message);
    });
  };

  const doRollback = () => {
    if (!info) return;
    if (
      !window.confirm(
        "rollbacktoaboveoneversion？\n\njourneysequencesessionheavystart，correctinrunoftasksessionbyinbreak。\n注meaning：databasestructurewill notbackexit，oldversioncancanunable toidentifynewversionwriteenterofdata。",
      )
    )
      return;
    const from = info.current;
    setBusy(true);
    api
      .rollbackUpdate()
      .then(() => {
        toast.success("alreadyswitchtoaboveoneversion，correctinheavystart…");
        void waitForNewVersion(from);
      })
      .catch((e) => {
        setBusy(false);
        toast.error("rollbackfailed：" + (e as Error).message);
      });
  };

  const phase = progress?.phase;
  const showProgress = busy || restarting;
  // onlyhavedownloadranksegmentgetgettorealhundreddividecompare（by Content-Length calculate）。check/solvecompress/etcwaitheavystartallis
  // whenlongnotcanknowofranksegment，enterdegreeitemfillfullandaddcount脉冲move画tableshow"in忙but说not准stillneedmultiple久"。
  const downloading = !restarting && phase === "downloading";
  const pct = downloading ? Math.max(progress?.percent ?? 0, 0) : 100;

  return (
    // settingspageismultiplecolumn瀑clothflowclothscope，cardselfself负责rowtime距andprohibitcrosscolumnbreakopen（see page.tsx ofcomment）。
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <DownloadIcon className="size-4" />
          versionandupdate
        </CardTitle>
        <CardDescription>from GitHub checkandsafeinstallnewversion。updatesessionheavystartjourneysequence，correctinrunoftasksessionbyinbreak。</CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <span className="text-muted-foreground">currentversion</span>
          <Badge variant="secondary" className="font-mono">
            {info?.current ?? "…"}
          </Badge>
          {info && (
            <>
              <Badge variant="outline" className="font-mono">
                {info.os}/{info.arch}
              </Badge>
              <Badge variant="outline">{info.mode === "docker" ? "Docker" : "standalonejourneysequence"}</Badge>
            </>
          )}
          {info?.latest && (
            <>
              <span className="text-muted-foreground">mostnewversion</span>
              <Badge variant={info.has_update ? "default" : "secondary"} className="font-mono">
                {info.latest}
              </Badge>
            </>
          )}
          {info?.html_url && (
            <a
              href={info.html_url}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1 text-xs text-muted-foreground underline-offset-4 hover:underline"
            >
              changelog <ExternalLinkIcon className="size-3" />
            </a>
          )}
        </div>

        {info?.boot_notice && (
          <p className="flex items-start gap-2 rounded-md border border-amber-500/40 bg-amber-500/10 p-2 text-xs text-amber-700 dark:text-amber-400">
            <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
            {info.boot_notice}
          </p>
        )}

        {info?.error && (
          <p className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/10 p-2 text-xs text-destructive">
            <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
            unable toconnection GitHub：{info.error}
            {"　"}caninabovewayconfigurationfullscopeproxyafterretry。
          </p>
        )}

        {info && !info.comparable && info.reason && <p className="text-xs text-muted-foreground">{info.reason}</p>}

        {info?.has_update && info.asset_available === false && (
          <p className="flex items-start gap-2 rounded-md border border-destructive/40 bg-destructive/10 p-2 text-xs text-destructive">
            <TriangleAlertIcon className="mt-0.5 size-3.5 shrink-0" />
            {info.latest} nomentionsupply {info.os}/{info.arch} ofsendclothpackage（lack {info.asset}），unable toautomaticupdate。
          </p>
        )}

        {info?.has_update && info.asset_available !== false && (
          <p className="text-xs text-muted-foreground">
            willdownload <span className="font-mono">{info.asset}</span>
            {info.size ? `（${humanSize(info.size)}）` : ""}，check SHA256 and冒烟testafterjustsessionreplaceswitch，failedautomatickeepcurrentversion。
          </p>
        )}

        {info && !info.has_update && info.comparable && !info.error && (
          <p className="flex items-center gap-2 text-xs text-muted-foreground">
            <CheckCircle2Icon className="size-3.5 text-emerald-600" />
            currentalreadyismostnewversion。
          </p>
        )}

        {info?.mode === "docker" && info.has_update && (
          <p className="text-xs text-muted-foreground">
            Docker belowofupdateonlyreplaceswitchjourneysequencethisbody，notupdateimagehereof playwright / nmap etctoolchain，and
            <span className="font-mono"> docker compose up -d </span>
            heavybuildallowdeviceaftersessionexitbackimageselfcarryofversion。needneedconnectimageonestartupgradelevelpleaseexecution
            <span className="font-mono">  docker compose pull forang &amp;&amp; docker compose up -d forang</span>。
          </p>
        )}

        {showProgress && (
          <div className="space-y-1.5">
            <Progress value={pct} className={downloading ? undefined : "animate-pulse"} />
            <p className="text-xs text-muted-foreground">
              {restarting ? "correctinheavystartandshouldusenewversion，please稍候（pagesessionautomaticrefresh）…" : progress?.message}
            </p>
          </div>
        )}

        <div className="flex flex-wrap gap-2">
          <Button variant="outline" size="sm" onClick={() => check(false)} disabled={checking || busy || restarting}>
            <RefreshCwIcon className={checking ? "size-4 animate-spin" : "size-4"} />
            checkupdate
          </Button>
          <Button
            size="sm"
            onClick={doUpdate}
            disabled={busy || restarting || !info?.has_update || info?.asset_available === false}
          >
            <DownloadIcon className="size-4" />
            {info?.has_update
              ? `updateto ${info.latest}`
              : info?.comparable && !info?.error
                ? "alreadyismostnew"
                : "immediatelyupdate"}
          </Button>
          {info?.has_backup && (
            <Button variant="ghost" size="sm" onClick={doRollback} disabled={busy || restarting}>
              <RotateCcwIcon className="size-4" />
              rollbacktoaboveoneversion
            </Button>
          )}
        </div>

        <p className="text-xs text-muted-foreground">
          onekeyupdatedependency守护scriptthisheavystartjourneysequence。pleasepasspassed <span className="font-mono">start.sh</span>（Windows is
          <span className="font-mono"> start.bat</span>）start FORANG；directrun forang thisbodywhen，journeysequenceexitoutputafterwill notbyautomaticpullstart。
        </p>
      </CardContent>
    </Card>
  );
}
