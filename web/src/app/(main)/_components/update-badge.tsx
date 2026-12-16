"use client";

import * as React from "react";

import Link from "next/link";

import { ArrowUpCircleIcon } from "lucide-react";

import { api } from "@/lib/api";

/**
 * topbarof"havenewversion"prompt：wholepageloadwhencheckonesecondary，haveupdatetheninversionnumberbeside亮outputcome，
 * clickstraightreachsystemconfigurationpageof「versionandupdate」card。
 *
 * afterendfor GitHub ofcheckinquireresulthave 30 minutebufferexist，sothishereeachsecondarymountallcheckonesecondaryissafefullof
 * ——notauthenticationof GitHub API onlyhave 60 secondary/hour/IP，nothatlayerbufferexistofword，multipleopenseverallabelpage
 * thensessiontoallocateforehead耗光，ofaftertrue想updatereverseandchecknotmove。
 *
 * checkinquirefailedonelawsilent：topbarnotiserrorofgroundway，userentersettingspagepoint「checkupdate」sessionlooktoreason。
 */
export function UpdateBadge() {
  const [latest, setLatest] = React.useState("");

  React.useEffect(() => {
    let alive = true;
    api
      .checkUpdate()
      .then((r) => {
        // has_update alreadythroughpackagecontain了"versionnumbercancompare"ofjudgment，opensendconstructbuildwill not亮thiscountprompt。
        if (alive && r.has_update && r.latest) setLatest(r.latest.replace(/^v(?=\d)/, ""));
      })
      .catch(() => {
        // silent：notnet / GitHub limitflowallnotthisintopbar弹error。
      });
    return () => {
      alive = false;
    };
  }, []);

  if (!latest) return null;

  return (
    <Link
      href="/system/settings"
      title={`discoverynewversion ${latest}，clickfront往update`}
      className="inline-flex items-center gap-1.5 rounded-full bg-primary px-2.5 py-1 font-medium text-primary-foreground text-xs transition-opacity hover:opacity-90"
    >
      {/* 呼吸point：topbar元素很multiple，puretextcharacterallow易byignore，move效letitone眼cansee。 */}
      <span className="relative flex size-1.5">
        <span className="absolute inline-flex size-full animate-ping rounded-full bg-primary-foreground opacity-75" />
        <span className="relative inline-flex size-1.5 rounded-full bg-primary-foreground" />
      </span>
      <ArrowUpCircleIcon className="size-3.5" />
      <span className="hidden sm:inline">newversion {latest}</span>
      <span className="sm:hidden">newversion</span>
    </Link>
  );
}
