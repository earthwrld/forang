package agent

// tools_webshell_test.go — webshell toolofenterjoinbind。
//
// webshell_plugin ofenterjoinis「wsConn insideembed + pluginfield」：insideembedtypenotexport，rely
// encoding/json tomentionupgradefield摊平comeparse。thiscountrowisone旦invalid（switchbecomenon struct insideembed、
// oradd了 json:"-"），tableappearisallconnectionparameterchangebecomeemptystring，toolonlyreport「url and password required」，
// fromerrorinformationcompletefulllooknotoutputrootbecause，sosinglealone钉oneitemtest。

import (
	"encoding/json"
	"testing"
)

func TestWSConnEmbeddedUnmarshal(t *testing.T) {
	var in struct {
		wsConn
		Op         string `json:"op"`
		Filter     string `json:"filter"`
		ScanPorts  string `json:"scan_ports"`
		FilterName string `json:"filter_name"`
	}
	raw := `{"url":"http://t/a.jsp","password":"k","script_type":"jsp","carrier":"java",
		"op":"proc_list","filter":"1234","scan_ports":"80,443","filter_name":"fs"}`
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		t.Fatal(err)
	}
	if in.URL != "http://t/a.jsp" || in.Password != "k" || in.Carrier != "java" || in.ScriptType != "jsp" {
		t.Fatalf("insideembedconnectionfieldnotparse：%+v", in.wsConn)
	}
	if in.Op != "proc_list" || in.Filter != "1234" || in.ScanPorts != "80,443" || in.FilterName != "fs" {
		t.Fatalf("pluginfieldnotparse：op=%q filter=%q ports=%q name=%q", in.Op, in.Filter, in.ScanPorts, in.FilterName)
	}

	// defaultvalue：encoder/script_type nottowhenby raw/php fallback（and webshell_exec onecause）
	var bare struct{ wsConn }
	if err := json.Unmarshal([]byte(`{"url":"u","password":"p"}`), &bare); err != nil {
		t.Fatal(err)
	}
	bare.normalize()
	if bare.Encoder != "raw" || bare.ScriptType != "php" {
		t.Fatalf("defaultvaluenotfor：encoder=%q script_type=%q", bare.Encoder, bare.ScriptType)
	}
}
