"use client";

import { CheckIcon } from "lucide-react";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import type { NotificationFilter } from "@/lib/types";

// asText / inputType isthisfileinsideofgetvalue辅助（andcontrolitemrenderstrongeach otherclose），notputin channel-fields。
import { type FieldDef, type FieldKind, SEVERITY_OPTIONS } from "./channel-fields";

// asText toarbitraryconfigurationvaluerenderbecomeinputframecanuseofcharacterstring。
// config from JSON，valuecancanis string / number / boolean / array / null，
// thishereonlycloseheart「cancannot塞entertextthisframe」，toolbodysequencecolumntransformby buildConfig 负责。
function asText(v: unknown): string {
  if (typeof v === "string") return v;
  if (v === null || v === undefined) return "";
  return String(v);
}

// inputType tofieldtype映射to input of type belongability。
function inputType(kind: FieldKind): "text" | "password" | "number" {
  if (kind === "password") return "password";
  if (kind === "number") return "number";
  return "text";
}

// ConfigField byfielddefinerenderforshouldofcontrolitem。
//
// covercodefieldofprocessisthishereonlyoneof讲究：inputframe**notshow**covercodevaluethisbody，onlyshowonerow
// 「alreadysave」prompt。thissampleboundaryfaceabovethenonlyhaveonecountrulethen——frameherehavecharacterthenisuserfillof，
// emptyframethenisemptyvalue。ifto "__masked__:…abc123" 塞enterinputframe，usersessionbyisthatisneedselfself
// deletedropofoccupybittextthis，reverseandmoreallow易mistakeclearcredential。
export function ConfigField({
  def,
  value,
  isSecret,
  onChange,
}: {
  def: FieldDef;
  value: unknown;
  isSecret: boolean;
  onChange: (v: unknown) => void;
}) {
  const id = `n-cfg-${def.key}`;
  const raw = asText(value);
  // afterendbackshowofcovercodevalue：shapesuch as "__masked__:…abc123"，taildepartmentisoriginalvalueofcan辨识fragment。
  const masked = isSecret && raw.startsWith("__masked__");
  const maskedTail = masked ? (raw.split("…")[1] ?? "") : "";

  if (def.kind === "switch") {
    return (
      <div className="flex items-center gap-2 text-sm">
        <Switch checked={value === true} onCheckedChange={onChange} aria-label={def.label} />
        {def.label}
        {def.help && <span className="text-muted-foreground">（{def.help}）</span>}
      </div>
    );
  }

  if (def.kind === "select") {
    return (
      <div className="grid gap-2">
        <Label>{def.label}</Label>
        <Select value={raw || def.options?.[0]?.value} onValueChange={onChange}>
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {(def.options ?? []).map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    );
  }

  // controlitembyfieldtypedividesend。use if chainandnotisnestthree元，isbecauseisthishereneedareadividefourtypecontrolitem，
  // threelayerthree元readseemalreadythroughneedstopbelowcomecount括number了。
  function control() {
    if (def.kind === "textarea" || def.kind === "kv") {
      return (
        <Textarea
          id={id}
          className="font-mono"
          placeholder={def.placeholder}
          value={masked ? "" : raw}
          onChange={(e) => onChange(e.target.value)}
        />
      );
    }
    if (def.kind === "list") {
      return (
        <Input
          id={id}
          value={Array.isArray(value) ? (value as string[]).join(", ") : raw}
          onChange={(e) => onChange(e.target.value)}
          placeholder={def.placeholder}
        />
      );
    }
    return (
      <Input
        id={id}
        className={def.kind === "text" ? "font-mono" : ""}
        type={inputType(def.kind)}
        placeholder={def.placeholder}
        value={masked ? "" : raw}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  }

  const hint = masked ? (
    <p className="text-muted-foreground flex items-center gap-1 text-xs">
      <CheckIcon className="size-3" />
      alreadysave{maskedTail ? `（tailnumber ${maskedTail}）` : ""} · fillenternewvaluei.e.coverage，clearthendeletethisitem
    </p>
  ) : (
    def.help && <p className="text-muted-foreground text-xs">{def.help}</p>
  );

  return (
    <div className="grid gap-2">
      <Label htmlFor={id}>{def.label}</Label>
      {control()}
      {hint}
    </div>
  );
}

// FilterSummary topassedfilteritemitemsummarybecomeonerow，letcardno needdisplayopenthencanlookoutputthiscountchannelpushwhat。
export function FilterSummary({ filter }: { filter: NotificationFilter }) {
  const parts: string[] = [];
  if (filter.min_severity) {
    parts.push(SEVERITY_OPTIONS.find((o) => o.value === filter.min_severity)?.label ?? filter.min_severity);
  }
  if (filter.vulnclass_include?.length) parts.push(`typecontain ${filter.vulnclass_include.length} word`);
  if (filter.vulnclass_exclude?.length) parts.push(`exclude ${filter.vulnclass_exclude.length} word`);
  if (filter.task_ids?.length) parts.push(`${filter.task_ids.length} counttask`);
  if (filter.asset_ids?.length) parts.push(`${filter.asset_ids.length} countasset`);
  if (filter.on_status_change) parts.push("containstatuschange");
  if (parts.length === 0) {
    return <p className="text-muted-foreground text-sm">allvulnerability</p>;
  }
  return <p className="text-muted-foreground text-sm">{parts.join(" · ")}</p>;
}
