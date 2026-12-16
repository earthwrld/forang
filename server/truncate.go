package server

// truncateStr by rune truncatecharacterstringto max length（originalimplementonceputin server/carriers.go，
// threeendcarriermodulebelowthreadafter迁tothishere，pocs verifyoutputstilldependency）。
func truncateStr(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
