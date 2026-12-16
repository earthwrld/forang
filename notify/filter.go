package notify

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Filter is notification_channels.filter thisone JSONB columnof契约：channelrealexampleofpassedfilteritemitem。
// allfieldalloptional，defaulti.e.「notpassedfilter」——thiscorrectis畸shapeconfigurationoffallbacksemantic，see ParseFilter。
type Filter struct {
	// MinSeverity ismostlowleveldo notthreshold（low/medium/high/critical），empty=notsetthreshold。
	MinSeverity string `json:"min_severity"`
	// TaskIDs / AssetIDs isemptycountgrouptableshownotlimit；nonemptythenrequireeventandithaveexchangecollect。
	TaskIDs  []int64 `json:"task_ids"`
	AssetIDs []int64 `json:"asset_ids"`
	// VulnClassInclude isemptytableshowfullreceive；nonemptythenrequire vulnclass hitthatin任oneclosekeyword。
	// VulnClassExclude hit任oneclosekeywordi.e.exclude（excludeexcellentfirstatpackagecontain）。
	// matchwayissizewritenotsensitiveofsubstring——comparecorrectthensafefull：userallocatewrongcorrectthenwill notletchannelsilentinvalid。
	VulnClassInclude []string `json:"vulnclass_include"`
	VulnClassExclude []string `json:"vulnclass_exclude"`
	// OnStatusChange decidesetthischanneliselsereceivevulnerabilitystatuschangeevent（only realtime modehavemeaningmeaning）。
	OnStatusChange bool `json:"on_status_change"`
}

// ParseFilter parsechannelpassedfilterconfiguration。
//
// **永notreturn error。** thisis刻meaningofsetcountselect：passedfilteritemitemconfiguration畸shapewhenonelawexittransformiszerovalue
// Filter（= notpassedfilter = allhit），becauseisforonecountvulnerabilitypassknowsystemcome说，**multiplepushoneitem远好passed
// silent漏droponeitemhighdanger**。letparsefailedchangebecome「notpush」，etcattouseronecountlook likeallocate好了、
// practicalwhatallnotpushofchannel——thisismost糟offailedmode。
func ParseFilter(raw []byte) Filter {
	var f Filter
	if len(raw) == 0 {
		return f
	}
	// parsefailedwhen f maintainzerovalue，i.e.notpassedfilter。
	_ = json.Unmarshal(raw, &f)
	return f
}

// ValidMinSeverity report s iselseismergewayofleveldo notthreshold（emptystringtableshownotsetthreshold）。
func ValidMinSeverity(s string) bool {
	if s == "" {
		return true
	}
	_, ok := severityRank[s]
	return ok
}

// Validate checkpassedfilterconfigurationhere**getvaluereceivelimit**offield，supplysavechannelwhencall。
//
// iswhatmustinwriteenterwhen拦：Match forunknownthresholdofdetermineis `rank >= 0`，恒istrue——
// alsothenis说 min_severity hitwrongonecountcharacter（"hgih"），passedfilterdevicesession**silentinvalid**changebecome
// 「fullpush」。thisandthispackage「宁canmultiplepushnotcan漏push」ofget舍directiononecause（will not漏），
// butafterresultisuserbyisselfselfindodividelevelpush、practicaltoallvulnerability灌enter群here，
// andandnoany迹imageprompt他allocatewrong了。thisclass「silentlowerlevel」correctshouldthisinenterportplace拦drop。
//
// 注meaning Validate onlyuseat**writeenter**path。readpathstillgo ParseFilter ofwideallowsemantic，
// thissamplehistorydataherealreadythroughexistinof坏valuewill notletchannelwholecountreadnotoutputcome。
func (f Filter) Validate() error {
	if !ValidMinSeverity(f.MinSeverity) {
		return fmt.Errorf("mostlowleveldo not %q invalid，optional：low / medium / high / critical，orkeepemptytableshownotlimit", f.MinSeverity)
	}
	return nil
}

// Match determineonecounteventiselseshoulddeliverytocarryhavethispassedfilteritemitemofchannel。
//
// **永notreturn error**，managebysame ParseFilter：anyinsidedepartmentexceptionallby「hit」process。
// determinesmoothsequence：eventtype → leveldo notthreshold → task/assetscope → vulnerabilitytypeclosekeyword。
func Match(f Filter, s Snapshot) bool {
	// statuschangeeventonlyhaveexplicitopenstartofchanneljustreceive。defaultclose，becauseisabsolutelybigmultiplecountuseuseone
	// expect「push」pointofis「discoverynewvulnerability」，andnotisflow水账typegroundfollowentereachstatusflowconvert。
	if s.Kind == EventFindingStatusChanged && !f.OnStatusChange {
		return false
	}
	if !AtLeast(s.Severity, f.MinSeverity) {
		return false
	}
	if len(f.TaskIDs) > 0 && !slices.Contains(f.TaskIDs, s.TaskID) {
		return false
	}
	if len(f.AssetIDs) > 0 && !intersectsInt(f.AssetIDs, s.AssetIDs) {
		return false
	}
	// excludeexcellentfirst：hit任oneexcludeclosekeywordi.e.outputscope，i.e.便samewhenhit了packagecontaincolumntable。
	if len(f.VulnClassExclude) > 0 && containsAnyFold(s.VulnClass, f.VulnClassExclude) {
		return false
	}
	if len(f.VulnClassInclude) > 0 && !containsAnyFold(s.VulnClass, f.VulnClassInclude) {
		return false
	}
	return true
}

func intersectsInt(a, b []int64) bool {
	// smallcollectmergethreadabilityscani.e.can；two边ofvolumelevelallis「personhand勾selectofhow manytencount」，
	// build map ofopen销bigatreceive益。
	for _, v := range b {
		if slices.Contains(a, v) {
			return true
		}
	}
	return false
}

// containsAnyFold report s iselsepackagecontain keywords in任oneclosekeyword（sizewritenotsensitive）。
func containsAnyFold(s string, keywords []string) bool {
	lower := strings.ToLower(s)
	for _, kw := range keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" && strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
