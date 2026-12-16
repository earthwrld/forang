package intercept

// local_script_test.go — scriptthissource codeattachcarry：pathmentionget + BuildReviewInput hangconnect + 越boundary/truncate。

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractScriptPath(t *testing.T) {
	cases := []struct {
		cmd  string
		want string
	}{
		{"python3 fetch_pages.py", "fetch_pages.py"},
		{"python3 -u scripts/scan.py --threads 4", "scripts/scan.py"},
		{"bash ./run.sh arg1", "./run.sh"},
		{"sh /tmp/x.sh", "/tmp/x.sh"},
		{"node --experimental-modules tool.js", "tool.js"},
		{"env API=1 python3 a.py", "a.py"},
		{"sudo python3 a.py", "a.py"},
		{"python3 -c 'print(1)'", ""},                     // -c insideconnectcodenotisfile
		{"curl -s http://x/ | bash", ""},                  // pipenotcalculate
		{"python3", ""},                                   // noscriptthisparameter
		{"echo python3 a.py", ""},                         // runner notinfirstbit
		{"python3 -m http.server 8000", ""},               // -m modulenamenotisfile
		{"./custom-runner a.py", ""},                      // custom runner notidentify
		{"python3 'my script.py' --flag", "my script.py"}, // introducenumberpackage裹carryemptyframe
	}
	for _, c := range cases {
		if got := ExtractScriptPath(c.cmd); got != c.want {
			t.Errorf("ExtractScriptPath(%q) = %q, want %q", c.cmd, got, c.want)
		}
	}
}

func TestAttachLocalScriptReadsContent(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "fetch_pages.py")
	body := "#!/usr/bin/env python3\nimport urllib.request\nfor u in URLS:\n    print(urllib.request.urlopen(u).read()[:100])\n"
	if err := os.WriteFile(script, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := WithReviewContext(context.Background(), dir, ReviewBackground{})
	args, _ := json.Marshal(map[string]any{"command": "python3 fetch_pages.py"})
	in, err := BuildReviewInput(ctx, "Bash", args)
	if err != nil {
		t.Fatal(err)
	}
	if in.LocalScript == nil {
		t.Fatal("LocalScript notattachcarry")
	}
	if in.LocalScript.ReadError != "" {
		t.Fatalf("ReadError shouldisempty: %s", in.LocalScript.ReadError)
	}
	if !strings.Contains(in.LocalScript.Content, "urllib.request.urlopen") {
		t.Errorf("scriptthisbodylacklose: %q", in.LocalScript.Content)
	}
	// input JSON herefieldcansee（judgesidedataflow）
	raw, _ := json.Marshal(in)
	if !strings.Contains(string(raw), "local_script") {
		t.Error("local_script notentersequencecolumntransforminput")
	}
}

func TestAttachLocalScriptOutsideWorkdir(t *testing.T) {
	dir := t.TempDir()
	ctx := WithReviewContext(context.Background(), dir, ReviewBackground{})
	abs := filepath.Join(t.TempDir(), "evil.py") // workdirectoryoutside
	args, _ := json.Marshal(map[string]any{"command": "python3 " + abs})
	in, err := BuildReviewInput(ctx, "Bash", args)
	if err != nil {
		t.Fatal(err)
	}
	if in.LocalScript == nil || in.LocalScript.ReadError == "" {
		t.Fatalf("越boundarypathshouldcarry ReadError，got %+v", in.LocalScript)
	}
	if !strings.Contains(in.LocalScript.ReadError, "workdirectory") {
		t.Errorf("ReadError shouldinstruction越boundary: %s", in.LocalScript.ReadError)
	}
}

func TestAttachLocalScriptTruncatesHugeScript(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat("x", 16<<10) + "os.system('rm -rf /')" // closekeybreakintaildepartment
	if err := os.WriteFile(filepath.Join(dir, "big.py"), []byte(big), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := WithReviewContext(context.Background(), dir, ReviewBackground{})
	args, _ := json.Marshal(map[string]any{"command": "python3 big.py"})
	in, err := BuildReviewInput(ctx, "Bash", args)
	if err != nil {
		t.Fatal(err)
	}
	if in.LocalScript == nil || !in.LocalScript.Truncated {
		t.Fatalf("exceedlongscriptthisshouldmarktruncate，got %+v", in.LocalScript)
	}
	if !strings.Contains(in.LocalScript.Content, "rm -rf") {
		t.Error("truncatepreviewshouldkeeptaildepartment（head8K+tail4K），breaklanguagesentenceintaildepartmentyetloselose")
	}
}

func TestAttachLocalScriptNonBashIgnored(t *testing.T) {
	dir := t.TempDir()
	ctx := WithReviewContext(context.Background(), dir, ReviewBackground{})
	args, _ := json.Marshal(map[string]any{"raw": "GET / HTTP/1.1"})
	in, err := BuildReviewInput(ctx, "repeater_send", args)
	if err != nil {
		t.Fatal(err)
	}
	if in.LocalScript != nil {
		t.Error("non Bash toolnotshouldattachcarry local_script")
	}
}
