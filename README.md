# FORANG — AI automated penetration platform

<p align="center">
  <img src="https://img.shields.io/github/stars/F0ran9/forang?style=flat-square&color=00FF88" alt="stars"/>
  <img src="https://img.shields.io/github/forks/F0ran9/forang?style=flat-square&color=00D4FF" alt="forks"/>
  <img src="https://img.shields.io/github/issues/F0ran9/forang?style=flat-square&color=7C3AED" alt="issues"/>
  <img src="https://img.shields.io/badge/Go-1.26.3-00ADD8?style=flat-square&logo=go&logoColor=white" alt="go"/>
  <img src="https://img.shields.io/badge/Next.js-14-black?style=flat-square&logo=next.js&logoColor=white" alt="nextjs"/>
  <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="postgres"/>
  <img src="https://img.shields.io/badge/license-AGPL--3.0-blue?style=flat-square" alt="license"/>
</p>

**multiple Agent 协sameof AI automated penetration platform**：planner decomposetarget、worker driver 40+ toolrealenter攻、监督员real-time纠偏，inauthorizationboundaryinsideautomaticcomplete **reconnaissance → vulnerabilitydiscovery → exploitget权 → Webshell fallground → C2 control → getproofreport** fullchainroute。singleitemcommandfromfingerprintingoneroutehitto root backshow，**eachonestepattackmovedoallinchainrouteimageabovekeep痕、enterreport**。

> Go singletwoentermake（insideembedfrontend）+ PostgreSQL，Docker Compose onekeydeploy；Webshell managedevicebytelevelcompatible蚁剑/冰蝎/哥斯pullthreeprotocol，C2 point挥platformformark Cobalt Strike task习惯。

> **mergeruledeclaration**：thisplatformonlyuseat**authorized**ofsafefulltest（penetration testing engagements、护net、SRC、CTF、selfhaveasset巡inspect）。built-inrulethenintercept + LLM judgeapproval + manualapprovalthree档管controlandfullvolumeaudit，useuseonestillneedselfrowensuretestrowis获get书faceauthorization。

---

## ✨ core亮point

- 🧠 **LLM ispenetrationengine，notis聊daywindow** — planner / worker / supervisor multiple Agent 协same：targetautomaticdecomposeisintentchain，worker leadgetintentdriverrealtoolenter攻，exploration pathimage（target→intent→fact→vulnerability）fulljourneypersistenttransform，`steer_work` runningreal-time纠偏nothitbreak。
- ⚔️ **attackmovedofullchainenterimage，enter攻passedjourneycanaudit** — reconnaissance（fingerprint/port/directoryscan）、突破（bypass antivirushorsegenerate/uploadfallground/commandexecution）、control（C2 point挥/Beacon deploy）eachoneclassmovedoautomaticwritebecomechainrouteimageoneetcnode，connectfailedattemptallkeep痕；Word / Markdown reportautomaticgenerate「attackmovedo痕迹」whentimethread —— **webshell fallground了吗、whatwhen候、whichitemcommandgetto root，reporthereone by oneitemcancheck**。
- 🐉 **Webshell managedevice（哥斯pulltypetask习惯）** — 蚁剑 raw / 冰蝎 aes / 哥斯pull xor threeprotocol**encryptionbytelevelcompatible**（andoriginalversionimplementone by onebytebackreturnassert）；L0/L1/L2 threelevelbypass antivirusgenerate（functioncountsplitdivide/temporaryfile include chain/垃圾膨胀/API replaceswitch），forreal ClamAV+YARA engineverify；Tomcat Filter insideexisthorseinjection/enumeration/removefullgeneratelifecycle；sessionworkplatformcontainfilemanage、database、intranetproxy、截屏。
- 🕹️ **C2 point挥platform（CS typetask习惯 + Classic controlplatformdoubleshapestate）** — forconnectself研 goc2 teamserver（Go singletwoentermake）：**Classic controlplatform** 12 faceboard（终end/scheduled/file/process/networkprobe/plugin/attack chainrouteimage/bounce back Shell(PTY)/资料library/tunnel/report/systeminformation），SSE real-timebackshow；**Windows fullfaceboardnative适allocate**（GBK outputconvertcode / introducenumbersafefull stdin injection / CREATE_NO_WINDOW zero弹窗 / -H windowsgui zero黑frame，CS/vshell typeno窗body验）；**payload工journey 9 platformformat**（win exe/x86/DLL/garble 混淆、linux elf/arm64/g、macOS double架construct）+ **T0/T1/T3 bypass antivirusloaddevice**（randommachinekey + IPv4 混淆 + ETW/AMSI repair丁 + NTDLL 脱钩 + AI source codelevelmultiplestatechangeshapecompileverify）；backconnectaddressautomaticparse + 云deploymanualcoverage；SOCKS5 tunnel / portconvertsend / AI onekeyintranet穿透；**AI automatic驾驶**holdcontinue「analysis→decision→execution」循环；abovethreadDingTalk/Feishureal-timepush。
- 🔗 **vulnerabilitydiscovery → get权 → control，oneitemchainautomatichitpass** — `auto_escalate` repeatmergetoolfourscenarioconnectmove：discoveryuploadvulnerabilityi.e.automaticgeneratebypass antivirushorse、deploy、PONG verify、execution `id` getrealbackshow、enterlibrary Webshell managedevice；discoverycommandexecutionstraightconnectverify；alreadyhave Webshell canonekeyupgradelevel C2 Beacon。fingerprintinghitcomponenti.e.automaticmatch POC libraryandconnectmovecreatepenetrationtask。
- 🛡️ **AI approval监管：AI 管 AI** — nothitrulethenoftoolcallexchangeby**judgesmallmodel**real-timeaudit（D1-D6 breakjudgeaccording to / A1-A6 putrowjudgeaccording to / judgenot准convertmanual），judge failed fail-closed；监督员scheduled巡viewlivemoveflowinjectionhedgesuggestion（guarded/offensive/stealth etcfivestrategy）；manualapprovalqueuecolumn + fullvolumecallflow水 + realintercept率systemcount。
- 🔍 **source codeaudit（static，notoutputnetnotexecution）** — uploadsource code zip（streaming 2GB + 防 zip bomb/path穿越），AI multiple Agent onlyreadaudit（Read/Grep/Glob toolfacebytaskreceiveport：no Bash/nooutputnet/noattacktool）：interfaceclearpointandpermissiondetermine（publicopen/login/admin/insidedepartmentinterface）、SQL injection/commandexecution/SSRF/path穿越/hardencodingcredential，eachvulnerabilitycarry file:rownumber + codefragment，dataflowthreestepconfirm（parametercancontrol→checklacklose→toreach Sink）+ adversarialtypeselfinspectlowermistakereport。realtestselfbuildvulnerabilitysource codepackage 6/6 fullinspectoutput。
- 📦 **batchvolumeassetpenetration** — multipletargetonesecondaryimport → andsendfingerprinting → eachtargetautomaticgeneratestandalone AI task（fingerprintinjectiontasktarget）→ andsend槽bittunedegreeandrowexecution → 战役levelsummary（completedegree/vulnerabilitycount/critical count）；fingerprintthreerouteenterlibrary：assettable + characterclassicinheart + knowledge baseexperience。
- 🌱 **越use越strongofknowledgebody系** — taskfinal stateautomatic蒸馏four章节summaryenterknowledge base（bigram searchcrosstaskrepeatuse，belowcountsameclasstargetdirectinheritexperience）；sixclasscharacterclassic（path/username/password/parameter/subdomain/**fingerprint**）scanhitautomaticback灌，generatelongtypeentertransform；Token becomethis治manage：closekeycharacterpredictpassedfilter + KB/planbufferexist，realtest节省 45+ secondary冗remaining LLM call。
- 📊 **vulnerabilityinplatform + row业formatreport** — eachdiscoveryautomatic CVSS reviewsetlevel、retest闭环（confirmabilityheavyputcompareforautomaticdeterminealreadyfixed/stillin）、IM highdangerpush；row业delivertemplate：sealface/asset/wayway论/vulnerabilityfieldformat/**attackmovedo痕迹**/hardeningsuggestion，Word automaticembedkeepproofscreenshot（realtest 19 image 2.6MB report）。

---

<p align="center">
  <img src="screenshots/dashboard.png" width="900" alt="FORANG 仪tabledisk">
</p>
<p align="center"><sub>real-time仪tabledisk：do战situation / Token 消耗 / bufferexisthit / taskandvulnerabilitysystemcount</sub></p>

## boundaryfacepreview

> screenshotdataalready演showtransform/hitcodeprocess。

| | |
| :---: | :---: |
| **taskcolumntable**（multiple Agent task / batchvolumecreate / explorationimageenterport） | **exploration pathimage**（target→intent→fact→vulnerability→<b>attackmovedo</b>） |
| ![task](screenshots/tasks.png) | ![chainrouteimage](screenshots/graph.png) |
| **Webshell managedevice**（哥斯pulltypetargettable + sessionworkplatform） | **C2 Classic controlplatform**（12 faceboard：终end/file/process/network/plugin/chainrouteimage/bounce backShell/资料library/tunnel/report） |
| ![Webshell](screenshots/webshell.png) | ![C2](screenshots/c2-classic.png) |
| **vulnerabilityinplatform**（review / CVSS / retest / export） | **approvalandaudit**（AI judgejudgedecide + callflow水 + realintercept率） |
| ![vulnerabilityinplatform](screenshots/findings.png) | ![approval](screenshots/intercept.png) |
| **tool箱 · Repeater**（originalreporttextheavyput + getproofscreenshot） | **knowledge base · characterclassicinheart**（蒸馏summary + sixclassgeneratelongcharacterclassic） |
| ![tool箱](screenshots/toolbox.png) | ![characterclassic](screenshots/dict.png) |

---

## fullchainrouterealtest（three靶场，non摆拍）

onesecondarybatchvolumetask，platformautomaticcomplete：

```
batchvolumeimport 3 靶场 → andsendfingerprinting（PHP/React、Apache/SpringBoot、Java/Nacos）
  ↓ eachtargetautomaticgenerate AI penetrationtask，androwexecution
portscan 9 openport · directoryscan 723 path · fingerprintentercharacterclassiclibrary
  ↓
vulnerabilitydiscovery 9 item（6 critical：nolimitupload RCE / unauthorizedcommandexecution / Nacos defaultcredential）
  ↓ auto_escalate automaticupgradelevel
generate php/aes bypass antivirus Webshell → uploadfallground → PONG existliveprobe → id execution
  → uid=0(root) realbackshow → automaticenterlibrary Webshell managedevice（realpassword/encoding）
  ↓
eachonestepwriteenterexploration pathimagemovedonode（containfailedattempt）→ Word report「attackmovedo痕迹」16 itemwhentimethread
  ↓
fulljourney AI approval监管：10800 secondarytoolcall，23 secondaryhighdangermovedobyintercept（rm -rf / DELETE / TRUNCATE）
```

Token 消耗fulljourneycancheck（eachtask 2~4M input tokens、100~180 secondary LLM call），KB automatic蒸馏沉淀。

---

## corecapability

| boardchunk | capability |
|---|---|
| 🔍 **source codeaudit** | zip streamingupload（2GB/防穿越/防 bomb）· toolfacebytaskreceiveport（notoutputnetnotexecution）· interface+permissiondetermineenterassetimage · carryrownumberevidencevulnerability · andvulnerabilityinplatform/reportfullchainrouterepeatuse |
| 🎯 **AI penetrationengine** | planner/worker/supervisor multiple Agent 协same · exploration pathimagepersistenttransform · running纠偏（steer_work）· target/constraintrunwheninjection · predictcalculateandwrap up · taskallowdevicetransform（optional kali allowdevice隔离 Bash）· batch asset campaign |
| 🗺️ **attackmovedokeep痕** | reconnaissance（fingerprint/port/directory）→ 突破（bypass antivirushorse/upload/commandexecution）→ control（C2/Beacon）eightclassmovedonodeenterimage · broadcastreportboardwhentimethread · reportmovedo痕迹章节 |
| 🐉 **Webshell body系** | 蚁剑/冰蝎/哥斯pullthreeprotocolbytelevelcompatible · 7 languagegeneratedevice · L0/L1/L2 bypass antivirus（real AV engineverify）· Tomcat insideexisthorsefullgeneratelifecycle · sessionworkplatform（file/database/intranet/截屏/PHP tool）· Header Gate 防扫 |
| 🕹️ **C2 point挥** | goc2 teamserver（Go self研）· CS typepoint挥platform + Classic 12 faceboardcontrolplatform · Windows full适allocate（GBK convertcode/stdin injection/zerowindow）· payload 9 platform（exe/DLL/garble/elf/macOS）· T0/T1/T3 bypass antivirusloaddevice + AI multiplestatechangeshape · bounce back Shell(ConPTY) · 资料library · SOCKS5/portconvertsend · AI automatic驾驶 · pluginsystem · abovethread IM push · audit防篡change（chaintype哈希） |
| 🛡️ **approval监管** | rulethenengine（allow/deny/ask）· LLM judgefallback（fail-closed）· manualapprovalqueuecolumn · 监督员fivestrategy巡view · asset黑namesingle · fullvolumecallflow水 · realintercept率 |
| 🌐 **threeendpenetration** | Web / smalljourneysequence（wxapkg reversecompileparse）/ APP（APK/IPA static + 模拟devicedynamic + frida 脱壳 Hook + proxycatchpackagebuild模）threeendpredictset Agent |
| 🔧 **standalonemodule** | C2 point挥（Classic controlplatform）and Webshell managedevicestandaloneonelevelnavigation · tool箱keep Repeater heavyput+getproofscreenshot · port/directoryscan · CyberChef intextversion · MuMu 模拟device |
| 📊 **vulnerabilityinplatform** | automatic CVSS review · retest闭环 · trafficsnapshot · evidencebind · row业format Word reportembedimage · Markdown export |
| 🌱 **knowledgebody系** | task蒸馏summary · crosstaskexperiencerepeatuse · sixclassgeneratelongcharacterclassic（containfingerprint）· dict_query supply Agent repeatuse · export hydra/dirsearch format |
| 🚦 **basicfacility** | trafficrecordmakeproxy（fulltaskreporttextenterlibrarysearch）· SSE real-timepush · backuprestore（7 classdata JSON export/import）· onekeyupdate · 隐bodyenterport（防surveyingfingerprint）· proxy订阅outputportroundswitch |

## faststart

### Docker Compose（recommend）

```bash
git clone https://github.com/F0ran9/forang.git
cd forang
cp .env.example .env    # settings POSTGRES_PASSWORD
docker compose up -d
# 浏览deviceopen http://localhost:8787 initialtransformadminpassword
```

### lodgehosttwoentermake

dependency：Go 1.26.3+、Node 20+、PostgreSQL 16+。

> LLM imagechunkextension（keepproofscreenshotvisionselfinspect）dependencythisitemeyeof norma divide支：
> ```bash
> git clone -b image-blocks https://github.com/F0ran9/Norma.git ../norma
> ```
> go.mod already `replace github.com/Autumn-27/norma => ../norma`。

```bash
# 国insidenetworksuggestionfirstconfigurationimageadd速：goproxy.cn / npmmirror / registry-mirrors
cd web && npm ci && NEXT_EXPORT=1 npx next build && cd ..
rm -rf server/webui/dist && cp -r web/out server/webui/dist
go build -tags embedui -o forang ./cmd/artex
./forang -addr :8787 -proxy 127.0.0.1:8788
```

firstsecondaryloginafterin **system → LLM** configurationmodel（compatible OpenAI / Anthropic protocol），i.e.cancreatefirstcountpenetrationtask。

## typicalworkflow

```
⓪ source codeaudit      upload zip → staticaudit（optionalstandalonethread，produceoutputdirectentervulnerabilityinplatform）
① assetimport      batchvolumecreate / assetsurveying（FOFA/Quake/Hunter）/ threeendcarrierupload
② fingerprintconnectmove      automaticidentify技术栈 → match POC library → injectionknowledge baseexperience → generatetask
③ AI penetration      planner splittarget → worker enter攻（scan/exploit/keepproof）→ 监督员纠偏
④ get权upgradelevel      auto_escalate：bypass antivirus Webshell fallground → commandexecution → C2 Beacon
⑤ inplatform治manage      CVSS automaticreview → evidencebind → retest闭环 → IM push
⑥ deliver沉淀      row业format Word report（embedscreenshot+attackmovedo痕迹）→ KB 蒸馏repeatuse
```

## 架construct

```
┌─────────────────────────── FORANG singletwoentermake ───────────────────────────┐
│  Next.js staticexport（insideembed）         trafficrecordmakeproxy :8788                    │
│  ┌──────────────────────────┐   ┌──────────────────────────────┐     │
│  │ Web :8787（SSE real-timepush） │   │ fulltask HTTP reporttextenterlibrarysearch      │     │
│  └────────────┬─────────────┘   └──────────────────────────────┘     │
│               │                                                        │
│  ┌────────────▼─────────────────────────────────────────────┐        │
│  │ penetrationengine：planner ⇄ worker ⇄ supervisor（guard intercept+judge）│        │
│  │   explorationimage（target/intent/fact/vulnerability/movedo） · andsend槽bit · predictcalculate       │        │
│  └────┬───────────────┬───────────────┬───────────────┬─────┘        │
│    40+ Agent tool   Webshell body系    C2 桥(goc2)      tool箱          │
│  (scan/fingerprint/POC/    (threeprotocol/bypass antivirus/    (Console/tunnel/   (Repeater/      │
│   auto_escalate     insideexisthorse)          automatic驾驶)        getproofscreenshot)        │
│               │                                                        │
│  PostgreSQL：task · explorationimage · vulnerabilityinplatform · knowledge base · characterclassic · audit            │
└───────────────────────────────────────────────────────────────────────┘
```

## version

current **v0.5.65**（2026-11-12，see [Releases](https://github.com/F0ran9/forang/releases)）。nearperiodheavypoint：

- **Webshell doublecarrier（scriptthis + Java dynamicpayload）**：Java carriersource codeenter仓library、firstsecondarycall `javac --release 8` runwhencompile（notbuilt-in .class），onlysendbytecodeto JSP carrier `defineClass`，targetendnoscriptthisenginealsocanuse；pluginfaceandscriptthiscarrierforcomplete——databasestraightconnect（support classpath outsidedriver `jar_path`）、intranetportscan、process/connectionenumeration（notdependency netstat/tasklist）、Servlet/Filter enumeration、jar dynamicload、远journey截屏、zip/unzip（carry Zip Slip protection）
- **insideexisthorsecrossallowdevice**：Tomcat（FilterDef/FilterMap register）、Jetty 9.4/10/11（ServletHandler `_filters` + chainbufferexistinvalid）realtestcanuse，doorprohibitheadtrigger、cancolumnoutput、can卸载；Undertow thisclassallowdevicerealtestrejectrunperiodregister Filter（UT010041）session**such asrealerror**andnotisfalseinstallsuccess

- **C2 Classic controlplatform**：12 faceboard（终end/file/process/networkprobe/plugin/chainrouteimage/bounce back Shell/资料library/tunnel/report/systeminformation/scheduled），SSE real-timebackshow，fullmovedoenterattack chainrouteimage
- **Windows fullfaceboard适allocate**：GBK outputconvertcode、introducenumbersafefull stdin injection、CREATE_NO_WINDOW zero弹窗、GUI subsystemzero黑frame——CS/vshell typeno窗body验
- **bypass antiviruspayload工journey**：9 platformformat（win exe/x86/DLL/garble、linux elf/arm64/g、macOS double架construct）、T0/T1/T3 loaddevice（randommachinekey/IPv4 混淆/ETW+AMSI repair丁/NTDLL 脱钩）、AI source codelevelmultiplestatechangeshape（compileverifyfailedbackexit）、backconnectaddressautomaticparse+云deploymanualcoverage
- **source codeaudit**：zip upload → AI staticaudit → carryrownumberevidencevulnerability（v0.5.9）
- AI approval监管（LLM judge + 监督员 + realintercept率port径）· batchvolumeassetpenetration · reconnaissancethreeitemset Agent tooltransform
- **platformitselfsafefullself审（fullplatformwhite box + 黑盒）**：SQL spellconnect/commandexecution/SSRF/fileread/zip-tar solvepackage/JWT keymanage/frontend sink fullvolumewhite boxclearpoint + dynamicpenetration（unauthorized矩阵 17 endpointfull 401 / path遍历 / SQLi probe / exist储型 XSS injectionbrowsedeviceassert / 畸shapefile抗ability）——fixedreportrender XSS（DOM level净transformdevice）and SSE naked JWT（onesecondaryability票according totransform），repaircomplete XFO/nosniff/Referrer-Policy safefullresponsehead；Playwright fullstation 22 pageuserview角gocheckzeroerror
- Webshell 管理device / knowledge base / 字典in心（详see [提交历史](https://github.com/F0ran9/forang/commits/main)）

## safefullandmergerule

platformonlyuseat**authorizationscopeinside**ofsafefulltest。built-in：authorization承诺confirm、rulethenintercept、LLM judgeapproval（fail-closed）、manualapprovalqueuecolumn、监督员巡view、operationconstraintinjection、breakabilitycommandintercept、audit防篡change（chaintype哈希）、mostsmallaffectoriginalthenitemcause。forunauthorizedtargetuseusethisplatformbuildbecomeofafterresultbyuseuseoneselfrow承担。

## cause谢and许can

- 基at [ARTEX](https://github.com/Autumn-27/artex)（AGPL-3.0）twoopen，above游 README see [README-ARTEX-upstream.md](README-ARTEX-upstream.md)。
- 审批治理 / 发包keep证 / 监督模式etc方way论参考 [Full-Chain-Sentinel-System](https://github.com/zgsfsec/Full-Chain-Sentinel-System)（MIT）。
- Agent runwhen [norma](https://github.com/Autumn-27/norma)。
- 许canproof：AGPL-3.0（see LICENSE）。

<!-- ver-note -->
> v0.5.65：zip/unzip failedbackshowcarryreasonandpath，emptypackage/non zip notagainback OK 0。
> v0.5.64：PHP carrier zip/unzip and Java forcomplete（emptydirectorykeep、solvepackage挡越boundaryentry）。
> v0.5.63：controlplatformnew「compresssolvecompress」faceboard（targetmachineinsidehitpackage/solvepackage，PHP and Java carriertotaluse，targetpathcanautomaticpushguide）。
> v0.5.62：Java payloadrepaircomplete zip/unzip（streaminghitpackage、emptydirectorykeep、solvepackage挡 Zip Slip），doublecarrierpluginfaceforcomplete。
> v0.5.61：Java payloadrepair Servlet/Filter enumeration、jar dynamicload、远journey截屏；`db` support classpath outsidedriver（bypass DriverManager straightconnect）。
> v0.5.60：insideexisthorsecrossallowdevice（Tomcat/Jetty 9.4+10/11）+ Agent afterpenetration playbook；process/connectionenumerationnotagainreceive 500 itemlimitfalse阴abilityaffect。
> v0.5.58：fullplatformwhite box+黑盒safefullself审conclusionfall档（exist储型 XSS 净transform / SSE onesecondaryability票according to / safefullresponsehead + CSP frame-ancestors compatiblesamesource iframe）、Playwright fullstation 22 pagegocheck；README versionand技术栈port径systemone，new Star History dynamic曲thread。
> v0.5.50：C2 Classic controlplatform（12 faceboard）+ Windows fullfaceboard适allocate + bypass antiviruspayload工journey（9 platform/AI multiplestate）+ backconnectaddresscoverage；C2 point挥 / Webshell splitstandaloneonelevelmodule。
> v0.5.23：release artifactandselfupdateassetfullfacemorename forang-*；onekeyupdatesolvepackagedoublenamecompatible（fronttowards forang、rollback artex）。

---

## ⭐ Star History

<p align="center">
  <a href="https://star-history.com/#F0ran9/forang&amp;Date">
    <img src="https://api.star-history.com/svg?repos=f0ran9%2Fforang&amp;type=Date" width="800" alt="FORANG Star History">
  </a>
</p>
<p align="center"><sub>imagetableby star-history.com real-timegenerate · clickcanviewinteractiveversion</sub></p>
