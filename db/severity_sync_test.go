package db

// threadabovebackreturn：reportbodyhereofleveldo not（"strictheavyetclevel：highdanger"）fromnotbackwrite severity field，
// buildbecome"taskdiscoveryshowhighdanger、retest/somemoduleshowindanger"ofnotonecause。

import "testing"

func TestExtractSeverityFromReport(t *testing.T) {
	cases := map[string]string{
		"## 概述\n**strictheavyetclevel：highdanger（high）**。manageby：暴露facebig": "high",
		"**strictheavyetclevel：High（highdanger）**。manageby：":            "high",
		"strictheavyetclevel：indanger（Medium）**。manageby：login墙currentvalid":     "medium",
		"strictheavyetclevel**: Medium（indanger）**":             "medium",
		"**strictheavyetclevel**：**High（highdanger）**｜excellentfirstlevel 9":      "high",
		"strictheavyetclevel：low**。manageby：onlyleakdeploy拓扑class元information":        "low",
		"strictheavyetclevel：critical（strictheavy）":                "critical",
		"strictheavyetclevel：critical":                          "critical",
		"（bodyherenoanyleveldo notdeclaration）":                    "",
	}
	for report, want := range cases {
		if got := extractSeverityFromReport(report); got != want {
			t.Errorf("extract(%q) = %q, want %q", report[:minStr(20, len(report))], got, want)
		}
	}
}

func minStr(a, b int) int {
	if a < b {
		return a
	}
	return b
}
