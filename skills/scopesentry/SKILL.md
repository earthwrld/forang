---

## name: scopesentry-mcp
description: passpassed ScopeSentry MCP managesafefullscanplatform（itemeye、task、template、asset、node）。inusermentionto ScopeSentry、MCP、API Key、scantask、assetcheckinquirewhenuseuse。

# ScopeSentry MCP useusepoint南

towards**alreadydeploy ScopeSentry realexample**ofuser。passpassed Cursor（orother MCP customerend）connectionplatform，no need tothisgroundsource code。

## 1. 准备work

### 1.1 confirmservicecanaccess

- default Web 界面：`http://<host>`
- MCP endpoint：`http://<host>/mcp`（iffrontfacehavereverseproxyorfrontendproxy，bypractical `/mcp` addressis准）

### 1.2 create API Key

1. browsedevicelogin ScopeSentry Web boundaryface
2. enter **API Key** managepagecreatekey（orpasspassedadminmentionsupplyofinterfacecreate）
3. savereturnof `ssk_...` characterstring（**onlyshowonesecondary**）

### 1.3 configuration Cursor MCP

Cursor → Settings → MCP → appendservicedevice：

```json
{
  "mcpServers": {
    "scopesentry": {
      "url": "http://<youofhost>:8082/mcp",
      "headers": {
        "X-API-Key": "ssk_youofkey"
      }
    }
  }
}
```

alsocanuseuse：`Authorization: Bearer ssk_youofkey`

configurationcompleteafterheavystart MCP orreload Cursor，confirmtoolcolumntableinappear `list_projects`、`list_assets` etc。

---

## 2. toolone览


| tool                     | use途                |
| ---------------------- | ----------------- |
| `list_projects`        | bylabeldividegroupofitemeyetree（containitemeye ID） |
| `list_projects_data`   | dividepageitemeyecolumntable，canbynamesearch     |
| `get_project`          | itemeyedetails              |
| `create_project`       | createitemeye              |
| `list_tasks`           | scantaskcolumntable            |
| `get_task`             | taskdetails              |
| `list_scan_templates`  | scantemplatecolumntable            |
| `get_scan_template`    | templatedetails              |
| `list_plugin_modules`  | scanflow水threadmodulename          |
| `list_plugins`         | canuseplugin（contain hash、defaultparameter） |
| `create_scan_template` | createscantemplate            |
| `create_scan_task`     | createscantask            |
| `list_assets`          | checkinquireeachclassasset（dividepagecolumntable）       |
| `count_assets`         | systemcountassetcountvolume（`/api/assets/common/total`） |
| `get_asset_detail`     | assetorvulnerabilitydetails           |
| `add_asset_tag`        | isassetappendlabel           |
| `list_nodes`           | scannodecolumntable            |


eachtoolparameterby MCP tooldescription（schema）is准；`list_assets` / `count_assets` of search、filter languagewayonecause，checkinquireassetfrontcanfirst阅read `list_assets` description。

needneedknow「totalmultiple少item」whenuse `count_assets`（forshould Web dividepagetotalcountinterface），notmustis了counttotalcountreverserepeat翻page `list_assets`。

---

## 3. usuallyuseworkflow

### 3.1 byitemeyecheckasset

whenuserorabovebelowtext**alreadyhaveitemeyeitemitem**when，excellentfirstcarryabove `filter.project` 缩smallscope，avoidcrossitemeyedatapassedmultipleguidecauseresponsechange慢。ifnoclarifyitemeye，cannotstrongmakeadditemeyefilter。

1. `list_projects` or `list_projects_data` gettargetitemeyeof **ObjectID**（`id` / `children[].value`）
2. `list_assets` passenter `filter.project`（**mustis ID，cannotwriteitemeyeintextname**）

```json
{
  "asset_type": "asset",
  "pageIndex": 1,
  "pageSize": 20,
  "search": "domain=^example.com",
  "filter": {
    "project": ["<itemeyeObjectID>"]
  }
}
```

### 3.2 createscantask

1. `list_nodes` getinthreadnodename
2. `list_scan_templates` or `create_scan_template` gettemplate **ObjectID**
3. `create_scan_task`：`name`、`node` required，`template` filltemplate ID（cannotfilltemplatename）

**targetsource `targetSource`（and Web endonecause）：**

| targetSource | instruction | requiredparameter |
| --- | --- | --- |
| `general` | directinputtarget | `target` |
| `project` | fromitemeyereadtarget | `project`（itemeye ObjectID countgroup） |
| `asset` | from Web assetlibrarysearch | `search`；optional `project`、`filter`、`targetNumber` |
| `RootDomain` | fromrootdomainlibrarysearch | `search`；optional `project`、`filter`、`targetNumber` |
| `subdomain` | fromsubdomainlibrarysearch | `search`；optional `project`、`filter`、`targetNumber` |
| `UrlScan` | from URL scan resultssearch | `search`；optional `project`、`filter`、`targetNumber` |
| `*Source`（such as `subdomainSource`） | fromassetpage「selectin/search」create | `targetTp=search` whenuse `search`；`targetTp=select` whenuse `targetIds` |

**showexample — direct扫rootdomain：**

```json
{
  "name": "example-subdomaincollect",
  "node": ["node-1"],
  "template": "<templateObjectID>",
  "targetSource": "general",
  "target": "example.com\nfoo.com",
  "project": ["<itemeyeObjectID>"]
}
```

**showexample — fromsubdomainlibrarycontinue扫（byaboveonetasknamefilter）：**

```json
{
  "name": "example-portandvulnerability",
  "node": ["node-1"],
  "template": "<aftercontinuemoduletemplateObjectID>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomaincollect\"",
  "project": ["<itemeyeObjectID>"]
}
```

### 3.3 rootdomaincompleteinformationcollect（recommendtworanksegment）

wheninputis**rootdomain**andneedenterrow**completeinformationcollect**when，suggestiondividetwosecondaryscan，notneedonesecondaryrunfullflow水thread。

**reason：** distributedtaskby**singlecounttarget**issinglebitdividesend。rootdomaindoistargetwhen，某nodedividetothisrootdomainafter，inthisnodeabove扫outputofsubdomainalsosessioncontinueinthisnodeexecutionaftercontinuemodule，allow易buildbecome负载notequal、速degree慢、易error。

**most佳real践：**

1. **firstranksegment — onlysubdomaincollect**
   - `targetSource`: `general`
   - `target`: allrootdomain（multiplerow）
   - template：onlyenable `SubdomainScan`、`SubdomainSecurity`（subdomainscan + subdomainconnect管）
   - use `get_task` etcwaittaskcomplete

2. **secondranksegment — aftercontinuemodule**
   - `targetSource`: `subdomain`
   - `search`: `task=="<firstranksegmenttaskname>"`（precisematchtaskname）
   - optional `project` 缩smallscope
   - template：portscan、assetsurveying、vulnerabilityscanetc（cannotcontain SubdomainScan）
   - subdomaindoisstandalonetargetdividesendtoeachnode，androw效率morehigh

alsocanin Web boundaryface「subdomain」assetpagebytasknamefilterafter，useuse「fromsubdomaincreatetask」，效resulteach othersame。

```mermaid
flowchart LR
  A[rootdomaincolumntable] --> B[ranksegment1: general + SubdomainScan]
  B --> C[subdomainenterlibrary]
  C --> D[ranksegment2: subdomain + task==ranksegment1taskname]
  D --> E[port/asset/vulnerabilityetcmodule]
```

### 3.4 createscantemplate

1. `list_plugin_modules` → modulenamecolumntable
2. `list_plugins`（canby `module` passedfilter）→ eachplugin `hash` anddefault `parameter`
3. `create_scan_template`：use `modules` pointset「module → plugin hash countgroup」

---

## 4. assetcheckinquire（`list_assets` / `count_assets`）

`count_assets` and `list_assets` useuseeach othersameof `asset_type`、`search`、`filter`，return `{ "total": N }`，forshould Web end `/api/assets/common/total`。

```json
{
  "asset_type": "subdomain",
  "search": "task==\"某taskname\"",
  "filter": {"project": ["<itemeyeObjectID>"]}
}
```

**performancesuggestion（`list_assets` / `count_assets` passuse）：** haveitemeyeitemitemwhenexcellentfirstuse `filter.project` 缩smallscope；`search` inforalreadybuildsearchintroducefield尽volumeuse `==` fulletcor `^` frontsuffixmatch（see [4.3](#43-search-searchtablereachtype)），avoidbigface积 `=` fuzzycheckinquire拖慢response。noitemeyeabovebelowtextwhennotstrongmakeadditemeyefilter。

support `filter.project` oftypesee [4.4](#44-filter-precisepassedfilter) tableframe。

### 4.1 assettype `asset_type`

`asset`、`RootDomain`、`subdomain`、`app`、`mp`、`UrlScan`、`SensitiveResult`、`DirScanResult`、`crawler`、`vulnerability`、`PageMonitoring`、`IPAsset`、`SubdomainTakerResult`

do notnameshowexample：`web`→asset、`vuln`→vulnerability、`ip`→IPAsset、`url`→UrlScan

### 4.2 parameterinstruction


| parameter                       | instruction                                      |
| ------------------------ | --------------------------------------- |
| `pageIndex` / `pageSize` | dividepage，default 1 / 20                            |
| `search`                 | searchtablereachtype（seebelow节）                              |
| `filter`                 | precisepassedfilter JSON（seebelow节）                          |
| `sort`                   | only UrlScan、DirScanResult supportby `length` arrangesequence |
| `sid`                    | only SensitiveResult：sensitiverulethenname                |


`search` and `filter` **cansamewhenuseuse**。

### 4.3 search searchtablereachtype

custom DSL（**notis SQL**）：


| 运calculate符  | containmeaning   | searchintroduce | showexample                          |
| ---- | ---- | ---- | --------------------------- |
| `=`  | fuzzymatch（regex） | notgosearchintroduce | `domain=example`            |
| `==` | precisematch（fulletc） | **gosearchintroduce** | `port==443`                 |
| `!=` | exclude   | — | `port!="80"`                |
| `&&` | and    | — | `domain==example.com && port==443` |
| `||` | or    | — | `title=admin || body=login` |


**searchintroduceand运calculate符：** `domain`、`ip`、`port`、`title` etcfieldalreadybuildsearchintroduce，butonly **`==` fulletc** or **valueby `^` openheadoffrontsuffixmatch**（such as `domain=^example.com`）cangosearchintroduce；**`=` sessionconvertis regex fuzzymatch，unable touseusesearchintroduce**，datavolumebigwhen易change慢。

**alltypepassuse search field：** `tag`、`task`（taskname）、`rootDomain`

**project cannotwritein search here**（invalidorand `&&` groupmergewhenerror）。筛itemeyepleaseuse `filter.project`。

**eachtypeusuallyuse search field：**


| asset_type           | field                                                                                  |
| -------------------- | ----------------------------------------------------------------------------------- |
| asset                | domain, ip, port, service, app, title, statuscode, icon, banner, type, body, header |
| RootDomain           | domain, icp, company                                                                |
| subdomain            | domain, ip, type, value                                                             |
| app                  | name, icp, company, category, description, url, apk                                 |
| mp                   | name, icp, company, category, description, url                                      |
| UrlScan              | url, input, source, resultId, type                                                  |
| SensitiveResult      | url, sname, body, info, md5                                                         |
| DirScanResult        | url, statuscode, redirect, length                                                   |
| vulnerability        | url, vulname, matched, request, response, level                                     |
| crawler              | url, method, body, resultId                                                         |
| PageMonitoring       | url, hash, diff, response                                                           |
| IPAsset              | ip, domain, port, service, webServer, app                                           |
| SubdomainTakerResult | domain, value, type, response                                                       |


**search showexample：**

- `domain==www.example.com && port==443`（fulletc，gosearchintroduce）
- `domain=^example.com`（frontsuffixmatch，gosearchintroduce）
- `ip==192.168.1.1`
- `task=="某taskname"`
- `level==high`（vulnerability）
- `statuscode==200`（DirScanResult）

needfuzzypackagecontainwhenagainuse `=`，such as `title=admin`（notgosearchintroduce，宜allocatemergeitemeyeetcitemitem缩smallscope）。

### 4.4 filter precisepassedfilter

JSON forimage：same key multiplevalueis **OR**，notsame key is **AND**。

**haveitemeyeitemitemwhenexcellentfirstuse `project`：** ifuserorabovebelowtextalreadyclarifyitemeye，and asset_type support `project`，shouldcarryaboveby缩smallscope；noitemeyeinformationwhennotstrongmake。


| filter key   | containmeaning       | getvalueinstruction                                                     |
| ------------ | -------- | -------------------------------------------------------- |
| `project`    | placebelongitemeye     | **ObjectID**，use `list_projects` / `list_projects_data` get |
| `task`       | sourcetask     | **taskname**，use `list_tasks` of `name`                         |
| `port`       | port       | such as `"443"`                                                |
| `service`    | service/protocol    | such as `"https"`                                              |
| `app`        | shouldusefingerprint     | such as `"Nginx"`                                              |
| `icon`       | imagemark hash  |                                                          |
| `statuscode` | HTTP statuscode | mainneeduseat asset                                               |
| `status`     | status       | UrlScan/DirScan HTTP code；vulnerability/sensitiveinformationprocessstatus                       |
| `level`      | vulnerabilityetclevel     | critical / high / medium / low / info                    |
| `type`       | type       | such assubdomainrecordtype A、CNAME                                         |
| `color`      | sensitiverulethen颜色   | SensitiveResult                                          |
| `sname`      | sensitiverulethenname    | SensitiveResult                                          |
| `tags`       | label       |                                                          |


**eachtypecanuse filter key：**


| asset_type                            | filter key                                                      |
| ------------------------------------- | --------------------------------------------------------------- |
| asset                                 | project, port, service, app, icon, statuscode, type, task, tags |
| RootDomain                            | project, tags                                                   |
| subdomain                             | project, type, task, tags                                       |
| app / mp                              | project, tags                                                   |
| UrlScan                               | status, tags                                                    |
| DirScanResult                         | status, tags                                                    |
| SensitiveResult                       | status, color, sname, tags                                      |
| crawler                               | project, task, tags                                             |
| vulnerability                         | project, level, status, task, tags                              |
| PageMonitoring / SubdomainTakerResult | tags                                                            |
| IPAsset                               | project, port, service, app                                     |


**filter showexample：**

```json
{"project": ["<itemeyeObjectID>"], "port": ["443"]}
```

**groupmergecheckinquireshowexample：**

```json
{
  "asset_type": "asset",
  "search": "domain=^baidu && port==443",
  "filter": {"project": ["<itemeyeObjectID>"]},
  "pageIndex": 1,
  "pageSize": 10
}
```

**注meaning：**

- haveitemeyeitemitemwhenexcellentfirstcarry `filter.project`（supportwhen）；noitemeyeabovebelowtextcannotstrongmake
- `filter.project` 勿fillitemeyeshowname
- alreadyknowvalueuse `==`，frontsuffixuse `^`；avoidforbigtableabuse `=` fuzzymatch
- UrlScan of HTTP statususe `filter.status`；DirScanResult canin search inuse `statuscode==200`
- SensitiveResult byrulethenname：`search` use `sname=rulethenname`，or `filter.sname`

### 4.5 arrangesequence sort

only **UrlScan**、**DirScanResult** support：

```json
{"length": "ascending"}
```

othertypeignore `sort`，bywhentimedefaultarrangesequence。

---

## 5. scantemplatemodulename

`TargetHandler`、`SubdomainScan`、`SubdomainSecurity`、`PortScanPreparation`、`PortScan`、`PortFingerprint`、`AssetMapping`、`AssetHandle`、`URLScan`、`WebCrawler`、`URLSecurity`、`DirScan`、`VulnerabilityScan`、`PassiveScan`

---

## 6. failurearrangecheck


| appearimage        | process                                                 |
| --------- | -------------------------------------------------- |
| MCP notool   | check URL、API Key、ScopeSentry iselserun                    |
| 401 / 403 | heavynewcreateormoreswitch API Key                                    |
| assetchecknotto     | confirm `filter.project` is ObjectID；勿in search write project |
| template/taskcreatefailed | `template` mustistemplate ObjectID；`node` fillinthreadnodename            |
| checkinquire很慢/卡住   | haveitemeyewhenadd `filter.project`；search foralreadysearchintroducefieldchangeuse `==` or `^` frontsuffix，少use `=`；缩small `pageSize` |


---

