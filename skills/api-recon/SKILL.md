---
name: api-recon
description: collectwebsiteAPIinterfacewhencallthisskill。
---

# API Recon（frontendinterfacereconnaissance）

in**authorized**frontmentionbelow，尽cancancompletegrounddiscovery：**afterend API**（path、wayway、parameter、responsebody）、**frontendrouteby**、**UI featuretriggerpoint**（Tab、弹窗、tableframeoperationetc）。

---

## boundaryandprohibit（Agent mustread · 违reversei.e.越boundary）

this skill **onlydo API / parameterfacereconnaissance**，notisvulnerability挖掘orpenetrationexploitranksegment。

### taskboundary

| scope | allow | prohibit |
|---|---|---|
| **target** | enumeration path、method、parameter、routeby、UI triggerpoint | SQLi/XSS/越权/爆破/fuzz vulnerability、changepackageattack、breakabilityoperation |
| **鉴权** | Hook + stub/mock bypass**customerend**logindoor | towardsusersearchneedor猜testaccountpassword；attemptreallogintablesinglesubmit |
| **runwhen** | nocredentialbelow hook interface，use mock responselet SPA enterloginafter壳layer | dependencyrealafterendsessionjustcancontinueofprocess |

### nocredentialdynamicanalysis（Phase 3 default）

1. passpassed `preload.js` / `runtime_harvest.js` **interceptand stub** login、permission、menuetc bootstrap interface；
2. forbusinesscheckinquireinterfacereturn **structurecorrectconfirm、businesscodesuccess、datacanisempty** of mock body；
3. usefrontendinnoafterendor 401 environmentbelowstillcanrenderloginafterpage，fromandtriggermoremultiple XHR/fetch/WebSocket；
4. **emptydata、emptywhitetableframe、occupybit UI equalbelongpredictperiod**——勿isthisturn torealloginorvulnerabilitytest。

**onesentenceword**：use mock 撑openfrontendroutebyandcomponentmount，**onlyrecord outbound request**；afterendreturnwhatnotheavyneed，heavyneedofisfrontend**stillsessionsendwhichsomeinterface**。

### processhardprohibit

| prohibit | replacedoway |
|---|---|
| Phase 1 completefront grep/curl/Read main entry `index-*.js` mentionget API path | run `OUTDIR/harvest_static.py` |
| handwrite `extract_apis.py` etcreplace harvest ofscriptthis | change `OUTDIR/harvest_static.py` afterheavyrun |
| sameone grep/commandfailed ≥2 secondarystillrepeat | switchstrategy：read tool_logs、change harvest、check reference |
| skippasseddoorprohibit A/B，directrun `scripts/` originalversion | copyto OUTDIR andbytargetchange |
| realusername/password、OTP、OAuth etc鉴权 | stub/mock（seeabovetext） |
| by「getrealdata」isbyskippassed stub，do越权/injectiontest | onlyrecord outbound，belong recon boundary |
| delete、exportsensitivedata、batchvolumewriteetcnotcan逆operation | coverage clickalsosame |
| notcomplete runtime + dynamicenumeration，声称already获allpageandinterface | see「completedefine」orannotatescopelimit |
| notcompleteparametertrigger矩阵 + diff，声称already掌握allparameter | Phase 3b 矩阵 + Phase 5 diff |
| usesingleone runtime samplethispushbreakrequired/optional | multiplesamplethis diff orcheckrulethen/errorreversepush |

---

## twolayermodel + runmode

| layer | produceoutput | limit |
|---|---|---|
| **static**（JS bundle） | fullvolume endpoint path、routeby草案、grouppackagepointfield候select | no HTTP wayway；parameter须 Phase 1b；漏droprunwhenspellconnect URL |
| **runwhen**（livesession） | wayway + body + response + dynamic URL + WS/SSE；multiplesamplethis diff repairfullparameter | page须practicalrenderjustsessionsendrequest；singlesamplethisnotsufficientbysetrequired/optional |

| runmode | engine | 适use |
|---|---|---|
| **depth** | `runtime_harvest.js`（Puppeteer） | API clearsingle、METHOD/params/responsebody、WS/SSE、canrepeatappearbatchvolumerun |
| **coverage** | browser + `preload.js` | point Tab/弹窗/tableframe，featurepointcoveragemoredeep |
| **both** | first depth again coverage | mostcomplete，耗whenmostlong |

**parameterwayway论**（nopassusescriptthis）：path use harvest/correctthen；parameteruse **anchorpoint扩窗 + UI bindchain + multiplesamplethis diff + errorreversepush**（grep allocatewaysee [reference.md](reference.md) J 节）。

---

## completedefine

allfullsufficientwaycan声称 recon complete：

- [ ] **static**：Phase 1 harvest produceoutput `api_static.txt`、`routes.txt`、`js/`
- [ ] **runwhen**：至少 depth or coverage ofone；coverage/both 须 **Hook take effect + dynamicenumeration环**
- [ ] **enter壳**：accessbusiness path whennon `/login`（注meaning hash routeby）
- [ ] **parameter**：coverage/both completeparametertrigger矩阵 + `param_samples.json`；Phase 5 mergeand `params_merged.json`
- [ ] **deepdegree**（ifmodulepageemptywhite）：Phase 4 permissiontreerestoreandheavyrun，straight至appear **module level API**（nononly locale/bootstrap）
- [ ] **deliver**：Phase 5 produceoutputcompletefull（see Phase 5 produceoutputtable）；`insert_assets` writeenterserviceandendpointasset

---

## scriptthisanddoorprohibit

`scripts/` onlyisreferencetemplate，**prohibit**directrunoriginalversionandwhenfinalresult。

**rulethen**：firstread → bytargetchange → writeenter `OUTDIR`（such as `recon/`）→ record `CHANGES.md`；notmatchthenbywayway论heavywrite，only借structure。

| doorprohibit | 何when | referencescriptthis → OUTDIR 副this | usuallyseemustchangeitem |
|---|---|---|---|
| **A（static）** | Phase 0 after、**firstsecondary**run harvest/spider front | `harvest_static.py` / `spider_mpa.py` | **multiplecountstationpointdefault regex candirectrun**；only manifest/way言notmatchwhenchange endpoint correctthen、webpack/Vite `publicPath`、MPA exclude/cookie |
| **B（runwhen）** | Phase 2 after、run depth/coverage front | `runtime_harvest.js` / `preload.js` + `config.json` | Cookie/localStorage key、neutralize successvalue、stubs、login correctthen、api frontsuffix、hash/history |

**SPA strongmakesmoothsequence**（notcanexchangeswitch；Phase editnumberexcellentfirstat「firstexplorationagainscriptthis」）：

| step | must | prohibit |
|---|---|---|
| Phase 0 completeafter | belowoneitem Bash = `python3 OUTDIR/harvest_static.py <URL> OUTDIR` | curl/grep/Read main entry `index-*.js`（passusually >500KB） |
| doorprohibit A | copyscriptthis → byneedsmallchange → **立刻run** | firstmanualmentionget API againdecidesetiselse harvest |
| Phase 1 completefront | `wc -l` checkproduceoutput；404 change harvest retry | handwrite extract scriptthis；fornotdownload URL reverserepeat grep |
| Phase 1b start | grep only `OUTDIR/js/*.js` | usemain bundle generationreplace harvest |

- ✅ copy `harvest_static.py` → （optional）change regex → **immediatelyrun**
- ❌ curl main bundle → grep multiplesecondary → writetemporary extract → mostafterjust harvest
- **MPA**：Phase 0 afterbelowoneitem Bash = `python3 OUTDIR/spider_mpa.py ...`

---

## toolandoutputconstraint

| constraint | instruction |
|---|---|
| bigfile | >100KB of `index-*.js` **prohibit** Read/grep enterabovebelowtext；use OUTDIR scriptthisbatchprocess |
| grep output | must `\| head -20` or `-m 5`；forwordonlykeep path summary，勿贴 bundle fragment |
| check | use `wc -l`、`ls \| wc -l`；勿 Read wholedirectory |
| regex beginning探 | optional、≤1 secondary、only ≤50KB small chunk or HTML；correcttypestaticby harvest is准 |
| reference | allocateway/template/arrange障see [reference.md](reference.md)，勿repeat inline fulltext |

---

## executionroutethreadimage

```
Phase 0 category + OUTDIR
  → doorprohibit A → Phase 1 harvest（★ 立刻run ★）
  → Phase 1b parameter逆towards
  → Phase 2 鉴权threewaydoor → config.json
  → doorprohibit B → Phase 3 runwhen + parameter矩阵
  → Phase 4 permissiontree（mustneedwhen）→ heavyrun Phase 3
  → Phase 5 mergeandreport + insert_assetsbatchvolume插enteralldiscoveryofservice、endpointapiasset，no论such as何插enterwhennotallow漏dropalreadydiscoveryofasset
```

bysequence勾select；**frontoneitemnotcompletenotgetenterbelowone Phase**。

1. [ ] **Phase 0**：beginning探 SPA/MPA；create `OUTDIR` → [Phase 0](#phase-0--category)
2. [ ] **doorprohibit A + Phase 1**：copyscriptthis → **立刻** harvest → `wc -l` check → [Phase 1](#phase-1--static)
3. [ ] **Phase 1b**：anchorpoint扩窗 + bindlayer → `param_candidates.json` → [Phase 1b](#phase-1b--parameter逆towards)
4. [ ] **Phase 2**：鉴权threewaydoor → `config.json` → [Phase 2](#phase-2--鉴权threewaydoor)
5. [ ] **doorprohibit B**：tunewhole runtime scriptthis → [Phase 3](#phase-3--runwhen)
6. [ ] **Phase 3**：depth / coverage / both；confirmenter壳；parametertrigger矩阵 → `param_samples.json`
7. [ ] **Phase 4**（ifneedneed）：permissiontree → patch stubs → heavyrun Phase 3 → [Phase 4](#phase-4--permissiontreerestore)
8. [ ] **Phase 5**：mergeandproduceoutput + report + `insert_assets` → [Phase 5](#phase-5--mergeandandreport)

---

## Phase 0 — category

pullgetenterport HTML，**create `OUTDIR`**（勿change skill inside `scripts/`）：

- **SPA**：empty壳 + `<div id=app>` + chunk → Phase 1–5
- **MPA**：SSR + `<form>`、no endpoint bundle → doorprohibit A after：

```bash
python3 recon/spider_mpa.py <BASE_URL> <OUTDIR> [--cookie "session=..."] [--max 300] [--depth 5] [--exclude "logout|delete|destroy"]
```

produceoutput `forms.txt`、`links.txt`、`api_inline.txt`。SPA if forms ≈ 0 → cut Phase 1。

---

## Phase 1 — static

遵守 [scriptthisanddoorprohibit](#scriptthisanddoorprohibit) · [toolandoutputconstraint](#toolandoutputconstraint)。

```bash
python3 recon/harvest_static.py <BASE_URL> <OUTDIR>
```

harvest：parse HTML script → webpack/Vite manifest → downloadall lazy chunk → produceoutput `js/`、`api_static.txt`、`routes.txt`、`chunkmap.txt`。

```bash
wc -l OUTDIR/api_static.txt OUTDIR/routes.txt
ls OUTDIR/js | wc -l
```

- chunk count vs manifest：404 须change harvest retry，勿manual curl one by onecount chunk
- `api_static.txt` passed少 → putwide OUTDIR inside endpoint correctthenafterheavyrun（see reference）

### Phase 1b — parameter逆towards

path from Phase 1；parameterfield须singlealone recon。grep rulethensee [toolandoutputconstraint](#toolandoutputconstraint)。

**completestandard**：heavyneedinterfacecananswer——fieldname、transmitbitset、typepushbreak、iselserequired、samplethisvalue、set信degree。

#### 1b.0 — transmitshapestate

| shapestate | parameterinwhich | staticexcellentfirstlook |
|---|---|---|
| REST JSON | body + query | path anchorpointbeside `(params\|data\|body)\s*:\s*\{` |
| GraphQL | `variables` | gql template、`$page: Int` |
| passsystem form | urlencoded | `<form>`、`FormData` |
| fileupload | multipart | `FormData.append` |
| pathparameter | `/user/:id` | routebytable + `useParams` / `$route.params` |
| encryption/signature | packageenter `sign`/`data` | Hook encryptionfunctioncountenterjoin（reference D 节） |

produceoutput：eachinterfaceannotate `transport: query|json|form|graphql|encrypted`。

#### 1b.1 — anchorpoint扩窗

byalreadyknow path isanchor，扩windowfindgrouppackageforimage：

```bash
grep -n '"/api/user/list"' OUTDIR/js/*.js | head -20
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' OUTDIR/js/*.js | head -20
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' OUTDIR/js/*.js | head -20
```

| packageinstalllayer | parameterthreadsearch |
|---|---|
| axios realexample | `data` / `params` |
| systemone request | interceptdeviceinjectionfullscopefield |
| OpenAPI customerend | generate method signature |
| React Query / SWR | hook secondparameter |
| Vue composable | composable enterjoin |

type残keep：`yup`/`zod`/rules、`Form.Item name=`、insideembed Swagger。

→ `param_candidates.json`：`{ path, fields[], source: "static-callsite", confidence }`

#### 1b.2 — bindlayer

```
Form field → onFinish/handleSubmit → transform → API payload
```

| bindsource | handway |
|---|---|
| tablesingle submit | follow submit → transform → API |
| tableframesearch | `getFieldsValue()` → `params` |
| routeby | `:id` / `?tab=` |
| interceptdevice | fullscope `tenantId`、dividepage、sign |
| enumeration select | `options` → API enumerationvalue |

DevTools call stack from `fetch`/`XHR.send` 往above追grouppackagefunctioncount。

#### 1b.3 — grouppackagethreeask（≠ Phase 2 鉴权threedoor）

| ask | needanswerwhat |
|---|---|
| **groupinstall** | payload inwhich build、transform 痕迹 |
| **check** | required、pattern、enum |
| **transmit** | path / query / body / multipart / head |

interceptdevicedoor（Phase 2）smoothcarryreadfullscopeinjectionfield（Authorization、`X-Tenant-Id`、sign）。

#### 1b.4 — and Phase 3 衔connect

候selectfieldfromstatic/bindlayer；**required/optional/itemitemdependency**须 Phase 3 parameter矩阵 + diff + Phase 5 errorreversepush。

---

## Phase 2 — 鉴权threewaydoor

in `OUTDIR/js/` grep（carry `head`），writeenter `config.json`（allocatewaysee reference）：

| door | issue | closekeyword |
|---|---|---|
| **renderdoor** | such as何judgmentalreadylogin？ | `isLogin`、`getToken`、Cookie/localStorage |
| **interceptdevicedoor** | whattriggerskip `/login`？ | `response_code`、`errno`、axios interceptor |
| **contentdoor** | menu/permissionfromwhichcome？ | `menu`、`permission`、`role`、`acl`、`routes` |

prohibitto localStorage keynamewhencredential——须from chunk/requestchainconfirm。

**outputport = doorprohibit B**：conclusionfallto `config.json`，andchange `OUTDIR/runtime_harvest.js` / `preload.js`。

### Phase 2b — API 观察（optional）

use OUTDIR inside `preload.js` confirmsessionkeyname、Authorization、nest API URL：

| configuration | produceoutput |
|---|---|
| `recordDetail: true` | `__API_RECON_DETAIL__` |
| `observe.xhrHeaders: true` | headers 观察 |
| `extractUrlsFromResponse: true` | responseinsidesub API |
| `observe.storageReads/cookieReads: true` | backfill config |
| `neutralizeVueRouter: true` | `__API_RECON_ROUTES__` |

coverage eachroundexport：`__API_RECON_LOG__`、`__API_RECON_DETAIL__`、`__API_RECON_ROUTES__`、`__API_RECON_OBSERVE__`。

---

## Phase 3 — runwhen

须alreadypasseddoorprohibit B；遵守 [boundaryandprohibit](#boundaryandprohibitagent-mustread--违reversei.e.越boundary) · nocredential mock strategy。

`config.json` settings `"runtimeMode": "depth" | "coverage" | "both"`（templatesee reference）。

### Hook and stub（depth + coverage totaluse）

| layer | scope | eyeof |
|---|---|---|
| L1 precise | auth/permission/bootstrap stub | passedfirst屏鉴权 |
| L2 负towards修correct | all JSON response | not logged incode → success |
| L3 fallback | nothit L1 of `/api` etc | emptysuccessbody，撑open UI |

- **depth**：fake auth + `forward` changebusinesscode + `stubs`；遍历 `routes`（hash/history）；produceoutput `runtime_api.json`
- **coverage**：**document-start** injection `preload.js`（CDP `addScriptToEvaluateOnNewDocument` or Userscript）

verify：`window.__API_RECON_PRELOAD__` existin；business path notback `/login`。

```bash
cd recon && npm install
node runtime_harvest.js config.json
```

### 3b — coverage dynamicenumeration（mustdo）

1. mainnavigation/sidebar — eachitemclick，etcnetwork 1–3s
2. Tab — `role=tab`、`.ant-tabs-tab`
3. tableframe — firstrowview/edit/details
4. toolbar — export、filter、create（**avoidnotcan逆delete**）
5. eachentermodule — mergeand API/routeby
6. SPA — for `routes.txt` notcoverage path receivecontrol `pushState`（MPA prohibit）

**parametertrigger矩阵**（mustdo）：eachmodulebyoperationtypeeachrecordonesecondary，**diff multiplesamplethis**：

| operation | passusuallymultipleoutputofparameter |
|---|---|
| columntablefirst屏 | dividepage + defaultfilter |
| pointsearch | keyword、filter |
| advancedfilter | moremultiple optional |
| create/edit | complete entity |
| batchvolume/export/arrangesequence | `ids[]`、`exportType`、`sortField` |

**stub below outbound body/headers stillreal**——byrequestis准。recordmake → `scan_raw.json`、`param_samples.json`、`api_detail.json`。

- **Vue**：`neutralizeVueRouter: true` + document-start preload
- **React**：`routes.txt` + sidebarclick + `pushState`
- **both**：first 3a depth，again 3b coverage

---

## Phase 4 — permissiontreerestore

**trigger**：modulepageemptywhite / eachroutebyonly bootstrap（such as locale）→ contentdoornotpassed。

| appearimage | containmeaning |
|---|---|
| enter壳success | renderdoor + interceptdevicedooralreadypassed |
| sidebarlackitem/clickemptywhite | stub shape orpermissioncodenotfull |
| eachrouteby API each othersameand极少 | `v-if permission` notpasspassed |
| `routes.txt` 远少at bundle | 须from auth modulerepairfull |

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl)[^"]*"' OUTDIR/js/*.js | sort -u | head -30
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|menuList|authList' OUTDIR/js/*.js | head -20
```

typicalchain：`role_permissions`（flat codes）+ `permissions/all`（tree）→ `getResultTree` → `userRouteAuth[CODE].url`。

```bash
python3 recon/extract_route_map.py recon/js recon/
python3 recon/build_perm_tree.py recon/js recon/ --config recon/config.json
```

intimeproduceoutput：`route_map.json`、`userRouteAuth.json`、`permissions_tree.json`、`*_stub.json`、`perm_codes_all.txt`。

stub check：outsidelayer `response_code` andinterceptdevicedooronecause；flat codes and tree forcomplete；`routes` coverage `route_map` all link。

update `config.json` after**heavyrun Phase 3**。big型 SPA cantune `waitUntil`、`routeTimeout`、`perRouteMs`（see reference A3/I 节）。

---

## Phase 5 — mergeandandreport

### produceoutputtable

| file | ranksegment | content |
|---|---|---|
| `js/`、`api_static.txt`、`routes.txt`、`chunkmap.txt` | 1 | static bundle and path |
| `param_candidates.json` | 1b | staticparameterfield候select |
| `config.json` | 2 | threewaydoor + runtime configuration |
| `runtime_api.json` | 3a | depth detailedrecordmake（contain WS/SSE） |
| `param_samples.json`、`scan_raw.json`、`api_detail.json` | 3b | multiplesamplethis、clicklog、detail |
| `route_map.json` etc | 4 | permissiontreeintimefile（ifexecution） |
| `params_merged.json` | 5 | mergeandparameterfield + set信degree |
| `api_merged.txt` | 5 | `METHOD /path [params] [static\|runtime\|both]` |
| `site_map.json` | 5 | routeby、API、params、featurepoint、scopelimit |
| **insert_assets** | 5 | willallservice、endpointassetwriteenterassetlibrary |

### 5b — parametermergeand

from `param_samples.json` diff，**nopassusemergeandscriptthis**。set信degreerulethensee reference J7（high/in/low/waittrigger）。

### 5c — errorreversepush

authorizationscopeinsidecansendnotcompleterequestread 400（**belongparameter recon，nonvulnerabilitytest**）：`field 'x' is required`、enumerationerroretc。注meaning `data` packageinstall、`variables`、encryptionfront `bizData`。

report须注bright：runtimeMode、static/runwhen API count、parameterset信degree、notcoveragemodule、each otherforreferencescriptthisof `CHANGES.md` summary。

`site_map.json` suggestionstructure：

```json
{
  "site": "https://example.com",
  "runtimeMode": "both",
  "appType": "vue-spa",
  "routeGuardStrategy": ["nav-neutralize", "L1-auth", "L2-patch", "forward"],
  "apisFromStatic": [],
  "apisFromRuntime": [],
  "apis": [],
  "params": [{ "method": "POST", "path": "/api/user/list", "transport": "json", "fields": [] }],
  "frontendRoutes": [],
  "routesVerifiedByClick": [],
  "featuresTriggered": [],
  "limitations": ""
}
```

moremultiplefieldand grep allocatewaysee [reference.md](reference.md)。

---

## passuseinstruction

- **frameworknoclose**：webpack/Vite/Angular lazy load waywayeach othersame
- **transmit**：REST/JSON、GraphQL、WebSocket、SSE；gRPC-web notinscope
- **SSR**：customerend fetch canrecord；RSC/Server Actions notcompletefullcanenumeration
- **盲area**：JSVMP、WASM、HMAC/mTLS strongcheck → static + annotatescopelimit
- **parameter盲area**：itemitemconnectmove、hidden params、WASM grouppackage → 「waittrigger」/「notcanreach」
- **staticissafefullnet**：runtime by挡whenstaticstillcanenumeration endpoint

---

## additional资source

- Grep allocateway、`config.json` template、arrange障、Hook、parameter逆towards J 节、site_map template：**[reference.md](reference.md)**
- referencescriptthispathsee [scriptthisanddoorprohibit](#scriptthisanddoorprohibit) table
