package server

// report_visual_test.go — reportstructure冒烟：generateexample docx supplymanual/render验receive。
// go test ./server/ -run TestReportVisualSample --path=xxx.docx generatetopointsetpath。
import (
	"os"
	"testing"
)

func TestReportVisualSample(t *testing.T) {
	out := os.Getenv("REPORT_OUT")
	if out == "" {
		t.Skip("REPORT_OUT notsettings，skippassedexamplegenerate")
	}
	d := NewDocx()
	d.SetHeader("secretlevel：商业machinesecret")
	d.CoverPage("videobusinessintelligentanalysissystem", "penetration testingreport", [][2]string{
		{"documentationeditnumber", "FORANG-313-20261104"},
		{"secretlevel", "商业machinesecret"},
		{"versioneditnumber", "V1.0"},
		{"日period", "2026-11-04"},
	}, "© 2026 FORANG selfmainpenetration testingplatform")
	d.TOCPage()
	d.Heading(1, "1. targetinformation")
	d.Heading(2, "1.1 assetcolumntable")
	d.Table([]string{"序号", "资产"}, [][]string{{"1", "http://target.example.com"}})
	d.Heading(1, "3. vulnerabilityinformation")
	d.Heading(2, "3.1 风险概览")
	d.TableRich([]string{"dangeretclevel", "countvolume"}, [][]CellSpec{
		{{Text: "high", Color: sevColorOf("high"), Bold: true}, {Text: "1"}},
		{{Text: "in", Color: sevColorOf("in"), Bold: true}, {Text: "1"}},
	})
	d.Heading(2, "3.2 vulnerabilitysummary")
	d.TableRich([]string{"editnumber", "vulnerabilityname", "dangeretclevel", "each othercloseURL"}, [][]CellSpec{
		strRow{"3.3", "未授权访问", "高", "http://t.example.com/api/admin"}.rowSpec(),
	})
	d.PageBreak()
	d.VulnHeading(3, "high", "unauthorizedaccess")
	d.FieldLine("vulnerabilitydescription：", "manageinterfacecanbyunauthorizedcall，guidecausesensitivedataleak。")
	d.FieldLine("each othercloseURL：", "")
	d.Paragraph("http://t.example.com/api/admin/users")
	d.FieldLine("POCrequestpackage：", "bybelowiscandirectheavyputoforiginal HTTP request")
	d.CodeBlock("GET /api/admin/users HTTP/1.1\nHost: t.example.com\nUser-Agent: Mozilla/5.0\n\n")
	d.FieldLine("hardeningsuggestion：", "iseach othercloseinterfaceenablestrongauthenticationandaccesscontrol。")
	d.PageBreak()
	d.Heading(1, "5. suggestionsummary")
	d.Paragraph("针forthissecondarytestdiscoveryofsafefullissue，suggestionfrombybelowwayfacestrengthensystemsafefullprotection。")

	b, err := d.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Log("written:", out, len(b), "bytes")
}

// rowSpec to [4]string characterfacevolumeconvert CellSpec row（test便捷use）。
type strRow [4]string

func (r strRow) rowSpec() []CellSpec {
	return []CellSpec{{Text: r[0]}, {Text: r[1]}, {Text: r[2], Color: sevColorOf(r[2]), Bold: true}, {Text: r[3]}}
}
