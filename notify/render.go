package notify

import (
	"strings"
	"unicode/utf8"
)

const ellipsis = "…"

// TruncateBytes to s truncatetonotexceedpassed max byte，保proofresultismergeway UTF-8 andnotcutbreakcharacter。
//
// iswhatmustbycharacterboundarycut：企微群machinedevicepersonof markdown have 4096 **byte**hardlimit（notis
// charactercount），andintextonecountcharacter 3 byte。directbybyteslicesessiontoonecount汉charactercutbecometwo半，produceoutputnonway
// UTF-8——platformsideeitherwholeitem拒receive，eithershowbecome乱codewaychunk。thishereofdowayisfirstfrompredictcalculatebitset
// 往frontbackexittomostnearof rune startbyte（utf8.RuneStart determinecontinuebyte 0b10xxxxxx）。
//
// max<=0 tableshownotlimit。truncateafterappendomitnumber，除non max smalltoinstallnotbelowomitnumber。
func TruncateBytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	budget := max - len(ellipsis)
	suffix := ellipsis
	if budget < 0 {
		// max compareomitnumberstill短：give upomitnumber，puretruncate，avoidresultreverseandexceedoutput max。
		budget = max
		suffix = ""
	}
	cut := budget
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + suffix
}

// OneLine tomultiplerowtextthiscompressbecomesinglerow：折叠allemptywhite，againbycharactercounttruncate。
// useat IM messageoftitlerow——summaryhereusuallyhaveswitchrow，direct塞entertableframe/titlesession撑坏arrangeversion。
// max<=0 tableshownotlimitlength。
func OneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	return TruncateRunes(s, max)
}

// TruncateRunes to s truncatetonotexceedpassed max countcharacter（andnonbyte），exceedoutputwhenappendomitnumber。
// max<=0 tableshownotlimit。
//
// and TruncateBytes ofareado notinatplatformport径：企微bybytelimitlong，Telegram bycharactercountlimitlong。
// usewrongport径will noterror，onlysessionletmessagebycutget远comparepredictperiod短（intext 1 character = 3 byte，
// bybytecut 4096 only剩约 1365 character），sotwocountfunctioncountallmustkeep、bychannelselectuse。
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + ellipsis
}

// TruncateHTML bycharactercounttruncate HTML fragment，and保proofnotgenerate半截label。
//
// directfor HTML docharactertruncatesessioncutoutput `<a href="htt` thistype残lacklabel，platformparsedeviceeither
// error拒receivewholeitem、eithertoaftercontinuebodywhenbecomebelongabilityvalue吞drop。thishereofdowayis：firstbycharactertruncate，
// againchecktaildepartmentiselsehavenot闭mergeof `<`，havethenexittoitoffront。
//
// notdolabelallocate平（repairfull </b> ofclass）：Telegram of HTML parsedevicesessionautomatic闭mergenot闭mergelabel，
// andselfselfimplementallocate平needprocessbelongabilityhereofintroducenumber、comment、self闭mergelabel，complexdegreeandreceive益notbecomecompareexample。
func TruncateHTML(s string, max int) string {
	if max <= 0 || len([]rune(s)) <= max {
		return s
	}
	cut := TruncateRunes(s, max)
	// taildepartmentifis `<` openheadof残片（mostafterappear `<` ofafterno `>`），exitback `<` offront。
	if lt := strings.LastIndex(cut, "<"); lt >= 0 && !strings.Contains(cut[lt:], ">") {
		cut = cut[:lt]
	}
	// taildepartmentifisbycutbreakof HTML realbody（such as `&amp;` bycutbecome `&amp`），samesampleneedexitbackgo。
	// realbody残片inonecountonlyrecognizerealbodyofparsedeviceherecancanlet**wholeitemmessage**by拒receive——oneitemexceedpassed
	// lengthlimitofsummarymessagethiscomethenusuallysee，notvaluegetisthislosedropwholeitempassknow。
	if amp := strings.LastIndex(cut, "&"); amp >= 0 && !strings.Contains(cut[amp:], ";") {
		cut = cut[:amp]
	}
	return cut
}

// packItemCount calculateinpredictcalculateinsidecan**complete**putbelowmultiple少item，supplysummarymessagebywholeitemhitpackage。
//
// iswhatneedbywholeitemandnotisrendercomplete篇againtruncate：truncatesessionletafter半截entry凭empty消lose，
// andit们ofdeliveryrecordstillsessionbymarkisalreadysendreach——messageherelooknotoutputcome、deliveryhistoryherealsolooknotoutputcome，
// vulnerabilitythenthis么not了。bywholeitemhitpackageafter，installnotbelowofentrykeepinlibraryherebecomeisbelowonebatch，
// callwaygettoof kept thenisthisitemmessagetruecorrectsendreachofitemcount。
//
// parameter：maxSize<=0 tableshownotlimit；reserve istomessageheaddepartment/taildepartmentpredictkeepofvolume；
// size 负责countvolume（eachplatformport径notsame：企微/DingTalkbybyte，Telegram bycharactercount——
// usewrongport径will noterror，onlysessionletintextmessagebycompressto远smallatlimit）；
// render toth idx itemrenderbecomeitofpracticaltextthis——lengthbecausecontentand异，cannotrely估calculate。
//
// 至少return 1（onlyneedstillhaveentry）。singleitem极endexceedlongwhenalsoneedsendoutputthisoneitem、bycallwayof
// finaltruncatefallback，elsethenoneitemexceedlongvulnerabilitysessiontowholebatchpermanent卡inoriginalground。
func packItemCount(items []Item, maxSize, reserve int, footer string, size func(string) int, render func(Item, int) string) int {
	if maxSize <= 0 {
		return len(items)
	}
	budget := maxSize - reserve - size(footer)
	if budget < 0 {
		budget = 0
	}
	used := 0
	for i, it := range items {
		used += size(render(it, i))
		if used > budget && i > 0 {
			return i
		}
	}
	return len(items)
}

// byteSize / runeSize is packItemCount oftwotypecountvolumeport径，lifenameoutputcomeavoidcallplace
// appearnakedof func(s string) int 闭package，elsethen很难one眼lookoutputuseofiswhichtypeport径。
func byteSize(s string) int { return len(s) }
func runeSize(s string) int { return utf8.RuneCountInString(s) }

// assetLine toassetcolumntablerenderbecomeonerowshowtextthis，exceedpassed limit countwhenomitthatremainingandannotatetotalcount。
// onecountvulnerabilitycancananchorsethow manytencountasset，fullcolumnoutputcomesession挤爆message。
func assetLine(assets []string, limit int) string {
	if len(assets) == 0 {
		return ""
	}
	if limit <= 0 || len(assets) <= limit {
		return strings.Join(assets, "、")
	}
	return strings.Join(assets[:limit], "、") + " etc " + itoa(len(assets)) + " count"
}

// itoa is strconv.Itoa of短do notname，onlyuseatspellconnectshowtextthis，avoidtoplace import strconv。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
