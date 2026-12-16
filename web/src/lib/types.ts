// FORANG domain model — types used across the UI.
// Derived from the functional spec (section 7: closekeydatashape).

export type TaskStatus = "created" | "queued" | "running" | "paused" | "done" | "failed" | "timeout";
export type EngineMode = "exploring" | "paused" | "stalled" | "idle";

export interface Task {
  audit_mode?: boolean;
  id: string;
  name?: string; // optionaltaskname;empty/default=notlifename,showwhenbackexittodescription
  category_id?: number;
  category_name?: string;
  pinned?: boolean;
  pinned_at?: string | null;
  description: string;
  goal: string;
  status: TaskStatus;
  created_at: string;
  created_unix?: number; // created_at as unix seconds (run-duration calc)
  completed_at?: string; // RFC3339 finish time (done/failed); "" if unfinished
  completed_unix?: number; // completed_at as unix seconds (0/undef if unfinished)
  last_activity_unix?: number; // unix seconds of the last activity (0/undef if none)
  paused?: boolean;
  queued?: boolean;
  active?: boolean;
  in_flight?: number;
  findings?: { critical: number; high: number; medium: number; low: number }; // alreadyregistervulnerabilitycount(bystrictheavydegreedivide档)
  last_activity?: string;
  stalled?: boolean;
  goals_total?: number;
  goals_met?: number;
  engine_mode?: EngineMode;
  tokens?: TokenTotal; // whole-task token consumption
  llm_profile_id?: number; // LLM profile used; absent = default profile
  llm_profile_ids?: number[]; // ordered task-level failover chain
  active_llm_profile_id?: number; // profile used by the next LLM call
  llm_failover_state?: "default" | "ready" | "chain_exhausted" | string;
  llm_failover_reason?: string;
  source_task_ids?: string[]; // directly related tasks inherited as read-only context
  archive_blocked_by_task_id?: string; // live direct dependent that must be archived first
  company_ids?: number[]; // associated company scopes; current company assets join the task at creation
  coverage_enabled?: boolean; // assetcoveragedegreefeatureopenclose(createwhenset,defaultopen)；false=notcalculate/notshowcoveragedegree
}

export interface TaskCategory {
  id: number;
  name: string;
  task_count: number;
  created_at: string;
  updated_at: string;
}

export interface TaskTemplate {
  id: number;
  name: string;
  description: string;
  goal: string;
  category_id?: number | null; // predictsetcategory；null/default=no
  intercept_rules?: AssetInterceptRuleInput[]; // predictsetoftasklevelintercept/allowrulethen
  created_at: string;
  updated_at: string;
}

export interface DeleteTaskOptions {
  delete_assets: boolean;
  delete_traffic: boolean;
  delete_files: boolean;
  delete_findings: boolean;
  delete_llm_records: boolean;
  delete_dict_entries?: boolean;
  delete_kb_summary?: boolean;
  delete_webshells?: boolean;
}

export interface DeleteTaskResult {
  deleted: string;
  assets_deleted: number;
  assets_detached: number;
  traffic_deleted: number;
  files_deleted: boolean;
  findings_deleted: number;
  llm_records_deleted: number;
  cleanup_warning?: string;
}

export type TaskArchiveState =
  | "archive_queued"
  | "archiving"
  | "archive_failed"
  | "ready"
  | "restore_queued"
  | "restoring"
  | "restore_failed"
  | "delete_queued"
  | "deleting"
  | "delete_failed";

export interface TaskArchiveTokenStats {
  calls?: number;
  input_tokens?: number;
  output_tokens?: number;
  cache_read_tokens?: number;
  cache_write_tokens?: number;
}

export interface TaskArchive {
  id: number;
  task_id: number;
  state: TaskArchiveState;
  phase: string;
  progress: number;
  error?: string;
  warnings?: string[];
  format_version: number;
  sha256?: string;
  original_size: number;
  compressed_size: number;
  task_name: string;
  task_description: string;
  task_goal: string;
  original_status: TaskStatus;
  category_id?: number;
  category_name?: string;
  source_task_ids: number[];
  remaining_timeout_seconds: number;
  data_counts: Record<string, number>;
  aggregate_stats: {
    tokens?: TaskArchiveTokenStats;
    skills?: Record<string, number>;
    tools?: Record<string, number>;
    findings?: Record<string, number>;
  };
  archived_at?: string;
  requested_at: string;
  created_at: string;
  updated_at: string;
}

export interface TaskArchivePage {
  items: TaskArchive[];
  total: number;
  page: number;
  size: number;
}

export interface ArchiveBatchItem {
  id: string;
  archive_id?: number;
  ok: boolean;
  queued: boolean;
  error?: string;
}

// ---- Asset graph (global, shared across tasks) ----
export type AssetType =
  | "company"
  | "domain"
  | "ip"
  | "port"
  | "service"
  | "site"
  | "endpoint"
  | "parameter"
  | "tech"
  | "credential"
  | "data";

export type NodeState = "observed" | "confirmed" | "tombstoned";

export interface AssetNode {
  id: string;
  type: AssetType;
  name: string;
  key: string; // nkey
  value?: string;
  company_id?: string; // returnbelongcompanyasset id；empty=notreturnbelong
  state: NodeState;
  confidence: number; // 0..1
  attrs?: Record<string, unknown>;
  first_seen: string;
  last_seen: string;
}

export type AssetRel =
  | "owns"
  | "resolves"
  | "exposes"
  | "runs"
  | "serves"
  | "has_endpoint"
  | "has_param"
  | "fingerprinted"
  | "authenticates_as"
  | "reachable"
  | "has_subdomain";

export interface Edge {
  src: string;
  dst: string;
  rel: AssetRel | ExploreRel;
}

// Task asset view — server-side enriched, paginated.
export interface TaskAssetRef {
  id: string;
  name?: string;
  key: string;
  attrs?: Record<string, unknown>;
}

export interface TaskAssetItem extends AssetNode {
  techs?: TaskAssetRef[];
  auth?: TaskAssetRef[];
  params?: TaskAssetRef[];
}

export interface TaskAssetView {
  counts: Record<string, number>;
  total: number;
  items: TaskAssetItem[];
}

// ---- New unified asset model (new backend) ----
export type NewAssetType = "root_domain" | "ip" | "subdomain" | "app" | "service" | "endpoint";

export interface Asset {
  id: number;
  type: NewAssetType;
  company_id?: number;
  task_ids: number[];
  domain?: string;
  root_domain?: string;
  ip?: string;
  c_segment?: string;
  port?: number;
  icp?: string;
  bound_domains?: string[];
  open_ports?: { port: number; service?: string }[];
  record_type?: string;
  record_value?: string[] | string;
  bundle_id?: string;
  app_name?: string;
  category?: string;
  app_description?: string;
  app_icp?: string;
  url?: string;
  service_type?: string;
  service_name?: string;
  favicon_mmh3?: string;
  status_code?: number;
  content_length?: number;
  page_title?: string;
  technologies?: string[];
  auth?: Record<string, unknown>[];
  method?: string;
  params?: Record<string, unknown>[];
  extra?: Record<string, unknown>;
  last_seen: string;
  task_source?: string;
  task_source_summary?: string;
  task_source_node_id?: number;
}

export interface IntentAsset {
  intent_id: number | string;
  asset_id: number;
  type: NewAssetType;
  label: string;
  source: string;
  source_summary: string;
  source_node_id?: number;
  source_task_id: number;
  inherited: boolean;
}

export interface TaskAssetMutation {
  requested: number;
  attached: number;
  existing: number;
}

export interface TaskAssetScopeMutation {
  requested: number;
  assets_linked: number;
  assets_existing: number;
  scopes_added: number;
  scopes_existing: number;
}

// ---- Asset coverage graph (per task) ----
// 力guidetowards「assetcoverageimage」ofonecountnode。key onlyone：asset="a:<id>"、company="c:<id>"、
// noassetrowofrootdomain="r:<domain>"。in_scope=false ofisonlyuseatconnectthreadof灰色abovebelowtextnode。
export interface CoverageGraphNode {
  key: string;
  kind: "company" | "root_domain" | "subdomain" | "ip" | "service" | "app" | "endpoint";
  label: string;
  tested: boolean;
  in_scope: boolean;
  asset_id?: number;
  company_id?: number;
  domain?: string;
  root_domain?: string;
  ip?: string;
  url?: string;
  port?: number;
  service_type?: string;
  app_name?: string;
  page_title?: string;
  status_code?: number;
}

export interface CoverageGraphEdge {
  src: string;
  dst: string;
}

export interface CoverageGraphData {
  nodes: CoverageGraphNode[];
  edges: CoverageGraphEdge[];
}

// 某assetinthistaskexplorationimagehererelationshiptoofintent/fact/discovery（coverageimagenode抽屉use）。
export interface CoverageAssetRef {
  id: number;
  kind: string;
  state: string;
  summary: string;
  source_task_id?: string;
  inherited?: boolean;
}
export interface CoverageAssetRefs {
  intents: CoverageAssetRef[];
  facts: CoverageAssetRef[];
  findings: CoverageAssetRef[];
}

// ---- Workspace file manager (workDir) ----
export interface WorkspaceEntry {
  name: string;
  path: string; // workspace-relative, forward slashes
  dir: boolean;
  size: number;
  mtime: number; // unix millis
}
export interface WorkspaceListing {
  path: string;
  entries: WorkspaceEntry[];
}
export interface WorkspaceFile {
  path: string;
  size: number;
  binary: boolean;
  too_large?: boolean;
  content?: string;
}

// tasktestscopeofoneitem（coveragedegreedivide母 + authorizationboundary）。
export interface TaskScopeRow {
  id: number;
  task_id: number;
  kind: "company" | "root_domain" | "subdomain" | "ip" | "cidr" | "icp" | "keyword";
  company_id?: number;
  company_name?: string; // afterend JOIN companies parse，only kind=company havevalue
  domain?: string;
  net?: string;
  value?: string;
  source: "auto" | "agent" | "manual";
  reason?: string;
}

export type CompanyScopeKind = "domain" | "ip" | "cidr" | "icp" | "keyword";

// newenterprisewhensubmitofstructuretransformassetscoperulethen。
export interface CompanyScopeRule {
  kind: CompanyScopeKind;
  value: string;
}

// assetscopewriteenterofresult。errors isthissecondarysubmitherenotmergewayofrow；warnings isandthissecondarysubmitnoclose、
// butsessionletreturnbelongresultnot符mergepredictperiodofsincehavedataissue（such as ip fieldexist了hostnameofasset）。
export interface CompanyScopeMutation {
  added: number;
  skipped: number;
  invalid: number;
  errors?: string[];
  warnings?: string[];
}

// companyassetscoperulethenofoneitem（returnbelongonlyonetruevaluesource）。
export interface ScopeRow {
  id: number;
  company_id: number;
  kind: CompanyScopeKind;
  domain?: string; // kind=domain whenhavevalue
  net?: string; // kind=ip|cidr whenhavevalue
  value?: string; // kind=icp|keyword whencancanbyafterenddirectreturn
  raw: string; // originaluserinput，useatshowandbackfill
  reason?: string;
}

// enterprise：type=company ofassetnode + imagemark + assetcountcount + assetscoperulethen。
export interface Company {
  id: number;
  name: string;
  logo?: string; // 远journeyimagemark URL；emptythenfrontendusenamefirstcharacter母
  asset_count: number;
  scope?: ScopeRow[];
}

// ---- Exploration graph (per task) ----
export type ExploreKind = "task" | "begin" | "goal" | "intent" | "fact" | "finding" | "hint" | "action" | "digest";
export type GoalState = "open" | "met" | "abandoned";
export type IntentState = "open" | "running" | "paused" | "done" | "blocked" | "exhausted" | "stopped";
export type FindingState = "confirmed" | "dismissed";
export type HintState = "active" | "consumed";
export type ExploreRel = "spawns" | "derived_from" | "yields" | "proves" | "covers";

export interface TaskNode {
  id: string;
  type: ExploreKind;
  payload?: string;
  priority: number; // 0..10
  state: string; // GoalState | IntentState | FindingState | HintState
  origin: string;
  ts: string;
  source_task_id?: string;
  inherited?: boolean;
  delete_reason?: string; // intentfalsedelete(state='deleted')whenofdeletereason
}

// broadcastreportboardonepage:bycreatesmoothsequencedividepageofnode + thisonepage涉andof边 + 边otheroneendofnode(refs,by id searchintroduce),
// thissampleeachbroadcastreportallcan说clear「fromwhichcome、produceoutput了what」,andno needtowhole张imagepullbelowcome。
export interface ExplorationNodePage {
  items: TaskNode[];
  total: number;
  page: number;
  size: number;
  edges: Edge[];
  refs: Record<string, TaskNode>;
  // node id → thisnodeanchorsetofasset(broadcastreportboarddisplayopenwhensmoothcarryshow,containthispagenoderather than邻居)。
  assets: Record<string, FindingAsset[]>;
}

export interface ExplorationNodeQuery {
  page?: number;
  size?: number;
  kinds?: ExploreKind[];
  states?: string[];
  q?: string;
  order?: "asc" | "desc";
}

// targetmanagecarduseoftarget(afterendalreadyto payload splitbecome text/vulnclass)。
export interface TaskGoal {
  id: string;
  text: string;
  vulnclass?: string;
  state: string; // GoalState
  origin?: string;
  ts: string;
}

// constraintmanagecarduseofoperationconstraint(allow=allow / deny=prohibit)。
export type ConstraintKind = "allow" | "deny";
export interface TaskConstraint {
  id: string;
  kind: ConstraintKind;
  text: string;
  origin?: string;
  ts?: string;
}

// ---- Findings ----
export type Severity = "critical" | "high" | "medium" | "low";

// vulnerabilityplacesetstatus:pending / processing / alreadyconfirm / processed / alreadyfixed / mistakereport / ignore / repeat / 风险connectreceive。
export type FindingStatus =
  | "pending"
  | "in_progress"
  | "confirmed"
  | "resolved"
  | "fixed"
  | "false_positive"
  | "ignored"
  | "duplicate"
  | "risk_accepted";

// FindingAsset isonecountvulnerabilitybindofasset(alreadyinafterendpredictrender label)。
export interface FindingAsset {
  id: string;
  type: string;
  label: string;
}

export interface Finding {
  traffic_count?: number;
  evidence_version?: number;
  report_evidence_version?: number;
  report_stale?: boolean;
  id: string;
  finding_id?: string; // standalone findings tableofrow id,statusupdateofhandle(taskinsideoldnodecancanlacklose)
  vulnclass: string;
  name?: string; // vulnerabilityname;isemptywhenshowbackexitto vulnclass
  severity: Severity;
  status: FindingStatus;
  summary: string;
  evidence: string;
  packet?: string; // canrepeatappear POC：completeoriginal HTTP requestpackage（canstraight粘 Repeater heavyput）；empty=non HTTP class
  report?: string; // detailedreport(Markdown);onlydetailsinterfacereturn,columntableisempty
  intent_id?: string;
  param_id?: string;
  task_id?: string;
  task_description?: string;
  source_task_id?: string;
  inherited?: boolean;
  assets?: FindingAsset[];
  ts: string;
}

// FindingsPage isdiscoverycolumntableofserviceenddividepageresponse。
export interface FindingsPage {
  items: Finding[];
  total: number;
  page: number;
  page_size: number;
}

export interface FindingGroup {
  task_id: string | number | null;
  task_name?: string; // optionaltaskname;empty/default=notlifename
  task_description: string;
  task_status: string;
  count: number;
  critical: number;
  high: number;
  medium: number;
  low: number;
  last_found_at: string;
}

export interface FindingGroupsPage {
  items: FindingGroup[];
  total: number;
  finding_total: number;
  page: number;
  page_size: number;
}

export interface FindingDeepenResponse {
  task_id: string;
  intent_id: string;
  state: IntentState;
  queued: boolean;
}

// FindingStats isdiscoveryfulltable聚merge(systemcount卡 + vulnerabilitytypebelowpull),serviceendcalculate,notreceivedividepageaffect。
export interface FindingStats {
  total: number;
  pending: number;
  critical: number;
  high: number;
  medium: number;
  low: number;
  vulnclasses: string[];
  tasks: FindingTaskOption[];
}

// FindingTaskOption isdiscoverypage「bytask」filterbelowpullofoneitem:havevulnerabilityoftask(descriptionisemptytableshowtaskalreadydelete,
// frontendbackexitshow id)andthatvulnerabilityitemcount。
export interface FindingTaskOption {
  id: string | number;
  name?: string; // optionaltaskname;empty/default=notlifename
  description: string;
  count: number;
}

// FindingQuery isdiscoverycolumntabledividepage/filter/arrangesequenceparameter。
export interface FindingQuery {
  page: number;
  pageSize: number;
  severity?: "all" | Severity;
  status?: "all" | FindingStatus;
  vulnclass?: string;
  task?: string; // task id;"all"/empty = notbytaskfilter
  query?: string;
  sort?: "severity" | "time";
  // assettreenode key;selectinonecountnode = selectinitofwhole棵subtree。empty = notbyassetfilter。
  assetScope?: string;
}

// ---- Findings by asset (assetviewimage) ----
export type FindingAssetKind = "company" | "root_domain" | "subdomain" | "ip" | "service" | "app" | "endpoint" | "none";

// FindingAssetNode isassettreeofonecountnode。key shapesuch as a:<id>(asset)、c:<id>(enterprise)、
// r:<domain>(libraryherenoassetrowofrootdomain)、__none__(notrelationshipasset)。
export interface FindingAssetNode {
  key: string;
  parent?: string;
  kind: FindingAssetKind;
  label: string;
  asset_id?: number;
  company_id?: number;
  self: number; // directhanginthisassetaboveofdiscoverycount
  total: number; // containsub孙、bydiscoverygoheavy
  critical: number;
  high: number;
  medium: number;
  low: number;
  last_found_at: string;
}

export interface FindingAssetTree {
  nodes: FindingAssetNode[];
  finding_total: number;
  truncated: boolean;
  dropped_kinds?: string[];
}

// FINDING_UNASSIGNED_ASSET andafterend db.FindingUnassignedAsset forshould。
export const FINDING_UNASSIGNED_ASSET = "__none__";

// ---- Activity / sessions ----
export type ActivityKind =
  | "tool_use"
  | "tool_result"
  | "text"
  | "thinking"
  | "result"
  | "user"
  | "intent" // LLM-generated exploration objective leading a worker session (UI-synthesized)
  | "round" // planner round boundary marker (engine-emitted)
  | "usage" // live cumulative token usage (per model turn); not rendered
  | "llm_switch" // automatic/manual task-level LLM switch
  | "llm_failover" // task-level provider switch / chain exhaustion audit event
  | "intercept_request"; // user-approval request from the intercept layer

// ChatAttachment isonesecondaryuploadoffile:path each otherforthissession/taskworkdirectory(i.e. agent of CWD)。
export interface ChatAttachment {
  name: string;
  path: string;
  size: number;
  abs?: string; // absolutelyforpath(scope=staging temporaryexistuploadwhenreturn;buildtaskfronttoitwriteenterdescription)
}

export interface Activity {
  seq: number;
  intent_id?: string;
  worker: string; // session owner: planner | mainagent | work#1 ...
  ts: string;
  kind: ActivityKind;
  tool?: string;
  tool_use_id?: string;
  is_error?: boolean;
  summary: string;
  detail?: string;
  metadata?: {
    llm_transition?: LLMTransition;
  };
  source_task_id?: string;
  inherited?: boolean;
  main_seg?: number; // main-agent conversation segment (present only on worker="mainagent" rows)
  // token usage (present only on kind='result')
  input_tokens?: number;
  output_tokens?: number;
  cache_read_tokens?: number;
  cache_write_tokens?: number;
}

export interface LLMAuditProfile {
  id: number;
  name: string;
  format: string;
  model: string;
}

export interface LLMTransition {
  mode: "automatic" | "manual" | "exhausted";
  reason: string;
  previous?: LLMAuditProfile;
  next?: LLMAuditProfile;
}

export interface TaskLLMResolution {
  profile_id?: number;
  name: string;
  format: string;
  model: string;
  source: "task_chain" | "agent_binding" | "global_profile" | "environment" | "global";
  available: boolean;
  reason?: string;
}

export interface TaskLLMResolutions {
  mainagent: TaskLLMResolution;
  planner: TaskLLMResolution;
  worker: TaskLLMResolution;
}

// ---- Agent triggers (P3 tunedegree，onlycustom agent) ----
export interface AgentTrigger {
  id: number;
  agent_key: string;
  enabled: boolean;
  interval_sec: number; // scheduled:each N second(0=notscheduled)
  on_finding: boolean; // arbitrarytaskdiscovery finding whentrigger
  on_goal_met: boolean; // arbitrarytaskreachbecometargetwhentrigger
  on_task_timeout: boolean; // arbitrarytasktimeoutwhentrigger
  on_tool_call: boolean; // selectintoolbycall(executioncomplete)whentrigger
  on_task_create: boolean; // arbitrarytaskbycreatewhentrigger
  interval_message: string; // eachtriggeritemitemofstandaloneusermessage
  finding_message: string;
  goal_message: string;
  task_timeout_message: string;
  tool_call_message: string;
  task_create_message: string;
  tool_names: string[]; // on_tool_call selectinoftool key(至少onecount)
  last_fire?: string;
}

// ---- Conversations (chat page) ----
export interface ActiveFindingRetest {
  id: number;
  finding_id: string;
  conversation_id: number;
  status: "pending" | "running";
}

export interface FindingRetest {
  id: number;
  finding_id: number;
  conversation_id: number | null;
  status: "pending" | "running" | "completed" | "failed" | "stopped";
  verdict: "" | "reproduced" | "fixed" | "inconclusive";
  notes: string;
  summary: string;
  evidence: string;
  error: string;
  created_at: string;
  started_at: string | null;
  finished_at: string | null;
}

export interface Conversation {
  id: number;
  running?: boolean; // live server state, returned with the conversation list
  agent_key: string;
  title: string;
  llm_profile_id?: number;
  pinned?: boolean;
  pinned_at?: string | null;
  created_at: string;
  updated_at: string;
}

// ---- Backend logs (/logs page) ----
export interface LogLine {
  seq: number;
  db_id?: number; // server_logs.id; present for DB-persisted lines
  ts: string;
  level: "info" | "warn" | "error";
  tag: string;
  text: string;
}

export type SessionRole = "mainagent" | "planner" | "worker" | "system";
export type SessionStatus = "running" | "paused" | "done" | "blocked" | "exhausted" | "pending" | "stopped" | "deleted";

// Daily token aggregate bucket (GET /api/tokens/daily).
export interface DailyTokenBucket {
  date: string; // "YYYY-MM-DD"
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// Per-worker token usage (GET /api/exploration/tokens).
export interface TokenUsage {
  worker: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

export interface SessionTokenUsage {
  session: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

export interface BatchControlItem {
  id: string;
  ok: boolean;
  status?: string;
  queued?: boolean;
  error?: string;
}

// batchvolumechangecategoryofone by onetaskresult。failedonlycancanistaskalreadybydelete，categorythisbodyofwriteenterisoriginalsubof。
export interface BatchCategoryItem {
  id: string;
  ok: boolean;
  error?: string;
}

// Whole-task (all agents) token aggregate.
export interface TokenTotal {
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// Global per-profile token spend from the llm_usage ledger (GET /api/tokens/usage).
export interface ProfileUsage {
  profile_name: string;
  calls: number;
  tasks: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// One (profile, UTC day) token bucket for the dashboard's daily chart (new source).
export interface ProfileDayUsage {
  profile_name: string;
  date: string; // YYYY-MM-DD
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
}

// Response of GET /api/tokens/usage — the dashboard's "new" (llm_usage) token view.
export interface UsageStats {
  by_profile: ProfileUsage[];
  daily: ProfileDayUsage[];
}

// Per-model token usage for one task (GET /api/llm/records/by-model), from the
// always-on llm_usage metering ledger. calls = number of LLM calls on this model.
export interface ModelTokenStat {
  model: string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

export interface Session {
  id: string;
  role: SessionRole;
  title: string;
  status: SessionStatus;
  live: boolean;
  last_activity: string;
  intent_id?: string;
  source_task_id?: string;
  inherited?: boolean;
  seg?: number; // main-agent session: which conversation segment (0 = original)
}

// ---- Security ----
export interface AuditEntry {
  ts: string;
  tool: string;
  action: "allow" | "block";
  reason?: string;
  command?: string;
}

export interface Audit {
  entries?: AuditEntry[];
  attributions?: Record<string, number>;
}

// ---- Traffic ----
export interface TrafficExchange {
  id: string;
  ts: string;
  host: string;
  method: string;
  url: string;
  status: number;
  content_type: string;
  resp_len: number;
}

export interface TrafficResp {
  enabled: boolean;
  proxy?: string;
  count?: number; // global total (unfiltered)
  total?: number; // rows matching the current filter (for pagination)
  page?: number;
  size?: number;
  exchanges?: TrafficExchange[];
}

// Full raw request/response of one exchange (lazy-loaded on row select).
export interface TrafficDetail {
  req: string;
  resp: string;
}

// One distinct recorded host with its exchange count (target picker).
export interface TrafficHost {
  host: string;
  count: number;
}

// ---- App settings (runtime toggles) ----
export interface Settings {
  traffic_capture: boolean;
  agent_traffic_binding: boolean; // Agent automaticbindtrafficevidence，defaultclose；notaffectmanualbind
  llm_record: boolean; // LLM recordmakeopenclose（defaultclose）；closewhennotrecordany LLM call
  // Web search. brave_key_set / tavily_key_set reflect whether a key is stored
  // (the values are never returned). On PUT, send the corresponding field to set/clear.
  web_search_enabled: boolean;
  web_search_backend: string; // "ddgs" | "brave-free" | "tavily" | "deepseek"
  brave_key_set: boolean;
  tavily_key_set: boolean;
  // write-only: only sent on PUT to store/clear the key.
  brave_search_api_key?: string;
  tavily_search_api_key?: string;
  // standaloneoutputportproxy(http/https/socks5)，useataccesssearchendpoint；andrecordtrafficof MITM proxynoclose。empty=straightconnect。
  web_search_proxy?: string;
  // fullscopeoutputportproxy(http/https/socks5，cancarry user:pass)，alltargettrafficgoit。openstarttraffic捕获whendois
  // MITM above游；close捕获whendirectinjection agent of bash/WebFetch。empty=straightconnect。
  global_proxy?: string;
  python_interpreter?: string; // customscriptthistoolof python explaindevicepath(empty=runwheninspecttest)
  workers?: number; // andsendwork agent count(default3)；forofafterstartoftasktake effect
  // taskandsendlimit:samewhen「running」oftaskcountlimit。close=notlimit;openstartaftercreatetaskexceedlimitthenarrangequeue,haveemptybitautomaticstart。
  task_concurrency_enabled?: boolean; // default false
  task_concurrency_limit?: number; // openstartafterdefault 5
  // LLM roundinquire(failuretransfer)。defaultclose；openstartafter「notpointsetmodel」of agent incurrentconfigurationnotcanuse
  // （remainingforeheadnotsufficient/key invalid/limitflow/serviceexception）whenautomaticcuttobelowonecountconfiguration。
  llm_pool_enabled?: boolean; // default false
  // bind了pointsetconfigurationof agent/taskfailedwheniselsealsobackfalltoroundinquirechain。default false = bindi.e.aloneoccupy。
  llm_pool_bind_fallback?: boolean;
  // operationconstraintinjectionscope(defaultallopen):totaskof allow/deny constraintspellenterforshould agent ofsystemprompt。
  constraints_inject_planner?: boolean;
  constraints_inject_worker?: boolean;
  // experimentfeature:noa modeldriverabovebelowtextcompress(defaultclose)。openstartafterplatformconnectenteroffourclass agent(planner/
  // worker/main agent/forword)by noa connect管abovebelowtextcompress,getgenerationbuilt-in compaction;each run readonesecondary,for
  // ofafterstartof run take effect。
  noa_compaction?: boolean;
  // ---- vulnerability IM push（channelthisbodyisstandalone资source，see /api/notify/*，thishereonlyhavethreeitemfullscopeconfiguration）----
  notify_enabled?: boolean; // pushtotalopenclose，defaultopen；useat维护periodonekey止血
  notify_public_base_url?: string; // vulnerabilitydetailsbackchainofexternalaccessaddress；empty=messagenotcarrybackchain
  notify_digest_interval_min?: number; // summarymodecycle（minute），default 30
  report_cover_org?: string;
  report_cover_classification?: string;
  report_cover_prefix?: string;
}

// ---- vulnerability IM push ----

// NotificationFilter ischannelofpassedfilteritemitem，fieldalloptional，defaulti.e.notpassedfilter。
// afterendforallfieldallnotaddcheck：configuration畸shapewhenby「hit」process（宁canmultiplepushnotcan漏push）。
export interface NotificationFilter {
  min_severity?: string; // "" | low | medium | high | critical
  task_ids?: number[]; // empty=notlimit；nonemptythenrequireandvulnerabilityplacebelongtaskhaveexchangecollect
  asset_ids?: number[]; // empty=notlimit；nonemptythenrequireandvulnerabilityanchorsetassethaveexchangecollect
  vulnclass_include?: string[]; // empty=fullreceive；nonemptythenrequirevulnerabilitytypehit任oneclosekeyword（sizewritenotsensitivesubstring）
  vulnclass_exclude?: string[]; // hit任oneclosekeywordi.e.exclude（excludeexcellentfirstatpackagecontain）
  on_status_change?: boolean; // iselsealsoreceivevulnerabilityplacesetstatuschangeevent
}

// NotificationChannel isonecountchannelrealexample。config offieldrandom kind and异，
// andcredentialfieldinreadwhenbyreplaceswitchbecome "__masked__" openheadofcovercodevalue——as isbackpassi.e.tableshow「notchange」。
export interface NotificationChannel {
  id: number;
  name: string;
  kind: string;
  enabled: boolean;
  mode: "realtime" | "digest";
  config: Record<string, unknown>;
  filter: NotificationFilter;
  rate_per_min: number;
  created_at: string;
  updated_at: string;
  // secret_keys byafterendbychanneltypetooutput，frontendaccording tothisrenderpasswordframeand「keepemptyi.e.notchange」prompt，
  // nothardencodinganychannelknowledge。
  secret_keys: string[];
  health_ok?: boolean | null;
  health_at?: string;
  health_err?: string;
}

// NotificationKind is /api/notify/meta returnofchanneltype元data。
export interface NotificationKind {
  kind: string;
  default_rate_per_min: number;
  secret_keys: string[];
}

export interface NotificationMeta {
  kinds: NotificationKind[];
  enabled: boolean;
  public_base_url: string;
  digest_interval_min: string;
  defaults: { digest_interval_min: number };
  stats: {
    channels: number;
    channels_on: number;
    pending: number;
    failed: number;
    sent_today: number;
    backlog_age_ms: number;
  };
}

// NotificationDelivery isoneitemdeliveryrecord，useatdeliveryhistoryandfailedheavysend。
export interface NotificationDelivery {
  id: number;
  finding_id: string;
  event_kind: string; // finding_created | finding_status_changed
  channel_id: number;
  channel_name: string;
  channel_kind: string;
  state: "pending" | "sending" | "sent" | "failed" | "skipped";
  attempts: number;
  last_error: string;
  batch_id?: number;
  created_at: string;
  sent_at?: string;
  next_attempt_at: string;
  title: string;
  severity: string;
}

// ---- LLM config ----
export interface LLMProfile {
  id: string;
  name: string;
  format: "openai" | "anthropic" | "openai-responses";
  base_url?: string;
  proxy?: string;
  model: string;
  api_key_hint?: string;
  rate_per_second: number;
  rate_per_minute: number;
  context_window_k?: number;
  // thinkopenclose(thinking.type): ""=notsend(default) | "disabled"=close | "enabled"=openstart
  thinking_type?: string;
  // thinkstrongdegree: ""=notsend(default) | "low"/"medium"/"high"/"xhigh"/"max"
  reasoning_effort?: string;
  is_default: boolean;
  // roundinquiresmoothbit：越big越firstbyselectin。activateconfiguration恒ischainfirst，andthisvaluenoclose。
  priority?: number;
  // true = notdoisfailuretransfertarget（stillcanby agent/taskexplicitbinduseuse）。
  pool_exclude?: boolean;
  // true（default）= streaming(SSE) | false = true·nonstreaming(stream:false，onesecondaryabilityreturn)。
  streaming?: boolean;
  // singlesecondaryreplyofoutputlimit(token)。0 = notsendthisfield，byserviceenddefaultvaluedecideset。
  // 注meaningand context_window_k areadivide：afteroneismodeltotalallowvolume，onlyinthisgrounduseatcompress阈value。
  max_tokens?: number;
  // limitusewhichcountrequestfieldname，only format="openai" havemeaningmeaning：
  // ""=max_tokens(default) | "max_completion_tokens"(OpenAI inferencemodelonlyrecognizeit)
  max_tokens_field?: string;
  // customsessionheadname：nonemptywheneachsecondaryrequestcarrythis HTTP head，headvalue=currentsession/intentof session id。
  // ""=notsend。useatby session-id headdopromptbufferexist/粘abilityroutebyofnetclose。
  session_header_key?: string;
  // thisconfigurationforretryofcoverage（buildconnect/emptyresponse/same provider safefullwindow）。keepempty/full 0 = followrandomfullscopestrategy。
  retry?: LLMRetryOverride;
}

// ---- LLM retrystrategy ----
// onelayerretryoftwocount旋钮。twooneallis「0 = notconfiguration」：
//   attempts    0=usedefaultsecondarycount | -1=closethislayerretry | >0=retrysecondarycount
//   interval_ms 0=usedefaultofpointcountexitavoid | >0=changeusethiscountsolidset毫secondinterval
export interface LLMRetryRule {
  attempts: number;
  interval_ms: number;
}

// singlecount LLM configurationcancoverageofthreelayer（allis「follow着endpointgo」ofretry）。
export interface LLMRetryOverride {
  connect: LLMRetryRule; // buildconnectretry：connectionreset/timeout/429/5xx，flowstartfront
  empty: LLMRetryRule; // emptyresponseretry：completebutnoanycontent（only openai format）
  stream: LLMRetryRule; // same provider safefullwindowretry：notdeliveroutputfrontofbreakflowheavyput
}

// fullscopestrategy = abovefacethreelayerofdefaultvalue + twolayeronlyhavefullscopeof：
//   breaker roundinquire熔break（attempts=continuoushow manysecondary瞬whenfailed熔break，interval_ms=solidset冷yetwhenlong）
//   intent  intentheavyrun（worker by model_error receive场afterwholeitemintentheavyrun）
export interface LLMRetryPolicy extends LLMRetryOverride {
  breaker: LLMRetryRule;
  intent: LLMRetryRule;
}

// ---- LLM roundinquire（failuretransfer）----
// onecountconfigurationinroundinquirechaininofbitsetand健康status。state:
//   ok       correctusually
//   degraded havecontinuousfailedbutnotreach熔break阈value
//   tripped  already熔break，冷yetperiodinsidebyskippassed（cooldown_secs isremainingsecondcount）
export interface LLMPoolMember {
  profile_id: string;
  name: string;
  model: string;
  format: string;
  priority: number;
  active: boolean; // iselseiscurrentactivateconfiguration（恒ischainfirst）
  excluded: boolean; // pool_exclude：notjoinandroundinquire
  state: "ok" | "degraded" | "tripped";
  fails: number;
  trips: number;
  cooldown_secs: number;
  last_error?: string;
  last_at?: string;
}

export interface LLMPoolStatus {
  enabled: boolean;
  bind_fallback: boolean;
  chain: LLMPoolMember[];
}

// ---- Agents ----
export interface Agent {
  id: string;
  key: string; // built-inis goals/planner/mainagent/worker；customisuserselfset key
  name: string;
  description?: string;
  role: string;
  builtin: boolean;
  enabled: boolean;
  llm_profile_id?: number | null; // bindof LLM configuration；null/absent = followrandomtask/session/fullscope
  max_turns?: number; // 0 = nolimit
  run_seconds?: number; // worker singlesecondaryrun墙钟limit(second)；0 = nolimit
  web_search?: boolean; // iselseenablenetworksearch(receivesystemfullscopeopenclosedoorcontrol)
  interactive_shell?: boolean; // iselseenableinteractivetype shell(persistent PTY sessiontool族)
  // P3 triggerafterprocessstrategy(onlycustom agent havemeaningmeaning)
  trigger_run_mode?: "serial" | "parallel"; // stringrowarrangequeue / eachsecondarytriggerrespectiveandsendonecountsession
  trigger_merge_mode?: "by_task" | "all" | "none"; // only serial：sametaskmergeand / allmergeand / notmergeand
  trigger_max_parallel?: number; // only parallel：each agent andsendlimit；0=notlimit
  // bindcountvolume(onlycolumntableinterfacereturn)：cansee MCP / cansee Skill / bindtool
  mcp_count?: number;
  skill_count?: number;
  tool_count?: number;
}

export interface PromptVar {
  name: string;
  description: string;
  example: string;
  source: "exploration" | "runtime" | "distilled";
}

export interface PromptVersion {
  version: number;
  ts: string;
  note: string;
  template_text: string;
}

export interface AgentDetail {
  agent: Agent;
  prompt: string;
  variables: PromptVar[];
  versions: PromptVersion[];
  visibility: { mcp: number[]; skill: string[] };
  // canbindof LLM configuration候select(supply「defaultmodel」belowpull)；currentbindsee agent.llm_profile_id
  llm_profiles?: { id: number; name: string; model: string; is_default: boolean }[];
  wrapup_prompt?: string; // alreadysaveofwrap uppromptword(empty=usebuilt-indefault)
  wrapup_default?: string; // built-indefaultwrap uppromptword(occupybit/restoredefault)
  wrapup_max_turns?: number; // alreadysaveofwrap uproundcount(0=usebuilt-indefault)
  wrapup_max_turns_default?: number; // built-indefaultwrap uproundcount(supply "0=defaultN" prompt)
  // taskleveltimeoutwrap upword(only worker/planner，task_timeout_wrapup_supported=true whenjustshowthisdividearea)
  task_timeout_wrapup_supported?: boolean;
  task_timeout_wrapup_prompt?: string;
  task_timeout_wrapup_default?: string;
  task_timeout_wrapup_max_turns?: number;
  task_timeout_wrapup_max_turns_default?: number;
}

// ---- MCP ----
export interface MCPServer {
  id: number;
  name: string;
  transport: "stdio" | "http" | "sse";
  command?: string;
  args: string[];
  env: Record<string, string>;
  url?: string;
  enabled: boolean;
  insecure?: boolean; // http: skip TLS cert verification (self-signed servers)
  tools?: string[]; // mcp_tools_cache (names only, for the count)
}

export interface MCPTool {
  name: string;
  description: string;
}

// ---- Skills ----
// Fields align with the agentskills.io open specification.
// description covers both "what the skill does" and "when to use it".
export interface SkillItem {
  name: string; // unique key = directory name
  description?: string; // required per spec; covers what + when to use
  license?: string; // optional: SPDX identifier or free text
  compatibility?: string; // optional: environment requirements
  mcps?: string[]; // MCP server names this skill unlocks on load
  files: string[]; // files in the skill directory
  // callsystemcount（skill_usage 账this）。fromnotbycallpassedof skill：calls=0、last_used default。
  calls: number;
  tasks: number; // loadpasseditoftaskcount（chat sessionnotcountenter）
  usage_agents: string[]; // loadpasseditof agent key
  last_used?: string;
}

// SkillCall isonesecondary Skill() call（singlecount skill ofmostnearcallcolumntable）。
export interface SkillCall {
  ts: string;
  agent_key: string;
  task_id: number; // 0 = nontaskscenario（forwordsession）
  session_id: string;
  args_len: number;
}

// MissingSkill isbypointnamebutnot existinof skill —— "想usebutno"oflackport。
export interface MissingSkill {
  skill: string;
  calls: number;
  agents: string[];
  last_used?: string;
}

// ---- Tools (built-intooldirectory) ----
// key + handler live in Go; only these fields are page-editable. system tools lock
// the key and the parameter *structure* (name/type/required) — the per-param
// description/default and the agent binding are what move.
export interface Tool {
  key: string;
  system: boolean;
  description: string;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  schema: Record<string, any>; // full JSON-Schema (object with properties)
  agents: string[]; // bound agent keys
  enabled: boolean;
  kind?: "builtin" | "shell" | "command" | "script" | "http"; // customtooltype
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  exec?: Record<string, any>; // customtoolexecutionruleframe(kind!=builtin)
  deferred?: boolean; // schema delay(SearchExtraTools/ExecuteExtraTool)
  calls?: number; // persistent runtime invocation count (older APIs may omit it)
}

// ---- Stats ----
export interface Stats {
  assets: number;
  engine_mode: EngineMode;
  llm_configured: boolean;
  roe_enabled: boolean;
  findings_confirmed: number;
  active_task?: Partial<Task>;
}

// ---- Intercept Rules ----
export type InterceptAction = "allow" | "deny" | "ask";
export type InterceptMatchTarget = "tool_name" | "tool_input";
export type InterceptMatchType = "string" | "regex";

export interface InterceptRule {
  id: number;
  name: string;
  enabled: boolean;
  priority: number;
  match_target: InterceptMatchTarget;
  match_type: InterceptMatchType;
  pattern: string;
  action: InterceptAction;
  message: string;
  timeout_enabled: boolean;
  timeout_seconds: number;
  timeout_action: "deny" | "allow";
  created_at: string;
  updated_at: string;
}

// ---- Asset Intercept Rules（assetintercept：fullscope黑namesingle） ----
export type AssetInterceptKind =
  | "exact_domain"
  | "exact_ip"
  | "exact_url"
  | "fuzzy_domain"
  | "fuzzy_ip"
  | "fuzzy_url"
  | "cidr";

// action onlyuseattasklevelrulethen：block=intercept(prohibittest) allow=allow(whitenamesingle)。
export type AssetInterceptAction = "block" | "allow";

// tasklevelassetintercept/allowrulethenofrecordenteritem（createtask、taskdetailsedituseuse）。
export interface AssetInterceptRuleInput {
  action: AssetInterceptAction;
  kind: AssetInterceptKind;
  pattern: string;
  note: string;
  enabled: boolean;
}

export interface AssetInterceptRule {
  id: number;
  enabled: boolean;
  action?: AssetInterceptAction; // fullscoperulethennotcarrythisfield（恒isintercept）；tasklevelrulethenareadivide block/allow
  kind: AssetInterceptKind;
  pattern: string;
  note: string;
  builtin: boolean;
  created_at: string;
  updated_at: string;
}

export interface InterceptPending {
  decision_source?: "rule" | "model" | "unknown" | "";
  id: number;
  rule_id?: number;
  conversation_id?: number;
  task_id?: string;
  agent_name: string;
  tool_name: string;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  tool_input: Record<string, any>;
  status: "pending" | "allowed" | "denied" | "timeout";
  reason: string; // rulethen message ormodeldeterminemanageby(modeldeterminecarry [model] frontsuffix)
  decided_at?: string;
  created_at: string;
}

// JudgeConfig: modelfallbackapproval(only whennoanyinterceptrulethenhitwhenbymodeljudgment)offullscopeconfiguration。
export interface JudgeConfig {
  enabled: boolean;
  profile_id: number; // 0 = followrandomactivate/defaultconfiguration
  prompt: string; // determinepromptword;GET notsettingswhenafterendbackfillbuilt-intemplatefulltext
  timeout_seconds: number; // modelcalltimeout
  fail_action: "allow" | "ask" | "deny"; // modelerror/timeout/notcanparsewhenofbackexit
  ask_timeout_seconds: number; // modeljudge ask convertmanualafterofapprovaletcwaittimeout
  ask_timeout_action: "allow" | "deny"; // approvaltimeoutafterofdefaultmovedo
}

// JudgeUsage: modelfallbackapproval(judge passway)of累count token usevolume + near N dayeach日sequencecolumn。
export interface JudgeDayUsage {
  date: string; // YYYY-MM-DD (UTC)
  calls: number;
  input_tokens: number;
  output_tokens: number;
}
export interface JudgeUsage {
  calls: number;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
  daily: JudgeDayUsage[];
}

export interface InterceptApprovalFilter {
  status?: InterceptPending["status"];
  decision_source?: "rule" | "model" | "unknown";
}

// InterceptApprovalRow enriches InterceptPending with conversation/task and rule context.
export interface InterceptApprovalRow extends InterceptPending {
  conv_title: string; // "" if no linked conversation
  conv_agent_key: string; // "" if no linked conversation
  rule_name: string; // "" if rule was deleted
}

// ── assetsync (ScopeSentry datasource) ──────────────────────────────────────────────
export interface SSProject {
  id: string; // MongoDB ObjectID — used as filter.project
  name: string;
  logo?: string;
  AssetCount?: number;
  tag?: string;
}

export interface SSTask {
  id: string;
  name: string; // used as filter.task
  status?: number;
  progress?: number;
  creatTime?: string;
  endTime?: string;
}

// ConvTokenSummary — one conversation's token total (+ profile/date) for merging
// chat usage into the dashboard token stats. GET /api/tokens/conversations.
export interface ConvTokenSummary {
  llm_profile_id: number | null;
  created_at: string;
  input_tokens: number;
  output_tokens: number;
  cache_read_tokens: number;
  cache_write_tokens: number;
}

// ---- Command recording (Bash execution history) ----
export interface CommandRecord {
  id: number;
  exploration_id: number;
  worker: string;
  tool: string;
  command: string; // raw tool input (JSON)
  output: string;
  is_error: boolean;
  created_at: string;
}

// singlecounttoolofcallsystemcount（/commands/stats）；errors isthatinfailedofsecondarycount。
export interface ToolStat {
  tool: string;
  total: number;
  errors: number;
}

// ---- LLM recording ----
export interface LLMRecordItem {
  id: number;
  ts: string;
  model: string;
  profile_name: string;
  session_id: string;
  task_id: string;
  worker: string;
  latency_ms: number;
  input_tokens: number;
  output_tokens: number;
  cache_read: number;
  cache_write: number;
  status: string;
  error?: string;
}

export interface LLMRecordDetail extends LLMRecordItem {
  request_body: string;
  response_body: string;
  // provider practicalreceivesendof HTTP originaltext：requestis buildBody() sendoutputofcomplete body（containtool
  // schema），responseisoriginal SSE 帧。abovefaceof request_body/response_body isreturnonetransformviewimage，
  // discard了tool schema and tool_use chunk。oldrecordisempty。
  raw_request?: string;
  raw_response?: string;
}

// One distinct task with its LLM-record count (task picker on the records page).
export interface LLMTask {
  task_id: string;
  count: number;
}

// The exact JSON sent to the review model, retained for all model verdicts.
export interface InterceptReviewInput {
  version: number;
  background?: {
    // worker_summary is retained only for immutable v2/v3 snapshots.
    source: "user_message" | "worker_summary";
    text: string;
    truncated?: boolean;
  };
  // Version 1 snapshots are immutable and remain readable in historical audits.
  task?: {
    task_id: number;
    description: string;
    goal: string;
    constraints: { id: number; kind: string; text: string; origin: string; created_at: number }[];
    truncated?: boolean;
  };
  working_directory?: string;
  worker_intent?: string;
  turn_input?: string;
  background_truncated?: boolean;
  // Legacy v1/v2 snapshots only; v3 never sends execution history.
  history?: {
    tool_use_id: string;
    tool: string;
    arguments_preview: string;
    result: string;
    status: "succeeded" | "failed";
    truncated?: boolean;
  }[];
  history_truncated?: boolean;
  correlation?: "exact" | "ambiguous" | "unavailable";
  tool_name: string;
  arguments: Record<string, unknown>;
}

// Immutable review snapshot plus separately recorded execution outcome.
export interface InterceptAudit {
  model_input?: InterceptReviewInput;
  model_input_digest?: string;
  run_id?: string;
  tool_use_id?: string;
  correlation: "exact" | "ambiguous" | "unavailable";
  input_digest: string;
  user_message: string;
  user_truncated?: boolean;
  context:
    | { kind: string; tool?: string; tool_use_id?: string; text: string; is_error?: boolean; truncated?: boolean }[]
    | null;
  context_truncated?: boolean;
  captured_at: string;
  model_fallback?: boolean;
  initial_action: "allow" | "ask" | "deny";
  initial_reason: string;
  effective_action?: "allow" | "deny";
  decision_reason?: string;
  rule_name?: string;
  config_digest?: string;
  profile_id?: number;
  execution_status: "not_started" | "not_executed" | "awaiting_result" | "succeeded" | "failed" | "unknown";
  output?: string;
  output_truncated?: boolean;
  execution_ended_at?: string;
}
export interface InterceptDetail extends InterceptApprovalRow {
  audit: InterceptAudit | null;
}

export type TrafficEvidenceRole = "baseline" | "proof" | "verification" | "supporting";
export interface TrafficEvidenceRef {
  traffic_id: string;
  role?: TrafficEvidenceRole;
  note?: string;
}
export interface TrafficEvidenceSnapshot {
  id: string;
  source_traffic_id: string;
  captured_at: number;
  url: string;
  method: string;
  status: number;
  content_type: string;
  req_head?: string;
  resp_head?: string;
  req_hash: string;
  resp_hash: string;
  req_len: number;
  resp_len: number;
}
export interface FindingTrafficBinding {
  id: string;
  finding_id: string;
  snapshot_id: string;
  role: TrafficEvidenceRole;
  note: string;
  position: number;
  created_at: string;
  snapshot: TrafficEvidenceSnapshot;
}
export interface FindingTraffic {
  finding_id: string;
  version: number;
  report_version: number;
  bindings: FindingTrafficBinding[];
}
export interface EvidenceBodyPreview {
  content: string;
  offset: number;
  total: number;
  next_offset: number;
  truncated: boolean;
  binary: boolean;
}
export interface FindingTrafficDetail {
  binding: FindingTrafficBinding;
  request: EvidenceBodyPreview;
  response: EvidenceBodyPreview;
}

/** GET /api/update/check —— currentversionand GitHub mostnewcorrecttypeversionofcompareresult。 */
export interface UpdateCheck {
  /** currentrunofversion；opensendconstructbuildis "dev" or git describe ofcarryaftersuffixform。 */
  current: string;
  /** runshapestate。docker belowswitchinstallonlydouseatallowdevicecanwritelayer，heavybuildallowdevicesessionexitbackimageversion。 */
  mode: "docker" | "binary";
  os: string;
  arch: string;
  repo: string;
  /** iselseexistincanrollbackofaboveoneversion（artex.old）。 */
  has_backup: boolean;
  /** thissecondarystartwhenselfupdateself举ofconclusion（switchinstallfailed / alreadyrollbacketc），no事happenwhenisempty。 */
  boot_notice?: string;
  rolled_back?: boolean;
  /** checkinquire GitHub failedwhentooutputreason，thiswhenbelowfaceoffieldallwill nothave。 */
  error?: string;
  latest?: string;
  notes?: string;
  html_url?: string;
  published_at?: string;
  /** currentplatformforshouldofsendclothpackagename，byandthis Release iselsetrueofcarry了it。 */
  asset?: string;
  asset_available?: boolean;
  size?: number;
  has_update?: boolean;
  /** doublewayversionnumberiselsecancompare；opensendconstructbuildis false，thiswhenprohibituseonekeyupdate。 */
  comparable?: boolean;
  /** comparable is false whenofinstruction。 */
  reason?: string;
}

/** /api/update/stream pushofoneitemupdateenterdegree。 */
export interface UpdateProgress {
  phase: "idle" | "downloading" | "verifying" | "extracting" | "staged" | "failed";
  /** onlydownloadranksegmenthavemeaningmeaning（0-100）；thatremainingranksegmentis -1。 */
  percent: number;
  message: string;
  version?: string;
  error?: string;
}

// Original execution selected from an approval, never submitted to the reviewer.
export interface InterceptExecution {
  conversation_id: number | null;
  task_id: string | null;
  session: string;
  seq: number;
  items: Activity[];
}

// ---- vulnerabilityin枢 / assetsurveying / passknow / number池 / 订阅（sentinelportbatch） ----
export interface VulnRow {
  id: number; label: string; title: string; severity: string; status: string;
  cvss: number; cvss_vector: string; target: string; category: string; platform: string;
  app_package?: string; app_version?: string; source: string; created_at: string; updated_at: string;
  review?: { state: string; dubious: boolean; reason: string; cvss: number; vector: string };
}
export interface VulnEvidence { kind: string; command?: string; output?: string; path?: string; note?: string }
export interface VulnNote { at: string; author: string; text: string; status_from?: string; status_to?: string }
export interface VulnDetail extends VulnRow {
  description: string; packet: string; repro?: string; remediation?: string;
  refs?: string[]; evidence?: VulnEvidence[]; notes?: VulnNote[];
}
export interface SurveyPlatform {
  enabled: boolean; has_key: boolean; key_tail: string; base_url: string;
  status_ok: boolean; status_at: number; status_error: string; status_quota: string;
  usable: boolean; syntax: string; label: string;
}
export interface SurveyLogRow {
  platform: string; query: string; page: number; total: number; count: number;
  ok: boolean; latency_ms: number; quota: string; error: string; created_at: string;
}
export interface NotifyConfig {
  dingtalk: { enabled: boolean; webhook: string; secret: string };
  feishu: { enabled: boolean; webhook: string; secret: string };
}
export interface TavilyKeyRow {
  id: string; label: string; enabled: boolean; has_key: boolean; key_tail: string;
  usage?: { remaining: number; limit: number; dead: boolean; at: string };
}
export interface PocSourceRow {
  id: string; name: string; url: string; auth_header: string; interval_hours: number; last_sync: string;
}
export interface PocSyncRow { at: string; ok: boolean; message: string; added: number; updated: number }
export interface ApiModelRow {
  id: number; task_id: number; title: string; target: string; status: string;
  doc: Record<string, unknown>; entities: unknown[]; created_at: string; updated_at: string;
}

export interface NetExit {
  name: string;
  type: "direct" | "socks5" | "http" | "https";
  addr: string;
  note: string;
  probe_host?: string;
  probe_port?: number;
}
export interface NetRoute {
  cidr: string;
  exit_name: string;
}
export interface NetExitConfig {
  exits: NetExit[];
  routes: NetRoute[];
  default_exit: string;
}

export interface FindingDuplicateMember {
  id: number;
  task_id?: number | null;
  vulnclass?: string;
  name?: string;
  severity?: string;
  summary?: string;
  status?: string;
  created_at?: string;
}
export interface FindingDuplicateGroup {
  key: string;
  count: number;
  members: FindingDuplicateMember[];
  member_ids: number[];
  suggested_primary: number;
}

export interface BatchCampaignSummary {
  id: number;
  name: string;
  task_ids: number[];
  total: number;
  done: number;
  findings: number;
  created_at: string;
}

export interface CodeUpload {
  id: string;
  filename: string;
  file_count: number;
  total_bytes: number;
  entries?: string[];
  created_at: string;
  task_id?: number | null;
  task_status?: string;
}
