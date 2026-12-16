import type { NewAssetType } from "@/lib/types";

const ASSET_TYPE_LABELS: Record<NewAssetType, string> = {
  app: "shoulduse",
  endpoint: "interface",
  ip: "IP",
  root_domain: "rootdomain",
  service: "service",
  subdomain: "subdomain",
};

const TASK_ASSET_SOURCE_LABELS: Record<string, string> = {
  agent: "Agent discovery",
  anchor: "黑boardanchorpoint",
  api: "asset API",
  company: "enterpriserelationship",
  legacy: "historyrelationship",
  manual: "manualaddenter",
  system: "systemrelationship",
  task: "taskinitialtransform",
};

export function taskAssetTypeLabel(type: NewAssetType): string {
  return ASSET_TYPE_LABELS[type];
}

export function taskAssetSourceLabel(source: string): string {
  return TASK_ASSET_SOURCE_LABELS[source] ?? source;
}
