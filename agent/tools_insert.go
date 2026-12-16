package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/Autumn-27/artex/db"
	actool "github.com/Autumn-27/norma/tool"
)

// assetInterceptCandidates mentiongetoneitemwait插enterassetinputitemof domain/IP/URL 候selectstring，useatassetinterceptmatch。
// URL of host sessionsplitoutputreturnclass，use「onlycarry URL」ofservice/endpointassetalsocanby domain/IP rulethenhit。
func assetInterceptCandidates(item assetInputItem) (domains, ips, urls []string) {
	add := func(dst *[]string, s string) {
		if s = strings.TrimSpace(s); s != "" {
			*dst = append(*dst, s)
		}
	}
	add(&domains, item.Domain)
	for _, d := range item.BoundDomains {
		add(&domains, d)
	}
	add(&ips, item.IP)
	add(&ips, item.ServiceIP)
	add(&urls, item.URL)
	if item.URL != "" {
		if u, err := url.Parse(item.URL); err == nil {
			if h := u.Hostname(); h != "" {
				if net.ParseIP(h) != nil {
					add(&ips, h)
				} else {
					add(&domains, h)
				}
			}
		}
	}
	return domains, ips, urls
}

// assetInputLabel returnoneitemwait插enterassetof简短identify，useatinterceptinstructionmessage。
func assetInputLabel(item assetInputItem) string {
	typ := strings.TrimSpace(item.Type)
	var target string
	switch {
	case strings.TrimSpace(item.Domain) != "":
		target = strings.TrimSpace(item.Domain)
	case strings.TrimSpace(item.URL) != "":
		target = strings.TrimSpace(item.URL)
	case strings.TrimSpace(item.IP) != "":
		target = strings.TrimSpace(item.IP)
	case strings.TrimSpace(item.ServiceIP) != "":
		target = strings.TrimSpace(item.ServiceIP)
	default:
		target = "(unknown)"
	}
	if typ != "" {
		return fmt.Sprintf("[%s] %s", typ, target)
	}
	return target
}

// =====================================================================
// Unified asset insertion tools
// =====================================================================

// SetAssetStore wires the asset store and company store onto this ToolSet
// so the insert_assets, add_company_scope, and list_assets tools are active.
func (t *ToolSet) SetAssetStore(as *db.AssetStore, cs *db.CompanyStore) {
	t.as = as
	t.cs = cs
}

// assetInputItem is one element of the insert_assets "assets" array.
type assetInputItem struct {
	Type string `json:"type"` // root_domain|ip|subdomain|app|service|endpoint

	// ---- root_domain / subdomain ----
	Domain      string   `json:"domain"`
	ICP         string   `json:"icp"`
	RecordType  string   `json:"record_type"`
	RecordValue []string `json:"record_value"`

	// ---- ip ----
	IP           string           `json:"ip"`
	BoundDomains []string         `json:"bound_domains"`
	OpenPorts    []db.PortService `json:"open_ports"`

	// ---- app ----
	AppName     string `json:"app_name"`
	BundleID    string `json:"bundle_id"`
	Category    string `json:"category"`
	Description string `json:"description"`
	AppICP      string `json:"app_icp"`
	CompanyID   *int64 `json:"company_id"` // explicit company link (app only; others auto-attribute via scope)

	// ---- service (http) ----
	URL           string           `json:"url"`
	Technologies  []string         `json:"technologies"`
	StatusCode    *int             `json:"status_code"`
	ContentLength *int64           `json:"content_length"`
	PageTitle     string           `json:"page_title"`
	FaviconMMH3   string           `json:"favicon_mmh3"`
	Auth          []map[string]any `json:"auth"`
	ServiceName   string           `json:"service_name"`
	ServiceIP     string           `json:"service_ip"` // optional enrichment IP

	// ---- service (other) ----
	Port  int    `json:"port"`
	Proto string `json:"proto"`

	// ---- endpoint ----
	Method string           `json:"method"`
	Params []map[string]any `json:"params"`
}

// insertAssets is the unified insert_assets agent tool.
func (t *ToolSet) insertAssets() actool.CoreTool {
	return writeTool(
		"insert_assets",
		"batchvolumeregisternewdiscoveryofasset，onesecondarycan混mergemultipletypetype（type seeenumeration）。\n"+
			"eachtyperequiredfield：root_domain→domain；ip→ip（须is IPv4/IPv6，nonhostname）；subdomain→domain；app→app_name；service(HTTP)→url；service(nonHTTP)→service_name+port（ip/domain 至少fillonecount）；endpoint→url+method。thatremainingfieldcontainmeaningseerespectiveinstruction。\n"+
			"auth/technologies/params isappendmergeand(append)，notcoverageoriginalvalue。\n"+
			"return：{results:[{index,id,type}], errors:[{index,error}]}",
		obj(map[string]any{
			// task_id not暴露tomodel：worker returnbelongwhichcount task byjourneysequencethrough SetTaskID 权威赋value(see handler)。
			"assets": map[string]any{
				"type":        "array",
				"description": "assetcountgroup，each元素forshouldoneitemassetrecord",
				"items": obj(map[string]any{
					"type": map[string]any{
						"type":        "string",
						"enum":        []string{"root_domain", "ip", "subdomain", "app", "service", "endpoint"},
						"description": "assettype",
					},
					// root_domain / subdomain
					"domain":      str("rootdomainorsubdomain（root_domain/subdomain required）"),
					"icp":         str("ICP 备案number（optional）"),
					"record_type": str("DNS parsetype：A/AAAA/CNAME/MX etc（subdomain optional）"),
					"record_value": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "DNS parsevaluecolumntable（subdomain optional，such as [\"1.2.3.4\",\"2.3.4.5\"]）",
					},
					// ip
					"ip": str("IP address，mustis IPv4/IPv6 address，cannotfillhostname（hostnamepleaseuse type=subdomain of domain field）；ip typerequired；service/endpoint typecanfill，useatrelationship IP"),
					"bound_domains": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "this IP bindofdomaincolumntable（ip typeoptional）",
					},
					"open_ports": map[string]any{
						"type":        "array",
						"description": "openportcolumntable（ip typeoptional）",
						"items": obj(map[string]any{
							"port":    intp("portnumber"),
							"service": str("servicename，such as http/ssh/mysql etc（optional）"),
						}, "port"),
					},
					// app
					"app_name":    str("shouldusename（app typerequired）"),
					"bundle_id":   str("Bundle ID（app typeoptional）"),
					"category":    str("shouldusecategory（optional）"),
					"description": str("shouldusedescription（optional）"),
					"app_icp":     str("shoulduse ICP 备案（optional）"),
					"company_id":  intp("returnbelongenterprise id（app typeoptional；app unable torely scope automaticreturnbecause，needexplicitpointset。id by add_company_scope return）"),
					// service (http)
					"url":         str("complete URL，containprotocolandport（HTTP servicerequired；service_type automaticsetis http）"),
					"status_code": intp("HTTP responsestatuscode，such as 200/301/403/404（optional）"),
					"content_length": map[string]any{
						"type":        "integer",
						"description": "HTTP responsebodybytecount（optional）",
					},
					"page_title":   str("page <title> content（optional）"),
					"favicon_mmh3": str("favicon MMH3 哈希（optional）"),
					"technologies": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "fingerprint/技术栈columntable，such as [\"Nginx\",\"Vue\",\"Bootstrap\"]（optional）",
					},
					"auth": map[string]any{
						"type":        "array",
						"description": "discoveryofauthenticationinformationcolumntable，eachcontain type/username/password etcfield（optional，appendnotcoverage）",
						"items":       map[string]any{"type": "object"},
					},
					// service (other，non HTTP)
					"service_name": str("servicename，such as ssh/mysql/redis（service non HTTP whenrequired）"),
					"port":         intp("portnumber（service non HTTP whenrequired）"),
					// endpoint
					"method": str("HTTP wayway：GET/POST/PUT/PATCH/DELETE etc（endpoint required）"),
					"params": map[string]any{
						"type":        "array",
						"description": "requestparametercolumntable，eachcontain location(query/body/header/path)/name/value/type（optional，appendnotcoverage）",
						"items":       map[string]any{"type": "object"},
					},
				}, "type"),
			},
		}, "assets"),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if t.as == nil {
				return actool.Errorf("insert_assets notenable: AssetStore notinitialtransform"), nil
			}
			var a struct {
				Assets []assetInputItem `json:"assets"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf("invalid input: " + err.Error()), nil
			}
			// task_id byjourneysequence权威赋value(worker: SetTaskID)，notconnectreceivemodelpassenter——avoidmodel漏pass/wrongpass
			// guidecauseassetnotreturntaskorreturnwrongtask。notaskabovebelowtextofcallway(auto/pentest/chat)that t.taskID=0。
			taskID := t.taskID

			type result struct {
				Index int    `json:"index"`
				ID    int64  `json:"id"`
				Type  string `json:"type"`
			}
			type errEntry struct {
				Index int    `json:"index"`
				Error string `json:"error"`
			}

			var results []result
			var errs []errEntry

			// asset闸doorrulethenonesecondaryabilityload；readfailedthenskippasseddetermine（not阻break插enter）。
			// interceptrulethen = fullscope ∪ tasklevel block；allowrulethen = tasklevel allow。
			blockRules, _ := t.as.ListAssetInterceptRules()
			var allowRules []db.AssetInterceptRule
			if t.taskID > 0 {
				if tb, ta, err := t.as.TaskInterceptRulesSplit(t.taskID); err == nil {
					blockRules = append(blockRules, tb...)
					allowRules = ta
				}
			}

			for i, item := range a.Assets {
				// asset闸door：firstinterceptafterallow，by拒ofassetprohibit插enter（skippassed Upsert andaftercontinue副douse）。
				domains, ips, urls := assetInterceptCandidates(item)
				if d := db.EvaluateAssetGate(blockRules, allowRules, domains, ips, urls); !d.Allowed {
					errs = append(errs, errEntry{
						Index: i,
						Error: fmt.Sprintf("asset %s %s，alreadyprohibit插enter", assetInputLabel(item), d.Reason),
					})
					continue
				}

				typ := strings.TrimSpace(item.Type)
				var id int64
				var err error

				switch typ {
				case "root_domain":
					id, err = t.as.UpsertRootDomain(db.UpsertRootDomainReq{
						Domain: item.Domain,
						ICP:    item.ICP,
						TaskID: taskID,
					})

				case "ip":
					id, err = t.as.UpsertIP(db.UpsertIPReq{
						IP:           item.IP,
						BoundDomains: item.BoundDomains,
						OpenPorts:    item.OpenPorts,
						TaskID:       taskID,
					})

				case "subdomain":
					id, err = t.as.UpsertSubdomain(db.UpsertSubdomainReq{
						Domain:      item.Domain,
						RecordType:  item.RecordType,
						RecordValue: item.RecordValue,
						ICP:         item.ICP,
						TaskID:      taskID,
					})

				case "app":
					id, err = t.as.UpsertApp(db.UpsertAppReq{
						Name:        item.AppName,
						BundleID:    item.BundleID,
						Category:    item.Category,
						Description: item.Description,
						ICP:         item.AppICP,
						CompanyID:   item.CompanyID,
						TaskID:      taskID,
					})

				case "service":
					// distinguish HTTP vs other by presence of url
					if item.URL != "" {
						// agent may send "ip" or "service_ip" for the enrichment IP; accept both
						svcIP := item.ServiceIP
						if svcIP == "" {
							svcIP = item.IP
						}
						id, err = t.as.UpsertHTTPService(db.UpsertHTTPServiceReq{
							URL:           item.URL,
							Technologies:  item.Technologies,
							StatusCode:    item.StatusCode,
							ContentLength: item.ContentLength,
							PageTitle:     item.PageTitle,
							FaviconMMH3:   item.FaviconMMH3,
							Auth:          item.Auth,
							IP:            svcIP,
							TaskID:        taskID,
						})
					} else {
						id, err = t.as.UpsertOtherService(db.UpsertOtherServiceReq{
							Domain:      item.Domain,
							IP:          item.IP,
							Port:        item.Port,
							ServiceName: item.ServiceName,
							Auth:        item.Auth,
							TaskID:      taskID,
						})
					}

				case "endpoint":
					id, err = t.as.UpsertEndpoint(db.UpsertEndpointReq{
						URL:    item.URL,
						Method: item.Method,
						Params: item.Params,
						IP:     item.ServiceIP,
						TaskID: taskID,
					})

				default:
					errs = append(errs, errEntry{Index: i, Error: "unknown type: " + typ})
					continue
				}

				if err != nil {
					errs = append(errs, errEntry{Index: i, Error: err.Error()})
					continue
				}
				results = append(results, result{Index: i, ID: id, Type: typ})
				t.writes.Assets++
				t.anchorOwner(id)
				if taskID > 0 {
					var sourceNodeID *int64
					if t.ownerNode > 0 {
						nodeID := t.ownerNode
						sourceNodeID = &nodeID
					}
					summary := "Agent passpassed insert_assets register"
					if t.ownerNode > 0 {
						summary = fmt.Sprintf("Worker intent #%d passpassed insert_assets register", t.ownerNode)
					}
					_ = t.as.SetTaskAssetSource(taskID, id, "agent", summary, sourceNodeID)
				}
				// automaticentertestscope(source='auto')：onlyfor worker toplayerexplicit插enterofthisoneitem，bythat
				// typeadd保守scope；side-effect sendgenerateofassetnotthroughthisplace，故scopenot盲eye扩big。taskID=0 whennooperation。
				// andcoveragedegreeopenclosenoclose：task_scope istaskofscopeboundary(list/checkinquireofpassedfilterbenchmark)，
				// coveragedegreeopencloseonlydecidesetneednotneedtoitwhendivide母gocalculatemetric，notdecidesetneednotneed累积scopethisbody。
				{
					svcIP := item.ServiceIP
					if svcIP == "" {
						svcIP = item.IP
					}
					_ = t.as.AddAutoScope(taskID, typ, item.Domain, item.URL, svcIP)
				}
			}

			return jsonResult(map[string]any{
				"results": results,
				"errors":  errs,
			})
		},
	)
}

// addCompanyScope writes to company_scope table and triggers asset attribution.
func (t *ToolSet) addCompanyScope() actool.CoreTool {
	return writeTool(
		"add_company_scope",
		"todomain/IP/CIDR/ICP备案/enterpriseclosekeywordaddenter某companyof【assetscope】——domain、networkandICPsessionautomaticrecognizeleadhitofasset，closekeywordonlymentionsupplytoAgentdoisscopeprompt。\n"+
			"companynameonlyone：company not existinthencreate，already existsthenrepeatuse(onlytoscopeandentergo)。\n"+
			"scope onerowoneitem，systemautomaticidentify：rootdomain / URL / singlecount IP / CIDR netsegment / ICP备案 / enterpriseclosekeyword。\n"+
			"务mustto reason instructionreturnbelongrelyaccording to(whois/certificate/ASN etc)。\n"+
			"护bar：rejectnaked TLD andpassedwidenetsegment(IPv4frontsuffixneedis/16-/32、IPv6frontsuffixneedis/32-/128)，nonwayrowsessionbyskippassedandin errors return。",
		obj(map[string]any{
			"company": str("companyname(not existinthencreate、existinthenrepeatuse；nameonlyone)"),
			"scope":   str("assetscope，onerowoneitem：domain / URL / IP / CIDR / ICP备案 / enterpriseclosekeyword"),
			"reason":  str("returnbelongrelyaccording to(evidence/source)，务requiredwrite"),
			"logo":    str("companyimagemark URL(optional；onlycreatecompanywhentake effect)"),
		}, "company", "scope"),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if t.cs == nil {
				return actool.Errorf("add_company_scope notenable: CompanyStore notinitialtransform"), nil
			}
			var a struct {
				Company string `json:"company"`
				Scope   string `json:"scope"`
				Reason  string `json:"reason"`
				Logo    string `json:"logo"`
			}
			if err := json.Unmarshal(in, &a); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			if strings.TrimSpace(a.Company) == "" {
				return actool.Errorf("company cannotisempty"), nil
			}
			companyID, _, err := t.cs.UpsertCompany(a.Company, a.Logo)
			if err != nil {
				return actool.Errorf("create/getcompanyfailed: " + err.Error()), nil
			}
			lines := splitLines(a.Scope)
			added, skipped, invalid, errMsgs := t.cs.AddScope(companyID, lines, a.Reason)
			out := map[string]any{
				"company_id": companyID,
				"added":      added,
				"skipped":    skipped,
				"invalid":    invalid,
			}
			if len(errMsgs) > 0 {
				out["errors"] = errMsgs
			}
			return jsonResult(out)
		},
	)
}

// addTaskScope lets the plan agent add test scope to THE CURRENT TASK — the coverage
// denominator and the task's authorization edge. Worker discoveries are auto-scoped
// (precise host) by insertAssets; this tool is for DELIBERATELY WIDENING: pull a whole
// root domain or whole company into scope, or add a specific subdomain / ip.
func (t *ToolSet) addTaskScope() actool.CoreTool {
	return writeTool(
		"add_task_scope",
		"totestscopeaddenter【thistask】——thisisthistaskofauthorizationboundary，alsoisassettestcoveragedegreeofdivide母。\n"+
			"kind support：company(wholecountcompanynamebelowasset) / root_domain(wholecountrootdomain，containallsubdomain) / subdomain(singlecountprecisesubdomain) / ip / cidr / icp / keyword。\n"+
			"instruction：worker one by onecount碰toofhostsessionbysystem【automatic】addenterscope(precisesubdomain)；thistooluseat【mainmove扩big】——towholecountrootdomain/wholecountcompany纳enter，orsupplementpointset某subdomain/IP。\n"+
			"value：company passcompanynameor id(company须already exists)；root_domain/subdomain passdomain；ip/cidr pass IP ornetsegment；icp/keyword pass备案numberorenterpriseclosekeyword。\n"+
			"务mustto reason instructionrelyaccording to(canaudit)。multipleitemuse entries countgroup。",
		obj(map[string]any{
			"entries": map[string]any{"type": "array", "description": "batchvolume：[{kind, value}]。kind∈company/root_domain/subdomain/ip/cidr/icp/keyword。", "items": map[string]any{"type": "object"}},
			"kind":    str("[singleitem] company / root_domain / subdomain / ip / cidr / icp / keyword"),
			"value":   str("[singleitem] companynameorid / domain / IP / CIDR / ICP / closekeyword"),
			"reason":  str("addenterrelyaccording to(useataudit)，务requiredwrite"),
		}),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if t.as == nil {
				return actool.Errorf("add_task_scope notenable: AssetStore notinitialtransform"), nil
			}
			if t.taskID <= 0 {
				return actool.Errorf("add_task_scope needneedtaskabovebelowtext(currentno task)"), nil
			}
			type scopeEntry struct {
				Kind  string `json:"kind"`
				Value string `json:"value"`
			}
			var a struct {
				Entries    []scopeEntry `json:"entries"`
				scopeEntry              // singleitemmode
				Reason     string       `json:"reason"`
			}
			_ = json.Unmarshal(in, &a)
			items := a.Entries
			if len(items) == 0 {
				items = []scopeEntry{a.scopeEntry}
			}
			var added []map[string]any
			errs := map[string]string{}
			for i, e := range items {
				ts, err := t.as.AddAgentScope(t.taskID, strings.TrimSpace(e.Kind), e.Value, a.Reason, "agent")
				if err != nil {
					errs[strconv.Itoa(i)] = err.Error()
					continue
				}
				added = append(added, map[string]any{"kind": ts.Kind, "domain": ts.Domain, "net": ts.Net, "value": ts.Value, "company_id": ts.CompanyID})
			}
			out := map[string]any{"added": added}
			if len(errs) > 0 {
				out["errors"] = errs
			}
			return jsonResult(out)
		},
	)
}

// listUntestedAssets lets the plan agent pull the current + directly inherited
// scope's not-yet-tested assets on demand (filter by type, paginated).
func (t *ToolSet) listUntestedAssets() actool.CoreTool {
	return readTool(
		"list_untested_assets",
		"checkinquire【thistaskanddirectrelationshiptask】scopeinside、stillnotbyfactanchorpointcoverageofasset（relationshipscopeonlyread，supplyyouselfselfjudgmentneednotneedrepairtest，notgenerationreplaceyoudecision）。\n"+
			"optionalbyassettypepassedfilter：root_domain/subdomain/service/app/endpoint/ip。\n"+
			"dividepage：page from 1 start、page_size default 10。return {assets:[{id,type,label}], total, page, page_size}。onlytaskabovebelowtextcanuse。",
		obj(map[string]any{
			"type":      str("assettypepassedfilter（optional）：root_domain/subdomain/service/app/endpoint/ip"),
			"page":      intp("page number，from 1 start（default 1）"),
			"page_size": intp("eachpagecountvolume（default 10）"),
		}),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if t.as == nil {
				return actool.Errorf("list_untested_assets notenable: AssetStore notinitialtransform"), nil
			}
			if t.taskID <= 0 || t.ts == nil {
				return actool.Errorf("list_untested_assets needneedtaskabovebelowtext"), nil
			}
			var a struct {
				Type     string `json:"type"`
				Page     int    `json:"page"`
				PageSize int    `json:"page_size"`
			}
			_ = json.Unmarshal(in, &a)
			if a.Page <= 0 {
				a.Page = 1
			}
			if a.PageSize <= 0 {
				a.PageSize = 10
			}
			offset := (a.Page - 1) * a.PageSize
			assets, total, err := t.as.ListUntestedAssetsWithSources(t.taskID, strings.TrimSpace(a.Type), a.PageSize, offset)
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			return jsonResult(map[string]any{
				"assets": assets, "total": total, "page": a.Page, "page_size": a.PageSize,
			})
		},
	)
}

// listAssets lets an agent query the asset table.
func (t *ToolSet) listAssets() actool.CoreTool {
	return readTool(
		"list_assets",
		"checkinquireassetlibrary：DSL tablereachtypesearch，orby id/ids straightget；supportdividepage。onlyreturn【thistaskanddirectrelationshiptask】testscopeinsideofasset。\n"+
			"DSL：field=value fuzzy(ILIKE) | field==value precise | field!=value exclude | countcharacterfieldsupport > >= < <= | nakedword=fulltextfuzzy；AND/OR groupmerge(AND excellentfirstlevelhigh)，canuse括numberdividegroup。assettypeusestandalone type parameter，notwriteenter DSL。\n"+
			"notpass id/ids when dsl mustnonempty（notallownoitemitemfullvolumecheckinquire）。\n"+
			"canusefield：domain(root/sub/servicedomain)、root_domain、ip、url、page_title、icp、service_name、app_name、method(such as GET/POST)、service_type(http|other)、record_type(such as A/CNAME)、technology(countgroup，=fuzzy ==precise)、port/status_code/company_id(wholecount)。\n"+
			"showexample：status_code>=400 AND technology=shiro ；(port==80 OR port==443) AND technology=nginx",
		obj(map[string]any{
			"dsl":    str(`DSL checkinquiretablereachtype（languageway/fieldseetooldescription）。notpass id/ids whenmustnonempty。`),
			"type":   str("assettypepassedfilter：root_domain|ip|subdomain|app|service|endpoint（standalonefield，canand dsl 叠add；singlealone type notsufficientbycheckinquire，stillneed dsl）"),
			"id":     intp("directbysinglecountasset id get（optional，and dsl/type 互斥）"),
			"ids":    map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "directbymultipleasset id get（optional，and dsl/type 互斥）"},
			"limit":  intp("returnlimit，default 10（optional）"),
			"offset": intp("dividepage偏move，default 0（optional）"),
		}),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if t.as == nil {
				return actool.Errorf("list_assets notenable: AssetStore notinitialtransform"), nil
			}
			var a struct {
				DSL    string  `json:"dsl"`
				Type   string  `json:"type"`
				ID     int64   `json:"id"`
				IDs    []int64 `json:"ids"`
				Limit  int     `json:"limit"`
				Offset int     `json:"offset"`
			}
			_ = json.Unmarshal(in, &a)
			if a.Limit <= 0 {
				a.Limit = 10
			}

			var assets []*db.Asset
			var err error
			switch {
			case a.ID > 0:
				assets, err = t.as.GetByIDsInScope(t.taskID, []int64{a.ID})
			case len(a.IDs) > 0:
				assets, err = t.as.GetByIDsInScope(t.taskID, a.IDs)
			case a.DSL != "":
				assets, err = t.as.QueryDSLInScope(a.DSL, a.Type, t.taskID, a.Limit, a.Offset)
			default:
				return actool.Errorf("notpass id/ids when dsl cannotisempty：notallownoitemitemcheckinquireallasset，pleasementionsupplycheckinquireitemitem"), nil
			}
			if err != nil {
				return actool.Errorf("DSL error: " + err.Error()), nil
			}
			return jsonResult(map[string]any{
				"count":  len(assets),
				"assets": assets,
			})
		},
	)
}

// listCompanies lets an agent enumerate companies (enterprise) with their scope + asset count.
func (t *ToolSet) listCompanies() actool.CoreTool {
	return readTool(
		"list_companies",
		"columnoutputassetlibraryinof【enterprise/company】andthatassetscope(scope)andalreadyreturnbelongassetcount。useatviewhavewhichsomecompany、"+
			"getto company_id（insert_assets relationship app、list_assets by company_id passedfilterwhenuse）。"+
			"optional search bycompanynamefuzzypassedfilter(notareadividesizewrite)，keepemptyreturnall。",
		obj(map[string]any{
			"search": str("bycompanynamefuzzypassedfilter(optional，notareadividesizewrite)；keepemptyreturnall"),
		}),
		func(_ context.Context, in json.RawMessage) (actool.Result, error) {
			if t.cs == nil {
				return actool.Errorf("list_companies notenable: CompanyStore notinitialtransform"), nil
			}
			var a struct {
				Search string `json:"search"`
			}
			_ = json.Unmarshal(in, &a)
			cos, err := t.cs.ListCompanies()
			if err != nil {
				return actool.Errorf("checkinquirecompanyfailed: " + err.Error()), nil
			}
			q := strings.ToLower(strings.TrimSpace(a.Search))
			type companyOut struct {
				ID         int64    `json:"id"`
				Name       string   `json:"name"`
				AssetCount int      `json:"asset_count"`
				Scope      []string `json:"scope"`
			}
			out := make([]companyOut, 0, len(cos))
			for _, c := range cos {
				if q != "" && !strings.Contains(strings.ToLower(c.Name), q) {
					continue
				}
				scope := make([]string, 0, len(c.Scope))
				for _, r := range c.Scope {
					scope = append(scope, r.Raw)
				}
				out = append(out, companyOut{ID: c.ID, Name: c.Name, AssetCount: c.AssetCount, Scope: scope})
			}
			return jsonResult(map[string]any{"count": len(out), "companies": out})
		},
	)
}

// splitLines splits a multi-line string into non-empty trimmed lines.
func splitLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

// WorkerTools returns the tool set for a work agent.
func (t *ToolSet) WorkerTools() []actool.CoreTool {
	tools := []actool.CoreTool{
		// list_findings keep：reportvulnerabilityfrontfirstcheckthistaskalreadyconfirmvulnerability，avoidrepeatabovereportsameonevulnerability。
		t.listFindings(),
		t.addFinding(), t.recordFact(),
		// asset management (handlers guard nil store internally)。
		// add_company_scope notto worker：defineenterpriseassetscopebelongplanning/maincontrol/Auto of职责，worker onlyexecutionexploration。
		t.insertAssets(), t.listAssets(),
		// cross work backlook：worker alsocanrepeatuseother work of观察，avoidrepeat劳move。
		// search_all_worker_traces：notmustfirstknow intent_id，byclosekeycharacterfullscope捞hitstep；
		// get_worker_trace：锁setcertain work aftercolumnstep/thenground搜/getcompletecontent。
		t.searchAllWorkerTraces(), t.getWorkerTrace(),
		// node_detail：worker getto intent_id/node id aftercancheckthisnodecompletedetails（allocatemergeabovefaceofbacklook）。
		t.nodeDetail(),
		// threeendcarrier（smalljourneysequence/APP/Web systemoneafterend API asset）：onlyread，uploadparseincontrolplatformcomplete。
		t.carrierParse(),
		t.annotateTool(),
		// POC 闭环：batchvolumematch + preciseverify + verifysuccessafterenterlibrary（verify sessionrealsendrequest，gointerceptapproval）。
		t.matchPocTool(), t.runPocVerifyTool(), t.savePocTool(),
		// bybelowtoolstill【notto】worker，onlykeepto planner/main（readabovebelowtext、cross work repeatdiskisplanning职责，
		// worker onlydosingleitemintentofexecutionandwriteback）：list_facts / list_companies / list_worker_traces。
	}
	// movemovedevicedynamictest（adb straightconnect模拟device/truemachine）：APP penetrationofexecutionlayer，toolselfcarry
	// connect/devices frontset，nodevicewhenerrorintroduceguide，notaffectothertask。
	tools = append(tools, t.droidTools()...)
	tools = append(tools, t.repeaterTools()...) // tool箱 Repeater：sendpackagesend + carrywhentimekeepproofscreenshot
	tools = append(tools, t.bindFindingEvidence()) // screenshot/outputbindvulnerabilityevidence（reportembedimage）
	tools = append(tools, t.screenshotTool()) // netpagescreenshot（Chromium headless，vulnerabilityevidenceuse）
	tools = append(tools, t.fridaTools()...) // frida dynamicdebug（脱壳/reverseinspecttest/brighttexttraffic）
	tools = append(tools, t.surveyTools()...) // assetsurveying（FOFA/Quake/Hunter，notconfigurationwhentoolerrorintroduceguide）
	tools = append(tools, t.apiModelTools()...) // businessbuild模（operation员requirewhen agent mergeand OpenAPI documentation）
	tools = append(tools, t.webshellGen(), t.webshellExec(), // webshell generate/connection（portself AI-PENTEST）
		t.webshellPrivesc(), t.webshellPlugin()) // privilege escalationfaceanalysis + pluginpassway（database/intranet/process/insideexisthorse）
	tools = append(tools, t.c2Tools()...) // C2 point挥（forconnect goc2-server manage API）
	tools = append(tools, t.kbSearchTool()) // knowledge basesearch（crosstaskexperiencerepeatuse）
	tools = append(tools, t.dictAddTool(), t.dictQueryTool()) // characterclassicinheart：沉淀 + checkinquire
	tools = append(tools, t.autoEscalateTool()) // penetration↔tool箱automaticconnectmove（discoveryvulnerability→automaticattack chain）
	tools = append(tools, t.fingerprintTool()) // fingerprinting→POCmatch→penetrationsuggestion
	tools = append(tools, t.scanTools()...) // portscan/directoryscan（tool箱scanengine，movedoenterimage）
	return tools
}

// MainAgentTools returns the human-interface tool set.
func (t *ToolSet) MainAgentTools() []actool.CoreTool {
	tools := []actool.CoreTool{
		t.graphOverview(), t.listFindings(), t.listFacts(), t.nodeDetail(),
		t.expandDigest(), // cold-digest §6.1
		t.getWorkerOutput(), t.getWorkerTrace(), t.searchAllWorkerTraces(), t.addHint(), t.addIntent(),
		// steer_work：personcanforcertaincorrectinrunofintent(work)real-timeinjection纠偏instruction（nothitbreak、notloseenterdisplay）。
		t.steerWorkTool(),
		// set_goals：personcaninrunwhentothistaskrepaironecountnewoffinaltarget（planningoneaccording tothisheavyjudgeiselsereachbecome）。
		t.setGoals(),
		// set_constraints：personcaninrunwhentothistaskrepair/changeoperationconstraint（allow/deny），constraint planner/worker ofexplorationboundary。
		t.setConstraints(),
		// asset management (handlers guard nil store internally)
		t.insertAssets(), t.addCompanyScope(), t.listAssets(),
		t.addFinding(), t.recordFact(),
		t.carrierParse(),
		t.annotateTool(),
		t.matchPocTool(), t.runPocVerifyTool(), t.savePocTool(),
		t.addTaskScope(),
		// list_untested_assets：byneedcheckthistaskscopeinsidenottestasset(type+dividepage)，selfrowdecidesetrepairtest。
		t.listUntestedAssets(),
	}
	tools = append(tools, t.droidTools()...)
	tools = append(tools, t.repeaterTools()...) // tool箱 Repeater：sendpackagesend + carrywhentimekeepproofscreenshot
	tools = append(tools, t.bindFindingEvidence()) // screenshot/outputbindvulnerabilityevidence（reportembedimage）
	
	tools = append(tools, t.fridaTools()...)
	tools = append(tools, t.apiModelTools()...)
	tools = append(tools, t.surveyTools()...)
	tools = append(tools, t.screenshotTool()) // netpagescreenshot（vulnerabilityevidence）
	tools = append(tools, t.webshellGen(), t.webshellExec(), // webshell generate/connection（portself AI-PENTEST）
		t.webshellPrivesc(), t.webshellPlugin()) // privilege escalationfaceanalysis + pluginpassway（database/intranet/process/insideexisthorse）
	tools = append(tools, t.c2Tools()...) // C2 point挥（forconnect goc2-server manage API）
	tools = append(tools, t.kbSearchTool()) // knowledge basesearch（crosstaskexperiencerepeatuse）
	tools = append(tools, t.dictAddTool(), t.dictQueryTool()) // characterclassicinheart：沉淀 + checkinquire
	tools = append(tools, t.autoEscalateTool()) // penetration↔tool箱automaticconnectmove（discoveryvulnerability→automaticattack chain）
	tools = append(tools, t.fingerprintTool()) // fingerprinting→POCmatch→penetrationsuggestion
	tools = append(tools, t.scanTools()...) // portscan/directoryscan（tool箱scanengine，movedoenterimage）
	return tools
}

// AllDomainTools returns the union of all domain tools across all agent types,
// deduped by name (mainagent order wins). Used by the server to build a registry
// for injecting domain tools into agents (Auto, custom) that don't own a per-task
// ToolSet. The caller provides real stores; tools are callable at taskID=0 scope.
func (t *ToolSet) AllDomainTools() []actool.CoreTool {
	seen := map[string]bool{}
	var out []actool.CoreTool
	all := append(append(t.MainAgentTools(), t.PlannerTools()...), t.WorkerTools()...)
	for _, tool := range all {
		if !seen[tool.Name()] {
			seen[tool.Name()] = true
			out = append(out, tool)
		}
	}
	return out
}
