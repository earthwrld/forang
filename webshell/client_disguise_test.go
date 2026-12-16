package webshell

// client_disguise_test.go — endtoendverify：serviceenduseallowdevicereturnencryptionresponse，customerendcan剥壳solveoutputresult。
// thisisfakeinstallchaintruecorrectfallgroundofthatone环——singletestonlyproofallowdevicemergeway，thishereproofwholeitem往返chainroutepass。

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// disguiseServer startonecountfalsetarget：to plain usepointsetencryptiondeviceencryption、againusepointsetallowdevicepackageseemreturn。
func disguiseServer(t *testing.T, plain, password, disguise string) *httptest.Server {
	t.Helper()
	enc, err := GetEncoder("aes")
	if err != nil {
		t.Fatal(err)
	}
	cipherText, err := enc.Encrypt([]byte(plain), password)
	if err != nil {
		t.Fatal(err)
	}
	d, err := GetDisguise(disguise)
	if err != nil || d == nil {
		t.Fatalf("fakeinstallchain %q: %v", disguise, err)
	}
	container, err := d.Wrap(cipherText)
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", d.ContentType())
		_, _ = w.Write(container)
	}))
}

func TestClientUnwrapsDisguisedResponse(t *testing.T) {
	const pw = "s3cret"
	plain := "www-data\n" + CWDMarker + "/var/www__" + EndMarker
	for _, name := range DisguiseNames() {
		srv := disguiseServer(t, plain, pw, name)
		c := &Client{
			URL:        srv.URL,
			Password:   pw,
			Encoder:    "aes",
			ScriptType: "jsp",
			Disguise:   name,
		}
		res, err := c.ExecCmd("whoami")
		srv.Close()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !res.OK || res.Output != "www-data" || res.CWD != "/var/www" {
			t.Fatalf("%s: parsefailed %+v", name, res)
		}
	}
}

func TestClientAutoDetectsDisguise(t *testing.T) {
	// notconfiguration Disguise whenrelyfilesignatureidentify，connect管sincehave shell notmust事firstknowuseofwhichitemchain
	const pw = "s3cret"
	plain := "root\n" + CWDMarker + "/__" + EndMarker
	srv := disguiseServer(t, plain, pw, "gif")
	defer srv.Close()
	c := &Client{URL: srv.URL, Password: pw, Encoder: "aes", ScriptType: "php"}
	res, err := c.ExecCmd("id")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Output != "root" {
		t.Fatalf("automaticidentifyfailed %+v", res)
	}
}

func TestClientFallsBackOnBrokenContainer(t *testing.T) {
	// allowdevice损坏whenmustbackexittonakedsecrettextpath，andnotisdirectto shell judge死
	const pw = "s3cret"
	plain := "ok\n" + CWDMarker + "/__" + EndMarker
	enc, _ := GetEncoder("aes")
	raw, _ := enc.Encrypt([]byte(plain), pw)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(raw) // serviceendthatrealnotopenfakeinstall
	}))
	defer srv.Close()
	c := &Client{URL: srv.URL, Password: pw, Encoder: "aes", ScriptType: "jsp", Disguise: "png"}
	res, err := c.ExecCmd("whoami")
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Output != "ok" {
		t.Fatalf("backexitfailed %+v", res)
	}
}
