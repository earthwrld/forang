import { Activity,
  Ban,
  BellRing,
  Bot,
  Brain,
  BookOpen,
  Bug,
  ClipboardList,
  FileCode2,
  FolderOpen,
  FolderSync,
  LayoutDashboard,
  type LucideIcon,
  MessageSquare,
  Network,
  Plug,
  Radio,
  ScrollText,
  FlaskConical,
  Settings2,
  ShieldAlert,
  Sparkles,
  Target,
  Terminal,
  Wrench,
  Hammer,
} from "lucide-react";

export type NavBadge = "new" | "soon";

export interface NavSubItem {
  id: string;
  title: string;
  url: string;
  icon?: LucideIcon;
  badge?: NavBadge;
  disabled?: boolean;
  newTab?: boolean;
}

interface NavItemBase {
  id: string;
  title: string;
  icon?: LucideIcon;
  badge?: NavBadge;
  disabled?: boolean;
  newTab?: boolean;
}

export interface NavMainLinkItem extends NavItemBase {
  url: string;
  subItems?: never;
}

export interface NavMainParentItem extends NavItemBase {
  subItems: NavSubItem[];
}

export type NavMainItem = NavMainLinkItem | NavMainParentItem;

export interface NavGroup {
  id: number;
  label?: string;
  items: NavMainItem[];
}

export const sidebarItems: NavGroup[] = [
  {
    id: 1,
    label: "feature",
    items: [
      { id: "dashboard", title: "仪tabledisk", url: "/dashboard", icon: LayoutDashboard },
      { id: "chat", title: "forword", url: "/chat", icon: MessageSquare },
      { id: "tasks", title: "task", url: "/function/tasks", icon: Target },
      { id: "approvals", title: "approvalandaudit", url: "/system/intercept/approvals", icon: ClipboardList },
      { id: "c2", title: "C2 point挥", url: "/function/c2", icon: Radio },
      { id: "webshell", title: "Webshell", url: "/function/webshell", icon: ShieldAlert },
      { id: "toolbox", title: "tool箱", url: "/function/toolbox", icon: Hammer },
      { id: "knowledge", title: "knowledge base", url: "/function/knowledge", icon: BookOpen },
      { id: "findings", title: "vulnerabilityinplatform", url: "/function/findings", icon: Bug },
      { id: "traffic", title: "traffic", url: "/function/traffic", icon: Activity },
      { id: "commands", title: "toolexecution", url: "/function/commands", icon: Terminal },
      { id: "llm-records", title: "LLM recordmake", url: "/function/llm-records", icon: Radio },
      { id: "assets", title: "asset", url: "/function/assets", icon: Network },
      { id: "sync", title: "assetsync", url: "/function/sync", icon: FolderSync },
      { id: "workspace", title: "workemptytime", url: "/function/workspace", icon: FolderOpen },
    ],
  },
  {
    id: 2,
    label: "system",
    items: [
      { id: "llm", title: "LLM", url: "/system/llm", icon: Brain },
      { id: "agents", title: "Agent", url: "/system/agents", icon: Bot },
      { id: "mcp", title: "MCP", url: "/system/mcp", icon: Plug },
      { id: "skills", title: "Skill", url: "/system/skills", icon: Sparkles },
      { id: "tools", title: "tool", url: "/system/tools", icon: Wrench },
      { id: "pocs", title: "POC 闭环", url: "/system/pocs", icon: FlaskConical },
      { id: "notify", title: "passknowpush", url: "/system/notify", icon: BellRing },
      { id: "intercept", title: "interceptrulethen · AI approval", url: "/system/intercept", icon: ShieldAlert },
      { id: "asset-intercept", title: "assetintercept", url: "/system/intercept/assets", icon: Ban },
      { id: "logs", title: "log", url: "/system/logs", icon: ScrollText },
      { id: "settings", title: "systemconfiguration", url: "/system/settings", icon: Settings2 },
    ],
  },
];
