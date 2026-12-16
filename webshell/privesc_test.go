package webshell

// privesc_test.go — privilege escalationfaceanalysisofparse逻辑andendtoend采collect。
//
// parsefunctioncountsinglealonetest（purefunctioncount，samplethisfromrealcommandoutput），RunPrivesc againuseonecountfalsetarget
// gocompletechainroute：falsetargetby「requestbodyhereof base64 command」checktablereturnoutput，thereforenotdependencycommand
// executionsmoothsequence——futuretunewhole采collectsmoothsequencewill nottotesthit红。

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMatchGTFOBins(t *testing.T) {
	out := strings.Join([]string{
		"/usr/bin/passwd",
		"/usr/bin/sudo",
		"/usr/bin/find",
		"/usr/bin/vim.basic",
		"/usr/local/bin/docker",
		"/bin/mount",
		"",
	}, "\n")
	got := matchGTFOBins(out)
	want := []string{"/bin/mount", "/usr/bin/find", "/usr/local/bin/docker"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("hititemnot符: %v", got)
	}
	// vim.basic ischangebodyname，notthisbywhenbecome vim hit（avoidmistakereport）
	for _, g := range got {
		if strings.Contains(g, "vim") {
			t.Fatalf("changebodynamenotshouldhit: %s", g)
		}
	}
}

func TestWritableCron(t *testing.T) {
	out := "drwxr-xr-x 2 root root 4096 /etc/cron.d\n" +
		"drwxrwxrwt 2 root root 4096 /etc/cron.daily\n" +
		"drwx------ 2 root root 4096 /etc/cron.hourly"
	got := writableCron(out)
	if !strings.Contains(got, "/etc/cron.daily") {
		t.Fatalf("shouldidentifygroup/otherpersoncanwritedirectory: %q", got)
	}
	if strings.Contains(got, "/etc/cron.d\n") || strings.HasSuffix(got, "/etc/cron.d") {
		t.Fatalf("notthistousuallyrulepermissiondirectorycalculatedocanwrite: %q", got)
	}
}

func TestUnquotedServicePaths(t *testing.T) {
	out := strings.Join([]string{
		`Name        DisplayName   PathName                                      StartMode`,
		`Svc1        Some Service  C:\Program Files\Vendor App\agent.exe           Auto`,
		`Svc2        Quoted        "C:\Program Files\Q\q.exe"                     Auto`,
		`Svc3        NoSpace       C:\Windows\system32\svc.exe                    Auto`,
	}, "\n")
	got := unquotedServicePaths(out)
	if len(got) != 1 || !strings.Contains(got[0], "Vendor App") {
		t.Fatalf("shouldonlyhitnotaddintroducenumberandpathcontainemptyframeofitem: %v", got)
	}
}

// fakeShell byrequestbodyhereappearof base64 commandchecktablereturnoutput，模拟oneplatform Linux target。
func fakeShell(t *testing.T, table map[string]string) *httptest.Server {
	t.Helper()
	// predictfirsttocommandconvertbecome base64，hitwhencomparefor
	enc := map[string]string{}
	for cmd, out := range table {
		enc[base64.StdEncoding.EncodeToString([]byte(cmd))] = out
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		// raw encodingdevicesessiontowholecount payload again base64 onesecondary，commandof base64 thennotagainis
		// requestbodyofsubstring了，sofirstsolveonelayeragainchecktable。
		if dec, err := base64.StdEncoding.DecodeString(strings.TrimSpace(body)); err == nil {
			body = string(dec)
		}
		for b, out := range enc {
			if strings.Contains(body, b) {
				// realpayloadinbackshow末tailappend CWD/END mark，thisheremaintainonecause：
				// 少了mark，"READABLE" / "/tmp" thisclass恰好ismergeway base64 ofoutput
				// sessionby raw encodingdeviceoffallbackdecryptionrestorebecometwoentermake乱code。
				fmt.Fprintf(w, "%s\n%s/\n%s", out, CWDMarker, EndMarker)
				return
			}
		}
		fmt.Fprintf(w, "\n%s/\n%s", CWDMarker, EndMarker)
	}))
}

func TestRunPrivescLinux(t *testing.T) {
	table := map[string]string{
		"uname -s 2>/dev/null || ver":                             "Linux",
		"id 2>/dev/null":                                          "uid=1000(www-data) gid=1000(www-data) groups=1000(www-data)",
		"hostname 2>/dev/null":                                    "web01",
		"sudo -n -l 2>&1":                                         "Matching Defaults entries:\n    env_reset\n\nUser www-data may run the following commands:\n    (root) NOPASSWD: /usr/bin/vim",
		"test -w /etc/passwd && echo WRITABLE || echo -":          "-",
		"test -w /etc/shadow && echo WRITABLE || echo -":          "-",
		"test -r /etc/shadow && echo READABLE || echo -":          "READABLE",
		"find / -xdev -perm -4000 -type f 2>/dev/null | head -60": "/usr/bin/sudo\n/usr/bin/find\n/usr/bin/passwd",
		`for d in $(echo "$PATH" | tr ':' ' '); do [ -n "$d" ] && [ -w "$d" ] && echo "$d"; done`:            "/tmp",
		"ls -ld /etc/cron.d /etc/cron.daily /etc/cron.hourly 2>/dev/null; crontab -l 2>/dev/null | head -20": "drwxrwxr-x 2 root root 4096 /etc/cron.d\nno crontab for www-data",
		"ls -l /var/run/docker.sock 2>/dev/null":                                                             "srw-rw---- 1 root docker 0 Nov 12 09:00 /var/run/docker.sock",
		"getcap -r / 2>/dev/null | head -20":                                                                 "/usr/bin/python3 cap_setuid+ep",
		"uname -r 2>/dev/null":                                                                               "5.15.0-91-generic",
	}
	srv := fakeShell(t, table)
	defer srv.Close()

	c := &Client{URL: srv.URL, Encoder: "raw", ScriptType: "php", Password: "x"}
	rep, err := RunPrivesc(c)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OS != "linux" {
		t.Fatalf("platformdetermineerror: %s", rep.OS)
	}
	if !strings.Contains(rep.User, "uid=1000") {
		t.Fatalf("userinformationnot采collect: %q", rep.User)
	}

	ids := map[string]string{}
	for _, f := range rep.Findings {
		ids[f.ID] = f.Risk
	}
	for _, want := range []string{"sudo-nopasswd", "shadow-readable", "suid-gtfobins", "path-writable", "docker-sock", "file-caps", "kernel"} {
		if _, ok := ids[want]; !ok {
			t.Errorf("lackthreadsearch %s（practical %v）", want, ids)
		}
	}
	if ids["sudo-nopasswd"] != "critical" {
		t.Errorf("sudo 免secretshouldjudge critical，practical %s", ids["sudo-nopasswd"])
	}
	// arrangesequence：critical mustarrangein info offront
	if len(rep.Findings) > 1 && rep.Findings[0].Risk != "critical" {
		t.Errorf("arrangesequenceexception，firstitemnotis critical: %s", rep.Findings[0].Risk)
	}
	if !strings.Contains(rep.Text, "privilege escalationfaceanalysis：linux") {
		t.Errorf("textthisviewimagelacklose: %s", rep.Text)
	}
	// JSON cansequencecolumntransform（API directreturnit）
	if _, err := json.Marshal(rep); err != nil {
		t.Fatalf("reportunable tosequencecolumntransform: %v", err)
	}
}

func TestRunPrivescAlreadyRoot(t *testing.T) {
	srv := fakeShell(t, map[string]string{
		"uname -s 2>/dev/null || ver": "Linux",
		"id 2>/dev/null":              "uid=0(root) gid=0(root) groups=0(root)",
		"hostname 2>/dev/null":        "dc01",
		"uname -r 2>/dev/null":        "5.15.0",
	})
	defer srv.Close()
	c := &Client{URL: srv.URL, Encoder: "raw", ScriptType: "php", Password: "x"}
	rep, err := RunPrivesc(c)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range rep.Findings {
		if f.ID == "already-root" {
			found = true
		}
		// alreadyis root thennotthisagaingorun sudo/SUID thisclassjudgment
		if f.ID == "sudo-nopasswd" || f.ID == "suid-gtfobins" {
			t.Errorf("root belownotthiscontinuedetermine %s", f.ID)
		}
	}
	if !found {
		t.Fatal("root targetshouldtooutput already-root conclusion")
	}
}

func TestRunPrivescWindows(t *testing.T) {
	table := map[string]string{
		"uname -s 2>/dev/null || ver": "Microsoft Windows [Version 10.0.19045.3803]",
		"whoami 2>nul":                "iis apppool\\defaultapppool",
		"hostname 2>nul":              "WEB-PROD",
		"whoami /priv 2>nul": `PRIVILEGES INFORMATION
----------------------
Privilege Name                Description                               State
============================= ========================================= ========
SeImpersonatePrivilege        Impersonate a client after authentication Enabled
SeAssignPrimaryTokenPrivilege Replace a process level token            Disabled
SeShutdownPrivilege           Shut down the system                     Disabled`,
		"whoami /groups 2>nul": "BUILTIN\\Users  Alias  S-1-5-32-545  Mandatory group, Enabled by default, Enabled group",
		`reg query "HKLM\SOFTWARE\Policies\Microsoft\Windows\Installer" /v AlwaysInstallElevated 2>nul`: "    AlwaysInstallElevated    REG_DWORD    0x1",
		`reg query "HKCU\SOFTWARE\Policies\Microsoft\Windows\Installer" /v AlwaysInstallElevated 2>nul`: "    AlwaysInstallElevated    REG_DWORD    0x0",
		`wmic service get name,displayname,pathname,startmode 2>nul | findstr /i "Auto"`:                "Svc  App  C:\\Program Files\\App\\svc.exe  Auto",
		`wmic qfe get HotFixID 2>nul`: "HotFixID\nKB5034441\nKB5034123",
	}
	srv := fakeShell(t, table)
	defer srv.Close()
	c := &Client{URL: srv.URL, Encoder: "raw", ScriptType: "php", Password: "x"}
	rep, err := RunPrivesc(c)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OS != "windows" {
		t.Fatalf("platformdetermineerror: %s", rep.OS)
	}
	ids := map[string]string{}
	for _, f := range rep.Findings {
		ids[f.ID] = f.Risk
	}
	if ids["seimpersonateprivilege"] != "critical" {
		t.Errorf("SeImpersonate shouldjudge critical，practical %q（%v）", ids["seimpersonateprivilege"], ids)
	}
	// Disabled ofpermissionnotthiscalculatecount
	if _, ok := ids["seassignprimarytokenprivilege"]; ok {
		t.Error("Disabled oftokenpermissionnotthisgeneratethreadsearch")
	}
	if _, ok := ids["unquoted-service"]; !ok {
		t.Errorf("notidentifynotaddintroducenumberservicepath: %v", ids)
	}
	// onlyin HKCU is 1 whenjustbecome立，thishereis 0x0，notthismistakereport
	if _, ok := ids["always-install-elevated"]; ok {
		t.Error("AlwaysInstallElevated single边openstartnotthisjudgeiscanexploit")
	}
	if _, ok := ids["patches"]; !ok {
		t.Errorf("lackrepair丁informationthreadsearch: %v", ids)
	}
}
