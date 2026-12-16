// Centralised status → color/label semantics, reused across the whole app.
// Spec §8.3: intent / coverage / task / strictheavydegree each have a consistent color set.

export type Tone = "neutral" | "blue" | "green" | "amber" | "red" | "rose" | "violet" | "slate";

export const toneClasses: Record<Tone, string> = {
  neutral: "bg-muted text-muted-foreground border-transparent",
  blue: "bg-blue-500/15 text-blue-600 dark:text-blue-400 border-blue-500/20",
  green: "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/20",
  amber: "bg-amber-500/15 text-amber-600 dark:text-amber-400 border-amber-500/20",
  red: "bg-red-500/15 text-red-600 dark:text-red-400 border-red-500/20",
  // rose usedo「strictheavy」——realhearthighstrongtune,visionabovebrightshowhighat「highdanger」of软红描边。
  rose: "bg-rose-600 text-white border-rose-600 dark:bg-rose-600 dark:text-white",
  violet: "bg-violet-500/15 text-violet-600 dark:text-violet-400 border-violet-500/20",
  slate: "bg-slate-500/15 text-slate-600 dark:text-slate-400 border-slate-500/20",
};

export const toneDot: Record<Tone, string> = {
  neutral: "bg-muted-foreground",
  blue: "bg-blue-500",
  green: "bg-emerald-500",
  amber: "bg-amber-500",
  red: "bg-red-500",
  rose: "bg-white",
  violet: "bg-violet-500",
  slate: "bg-slate-500",
};

interface StatusMeta {
  label: string;
  tone: Tone;
}

const intent: Record<string, StatusMeta> = {
  open: { label: "waitlead", tone: "slate" },
  running: { label: "executionin", tone: "blue" },
  paused: { label: "alreadypaused", tone: "amber" },
  done: { label: "completed", tone: "green" },
  // blocked = model/API/networkfailureretryuse尽，thisitemintentbasethisnottruecorrect探become（nontargetintercept）。
  blocked: { label: "executionerror", tone: "red" },
  // exhausted = reachtostepcount/whentimepredictcalculatebyin途掐break、onlywritebacksomeresult（nondirectionalready探尽）。
  exhausted: { label: "predictcalculate耗尽", tone: "violet" },
  // stopped = history软deletestatus（keep,historydata）。
  stopped: { label: "alreadystopped", tone: "slate" },
  // deleted = userfalsedelete了thisintent（keepnodeand血缘，deletereasonsee delete_reason field）。
  deleted: { label: "alreadydelete", tone: "slate" },
};

const task: Record<string, StatusMeta> = {
  created: { label: "alreadycreate", tone: "slate" },
  queued: { label: "arrangequeuein", tone: "amber" },
  running: { label: "running", tone: "blue" },
  paused: { label: "alreadypaused", tone: "amber" },
  done: { label: "completed", tone: "green" },
  failed: { label: "failed", tone: "red" },
  timeout: { label: "alreadytimeout", tone: "amber" },
};

const severity: Record<string, StatusMeta> = {
  critical: { label: "strictheavy", tone: "rose" },
  high: { label: "highdanger", tone: "red" },
  medium: { label: "indanger", tone: "amber" },
  low: { label: "lowdanger", tone: "slate" },
};

const finding: Record<string, StatusMeta> = {
  pending: { label: "pending", tone: "amber" },
  in_progress: { label: "processing", tone: "blue" },
  confirmed: { label: "alreadyconfirm", tone: "red" },
  resolved: { label: "processed", tone: "green" },
  fixed: { label: "alreadyfixed", tone: "green" },
  false_positive: { label: "mistakereport", tone: "slate" },
  ignored: { label: "ignore", tone: "neutral" },
  duplicate: { label: "repeat", tone: "neutral" },
  risk_accepted: { label: "风险connectreceive", tone: "violet" },
};

const engine: Record<string, StatusMeta> = {
  exploring: { label: "explorationin", tone: "blue" },
  paused: { label: "alreadypaused", tone: "amber" },
  stalled: { label: "stop滞", tone: "red" },
  idle: { label: "empty闲", tone: "neutral" },
};

const goal: Record<string, StatusMeta> = {
  open: { label: "enterrowin", tone: "blue" },
  met: { label: "alreadyreachbecome", tone: "green" },
  abandoned: { label: "alreadygive up", tone: "slate" },
};

const audit: Record<string, StatusMeta> = {
  allow: { label: "putrow", tone: "green" },
  block: { label: "intercept", tone: "red" },
};

const node: Record<string, StatusMeta> = {
  observed: { label: "观test", tone: "slate" },
  confirmed: { label: "confirm", tone: "green" },
  tombstoned: { label: "deprecated", tone: "neutral" },
};

// pushdeliverystatus。sending use blue andnotis amber：itnotis「haveissue」，
// andis「alreadybyleadget、correctinsend」，and pending ofetcwaitsemanticneedcanareadivideopen。
const delivery: Record<string, StatusMeta> = {
  pending: { label: "waitsend", tone: "amber" },
  sending: { label: "sendin", tone: "blue" },
  sent: { label: "alreadysendreach", tone: "green" },
  failed: { label: "failed", tone: "red" },
  skipped: { label: "alreadyskippassed", tone: "neutral" },
};

const maps = {
  intent,
  task,
  severity,
  finding,
  engine,
  goal,
  audit,
  node,
  delivery,
} as const;

export type StatusDomain = keyof typeof maps;

export function statusMeta(domain: StatusDomain, key: string): StatusMeta {
  return maps[domain][key] ?? { label: key, tone: "neutral" };
}
