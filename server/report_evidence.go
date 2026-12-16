package server

// report_evidence.go — reportperiodofevidence/POC datawholeshape（penetrationversionincreasestrong）。
// resolvethreeclasspractical观察toofissue（2026-11-20 task3 reportrealtest）：
//  1. evidence existofisstructuretransform JSON originaltext（{"by":"work#2","poc":"..."}），
//     directarrangeenterreportisone坨carryconvertmeaningofcharacterstring——solvepackageget poc fieldoutputcanreadtextthis。
//  2. packet is"multiplerequest + intextcommentrow"spellinonestart（----（randomafter…）----），
//     粘enter Burp/Yakit unable toheavyput——splitbecomestandalonerequestchunk，eachchunksinglealonebecomesegment，剔除commentrow。
//  3. some finding of packet isempty（worker onlyin evidence herewrite了 curl command）——
//     from evidence textthisinmentionget curl command，convertswitchiscanheavyputoforiginal HTTP requestpackage。

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/Autumn-27/artex/db"
)

// cleanFindingEvidence to evidence fieldconvertiscanreadtextthis。
// structuretransform JSON（{"by":..,"poc":..}）→ onlyget poc；puretextthisas isreturn。
// outputdoarrangeversionincreasestrong（attachrecordcanreadability）：
//   - 「N) step」rowfrontaddemptyrowdividegroup
//   - 「 → output」splitrow缩enter（commandandresponsedivide离，way便one by oneitemcopy）
func cleanFindingEvidence(ev string) string {
	s := strings.TrimSpace(ev)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "{") {
		var obj map[string]any
		if err := json.Unmarshal([]byte(s), &obj); err == nil {
			if poc, ok := obj["poc"].(string); ok && strings.TrimSpace(poc) != "" {
				s = poc
			}
		}
	}
	return reflowEvidence(s)
}

// reflowEvidence arrangeversionincreasestrong：stepdividegroup + command/outputdivide离。
func reflowEvidence(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	stepRe := regexp.MustCompile(`^\s*\d+\)`)
	for _, l := range lines {
		l = strings.TrimRight(l, "\r")
		if stepRe.MatchString(l) {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "") // steptimeemptyrow
			}
		}
		// 「curl … → output」splittworow：commandonerow，response缩enteronerow
		if i := strings.Index(l, " →"); i > 8 && strings.Contains(l[:i], "http") {
			cmd := strings.TrimSpace(l[:i])
			output := strings.TrimSpace(l[i+len(" →"):])
			out = append(out, cmd, "    ↳ "+output)
			continue
		}
		out = append(out, l)
	}
	// wrap upgomultipleremainingemptyrow
	var compact []string
	for i, l := range out {
		if l == "" && i > 0 && out[i-1] == "" {
			continue
		}
		compact = append(compact, l)
	}
	return strings.Join(compact, "\n")
}

// packetCommentLine identify"commentrow"：divide隔thread（----）、intext括注（----（…）----）、
// stepmarknumberrow（1) 2)）appearinemptyrowofafterandnot像 HTTP headof。
var packetNoiseRe = regexp.MustCompile(`^\s*-+\s*[（(]?[^)）]*[)）]?\s*-+\s*$`)

func isPacketNoise(line string) bool {
	t := strings.TrimSpace(line)
	if t == "" {
		return false
	}
	// puredivide隔thread / carry括注ofdivide隔thread
	if packetNoiseRe.MatchString(t) {
		return true
	}
	// pureintext括注row（…）andnotcontain ASCII 冒numberheadof HTTP headshapestate
	if strings.HasPrefix(t, "（") && strings.HasSuffix(t, "）") && !strings.Contains(t, ": ") {
		return true
	}
	return false
}

var rawRequestRe = regexp.MustCompile(`^(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS)\s+\S+\s+HTTP/[0-9.]+$`)
var curlLineRe = regexp.MustCompile(`^\s*curl\s+`)

// cleanFindingPacket to脏 packet wholeshapeis"onecountormultiplestandalonecanheavyputrequestchunk"。
// returnemptystringtableshownocanoutputcontent。
func cleanFindingPacket(pkt string) string {
	s := strings.TrimSpace(pkt)
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	var blocks []string
	var cur []string
	hasRequestLine := false

	flush := func() {
		if len(cur) > 0 && hasRequestLine {
			blk := strings.Join(cur, "\n")
			if strings.TrimSpace(blk) != "" {
				blocks = append(blocks, blk)
			}
		}
		cur = nil
		hasRequestLine = false
	}

	for _, l := range lines {
		t := strings.TrimSpace(l)
		if isPacketNoise(t) {
			continue // 剔除comment/divide隔row
		}
		if rawRequestRe.MatchString(t) {
			if hasRequestLine {
				flush() // secondcountrequestrow：aboveonechunkend
			}
			cur = append(cur, t)
			hasRequestLine = true
			continue
		}
		if hasRequestLine {
			cur = append(cur, l)
		}
	}
	flush()

	// wholechunkallis curl command（notconvertswitchof）→ convertoriginalpackage
	for i, b := range blocks {
		if curlLineRe.MatchString(b) {
			blocks[i] = curlBlockToPacket(b)
		}
	}

	out := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if strings.TrimSpace(b) != "" {
			out = append(out, b)
		}
	}
	if len(out) == 0 {
		return ""
	}
	if len(out) == 1 {
		return out[0] + "\n"
	}
	// multiplerequest：editnumberannotate（twostepchain：first签send票according to→againcarry票access）
	var sb strings.Builder
	for i, b := range out {
		fmt.Fprintf(&sb, "── request %d/%d ──\n%s\n", i+1, len(out), b)
		if i < len(out)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// splitShellQuote byemptywhitecutdividebutkeepbecomeforsingle/doubleintroducenumberinsideofcompleteword。
func splitShellQuote(s string) []string {
	var out []string
	var cur strings.Builder
	var quote byte
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
		case c == ' ' || c == '\t':
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}

// curlBlockToPacket tooneitem（ormultiplerowcontinuelifenameof）curl commandconvertbecomeoriginal HTTP requestpackage。
// thisheredo简version：-X wayway、-H head、-d body、URL bitsetparameter。
func curlBlockToPacket(cmd string) string {
	fields := splitShellQuote(cmd)
	if len(fields) < 2 || fields[0] != "curl" {
		return cmd
	}
	method := "GET"
	var targetURL string
	var headers []string
	var body string
	var bodyParts []string
	i := 1
	for i < len(fields) {
		f := fields[i]
		switch {
		case f == "-X" && i+1 < len(fields):
			method = fields[i+1]
			i += 2
		case (f == "-H" || f == "--header") && i+1 < len(fields):
			headers = append(headers, fields[i+1])
			i += 2
		case (f == "-d" || f == "--data" || f == "--data-raw" || f == "--data-binary") && i+1 < len(fields):
			bodyParts = append(bodyParts, fields[i+1])
			i += 2
		case strings.HasPrefix(f, "-"):
			i++ // ignorethatitopenclose
		default:
			if targetURL == "" {
				targetURL = strings.Trim(fields[i], `"'`)
			}
			i++
		}
	}
	if targetURL == "" {
		return cmd
	}
	u, err := url.Parse(targetURL)
	if err != nil || u.Host == "" {
		return cmd
	}
	if len(bodyParts) > 0 {
		body = strings.Join(bodyParts, " ")
		if method == "GET" {
			method = "POST"
		}
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s %s HTTP/1.1\n", method, path)
	fmt.Fprintf(&sb, "Host: %s\n", u.Host)
	for _, h := range headers {
		sb.WriteString(h + "\n")
	}
	if body != "" {
		if !hasHeaderLineI(headers, "content-type") {
			sb.WriteString("Content-Type: application/x-www-form-urlencoded\n")
		}
		sb.WriteString("\n")
		sb.WriteString(body + "\n")
	} else {
		sb.WriteString("\n")
	}
	return sb.String()
}

func hasHeaderLineI(headers []string, name string) bool {
	for _, h := range headers {
		if i := strings.Index(h, ":"); i > 0 && strings.EqualFold(strings.TrimSpace(h[:i]), name) {
			return true
		}
	}
	return false
}

// synthesizePacketFromEvidence evidence hereno packet when，fromtextthisinmentionget curl
// commandmergebecomecanheavyputrequestpackage。findnottoreturnemptystring。
func synthesizePacketFromEvidence(evText string) string {
	if evText == "" {
		return ""
	}
	var curls []string
	for _, l := range strings.Split(evText, "\n") {
		t := strings.TrimSpace(l)
		// 剥usuallyseestepfrontsuffix：1) 2) … and「intextinstruction：」frontsuffix（descriptiontextcharacterafterconnect curl command）
		for _, p := range []string{"1) ", "2) ", "3) ", "4) ", "5) ", "1)\t", "2)\t", "3)\t"} {
			t = strings.TrimPrefix(t, p)
		}
		if i := strings.Index(t, "curl "); i >= 0 {
			t = strings.TrimSpace(t[i:]) // from curl starttruncate（discardfrontfaceofintextinstruction）
		}
		if curlLineRe.MatchString(t) && strings.Contains(t, "http") {
			// 截dropcommandtaildepartmentofintext/箭headoutputdescription（→ … ofafter）
			if j := strings.Index(t, " →"); j > 0 {
				t = strings.TrimSpace(t[:j])
			} else if j := strings.Index(t, "→"); j > 0 && j < len(t)-1 && isHan(t[j+len("→")]) {
				t = strings.TrimSpace(t[:j])
			}
			// gotaildepartmentintext括注（（…）结tail）
			if strings.HasSuffix(t, "）") {
				if k := strings.LastIndex(t, "（"); k > 0 {
					t = strings.TrimSpace(t[:k])
				}
			}
			curls = append(curls, t)
		}
	}
	if len(curls) == 0 {
		return ""
	}
	// mostmultipleget 3 item（chaintype PoC passusually 2-3 step）
	if len(curls) > 3 {
		curls = curls[:3]
	}
	var blocks []string
	for _, c := range curls {
		b := curlBlockToPacket(c)
		if b != c { // convertswitchsuccess
			blocks = append(blocks, b)
		}
	}
	if len(blocks) == 0 {
		return ""
	}
	if len(blocks) == 1 {
		return blocks[0]
	}
	var sb strings.Builder
	for i, b := range blocks {
		fmt.Fprintf(&sb, "── request %d/%d ──\n%s\n", i+1, len(blocks), b)
		if i < len(blocks)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// finalizeFindingForReport reportperiodsystemonewholeshapeenterport：
// pktClean = wholeshapeafterof packet；evClean = canread evidence；
// pktSynth = packet isemptywhenfrom evidence mergebecomeofrequestpackage（emptystring=no）。
func finalizeFindingForReport(pkt, evRaw string) (pktClean, evClean, pktSynth string) {
	evClean = cleanFindingEvidence(evRaw)
	pktClean = cleanFindingPacket(pkt)
	if strings.TrimSpace(pktClean) == "" {
		pktSynth = synthesizePacketFromEvidence(evClean)
	}
	return
}

func isHan(b byte) bool { return b >= 0xe4 && b <= 0xe9 } // UTF-8 intextfirstbyte

// plainVerdict tonon技术readoneof"happen了what"onesentenceword。
// from summary/evidence mention炼：excellentfirstuse vulnerability 概括sentence；技术细节（URL/parameter/responsecode）
// notenterthissentence——thatisattachrecordof事。lengthlimit ~110 character。
func plainVerdict(f *db.DBFinding) string {
	base := strings.TrimSpace(f.Summary)
	if base == "" {
		if _, ec, _ := finalizeFindingForReport(f.Packet, f.Evidence); ec != "" {
			base = ec
		}
	}
	if base == "" {
		return "verifypassedjourneysee技术attachrecord。"
	}
	// 截tofirstcountsentencenumber/dividenumberafterofcompletesentence（passusuallyfirstsentencethenis"iswhat"）
	for _, sep := range []string{"。", "；", ";"} {
		if i := strings.Index(base, sep); i > 20 && i < 120 {
			base = base[:i+len("。")]
			break
		}
	}
	r := []rune(base)
	if len(r) > 110 {
		r = r[:110]
		base = string(r) + "……（详see技术attachrecord）"
	}
	return base
}
