// Real backend client. /api/* is proxied to the Go backend (next.config rewrites).
// Returns the domain types in lib/types.ts. Shapes match the backend handlers;
// a few fields the backend serializes differently (e.g. created_at as a unix int)
// are passed through and formatted at the call site.

import type { ChatMention } from "@/lib/chat-mentions";
import { MOCK } from "@/lib/mock/enabled";
import { mockHandle } from "@/lib/mock/handler";
import type {
  BatchCampaignSummary,
  CodeUpload,
  FindingDuplicateGroup,
  NetExitConfig,
  ActiveFindingRetest,
  Activity,
  Agent,
  AgentDetail,
  AgentTrigger,
  ArchiveBatchItem,
  Asset,
  AssetInterceptRule,
  AssetInterceptRuleInput,
  Audit,
  BatchCategoryItem,
  BatchControlItem,
  ChatAttachment,
  CommandRecord,
  Company,
  CompanyScopeMutation,
  CompanyScopeRule,
  Conversation,
  ConvTokenSummary,
  CoverageAssetRefs,
  CoverageGraphData,
  DailyTokenBucket,
  DeleteTaskOptions,
  DeleteTaskResult,
  Edge,
  EvidenceBodyPreview,
  ExplorationNodePage,
  ExplorationNodeQuery,
  Finding,
  FindingAssetTree,
  FindingDeepenResponse,
  FindingGroupsPage,
  FindingQuery,
  FindingRetest,
  FindingStats,
  FindingStatus,
  FindingsPage,
  FindingTraffic,
  FindingTrafficDetail,
  IntentAsset,
  InterceptApprovalFilter,
  InterceptApprovalRow,
  InterceptDetail,
  InterceptPending,
  InterceptRule,
  JudgeConfig,
  JudgeUsage,
  LLMPoolStatus,
  LLMProfile,
  LLMRecordDetail,
  LLMRecordItem,
  LLMRetryOverride,
  LLMRetryPolicy,
  LLMTask,
  MCPServer,
  MCPTool,
  MissingSkill,
  ModelTokenStat,
  NotificationChannel,
  NotificationDelivery,
  NotificationFilter,
  NotificationMeta,
  PromptVar,
  PromptVersion,
  SessionTokenUsage,
  Settings,
  Severity,
  SkillCall,
  SkillItem,
  SSProject,
  SSTask,
  Stats,
  Task,
  TaskArchive,
  TaskArchivePage,
  TaskAssetMutation,
  TaskAssetScopeMutation,
  TaskCategory,
  TaskConstraint,
  TaskGoal,
  TaskLLMResolutions,
  TaskNode,
  TaskScopeRow,
  TaskTemplate,
  TokenTotal,
  TokenUsage,
  Tool,
  ToolStat,
  TrafficDetail,
  TrafficEvidenceRef,
  TrafficEvidenceRole,
  TrafficHost,
  TrafficResp,
  UpdateCheck,
  UsageStats,
  WorkspaceFile,
  WorkspaceListing,
  VulnRow, VulnDetail, SurveyPlatform, SurveyLogRow, NotifyConfig, TavilyKeyRow, PocSourceRow, PocSyncRow, ApiModelRow,
} from "@/lib/types";

function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("forang_token");
}

export async function http<T>(path: string, init?: RequestInit): Promise<T> {
  if (MOCK) return mockHandle<T>(init?.method ?? "GET", path, init?.body ?? null);
  const token = getToken();
  const r = await fetch(`/api${path}`, {
    ...init,
    headers: {
      ...(init?.body ? { "Content-Type": "application/json" } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(init?.headers as Record<string, string> | undefined),
    },
  });
  if (r.status === 401) {
    if (typeof window !== "undefined") {
      localStorage.removeItem("forang_token");
      document.cookie = "forang_token=; path=/; max-age=0";
      window.location.href = "/login";
    }
    throw new Error("unauthorized");
  }
  if (!r.ok) {
    const fallback = `${init?.method ?? "GET"} ${path}: ${r.status}`;
    let message = fallback;
    try {
      const payload = (await r.json()) as { error?: unknown };
      if (typeof payload.error === "string" && payload.error.trim()) {
        message = payload.error.trim();
      }
    } catch {
      // Keep the status-based fallback for empty or non-JSON error responses.
    }
    throw new Error(message);
  }
  if (r.status === 204) return undefined as T;
  return r.json();
}

// sseUrl builds a URL for Server-Sent Events streams.
//
// Production (static export / Docker): the Go backend serves the web UI *and* the
// SSE streams on the same port, so we default to a same-origin (relative) URL.
// This is what makes reverse-proxy deploys work: a page loaded from
// https://<domain>/ connects to https://<domain>/api/..., which the proxy forwards
// to the backend — no need to expose :8787 publicly. Hardcoding :8787 here used to
// break exactly that (https://<domain>:8787/... is unreachable when only 443 is open).
//
// Dev (next dev): SSE must NOT go through the Next.js `/api` rewrite — that proxy
// buffers the streamed response, so event frames never reach the browser (the
// EventSource opens but receives 0 messages). So in dev only we connect straight
// to the Go backend on :8787, whose CORS is open.
//
// Override either default with NEXT_PUBLIC_SSE_BASE (set it to "" to force same-origin).
// Token is appended as ?token= because SSE can't carry cookies cross-origin.
// mockReport returns a canned Markdown report for the demo.
function mockReport(_task?: string): string {
  return `# FORANG penetration testingreport — Acme Corp

## 概览
- scope：acme.com（contain www / admin / api / shop / vpn subdomain）
- alreadyconfirmdiscovery：6 item（highdanger 3 · indanger 3 · lowdanger 2）
- enginemode：exploring

## closekeydiscovery
1. **[high] afterplatformdefaultportcause** admin.acme.com admin/admin123 → cancompletefullconnect管afterplatform。
2. **[high] SQL injection** www.acme.com/search?q= → canread acme_prod library。
3. **[high] IDOR** api.acme.com/v1/orders?id= → can越权read他person订single（containhandmachinenumber/address）。
4. **[in] reflection型 XSS**、**暴露 .git source code**、**loginno速率limit**。

## suggestion
- afterplatformstrongmakechangesecret + enable MFA、sealprohibitdefaultportcause。
- search interfaceparametertransformcheckinquire、outputencoding。
- API increaseaddforimagelevelauthorizationcheck（IDOR）、moreswitchstrong JWT key。

> （demo）thisreportby mock datagenerate，onlyuseatboundaryface演show。`;
}

export function sseBase(): string {
  return (
    process.env.NEXT_PUBLIC_SSE_BASE ??
    (process.env.NODE_ENV !== "production" && typeof window !== "undefined"
      ? `${window.location.protocol}//${window.location.hostname}:8787`
      : "")
  );
}

export function sseUrl(path: string): string {
  // compatibleoldsignature：onlysupplyno need to鉴权offlowuseuse；鉴权flowpleasechangeuse sseConnect（票according to，1958 fixed）。
  return `${sseBase()}${path}`;
}

// sseConnect establishcarry鉴权of SSE：first POST /api/auth/sse-ticket switchonesecondaryability 60s 票according to，
// againby ?ticket= openflow。EventSource unable tocarry Authorization head，oldsolutiontolong效 JWT spellenter
// URL（enterlog/history，1958）——票according toleakfaceonly 60 secondsinglesecondary。
export async function sseConnect(path: string): Promise<EventSource> {
  const base = sseBase();
  let q = "ticket=";
  try {
    const r = await post<{ ticket: string }>("/auth/sse-ticket");
    q += encodeURIComponent(r.ticket ?? "");
  } catch {
    q += ""; // switch票failed：notcarry票according toopenflow → 401 → onerror（callwayalreadyhavelowerlevelpath）
  }
  const sep = path.includes("?") ? "&" : "?";
  return new EventSource(`${base}${path}${sep}${q}`);
}

const get = <T>(p: string) => http<T>(p);
const post = <T>(p: string, body?: unknown) =>
  http<T>(p, { method: "POST", body: body ? JSON.stringify(body) : undefined });
const put = <T>(p: string, body?: unknown) =>
  http<T>(p, { method: "PUT", body: body ? JSON.stringify(body) : undefined });
const patch = <T>(p: string, body?: unknown) =>
  http<T>(p, { method: "PATCH", body: body ? JSON.stringify(body) : undefined });
const del = <T>(p: string, body?: unknown) =>
  http<T>(p, { method: "DELETE", body: body ? JSON.stringify(body) : undefined });

// Go serializes nil slices as JSON null — coerce to [].
const arr = <T>(x: T[] | null | undefined): T[] => x ?? [];
const tq = (task?: string, sep: "?" | "&" = "?") => (task ? `${sep}task=${encodeURIComponent(task)}` : "");

// findingFilterParams todiscoverypageoffilteritemitemsequencecolumntransformbecome query string。columntable / dividegroup /
// assettree / exporttotalusesameoneportion,new筛optiononlychangethishere(afterendalsoonlyparsethisoneportion)。
function findingFilterParams(q: Omit<FindingQuery, "page" | "pageSize">): URLSearchParams {
  const p = new URLSearchParams();
  if (q.severity && q.severity !== "all") p.set("severity", q.severity);
  if (q.status && q.status !== "all") p.set("status", q.status);
  if (q.vulnclass && q.vulnclass !== "all") p.set("vulnclass", q.vulnclass);
  if (q.task && q.task !== "all") p.set("task_id", q.task);
  if (q.query?.trim()) p.set("q", q.query.trim());
  if (q.sort) p.set("sort", q.sort);
  if (q.assetScope) p.set("asset_scope", q.assetScope);
  return p;
}

function interceptPageQuery(page: number, size: number, filter: InterceptApprovalFilter) {
  const query = new URLSearchParams({ page: String(page), size: String(size) });
  if (filter.status) query.set("status", filter.status);
  if (filter.decision_source) query.set("decision_source", filter.decision_source);
  return query.toString();
}

export const api = {
  // afterendshoulduseversionnumber（release whenby ldflags injection，default "dev"）。
  health: () => get<{ ok: boolean; service: string; version: string }>("/health"),

  // ---- auth ----
  authStatus: () => get<{ initialized: boolean }>("/auth/status"),
  login: (username: string, password: string) => post<{ token: string }>("/auth/login", { username, password }),
  initPassword: (password: string) => post<{ token: string }>("/auth/init", { password }),
  changePassword: (oldPassword: string, newPassword: string) =>
    post<{ ok: boolean }>("/auth/change-password", { old_password: oldPassword, new_password: newPassword }),

  // ---- tasks ----
  tasks: () =>
    get<{ tasks: Task[]; active: string }>("/tasks").then((r) => ({ tasks: arr(r.tasks), active: r.active ?? "" })),
  task: (id: string) => get<Task>(`/tasks/${encodeURIComponent(id)}`),
  createTask: (input: {
    name?: string;
    categoryId?: number;
    description: string;
    goal: string;
    llmProfileIds?: number[];
    sourceTaskIds?: string[];
    companyIds?: number[];
    timeoutSeconds?: number;
    seedFirstIntent?: boolean;
    planHeartbeatSeconds?: number;
    coverageEnabled?: boolean;
    interceptRules?: AssetInterceptRuleInput[];
  }) =>
    post<Task>("/tasks", {
      name: input.name ?? "",
      category_id: input.categoryId ?? null,
      description: input.description,
      goal: input.goal,
      llm_profile_ids: input.llmProfileIds ?? [],
      source_task_ids: input.sourceTaskIds ?? [],
      company_ids: input.companyIds ?? [],
      timeout_seconds: input.timeoutSeconds ?? 0,
      seed_first_intent: input.seedFirstIntent ?? false,
      plan_heartbeat_seconds: input.planHeartbeatSeconds ?? 0, // 0 = afterendreturnonetodefault 600(10min)
      coverage_enabled: input.coverageEnabled ?? true, // defaultopen;false=closeassetcoveragedegreefeature
      intercept_rules: input.interceptRules ?? [], // tasklevelassetinterceptrulethen
    }),
  taskCategories: () => get<{ categories: TaskCategory[] }>("/task-categories").then((r) => arr(r.categories)),
  updateTask: (id: string, input: { name?: string; pinned?: boolean }) => patch<Task>(`/tasks/${id}`, input),
  renameTask: (id: string, name: string) => patch<Task>(`/tasks/${id}`, { name }),
  pinTask: (id: string, pinned: boolean) => patch<Task>(`/tasks/${id}`, { pinned }),
  createTaskCategory: (name: string) => post<TaskCategory>("/task-categories", { name }),
  renameTaskCategory: (id: number, name: string) => patch<TaskCategory>(`/task-categories/${id}`, { name }),
  deleteTaskCategory: (id: number) => del<{ deleted: number }>(`/task-categories/${id}`),
  updateTaskCategory: (taskId: string, categoryId?: number) =>
    patch<Task>(`/tasks/${taskId}/category`, { category_id: categoryId ?? null }),
  // categoryId omit/undefined = moveoutputcategory（afterendreceiveto null）
  updateTasksCategory: (taskIds: string[], categoryId?: number) =>
    post<{ items: BatchCategoryItem[]; category: TaskCategory | null }>("/tasks/category/batch", {
      task_ids: taskIds,
      category_id: categoryId ?? null,
    }),
  taskTemplates: () => get<{ templates: TaskTemplate[] }>("/task-templates").then((r) => arr(r.templates)),
  createTaskTemplate: (
    input: Pick<TaskTemplate, "name" | "description" | "goal" | "category_id" | "intercept_rules">,
  ) => post<TaskTemplate>("/task-templates", input),
  updateTaskTemplate: (
    id: number,
    input: Partial<Pick<TaskTemplate, "name" | "description" | "goal" | "category_id" | "intercept_rules">>,
  ) => patch<TaskTemplate>(`/task-templates/${id}`, input),
  deleteTaskTemplate: (id: number) => del<{ deleted: number }>(`/task-templates/${id}`),
  updateTaskLLMProfiles: (id: string, llmProfileIds: number[], activeLLMProfileId?: number) =>
    put<{
      id: string;
      llm_profile_ids: number[];
      active_llm_profile_id?: number;
      llm_failover_state: string;
      reopened_intents: number;
      switch_event?: Activity;
    }>(`/tasks/${id}/llm`, {
      llm_profile_ids: llmProfileIds,
      active_llm_profile_id: activeLLMProfileId ?? null,
    }),
  deleteTask: (id: string, options: DeleteTaskOptions) => del<DeleteTaskResult>(`/tasks/${id}`, options),
  controlTask: (id: string, action: "pause" | "resume") =>
    post<{ id: string; paused: boolean; queued: boolean; status: string }>(`/tasks/${id}/control`, { action }),
  controlTasksBatch: (taskIds: string[], action: "pause" | "resume") =>
    post<{ items: BatchControlItem[] }>("/tasks/control/batch", { task_ids: taskIds, action }),
  taskArchives: (input?: { page?: number; size?: number; q?: string; state?: string }) => {
    const query = new URLSearchParams();
    query.set("page", String(input?.page ?? 1));
    query.set("size", String(input?.size ?? 20));
    if (input?.q) query.set("q", input.q);
    if (input?.state) query.set("state", input.state);
    return get<TaskArchivePage>(`/task-archives?${query.toString()}`).then((response) => ({
      ...response,
      items: arr(response.items),
    }));
  },
  taskArchive: (id: number) => get<TaskArchive>(`/task-archives/${id}`),
  archiveTask: (id: string) => post<TaskArchive>(`/tasks/${id}/archive`),
  archiveTasks: (taskIds: string[]) =>
    post<{ items: ArchiveBatchItem[] }>("/tasks/archive/batch", { task_ids: taskIds }),
  restoreTaskArchive: (id: number) => post<TaskArchive>(`/task-archives/${id}/restore`),
  restoreTaskArchives: (archiveIds: number[]) =>
    post<{ items: ArchiveBatchItem[] }>("/task-archives/restore/batch", { archive_ids: archiveIds }),
  deleteTaskArchive: (id: number) => del<TaskArchive>(`/task-archives/${id}`),
  deleteTaskArchives: (archiveIds: number[]) =>
    post<{ items: ArchiveBatchItem[] }>("/task-archives/delete/batch", { archive_ids: archiveIds }),
  controlIntent: (
    taskId: string,
    intentId: string,
    action: "pause" | "resume" | "cancel",
    reason?: string,
    // cancel 专use:soft(default,falsedelete,intentset deleted + recorddeletereason)| hard(truedelete,levelconnectremovealoneoccupysub孙)。
    mode?: "soft" | "hard",
  ) =>
    post<{
      id: number;
      state: "paused" | "open" | "deleted" | "";
      deleted?: { intents: number; facts: number; findings: number; activities: number };
    }>(`/tasks/${taskId}/intents/${intentId}/control`, { action, reason: reason ?? "", mode: mode ?? "soft" }),
  sendWorkerMessage: (taskId: string, intentId: string, message: string, requestId: string) =>
    post<{
      id: number;
      state: "running";
      accepted: true;
      request_id: string;
    }>(`/tasks/${taskId}/intents/${intentId}/messages`, { message, request_id: requestId }),
  taskLLMResolution: (id: string) => get<TaskLLMResolutions>(`/tasks/${id}/llm/resolution`),
  // heavyrunoneitemnotrunsuccessofintent(blocked/exhausted/stopped)：setback open，worker sessionheavynewrecognizelead、fromheadagainrun。
  rerunIntent: (taskId: string, intentId: string) =>
    post<{ id: string; reopened: number }>(`/tasks/${taskId}/intents/${intentId}/rerun`),
  // batchvolumeheavyrunthistaskall blocked intent（onesecondarynetwork/LLM breakconnectguidecausemultipleitem blocked whenonekeyallretry）。
  rerunBlocked: (taskId: string) => post<{ id: string; reopened: number }>(`/tasks/${taskId}/intents/rerun-blocked`),
  setActive: (id: string) => post<{ active: string }>("/active", { id }),
  // ---- stats ----
  stats: (task?: string) => get<Stats>(`/stats${tq(task)}`),
  // assettestcoveragedegree(粗估，supplyreference)：scopeinsideassetby fact 碰passedofproportion + bytypeof totalcount/alreadytest。
  taskCoverage: (id: string) =>
    get<{
      enabled: boolean; // assetcoveragedegreefeatureiselseopenstart；false whenthatremainingfieldiszerovalue
      scope_rows: number;
      denominator: number;
      tested: number;
      pct: number | null;
      by_type: { type: string; total: number; tested: number }[];
    }>(`/tasks/${id}/coverage`),
  // assetcoverageimage：scopeinsideallasset + connectionuseofrootdomain/companynode，contain tested/in_scope。
  taskCoverageGraph: (id: string) => get<CoverageGraphData>(`/tasks/${id}/coverage-graph`),
  // fullscope llm_usage 聚merge（仪tabledisknewversion token viewimage）：by profile totalvolume + bydaydivide桶。
  usageStats: (days = 365) => get<UsageStats>(`/tokens/usage?days=${days}`),
  // ---- targetmanage（total览）----
  // thistaskalltarget（text/vulnclass/state）。
  taskGoals: (id: string) =>
    get<{ goals: TaskGoal[] | null }>(`/tasks/${id}/goals`).then((response) => ({ goals: arr(response.goals) })),
  // manualnewtarget：writeenterimage谱andpassknow planner、repeatlivetask。
  addGoal: (id: string, text: string, vulnclass?: string) =>
    post<TaskGoal>(`/tasks/${id}/goals`, { text, vulnclass: vulnclass ?? "" }),
  // manualmodifytargettextthis（and vulnclass）：passknow planner「by old changeis new」、repeatlivetask。
  updateGoal: (id: string, goalId: string, text: string, vulnclass?: string) =>
    patch<TaskGoal>(`/tasks/${id}/goals/${goalId}`, { text, vulnclass: vulnclass ?? "" }),
  // manualdeletetarget（harddelete）：passknow planner，deletenotrepeatlivetask。
  deleteGoal: (id: string, goalId: string) => del<{ ok: boolean }>(`/tasks/${id}/goals/${goalId}`),

  // ---- operationconstraintmanage（total览）----
  // thistaskalloperationconstraint（allow/deny）。
  taskConstraints: (id: string) =>
    get<{ constraints: TaskConstraint[] | null }>(`/tasks/${id}/constraints`).then((response) => ({
      constraints: arr(response.constraints),
    })),
  // newconstraint（notpassknow planner，belowoneroundplanningself然readto）。
  addConstraint: (id: string, text: string, kind: TaskConstraint["kind"]) =>
    post<TaskConstraint>(`/tasks/${id}/constraints`, { text, kind }),
  // modifyconstraint（textthis + allow/deny）。
  updateConstraint: (id: string, constraintId: string, text: string, kind: TaskConstraint["kind"]) =>
    patch<TaskConstraint>(`/tasks/${id}/constraints/${constraintId}`, { text, kind }),
  // deleteconstraint。
  deleteConstraint: (id: string, constraintId: string) =>
    del<{ ok: boolean }>(`/tasks/${id}/constraints/${constraintId}`),

  // ---- tasklevelassetintercept/allowrulethen（total览）----
  taskInterceptRules: (id: string) =>
    get<{ rules: AssetInterceptRule[] | null }>(`/tasks/${id}/intercept-rules`).then((r) => arr(r.rules)),
  createTaskInterceptRule: (id: string, rule: AssetInterceptRuleInput) =>
    post<AssetInterceptRule>(`/tasks/${id}/intercept-rules`, rule),
  updateTaskInterceptRule: (id: string, ruleId: number, rule: AssetInterceptRuleInput) =>
    put<AssetInterceptRule>(`/tasks/${id}/intercept-rules/${ruleId}`, rule),
  deleteTaskInterceptRule: (id: string, ruleId: number) =>
    del<{ deleted: boolean }>(`/tasks/${id}/intercept-rules/${ruleId}`),
  toggleTaskInterceptRule: (id: string, ruleId: number, enabled: boolean) =>
    post<{ ok: boolean; enabled: boolean }>(`/tasks/${id}/intercept-rules/${ruleId}/toggle`, { enabled }),

  // thistasktestscopecolumntable（containinheritselfsourcetaskofscope）。
  taskScope: (id: string) => get<{ scope: TaskScopeRow[] }>(`/tasks/${id}/scope`),
  // manualnewoneitemtestscope（kind=company/root_domain/subdomain/ip/cidr）。
  addTaskScope: (id: string, kind: string, value: string, reason?: string) =>
    post<TaskScopeRow>(`/tasks/${id}/scope`, { kind, value, reason }),
  // deletethistaskofoneitemtestscope。
  deleteTaskScope: (id: string, scopeId: number) => del<{ ok: boolean }>(`/tasks/${id}/scope/${scopeId}`),
  // 某assetinthistaskhererelationshipofintent / fact / discovery（coverageimagenode抽屉use）。
  taskAssetRefs: (id: string, assetId: number) => get<CoverageAssetRefs>(`/tasks/${id}/asset-refs?asset_id=${assetId}`),

  // ---- workspace file manager (workDir) ----
  workspaceList: (path = "") => get<WorkspaceListing>(`/workspace/list?path=${encodeURIComponent(path)}`),
  workspaceRead: (path: string) => get<WorkspaceFile>(`/workspace/read?path=${encodeURIComponent(path)}`),
  workspaceWrite: (path: string, content: string) =>
    post<{ ok: boolean; path: string }>(`/workspace/write`, { path, content }),
  workspaceMkdir: (path: string) => post<{ ok: boolean; path: string }>(`/workspace/mkdir`, { path }),
  workspaceDelete: (path: string) => del<{ ok: boolean }>(`/workspace/delete?path=${encodeURIComponent(path)}`),
  workspaceUpload: async (dir: string, files: File[]) => {
    if (MOCK) return { uploaded: files.length };
    const fd = new FormData();
    for (const f of files) fd.append("file", f);
    const token = getToken();
    const r = await fetch(`/api/workspace/upload?path=${encodeURIComponent(dir)}`, {
      method: "POST",
      headers: { ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      body: fd,
    });
    if (!r.ok) throw new Error(`uploadfailed: ${r.status}`);
    return r.json() as Promise<{ uploaded: number }>;
  },
  workspaceDownload: async (path: string) => {
    let blob: Blob;
    if (MOCK) {
      blob = new Blob([`（demo）${path} ofdownloadcontentshowexample。`], { type: "text/plain" });
    } else {
      const token = getToken();
      const r = await fetch(`/api/workspace/download?path=${encodeURIComponent(path)}`, {
        headers: { ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      });
      if (!r.ok) throw new Error(`downloadfailed: ${r.status}`);
      blob = await r.blob();
    }
    const objUrl = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = objUrl;
    a.download = path.split("/").pop() || "download";
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(objUrl);
  },

  // ---- assets ----
  // Server-side paginated: pass limit/offset, get back the page + full match total.
  assets: (type = "", limit = 50, offset = 0) =>
    get<{ count: number; total: number; assets: Asset[] }>(`/assets?type=${type}&limit=${limit}&offset=${offset}`).then(
      (r) => ({ assets: r?.assets ?? [], total: r?.total ?? r?.count ?? 0 }),
    ),
  searchAssets: (dsl: string, type = "", limit = 50, offset = 0) =>
    get<{ count: number; total: number; assets: Asset[] }>(
      `/assets?dsl=${encodeURIComponent(dsl)}${type ? `&type=${encodeURIComponent(type)}` : ""}&limit=${limit}&offset=${offset}`,
    ).then((r) => ({ assets: r?.assets ?? [], total: r?.total ?? r?.count ?? 0 })),
  assetCounts: (taskId = "") =>
    get<Record<string, number>>(`/assets/counts${taskId ? `?task_id=${encodeURIComponent(taskId)}` : ""}`),
  deleteAssets: (ids: number[]) =>
    http<{ deleted: number }>("/assets", { method: "DELETE", body: JSON.stringify({ ids }) }),
  // task-scoped view of the same endpoint — server-side paginated like `assets`
  taskAssets: (taskId: string, type = "", limit = 50, offset = 0) =>
    get<{ count: number; total: number; assets: Asset[] }>(
      `/assets?task_id=${encodeURIComponent(taskId)}&type=${encodeURIComponent(type)}&limit=${limit}&offset=${offset}`,
    ).then((r) => ({ assets: r?.assets ?? [], total: r?.total ?? r?.count ?? 0 })),
  // DSL search scoped to a task — the backend forces the task_id filter, so it
  // always stays within that task's assets (same DSL grammar as `searchAssets`).
  searchTaskAssets: (taskId: string, dsl: string, type = "", limit = 50, offset = 0) =>
    get<{ count: number; total: number; assets: Asset[] }>(
      `/assets?task_id=${encodeURIComponent(taskId)}&dsl=${encodeURIComponent(dsl)}&type=${encodeURIComponent(type)}&limit=${limit}&offset=${offset}`,
    ).then((r) => ({ assets: r?.assets ?? [], total: r?.total ?? r?.count ?? 0 })),
  attachTaskAssets: (taskId: string, assetIds: number[], sourceSummary: string) =>
    post<TaskAssetMutation>(`/tasks/${taskId}/assets`, {
      asset_ids: assetIds,
      source_summary: sourceSummary,
    }),
  registerTaskAssetScopes: (taskId: string, scope: CompanyScopeRule[]) =>
    post<TaskAssetScopeMutation>(`/tasks/${taskId}/assets`, { scope }),
  detachTaskAsset: (taskId: string, assetId: number) => del<{ detached: number }>(`/tasks/${taskId}/assets/${assetId}`),
  taskIntentAssets: (taskId: string) =>
    get<{ assets: IntentAsset[] }>(`/tasks/${taskId}/intent-assets`).then((r) => arr(r.assets)),

  // ---- companies (enterprise + assetscope；returnbelongonlyonesource) ----
  companies: () => get<Company[]>("/companies").then(arr),
  createCompany: (name: string, scope: CompanyScopeRule[]) =>
    post<{ id: number; created: boolean; scope_added?: number; scope_invalid?: number; scope_errors?: string[] }>(
      "/companies",
      {
        name,
        scope,
      },
    ),
  addCompanyScope: (id: number, scope: CompanyScopeRule[], reason = "") =>
    post<CompanyScopeMutation>(`/companies/${id}/scope`, {
      scope,
      reason,
    }),
  updateCompanyScope: (id: number, scope: CompanyScopeRule[], reason = "") =>
    post<CompanyScopeMutation>(`/companies/${id}/scope`, {
      scope,
      reason,
      reset: true,
    }),
  deleteCompany: (id: number, deleteAssets = false) =>
    http<{ deleted: number; assets_deleted: number }>(`/companies/${id}`, {
      method: "DELETE",
      body: JSON.stringify({ delete_assets: deleteAssets }),
    }),

  // ---- exploration (per task) ----
  frontier: (task?: string) => get<TaskNode[]>(`/exploration/frontier${tq(task)}`).then(arr),
  findings: (task?: string) => get<Finding[]>(`/exploration/findings${tq(task)}`).then(arr),
  findingsPage: (q: FindingQuery) => {
    const p = findingFilterParams(q);
    p.set("page", String(q.page));
    p.set("limit", String(q.pageSize));
    return get<FindingsPage>(`/exploration/findings?${p.toString()}`);
  },
  findingGroups: (q: FindingQuery) => {
    const p = findingFilterParams(q);
    p.set("page", String(q.page));
    p.set("limit", String(q.pageSize));
    return get<FindingGroupsPage>(`/exploration/findings/groups?${p.toString()}`);
  },
  // findingAssetTree get「byasset」viewimageof左sidetree:onlycontainhavediscoveryofassetandthat祖first,
  // nodecarrysubtree聚mergecountcount。notdividepage——treeisnavigationstructure,onesecondarygetcomplete。
  findingAssetTree: (q: Omit<FindingQuery, "page" | "pageSize">) =>
    get<FindingAssetTree>(`/exploration/findings/asset-tree?${findingFilterParams(q).toString()}`),
  findingStats: () => get<FindingStats>("/exploration/findings/stats"),
  // exportFindings triggerdiscoverypageexportanddownloadfile。scope=selected whenpass ids(finding_id columntable);
  // scope=filtered whenpasscurrentfilter(沿use FindingQuery offilterfield);scope=all ignorefilter。
  exportFindings: async (opts: {
    format: "md-single" | "md-zip" | "csv" | "json";
    scope: "filtered" | "all" | "selected";
    filters?: Omit<FindingQuery, "page" | "pageSize">;
    ids?: string[];
  }) => {
    const p = new URLSearchParams({ format: opts.format, scope: opts.scope });
    if (opts.scope === "selected") {
      p.set("ids", (opts.ids ?? []).join(","));
    } else if (opts.scope === "filtered" && opts.filters) {
      for (const [k, v] of findingFilterParams(opts.filters)) p.set(k, v);
    }
    const token = getToken();
    const r = await fetch(`/api/exploration/findings/export?${p.toString()}`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    if (!r.ok) throw new Error(`export: ${r.status}`);
    const blob = await r.blob();
    // filenameexcellentfirstgetafterend Content-Disposition,getnottothenusedefaultname。
    const disp = r.headers.get("Content-Disposition") ?? "";
    const m = disp.match(/filename="?([^"]+)"?/);
    const filename = m?.[1] ?? `findings-export`;
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  },
  getFinding: (id: string, contextTaskId?: string) =>
    get<Finding>(
      `/exploration/findings/${id}${contextTaskId ? `?context_task=${encodeURIComponent(contextTaskId)}` : ""}`,
    ),
  findingTraffic: (id: string, contextTask?: string) =>
    get<FindingTraffic>(
      `/exploration/findings/${id}/traffic${contextTask ? `?context_task=${encodeURIComponent(contextTask)}` : ""}`,
    ),
  bindFindingTraffic: (id: string, traffic_refs: TrafficEvidenceRef[], contextTask?: string) =>
    post<FindingTraffic>(
      `/exploration/findings/${id}/traffic${contextTask ? `?context_task=${encodeURIComponent(contextTask)}` : ""}`,
      { traffic_refs },
    ),
  editFindingTraffic: (
    id: string,
    bindingId: string,
    version: number,
    fields: { role: TrafficEvidenceRole; note: string },
    contextTask?: string,
  ) =>
    patch<FindingTraffic>(
      `/exploration/findings/${id}/traffic/${bindingId}${contextTask ? `?context_task=${encodeURIComponent(contextTask)}` : ""}`,
      { version, ...fields },
    ),
  removeFindingTraffic: (id: string, bindingId: string, version: number, contextTask?: string) =>
    del<FindingTraffic>(
      `/exploration/findings/${id}/traffic/${bindingId}${contextTask ? `?context_task=${encodeURIComponent(contextTask)}` : ""}`,
      { version },
    ),
  orderFindingTraffic: (id: string, binding_ids: string[], version: number, contextTask?: string) =>
    http<FindingTraffic>(
      `/exploration/findings/${id}/traffic/order${contextTask ? `?context_task=${encodeURIComponent(contextTask)}` : ""}`,
      { method: "PUT", body: JSON.stringify({ binding_ids, version }) },
    ),
  findingTrafficDetail: (id: string, bindingId: string, contextTask?: string) =>
    get<FindingTrafficDetail>(
      `/exploration/findings/${id}/traffic/${bindingId}${contextTask ? `?context_task=${encodeURIComponent(contextTask)}` : ""}`,
    ),
  findingTrafficBody: (
    id: string,
    bindingId: string,
    side: "request" | "response",
    offset: number,
    contextTask?: string,
  ) =>
    get<EvidenceBodyPreview>(
      `/exploration/findings/${id}/traffic/${bindingId}/body?side=${side}&offset=${offset}${contextTask ? `&context_task=${encodeURIComponent(contextTask)}` : ""}`,
    ),
  downloadFindingTrafficBody: async (
    id: string,
    bindingId: string,
    side: "request" | "response",
    contextTask?: string,
  ) => {
    const token = getToken();
    const response = await fetch(
      `/api/exploration/findings/${id}/traffic/${bindingId}/body?side=${side}&download=1${contextTask ? `&context_task=${encodeURIComponent(contextTask)}` : ""}`,
      { headers: token ? { Authorization: `Bearer ${token}` } : {} },
    );
    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: "downloadfailed" }));
      throw new Error(error.error ?? "downloadfailed");
    }
    const blob = await response.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `evidence-${bindingId}-${side}.bin`;
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  },
  // vulnerabilitychainroute:thisvulnerabilitynodeback溯totaskinitialnodeofsubimage(node + close系)。
  findingLineage: (id: string) => get<{ nodes: TaskNode[]; edges: Edge[] }>(`/exploration/findings/${id}/lineage`),
  setFindingStatus: (id: string, status: FindingStatus) => patch<Finding>(`/exploration/findings/${id}`, { status }),
  setFindingSeverity: (id: string, severity: Severity) => patch<Finding>(`/exploration/findings/${id}`, { severity }),
  // onesecondarysavevulnerabilityofname/category/strictheavyetclevel(discoverycolumntablerowinsideedituse),onlypassappearoffield。
  updateFinding: (
    id: string,
    fields: { name?: string; vulnclass?: string; severity?: Severity; status?: FindingStatus },
  ) => patch<Finding>(`/exploration/findings/${id}`, fields),
  // deletevulnerability:remove findings record + sourceexplorationnode(fromdiscoverycolumntable/taskdiscovery Tab/explorationimageoneand消lose)。
  deleteFinding: (id: string) => del<{ deleted: boolean; id: number }>(`/exploration/findings/${id}`),
  findingRetests: (id: string) =>
    get<{ retests: FindingRetest[] }>(`/exploration/findings/${encodeURIComponent(id)}/retests`).then((r) =>
      arr(r.retests),
    ),
  activeFindingRetests: () =>
    get<{ retests: ActiveFindingRetest[] }>("/exploration/findings/retests/active").then((r) => arr(r.retests)),
  startFindingRetest: (id: string, notes: string) =>
    post<{ retest: FindingRetest; created: boolean }>(`/exploration/findings/${encodeURIComponent(id)}/retests`, {
      notes,
    }),
  deepenFinding: (id: string, description: string) =>
    post<FindingDeepenResponse>(`/exploration/findings/${id}/deepen`, { description }),
  intents: (task?: string) => get<TaskNode[]>(`/exploration/intents${tq(task)}`).then(arr),
  tokenStats: (task?: string) =>
    get<{ workers: TokenUsage[]; sessions: SessionTokenUsage[]; total: TokenTotal }>(
      `/exploration/tokens${tq(task)}`,
    ).then((r) => ({
      workers: arr(r.workers),
      sessions: arr(r.sessions),
      total: r.total,
    })),
  tokenDaily: (days = 30) => get<DailyTokenBucket[]>(`/tokens/daily?days=${days}`).then(arr),
  conversationTokens: () =>
    get<ConvTokenSummary[]>("/tokens/conversations")
      .then(arr)
      .catch(() => [] as ConvTokenSummary[]),
  explorationGraph: (task?: string) => get<{ nodes: TaskNode[]; edges: Edge[] }>(`/exploration/graph${tq(task)}`),
  // broadcastreportboard:serviceendbycreatesmoothsequencedividepageofexplorationnode(defaultmostnewinfront)。
  explorationNodes: (task: string, query: ExplorationNodeQuery = {}) => {
    const q = new URLSearchParams();
    if (task) q.set("task", task);
    q.set("page", String(query.page ?? 1));
    q.set("size", String(query.size ?? 20));
    if (query.kinds?.length) q.set("kind", query.kinds.join(","));
    if (query.states?.length) q.set("state", query.states.join(","));
    if (query.q?.trim()) q.set("q", query.q.trim());
    if (query.order === "asc") q.set("order", "asc");
    return get<ExplorationNodePage>(`/exploration/nodes?${q.toString()}`).then((r) => ({
      items: arr(r.items),
      total: r.total ?? 0,
      page: r.page ?? 1,
      size: r.size ?? query.size ?? 20,
      edges: arr(r.edges),
      refs: r.refs ?? {},
      assets: r.assets ?? {},
    }));
  },
  activity: (task?: string, opts?: { intent?: string; since?: number; limit?: number }) => {
    const q = new URLSearchParams();
    if (task) q.set("task", task);
    if (opts?.intent) q.set("intent", opts.intent);
    if (opts?.since) q.set("since", String(opts.since));
    if (opts?.limit) q.set("limit", String(opts.limit));
    return get<{ items: Activity[]; cursor: number }>(`/exploration/activity?${q.toString()}`).then((r) => ({
      items: arr(r.items),
      cursor: r.cursor ?? 0,
    }));
  },
  activityDetail: (id: number, task?: string) => get<{ detail: string }>(`/exploration/activity/${id}${tq(task)}`),
  // Reverse-paginated session history. session = "main" | "plan" | "intent:<id>".
  // before=0 → latest page; before=<id> → the older page ending before that id.
  // snapshotCursor is the TASK-level max id at query time — open the task SSE at
  // since=snapshotCursor so history (id≤cursor) and the live tail (id>cursor) meet
  // gap-free. hasMore = still-older steps exist (drives scroll-up loading).
  activityHistory: (task: string, session: string, before = 0, limit = 200) => {
    const q = new URLSearchParams({ session, limit: String(limit) });
    if (task) q.set("task", task);
    if (before > 0) q.set("before", String(before));
    return get<{ items: Activity[]; snapshot_cursor: number; earliest_cursor: number; has_more: boolean }>(
      `/exploration/activity/history?${q.toString()}`,
    ).then((r) => ({
      items: arr(r.items),
      snapshotCursor: r.snapshot_cursor ?? 0,
      earliestCursor: r.earliest_cursor ?? 0,
      hasMore: !!r.has_more,
    }));
  },
  // Paged worker (intent) session list — reaches past the legacy fixed 300 cap.
  // before=0 → newest page; before=<id> → older page. has_more = older intents exist.
  intentsPage: (task: string, before = 0, limit = 300) => {
    const q = new URLSearchParams({ limit: String(limit) });
    if (task) q.set("task", task);
    q.set("before", String(before > 0 ? before : 0));
    q.set("page", "1"); // marker so the backend returns the paged {items,has_more} shape
    return get<{ items: TaskNode[]; has_more: boolean }>(`/exploration/intents?${q.toString()}`).then((r) => ({
      items: arr(r.items),
      hasMore: !!r.has_more,
    }));
  },

  // Main-agent conversation segments of a task. Each segment is a resettable session
  // (clean transcript/context) over the same task; `current` is the writable one.
  mainSessions: (task: string) =>
    get<{ sessions: { seq: number; created_at: string }[]; current: number }>(
      `/exploration/main-sessions${tq(task)}`,
    ).then((r) => ({ sessions: arr(r.sessions), current: r.current ?? 0 })),
  // Start a fresh main-agent session segment (does not touch the task's graph/assets/goal).
  newMainSession: (task: string) =>
    post<{ seq: number; created_at: string; current: number }>(`/exploration/main-session/new${tq(task)}`),

  // ---- traffic / audit / report / chat ----
  audit: (task?: string) => get<Audit>(`/audit${tq(task)}`),
  traffic: (
    page = 0,
    size = 100,
    host = "",
    method = "",
    q = "",
    opts: {
      body?: string;
      path?: string;
      status?: string;
      respMin?: string;
      respMax?: string;
      sort?: string;
      order?: string;
    } = {},
  ) =>
    get<TrafficResp>(
      `/traffic?page=${page}&size=${size}` +
        (host ? `&host=${encodeURIComponent(host)}` : "") +
        (method && method !== "all" ? `&method=${encodeURIComponent(method)}` : "") +
        (q ? `&q=${encodeURIComponent(q)}` : "") +
        (opts.body ? `&body=${encodeURIComponent(opts.body)}` : "") +
        (opts.path ? `&path=${encodeURIComponent(opts.path)}` : "") +
        (opts.status && opts.status !== "all" ? `&status=${encodeURIComponent(opts.status)}` : "") +
        (opts.respMin ? `&resp_min=${encodeURIComponent(opts.respMin)}` : "") +
        (opts.respMax ? `&resp_max=${encodeURIComponent(opts.respMax)}` : "") +
        (opts.sort ? `&sort=${encodeURIComponent(opts.sort)}` : "") +
        (opts.order ? `&order=${encodeURIComponent(opts.order)}` : ""),
    ),
  trafficExchange: (id: string) => get<TrafficDetail>(`/traffic/exchange?id=${encodeURIComponent(id)}`),
  trafficHosts: () => get<{ hosts: TrafficHost[] }>(`/traffic/hosts`),
  trafficDeleteHost: (host: string) => del<{ deleted: number }>(`/traffic?host=${encodeURIComponent(host)}`),
  trafficDeleteHosts: (hosts: string[]) => del<{ deleted: number }>(`/traffic/hosts`, { hosts }),
  // Purges every exchange and compacts the index; `reclaimed` is the bytes of
  // index handed back to the filesystem. Evidence bound to findings is kept.
  trafficDeleteAll: () => del<{ deleted: number; reclaimed: number }>(`/traffic/all`),

  // ---- app settings (runtime toggles) ----
  settings: () => get<Settings>(`/settings`),
  setSettings: (patch: Partial<Settings>) => put<Settings>(`/settings`, patch),
  // Run a real "test" search with the given (or saved) config to verify it works.
  testWebSearch: (patch: {
    web_search_backend?: string;
    web_search_proxy?: string;
    brave_search_api_key?: string;
    tavily_search_api_key?: string;
  }) => post<{ ok: boolean; error?: string; count?: number; backend?: string }>(`/settings/web-search/test`, patch),

  // ---- vulnerability IM push ----
  // channelismultiplerealexample资source（sameonetypecanallocatemultiplemachinedeviceperson、eachhavepassedfilterrulethen），thereforestandalonebecomegroup，
  // not塞enter扁平of settings keyvaluehere。
  notifyMeta: () => get<NotificationMeta>(`/notify/meta`),
  notifyChannels: () =>
    get<{ channels: NotificationChannel[] }>(`/notify/channels`).then((r) => arr(r.channels)),
  notifyCreateChannel: (payload: {
    name: string;
    kind: string;
    enabled?: boolean;
    mode?: string;
    config: Record<string, unknown>;
    filter?: NotificationFilter;
    rate_per_min?: number;
  }) => post<{ id: number }>(`/notify/channels`, payload),
  // PATCH semantic：onlysubmitneedchangeoffield。config hereofcovercodevalueas isbackpassi.e.tableshow「maintainoriginalvalue」。
  notifyUpdateChannel: (
    id: number,
    payload: {
      name?: string;
      kind?: string;
      enabled?: boolean;
      mode?: string;
      config?: Record<string, unknown>;
      filter?: NotificationFilter;
      rate_per_min?: number;
    },
  ) => patch<{ id: number }>(`/notify/channels/${id}`, payload),
  notifyDeleteChannel: (id: number) => del<{ ok: boolean }>(`/notify/channels/${id}`),
  // syncsendoneitemtestmessage；failedwhenafterendsessiontochanneloforiginalerrorbackpass，supplyarrangecheckconfiguration。
  notifyTestChannel: (id: number) => post<{ ok: boolean; latency_ms: number }>(`/notify/channels/${id}/test`),
  notifyDeliveries: (q: { channelId?: number; state?: string; page?: number; pageSize?: number } = {}) => {
    const p = new URLSearchParams();
    if (q.channelId) p.set("channel_id", String(q.channelId));
    if (q.state) p.set("state", q.state);
    p.set("page", String(q.page ?? 1));
    p.set("page_size", String(q.pageSize ?? 50));
    return get<{ deliveries: NotificationDelivery[]; total: number; page: number; page_size: number }>(
      `/notify/deliveries?${p.toString()}`,
    ).then((r) => ({ ...r, deliveries: arr(r.deliveries) }));
  },
  notifyRetryDelivery: (id: number) => post<{ ok: boolean }>(`/notify/deliveries/${id}/retry`),
  report: async (task?: string) => {
    if (MOCK) return mockReport(task);
    const token = getToken();
    const r = await fetch(`/api/report${tq(task)}`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    if (!r.ok) throw new Error(`report: ${r.status}`);
    return r.text();
  },
  chatMentions: (kind: string, query: string, signal?: AbortSignal, cursor = "") =>
    http<{ items: ChatMention[]; next_cursor?: string }>(
      `/chat/mentions?${new URLSearchParams({ kind, q: query, cursor })}`,
      { signal },
    ),
  chat: (message: string, task?: string, attachments?: ChatAttachment[], seg?: number, preset?: string) =>
    post<{ reply: string; mode: string }>(`/chat${tq(task)}`, { message, attachments, seg, preset }),
  chatStatus: (taskId: string) => get<{ running: boolean }>(`/tasks/${taskId}/chat/status`),
  // way1 fileupload:falltosession/taskworkdirectory uploads/，returncansupply agent Read ofeach otherforpath。
  chatUpload: async (scope: "task" | "session" | "staging", id: string, files: File[]) => {
    if (MOCK)
      return {
        attachments: files.map((f) => ({
          name: f.name,
          path: `uploads/${f.name}`,
          size: f.size,
          abs: `/mock/${f.name}`,
        })),
      };
    const fd = new FormData();
    for (const f of files) fd.append("file", f);
    const token = getToken();
    const r = await fetch(`/api/chat/upload?scope=${scope}&id=${encodeURIComponent(id)}`, {
      method: "POST",
      headers: { ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      body: fd,
    });
    if (!r.ok) throw new Error(`uploadfailed: ${r.status} ${await r.text()}`);
    return r.json() as Promise<{ attachments: ChatAttachment[] }>;
  },
  stopChat: (taskId: string) => post<{ status: string }>(`/tasks/${taskId}/chat/stop`, {}),

    // ---- LLM ----
  getLLM: () =>
    get<{
      configured: boolean;
      provider: string;
      model: string;
      base_url: string;
      proxy?: string;
      key_set: boolean;
      rate_per_second?: number;
      rate_per_minute?: number;
      context_window_k?: number;
      thinking_type?: string;
      reasoning_effort?: string;
    }>("/llm"),
  setLLM: (
    provider: string,
    model: string,
    base_url: string,
    api_key: string,
    rate_per_second = 0,
    rate_per_minute = 0,
    proxy = "",
    context_window_k = 0,
  ) => post("/llm", { provider, model, base_url, proxy, api_key, rate_per_second, rate_per_minute, context_window_k }),
  testLLM: (
    provider: string,
    model: string,
    base_url: string,
    api_key: string,
    proxy = "",
    thinking_type = "",
    reasoning_effort = "",
    profile_id?: number,
    streaming = true, // usethisconfigurationrealofreceivesendmodecometest，do notlet"streamingcanpass、nonstreamingnotpass"漏tosessionhere
    session_header_key = "", // nonempty=testrequestalsocarrythiscustomsessionhead（valueisonesecondaryability session id）
  ) =>
    // reply = modelpracticalreply(alreadytruncate);onecountcharacterallnotbackofconfigurationafterenddirectjudgefailed
    post<{ ok: boolean; error?: string; latency_ms?: number; model?: string; reply?: string }>("/llm/test", {
      provider,
      model,
      base_url,
      proxy,
      api_key,
      thinking_type,
      reasoning_effort,
      profile_id,
      streaming,
      session_header_key,
    }),
  llmProfiles: () => get<{ profiles: LLMProfile[] }>("/llm/profiles").then((r) => arr(r.profiles)),
  saveLLMProfile: (p: {
    id?: number; // omit/0 = create; set = update that profile
    name: string;
    format: string;
    model: string;
    base_url?: string;
    proxy?: string;
    api_key?: string; // blank on update keeps the existing key
    rate_per_second?: number;
    rate_per_minute?: number;
    context_window_k?: number;
    thinking_type?: string; // ""(notsend)|"disabled"|"enabled"
    reasoning_effort?: string; // ""(notsend)|"low"|"medium"|"high"|"xhigh"|"max"
    priority?: number; // roundinquiresmoothbit，越big越firstuse
    pool_exclude?: boolean; // true=notdoisfailuretransfertarget
    streaming?: boolean; // true(default)=streaming | false=nonstreaming
    max_tokens?: number; // singlesecondaryreplyoutputlimit；0=notsend，byserviceenddefaultvaluedecideset
    max_tokens_field?: string; // ""=max_tokens(default) | "max_completion_tokens"（only openai format）
    session_header_key?: string; // nonempty=eachsecondaryrequestcarrythis HTTP head，headvalue=currentsession session id；""=notsend
    retry?: LLMRetryOverride; // thisconfigurationofretrycoverage；eachitemkeep 0 = followrandomfullscoperetrystrategy
  }) => post<{ id: number }>("/llm/profiles", p),
  deleteLLMProfile: (id: string) => del<{ deleted: number }>(`/llm/profiles/${id}`),
  activateLLMProfile: (id: string) => post<{ ok: boolean }>("/llm/profiles/active", { id: Number(id) }),
  // roundinquirechainofpracticalsmoothsequence + eachconfigurationof熔breakstatus。
  llmPool: () => get<LLMPoolStatus>("/llm/pool"),
  // clear熔break，letbelowonesecondarycall立刻retrythisconfiguration；notpass id = allclear。
  resetLLMPool: (id?: string) => post<LLMPoolStatus>("/llm/pool/reset", { id: id ? Number(id) : 0 }),
  // fullscoperetrystrategy（fivelayerrespectiveofsecondarycount+interval）。full 0 = allgobuilt-indefault。
  llmRetryPolicy: () => get<LLMRetryPolicy>("/llm/retry-policy"),
  saveLLMRetryPolicy: (p: LLMRetryPolicy) => post<LLMRetryPolicy>("/llm/retry-policy", p),
  fetchLLMModels: (provider: string, base_url: string, api_key: string, proxy = "", profile_id?: number) =>
    post<{ ok: boolean; error?: string; models?: string[] }>("/llm/models", {
      provider,
      base_url,
      api_key,
      proxy,
      profile_id,
    }),

  // ---- agents ----
  agents: () => get<{ agents: Agent[] }>("/agents").then((r) => arr(r.agents)),
  getAgent: (key: string) => get<AgentDetail>(`/agents/${key}`),
  createAgent: (key: string, name: string, description = "") => post<Agent>("/agents", { key, name, description }),
  updateAgent: (key: string, name: string, description = "") =>
    patch<{ ok: boolean }>(`/agents/${key}`, { name, description }),
  deleteAgent: (key: string) => del<{ deleted: string }>(`/agents/${key}`),

  // ---- conversations (chat page) ----
  conversations: () => get<{ conversations: Conversation[] }>("/conversations").then((r) => arr(r.conversations)),
  createConversation: (agent_key: string, title = "", llm_profile_id?: number | null) =>
    post<Conversation>("/conversations", { agent_key, title, llm_profile_id: llm_profile_id ?? null }),
  updateConversation: (id: number, input: { title?: string; pinned?: boolean }) =>
    patch<Conversation>(`/conversations/${id}`, input),
  renameConversation: (id: number, title: string) => patch<Conversation>(`/conversations/${id}`, { title }),
  pinConversation: (id: number, pinned: boolean) => patch<Conversation>(`/conversations/${id}`, { pinned }),
  updateConversationProfile: (id: number, llm_profile_id: number | null) =>
    patch<{ ok: boolean }>(`/conversations/${id}/profile`, { llm_profile_id }),
  deleteConversation: (id: number) => del<{ deleted: number }>(`/conversations/${id}`),
  deleteConversations: (ids: number[]) =>
    post<{ items: { id: number; ok: boolean; error?: string }[] }>("/conversations/delete/batch", { ids }),
  // Incremental tail: steps after `since` (id ASC) — live poll + post-send fetch.
  conversationMessages: (id: number, since = 0) =>
    get<{ items: Activity[]; cursor: number; running: boolean }>(`/conversations/${id}/messages?since=${since}`).then(
      (r) => ({ items: arr(r.items), cursor: r.cursor ?? 0, running: !!r.running }),
    ),
  // Reverse pagination: the latest `limit` steps (before=0) or the page of older
  // steps ending before id `before`. hasMore = still-older steps exist.
  conversationHistory: (id: number, before = 0, limit = 200) => {
    const q = new URLSearchParams({ limit: String(limit) });
    if (before > 0) q.set("before", String(before));
    return get<{ items: Activity[]; cursor: number; running: boolean; hasMore: boolean }>(
      `/conversations/${id}/messages?${q.toString()}`,
    ).then((r) => ({ items: arr(r.items), cursor: r.cursor ?? 0, running: !!r.running, hasMore: !!r.hasMore }));
  },
  conversationMsgDetail: (id: number, seq: number) =>
    get<{ detail: string }>(`/conversations/${id}/messages/${seq}`).then((r) => r.detail ?? ""),
  sendConversationMessage: (id: number, message: string, attachments?: ChatAttachment[], preset?: string) =>
    post<{ status: string }>(`/conversations/${id}/messages`, { message, attachments, preset }),

  // threeendpredictset Agent(testmode)
  presets: () => get<{ presets: { id: string; name: string; description: string }[] }>("/presets"),
    // ---- assetsurveying ----
  surveyConfig: () => get<Record<string, SurveyPlatform>>(`/survey/config`),
  surveySet: (platform: string, input: { enabled: boolean; key?: string; base_url?: string }) =>
    put<SurveyPlatform>(`/survey/config`, { platform, ...input }),
  surveyTest: (platform: string, key = "", base_url = "") => post<{ ok: boolean; quota: string; error: string }>(`/survey/test`, { platform, key, base_url }),
  surveyLog: () => get<{ items: SurveyLogRow[] }>(`/survey/log`),
  // ---- passknow ----
  notifyConfig: () => get<NotifyConfig>(`/notify/config`),
  notifySet: (input: NotifyConfig) => put<NotifyConfig>(`/notify/config`, input),
  notifyTest: () => post<{ ok: boolean }>(`/notify/test`, {}),
  // ---- Tavily number池 ----
  tavilyPool: () => get<{ keys: TavilyKeyRow[] }>(`/websearch/pool`),
  tavilyPoolSet: (keys: { id: string; label: string; key?: string; enabled: boolean }[]) =>
    put<{ keys: TavilyKeyRow[] }>(`/websearch/pool`, { keys }),
  tavilyPoolTest: (id = "", key = "") => post<{ ok: boolean; remaining: number }>(`/websearch/pool/test`, { id, key }),
  // ---- POC 订阅 ----
  pocSources: () => get<{ sources: PocSourceRow[]; history: Record<string, PocSyncRow[]> }>(`/pocs/sources`),
  pocSourcesSet: (sources: Partial<PocSourceRow>[], ensureOfficial = false) =>
    put<{ sources: PocSourceRow[] }>(`/pocs/sources`, { sources, ensure_official: ensureOfficial }),
  pocSync: (id: string) => post<{ ok: boolean; added: number; updated: number; message: string }>(`/pocs/sources/${id}/sync`, {}),
  // ---- businessbuild模 ----
  apiModels: (taskId = 0) => get<{ items: ApiModelRow[] }>(`/apimodels${taskId ? `?task_id=${taskId}` : ""}`),
  apiModelGet: (id: number) => get<ApiModelRow>(`/apimodels/${id}`),
  apiModelDelete: (id: number) => del(`/apimodels/${id}`),
  // ---- interceptfrontsuffixwhitenamesingle ----
  interceptPrefixes: () => get<{ prefixes: string }>(`/intercept/prefixes`),
  interceptPrefixesSet: (prefixes: string) => put<{ ok: boolean }>(`/intercept/prefixes`, { prefixes }),
  stopConversation: (id: number) => post<{ status: string }>(`/conversations/${id}/stop`, {}),
  saveAgentPrompt: (key: string, template: string, note = "") =>
    put<{ version: number }>(`/agents/${key}/prompt`, { template, note }),
  resetAgentPrompt: (key: string) => post<{ version: number }>(`/agents/${key}/prompt/reset`, {}),
  // wrap uppromptword(timeout/stepcount耗尽of settlement prompt);prompt emptystring=clearcoverage、usebuilt-indefault;
  // max_turns omitthennotmove、pass 0=usebuilt-indefaultroundcount
  saveAgentWrapup: (key: string, prompt: string, maxTurns?: number) =>
    put<{ ok: boolean }>(`/agents/${key}/wrapup`, { prompt, max_turns: maxTurns }),
  resetAgentWrapup: (key: string) =>
    post<{ ok: boolean; wrapup_default: string; wrapup_max_turns_default: number }>(`/agents/${key}/wrapup/reset`, {}),
  // taskleveltimeoutwrap upword(only worker/planner);prompt empty=clear、usebuilt-indefault
  saveAgentTaskTimeoutWrapup: (key: string, prompt: string, maxTurns?: number) =>
    put<{ ok: boolean }>(`/agents/${key}/wrapup/task-timeout`, { prompt, max_turns: maxTurns }),
  resetAgentTaskTimeoutWrapup: (key: string) =>
    post<{ ok: boolean; task_timeout_wrapup_default: string; task_timeout_wrapup_max_turns_default: number }>(
      `/agents/${key}/wrapup/task-timeout/reset`,
      {},
    ),
  // P3 triggers (onlycustom agent)
  agentTriggers: (key: string) =>
    get<{ triggers: AgentTrigger[] }>(`/agents/${key}/triggers`).then((r) => arr(r.triggers)),
  createTrigger: (key: string, t: Omit<AgentTrigger, "id" | "agent_key" | "last_fire">) =>
    post<AgentTrigger>(`/agents/${key}/triggers`, t),
  updateTrigger: (id: number, t: Omit<AgentTrigger, "id" | "agent_key" | "last_fire">) =>
    patch<{ ok: boolean }>(`/triggers/${id}`, t),
  deleteTrigger: (id: number) => del<{ deleted: number }>(`/triggers/${id}`),
  saveAgentConfig: (
    key: string,
    patch: {
      llm_profile_id?: number | null; // number=bind；null=unbind(followrandomtask/fullscope)；default=notmove
      max_turns?: number;
      run_seconds?: number;
      web_search?: boolean;
      interactive_shell?: boolean;
      trigger_run_mode?: "serial" | "parallel";
      trigger_merge_mode?: "by_task" | "all" | "none";
      trigger_max_parallel?: number;
    },
  ) => put<{ ok: boolean }>(`/agents/${key}/config`, patch),
  agentPromptVersions: (key: string) =>
    get<{ versions: PromptVersion[] }>(`/agents/${key}/prompts`).then((r) => arr(r.versions)),
  agentVariables: (key: string) =>
    get<{ variables: PromptVar[] }>(`/agents/${key}/variables`).then((r) => arr(r.variables)),
  previewAgentPrompt: (key: string, template: string, sample?: Record<string, string>) =>
    post<{ rendered: string; error?: string }>(`/agents/${key}/prompt/preview`, { template, sample }),
  getAgentVisibility: (key: string) => get<{ mcp: number[]; skill: string[] }>(`/agents/${key}/visibility`),
  setAgentVisibility: (key: string, mcp: number[], skill: string[]) =>
    put<{ ok: boolean }>(`/agents/${key}/visibility`, { mcp, skill }),

  // ---- tools (built-intooldirectory) ----
  tools: () => get<{ tools: Tool[] }>("/tools").then((r) => arr(r.tools)),
  saveTool: (key: string, patch: Pick<Tool, "description" | "schema" | "agents" | "enabled">) =>
    put<{ ok: boolean }>(`/tools/${key}`, patch),
  resetTool: (key: string) => post<{ ok: boolean }>(`/tools/${key}/reset`, {}),
  // custom tools (customtool)
  createCustomTool: (
    t: Pick<Tool, "key" | "description" | "schema" | "agents" | "enabled" | "kind" | "exec" | "deferred">,
  ) => post<{ key: string }>("/tools/custom", t),
  updateCustomTool: (
    key: string,
    t: Pick<Tool, "description" | "schema" | "agents" | "enabled" | "kind" | "exec" | "deferred">,
  ) => put<{ ok: boolean }>(`/tools/custom/${key}`, t),
  deleteCustomTool: (key: string) => del<{ deleted: string }>(`/tools/custom/${key}`),
  testCustomTool: (body: { kind: string; exec: Record<string, unknown>; params: Record<string, unknown> }) =>
    post<{ output: string; is_error: boolean }>("/tools/custom/test", body),
  detectPython: () => post<{ python_interpreter: string }>("/settings/python/detect", {}),

  // ---- mcp ----
  mcpServers: () => get<{ servers: MCPServer[] }>("/mcp").then((r) => arr(r.servers)),
  saveMcpServer: (m: Partial<MCPServer>) => post<{ id: number }>("/mcp", m),
  deleteMcpServer: (id: number) => del<{ deleted: number }>(`/mcp/${id}`),
  mcpTools: (id: number) => get<{ tools: MCPTool[] }>(`/mcp/${id}/tools`).then((r) => arr(r.tools)),
  refreshMcpServer: (id: number) => post<{ tools: MCPTool[] }>(`/mcp/${id}/refresh`, {}).then((r) => arr(r.tools)),

  // ---- assetsync (ScopeSentry datasource) ----
  ssStatus: () =>
    get<{ exists: boolean; configured: boolean; enabled: boolean; reachable: boolean; url?: string; tools: string[] }>(
      "/sync/scopesentry/status",
    ),
  ssDatasource: (body: { url?: string; api_key?: string }) =>
    post<{ id: number; enabled: boolean }>("/sync/scopesentry/datasource", body),
  ssProjects: (page = 1, size = 50, search = "") =>
    get<{ projects: SSProject[]; tag: Record<string, number> }>(
      `/sync/scopesentry/projects?page=${page}&size=${size}${search ? `&search=${encodeURIComponent(search)}` : ""}`,
    ).then((r) => ({ projects: arr(r.projects), tag: r.tag ?? {} })),
  ssTasks: (page = 1, size = 50, search = "") =>
    get<{ tasks: SSTask[] }>(
      `/sync/scopesentry/tasks?page=${page}&size=${size}${search ? `&search=${encodeURIComponent(search)}` : ""}`,
    ).then((r) => arr(r.tasks)),
  ssSync: (body: {
    dimension: "project" | "task";
    targets: string[];
    asset_types: string[];
    create_company?: boolean;
    page_size?: number;
  }) =>
    post<{
      synced: Record<string, number>;
      companies: string[] | null;
      warnings: string[] | null;
      errors: string[] | null;
    }>("/sync/scopesentry/sync", body),

  // ---- skills (filesystem) ----
  skills: () => get<{ skills: SkillItem[] }>("/skills").then((r) => arr(r.skills)),
  createSkill: (s: {
    name: string;
    description: string;
    license?: string;
    compatibility?: string;
    mcps?: string[];
    instructions?: string;
  }) => post<{ name: string }>("/skills", s),
  // uploadSkill installs a skill from a .zip (multipart). Surfaces the backend
  // error text (e.g. already exists / lack SKILL.md) so the UI can show a precise message.
  uploadSkill: async (file: File, overwrite = false): Promise<{ name: string; files: number }> => {
    if (MOCK) return { name: file.name.replace(/\.zip$/i, ""), files: 1 };
    const fd = new FormData();
    fd.append("file", file);
    const token = getToken();
    const r = await fetch(`/api/skills/upload${overwrite ? "?overwrite=true" : ""}`, {
      method: "POST",
      body: fd,
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    const body = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error(body?.error || `uploadfailed(${r.status})`);
    return body;
  },
  deleteSkill: (name: string) => del<{ deleted: string }>(`/skills/${name}`),
  updateSkillMeta: (
    name: string,
    meta: { mcps?: string[]; description?: string; license?: string; compatibility?: string },
  ) => put<{ ok: boolean }>(`/skills/${name}/meta`, meta),
  createSkillDir: (skill: string, path: string) => post<{ dir: string }>(`/skills/${skill}/dirs`, { path }),
  skillFiles: (name: string) => get<{ files: string[] }>(`/skills/${name}/files`).then((r) => r.files),
  readSkillFile: (name: string, file: string) =>
    get<{ content: string; file: string }>(`/skills/${name}/files/${file}`).then((r) => r.content),
  writeSkillFile: (name: string, file: string, content: string) =>
    put<{ ok: boolean }>(`/skills/${name}/files/${file}`, { content }),
  deleteSkillPath: (skill: string, path: string) => del<{ deleted: string }>(`/skills/${skill}/files/${path}`),
  skillUsage: (name: string, limit = 50) =>
    get<{ calls: SkillCall[] }>(`/skills/${name}/usage?limit=${limit}`).then((r) => arr(r.calls)),
  missingSkills: (limit = 20) =>
    get<{ missing: MissingSkill[] }>(`/skills/missing?limit=${limit}`).then((r) => arr(r.missing)),

  // ---- visibility (MCP resource side) ---- (agent ids are strings per spec)
  resourceVisibility: (kind: string, id: number) =>
    get<{ agents: string[] }>(`/visibility/${kind}/${id}`).then((r) => arr(r.agents)),
  toggleVisibility: (agentId: string, kind: string, resourceId: number, visible: boolean) =>
    post<{ ok: boolean }>("/visibility/toggle", { agent_id: agentId, kind, resource_id: resourceId, visible }),

  // ---- visibility (Skill，byname) ----
  skillVisibility: (name: string) => get<{ agents: string[] }>(`/visibility/skill/${name}`).then((r) => arr(r.agents)),
  toggleSkillVisibility: (agentId: string, skillName: string, visible: boolean) =>
    post<{ ok: boolean }>("/visibility/skill/toggle", { agent_id: agentId, skill_name: skillName, visible }),

  // ---- intercept rules ----
  interceptRules: () => get<{ rules: InterceptRule[] }>("/intercept/rules").then((r) => arr(r.rules)),
  createInterceptRule: (rule: Omit<InterceptRule, "id" | "created_at" | "updated_at">) =>
    post<InterceptRule>("/intercept/rules", rule),
  updateInterceptRule: (id: number, rule: Omit<InterceptRule, "id" | "created_at" | "updated_at">) =>
    put<InterceptRule>(`/intercept/rules/${id}`, rule),
  deleteInterceptRule: (id: number) => del<{ deleted: number }>(`/intercept/rules/${id}`),
  toggleInterceptRule: (id: number, enabled: boolean) =>
    post<{ ok: boolean; enabled: boolean }>(`/intercept/rules/${id}/toggle`, { enabled }),

  // ---- asset intercept rules（assetintercept：fullscope黑namesingle） ----
  assetInterceptRules: () => get<{ rules: AssetInterceptRule[] }>("/asset-intercept/rules").then((r) => arr(r.rules)),
  createAssetInterceptRule: (rule: Pick<AssetInterceptRule, "enabled" | "kind" | "pattern" | "note">) =>
    post<AssetInterceptRule>("/asset-intercept/rules", rule),
  updateAssetInterceptRule: (id: number, rule: Pick<AssetInterceptRule, "enabled" | "kind" | "pattern" | "note">) =>
    put<AssetInterceptRule>(`/asset-intercept/rules/${id}`, rule),
  deleteAssetInterceptRule: (id: number) => del<{ deleted: number }>(`/asset-intercept/rules/${id}`),
  toggleAssetInterceptRule: (id: number, enabled: boolean) =>
    post<{ ok: boolean; enabled: boolean }>(`/asset-intercept/rules/${id}/toggle`, { enabled }),

  // ---- intercept pending (ask) ----
  // ---- tool箱（Repeater）----
  repeaterSend: (payload: { raw: string; force_https?: boolean; follow_redirect?: boolean; max_body_kb?: number; timeout?: number }) =>
    post<{ job_id: string }>("/tools/repeater/send", payload),
  repeaterCapture: (payload: { raw: string; note: string; force_https?: boolean; max_body_kb?: number }) =>
    post<{ job_id: string }>("/tools/repeater/capture", payload),
  repeaterJob: (id: string) =>
    get<{ job_id: string; state: string; kind: string; result?: RepeaterResult; png?: string; html?: string; size?: number; error?: string }>(`/tools/repeater/job/${id}`),
  repeaterStop: (id: string) => post<{ ok: boolean; state: string }>("/tools/repeater/stop", { job_id: id }),
  // ---- tool箱（Repeater history，portself AI-PENTEST）----
  repHistoryList: (q?: string, starred?: boolean) =>
    get<{ data: RepHistoryItem[] }>(`/tools/repeater/history${q || starred ? "?" + new URLSearchParams({ ...(q ? { q } : {}), ...(starred ? { starred: "1" } : {}) }).toString() : ""}`),
  repHistoryCreate: (payload: { title: string; raw: string; follow_redirect: boolean; force_https: boolean; max_body_kb: number; timeout_sec: number }) =>
    post<{ data: { id: number } }>("/tools/repeater/history", payload),
  repHistoryUpdate: (id: number, payload: Partial<{ title: string; raw: string; follow_redirect: boolean; force_https: boolean; max_body_kb: number; timeout_sec: number }>) =>
    put<{ ok: boolean }>(`/tools/repeater/history/${id}`, payload),
  repHistoryDelete: (id: number) => del<{ ok: boolean }>(`/tools/repeater/history/${id}`),
  repHistoryStar: (id: number, starred: boolean) =>
    post<{ ok: boolean }>(`/tools/repeater/history/${id}/star`, { starred }),
  // ---- tool箱（port/directoryscan，portself AI-PENTEST scan_tools）----
  portScanStart: (payload: { targets: string; ports?: string; timeout_sec?: number }) =>
    post<{ data: { job_id: number; hosts: number; ports: number } }>("/tools/portscan", payload),
  portScanList: () => get<{ data: ScanJob[] }>("/tools/portscan"),
  portScanDetail: (id: number) => get<{ data: ScanJob }>(`/tools/portscan/${id}`),
  dirScanStart: (payload: { base_url: string; wordlist?: string; extensions?: string; timeout_sec?: number }) =>
    post<{ data: { job_id: number; paths: number } }>("/tools/dirscan", payload),
  dirScanList: () => get<{ data: ScanJob[] }>("/tools/dirscan"),
  dirScanDetail: (id: number) => get<{ data: ScanJob }>(`/tools/dirscan/${id}`),
  // ---- knowledge base（portself AI-PENTEST knowledge module）----
  kbOverview: () => get<{ total: number; done: number; failed: number; vulns: number; chunks: number }>("/kb/overview"),
  kbSummaries: (q?: string) =>
    get<{ data: KBSummary[] }>(`/kb/summaries${q ? "?" + new URLSearchParams({ q }).toString() : ""}`),
  kbSummaryDetail: (taskId: number) => get<{ data: KBSummaryDetail }>(`/kb/summaries/${taskId}`),
  kbRegenerate: (taskId: number) => post<{ ok: boolean }>(`/kb/summaries/${taskId}/regenerate`, {}),
  kbSearch: (q: string, topK = 5) =>
    get<{ data: { task_id: number; title: string; score: number; text: string }[]; total_chunks: number }>(
      `/kb/search?${new URLSearchParams({ q, top_k: String(topK) }).toString()}`),
  kbDicts: (kind?: string, q?: string, source?: string) =>
    get<{ data: DictEntry[]; counts: Record<string, number> }>(
      `/kb/dicts?${new URLSearchParams({ ...(kind ? { kind } : {}), ...(q ? { q } : {}), ...(source ? { source } : {}) }).toString()}`),
  kbDictCreate: (payload: { kind: string; values: string; note?: string }) =>
    post<{ ok: boolean; added: number }>("/kb/dicts", payload),
  kbDictDelete: (id: number) => del<{ ok: boolean }>(`/kb/dicts/${id}`),
  kbDictExportUrl: (kind: string) => `/api/kb/dicts/export?kind=${kind}`,
  // ---- Webshell controlplatform / C2 point挥platform（UI straightconnect）----
  webshellExec: (payload: { target_id?: number; url?: string; password?: string; encoder?: string; script_type?: string; carrier?: string; disguise?: string; op: string; cmd?: string; path?: string; content?: string; content_b64?: string; cwd?: string; timeout?: number; headers?: string }) =>
    post<{ data: { ok: boolean; output: string; cwd: string; error: string; data_len: number; data_b64?: string } }>("/tools/webshell/exec", payload),
  webshellPrivesc: (payload: { target_id?: number; url?: string; password?: string; encoder?: string; script_type?: string; carrier?: string; disguise?: string; headers?: string; timeout?: number }) =>
    post<{ data: { os: string; user: string; host: string; summary: string; text: string; findings: { id: string; title: string; risk: string; detail: string; evidence?: string }[] } }>("/tools/webshell/privesc", payload),
  webshellExt: (payload: { target_id?: number; url?: string; password?: string; encoder?: string; script_type?: string; op: string; headers?: string; timeout?: number; ext: Record<string, unknown> }) =>
    post<{ data: { ok: boolean; output: string; error: string; data_len: number; data_b64?: string } }>("/tools/webshell/ext", payload),
  wsGenerate: (payload: { script_type: string; encoder: string; password: string; filename?: string; gate_header?: string; gate_value?: string; carrier?: string; evasive?: boolean; evasive_level?: number }) =>
    post<{ data: { path: string; filename: string; code: string; size: number; self_check?: { script_type: string; checked: number; leaked: { name: string }[]; passed: boolean } } }>("/tools/webshell/generate", payload),
  wsGenerateAI: (payload: { script_type: string; password: string; features?: string; llm_profile?: number }) =>
    post<{ data: { path: string; filename: string; code: string; size: number; generator: string; self_check?: { passed: boolean } } }>("/tools/webshell/generate-ai", payload),
  wsTargets: (q?: string) =>
    get<{ data: WSTarget[] }>(`/tools/webshell/targets${q ? "?" + new URLSearchParams({ q }).toString() : ""}`),
  wsTargetSave: (payload: Partial<WSTarget>) => post<{ ok: boolean; id: number }>("/tools/webshell/targets", payload),
  wsTargetDelete: (id: number) => del<{ ok: boolean }>(`/tools/webshell/targets/${id}`),
  wsTargetsCheck: (ids?: number[]) => post<{ data: { id: number; alive: boolean; error: string }[] }>("/tools/webshell/targets/check", { ids: ids || [] }),
  c2Status: () => get<{ data: { url: string; token_masked: string; reachable: boolean; beacons: number; error: string } }>("/tools/c2/status"),
  c2Clients: () => get<{ data: Record<string, unknown>[] }>("/tools/c2/clients"),
  c2Exec: (sessionId: string, cmd: string) =>
    post<{ data: { task_id: string } }>("/tools/c2/exec", { session_id: sessionId, cmd }),
  c2Tasks: (sessionId: string, taskId?: string) =>
    get<{ data: Record<string, unknown>[] }>(`/tools/c2/tasks?${new URLSearchParams({ session_id: sessionId, ...(taskId ? { task_id: taskId } : {}) }).toString()}`),
  c2Listeners: () => get<{ data: Record<string, unknown>[] }>("/tools/c2/listeners"),
  // c2Generate onekeygenerate beacon payload（realtwoentermake，connectionparametercompilewheninsideembed）。
  // return Blob supplyfrontenddownload；meta.server（insideembedbackconnectaddress）throughresponseheadcarryback。
  c2Generate: async (payload: { listener_id: string; format: string; server?: string }): Promise<{ blob: Blob; filename: string; server: string; downloadUrl: string }> => {
    const token = getToken();
    const r = await fetch("/api/tools/c2/generate", {
      method: "POST",
      headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      body: JSON.stringify(payload),
    });
    if (!r.ok) {
      const t = await r.text().catch(() => "");
      throw new Error(t || `generate ${r.status}`);
    }
    const cd = r.headers.get("Content-Disposition") || "";
    const m = /filename="([^"]+)"/.exec(cd);
    const data = await r.arrayBuffer();
    const blob = new Blob([data], { type: "application/octet-stream" });
    return {
      blob,
      filename: m?.[1] || "agent.bin",
      server: r.headers.get("X-Agent-Server") || "",
      downloadUrl: r.headers.get("X-Download-Url") || "", // serviceendstraightchain（enterprisemanagebrowsedevice blob download invalidoffallback）
    };
  },
  // c2LoaderGenerate bypass antivirusloaddevice：donut shellcode → 技术template（randommachinekey）→ crosscompile exe。
  c2LoaderGenerate: async (payload: { listener_id: string; technique: string; ai_poly?: boolean; server?: string }): Promise<{ blob: Blob; filename: string; downloadUrl: string }> => {
    const token = getToken();
    const r = await fetch("/api/tools/c2/loader-generate", {
      method: "POST",
      headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      body: JSON.stringify(payload),
    });
    if (!r.ok) {
      const t = await r.text().catch(() => "");
      throw new Error(t || `loader-generate ${r.status}`);
    }
    const cd = r.headers.get("Content-Disposition") || "";
    const m = /filename="([^"]+)"/.exec(cd);
    const data = await r.arrayBuffer();
    const blob = new Blob([data], { type: "application/octet-stream" });
    return { blob, filename: m?.[1] || "loader.exe", downloadUrl: r.headers.get("X-Download-Url") || "" };
  },
  c2Plugins: () => get<{ data: { id: number; name: string; description: string; commands: string[]; builtin: boolean }[] }>("/tools/c2/plugins"),
  c2PluginCreate: (payload: { name: string; description?: string; commands: string[] }) =>
    post<{ ok: boolean; id: number }>("/tools/c2/plugins", payload),
  c2PluginDelete: (id: number) => del<{ ok: boolean }>(`/tools/c2/plugins/${id}`),
  c2Schedule: (sessionId: string, action: string, opts?: { interval_sec?: number; cmd?: string; job_id?: number }) =>
    post<{ data: { output: string } }>("/tools/c2/schedule", { session_id: sessionId, action, ...opts }),
  c2KillSwitch: (sessionId?: string) =>
    post<{ data: { session_id: string; status: string }[] }>("/tools/c2/kill", { session_id: sessionId || "" }),
  c2Sysinfo: (sessionId: string) =>
    post<{ data: { report: string } }>("/tools/c2/sysinfo", { session_id: sessionId }, ),
  c2Sensitive: (sessionId: string) =>
    post<{ data: { report: string } }>("/tools/c2/sensitive", { session_id: sessionId }),
  c2ScanDeploy: (sessionId: string, action: string, opts?: { url?: string; args?: string }) =>
    post<{ data: { output: string } }>("/tools/c2/scan", { session_id: sessionId, action, ...opts }),
  c2Report: (sessionId: string) =>
    get<{ data: { report: string } }>(`/tools/c2/report?session_id=${sessionId}`),
  c2Graph: (sessionId: string) =>
    get<{ data: unknown[] }>(`/tools/c2/graph?session_id=${sessionId}`),
  c2GraphNodeAdd: (payload: { session_id: string; parent_id?: number; node_type?: string; label: string; detail?: string }) =>
    post<{ data: { id: number } }>("/tools/c2/graph/node", payload),
  c2GraphClear: (sessionId: string) =>
    fetch(`/api/tools/c2/graph/${sessionId}`, { method: "DELETE" }),
  c2AIDrive: (sessionId: string, instruction: string) =>
    post<{ data: { ai_reply?: string; executed?: number; results?: { node_id: number; cmd: string; label: string; output: string; reason: string; ok: boolean }[] } }>("/tools/c2/ai", { session_id: sessionId, instruction }),
  c2AISuggest: (sessionId: string) =>
    get<{ data: { suggestions: string } }>(`/tools/c2/ai/suggestions?session_id=${sessionId}`),
  c2AuditList: (limit?: number) =>
    get<{ data: { id: number; session_id: string; hostname: string; action: string; detail: string; created_at: string }[] }>(`/tools/c2/audit?limit=${limit || 50}`),
  c2PluginRun: (sessionId: string, pluginId: number) =>
    post<{ data: { plugin: string; steps: { cmd: string; output: string; error?: string; ms: number }[] } }>("/tools/c2/plugin/run", { session_id: sessionId, plugin_id: pluginId }),
  c2Task: (sessionId: string, type: string, args: Record<string, unknown>) =>
    post<{ data: { task_id: string } }>("/tools/c2/task", { session_id: sessionId, type, args }),
  c2Remove: (id: string) => del<{ ok: boolean }>(`/tools/c2/clients/${id}`),
  // ---- MuMu onekeystart ----
  mumuStatus: () => get<{ data: { agent_online?: boolean; android_started?: boolean; process_started?: boolean; launch_path?: string; manager?: string; error?: string } }>("/tools/mumu/status"),
  mumuLaunch: () => post<{ data: { launch?: Record<string, unknown>; adb?: Record<string, unknown> } }>("/tools/mumu/launch", {}),
  mumuConnect: () => post<{ data: Record<string, unknown> }>("/tools/mumu/connect", {}),
  mumuConfig: () => get<{ agent_url?: string; token_masked?: string; launch_path?: string }>("/tools/mumu/config"),
  mumuConfigSet: (payload: { launch_path?: string; agent_url?: string; token?: string }) =>
    post<{ ok: boolean }>("/tools/mumu/config", payload),
  c2SettingsGet: () => get<{ url: string; token_masked: string }>("/settings/c2"),
  c2SettingsSet: (payload: { url?: string; token?: string }) =>
    post<{ ok: boolean; status: string }>("/settings/c2", payload),
  // ---- vulnerabilityinplatformreportexport ----
  reportDocxUrl: (taskId: string) => `/api/tasks/${taskId}/report/docx`,
  reportMdUrl: (taskId: string) => `/api/tasks/${taskId}/report/markdown`,

  pocList: () => get<{ pocs: unknown[] }>("/pocs"),
  pocCreate: (payload: unknown) => post<{ poc: unknown }>("/pocs", payload),
  pocUpdate: (id: number, payload: unknown) =>
    put<{ poc: unknown }>(`/pocs/${id}`, payload),
  pocDelete: (id: number) => del(`/pocs/${id}`),
  pocVerify: (id: number, target: string) =>
    post<{ matched: boolean; result?: string }>(`/pocs/${id}/verify`, { target }),
  interceptStats: (windowHours: number) =>
    get<{ stats: unknown }>(`/intercept/stats?window=${windowHours}`),
  interceptPending: () => get<{ pending: InterceptPending[] }>("/intercept/pending").then((r) => arr(r.pending)),
  interceptGetOne: (id: number) => get<InterceptPending>(`/intercept/pending/${id}`),
  interceptDecide: (id: number, decision: "allowed" | "denied") =>
    post<{ ok: boolean }>(`/intercept/pending/${id}/decide`, { decision }),
  interceptExecution: (id: number, conversationId?: number) =>
    get<import("@/lib/types").InterceptExecution>(
      `/intercept/history/${id}/execution${conversationId ? `?conversation=${conversationId}` : ""}`,
    ),
  interceptDetail: (id: number) => get<InterceptDetail>(`/intercept/history/${id}`),
  interceptHistory: () => get<{ items: InterceptApprovalRow[] }>("/intercept/history").then((r) => arr(r.items)),
  interceptHistoryPage: (page = 1, size = 20, filter: InterceptApprovalFilter = {}) =>
    get<{ items: InterceptApprovalRow[]; total?: number }>(
      `/intercept/history?${interceptPageQuery(page, size, filter)}`,
    ).then((r) => ({
      items: arr(r.items),
      total: r.total ?? r.items?.length ?? 0,
    })),
  interceptTask: (taskId: string) =>
    get<{ items: InterceptApprovalRow[] }>(`/intercept/task/${taskId}`).then((r) => arr(r.items)),
  interceptTaskPage: (taskId: string, page = 1, size = 20, filter: InterceptApprovalFilter = {}) =>
    get<{ items: InterceptApprovalRow[]; total?: number }>(
      `/intercept/task/${encodeURIComponent(taskId)}?${interceptPageQuery(page, size, filter)}`,
    ).then((r) => ({
      items: arr(r.items),
      total: r.total ?? r.items?.length ?? 0,
    })),

  // ---- intercept tool-config (fullscopetoolinterceptscope) ----
  interceptGetToolConfig: async (): Promise<{ enabled_tools: string[] }> => {
    if (MOCK) return { enabled_tools: ["bash"] };
    const token = getToken();
    const r = await fetch("/api/intercept/tool-config", {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    });
    if (!r.ok) throw new Error(await r.text());
    return r.json();
  },
  interceptSetToolConfig: async (enabledTools: string[]): Promise<void> => {
    if (MOCK) return;
    const token = getToken();
    const r = await fetch("/api/intercept/tool-config", {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ enabled_tools: enabledTools }),
    });
    if (!r.ok) throw new Error(await r.text());
  },

  // ---- intercept LLM judge (modelfallbackapproval,fullscopeconfiguration) ----
  // ---- testnetworkoutputport（intranet/互connectnetdividethread）----
  netExitsGet: () => get<{ data: NetExitConfig }>("/network/exits").then((r) => r.data),
  netExitsSet: (cfg: NetExitConfig) => put<{ data: NetExitConfig }>("/network/exits", cfg).then((r) => r.data),
  netExitCheck: (exitName: string) =>
    post<{ data: { ok: boolean; detail?: string; error?: string; ms?: number } }>("/network/check", {
      exit_name: exitName, // selfinspecttargetuseoutputportsaveof probe_host/port（standalone），emptythenfallbackpublicnet DNS
    }).then((r) => r.data),
  // ---- vulnerabilitycheckheavy/mergeand ----
  findingDuplicates: () =>
    get<{ data: FindingDuplicateGroup[] }>("/exploration/findings/duplicates").then((r) => r.data ?? []),
  mergeFindings: (primaryId: number, duplicateIds: number[]) =>
    post<{ data: { merged: string[]; skipped: string[]; message: string } }>("/exploration/findings/merge", {
      primary_id: primaryId, duplicate_ids: duplicateIds,
    }).then((r) => r.data),
  batchCampaigns: () =>
    get<{ data: BatchCampaignSummary[] }>("/batch").then((r) => r.data ?? []),
  // ---- source codeaudit ----
  codeUploadsList: () => get<{ data: CodeUpload[] }>("/codeaudit/uploads").then((r) => r.data ?? []),
  codeUploadDelete: (id: string) => del<{ deleted: string }>(`/codeaudit/uploads/${id}`),
  codeAuditCreateTask: (uploadId: string, focus?: string) =>
    post<{ task_id: string; name: string; source: string }>("/codeaudit/task", {
      upload_id: uploadId, focus: focus ?? "",
    }),
  interceptGetJudgeConfig: () => get<JudgeConfig>("/intercept/judge"),
  interceptSetJudgeConfig: (cfg: JudgeConfig) => put<{ ok: boolean }>("/intercept/judge", cfg),
  interceptJudgeUsage: (days = 30) => get<JudgeUsage>(`/intercept/judge/usage?days=${days}`),

  // ---- commands (tool execution history, any tool) ----
  commands: (params?: { task?: string; q?: string; page?: number; size?: number }) => {
    const sp = new URLSearchParams();
    if (params?.task) sp.set("task", params.task);
    if (params?.q) sp.set("q", params.q);
    sp.set("page", String(params?.page ?? 0));
    sp.set("size", String(params?.size ?? 50));
    return get<{ commands: CommandRecord[]; total: number }>(`/commands?${sp}`);
  },
  // eachtoolcallsecondarycount；沿usecolumntableof task/q filter，systemcountofiswholecountresultcollectandnoncurrentpage。
  commandStats: (params?: { task?: string; q?: string }) => {
    const sp = new URLSearchParams();
    if (params?.task) sp.set("task", params.task);
    if (params?.q) sp.set("q", params.q);
    return get<{ stats: ToolStat[] }>(`/commands/stats?${sp}`);
  },

  // ---- LLM records ----
  llmRecords: (params?: { model?: string; session?: string; task?: string; page?: number; size?: number }) => {
    const sp = new URLSearchParams();
    if (params?.model) sp.set("model", params.model);
    if (params?.session) sp.set("session", params.session);
    if (params?.task) sp.set("task", params.task);
    if (params?.page !== undefined) sp.set("page", String(params.page));
    sp.set("size", String(params?.size ?? 50));
    return get<{ records: LLMRecordItem[]; total: number }>(`/llm/records?${sp}`);
  },
  llmRecordDetail: (id: number) => get<LLMRecordDetail>(`/llm/records/${id}`),
  llmTasks: () => get<{ tasks: LLMTask[] }>(`/llm/records/tasks`),
  llmRecordsDeleteTask: (task: string) => del<{ deleted: number }>(`/llm/records?task=${encodeURIComponent(task)}`),
  // bymodel聚mergethistaskof token usevolume（fromusuallyopenof llm_usage countvolume账this，one by onesecondarycallprecise，
  // per-agent bind / roundinquire / inbreak消耗allcoverage）。
  tokensByModel: (task: string) =>
    get<{ models: ModelTokenStat[] }>(`/llm/records/by-model?task=${encodeURIComponent(task)}`),

  // ---- onekeyupdate ----
  // checkbyafterendis准：downloadisafterenddoof，browsedevicecanconnect GitHub andservicedeviceconnectnotaboveof情况很usuallysee
  // （servicedeviceinintranet、proxyonlyallocateinbrowsedeviceabove），thatwhenpointupdateinevitablefailed。
  // afterendfor GitHub ofcheckinquireresulthave 30 minutebufferexist（notauthenticationof GitHub API is 60 secondary/hour/IP，
  // topbareachsecondarywholepageloadallsessioncheckonesecondary，notbufferexistsession很快耗光allocateforehead）。force=true strongmakebacksource，
  // keeptouserexplicitpoint「checkupdate」whenuse。
  checkUpdate: (force = false) => get<UpdateCheck>(`/update/check${force ? "?force=1" : ""}`),
  // 202 i.e.return，practicaldownloadinafterplatformrun，enterdegreego /api/update/stream。
  applyUpdate: () => post<{ ok: boolean; target: string }>(`/update/apply`),
  rollbackUpdate: () => post<{ ok: boolean }>(`/update/rollback`),
};

export interface RepeaterHop {
  request_sent: string;
  status_line: string;
  headers: string;
  body: string;
  elapsed_ms: number;
  err?: string;
}
export interface RepeaterResult {
  scheme: string;
  host: string;
  port: number;
  hops: RepeaterHop[];
  final: RepeaterHop;
  total_ms: number;
}
export interface RepHistoryItem {
  id: number;
  title: string;
  raw: string;
  preview: string;
  follow_redirect: boolean;
  force_https: boolean;
  max_body_kb: number;
  timeout_sec: number;
  starred: boolean;
  updated_at: string;
}

export interface ScanJob {
  id: number;
  targets: string;
  status: string;
  params?: Record<string, unknown>;
  findings?: {
    hosts?: { host: string; ports: number[] }[];
    scanned?: number;
    total?: number;
    open_total?: number;
    hits?: { path: string; status: number; size: number; location?: string }[];
  };
  created_at?: string;
}
export interface KBSummary {
  task_id: number;
  title: string;
  task_status: string;
  status: string;
  source: string;
  model: string;
  vuln_count: number;
  fact_count: number;
  updated_at: string;
}

export interface KBSummaryDetail extends KBSummary {
  summary_md: string;
  error: string;
}
export interface WSTarget {
  id: number;
  group: string;
  name: string;
  url: string;
  password: string; // onlyeditwhenaboverow；columntableinterfacenotagainbackshow（has_password replace）
  has_password?: boolean;
  encoder: string;
  script_type: string;
  note: string;
  headers: string;
  carrier?: string;   // ''/script=scriptthiscarrier；java=Java dynamicpayloadcarrier
  disguise?: string;  // ''/png/pdf/gif responsebodyfakeinstallchain
  alive: boolean;
  last_check: string;
  updated_at: string;
}

export interface DictEntry {
  id: number;
  kind: string;
  value: string;
  note: string;
  context: string;
  source: string;
  task_id: number | null;
  hit_count: number;
  last_status: number;
  updated_at: string;
}
