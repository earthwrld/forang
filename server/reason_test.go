package server

import (
	"strings"
	"testing"
)

// threadabovebackreturn：setlevelrelyaccording tooriginalis CVSS+manageby糊become 300 characteronewholesegment，readonelook着累。
func TestBulletizeReason(t *testing.T) {
	raw := "CVSS 5.3（CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:L/I:N/A:N）。reviewconclusion: ①暴露faceiswholegroupinterfaceandnonsinglepoint；②nocredentiali.e.canread，exploitcomplexdegreelow；③butonlyleak元datanot涉andbusinessdatawriteenter"
	score := cvssScorePart(raw)
	if score != "CVSS 5.3（CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:L/I:N/A:N）" {
		t.Fatalf("score segmenterror: %q", score)
	}
	reason := cvssReasonPart(raw)
	if reason == "" || !strings.HasPrefix(reason, "①") {
		t.Fatalf("reason segmenterror: %q", reason)
	}
	pts := bulletizeReason(reason)
	if len(pts) < 3 {
		t.Fatalf("shouldsplitbecome 3 pointbyabove，practical %d: %v", len(pts), pts)
	}
	for _, p := range pts {
		if len([]rune(p)) > 90 {
			t.Errorf("dividepointstillpassedlong(%d character): %s", len([]rune(p)), p)
		}
	}
	// no圈codeofgeneralpasssentencesubalsoneedcansplit
	pts2 := bulletizeReason("thisinterfaceno鉴权。attackonecanbatchvolumeread。affectscopelimitat元data。")
	if len(pts2) < 2 {
		t.Fatalf("generalpasssentenceshouldcansplit: %v", pts2)
	}
	// emptyinputnot panic
	if bulletizeReason("") != nil {
		t.Error("emptyinputshouldreturn nil")
	}
}
