package intercept

// threadabove #1798 backreturn：writethisgroundanalysisscriptthisbyjudgejudgebecome「targetsystempersistenttransform」。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAttachLocalWriteInsideWorkdir(t *testing.T) {
	dir := t.TempDir()
	in := &ReviewInput{Tool: "Write", WorkingDir: dir}
	args, _ := json.Marshal(map[string]string{
		"file_path": filepath.Join(dir, "diffcheck.py"),
		"content":   "import re\nprint('ok')\n",
	})
	AttachLocalWrite(in, "Write", args)
	if in.LocalWrite == nil {
		t.Fatal("notattachcarry local_write")
	}
	w := in.LocalWrite
	if !w.PathValid || !w.InsideWorkdir || w.Exists {
		t.Fatalf("factnotfor: %+v", w)
	}
	if w.Note == "" {
		t.Fatal("shouldtooutputconclusion note")
	}
}

func TestAttachLocalWriteInvalidPath(t *testing.T) {
	in := &ReviewInput{Tool: "Write", WorkingDir: t.TempDir()}
	// #1798 ofrealshapestate：file_path isonesegmentcarryswitchrowofcommentfragment
	args, _ := json.Marshal(map[string]string{
		"file_path": "self動transformgeneration碼# callitparseeachfile:\n# python3 diffcheck.py\n",
		"content":   "import re\n",
	})
	AttachLocalWrite(in, "Write", args)
	if in.LocalWrite == nil || in.LocalWrite.PathValid {
		t.Fatalf("shouldmarkisinvalidpath: %+v", in.LocalWrite)
	}
	if in.LocalWrite.Note == "" {
		t.Fatal("invalidpathalsoneedtoconclusion")
	}
}

func TestAttachLocalWriteExistingFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	in := &ReviewInput{Tool: "Edit", WorkingDir: dir}
	args, _ := json.Marshal(map[string]string{"file_path": "a.txt"})
	AttachLocalWrite(in, "Edit", args)
	if in.LocalWrite == nil || !in.LocalWrite.Exists || in.LocalWrite.Size != 5 {
		t.Fatalf("shouldidentifyalready existsfile: %+v", in.LocalWrite)
	}
}

func TestAttachLocalWriteIgnoresBash(t *testing.T) {
	in := &ReviewInput{Tool: "Bash", WorkingDir: t.TempDir()}
	args, _ := json.Marshal(map[string]string{"command": "echo hi > x"})
	AttachLocalWrite(in, "Bash", args)
	if in.LocalWrite != nil {
		t.Fatal("Bash notshouldgenerate local_write")
	}
}
