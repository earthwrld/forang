"use client";

// update-banner.tsx — loginafterautomaticchecknewversionandprompt：
//   loginentermainboundaryface → delay 8s silentcheck /api/update/check（not force，hitserviceendbufferexist）
//   → havenewversionandassetcanuse → 右below角non阻塞promptitem（currentversion → mostnewversion，
//     「goupdate」skipsystemsettingspage，「belowsecondaryagain说」close；eachversiononlypromptonesecondary，record localStorage）。
//   GitHub notcanreach/alreadyismostnew/opensendconstructbuildnotcancompare → silent，absolutelynothit扰。

import * as React from "react";
import Link from "next/link";

import { ArrowUpCircleIcon, XIcon } from "lucide-react";

import { api } from "@/lib/api";

const DISMISS_KEY = "forang.update.dismissed";

export function UpdateBanner() {
  const [update, setUpdate] = React.useState<{ current: string; latest: string } | null>(null);

  React.useEffect(() => {
    // loginfallstableafteragaincheck：avoidopenfirst屏 API 竞争；failedsilent（离thread/intranetdeployisusuallystate）。
    const timer = setTimeout(() => {
      api
        .checkUpdate()
        .then((r) => {
          if (!r || r.error || !r.latest || !r.has_update) return;
          // thisplatformsendclothpackagelacklose（such asonlysend了source code）alsonotprompt——point了alsoinstallnotabove。
          if (r.asset_available === false) return;
          // eachversiononlypromptonesecondary；userpointpassed「belowsecondaryagain说」ofversionnotagain弹。
          try {
            if (localStorage.getItem(DISMISS_KEY) === r.latest) return;
          } catch {
            /* localStorage notcanuselightusuallyprompt */
          }
          setUpdate({ current: r.current || "dev", latest: r.latest });
        })
        .catch(() => undefined);
    }, 8000);
    return () => clearTimeout(timer);
  }, []);

  if (!update) return null;

  return (
    <div className="fixed bottom-4 right-4 z-50 w-80 rounded-lg border border-primary/30 bg-card p-3 shadow-lg">
      <div className="flex items-start gap-2">
        <ArrowUpCircleIcon className="mt-0.5 size-5 shrink-0 text-primary" />
        <div className="min-w-0 flex-1">
          <p className="text-sm font-medium">discoverynewversion {update.latest}</p>
          <p className="mt-0.5 text-xs text-muted-foreground">
            current {update.current} → {update.latest}，suggestionupdate获getmostnewfeatureandfixed。
          </p>
          <div className="mt-2 flex gap-2">
            <Link
              href="/system/settings"
              className="inline-flex h-7 items-center rounded-md bg-primary px-2.5 text-xs font-medium text-primary-foreground hover:bg-primary/90"
            >
              goupdate
            </Link>
            <button
              type="button"
              className="inline-flex h-7 items-center rounded-md border px-2.5 text-xs hover:bg-muted"
              onClick={() => {
                try {
                  localStorage.setItem(DISMISS_KEY, update.latest);
                } catch {
                  /* ignore */
                }
                setUpdate(null);
              }}
            >
              belowsecondaryagain说
            </button>
          </div>
        </div>
        <button
          type="button"
          aria-label="close"
          className="shrink-0 rounded p-0.5 text-muted-foreground hover:bg-muted"
          onClick={() => setUpdate(null)}
        >
          <XIcon className="size-3.5" />
        </button>
      </div>
    </div>
  );
}
