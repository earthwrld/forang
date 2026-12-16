package webshell

// javaext_test.go — Java carrierofprocess/network/databaseplugin。
//
// thisthreecountpluginisforscriptthiscarrier（php/jsp source code）ofetcpriceheavywrite，mostallow易翻车ofnotiscompileandisbackshowformat：
// frontendfaceboardbyscriptthispluginthatset JSON structureparse（procs / open / columns+rows），fieldone漂move
// thenis「faceboardemptywhitebutinterface 200」。sotestheavypointputinstructureassertabove，andnotis「canrunthenrow」。

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestJavaPayloadProcList processcolumntable：structureandscriptthispluginonecause，andsupportby PID/closekeycharacterpassedfilter。
func TestJavaPayloadProcList(t *testing.T) {
	run := javaRunner(t)
	raw := strings.TrimSpace(run("proc", "list", ""))
	if strings.HasPrefix(raw, "ERROR:") {
		t.Fatalf("proc returnerror: %s", raw)
	}
	var got struct {
		OS    string `json:"os"`
		Procs []struct {
			PID  int    `json:"pid"`
			Name string `json:"name"`
			User string `json:"user"`
		} `json:"procs"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("proc outputnotismergeway JSON: %v\n%s", err, head(raw, 300))
	}
	if got.OS != "linux" && got.OS != "win" {
		t.Fatalf("os fieldexception: %q", got.OS)
	}
	if len(got.Procs) == 0 {
		t.Fatal("processcolumntableisempty")
	}
	// 至少needhaveonecountcarrynamecharacterofprocess——namecharacterisemptyinstruction /proc/<pid>/status parsefullhang
	named := 0
	for _, p := range got.Procs {
		if strings.TrimSpace(p.Name) != "" {
			named++
		}
	}
	if named == 0 {
		t.Fatal("allprocessnameallisempty，status parsehaveissue")
	}

	// by PID passedfilter：mustonly剩thatoneitem，and PID precisematch（cannotexittransformbecomefuzzymatch）
	pid := strconv.Itoa(got.Procs[0].PID)
	filtered := strings.TrimSpace(run("proc", "list", pid))
	var one struct {
		Procs []struct {
			PID int `json:"pid"`
		} `json:"procs"`
	}
	if err := json.Unmarshal([]byte(filtered), &one); err != nil {
		t.Fatalf("passedfilterresultnotismergeway JSON: %v\n%s", err, head(filtered, 300))
	}
	if len(one.Procs) != 1 || strconv.Itoa(one.Procs[0].PID) != pid {
		t.Fatalf("by PID %s passedfilterresultexception: %s", pid, head(filtered, 300))
	}
}

// TestJavaPayloadNetList connectioncolumntable：Linux read /proc/net/tcp，Windows go netstat。
// twocountplatformallmustcanparseoutput至少监听item——thismachineruntestwhentotalhave监听port。
func TestJavaPayloadNetList(t *testing.T) {
	run := javaRunner(t)
	raw := strings.TrimSpace(run("net", "list", "", ""))
	if strings.HasPrefix(raw, "ERROR:") {
		t.Fatalf("net list returnerror: %s", raw)
	}
	var conns []struct {
		Proto  string `json:"proto"`
		Local  string `json:"local"`
		Remote string `json:"remote"`
		State  string `json:"state"`
	}
	if err := json.Unmarshal([]byte(raw), &conns); err != nil {
		t.Fatalf("net list outputnotismergeway JSON: %v\n%s", err, head(raw, 300))
	}
	if len(conns) == 0 {
		t.Fatal("connectioncolumntableisempty（netstat / /proc/net/tcp parsecancanfullhang）")
	}
	listen := 0
	for _, c := range conns {
		if c.Local == "" {
			t.Fatalf("local isempty，addresssolvecodehaveissue: %+v", c)
		}
		if strings.Contains(strings.ToUpper(c.State), "LISTEN") {
			listen++
		}
	}
	if listen == 0 {
		t.Logf("notdiscovery LISTEN statusconnection（allowdeviceinsidecancancorrectusually），total %d item", len(conns))
	}
}

// TestJavaPayloadNetScan portscan：foralreadyknow监听portmust扫output open，forsamebatchofcloseportcannotmistakereport。
func TestJavaPayloadNetScan(t *testing.T) {
	run := javaRunner(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("thismachineunable to监听，skippassedscantest:", err)
	}
	defer ln.Close()
	open := ln.Addr().(*net.TCPAddr).Port

	// closedropofforlightport：use 1（tcpmux，appearnetbasethisnotcancan监听），avoidtemporaryportsegmenthere
	// 恰好havedo notofservicein听，guidecausemistakereportassertreversepassedcometotest搞hang
	closed := 1
	raw := strings.TrimSpace(run("net", "scan", "127.0.0.1",
		strconv.Itoa(closed)+","+strconv.Itoa(open)))
	var got struct {
		Host string  `json:"host"`
		Open []int64 `json:"open"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("net scan outputnotismergeway JSON: %v\n%s", err, head(raw, 300))
	}
	if got.Host != "127.0.0.1" {
		t.Fatalf("host backshowexception: %q", got.Host)
	}
	found := false
	for _, p := range got.Open {
		if int(p) == open {
			found = true
		}
		if int(p) == closed {
			t.Fatalf("closeport %d bymistakereportis open: %s", closed, raw)
		}
	}
	if !found {
		t.Fatalf("监听port %d notby扫output: %s", open, raw)
	}
}

// TestJavaPayloadDB Java payloadnodriverwhenmustis「canexplainof ERROR」andnotisexceptionorhang死。
// thismachineif恰好have mysql driver（constructbuildmachineusuallyinstall），thenassertoutputismergewayresult JSON。
func TestJavaPayloadDB(t *testing.T) {
	run := javaRunner(t)

	probe := strings.TrimSpace(run("db", "drivers"))
	if strings.HasPrefix(probe, "ERROR:") {
		t.Fatalf("db drivers notthisby ERROR return: %s", probe)
	}
	if !strings.Contains(probe, "classpath=") {
		t.Fatalf("db drivers lack classpath information: %s", head(probe, 200))
	}

	out := strings.TrimSpace(run("db", "mysql", "127.0.0.1", "3306", "u", "p", "nodb", "SELECT 1"))
	if strings.HasPrefix(out, "ERROR:") {
		// predictperiodpath：driverlacklose / connection failed，allmustiscarryreasonofsinglerowerror
		if strings.ContainsAny(out, "{}") {
			t.Fatalf("ERROR backshownotshould夹carry JSON: %s", head(out, 200))
		}
		return
	}
	var res struct {
		OK      bool     `json:"ok"`
		Columns []string `json:"columns"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("db resultnotismergeway JSON: %v\n%s", err, head(out, 300))
	}
}

// TestJavaExtOpMapping plugin op → payload op of映射ispurefunctioncount，directassert，avoidchangewrongparametersmoothsequence
// （db have 7 countbitsetparameter，wrongonebitthenisconnecttodo notoflibraryabove）。
func TestJavaExtOpMapping(t *testing.T) {
	p := ExtParams{
		DBType: "pgsql", Host: "10.0.0.5", Port: "5432", User: "u", Pass: "p", DB: "d",
		SQL: "SELECT 1", ScanHost: "10.0.0.6", ScanPorts: "80,443",
		FilterName: "fs", GateHeader: "X-A", GateValue: "b", Cmd: "java",
		SrcPath: "/tmp/www", DstPath: "/tmp/out.zip",
	}
	cases := []struct {
		op   string
		jop  string
		args []string
	}{
		{"proc_list", "proc", []string{"list", "java"}},
		{"net_scan", "net", []string{"scan", "10.0.0.6", "80,443"}},
		{"net_list", "net", []string{"list"}},
		{"db_exec", "db", []string{"pgsql", "10.0.0.5", "5432", "u", "p", "d", "SELECT 1", ""}},
		{"db_probe", "db", []string{"drivers"}},
		{"servlet_list", "servlets", nil},
		{"jar_load", "jarload", []string{"", "/tmp/out.zip"}},
		{"screenshot", "shot", nil},
		{"zip", "zip", []string{"/tmp/www", "/tmp/out.zip"}},
		{"unzip", "unzip", []string{"/tmp/www", "/tmp/out.zip"}},
		{"memshell_probe", "memshell_probe", nil},
		{"memshell_add_filter", "memshell_inject", []string{"fs", "X-A", "b", "cmd"}},
		{"memshell_list", "memshell_list", nil},
		{"memshell_del", "memshell_remove", []string{"fs"}},
	}
	for _, c := range cases {
		jop, args, ok := javaExtOp(c.op, p)
		if !ok {
			t.Fatalf("%s notbyidentifyis Java 承载ofplugin", c.op)
		}
		if jop != c.jop {
			t.Fatalf("%s → payload op expect %q，practical %q", c.op, c.jop, jop)
		}
		if strings.Join(args, "\x00") != strings.Join(c.args, "\x00") {
			t.Fatalf("%s parameterexpect %q，practical %q", c.op, c.args, args)
		}
	}
	// notto jar_path when db ofth 8 countparametermustisemptystring——multipleonebitparameterthenis「connectwronglibrary」thisclass事故
	if _, args, _ := javaExtOp("db_exec", ExtParams{JarPath: "/tmp/mysql.jar"}); len(args) != 8 || args[7] != "/tmp/mysql.jar" {
		t.Fatalf("db_exec notto jar_path 透passtoth 8 countparameter: %q", args)
	}
	// noetcpriceimplementofpluginmustclarifyreject，cannot悄悄sendempty payload totargetend
	for _, op := range []string{"php_info", "php_scan", "php_writedirs"} {
		if _, _, ok := javaExtOp(op, p); ok {
			t.Fatalf("%s notthisby Java carrier承connect", op)
		}
	}
}

func head(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// TestJavaPayloadServletList enumeration：no ServletContext whenalsomustbackstructuretransform JSON（available=false），
// andnotis抛exceptionorbackemptystring——elsethenfrontend Servlet faceboardsessionshow「parsefailed」，looknotoutputis「environmentnotsupport」。
func TestJavaPayloadServletList(t *testing.T) {
	run := javaRunner(t)
	raw := strings.TrimSpace(run("servlets"))
	if strings.HasPrefix(raw, "ERROR:") {
		t.Fatalf("servlets returnerror: %s", raw)
	}
	var got struct {
		Context struct {
			API       string `json:"api"`
			Available bool   `json:"available"`
		} `json:"context"`
		Servlets []map[string]any `json:"servlets"`
		Filters  []map[string]any `json:"filters"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("servlets outputnotismergeway JSON: %v\n%s", err, head(raw, 300))
	}
	// lodgemainprocesshereno ServletContext，somustis「notcanusebutstructurecomplete」
	if got.Context.Available {
		t.Fatal("no ServletContext when available shouldis false")
	}
	if got.Context.API == "" {
		t.Fatal("api fieldisempty，unable tojudgment javax/jakarta")
	}
}

// TestJavaPayloadJarLoad uploadload：writedisk + backreportpathand class count。
// usemostsmall zip when jar，heavypointverify「cansolveoutputmergeway jar、backstructuretransformresult、filetrueoffalldisk」。
func TestJavaPayloadJarLoad(t *testing.T) {
	run := javaRunner(t)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("META-INF/MANIFEST.MF")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("Manifest-Version: 1.0\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	b64 := base64.StdEncoding.EncodeToString(buf.Bytes())

	dst := filepath.Join(t.TempDir(), "probe.jar")
	raw := strings.TrimSpace(run("jarload", b64, dst))
	if strings.HasPrefix(raw, "ERROR:") {
		t.Fatalf("jarload returnerror: %s", raw)
	}
	var got struct {
		OK     bool   `json:"ok"`
		Path   string `json:"path"`
		Size   int    `json:"size"`
		ClassN int    `json:"classes"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("jarload outputnotismergeway JSON: %v\n%s", err, head(raw, 300))
	}
	if !got.OK || got.Size != buf.Len() {
		t.Fatalf("jarload resultexception: %s", head(raw, 300))
	}
	if st, err := os.Stat(got.Path); err != nil || st.Size() != int64(buf.Len()) {
		t.Fatalf("jar nofalldiskorsizenot符: %v", err)
	}
	if got.ClassN != 0 {
		t.Fatalf("empty jar notthiscountoutput class: %d", got.ClassN)
	}

	// nonway base64 needbackcanreaderror，cannot崩
	if out := strings.TrimSpace(run("jarload", "not-base64!!", "")); !strings.HasPrefix(out, "ERROR:") {
		t.Fatalf("nonway base64 shouldback ERROR，practical: %s", head(out, 120))
	}
}

// TestJavaPayloadScreenshot 截屏：eitherto IMG:<PNG base64>，eithertoonesentenceclarifyofnotcanusereason。
// nohead/have桌facegetdecideatrunenvironment，soonlyassert「twotypemergewayshapestateofone」，notdoenvironmentfalseset。
func TestJavaPayloadScreenshot(t *testing.T) {
	run := javaRunner(t)
	out := strings.TrimSpace(run("shot"))
	if strings.HasPrefix(out, "ERROR:") {
		if !strings.Contains(out, "headless") && !strings.Contains(out, "截屏notcanuse") &&
			!strings.Contains(out, "Robot") && !strings.Contains(out, "AWT") {
			t.Fatalf("notcanusereasonnot够toolbody: %s", head(out, 200))
		}
		return
	}
	if !strings.HasPrefix(out, "IMG:") {
		t.Fatalf("截屏shouldback IMG: frontsuffix: %s", head(out, 120))
	}
	png, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(out, "IMG:"))
	if err != nil {
		t.Fatalf("IMG contentnotismergeway base64: %v", err)
	}
	if len(png) < 8 || !bytes.Equal(png[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		t.Fatal("IMG contentnotis PNG")
	}
}

// TestJavaPayloadZip hitpackage/solvepackage：directoryneed递return、emptydirectoryneedkeep、contentneedcanas issolvebackcome。
// stationpointbackupthisclassscenariomostallow易踩ofis「emptydirectory消lose」and「intext/reverse斜杠pathfornotabove」，
// soassertputinsolvepackageafterofdirectorystructureabove，notonlyislookreturn OK。
func TestJavaPayloadZip(t *testing.T) {
	run := javaRunner(t)
	base := t.TempDir()
	src := filepath.Join(base, "www")
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(src, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("bravo"), 0o644); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(base, "www.zip")
	if out := strings.TrimSpace(run("zip", src, zipPath)); !strings.HasPrefix(out, "OK") {
		t.Fatalf("zip returnexception: %s", head(out, 200))
	}
	if st, err := os.Stat(zipPath); err != nil || st.Size() == 0 {
		t.Fatalf("compresspackagenotgenerate: %v", err)
	}

	outDir := filepath.Join(base, "out")
	if r := strings.TrimSpace(run("unzip", zipPath, outDir)); !strings.HasPrefix(r, "OK") {
		t.Fatalf("unzip returnexception: %s", head(r, 200))
	}
	if b, err := os.ReadFile(filepath.Join(outDir, "a.txt")); err != nil || string(b) != "alpha" {
		t.Fatalf("rootdirectoryfilenotrestore: %q %v", b, err)
	}
	if b, err := os.ReadFile(filepath.Join(outDir, "sub", "b.txt")); err != nil || string(b) != "bravo" {
		t.Fatalf("subdirectoryfilenotrestore: %q %v", b, err)
	}
	if fi, err := os.Stat(filepath.Join(outDir, "empty")); err != nil || !fi.IsDir() {
		t.Fatalf("emptydirectorynotkeep: %v", err)
	}
}

// TestJavaPayloadZipSlip 越boundaryentrymustbydiscard。
// compresspackagecancanfromtargetmachineaboveofarbitrarysource（uploaddirectory、temporaryfile），payloadcannotallocatemergeit往
// solvecompressdirectoryoutsidefacewritefile——thatetcatto了forwayonecountarbitrarywriteenterport。
func TestJavaPayloadZipSlip(t *testing.T) {
	run := javaRunner(t)
	base := t.TempDir()
	zipPath := filepath.Join(base, "evil.zip")

	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	// manualwrite header，绕open zip.Writer fornotsafefullnamecharacterofclean
	h := &zip.FileHeader{Name: "../escaped.txt", Method: zip.Deflate}
	w, err := zw.CreateHeader(h)
	if err != nil {
		t.Fatalf("build越boundaryentryfailed: %v", err)
	}
	if _, err := w.Write([]byte("pwned")); err != nil {
		t.Fatal(err)
	}
	ok, err := zw.Create("inside.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ok.Write([]byte("fine")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(base, "out")
	r := strings.TrimSpace(run("unzip", zipPath, outDir))
	if !strings.HasPrefix(r, "OK") {
		t.Fatalf("unzip returnexception: %s", head(r, 200))
	}
	if _, err := os.Stat(filepath.Join(base, "escaped.txt")); err == nil {
		t.Fatal("越boundaryentrybywriteto了solvecompressdirectoryofoutside")
	}
	if b, err := os.ReadFile(filepath.Join(outDir, "inside.txt")); err != nil || string(b) != "fine" {
		t.Fatalf("correctusuallyentryshouldlightusuallysolveoutput: %q %v", b, err)
	}
}
