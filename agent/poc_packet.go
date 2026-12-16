package agent

// poc_packet.go — POC requestpackagecheckandreturnonetransform：
//   report_finding of packet fieldmustiscompleteoriginal HTTP requestpackage（candirect粘enter
//   Repeater heavyput）。modelusually犯ofwrong：to curl command、tonaked URL、todescriptiontextcharacter、
//   headandbodybetweennotemptyrow。thisherewideallowreturnonetransform（repair HTTP version/Host emptyrow/remove curl
//   frontsuffix），unable to救ofreturnclarifyformatinstructionletmodelself纠——absolutelycannotlet半become品packageenterlibrary
//   letuseragainhandtune。

import (
	"fmt"
	"net/url"
	"strings"
)

// httpMethods checkfirstrowuse。
var httpMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true, "PATCH": true,
	"HEAD": true, "OPTIONS": true,
}

// NormalizePocPacket returnonetransform POC requestpackage：
//  1. curl command → originalpackage（-X wayway / -H head / -d body / URL parse）；
//  2. naked URL（http://host/path）→ GET package；
//  3. firstrowlack HTTP version → repair " HTTP/1.1"；
//  4. haverequestbodybutheadbodytimenoemptyrow → repairemptyrow；
//  5. no Host headandcanfromfirstrow/URL pushoutput → repair Host。
//
// returnreturnonetransformafterofpackage；notis HTTP shapestatereturnas is（bycallwaydecidesetiselsereject）。
func NormalizePocPacket(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// ① curl command
	if strings.HasPrefix(s, "curl ") {
		if conv := curlToRawPacket(s); conv != "" {
			return conv
		}
		return s
	}
	// ② naked URL
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if u, err := url.Parse(strings.Fields(s)[0]); err == nil && u.Host != "" {
			path := u.Path
			if path == "" {
				path = "/"
			}
			if u.RawQuery != "" {
				path += "?" + u.RawQuery
			}
			return fmt.Sprintf("GET %s HTTP/1.1\nHost: %s\n", path, u.Host)
		}
	}
	// ③ firstrowrepairversion
	lines := strings.Split(s, "\n")
	first := strings.TrimSpace(lines[0])
	if _, _, ok := splitRequestLine(first); ok && !strings.Contains(first, "HTTP/") {
		lines[0] = first + " HTTP/1.1"
		s = strings.Join(lines, "\n")
		lines = strings.Split(s, "\n")
	}
	// ④ headbodytimeemptyrow：findmostafteronecount像headofrow（xxx: yyy），thatafterifdirectisnonemptynonheadcontentthen插emptyrow
	sep := findHeaderBodySplit(lines)
	if sep >= 0 && sep < len(lines) {
		// alreadyhaveemptyrowthennotmove；elsetheninheadchunkafter插
		hasBlank := false
		for _, l := range lines[sep:] {
			if strings.TrimSpace(l) == "" {
				hasBlank = true
				break
			}
		}
		if !hasBlank {
			out := append([]string{}, lines[:sep]...)
			out = append(out, "", strings.TrimSpace(strings.Join(lines[sep:], "\n")))
			s = strings.Join(out, "\n")
		}
	}
	// ⑤ Host head
	if !hasHostLine(s) {
		if host := guessHost(s); host != "" {
			parts := strings.SplitN(s, "\n", 2)
			if len(parts) == 2 {
				s = parts[0] + "\nHost: " + host + "\n" + parts[1]
			} else {
				s = parts[0] + "\nHost: " + host + "\n"
			}
		}
	}
	return strings.TrimRight(s, "\n") + "\n"
}

// ValidatePocPacketFor reportfrontofcheck：emptyreturn ""（mergewayornon HTTP vulnerabilityomit）；
// contentnot像originalpackagereturnformatinstruction（modelaccording tothisheavysend）。
func validatePocPacket(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "" // non HTTP vulnerabilityallowomit
	}
	norm := NormalizePocPacket(s)
	first := strings.TrimSpace(strings.SplitN(norm, "\n", 2)[0])
	method, _, ok := splitRequestLine(first)
	if !ok || !httpMethods[method] {
		return "packet formatnotfor：mustiscompleteoriginal HTTP requestpackage，firstrowshapesuch as 'GET /path HTTP/1.1' or 'POST /path HTTP/1.1'，randomafteris Host etcrequesthead，emptyonerowafterconnectrequestbody。notneedto curl command、naked URL ordescriptiontextcharacter（thissome我sessionautomaticconvertswitch，butyouofpackagemustthisbodycomplete）。showexample：\nPOST /api/login HTTP/1.1\nHost: target.com\nContent-Type: application/x-www-form-urlencoded\n\nuser=admin&pass=123456"
	}
	if !hasHostLine(norm) {
		return "packet lack Host head：secondrowmustis 'Host: targethost'，elsethenunable todirectheavyput。pleaserepairfullafterheavysend report_finding。"
	}
	return ""
}

// ---- returnonetransform辅助 ----

func splitRequestLine(line string) (method, path string, ok bool) {
	f := strings.Fields(line)
	if len(f) < 2 {
		return "", "", false
	}
	m := strings.ToUpper(f[0])
	if !httpMethods[m] {
		return "", "", false
	}
	return m, f[1], true
}

func hasHostLine(s string) bool {
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(strings.ToLower(t), "host:") {
			return true
		}
	}
	return false
}

// guessHost fromrequestrowpath（//host/path shapestate）orpackageinside URL push Host。
func guessHost(s string) string {
	first := strings.TrimSpace(strings.SplitN(s, "\n", 2)[0])
	f := strings.Fields(first)
	if len(f) >= 2 {
		p := f[1]
		if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
			if u, err := url.Parse(p); err == nil {
				return u.Host
			}
		}
	}
	// absolutelyfor URI shapestate（proxyrequest）：GET http://host/path HTTP/1.1
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if u, err := url.Parse(t); err == nil && u.Host != "" && (strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://")) {
			return u.Host
		}
	}
	return ""
}

// findHeaderBodySplit findheadchunkendrownumber（thatafteris body）：fromabove往belowmostafteronecount "k: v" rowofbelowonerow。
func findHeaderBodySplit(lines []string) int {
	lastHeader := -1
	for i, l := range lines[1:] {
		t := strings.TrimSpace(l)
		if t == "" {
			break // alreadyhaveemptyrow
		}
		if strings.Contains(t, ":") && !strings.HasPrefix(t, "\"") {
			lastHeader = i + 1
		} else if lastHeader >= 0 {
			// headchunkafterfirstcountnonheadrow = body startpoint
			return i + 1
		}
	}
	return -1
}

// curlToRawPacket to curl commandconvertoriginalpackage（usuallyseeshapestate；convertnotmovereturn ""）。
func curlToRawPacket(s string) string {
	method := "GET"
	var headers []string
	var body string
	var rawURL string
	fields := splitShellFields(s)
	for i := 1; i < len(fields); i++ {
		f := fields[i]
		switch {
		case f == "-X" && i+1 < len(fields):
			method = strings.ToUpper(fields[i+1])
			i++
		case f == "-H" && i+1 < len(fields):
			headers = append(headers, fields[i+1])
			i++
		case (f == "-d" || f == "--data" || f == "--data-raw" || f == "--data-binary") && i+1 < len(fields):
			body = fields[i+1]
			if method == "GET" {
				method = "POST"
			}
			i++
		case strings.HasPrefix(f, "http://") || strings.HasPrefix(f, "https://"):
			rawURL = strings.Trim(f, "'\"")
		}
	}
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s HTTP/1.1\nHost: %s\n", method, path, u.Host)
	hasCT := false
	for _, h := range headers {
		b.WriteString(h + "\n")
		if strings.HasPrefix(strings.ToLower(h), "content-type:") {
			hasCT = true
		}
	}
	if body != "" {
		if !hasCT {
			b.WriteString("Content-Type: application/x-www-form-urlencoded\n")
		}
		b.WriteString("\n" + body + "\n")
	}
	return b.String()
}

// splitShellFields 简易 shell divideword（single/doubleintroducenumber）。
func splitShellFields(s string) []string {
	var out []string
	var cur strings.Builder
	var quote byte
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
		case c == ' ' || c == '\t' || c == '\n':
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// ExtractPacketFromEvidence from evidence textthisherementionget POC requestpackage（report_finding
// offallbacklayer）：modelhavewhentocompleteoriginalpackagewriteenter evidence andnotpass packet field——user
// needofis"gettothencanheavyput"，sothisherewideallowmentionget：
//  1. excellentfirstfind ``` 围barcodechunkinshapesuch asoriginalpackageofcontent；
//  2. elsethenfindfirstcount "METHOD /path HTTP/1.x" rowtopackagetail（emptyrow+bodyorbelowonecounttitlerowfront）。
//
// return "" tableshow evidence herenocanmentiongetoforiginalpackage。
func ExtractPacketFromEvidence(evidence string) string {
	if evidence == "" {
		return ""
	}
	// ① 围barcodechunk
	var fenceBest string
	inFence := false
	var buf []string
	for _, line := range strings.Split(evidence, "\n") {
		if strings.TrimSpace(line) == "```" {
			if inFence {
				cand := strings.Join(buf, "\n")
				if n := NormalizePocPacket(cand); validatePocPacket(n) == "" && looksRawHTTP(n) {
					if len(n) > len(fenceBest) {
						fenceBest = n
					}
				}
				inFence = false
				buf = nil
				continue
			}
			inFence = true
			buf = nil
			continue
		}
		if inFence {
			buf = append(buf, line)
		}
	}
	if fenceBest != "" {
		return fenceBest
	}
	// ② findoriginalpackagestartpointrow（GET/POST/... /path HTTP/1.x）
	lines := strings.Split(evidence, "\n")
	start := -1
	for i, l := range lines {
		if isRawRequestLine(l) {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	// collecttopackagetail：continuousofrequestrow+headrow+emptyrow+bodyrow，遇toemptyrowafterof"titletype"row（=== /【】/#）orsecondcountrequestrowi.e.止
	var out []string
	blank := false
	for i := start; i < len(lines); i++ {
		l := lines[i]
		if strings.TrimSpace(l) == "" {
			if !blank {
				out = append(out, "")
				blank = true
				continue
			}
			break // continuoussecondcountemptyrow = packageend
		}
		if blank && isHeadingLine(l) {
			break
		}
		if !blank && i > start && isRawRequestLine(l) {
			break // secondcountrequestrow = newsegmentfall
		}
		out = append(out, l)
	}
	cand := strings.Join(out, "\n")
	if n := NormalizePocPacket(cand); validatePocPacket(n) == "" && looksRawHTTP(n) {
		return n
	}
	return ""
}

// isRawRequestLine match "GET /path HTTP/1.1" shapestate（rowfirst，nofrontsuffixtextcharacter）。
func isRawRequestLine(l string) bool {
	t := strings.TrimLeft(l, " 	")
	f := strings.Fields(t)
	if len(f) != 3 || !strings.HasPrefix(f[2], "HTTP/") {
		return false
	}
	return httpMethods[strings.ToUpper(f[0])]
}

// isHeadingLine title/divide隔threadshapestate（instructiontextcharacter，notispackagebody）。
func isHeadingLine(l string) bool {
	t := strings.TrimSpace(l)
	return strings.HasPrefix(t, "===") || strings.HasPrefix(t, "---") ||
		strings.HasPrefix(t, "【") || strings.HasPrefix(t, "#") ||
		strings.HasPrefix(t, "**") || strings.HasPrefix(t, "（")
}

// looksRawHTTP returnonetransformafterstillisstandardrequestrowjustrecognizeismentiongetsuccess。
func looksRawHTTP(s string) bool {
	first := strings.TrimSpace(strings.SplitN(s, "\n", 2)[0])
	_, _, ok := splitRequestLine(first)
	return ok && hasHostLine(s)
}
