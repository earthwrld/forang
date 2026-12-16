package db

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// assetinterceptrulethenofmatch/executionlayer。asset_intercept.go only负责rulethenexist储，thishere负责to
// 「targetasset」ofdomain/IP/URL andenableinofrulethendomatch。supply agent tool（add_intent、
// insert_assets）inbelowsendintent / 插enterassetfrontcall，hitthenreject。

// AssetInterceptKindLabel return kind ofintextlabel，useatto agent ofinstructionmessage。
func AssetInterceptKindLabel(kind string) string {
	switch kind {
	case "exact_domain":
		return "domain(fulletc)"
	case "exact_ip":
		return "IP(fulletc)"
	case "exact_url":
		return "URL(fulletc)"
	case "fuzzy_domain":
		return "domain(fuzzy)"
	case "fuzzy_ip":
		return "IP(fuzzy)"
	case "fuzzy_url":
		return "URL(fuzzy)"
	case "cidr":
		return "CIDR netsegment"
	}
	return kind
}

// Reason returnoneitemcanreadofhitreason，shapesuch as：hitassetinterceptrulethen [domain(fuzzy): .gov.cn]（note）。
func (r AssetInterceptRule) Reason() string {
	s := fmt.Sprintf("hitassetinterceptrulethen [%s: %s]", AssetInterceptKindLabel(r.Kind), r.Pattern)
	if note := strings.TrimSpace(r.Note); note != "" {
		s += "（" + note + "）"
	}
	return s
}

// matchOne judgmentsingleitemenableruletheniselsehittosetofdomain/IP/URL 候selectstring，returnhitoftoolbodyvalue。
func matchOne(r AssetInterceptRule, domains, ips, urls []string) (string, bool) {
	p := strings.TrimSpace(r.Pattern)
	if p == "" {
		return "", false
	}
	switch r.Kind {
	case "exact_domain":
		for _, d := range domains {
			if strings.EqualFold(strings.TrimSpace(d), p) {
				return d, true
			}
		}
	case "exact_ip":
		for _, ip := range ips {
			if strings.TrimSpace(ip) == p {
				return ip, true
			}
		}
	case "exact_url":
		for _, u := range urls {
			if strings.TrimSpace(u) == p {
				return u, true
			}
		}
	case "fuzzy_domain":
		lp := strings.ToLower(p)
		for _, d := range domains {
			if d != "" && strings.Contains(strings.ToLower(d), lp) {
				return d, true
			}
		}
	case "fuzzy_ip":
		for _, ip := range ips {
			if ip != "" && strings.Contains(ip, p) {
				return ip, true
			}
		}
	case "fuzzy_url":
		lp := strings.ToLower(p)
		for _, u := range urls {
			if u != "" && strings.Contains(strings.ToLower(u), lp) {
				return u, true
			}
		}
	case "cidr":
		_, ipnet, err := net.ParseCIDR(p)
		if err != nil {
			return "", false
		}
		for _, ip := range ips {
			if pip := net.ParseIP(strings.TrimSpace(ip)); pip != nil && ipnet.Contains(pip) {
				return ip, true
			}
		}
	}
	return "", false
}

// MatchAssetInterceptRules returnfirstitemhittoset domain/IP/URL 候selectstringofenablerulethen，andhitoftoolbodyvalue。
// supply insert_assets useoriginalinput（yetnotfalllibraryof assetInputItem）match。
func MatchAssetInterceptRules(rules []AssetInterceptRule, domains, ips, urls []string) (AssetInterceptRule, string, bool) {
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		if v, ok := matchOne(r, domains, ips, urls); ok {
			return r, v, true
		}
	}
	return AssetInterceptRule{}, "", false
}

// interceptCandidates mentiongetonecountalreadyfalllibraryassetuseatinterceptmatchof domain/IP/URL 候selectstring。
// URL of host sessionbysplitoutputandreturnclass，use「onlycarry URL」ofserviceclassassetalsocanby domain/IP rulethenhit。
func (a *Asset) interceptCandidates() (domains, ips, urls []string) {
	add := func(dst *[]string, s string) {
		if s = strings.TrimSpace(s); s != "" {
			*dst = append(*dst, s)
		}
	}
	add(&domains, a.Domain)
	add(&domains, a.RootDomain)
	for _, d := range a.BoundDomains {
		add(&domains, d)
	}
	add(&ips, a.IP)
	add(&urls, a.URL)
	if a.URL != "" {
		if u, err := url.Parse(a.URL); err == nil {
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

// InterceptLabel returnassetof简短identify，useatto agent ofinstructionmessage。
func (a *Asset) InterceptLabel() string {
	var target string
	switch {
	case a.Domain != "":
		target = a.Domain
	case a.URL != "":
		target = a.URL
	case a.IP != "":
		target = a.IP
	default:
		target = fmt.Sprintf("#%d", a.ID)
	}
	return fmt.Sprintf("asset#%d[%s] %s", a.ID, a.Type, target)
}

// hasEnabledRule judgmentrulethencollecthereiselseexistin任oneenablerulethen。
func hasEnabledRule(rules []AssetInterceptRule) bool {
	for _, r := range rules {
		if r.Enabled {
			return true
		}
	}
	return false
}

// AssetGateDecision is「firstinterceptafterallow」闸doorforonegroup候selectstringofdetermineresult。
type AssetGateDecision struct {
	Allowed bool
	Reason  string // by拒reason（notcontainassetidentify）；Allowed=true whenisempty
}

// EvaluateAssetGate executiontasklevel闸doordetermine：
//  1. hit任oneenableof blockRules → reject（interceptreason）。
//  2. elsethenif allowRules existinenableitemandallnothit → reject（notinallowscope）。
//  3. elsethenputrow。
//
// allowRules isempty/noenableitemwhen，allow闸doornottake effect（i.e.notenablewhitenamesingle，allputrow），
// avoid「notconfigurationallowrulethen」toallasset挡drop。
func EvaluateAssetGate(blockRules, allowRules []AssetInterceptRule, domains, ips, urls []string) AssetGateDecision {
	if rule, _, ok := MatchAssetInterceptRules(blockRules, domains, ips, urls); ok {
		return AssetGateDecision{Allowed: false, Reason: rule.Reason()}
	}
	if hasEnabledRule(allowRules) {
		if _, _, ok := MatchAssetInterceptRules(allowRules, domains, ips, urls); !ok {
			return AssetGateDecision{Allowed: false, Reason: "notintaskallow(whitenamesingle)scopeinside，notallowtest"}
		}
	}
	return AssetGateDecision{Allowed: true}
}

// AssetInterceptHit descriptiononecountby闸doorrejectofasset（intercepthit or notinallowscope）。
type AssetInterceptHit struct {
	Asset  *Asset
	Reason string // canreadreason
}

// Describe returnoneitemcanreadofinstruction：assetinformation + reason。
func (h AssetInterceptHit) Describe() string {
	return fmt.Sprintf("%s → %s", h.Asset.InterceptLabel(), h.Reason)
}

// ListAssetInterceptRules is *DB samenamewaywayof透pass，letonlyholdhave AssetStore ofcallway
// （such as agent tool）alsocanreadrulethen。
func (s *AssetStore) ListAssetInterceptRules() ([]AssetInterceptRule, error) {
	return s.db.ListAssetInterceptRules()
}

// CheckAssetsIntercept by id loadasset，one by onecountexecution「firstinterceptafterallow」闸doordetermine，returnall
// by拒ofasset。interceptrulethen = fullscope ∪ tasklevel block；allowrulethen = tasklevel allow（onlythistask）。
// no id whenfastreturn。usefullscope GetByIDs（notreceivetaskscopepassedfilter）by保proofinterceptnotby scope 削弱。
func (s *AssetStore) CheckAssetsIntercept(taskID int64, ids []int64) ([]AssetInterceptHit, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	blockRules, err := s.db.ListAssetInterceptRules()
	if err != nil {
		return nil, err
	}
	var allowRules []AssetInterceptRule
	if taskID > 0 {
		tb, ta, err := s.TaskInterceptRulesSplit(taskID)
		if err != nil {
			return nil, err
		}
		blockRules = append(blockRules, tb...)
		allowRules = ta
	}
	// sincenointerceptrulethen、alsonoenableofallowrulethen → no need todetermine，allputrow。
	if len(blockRules) == 0 && !hasEnabledRule(allowRules) {
		return nil, nil
	}
	assets, err := s.GetByIDs(ids)
	if err != nil {
		return nil, err
	}
	var hits []AssetInterceptHit
	for _, a := range assets {
		domains, ips, urls := a.interceptCandidates()
		if d := EvaluateAssetGate(blockRules, allowRules, domains, ips, urls); !d.Allowed {
			hits = append(hits, AssetInterceptHit{Asset: a, Reason: d.Reason})
		}
	}
	return hits, nil
}
