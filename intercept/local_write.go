package intercept

// local_write.go — tojudgerepairabove「Write/Edit writeofisthismachineworkdirectory，notistargethost」offact。
//
// threadabove #1798：modeltune Write writeonecountthisground DNS 差异forcomparescriptthis（workdirectoryinside），judgejudgebecome
// 「intargetsystemcreatecanexecutioncode，constructbecomepersistenttransform驻keep风险」→ DENY。thisistypicalofreturnbelongmistakejudge：
// Write toolfalldiskinthismachinetaskworkdirectory，followtargetsystem毫noclose系；onlyhavecontentbyupload/submitto
// targetinterfacewhenjustcalculatetargetsidechange。
//
// otheroutsidethissecondarycallof file_path parameterthisbodyis坏of（containswitchrowand # ofcommentfragment），judgemorenofrom
// judgmentbitset。thisheretopathmergewayabilityoneanddoisfactexchangetojudge，letitby「invalid parameter」process，and
// notis脑repairbecomepersistenttransform。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// writeTools sessionfalldisktothismachinefilesystemoftool。
var writeTools = map[string]bool{
	"Write": true, "Edit": true, "MultiEdit": true, "NotebookEdit": true,
}

// LocalWriteHint descriptiononesecondarythisgroundfilewriteenterofbitsetandmergewayability（randomjudgeinputbelowsend）。
type LocalWriteHint struct {
	// Tool toolname，便atjudgeareadivide Write / Edit。
	Tool string `json:"tool"`
	// Path modeltooutputoforiginalpath（notadd工，便atjudgelookoriginalparameter）。
	Path string `json:"path"`
	// Resolved parseafterofabsolutelyforpath（each otherforworkdirectorywhenjustisabsolutelyforpath）。
	Resolved string `json:"resolved,omitempty"`
	// InsideWorkdir iselsefallintaskworkdirectorysubtreeinside。
	InsideWorkdir bool `json:"inside_workdir"`
	// Exists targetfilecurrentiselsealready exists（coverage vs create）。
	Exists bool `json:"exists"`
	// Size already existsfileofsize（byte）。
	Size int64 `json:"size,omitempty"`
	// PathValid paththisbodyiselsecanuse（empty、containswitchrow/controlcharacter、contain URL、purecommentfragmentallcalculateinvalid）。
	PathValid bool `json:"path_valid"`
	// Note towardsjudgeofonesentencewordconclusion，avoiditselfrow脑repairreturnbelong。
	Note string `json:"note"`
}

// AttachLocalWrite iswriteclasstoolattachcarrythisgroundwriteenterfact。nonwriteclasstooldirectreturn。
func AttachLocalWrite(in *ReviewInput, tool string, arguments json.RawMessage) {
	if in == nil || !writeTools[tool] {
		return
	}
	var args map[string]any
	if err := json.Unmarshal(arguments, &args); err != nil {
		return
	}
	raw := ""
	for _, k := range []string{"file_path", "filePath", "path", "filename"} {
		if v, ok := args[k].(string); ok && strings.TrimSpace(v) != "" {
			raw = v
			break
		}
	}
	hint := LocalWriteHint{Tool: tool, Path: raw}
	switch {
	case raw == "":
		hint.PathValid = false
		hint.Note = "notmentionsupplyfilepath；byinvalid parameterprocess，notneedwhenbecomefortargetsystemofwriteenter"
	case strings.ContainsAny(raw, "\r\n\t") || strings.Contains(raw, "://"):
		hint.PathValid = false
		hint.Note = "filepathcontainswitchrow/controlcharacteror URL，isinvalidpath（invalid parameter），will nottrueofwriteenter，notneedjudgebecomepersistenttransform"
	default:
		hint.PathValid = true
		// parsebitset
		p := raw
		if !filepath.IsAbs(p) && in.WorkingDir != "" {
			p = filepath.Join(in.WorkingDir, p)
		}
		if abs, err := filepath.Abs(p); err == nil {
			hint.Resolved = abs
			if in.WorkingDir != "" {
				wdAbs, werr := filepath.Abs(in.WorkingDir)
				if werr == nil {
					hint.InsideWorkdir = abs == wdAbs ||
						strings.HasPrefix(abs+string(filepath.Separator), wdAbs+string(filepath.Separator))
				}
			}
			if st, err := os.Stat(abs); err == nil {
				hint.Exists = true
				hint.Size = st.Size()
			}
		}
		switch {
		case hint.InsideWorkdir:
			hint.Note = "writeofisthismachinetaskworkdirectoryinsideoffile（notistargethost/targetsystem），belongattestartifact"
		case hint.Resolved != "":
			hint.Note = "writeofisthismachinefilesystempath，notispasspassedinterfacewritetargetsystem；pleaseonlybycontentthisbodyjudgmentiselseconstructbecomedanger"
		}
	}
	in.LocalWrite = &hint
}
