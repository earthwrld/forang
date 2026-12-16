package webshell

// disguise_test.go — allowdevicechainbackreturn。
//
// threeclassassertlayersecondarynotsame，lackonenotcan：
//  1. 往返onecause：Wrap outputcomeofallowdevicecanbyselfselfof Unwrap restorebecomeoriginalbyte；
//  2. allowdevicemergeway：standardlibrarysolvecodedevice（image/png、image/gif）canopen，PDF of xref 偏move
//     trueofcanpointtoforimageabove——thisonelayerjustis「fakeinstall」become立offrontmention，elsethenone眼false；
//  3. rejectexception：signaturenotfor、payloadareabytruncatewhenmusterrorandnotisreturn垃圾。

import (
	"bytes"
	"encoding/binary"
	"image/gif"
	"image/png"
	"strconv"
	"testing"
)

func sampleSecret(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*31 + 7)
	}
	return b
}

func TestDisguiseRoundTrip(t *testing.T) {
	for _, name := range DisguiseNames() {
		d, err := GetDisguise(name)
		if err != nil || d == nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, n := range []int{1, 17, 1024, 32 << 10, 200 << 10} {
			secret := sampleSecret(n)
			container, err := d.Wrap(secret)
			if err != nil {
				t.Fatalf("%s/%d: wrap: %v", name, n, err)
			}
			if got := DetectDisguise(container); got != name {
				t.Errorf("%s/%d: signatureidentifyis %q", name, n, got)
			}
			back, err := d.Unwrap(container)
			if err != nil {
				t.Fatalf("%s/%d: unwrap: %v", name, n, err)
			}
			if !bytes.Equal(back, secret) {
				t.Fatalf("%s/%d: 往返notonecause（getto %d byte）", name, n, len(back))
			}
		}
	}
}

func TestPNGDecodable(t *testing.T) {
	d, _ := GetDisguise("png")
	container, err := d.Wrap(sampleSecret(8192))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(container))
	if err != nil {
		t.Fatalf("standardsolvecodedevicehitnotopen：%v", err)
	}
	// IHDR declarationof尺寸mustandsolvecoderesultonecause，elsetheninstruction chunk write坏了
	w := int(binary.BigEndian.Uint32(container[16:20]))
	h := int(binary.BigEndian.Uint32(container[20:24]))
	b := img.Bounds()
	if b.Dx() != w || b.Dy() != h {
		t.Fatalf("尺寸not符：IHDR %dx%d，solvecode %dx%d", w, h, b.Dx(), b.Dy())
	}
	if w < 120 || h < 90 {
		t.Errorf("画clothpassedsmall，allow易bylookoutputexception：%dx%d", w, h)
	}
}

func TestGIFDecodable(t *testing.T) {
	d, _ := GetDisguise("gif")
	container, err := d.Wrap(sampleSecret(4096))
	if err != nil {
		t.Fatal(err)
	}
	img, err := gif.Decode(bytes.NewReader(container))
	if err != nil {
		t.Fatalf("standardsolvecodedevicehitnotopen：%v", err)
	}
	w := int(binary.LittleEndian.Uint16(container[6:8]))
	h := int(binary.LittleEndian.Uint16(container[8:10]))
	b := img.Bounds()
	if b.Dx() != w || b.Dy() != h {
		t.Fatalf("尺寸not符：head %dx%d，solvecode %dx%d", w, h, b.Dx(), b.Dy())
	}
}

func TestPDFStructure(t *testing.T) {
	d, _ := GetDisguise("pdf")
	container, err := d.Wrap(sampleSecret(4096))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(container, []byte("%PDF-1.5")) {
		t.Fatal("lack PDF head")
	}
	if !bytes.HasSuffix(container, []byte("%%EOF\n")) {
		t.Fatalf("lackfileendmark")
	}
	// startxref mustpoint totruecorrectof xref closekeycharacter
	i := bytes.LastIndex(container, []byte("startxref"))
	if i < 0 {
		t.Fatal("lack startxref")
	}
	rest := bytes.TrimSpace(container[i+len("startxref"):])
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	off, err := strconv.Atoi(string(rest[:end]))
	if err != nil || off <= 0 || off >= len(container) {
		t.Fatalf("startxref 偏movenonway: %q", rest[:end])
	}
	if !bytes.HasPrefix(container[off:], []byte("xref")) {
		end := off + 8
		if end > len(container) {
			end = len(container)
		}
		t.Fatalf("startxref notpoint to xref table（偏move %d placeis %q）", off, container[off:end])
	}
	// xref tablehereeach偏moveallshouldfallin "<n> 0 obj" above
	for n := 1; n <= 5; n++ {
		entry := off + len("xref\n0 6\n0000000000 65535 f \n") + (n-1)*20
		want := []byte(strconv.Itoa(n) + " 0 obj")
		if !bytes.HasPrefix(container[entry+0:], []byte("000000")) {
			continue // 偏movetableformatexceptionwhenexchangebybelowonelayerassert
		}
		objOff, err := strconv.Atoi(string(container[entry : entry+10]))
		if err != nil || objOff <= 0 || objOff >= len(container) {
			t.Fatalf("forimage %d 偏movenonway", n)
		}
		if !bytes.HasPrefix(container[objOff:], want) {
			t.Fatalf("forimage %d 偏movewrongbit：%q", n, container[objOff:objOff+12])
		}
	}
}

func TestDisguiseRejects(t *testing.T) {
	for _, name := range DisguiseNames() {
		d, _ := GetDisguise(name)
		if _, err := d.Wrap(nil); err == nil {
			t.Errorf("%s: emptypayloadshoulderror", name)
		}
		if _, err := d.Unwrap([]byte("not a container at all")); err == nil {
			t.Errorf("%s: nonallowdeviceinputshoulderror", name)
		}
		// truncateallowdevice：breaktaildepartment，musterrorandnotisreturn半截data
		container, err := d.Wrap(sampleSecret(2048))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := d.Unwrap(container[:len(container)/2]); err == nil {
			t.Errorf("%s: truncateallowdeviceshoulderror", name)
		}
	}
}

func TestGetDisguiseNames(t *testing.T) {
	if _, err := GetDisguise(""); err != nil {
		t.Errorf("emptystringshouldtableshownotfakeinstall：%v", err)
	}
	d, err := GetDisguise("NONE")
	if err != nil || d != nil {
		t.Errorf("none shouldreturn nil,nil：%v %v", d, err)
	}
	if _, err := GetDisguise("rsa"); err == nil {
		t.Error("unknownchainnameshoulderror")
	}
	names := DisguiseNames()
	if len(names) != 3 || names[0] != "gif" || names[1] != "pdf" || names[2] != "png" {
		t.Errorf("chainnamecolumntableexception: %v", names)
	}
}

func TestPackSecret(t *testing.T) {
	secret := sampleSecret(100)
	packed := packSecret(secret)
	if got, err := unpackSecret(packed); err != nil || !bytes.Equal(got, secret) {
		t.Fatalf("pack/unpack: %v", err)
	}
	// taildepartment冗remaining（GIF of像素fill、intimedeviceappend）notshouldaffectrestore
	padded := append(append([]byte{}, packed...), 0x11, 0x22, 0x33)
	if got, err := unpackSecret(padded); err != nil || !bytes.Equal(got, secret) {
		t.Fatalf("carry冗remainingtaildepartment: %v", err)
	}
	// lengthfrontsuffix声称oflengthexceedoutputpracticaldata，mustreject
	if _, err := unpackSecret(packed[:len(packed)-10]); err == nil {
		t.Fatal("length越boundaryshoulderror")
	}
	if _, err := unpackSecret([]byte{0, 0, 0, 0}); err == nil {
		t.Fatal("zerolengthshoulderror")
	}
}
