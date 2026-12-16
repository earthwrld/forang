<div align="center">

# ARTEX

AI autonomous penetration testing system（Go afterend + Next.js frontend）


🌐 **in线 Demo**： [https://artex-demo.vercel.app/](https://artex-demo.vercel.app/)

</div>

---

## screenshotpreview

> complete交互see[in线 Demo](https://artex-demo.vercel.app/)。

| 仪tabledisk（total览 / Token 消耗 / livemoveflow） | taskcolumntable |
| :---: | :---: |
| ![仪tabledisk](screenshots/dashboard.png) | ![task](screenshots/tasks.png) |

| task · executionpassedjourney（session / toolcall） | exploration path |
| :---: | :---: |
| ![executionpassedjourney](screenshots/sessions.png) | ![exploration path](screenshots/graph.png) |

| discovery | asset |
| :---: | :---: |
| ![discovery](screenshots/findings.png) | ![asset](screenshots/assets.png) |

| assetcoverageimage（力guidetowardsclothscope · alreadytesthigh亮 · node折叠displayopen） |
| :---: |
| ![assetcoverageimage](screenshots/assets_test.png) |

| trafficrecordmake | personin环routeforword |
| :---: | :---: |
| ![traffic](screenshots/traffic.png) | ![forword](screenshots/chat.png) |

| Agent manage | LLM configuration |
| :---: | :---: |
| ![Agent](screenshots/agents.png) | ![LLM](screenshots/llm.png) |

| interceptapproval | afterendlog |
| :---: | :---: |
| ![intercept](screenshots/intercept.png) | ![log](screenshots/logs.png) |


---

## approvalrecorddetails

fullscope「approvalrecord」、taskinside「interceptapproval」andforwordinofapprovalcardequalsupportdisplayopenviewdetails。showstructurereference
[AegisHook of审批详情component](https://github.com/RuoJi6/AegisHook/blob/main/web/src/components/CallDetail.vue)，沿use ARTEX ofcomponentandmain题：


## assetsync（ScopeSentry）

supportfrom [ScopeSentry](https://github.com/Autumn-27/ScopeSentry) directsyncassetdata，免gorepeatcollect：

- in「**assetsync**」pagefill ScopeSentry ofaddressand API Key，connectenterdatasource；
- by**itemeye**or**task**维degreeselectneedsyncoftargetandassettype（domain / subdomain / IP / port / stationpoint / endpoint…）；
- onekeyimportandbycompanyassetscopereturnand，directenter ARTEX ofassetimagesupply agent explorationuseuse。

---

## safeinstall

> dependencydatabase **PostgreSQL**；explorationneedconfiguration **LLM**（`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`，alsocanin UI hereallocate）。

### wayone：onekeysafeinstallscriptthis（recommend）

```bash
git clone https://github.com/Autumn-27/ARTEX.git
cd ARTEX
./install.sh
```

scriptthissession：inspecttest / automaticsafeinstall Docker → letyouselect **① all Docker** or **② thisgroundcompilerun**：

- **① all Docker**：fillonecount Postgres password（canback车randommachine）→ automaticwrite `.env` → `docker compose up -d`。
- **② thisgroundrun**：selectdatabase（connectalreadyhave / use Docker startonecount）→ generate `config.json` → `go` compileinsideembedsingletwoentermake → start。

装好afteropen **http://localhost:8787**（firstsecondaryenter `/setup` settingsadminpassword）。

### waytwo：Docker Compose（manual）

```bash
git clone https://github.com/Autumn-27/ARTEX.git
cd ARTEX
cp .env.example .env          # fill POSTGRES_PASSWORD、optional ANTHROPIC_API_KEY
docker compose up -d          # pullget autumn27/artex image + postgres
# → http://localhost:8787
```

imagealreadycontainusuallyusetool（ripgrep/curl/vim/npm/nmap…）；`./skills` and `./data` bybindmountpersistenttransform。

远journey MCP caninsystemsettingsinselect `http`（Streamable HTTP）or `sse`（oldversion SSE）。
oldversion SSE servicepassusuallyuseuse `GET /sse` establisheventflow，againpasspassedservicereturnof
`/message?sessionId=...` receive JSON-RPC request；configurationwhenwill URL fillis `/sse`，requestheadby
`Authorization=Bearer <token>` fillwrite。

### waythree：downloadpredictcompiletwoentermake（Releases）

to [Releases](https://github.com/Autumn-27/ARTEX/releases) downloadforshouldplatformof zip，solvecompressaftergetto `artex` + `start.sh`（Windows is `start.bat`）+ `skills/` + `config.example.json`：

```bash
cp config.example.json config.json   # fill好 database connection
./start.sh                           # → http://localhost:8787
```

> pleaseuse `start.sh` / `start.bat` start，andnotisdirectrun `./artex`。itiscount守护scriptthis：journeysequenceexitoutputafterbyexitoutputcodedecidesetiselseheavynewpullstart，**pageaboveof[onekeyupdate](#wayonepageonekeyupdaterecommend)relyitcompleteswitchinstall**。directrun `./artex` whenupdatecompletethenwill notbypullstart了。
> afterplatformusually驻：`nohup ./start.sh >artex.log 2>&1 &`。

### wayfour：fromsource codecompilesingletwoentermake

```bash
# 1) frontendstaticexport
cd web && npm ci && npm run build:static && cd ..
# 2) 拷enterinsideembeddirectory
cp -r web/out server/webui/dist
# 3) compile（-tags embedui justinsideembedfrontend）
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### wayfive：constructbuildcrossplatform Release compresspackage

`build.sh` sessionfirstconstructbuildandembeddedfrontend，againuseuse Go linker removedebuginformation，andwillsendclothfilecompressis zip。Release modedefaultgenerate Linux amd64/arm64、macOS amd64/arm64 and Windows amd64 of zip package：

```bash
./build.sh --release
# artifact：dist/artex-0.3.3-*.zip
```

UPX selfsolvecompresstwoentermakecancanandsome Linux insidecore、虚拟transformenvironmentorsafefullstrategyincompatible，thereforedefaultnotenable。canuse `ARTEX_TARGETS` customtarget；confirmtargetrunenvironmentcompatiblewhen，canexplicitpassenter `--upx` enteronestep缩smalltwoentermake：

```bash
ARTEX_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
./build.sh --target linux/amd64 --upx
```

---

## updateupgradelevel

> upgradelevelonlyswitchjourneysequence、notmovedata：Postgres data卷 `pgdata`、`./data`（jwt.key / SQLite etc）、`./skills` allsessionkeep。**database迁moveno need tomanualexecution**——`artex` eachsecondarystartsession幂etcheavyrun `schema.sql`（contain `ADD COLUMN` / `CREATE INDEX IF NOT EXISTS`），i.e.“heavystarti.e.迁move”。upgradelevelfrontstillsuggestionfirstbackup `./data` anddatabase。

### wayone：pageonekeyupdate（recommend）

in **systemconfiguration** page（side边bar「systemconfiguration」→ `/system/settings`）of**versionandupdate**cardhere，canbydirectcheckandsafeinstallnewversion，no need tologinservicedevice。

point「update」after：downloadcurrentplatformofsendclothpackage → comparefor Release of `SHA256SUMS` → use `-h` 冒烟testnewtwoentermake → temporaryexistis `artex.new` → journeysequenceexitoutput，by `start.sh` / `start.bat` heavynewpullstartandcompleteswitchinstall。pagesessionautomaticetctonewversionabovethreadafterrefresh。

- **failedwill notkeepbelow坏journeysequence**：checkor冒烟notpasspassedthendiscardtemporaryexistitem、continueruncurrentversion；switchinstallafterofnewversionifcontinuous 3 secondarystartfailed，sessionautomaticrollbackto `artex.old`（failedofthatcountkeepdo `artex.failed` supplyarrangecheck）。
- **randomwhencanbackexit**：aboveoneversionkeepis `artex.old`，cardabovehave「rollbacktoaboveoneversion」。注meaningdatabasestructurewill notbackexit。
- **updatesessioninbreakcorrectinrunoftask**——updatei.e.heavystart，pleaseinempty闲whenenterrow。
- **opensendconstructbuildnottoupdate**：versionnumberis `dev` or `git describe` carryaftersuffixwhenprohibituse，avoidcorrecttypeversioncoveragedropthisgrounddebugoftwoentermake。
- **Docker belowonlyswitchjourneysequence、notswitchimage**：imagehereof playwright / nmap etctoolchainwill notfollow着upgradelevel，and `docker compose up -d` heavybuildallowdeviceaftersessionexitbackimageselfcarryofversion。needconnectimageonestartupgradelevelstillpleaseuse `docker compose pull artex && docker compose up -d artex`。
- access GitHub needneedproxywhen，insameonepageconfiguration**fullscopeproxy**i.e.can，updatechainroutesessiongoit。updateonlyfrom GitHub domaindownloadandstrongmake HTTPS。

### waytwo：onekeyupdatescriptthis

```bash
cd ARTEX
./update.sh
```

scriptthisfirstoptional `git pull` pullgetmostnewcode，againletyouselect **① Docker update** or **② thisgroundcompileupdate**（and `install.sh` forshould）：

- **① Docker**：canpointsettargetimage tag（back车沿use `.env` of `ARTEX_TAG`，default `latest`）→ `docker compose pull` → `docker compose up -d`（switchnewimageheavystarti.e.automatic迁move）。
- **② thisground**：heavybuildfrontendstaticartifact → heavynewcompile `./artex`（completeafterheavystartprocesstake effect）。

### waythree：Docker Compose（manual）

```bash
cd ARTEX
git pull                       # update compose / scriptthis（optional）
# pointsetversion：in .env set ARTEX_TAG=v0.2.0；notsetthenuse latest
docker compose pull artex
docker compose up -d artex     # switchnewimageheavystart → automatic迁move schema
docker image prune -f          # cleanoldimage（optional）
```

### wayfour：predictcompiletwoentermake（Releases）

to [Releases](https://github.com/Autumn-27/ARTEX/releases) downloadnewversion zip，stopdropoldprocessaftercoverage `artex` and `skills/`（keepyouof `config.json` and `data/`），heavystarti.e.can：

```bash
cp -r <solvecompressdirectory>/skills ./ && cp <solvecompressdirectory>/artex ./
./start.sh
```

### wayfive：fromsource codecompile

```bash
git pull
cd web && npm ci && npm run build:static && cd ..
cp -r web/out server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
# heavystart ./start.sh
```

---

## configuration

**database**（`config.json`，oruseenvironmentvariable `ARTEX_PG_DSN` coverage）：

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

**LLM**：`export ANTHROPIC_API_KEY=sk-...`（or `OPENAI_API_KEY`），alsocanin UI of「LLM configuration」pagefillwrite。
optional：`ARTEX_LLM_PROVIDER` / `ARTEX_LLM_MODEL` / `ARTEX_LLM_BASE_URL` / `ARTEX_LLM_PROXY`。

**andsend**：eachtaskof work agent countin「systemsettings」hereconfiguration（default 3）。

**usuallyuseparameter**：`./start.sh -addr :8787 -proxy :8788`（`-addr` frontend+API，`-proxy` trafficrecordmakeproxy）。startscriptthissessiontoparameteras is透passto `artex`。

### reverseproxydeploy（HTTPS / onlyopen 443）

frontendand API/SSE allbysameonecountafterendport（default `:8787`）mentionsupply，real-timelivemoveflowdefaultgo**samesource**address，therefore**no need toconfiguration `NEXT_PUBLIC_SSE_BASE`**，publicnetonlyopen 443、to 8787 keepinintraneti.e.can。

SSE islongconnection + holdcontinuepush，reversegeneration**mustclosebuffer**，elsethenbrowsedevicecanconnectaboveyetreceivenottoevent（tableappearislivemoveflowonestraightconvert圈）。Nginx showexample：

```nginx
server {
    listen 443 ssl;
    server_name your.domain.com;
    # ssl_certificate / ssl_certificate_key ...

    location / {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;

        # SSE closekeyitem：closebuffer、longtimeout、HTTP/1.1
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
}
```

> only when SSE needneedgoandpagenotsameofsource（such asstandalonesubdomain）when，justin**constructbuildperiod**settings `NEXT_PUBLIC_SSE_BASE`（thisvariablein `next build` whensolidtransformenterstaticpackage，allowdevicerunwhenagainsetinvalid）。

---



## opensend

### manualvulnerabilityretest

taskdetailsof「retest」page签candividepageselectthistaskofvulnerability、view历secondaryconclusionandevidence，andmanualinitiateretest。startafterkeepcurrentpage签，showconvert圈imagemarkand「retestin」；confirmfixedaftersyncupdatevulnerabilitystatus。

invulnerabilitycolumntableeachrowoperationareaclick「retest」，orinvulnerabilitydetailsof「vulnerabilityretest」regionclick「initiateretest」，fillwriteoptionaloffixedversion、testitemitemorlimit，systemsessioncreatestandaloneofretest Agent session，startafterkeepcurrentpage。columntableof平铺、bytaskdividegroupandassetviewimageequalsupportthisenterport；retestrunwhenshowconvert圈imagemarkand「retestin」，needneedviewwhenclickenterforshouldsession，endafterrestore「retest」。retestno need toheavynewstartoriginalscantask，conclusiondivideis「stillcanrepeatappear」「alreadyfixed」「unable toconfirm」，eachsecondaryofconclusion、evidenceandsessionchainconnectsaveinvulnerabilitydetailsin。

newversionafterendfirstsecondarystartsessionpredictsetcaneditof「vulnerabilityretest」（`retester`）Agent，canin Agent manageinconfigurationpromptword、LLM、runpredictcalculateandtool。defaultuseusethatbindof LLM，notbindthenuseusefullscopeactivateconfiguration。retestsessionsuccesscompleteandconclusionis「alreadyfixed」when，systemautomaticwillvulnerabilityplacesetstatuschangeis「alreadyfixed」；executionin、failed、stoppedorotherconclusionkeeporiginalstatus。originalevidenceandreport始终keep。alsocaninstatusbelowpullmenuinmanualselect「alreadyfixed」。sameonevulnerabilitycorrectinretestwhenrepeatusealreadyhavesession，stopped、failedorserviceheavystartaftercanheavynewinitiate。

thisversionhistoryrecordpasspassedvulnerabilitydetailsandsessionview，temporarynot纳entervulnerabilityreportexportortaskarchivepackage，alsonotautomaticrelationshiptrafficpackage。演showmodeonlygenerateclarifyannotateof模拟record，notrequestrealtarget。

### thisgroundrunandtest

```bash
./dev.sh    # afterend(:8787) + 流量代理(:8788) + frontend next dev(:5173) → http://localhost:5173
```

- afterend：`go run ./cmd/artex`（notcarry `-tags embedui` thennotinsideembedfrontend）
- frontend：`cd web && npm run dev`（`/api` reversegenerationtoafterend，carry热update）
- test：`go test ./...`
- Mock preview（noafterend）：`cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## system技术架construct

ARTEX isone套 **LLM 多 agent driverof自mainpenetrationsystem**：Go single体afterend（inside嵌 Next.js frontend）+ PostgreSQL，agent capabilityby [`norma`](https://github.com/Autumn-27/norma) SDK mentionsupply（`agentcore` / `tool` / `permission` / `harness` / `memory` / `transcript`）。coreis**doubleimage架construct**，byand围绕itoftwoitemselfmainabilitymechanism：**worker timepassedjourneylevelinformationexchangeswitch**and **planner multipleroundtotalenjoy todolist stablesetattack chainroute**。

### totalbodydividelayer

```mermaid
flowchart TB
  subgraph FE["frontend Next.js（go:embed insideembedsingletwoentermake）"]
    UI["仪tabledisk · task · asset · coverageimage · traffic · workemptytime · systemconfiguration"]
  end
  subgraph SRV["server（Go net/http）"]
    API["REST /api/*　JWT 鉴权　SSE"]
    ENG["engine tunedegree循环"]
    MGR["Manager　task/engine/store generatelifecycle"]
  end
  subgraph AG["agent（norma SDK）"]
    GO["goals　targetdividesolve + mentiongetscope"]
    PL["planner　planningone（onlyoneintentgenerateone）"]
    WK["worker　executionone ×N"]
    MA["mainagent　personin环route"]
  end
  subgraph DB["PostgreSQL"]
    AGRAPH["assetimage　assets / companies / task_scope"]
    EGRAPH["explorationimage　exploration_nodes / anchors / activity"]
  end
  subgraph SUB["支撑subsystem"]
    PROXY["trafficrecordproxy　MITM + CA keep痕"]
    GUARD["guard / intercept　toolapprovaldoor"]
    ENR["enrich　DNS / HTTP 异steprepairfull"]
    EXT["MCP · skills · memory · report"]
  end

  UI -->|HTTP| API
  API --> MGR --> ENG
  ENG --> PL
  ENG --> WK
  API --> MA
  API --> GO
  PL --> DB
  WK --> DB
  MA --> DB
  GO --> DB
  WK -->|"Bash / HTTP fulljourneykeep痕"| PROXY
  WK --> GUARD
  WK --> ENR
  PL -.-> EXT
  WK -.-> EXT
  MA -.-> EXT
```

| layer | 职责 |
| --- | --- |
| **frontend** | Next.js staticexport，`go:embed` insideembedentersingletwoentermake；canviewtransformtask/asset/exploration path/coverageimage，personin环routeforword |
| **server** | `net/http` routeby + JWT 鉴权 + SSE；`Manager` 托管task、engine、DB store ofgeneratelifecycle |
| **engine** | eachtaskonecount `plannerLoop` + N count worker goroutine；intentleadget、timeout/paused/drain |
| **agent** | goals / planner / worker / mainagent，`ToolSet` todoubleimage暴露become LLM tool |
| **db** | doubleimageof Postgres fallground（pgx）；schema random `go:embed` eachsecondarystart幂etcbuildtable |
| **支撑** | record型 MITM proxy、approvaldoor、异steprepairfull、MCP/技can/memory/report |

### doubleimage架construct：explorationimage + assetimage

systemto「**targetiswhat**」and「**testto了whatjourneydegree**」splitbecometwo张each other互standalone、又passpassedanchorpointeach otherconnectofimage：

- **assetimage（Asset Graph，fullscopetotalenjoy）**：crosstasksameoneportionofassettruevaluelibrary。nodeis `root_domain / subdomain / ip / service / app / endpoint`，returnbelongcompany；domain→subdomain→service→endpointoffathersubclose系andgoheavy key allbyjourneysequencecalculate，agent onlysubmitoriginalinformation。
- **explorationimage（Exploration Graph，eachtaskstandalone）**：onesecondarytaskof“thinkandpushenter”passedjourney。nodeis `goal（target）/ intent（intent）/ fact（fact）/ finding（vulnerability）/ hint（prompt）`，rely `spawns / derived_from / yields / proves` etc边connectbecome**血缘chain**，backanswer“whichcountdirectionsendgenerateselfwhichsomefact、produceoutput了what”。
- **twoimagerelyanchorpointeach otherconnect**：`exploration_anchors(node_id, asset_id)` tointent/fact/vulnerabilityanchorsettotoolbodyassetabove——atissincecanfrom“exploration direction”lookithitofiswhichsomeasset，alsocanfrom“certainasset”reversecheckitinthistaskbywhichsomeintenttestpassed、getoutputpassedwhichsomefact。thisalso支撑了**assettestcoveragedegree**and**assetcoverageimage**（scopeinsideasset + alreadytesthigh亮）。

```mermaid
flowchart LR
  subgraph EG["explorationimage（eachtaskstandalone · pushenterchain）"]
    direction TB
    G["goal target"]
    I1["intent intent A"]
    F1["fact fact"]
    I2["intent intent B"]
    FD["finding vulnerability"]
    G -->|spawns| I1
    I1 -->|yields| F1
    F1 -->|derived_from| I2
    I2 -->|proves| FD
  end
  subgraph AG["assetimage（fullscopetotalenjoy · truevaluelibrary）"]
    direction TB
    RD["root_domain"]
    SD["subdomain"]
    SV["service"]
    EP["endpoint"]
    RD --> SD --> SV --> EP
  end
  I1 -. anchor .-> SD
  F1 -. anchor .-> SV
  I2 -. anchor .-> EP
  FD -. anchor .-> EP
```

> divide工：**planner** readexplorationimagesituation、judgetarget、onlyinhavenotcoverageofnewdirectionwhensend**intent**enter frontier；**worker** lead**oneitemintent**、userealtoolexecution、tonewasset/fact/vulnerabilitywritebacktwoimageafteri.e.stop。assetimageistotalenjoyfact，explorationimageiseachtaskofpushenterchain。

### engineandintentgeneratelifecycle（onesecondaryexplorationof闭环）

engineis**eventdriver**of闭环：imageonechangethenawake planner，planner sendintent，worker leadintentexecutionandwriteback，writeback又triggerbelowoneround——straighttotargetbyproof（`prove_goal`）。

```mermaid
sequenceDiagram
  autonumber
  participant EV as imagechange debounce
  participant P as planner
  participant FR as frontier intentqueuecolumn
  participant W as worker
  participant PX as recordproxy
  participant DB as doubleimage + activity

  EV-->>P: awake
  P->>DB: readsituation(graph_overview predictget + coverage/scope)
  P->>FR: send 0..N countintent(carry asset_ids)
  Note over P,FR: bigmultiplecountawakesend 0 count——nonewdirectioni.e.end
  W->>FR: claimNext leadoneitemintent
  W->>DB: getintent asset_ids oforiginalassetdoisinitialinformation
  W->>PX: realtoolexecution(Kali / Bash / HTTP)
  PX-->>W: response(fulljourneykeep痕 + CA verify)
  W->>DB: writeback fact / asset / finding + eachstep activity
  DB-->>EV: imagechange
  EV-->>P: againsecondaryawake(闭环)
```

### worker timeofpassedjourneylevelinformationexchangeswitch

onesecondarydeepenterofexplorationhere，很multiplehavepricevalueof观察（certainerror、某segmentresponse、certainhideparameter）appearinonecount worker of**executionpassedjourney**in，yetnotmustbywritebecomecorrecttype fact。isavoidrepeat劳move、letchainrouteaboveof worker canstationin彼thisof肩膀above，worker possess**cross work searchpassedjourney**ofcapability：

- `search_all_worker_traces(q)`：in**thistaskother work ofexecutionpassedjourney**herebyclosekeycharactersearch（automaticexcludeselfselfthisitemintentofstep），hititemcarry `intent_id`；
- `list_worker_traces` / `get_worker_trace(intent_id, step_ids=[…])`：firstlookhavewhichsome work runpassed，againgetcertain work toolbodyhow manystepofcompletecontentdo细节exchangeswitch。

thissamplei.e.便explorationimageabovestillnoforshouldof fact，aftercontinue worker alsocanrepeatuse他personpassedjourneyinof观察——**informationin worker betweenby“executionpassedjourney”is粒degreeflowmove**，andboundarynotchange（each worker stillonlydoselfselfleadtoofthatitemintent）。

```mermaid
flowchart LR
  WA["worker A（intent #12）"] -->|"eachstep activity"| ACT[("explorationimage · activity passedjourneylibrary")]
  WB["worker B（intent #34）"] -->|"eachstep activity"| ACT
  WC["worker C（intent #56）"] ==>|"1) search_all_worker_traces(q)"| ACT
  ACT ==>|"2) hit A/B ofstep（excludeselfself）"| WC
  WC ==>|"3) get_worker_trace(id, step_ids)"| ACT
  ACT ==>|"4) returncompletepassedjourneycontent"| WC
```

### planner multipleroundtotalenjoy todolist → stablesetofattack chainroute

realattack chain往往is**havefrontafterdependencyofmultiplestepsequencecolumn**（such as：discoveryinjectionpoint → gettocredential → 横towards → privilege escalation），onesecondaryabilitytothissomeandrowsendbelowgoonlysession乱set。planner thereforeholdhaveoneportion**bytaskkeep、crossawaketotalenjoyofplanningwait办（todolist）**：

- planner iseventdriverof——imageonechangethenbyawake，but**eachsecondaryawakeisfullnewsession**；totalenjoyof todolist letittooneitemstringrowexploitchain**recordonesecondary**、然afterinaftercontinuemultipleroundhere**bydependencygraduallysendintent**，andnotistowholeitemchaininoneroundhereallfrontsetdisplayopen；
- eachroundonlyfor「frontsetstepcompleted、thatdependencyof fact already exists」ofbelowonestepsendintent，andrandomenterdisplayupdateclearsingle（toalreadyby fact fullsufficientofstepmarkcomplete）。

```mermaid
flowchart TB
  subgraph TODO["totalenjoy todolist（bytaskkeep · crossawakeusually驻）"]
    direction LR
    T1["1 injectionpoint　[completed]"]
    T2["2 getcredential　[enterrowin]"]
    T3["3 横towards　[waitfrontset]"]
    T4["4 privilege escalation　[waitfrontset]"]
    T1 -.frontsetfullsufficient.-> T2 -.-> T3 -.-> T4
  end
  R1["th 1 roundawake　sendintent①"] --> T1
  R2["th 2 round（①produceoutput fact）　sendintent②"] --> T2
  R3["th 3 round（②produceoutput fact）　sendintent③"] --> T3
```

atisattack chainin“eventdriver + nostatussession”ofenvironmentbelowstill**stablesetpushenter、notrepeat、notwrongsequence**——thisis ARTEX canselfmaingocompletemultiplestepexploitchainofclosekey。

---
## reference

https://github.com/oritera/Cairn


## 许canand免责declaration

### opensourceprotocol

thisitemeye采use **GNU Affero General Public License v3.0（AGPL-3.0）** authorization，completeitem款see仓libraryrootdirectoryof [LICENSE](LICENSE) file。

thismeaning味着anypersonallcanbyselfbyuseuse、modifyanddividesendthisitemeye，but**衍generatedo品mustsamesampleby AGPL-3.0 opensource**；specialground，**ifyoumodifythisitemeyeandpasspassednetwork（such asdeployisinthreadservice）towardsusermentionsupply，alsomusttowardsthissomeuserpublicopenforshouldofcompletesource code**。

> ⚠️ **heavyneedprompt**：opensourceprotocolthisbodynotlimit软itemofuseuseuse途。bybelowof「useuselimit」and「免责declaration」isdooneforuseuseoneofforeheadoutsideagreementand郑heavydeclaration，please务must遵守。

**ARTEX onlysupplycountperson学习、code研究andthisground技术verifyuseuse，notgetuseatforanythreadabovesystemorwebsiteinitiatepracticaltest。**

### allowuseusescope

- onlycanuseat**阅read、学习and研究thisitemeyesource code**，byandin**thisground隔离environment**inenterrow技术originalmanageverify；
- 适useatcountperson学习、学术研究、code审阅etcnonattackabilityuse途。

### prohibit事item

- **strictprohibituseusethistoolforanywebsite、threadaboveserviceorconnectnetsysteminitiatescan、probe、exploitorattack**（no论iselse获getauthorization、iselseisselfhaveasset）；
- strictprohibitwillthistooluseatanypracticalofpenetration testing、attack and defenseadversarialorgenerateproduceenvironment；
- strictprohibitwillthistooluseatnonwayenter侵、data窃get、勒search、rejectserviceoranybreakability、犯罪abilitylivemove；
- strictprohibitexploitthistoolfrom事违reverseplacein国家/groundareawaylawwayruleofrowis。

### mergerule责任

useuseone须selfrow遵守placein国家/groundareaaboutnetworksafefull、dataprotectandcalculatemachine犯罪ofallwaylawwayrule（inin国big陆includebutnotlimitat《networksafefullway》《datasafefullway》《countpersoninformationprotectway》andeach otherclose司wayexplain）。**becauseuseusethistoolgenerateofonecutwaylaw责任andafterresult，equalbyuseuseoneselfrow承担。**

### 免责declaration

thisitemeyeby“appear状（AS IS）”mentionsupply，notattachcarryanybrightshowor默showof担保。dooneand贡献onenotforuseusethistool（no论useusewayiselsegetwhen）placeguidecauseofanydirectorindirect损lose、dataloselose、system损坏orwaylaw纠纷承担责任。**download、safeinstalloruseusethisitemeye，i.e.tableshowyoualready阅read、understandandsamemeaningabove述allitem款。**
