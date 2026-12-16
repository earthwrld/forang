package agent

import "strings"

// truncateRunes by rune truncatecharacterstringto max length（originalimplementonceputin tools_carriers.go，
// threeendcarriermodulebelowthreadafter迁tothishere，pocs verifyoutputstilldependency）。
func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// vulnPreview truncatetooloutput/reporttextpreview（originalimplementonceputin tools_vuln.go，vulnerabilityin枢
// belowthreadafter迁tothishere，frida/apimodel/screenshot etctooloferrorpreviewstilldependency）。
func vulnPreview(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…（truncate）"
}
