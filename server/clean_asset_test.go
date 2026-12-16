package server

// threadabovebackreturn：taskdescriptionherebyplatforminjectionofuploadattachitemchunk（path+worker pointintroduce）
// notshouldappearindeliverreportofsealface/assetcolumntablehere。

import (
	"strings"
	"testing"
)

func TestCleanAssetDesc(t *testing.T) {
	raw := "forthiscountsmalljourneysequencereversecompileofsourcecodeenterrowaudit\n【uploadfile（absolutelyforpath）】 worker canuse Read/Bash bypathopen：\n- /opt/mixcx/data/drafts/3e4a5b98-2080-44ee-8865-3575666af332/uploads/4.rar（2.3 MB）"
	want := "forthiscountsmalljourneysequencereversecompileofsourcecodeenterrowaudit"
	if got := cleanAssetDesc(raw); got != want {
		t.Fatalf("cleanAssetDesc = %q, want %q", got, want)
	}
	// generalpassdescriptionnotreceiveaffect
	if got := cleanAssetDesc("测试 http://www.zjmiit.com"); got != "test http://www.zjmiit.com" {
		t.Fatalf("generalpassdescriptionbymistakechange: %q", got)
	}
	// only剩insidedepartmentchunkwhenbackexitoriginaltext（notproduceemptyasset）
	only := "【uploadfile（absolutelyforpath）】\n- /opt/mixcx/data/drafts/x/uploads/a.rar"
	if got := cleanAssetDesc(only); got != only {
		t.Fatalf("剥emptywhenshouldbackexitoriginaltext: %q", got)
	}
	// carrydomainofcorrectusuallydescription + attachitemchunk：domainkeep
	mix := "for www.example.com ofpenetration testing\n【uploadfile（absolutelyforpath）】 worker canuse Read/Bash open：\n- /opt/mixcx/data/drafts/y/uploads/b.zip（1 KB）"
	if got := cleanAssetDesc(mix); got != "for www.example.com ofpenetration testing" {
		t.Fatalf("混mergedescriptionclear洗wrong: %q", got)
	}
}

// threadabovebackreturn（12-02）：sealfacesystemnamego cleanCoverName，anditnotrecognizeplatforminjectionchunk，
// guidecauseassettablealready净transform、sealfacestillshowwholesegment【uploadfile…】+ /opt path。
func TestCoverNameStripsUploadBlock(t *testing.T) {
	raw := "forthiscountsmalljourneysequencereversecompileofsourcecodeenterrowaudit\n【uploadfile（absolutelyforpath）】 worker canuse Read/Bash bypathopen：\n- /opt/mixcx/data/drafts/3e4a5b98/uploads/4.rar（2.3 MB）"
	got := cleanCoverName(cleanAssetDesc(raw))
	if strings.Contains(got, "uploadfile") || strings.Contains(got, "/opt/mixcx") {
		t.Fatalf("sealfacesystemnamestillcontaininsidedepartmentchunk: %q", got)
	}
	if got != "forthiscountsmalljourneysequencereversecompileofsourcecodeenterrowaudit" {
		t.Fatalf("sealfacesystemname = %q", got)
	}
}
