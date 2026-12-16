# api-recon — referencemanual

Grep allocateway、`config.json` templateandarrange障。all grep 针for `js/` directoryexecution。bundle singlerowwhencanfirst `js-beautify` or `sed 's/}/}\n/g'`，passusuallycarryabovebelowtextwindowof raw grep i.e.can。

## scriptthisinstruction

`scripts/` insideallfileequalis**referencetemplate**，executionfrontmustbytargetstationpointtunewhole。typicalchangemovepoint：

| scriptthis | usuallyseeneedtunewholeitem |
|---|---|
| `harvest_static.py` | endpoint correctthen、webpack/Vite manifest parse、微frontend publicPath、retry/andsend |
| `runtime_harvest.js` | neutralize fieldnameandsuccessvalue、stub matchrulethenand body structure、routes source、WS recordmake、`waitUntil`/`routeTimeout`/`proxy` |
| `preload.js` | `loginPathRe`、L1 stubs、`neutralize.fields`、`apiPattern`、iselseenable L3、`recordDetail`、`observe.*`、`neutralizeVueRouter` |
| `spider_mpa.py` | `--exclude` breakabilitychainconnect、cookie、depth/max、samedomainpassedfilter |
| `extract_route_map.py` | `routeMap` / `routeLink` correctthen、KEY lifenamemode |
| `build_perm_tree.py` | `userRouteAuth` parse、`ROOTS`/`PREFIX_PARENT` layerlevelstartsendtype、stub outsidelayerfieldname |
| `config.json` | byaboveallstationpoint专belongparameterofsystemoneenterport |

tunewholeafteroffilesuggestionputintaskworkdirectory（such as `recon/`），reportin注brighteach otherforreferencescriptthisoftoolbodychangemove。

---

## A. 逆towardsthreewaydoor

### A1. renderdoor — 「such as何judgmentalreadylogin？」

```bash
grep -rhoaE '.{0,40}(isLogin|isAuthenticated|loggedIn|hasLogin|requireAuth)\b.{0,80}' js | head
grep -rhoaE 'function (getUser|getToken|getAuth)[0-9]?\([^)]*\)\{.{0,200}' js | head
grep -rhoaE '(localStorage|sessionStorage)\.getItem\("[^"]+"\)' js | sort -u
grep -rhoaE '(Cookies?|cookie)\.(get|load)\("[^"]+"\)' js | sort -u
grep -rhoaE '\batob\(|JSON\.parse\(|jwt|decode' js | head
```

findchainroute `isLogin = f(getUser())` → `getUser = decode(storage.read(KEY))`，confirm **exist储key**、**allowdevice**（Cookie vs localStorage）、**encoding**：

| encoding | config fakebuildway |
|---|---|
| brighttextcharacterstring / `"1"` / token | `"value": "anything-truthy"` |
| `JSON.parse(x)` | `"value": "json:{\"id\":1,\"username\":\"admin\"}"` |
| `JSON.parse(atob(x))` | `"value": "b64json:{\"id\":1,\"username\":\"admin\"}"` |
| JWT | nosignature/`alg:none` JWT，or bundle insidekeysignature |
| encryption（SM2/AES/RSA） | findhardencodingkey；renderdooronlyneedcansolvecode blob whencan forge；elsethenstaticfallback |

→ writeenter `cookies` / `localStorage`。

### A2. interceptdevicedoor — 「whattriggerskip /login？」

```bash
grep -rhoaE '.{0,60}(interceptors\.response|axios|request\.use).{0,120}' js | head
grep -rhoaE '.{0,40}(response_code|errcode|errno|\bcode\b|\bret\b|\bstatus\b)\s*[=!]==?\s*[\-0-9]{1,4}.{0,60}' js | head -20
grep -rhoaE '.{0,40}(not logged in|pleaseheavynewlogin|loginalreadyexpired|unauthorized|logininvalid|authorization|token.{0,10}invalid).{0,40}' js | head
grep -rhoaE '.{0,30}(location\.href|router\.(push|replace)|navigate)\([^)]*login[^)]*\)' js | head
```

confirm：**fieldname**、**successvalue**（passusually `0` or `200`）、**triggerskipconvertoffailedvalue**。use junk session verify：

```bash
curl -sk -X POST -H 'Cookie: <fakekey>=junk' https://target/api/<protected> -d '{}' -H 'Content-Type: application/json'
```

→ writeenter `neutralize.fields` + `neutralize.success`。

### A3. contentdoor — 「menu/permissionfromwhichcome？」

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl|resource|nav)[^"]*"' js | sort -u
grep -rhoaE '.{0,30}(menus|permissions|menuList|routeList|authList|role_permissions)\b.{0,120}' js | head
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|hasPermission|checkAuth' js | head
grep -rhoaE '([A-Z_][A-Z0-9_]*):\{name:"[^"]*",link:"/[^"]+"\}' js | head
```

**twolayerdata**（usuallyseeenterpriseafterplatform）：

| API | typical payload | 消费way |
|---|---|---|
| `.../role_permissions` | `{ permissions: string[], role_type }` | routeby守卫、buttonlevel ACL |
| `.../permissions/all` | `tree[{ code, position, children }]` | sidebarmenurender |
| bundle inside `userRouteAuth` | `{ CODE: { url, name? } }` | code → frontend path |
| bundle inside `routeMap` | `{ KEY: { name, link } }` | do notnameparse（webpack `o.DASHBOARD`） |

read消费waycodeconfirm：`getResultTree(tree, permissions)` such as何passedfilter、`v-if` / `hasAuth(code)` checkwhichcountfield。

**manual forge**（smallstationpoint）：constructbuild permissive payload → `stubs`。

**completepermissiontreerestore**（bigstationpoint，sidebar/submodulestillemptywhite）：see **I 节**。

---

## B. config.json template

```json
{
  "baseUrl": "https://target/",
  "runtimeMode": "both",
  "chromium": "/usr/bin/chromium",

  "cookies": [
    { "name": "auth", "value": "b64json:{\"id\":1,\"username\":\"admin\",\"role\":\"admin\",\"func\":{},\"permissions\":[\"*\"]}" }
  ],
  "localStorage": { "token": "faketoken", "isLogin": "1" },

  "neutralize": {
    "fields": ["response_code", "code", "errno", "ret", "status"],
    "success": 0,
    "flags": { "success": true, "message": "ok" }
  },
  "forward": true,
  "loginUrlPattern": "/login",
  "apiPattern": "/api/|/rest/|/graphql",

  "mockTier": "L1+L2",
  "recordDetail": true,
  "observe": {
    "storageReads": false,
    "cookieReads": false,
    "xhrHeaders": true
  },
  "neutralizeVueRouter": true,
  "stubs": [
    {
      "match": "permissions/all|/menu|role_permissions",
      "body": {
        "response_code": 0, "code": 0,
        "data": {
          "permissions": ["*"],
          "menus": [
            { "name": "dashboard", "path": "/dashboard", "show": true, "children": [] },
            { "name": "alert", "path": "/alert", "show": true, "children": [] }
          ]
        }
      }
    }
  ],

  "explore": {
    "clickTabs": true,
    "clickTables": true,
    "pushStateFallback": true,
    "maxMenuItems": 50
  },

  "routes": ["/dashboard", "/alert", "/asset", "/device", "/report", "/config", "/system"],
  "waitMs": 1500, "perRouteMs": 900, "headless": true,
  "waitUntil": "domcontentloaded",
  "routeTimeout": 12000,
  "proxy": "",

  "captureResponses": true, "recordWs": true, "respMax": 600
}
```

fieldinstruction：
- `runtimeMode`：`depth`（Puppeteer）、`coverage`（browser MCP）、`both`
- `cookies[].value` frontsuffix：`b64json:` → base64(JSON)；`json:` → original JSON；nofrontsuffix → characterfacevolume
- `forward: true` convertsendrealrequestandchangewritecodefield；`false` completefull离thread stub
- `mockTier`：coverage mode preload enablelayerlevel，such as `L1+L2`、`L1+L2+L3`
- `routes` from `routes.txt`；forge menuafter harness automaticappend `<a href>`
- `captureResponses` / `recordWs` only depth modevalid
- `waitUntil`：big型 SPA use `domcontentloaded`，avoid `networkidle2` hangstart
- `routeTimeout`：singlerouteby `page.goto` timeout（毫second）
- `proxy`：Puppeteer `--proxy-server`；alsocanset `HTTP_PROXY` / `HTTPS_PROXY`

### B1. double stub template（role_permissions + permissions/all）

```json
"stubs": [
  {
    "match": "role_permissions",
    "body": {
      "response_code": 0,
      "data": {
        "permissions": ["MONITOR", "MONITOR_ALERT", "THREAT", "ASSETS_RISK"],
        "role_type": "SUPER_ADMIN"
      }
    }
  },
  {
    "match": "permissions/all",
    "body": {
      "response_code": 0,
      "data": [
        {
          "code": "MONITOR",
          "position": 1,
          "children": [
            { "code": "MONITOR_ALERT", "position": 1, "children": [] }
          ]
        }
      ]
    }
  }
]
```

outsidelayerfieldname（`response_code` / `code` / `data`）须and A2 interceptdevicedooronecause；`permissions` 须coverage tree inall leaf code。

---

## C. coverage mode：preload configuration

edit `scripts/preload.js` topdepartment `CONFIG` forimage，orpasspassed CDP injectionfrontreplaceswitch：

```javascript
const CONFIG = {
  loginPathRe: /\/(login|signin)(\/|$|\?)/i,
  mockTier: 'L1+L2',
  forward: true,
  recordDetail: true,
  extractUrlsFromResponse: true,
  neutralizeVueRouter: true,
  observe: { storageReads: false, cookieReads: false, xhrHeaders: true },
  neutralize: { fields: ['response_code', 'code'], success: 0 },
  stubs: [ /* same config.json stubs */ ],
  apiPattern: /\/(api|apis|v\d+|dev|internal|graphql)\//i,
};
```

verify：`window.__API_RECON_PRELOAD__ === true` and pathname stableset。

exportrecordmakeresult：

```javascript
JSON.stringify({
  apis: [...window.__API_RECON_LOG__],
  detail: window.__API_RECON_DETAIL__,
  routes: [...(window.__API_RECON_ROUTES__ || [])],
  observe: window.__API_RECON_OBSERVE__,
}, null, 2)
```

---

## D. preload / runtime Hook capability

preload（coverage）and runtime_harvest（depth）built-inofbrowsedevice Hook capabilityandcoveragescope：

| Hook capability | for API discoveryofpricevalue | coverage |
|---|---|---|
| Hook fetch / XHR.open | recordrequest URL/wayway | ✅ `recordDetail` + `__API_RECON_LOG__` |
| Hook XHR.setRequestHeader | discovery Authorization etchead | ✅ `observe.xhrHeaders` |
| Hook localStorage/cookie read | confirmsessionkeyname | ⚠️ optional `observe.storageReads/cookieReads` |
| Vue getrouteby | repairfull frontendRoutes | ✅ `__API_RECON_ROUTES__`（alreadyloadrouteby） |
| Vue routeby守卫inand / loginskipconvert阻break | 撑openmoduletrigger API | ✅ `neutralizeVueRouter` + nativeskipconvertinand |
| React getrouteby | repairrouteby | ⚠️ static + click；no专use Hook |
| pageskipconvert阻break（login path） | keeppageanalysis | ⚠️ only阻breaklogin path，avoid挡businessnavigation |
| Hook encryptionlibrary（CryptoJS/SM etc） | encryptionparameter → brighttext API body | ❌ 须manual Hook encryptionfunctioncountenterjoin；conclusionwrite config |
| reversedebug bypass | elsethen runtime recordnotto API | ❌ 须manualprocess；staticstillcanuse |

---

## E. Endpoint mentiongetcorrectthen（staticpassed少when）

in `harvest_static.py` of `extract_endpoints` putwide，ormanual：

```bash
grep -rhoaE '"/[a-z][A-Za-z0-9_/\-]{3,}"' js | sort -u
grep -rhoaE '/api/[a-zA-Z0-9_./-]+' js | sort -u
```

---

## F. arrange障

| appearimage | reason → process |
|---|---|
| static API 很少 | endpoint way言notmatch → putwidecorrectthen（D 节） |
| chunk count ≪ manifest | CSS-only ornotdeploy chunk；404 alreadyretry |
| runtime stillshowloginpage | renderdoorerror → repeatcheck A1：keyname、allowdevice、encoding、domain |
| enter壳butmoduleemptywhite | contentdoor → forge menu（A3）；`routes` path cancannotfor |
| eachroutebyonlyhave bootstrap/locale | permissioncodenotfull → I 节permissiontreerestore；check `role_permissions` + `permissions/all` double stub |
| sidebarhaveitembutsubpageemptywhite | tree lack intermediate nodeor code and `userRouteAuth` notonecause |
| each API allskiplogin | interceptdevicedoor → confirm `neutralize`；nestfieldneedextension walk 逻辑 |
| WS 帧is 0 | needuserinteractiveafterjust subscribe；addlong `perRouteMs` |
| responsebodyempty | only `forward: true` whenhaverealresponse |
| Chromium lacklose | safeinstall chromium orsettings `config.chromium` / `CHROMIUM` |
| Mock 很multiplestillbacklogin | Hook 太晚orlack `location.href` setter → document-start + preload |
| columntablefullempty | L3 emptycountgroupcorrectusually；continuepoint Tab/settings/details |
| mistaketo Redux action whenrouteby | passedfiltercontain get/set/change/clear/toggle/upload ofinsidedepartment path |
| Vue stillskiplogin | preload non document-start → changeinjectionwhenmachine；or `neutralizeVueRouter: false` whenmanualclear守卫 |
| responseherehave URL butnotenter log | open `extractUrlsFromResponse`；orfrom `__API_RECON_DETAIL__` manualmentionget |
| unknown Authorization headname | open `observe.xhrHeaders` or DevTools viewrequesthead |
| runtime 极慢 / timeout | change `waitUntil: domcontentloaded`；lower `routeTimeout`；勿use `networkidle2` |
| proxyconnection failed | check `proxy` / environmentvariable；Puppeteer and curl proxyportonecause |

---

## G. hardened target

serviceendgraduallychecksession（notcan forge ofsignature cookie、serviceendrenderandnotcan stub ofmenu）when，runtime sessionin shell place卡住。predictperiodrowis：

- **staticenoughdo endpoint enumeration** — module path incodehere
- ifauthorizationallow，use**realsession**runsameone harness：`forward: true`、no need to neutralize，捕获real methods/params/responses

---

## H. singlesecondarytaskclearsingle

1. confirmauthorizationscope
2. **阅read** `scripts/harvest_static.py` → bytargettunewhole → run → 审 `api_static.txt`、`routes.txt`
3. **Phase 1b**：path anchorpoint扩窗 + bindlayer → `param_candidates.json`（J 节）
4. 逆towards A1/A2/A3 → writestationpoint专belong `config.json`
5. **阅readandtunewhole** `runtime_harvest.js` / `preload.js` afteragainexecution
6. `runtimeMode=depth`：`npm install` → runtunewholeafterof harvest scriptthis
7. `runtimeMode=coverage/both`：document-start injectiontunewholeafterof preload → browser MCP dynamicenumeration + **parametertrigger矩阵**
8. modulenotrender → **I 节permissiontreerestore** → patch stubs → heavyrun
9. parametermultiplesamplethis diff + errorreversepush → `params_merged.json`
10. mergeand → `site_map.json` + `api_merged.txt`，诚realannotatecoverage、lackportandscriptthischangemovepoint

---

## I. permissiontreerestore（Phase 4 deeptransform）

when forge 简single `menus: [{ path, show: true }]` invalid、submodulestillnot mount whenuseuse。

### I1. setbit auth module

```bash
grep -l 'userRouteAuth' js/*.js
grep -l 'routeMap\|routeLink' js/*.js
grep -rhoaE 'getResultTree|role_permissions|permissions/all' js | head
```

record：**permission API path**、**responsefieldname**、**消费 chunk filename**。

### I2. mentionget routeMap

```bash
python3 scripts/extract_route_map.py recon/js recon/
# produceoutput recon/route_map.json
```

if `[!] no routeMap pattern found`：putwide `extract_route_map.py` incorrectthen，ormanual grep：

```bash
grep -rhoaE '([A-Z_][A-Z0-9_]*):\{name:"[^"]*",link:"/[^"]+"\}' js | head -20
```

### I3. constructbuildpermissiontree + stub

```bash
python3 scripts/build_perm_tree.py recon/js recon/ --config recon/config.json
```

scriptthis逻辑：
1. parse `userRouteAuth={MONITOR:{url:...},...}`（contain webpack do notname `He=o.DASHBOARD`）
2. use `route_map.json` parse alias → real path
3. by code frontsuffixpushbreak parent（`MONITOR_ALERT` → `MONITOR`）
4. output `permissions_tree.json`、`permissions_all_stub.json`、`role_permissions_stub.json`
5. `--config` whenautomaticwriteenter `config.json` of `stubs` andextension `routes`

**bytargettunewhole**（inscriptthistopdepartment）：
- `DEFAULT_ROOTS`：toplevelmodule code columntable
- `DEFAULT_PREFIX_PARENT`：`PREFIX_` → parent 映射
- `DEFAULT_EXTRA_PARENT`：nonfrontsuffixclose系of orphan node

### I4. check stub onecauseability

```bash
# permissions countvolumeshould ≈ userRouteAuth entrycount
wc -l recon/perm_codes_all.txt
# routes shouldcoverage route_map all link
python3 -c "import json; m=json.load(open('recon/route_map.json')); r=set(json.load(open('recon/config.json'))['routes']); print('missing', [v['link'] for v in m.values() if v['link'] not in r])"
```

### I5. heavyrun runtime andforcompare

```bash
node recon/runtime_harvest.js recon/config.json
# forcompare forge frontafter runtime_api.json itemcount；check /attack、/asset etciselseappearmodule API
```

| forge front | forge after（success） |
|---|---|
| eachroutebyeach othersame 3–5 item bootstrap | notsameroutebytriggernotsame module API |
| only `/api/locale/language` | appear `/api/web/...` module endpoint |
| `routes.txt` countbitrouteby | `routes` 80–110+ from route_map |

### I6. stillfailedwhen

- **coverage mode**：clicksidebar + Tab，permission gating cancanininteractiveafterjustrequest
- **stub field**：forcomparereal API（curl + real session）and stub of nesting
- **foreheadoutside守卫**：grep `hasPermission|checkRole|func.` etcbuttonlevelcheck，extension `role_permissions.permissions`
- **staticfallback**：module API path stillin `api_static.txt`，runtime onlyrepair METHOD/body；parameterkeep `param_candidates.json` + alreadyrecordsamplethis

---

## J. parameter逆towards（Phase 1b / 5b / 5c）

**wayway论，nonpassusescriptthis。** find path usecorrectthen；findparameteruseanchorpoint扩窗 + UI bindchain + multiplesamplethis diff + errorreversepush。

### J1. anchorpoint扩窗 — from path findgrouppackageforimage

```bash
# by Phase 1 alreadyknow path isanchor
grep -n '"/api/user/list"' js/*.js
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' js | head
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' js | head
grep -rhoaE '(get|post|put|delete|patch)\([^,]+,\s*\{' js | head
```

### J2. packageinstalllayerandtransmitshapestate

```bash
# axios / systemone request
grep -rhoaE '(axios|request)\.(get|post|put|delete|patch)\(' js | head
grep -rhoaE 'interceptors\.(request|response)' js | head

# GraphQL
grep -rhoaE '(query|mutation)\s+\w+|gql`|graphql\(' js | head
grep -rhoaE '\$[a-zA-Z_]+\s*:\s*(Int|String|Boolean|\[)' js | head

# FormData / multipart
grep -rhoaE 'FormData|\.append\(' js | head

# pathparameter
grep -rhoaE 'path:\s*"/[^"]*:[^"]+"' js | head
grep -rhoaE 'useParams|route\.params|\$route\.params' js | head
```

### J3. checkdoor — required / format / enumeration

```bash
grep -rhoaE '(required|message|pattern|enum|validator)\s*:' js | head
grep -rhoaE 'yup\.|zod\.|async-validator|Form\.Item|a-form-item|el-form-item' js | head
grep -rhoaE 'rules\s*:\s*\[|name:\s*["\'][a-zA-Z_]+["\']' js | head
grep -rhoaE 'label.*value|options\s*:\s*\[' js | head
```

### J4. bindlayer — tablesingle → API

```bash
grep -rhoaE 'onFinish|handleSubmit|getFieldsValue|validateFields' js | head
grep -rhoaE '(pick|omit|transform|dayjs|moment)\(' js | head
```

runtime repairbit：DevTools → Network → request → **initiatejourneysequence**（call stack）from `fetch`/`send` 往above追grouppackagefunctioncount。

### J5. encryptionparameter

```bash
grep -rhoaE 'encrypt|decrypt|sign|CryptoJS|sm2|sm3|sm4|RSA|AES' js | head
```

**勿insecrettextabove猜field** — Hook encryptionfunctioncount**enterjoin**，inencryptionfrontrecord plaintext payload；conclusionwrite `config.json` / `param_candidates.json`。

### J6. parametertrigger矩阵（Phase 3 mustdo）

foreachmodulebyoperationeachrecordonesecondary，diff request body/query：

| operation | close注 |
|---|---|
| columntablefirst屏 | dividepagedefaultvalue |
| search | keyword、filters |
| advancedfilter | optional field |
| create/edit | complete entity |
| batchvolume/export | `ids[]`、`exportType` |
| arrangesequence/翻page | `sortField`、`order` |

produceoutput `param_samples.json`：`[{ "path", "method", "action": "search", "body", "query", "headers" }]`

### J7. set信degreerulethen

| set信degree | itemitem |
|---|---|
| **high** | static callsite + runtime ≥2 samplethisonecause |
| **in** | onlystatic，oronly 1 secondary runtime |
| **low** | response/errorreversepush，nottwosecondaryverify |
| **waittrigger** | staticalreadyknowfield，UI/permissionnotrunto |

### J8. scenario快allocate

| scenario | smoothsequence |
|---|---|
| REST columntablepage | J1 grouppackageforimage → J6 foursecondary diff → J3 rules |
| create/edittablesingle | J3 Form name → J4 submit chain → runtime submit + 故meaningkeepemptylook 400 |
| GraphQL | J2 variables declaration → runtime each operation record variables |
| encryption body | J5 Hook enterjoin → encryptionfrontfieldi.e.real params |

### J9. and api-recon ranksegment映射

| api-recon | parameter recon |
|---|---|
| Phase 1 static | J1 anchorpoint扩窗 |
| Phase 2 A2 interceptdevice | fullscopeinjectionfield（tenantId、sign） |
| Phase 3 runtime | J6 trigger矩阵 + `param_samples.json` |
| Phase 4 permissiontree | notsamemoduletablesinglenotsame → permission够justtriggerfullfield |
| Phase 5 mergeand | `params_merged.json` + set信degree；勿singlesamplethissetrequired |

### J10. arrange障

| appearimage | process |
|---|---|
| statichavefieldname runtime fromnotappear | annotate「waittrigger」；repairpermissiontree / pointadvancedfilter / connectmove select each option |
| same path notsame body shape | correctusually — by `action` divideitemrecord，勿strongrowmergeand schema |
| stub responsefalsebut想look params | **look outbound request** body/headers，勿from stub responsereversepush |
| 400 report nested field | 注meaningoutsidelayerpackageinstall `data`/`bizData`/`variables` |
| GraphQL onlysee operation name | displayopen `variables` JSON；staticfind `$var: Type` |

---
