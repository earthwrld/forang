"use client";

import * as React from "react";

import { CpuIcon, FlaskConicalIcon, KeyboardIcon, RadioTowerIcon, SearchIcon, ShieldAlertIcon } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { api, http } from "@/lib/api";
import { CHAT_SEND_MODE_OPTIONS, type ChatSendMode, setChatSendMode, useChatSendMode } from "@/lib/chat-send-mode";
import type { Settings } from "@/lib/types";

import { UpdateCard } from "./_components/update-card";
import { IntegrationsCards } from "./_components/integrations-card";
import { NetExitCard } from "./_components/net-exit-card";
import { TunnelCard } from "./_components/tunnel-card";
import { ReportCoverCard } from "./_components/report-cover-card";
import { P2IntegrationCards } from "./_components/p2-cards";

export default function SystemSettingsPage() {
  const [trafficCapture, setTrafficCapture] = React.useState(false);
  const [agentTrafficBinding, setAgentTrafficBinding] = React.useState(false);
  const [webSearch, setWebSearch] = React.useState(false);
  const [backend, setBackend] = React.useState("ddgs");
  const [braveKeySet, setBraveKeySet] = React.useState(false);
  const [braveKeyInput, setBraveKeyInput] = React.useState("");
  const [tavilyKeySet, setTavilyKeySet] = React.useState(false);
  const [tavilyKeyInput, setTavilyKeyInput] = React.useState("");
  const [savingTavilyKey, setSavingTavilyKey] = React.useState(false);
  const [proxyInput, setProxyInput] = React.useState("");
  const [savingProxy, setSavingProxy] = React.useState(false);
  const [globalProxyInput, setGlobalProxyInput] = React.useState("");
  const [savingGlobalProxy, setSavingGlobalProxy] = React.useState(false);
  const [testing, setTesting] = React.useState(false);
  const [loaded, setLoaded] = React.useState(false);
  const [saving, setSaving] = React.useState(false);
  const [savingKey, setSavingKey] = React.useState(false);
  const [pyInterp, setPyInterp] = React.useState("");
  const [workers, setWorkers] = React.useState("3");
  const [savingWorkers, setSavingWorkers] = React.useState(false);
  // operationconstraintinjectionscope(defaultallopen)。
  const [injectPlanner, setInjectPlanner] = React.useState(true);
  const [injectWorker, setInjectWorker] = React.useState(true);
  // experimentfeature:noa abovebelowtextcompress(defaultclose)。
  const [noaCompaction, setNoaCompaction] = React.useState(false);
  // noa archivefalldiskstatus（from /api/noa/status；null=notload/afterendnotsupport）。
  const [noaStat, setNoaStat] = React.useState<{ total_sessions?: number; total_files?: number; total_bytes?: number } | null>(null);
  // purefrontend偏好：notgo /api/settings，directreadwrite localStorage。
  const sendMode = useChatSendMode();

  const apply = React.useCallback((s: Settings) => {
    setTrafficCapture(!!s.traffic_capture);
    setAgentTrafficBinding(!!s.agent_traffic_binding);
    setWebSearch(!!s.web_search_enabled);
    setBackend(s.web_search_backend || "ddgs");
    setBraveKeySet(!!s.brave_key_set);
    setTavilyKeySet(!!s.tavily_key_set);
    setProxyInput(s.web_search_proxy ?? "");
    setGlobalProxyInput(s.global_proxy ?? "");
    setPyInterp(s.python_interpreter ?? "");
    setWorkers(String(s.workers ?? 3));
    setInjectPlanner(s.constraints_inject_planner !== false);
    setInjectWorker(s.constraints_inject_worker !== false);
    setNoaCompaction(!!s.noa_compaction);
  }, []);

  const saveWorkers = () => {
    const n = Number(workers);
    if (!Number.isInteger(n) || n <= 0) {
      toast.error("andsendcountmustisbigat 0 ofwholecount");
      return;
    }
    setSavingWorkers(true);
    api
      .setSettings({ workers: n })
      .then((s) => {
        apply(s);
        toast.success("alreadysaveandsendwork agent count（forofafterstartoftasktake effect）");
      })
      .catch((e) => toast.error("save failed：" + (e as Error).message))
      .finally(() => setSavingWorkers(false));
  };

  const savePython = () => {
    setSaving(true);
    api
      .setSettings({ python_interpreter: pyInterp.trim() })
      .then((s) => {
        apply(s);
        toast.success("alreadysave Python explaindeviceconfiguration");
      })
      .catch((e) => toast.error("save failed：" + (e as Error).message))
      .finally(() => setSaving(false));
  };
  const detectPython = () => {
    setSaving(true);
    api
      .detectPython()
      .then((r) => setPyInterp(r.python_interpreter))
      .catch(() => undefined)
      .finally(() => setSaving(false));
  };

  React.useEffect(() => {
    api
      .settings()
      .then(apply)
      .catch(() => undefined)
      .finally(() => setLoaded(true));
    // noa archivestatus：experimentcardofcanseeability（sessioncount/occupyuse），failedsilent（notenable/oldafterendequalnothisinterface）。
    http<{ enabled: boolean; total_sessions?: number; total_files?: number; total_bytes?: number }>("/noa/status")
      .then((r) => setNoaStat(r))
      .catch(() => undefined);
  }, [apply]);

  const cleanupNoaArchives = () => {
    if (!window.confirm("confirmclear noa compressarchive？deleteaftercompressoriginaltextunable toagainback溯。")) return;
    http<{ ok: boolean; freed_bytes: number }>("/noa/cleanup", { method: "POST" })
      .then((r) => {
        toast.success(`alreadyclean noa archive（release ${(r.freed_bytes / 1024 / 1024).toFixed(1)} MB）`);
        setNoaStat((s) => (s ? { ...s, total_sessions: 0, total_files: 0, total_bytes: 0 } : s));
      })
      .catch((e) => toast.error(`cleanfailed：${(e as Error).message}`));
  };

  const toggleTraffic = (v: boolean) => {
    setTrafficCapture(v); // optimistic
    setSaving(true);
    api
      .setSettings({ traffic_capture: v })
      .then(apply)
      .catch(() => setTrafficCapture(!v)) // revert on failure
      .finally(() => setSaving(false));
  };

  const toggleInjectPlanner = (v: boolean) => {
    setInjectPlanner(v); // optimistic
    api
      .setSettings({ constraints_inject_planner: v })
      .then(apply)
      .catch(() => setInjectPlanner(!v)); // revert on failure
  };

  const toggleAgentTrafficBinding = (v: boolean) => {
    setAgentTrafficBinding(v);
    setSaving(true);
    api
      .setSettings({ agent_traffic_binding: v })
      .then((s) => {
        apply(s);
        toast.success(v ? "alreadyopenstart Agent automaticbindtraffic" : "alreadyclose Agent automaticbindtraffic");
      })
      .catch((e) => {
        setAgentTrafficBinding(!v);
        toast.error(`save failed：${(e as Error).message}`);
      })
      .finally(() => setSaving(false));
  };

  const toggleInjectWorker = (v: boolean) => {
    setInjectWorker(v); // optimistic
    api
      .setSettings({ constraints_inject_worker: v })
      .then(apply)
      .catch(() => setInjectWorker(!v)); // revert on failure
  };

  const toggleNoaCompaction = (v: boolean) => {
    setNoaCompaction(v); // optimistic
    api
      .setSettings({ noa_compaction: v })
      .then((s) => {
        apply(s);
        toast.success(v ? "alreadyopenstart noa abovebelowtextcompress（forofafterstartofruntake effect）" : "alreadyclose noa abovebelowtextcompress（restorebuilt-incompress）");
      })
      .catch((e) => {
        setNoaCompaction(!v); // revert on failure
        toast.error(`save failed：${(e as Error).message}`);
      });
  };

  // Persist a web-search patch (enable and/or backend). Optimistic with refetch.
  const saveWebSearch = (patch: Partial<Settings>) => {
    setSaving(true);
    api
      .setSettings(patch)
      .then((s) => {
        apply(s);
        toast.success("alreadysavenetworksearchconfiguration");
      })
      .catch((e) => {
        toast.error("save failed：" + (e as Error).message);
        api
          .settings()
          .then(apply)
          .catch(() => undefined);
      })
      .finally(() => setSaving(false));
  };

  const saveBraveKey = () => {
    setSavingKey(true);
    api
      .setSettings({ brave_search_api_key: braveKeyInput })
      .then((s) => {
        apply(s);
        setBraveKeyInput("");
        toast.success("alreadysave Brave API Key");
      })
      .catch((e) => toast.error("save failed：" + (e as Error).message))
      .finally(() => setSavingKey(false));
  };

  const saveTavilyKey = () => {
    setSavingTavilyKey(true);
    api
      .setSettings({ tavily_search_api_key: tavilyKeyInput })
      .then((s) => {
        apply(s);
        setTavilyKeyInput("");
        toast.success("alreadysave Tavily API Key");
      })
      .catch((e) => toast.error("save failed：" + (e as Error).message))
      .finally(() => setSavingTavilyKey(false));
  };

  const saveProxy = () => {
    setSavingProxy(true);
    api
      .setSettings({ web_search_proxy: proxyInput.trim() })
      .then((s) => {
        apply(s);
        toast.success(proxyInput.trim() ? "alreadysaveoutputportproxy" : "alreadyclearoutputportproxy（changeisstraightconnect）");
      })
      .catch((e) => toast.error("save failed：" + (e as Error).message))
      .finally(() => setSavingProxy(false));
  };

  const saveGlobalProxy = () => {
    setSavingGlobalProxy(true);
    api
      .setSettings({ global_proxy: globalProxyInput.trim() })
      .then((s) => {
        apply(s);
        toast.success(globalProxyInput.trim() ? "alreadysavefullscopeproxy" : "alreadyclearfullscopeproxy（changeisstraightconnect）");
      })
      .catch((e) => toast.error("save failed：" + (e as Error).message))
      .finally(() => setSavingGlobalProxy(false));
  };

  // Run a real "test" search ("test") against the CURRENT form values (backend +
  // proxy + entered key), falling back to saved values server-side. Toasts result.
  const runTest = () => {
    setTesting(true);
    api
      .testWebSearch({
        web_search_backend: backend,
        web_search_proxy: proxyInput.trim(),
        brave_search_api_key: braveKeyInput,
        tavily_search_api_key: tavilyKeyInput,
      })
      .then((r) => {
        if (r.ok) toast.success(`searchtestsuccess · ${r.backend} return ${r.count} itemresult`);
        else toast.error("searchtestfailed：" + (r.error || "unknownerror"));
      })
      .catch((e) => toast.error("searchtestfailed：" + (e as Error).message))
      .finally(() => setTesting(false));
  };

  // brave-free selected but no key stored and none being entered → tool stays off.
  const braveNeedsKey = webSearch && backend === "brave-free" && !braveKeySet;

  return (
    <div className="flex flex-1 flex-col gap-4 md:gap-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight">systemconfiguration</h1>
        <p className="text-muted-foreground text-sm">fullscoperunwhenopenclose</p>
      </div>

      {/* multiplecolumnandnon grid：networksearchcardcomparethatremaininghighcount倍，andhighdegreerandomplaceselectafterendchange（brave/tavily
          of key inputisitemitemrender）。grid sessionbymosthighofone张撑fullwholerow、inbesidekeepbelowbig片emptywhite，
          multiplecolumnthenautomaticbycontenthighdegree平衡fill。cardtime距rely mb andnon gap——multiplecolumnclothscopebelow
          column-gap only管columntime距，rowtime距needbysub元素selfselfto。 */}
      <div className="columns-1 gap-4 md:gap-6 lg:columns-2">
        <IntegrationsCards />
        <TunnelCard />
        <NetExitCard />
        <ReportCoverCard />
        <P2IntegrationCards />
        <UpdateCard />

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <RadioTowerIcon className="size-4" />
              traffic捕获
            </CardTitle>
            <CardDescription>
              openstartafter，all Agent of HTTP trafficthroughrecordproxyfullvolumefalllibrary，andtowards Agent injection traffic_search / traffic_get
              toolandproxyconfiguration（promptwordcontainproxyinstruction）。
              <br />
              close（default）whennotrecordanytraffic：Agent
              <b>will not</b>gettoproxyconfigurationandtraffictool，promptwordalso<b>notcontain</b>proxyeach otherclosecontent。switchaftersessioni.e.whenheavybuild Agent take effect。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex items-center justify-between gap-4">
            <Label htmlFor="traffic-capture" className="text-sm font-normal text-muted-foreground">
              {trafficCapture ? "alreadyopenstart · correctinrecordtrafficandinjectionproxy" : "alreadyclose · notrecord、notinjectionproxy"}
            </Label>
            <Switch
              id="traffic-capture"
              checked={trafficCapture}
              disabled={!loaded || saving}
              onCheckedChange={toggleTraffic}
            />
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <RadioTowerIcon className="size-4" />
              Agent automaticbindtraffic
            </CardTitle>
            <CardDescription id="agent-traffic-binding-description">
              defaultclose。openstartafter，vulnerabilityenterlibrarywhentriggerofreport Agent sessioncoreforalreadyhave HTTP request/response，relationshipforshouldtrafficafteragaineditwritereport。
              <b>check阅datapackageandforeheadoutsideoftoolcallsessionincreaseadd Token 消耗。</b>
              <br />
              TCP、notcatchpackageornomatchtrafficwhenstillcancorrectusuallyabovereport。thisopenclosenotaffecttraffic捕获、manualbindandalreadysaveevidenceofview。 forbelowoneround Agent
              take effect；closeaftersessionimmediatelyrejectnewofautomaticbind。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex items-center justify-between gap-4">
            <Label htmlFor="agent-traffic-binding" className="text-sm font-normal text-muted-foreground">
              {agentTrafficBinding ? "alreadyopenstart · sessionincreaseadd Token 消耗" : "alreadyclose · cancontinuemanualbind"}
            </Label>
            <Switch
              id="agent-traffic-binding"
              aria-describedby="agent-traffic-binding-description"
              checked={agentTrafficBinding}
              disabled={!loaded || saving}
              onCheckedChange={toggleAgentTrafficBinding}
            />
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <RadioTowerIcon className="size-4" />
              fullscopeproxy
            </CardTitle>
            <CardDescription>
              all Agent of<b>targettraffic</b>throughthisproxyoutputnet（hidesource IP / goskipboard）。support <b>http / https / socks5</b>，cancarry{" "}
              <code>user:pass</code> authentication。keepempty=straightconnect。
              <br />
              openstart<b>traffic捕获</b>when，itdoisrecordproxyof<b>above游</b>（trafficstillfullvolumefalllibrary，againthroughthisproxyoutputnet）；close捕获when，directinjection
              Agent of bash / WebFetch outputnet。andnetworksearchproxy、LLM proxyeach other互standalone。
              <br />
              <b>prompt</b>：socks5 in<b>close捕获</b>whendependencyeachcommandrowtoolfor <code>ALL_PROXY</code> ofsupport（curl
              canuse，sometoolcancanignore）； ifmainneeduse socks5，suggestionopenstarttraffic捕获——thispathby MITM
              亲self拨number，toolno感know、stablesettake effect。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-2">
            <Label htmlFor="global-proxy" className="text-sm font-normal text-muted-foreground">
              proxyaddress
            </Label>
            <div className="flex items-center gap-2">
              <Input
                id="global-proxy"
                autoComplete="off"
                placeholder="socks5://user:pass@host:1080 or http://host:port（keepempty=straightconnect）"
                value={globalProxyInput}
                disabled={!loaded || savingGlobalProxy}
                onChange={(e) => setGlobalProxyInput(e.target.value)}
              />
              <Button type="button" onClick={saveGlobalProxy} disabled={!loaded || savingGlobalProxy}>
                save
              </Button>
            </div>
            <p className="text-muted-foreground text-xs">
              {globalProxyInput.trim() ? "alreadyconfiguration · alltargettrafficthroughthisproxyoutputnet" : "notconfiguration · targettrafficstraightconnectoutputnet"}
            </p>
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <ShieldAlertIcon className="size-4" />
              operationconstraintinjection
            </CardTitle>
            <CardDescription>
              openstartafter，toeachtaskof<b>operationconstraint</b>（intasktotal览「operationconstraint」here维护of allow/deny entry）spellenterforshould Agent
              ofsystemprompt，usecomeframesetexplorationboundary（such as「onlytestcurrentport」「prohibit爆破」）。
              <br />
              candividedo notcontrolinjectionto <b>planningone（planner）</b>and <b>executionone（worker）</b>
              ；defaultallopen。switchi.e.whentake effect（belowoneroundread），no need toheavybuild Agent。closeafterthis Agent notagainlooktoconstraint。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex items-center justify-between gap-4">
              <Label htmlFor="inject-planner" className="text-sm font-normal text-muted-foreground">
                injectionplanningone（planner）{injectPlanner ? " · alreadyopenstart" : " · alreadyclose"}
              </Label>
              <Switch
                id="inject-planner"
                checked={injectPlanner}
                disabled={!loaded}
                onCheckedChange={toggleInjectPlanner}
              />
            </div>
            <div className="flex items-center justify-between gap-4">
              <Label htmlFor="inject-worker" className="text-sm font-normal text-muted-foreground">
                injectionexecutionone（worker）{injectWorker ? " · alreadyopenstart" : " · alreadyclose"}
              </Label>
              <Switch
                id="inject-worker"
                checked={injectWorker}
                disabled={!loaded}
                onCheckedChange={toggleInjectWorker}
              />
            </div>
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <FlaskConicalIcon className="size-4" />
              experimentfeature
            </CardTitle>
            <CardDescription>
              yetinverifyinofmechanism，defaultclose。cancanchangechange Agent rowisoraffectstablesetability，pleasein了solveaffectafterenable。
              <br />
              <b>noa abovebelowtextcompress</b>：bymodelmainmovecompresslongforwordhistory（norma v0.4.0）。openstartafterplatformconnectenteroffourclass Agent（
              <b>planningone / executionone / main Agent / forword</b>）changeuse noa connect管abovebelowtext，getgenerationbuilt-incompress，compress阈valueautomaticfollowrandomeach
              Agent currentmodelofabovebelowtextwindow；compressoriginaltextarchivetoplatformworkdirectory（data/noa/）便atback溯。switchi.e.whentake effect
              （forofafterstartofruntake effect），no need toheavybuild Agent；closeafterimmediatelyrestorebuilt-incompress。
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="flex items-center justify-between gap-4">
              <Label htmlFor="noa-compaction" className="text-sm font-normal text-muted-foreground">
                noa abovebelowtextcompress{noaCompaction ? " · alreadyopenstart" : " · alreadyclose"}
              </Label>
              <Switch
                id="noa-compaction"
                checked={noaCompaction}
                disabled={!loaded}
                onCheckedChange={toggleNoaCompaction}
              />
            </div>
            {noaStat && (noaStat.total_files ?? 0) > 0 && (
              <div className="flex items-center justify-between gap-4 rounded-md border border-dashed px-3 py-2 text-xs text-muted-foreground">
                <span>
                  compressarchive：{noaStat.total_sessions ?? 0} countsession / {noaStat.total_files} countfile /{" "}
                  {((noaStat.total_bytes ?? 0) / 1024 / 1024).toFixed(1)} MB（data/noa/）
                </span>
                <Button variant="outline" size="sm" onClick={cleanupNoaArchives}>
                  cleanarchive
                </Button>
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <SearchIcon className="size-4" />
              networksearch
            </CardTitle>
            <CardDescription>
              thisisnetworksearchof<b>totalopenclose + sourceconfiguration</b>。openstartafter，justcanin<b>each Agent ofconfiguration</b>heresinglealoneselectiselseenable
              <b>web_search</b>（onlyreturntitle/chainconnect/summary，notcatchgetbody；catchgetby WebFetch 负责）。networksearch<b>notgo</b>
              recordproxy，standaloneattraffic捕获。
              <br />
              sourceoptional <b>DuckDuckGo（ddgs）</b>（no need to Key）、<b>Brave（freeversion）</b>（needfillwrite Brave API Key）、{" "}
              <b>Tavily</b>（needfillwrite Tavily API Key）or <b>DeepSeek</b>（repeatusecurrent LLM configuration）。totalopencloseclosewhen，each
              Agent ofnetworksearchopenclosenotcanuse。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex items-center justify-between gap-4">
              <Label htmlFor="web-search" className="text-sm font-normal text-muted-foreground">
                {webSearch ? "totalopenclosealreadyopenstart · canineach Agent configurationheresinglealoneenable" : "alreadyclose · each Agent unable toenablenetworksearch"}
              </Label>
              <Switch
                id="web-search"
                checked={webSearch}
                disabled={!loaded || saving}
                onCheckedChange={(v) => {
                  setWebSearch(v); // optimistic
                  saveWebSearch({ web_search_enabled: v });
                }}
              />
            </div>

            {webSearch && (
              <div className="flex items-center justify-between gap-4">
                <Label className="text-sm font-normal text-muted-foreground">searchsource</Label>
                <Select
                  value={backend}
                  disabled={!loaded || saving}
                  onValueChange={(v) => {
                    setBackend(v); // optimistic
                    saveWebSearch({ web_search_backend: v });
                  }}
                >
                  <SelectTrigger className="w-48 shrink-0">
                    <SelectValue placeholder="selectsource" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="ddgs">DuckDuckGo（ddgs · freeno Key）</SelectItem>
                    <SelectItem value="brave-free">Brave（freeversion · need Key）</SelectItem>
                    <SelectItem value="tavily">Tavily（need Key）</SelectItem>
                    <SelectItem value="deepseek">DeepSeek（officialway）</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            )}

            {webSearch && backend === "deepseek" && (
              <div className="border-border/60 bg-muted/30 flex flex-col gap-2 rounded-md border p-3">
                <p className="text-sm font-medium">DeepSeek officialwayconnectnetsearch</p>
                <p className="text-muted-foreground text-xs leading-relaxed">
                  thissourcedirectrepeatuse<b>currentactivateof LLM configuration</b>。thereforeit
                  <b>onlysupport DeepSeek officialwaymodel</b>，andthisconfiguration<b>mustuseuse anthropic protocol</b>
                  ——DeepSeek of OpenAI protocolendpointnotsupportserviceendsearch。switch LLM configurationafterthissourcecancaninvalid。
                </p>
                <p className="text-muted-foreground text-xs leading-relaxed">
                  rather thanitsourcenotsame，searchby <b>DeepSeek serviceendexecution</b>：eachsecondarysearchsessionforeheadoutside消耗onesecondarymodelcall（generate Token
                  费use），searchrequest<b>notthroughpassedabovefaceofoutputportproxy</b>，also<b>notcountentertraffickeep痕</b>；returnresult<b>onlyhavetitleandchainconnect</b>
                  （nosummary），needneedbodywhenby WebFetch catchget。
                </p>
                <p className="text-muted-foreground text-xs leading-relaxed">
                  iselsefullsufficientabove述itemitembyyouselfrowconfirm，systemnotdointercept；canusebelowway「testsearch」buttonpracticalrunonesecondarycomeverify。
                </p>
              </div>
            )}

            {webSearch && backend === "brave-free" && (
              <div className="flex flex-col gap-2">
                <Label htmlFor="brave-key" className="text-sm font-normal text-muted-foreground">
                  Brave Search API Key
                  {braveKeySet && <span className="ml-2 text-xs text-emerald-500">alreadyconfiguration</span>}
                </Label>
                <div className="flex items-center gap-2">
                  <Input
                    id="brave-key"
                    type="password"
                    autoComplete="off"
                    placeholder={braveKeySet ? "alreadyconfiguration（keepemptythennotchange）" : "input Brave API Key"}
                    value={braveKeyInput}
                    disabled={!loaded || savingKey}
                    onChange={(e) => setBraveKeyInput(e.target.value)}
                  />
                  <Button
                    type="button"
                    onClick={saveBraveKey}
                    disabled={!loaded || savingKey || braveKeyInput.trim() === ""}
                  >
                    save
                  </Button>
                </div>
                {braveNeedsKey && (
                  <p className="text-xs text-amber-500">
                    alreadyselect Brave butyetnotconfiguration Key —— insave Key offront，searchtoolwill notenable。
                  </p>
                )}
                <p className="text-muted-foreground text-xs">
                  免费版额度约 2,000 secondary/month。front往 https://brave.com/search/api/ get Key。
                </p>
              </div>
            )}

            {webSearch && backend === "tavily" && (
              <div className="flex flex-col gap-2">
                <Label htmlFor="tavily-key" className="text-sm font-normal text-muted-foreground">
                  Tavily Search API Key
                  {tavilyKeySet && <span className="ml-2 text-xs text-emerald-500">alreadyconfiguration</span>}
                </Label>
                <div className="flex items-center gap-2">
                  <Input
                    id="tavily-key"
                    type="password"
                    autoComplete="off"
                    placeholder={tavilyKeySet ? "alreadyconfiguration（keepemptythennotchange）" : "input Tavily API Key（tvly-…）"}
                    value={tavilyKeyInput}
                    disabled={!loaded || savingTavilyKey}
                    onChange={(e) => setTavilyKeyInput(e.target.value)}
                  />
                  <Button
                    type="button"
                    onClick={saveTavilyKey}
                    disabled={!loaded || savingTavilyKey || tavilyKeyInput.trim() === ""}
                  >
                    save
                  </Button>
                </div>
                {webSearch && backend === "tavily" && !tavilyKeySet && (
                  <p className="text-xs text-amber-500">
                    alreadyselect Tavily butyetnotconfiguration Key —— insave Key offront，searchtoolwill notenable。
                  </p>
                )}
                <p className="text-muted-foreground text-xs">front往 https://tavily.com registerandget API Key。</p>
              </div>
            )}

            {webSearch && (
              <div className="flex flex-col gap-2">
                <Label htmlFor="ws-proxy" className="text-sm font-normal text-muted-foreground">
                  outputportproxy（optional）
                </Label>
                <div className="flex items-center gap-2">
                  <Input
                    id="ws-proxy"
                    autoComplete="off"
                    placeholder="http://host:port or socks5://host:port（keepempty=straightconnect）"
                    value={proxyInput}
                    disabled={!loaded || savingProxy}
                    onChange={(e) => setProxyInput(e.target.value)}
                  />
                  <Button type="button" onClick={saveProxy} disabled={!loaded || savingProxy}>
                    save
                  </Button>
                </div>
                <p className="text-muted-foreground text-xs">
                  standaloneoutputportproxy，onlyuseataccesssearchendpoint（VPN/SOCKS etc）。andrecordtrafficof MITM proxynoclose；networknotpasswhenthroughthisproxyaccess。
                </p>
              </div>
            )}

            {webSearch && (
              <div className="flex items-center justify-between gap-4 border-t pt-4">
                <p className="text-muted-foreground text-xs">
                  usecurrentconfiguration（source + proxy + Key）practicalsearchonesecondary「test」，verifyiselsecanuse。
                </p>
                <Button
                  type="button"
                  variant="outline"
                  onClick={runTest}
                  disabled={!loaded || testing}
                  className="shrink-0"
                >
                  {testing ? "testin…" : "testsearch"}
                </Button>
              </div>
            )}
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <RadioTowerIcon className="size-4" />
              customscriptthis · Python explaindevice
            </CardTitle>
            <CardDescription>
              custom <b>script</b> typetooluseitrun Python。openmachinesessionautomaticinspecttest（python3 excellentfirst）；thisplacecanhandfill venv /
              特setversionofabsolutelyforpath，keepemptythenrunwhenautomaticinspecttest。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            <div className="flex items-center gap-2">
              <Input
                className="font-mono text-sm"
                placeholder="/usr/bin/python3（keepempty=automaticinspecttest）"
                value={pyInterp}
                disabled={!loaded || saving}
                onChange={(e) => setPyInterp(e.target.value)}
              />
              <Button variant="outline" onClick={detectPython} disabled={!loaded || saving}>
                heavynewinspecttest
              </Button>
              <Button onClick={savePython} disabled={!loaded || saving}>
                save
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <CpuIcon className="size-4" />
              workandsend · Work Agent count
            </CardTitle>
            <CardDescription>
              eachtaskandsendrunofwork agent countvolume（default 3）。countvalue越bigandsendprobe越multiple、消耗also越high。modifyafter
              <b>forofafterstartoftasktake effect</b>，correctinrunoftasknotreceiveaffect。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            <div className="flex items-center gap-2">
              <Input
                type="number"
                min={1}
                className="w-32 font-mono text-sm"
                placeholder="3"
                value={workers}
                disabled={!loaded || savingWorkers}
                onChange={(e) => setWorkers(e.target.value)}
              />
              <Button onClick={saveWorkers} disabled={!loaded || savingWorkers}>
                save
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card className="mb-4 break-inside-avoid md:mb-6">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <KeyboardIcon className="size-4" />
              sessioninputframesendkeybit
            </CardTitle>
            <CardDescription>
              forwordpageandtaskdetailsofmain Agent sessioninputframetotalusethissettings，selectafterimmediatelytake effect、no need tosave。
              <br />
              this偏好<b>onlyexistinthisbrowsedevice</b>，notrandomaccountsync，switchbrowsedeviceorcleanstationpointdataafterneedheavynewsettings。
            </CardDescription>
          </CardHeader>
          <CardContent className="flex items-center justify-between gap-4">
            <Label htmlFor="chat-send-mode" className="text-sm font-normal text-muted-foreground">
              sendway
            </Label>
            <Select value={sendMode} onValueChange={(v) => setChatSendMode(v as ChatSendMode)}>
              <SelectTrigger id="chat-send-mode" className="w-72">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {CHAT_SEND_MODE_OPTIONS.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
