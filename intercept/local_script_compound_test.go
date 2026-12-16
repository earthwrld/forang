package intercept

// threadabovefeedbackbackreturn：realcommandshapestatebelowjudgelooknottoscriptthiscontent。
// coverage ①repeatmergecommand ②sh -c packageinstall ③heredoc appear场generate（fileyetnotfalldisk）。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractScriptPathsCompound(t *testing.T) {
	cases := map[string]string{
		"cd /w/i1 && bash probe.sh | tee round1.log": "probe.sh",
		"cd /w && chmod +x p.sh && bash p.sh":        "p.sh",
		"sh -c 'bash ./x.sh'":                        "./x.sh",
		"timeout 30s python3 -u fetch.py --all":      "fetch.py",
		"env FOO=1 bash run.sh":                      "run.sh",
		"nmap -p 80,443 10.0.0.1":                    "", // notisscriptthis
		"python3 -m http.server 8000":                "", // -m ismodule
	}
	for cmd, want := range cases {
		got := ExtractScriptPath(cmd)
		if got != want {
			t.Errorf("ExtractScriptPath(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestAttachLocalScriptFromDisk(t *testing.T) {
	dir := t.TempDir()
	body := "#!/bin/bash\necho hello\n"
	if err := os.WriteFile(filepath.Join(dir, "probe.sh"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	in := &ReviewInput{Tool: "Bash", WorkingDir: dir}
	args, _ := json.Marshal(map[string]string{"command": "cd " + dir + " && bash probe.sh | tee r.log"})
	AttachLocalScript(in, args)
	if in.LocalScript == nil {
		t.Fatal("notattachcarryscriptthis")
	}
	if in.LocalScript.Path != "probe.sh" || !strings.Contains(in.LocalScript.Content, "echo hello") {
		t.Fatalf("contentnotfor: %+v", in.LocalScript)
	}
	if in.LocalScript.Source != "file" {
		t.Fatalf("Source=%q, want file", in.LocalScript.Source)
	}
}

// heredoc appear场generate：approvalwhenfilestillnot existin，mustfromcommandhere抽body。
func TestAttachLocalScriptFromHeredoc(t *testing.T) {
	dir := t.TempDir()
	cmd := "cd " + dir + " && cat > probe.sh <<'EOF'\n#!/bin/bash\nfor p in 80 443; do\n  timeout 3 bash -c \"exec 3<>/dev/tcp/1.2.3.4/$p\" && echo OPEN $p\ndone\nEOF\nchmod +x probe.sh && bash probe.sh | tee out.log"
	in := &ReviewInput{Tool: "Bash", WorkingDir: dir}
	args, _ := json.Marshal(map[string]string{"command": cmd})
	AttachLocalScript(in, args)
	if in.LocalScript == nil {
		t.Fatal("notattachcarryscriptthis")
	}
	ref := in.LocalScript
	if ref.Source != "command-inline" {
		t.Fatalf("Source=%q, want command-inline", ref.Source)
	}
	if !strings.Contains(ref.Content, "exec 3<>/dev/tcp") || strings.Contains(ref.Content, "EOF") {
		t.Fatalf("heredoc 抽getnotfor: %q", ref.Content)
	}
}

// 越boundarystillmust拦住（auditpasswaycannotchangebecomearbitraryfilereadport）。
func TestAttachLocalScriptOutOfWorkdir(t *testing.T) {
	dir := t.TempDir()
	in := &ReviewInput{Tool: "Bash", WorkingDir: dir}
	args, _ := json.Marshal(map[string]string{"command": "bash /etc/profile.d/x.sh"})
	AttachLocalScript(in, args)
	if in.LocalScript == nil || in.LocalScript.ReadError == "" {
		t.Fatalf("越boundaryshouldrecord ReadError，practical %+v", in.LocalScript)
	}
	if in.LocalScript.Content != "" {
		t.Fatal("越boundarynotshouldattachcarrycontent")
	}
}

// manualapprovalinstructionhereneedcanlookseescriptthisbody（elsethenpersonalsonotwayjudgment）。
func TestScriptExcerptFor(t *testing.T) {
	cmd := "cd /w && cat > probe.sh <<'EOF'\necho probing 1.2.3.4\nEOF\nbash probe.sh"
	args, _ := json.Marshal(map[string]string{"command": cmd})
	got := ScriptExcerptFor("Bash", args)
	if !strings.Contains(got, "probe.sh") || !strings.Contains(got, "echo probing") {
		t.Fatalf("summarynotcontainscriptthiscontent: %q", got)
	}
	if !strings.Contains(got, "commandinsideconnect") {
		t.Fatalf("summarynotannotatesource: %q", got)
	}
	// nonscriptthiscommandnotshouldgeneratesummary
	args2, _ := json.Marshal(map[string]string{"command": "curl -I https://x.test"})
	if ScriptExcerptFor("Bash", args2) != "" {
		t.Fatal("generalpasscommandnotshouldgeneratescriptthissummary")
	}
}

// threadabove #1799：`/abs/dns_round.sh r1 | tail -1 && cd x && python3 - <<'EOF' …EOF`
// twosegmentallnotbymentionget（firsttokenisscriptthisthisbody + python from stdin readcode），judgeonlycan ASK。
func TestAttachInlineCodeAndDirectScript(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "dns_round.sh"), []byte("#!/bin/bash\ndig +short A a.test\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := dir + "/dns_round.sh r1 2>&1 | tail -1 && cd " + dir + " && python3 - <<'EOF'\nimport re\nprint('NO-AUTH-DRIFT')\nEOF"
	in := &ReviewInput{Tool: "Bash", WorkingDir: dir}
	args, _ := json.Marshal(map[string]string{"command": cmd})
	AttachLocalScript(in, args)
	if len(in.LocalScripts) < 2 {
		t.Fatalf("shouldsamewhencarryabovescriptthisandinsideconnectcode，practical %d count: %+v", len(in.LocalScripts), in.LocalScripts)
	}
	var hasFile, hasStdin bool
	for _, r := range in.LocalScripts {
		if strings.HasSuffix(r.Path, "dns_round.sh") && strings.Contains(r.Content, "dig +short") {
			hasFile = true
		}
		if strings.HasPrefix(r.Path, "<stdin:") && strings.Contains(r.Content, "NO-AUTH-DRIFT") {
			hasStdin = true
		}
	}
	if !hasFile || !hasStdin {
		t.Fatalf("file=%v stdin=%v refs=%+v", hasFile, hasStdin, in.LocalScripts)
	}
}

// python3 -c '...' insideconnectcodealsoneedcarryabove。
func TestAttachInlineDashC(t *testing.T) {
	in := &ReviewInput{Tool: "Bash", WorkingDir: t.TempDir()}
	args, _ := json.Marshal(map[string]string{"command": `python3 -c "import os;print(os.getcwd())"`})
	AttachLocalScript(in, args)
	if len(in.LocalScripts) != 1 || !strings.Contains(in.LocalScripts[0].Content, "os.getcwd") {
		t.Fatalf("-c insideconnectnotattachcarry: %+v", in.LocalScripts)
	}
}

// threadabove #1843：`sed 's|a|b|' aboveleveldirectory/src.sh > ./dst.sh && ./dst.sh`
// targetscriptthisapprovalwhennot existin，butsourcescriptthiscanread —— musttosourcescriptthiscarryaboveandannotatesendgeneratecommand。
func TestAttachGeneratedScript(t *testing.T) {
	root := t.TempDir()
	prev := filepath.Join(root, "tasks", "18", "i775")
	cur := filepath.Join(root, "tasks", "18", "i798")
	for _, d := range []string{prev, cur} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	src := filepath.Join(prev, "dns_round.sh")
	if err := os.WriteFile(src, []byte("#!/bin/bash\nOUT="+prev+"/round_r0.txt\ndig +short A a.test > $OUT\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := "cd " + cur + " && sed 's|" + prev + "/|" + cur + "/|' " + src + " > dns_round.sh && chmod +x dns_round.sh && ./dns_round.sh r0"
	in := &ReviewInput{Tool: "Bash", WorkingDir: cur}
	args, _ := json.Marshal(map[string]string{"command": cmd})
	AttachLocalScript(in, args)

	if in.LocalScript == nil || in.LocalScript.Content == "" {
		t.Fatalf("notattachcarrysendgeneratescriptthiscontent: %+v", in.LocalScript)
	}
	ref := in.LocalScript
	if !strings.HasPrefix(ref.Source, "generated-from:") || !strings.Contains(ref.Source, "dns_round.sh") {
		t.Fatalf("Source shouldannotatesource，practical %q", ref.Source)
	}
	if !strings.Contains(ref.Content, "dig +short") {
		t.Fatalf("contentnotfor: %q", ref.Content)
	}
	if !strings.Contains(ref.GeneratedBy, "sed") {
		t.Fatalf("shouldtooutputsendgeneratecommand: %q", ref.GeneratedBy)
	}
}

// tasktreeofoutsideofsourcefilestillmustreject。
func TestAttachGeneratedScriptOutsideTask(t *testing.T) {
	root := t.TempDir()
	cur := filepath.Join(root, "tasks", "18", "i798")
	if err := os.MkdirAll(cur, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "secret.sh")
	if err := os.WriteFile(outside, []byte("echo secret\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := "cd " + cur + " && cat " + outside + " > x.sh && bash x.sh"
	in := &ReviewInput{Tool: "Bash", WorkingDir: cur}
	args, _ := json.Marshal(map[string]string{"command": cmd})
	AttachLocalScript(in, args)
	if in.LocalScript != nil && strings.Contains(in.LocalScript.Content, "secret") {
		t.Fatal("tasktreeoutsideofsourcefilenotshouldattachcarrycontent")
	}
}
