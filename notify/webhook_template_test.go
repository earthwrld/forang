package notify

import (
	"context"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// thisfile锁住passuse Webhook templateof**capabilityboundary**。
//
// thisisfullpackageonlyone「usermentionsupplyofcharacterstringsessionbywhencode求value」ofgroundway，soneedclarifyitcandowhat、
// cannotdowhat，andusetesttothissomenaturesolidsetbelowcome——elsethenfuturehavepersonsmoothhandtotemplateabovebelowtextaddcount
// wayway、orin FuncMap hereaddcount readFile，capabilityfacethensilent扩big了，and diff look like
// onlyisonecountno害ofsmallfunctioncount。

// TestTemplateContextHasNoMethods ismostheavyneedofoneitem。
//
// text/template sessioncallexportwayway（{{.Foo}} sincecangetfieldalsocantunewayway）。sotemplateabovebelowtext
// onlyneedcanconnect触to**any**carryexportwaywayoftype，thenetcattothatsomewayway暴露to了templatedoone。
// thisfeatureofabovebelowtext刻meaningfullispuredata（onlyhaveexportfield、zerowayway）。
//
// ifthisitemfailed：instructionhavepersonto webhookTemplateData / webhookItem add了wayway。
// indecidesetputrowoffront，first想clearthatcountwaywaycancannotbytemplateusecomereadnot希望暴露of东西。
func TestTemplateContextHasNoMethods(t *testing.T) {
	for _, v := range []any{webhookTemplateData{}, webhookItem{}} {
		typ := reflect.TypeOf(v)
		if n := typ.NumMethod(); n != 0 {
			var names []string
			for i := 0; i < n; i++ {
				names = append(names, typ.Method(i).Name)
			}
			t.Fatalf("%s 暴露了 %d countwayway（%s）：text/template canbycallit们，"+
				"etcattothissomewaywayofcapabilityopento了templatedoone", typ.Name(), n, strings.Join(names, ", "))
		}
	}
}

// TestTemplateFuncsAreMinimal 锁住暴露totemplateoffunctioncountcollectmerge。
//
// FuncMap hereeachmultipleonecountfunctioncountthenmultipleoneitemcapability。currentonlyhave json / jsons，douseistovaluesequencecolumntransform
// become JSON fragment——cannotreadfile、cannotsendrequest、cannotexecutioncommand。
func TestTemplateFuncsAreMinimal(t *testing.T) {
	var got []string
	for name := range webhookTemplateFuncs {
		got = append(got, name)
	}
	sort.Strings(got)
	want := []string{"json", "jsons"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("templatefunctioncountcollectmergechange了：getto %v，expect %v。newfunctioncountfrontpleaseconfirmitwill not扩bigcapabilityface"+
			"（cannotreadwritefile、cannotinitiatenetworkrequest、cannotexecutioncommand）", got, want)
	}
}

// TestTemplateCannotReachUnknownData coveragetemplatehereof越boundaryaccess：
// accessnot existinof东西mustfailed，andnotisbackshowpointwhat；andfailedinformationnotgetcarryoutputinsidedepartmentdata。
func TestTemplateCannotReachUnknownData(t *testing.T) {
	_, err := renderWebhookBody(`{"x": {{.Environment}}, "y": {{.Env}}}`, singleMsg())
	if err == nil {
		t.Fatal("accessnot existinoffieldshoulderror")
	}
	// errorherecannotappeartemplateabovebelowtexthereofrealcontent（vulnerabilitytitle/summary）。
	for _, leak := range []string{"SQLinjection", "parameter id"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("templateerrorleak了messagecontent %q: %v", leak, err)
		}
	}
}

// TestTemplateRenderFailsPermanently templatewritewrongbelongatconfigurationerror，retrywill notself愈。
// ifbyjudgebecomecanretry，oneitem坏templatesessionleteachsecondarydeliveryallwhiterunthreeroundexitavoid。
func TestTemplateRenderFailsPermanently(t *testing.T) {
	cfg := map[string]any{
		"url":           "https://example.com/hook",
		"body_template": `{{.Items.`,
	}
	if err := (webhookChannel{}).Validate(cfg); err == nil {
		t.Fatal("templatelanguagewayerrorshouldinsavewhenthenby拦below")
	}
	// i.e.便bypasscheckdirectdelivery，alsomustjudgepermanentfailedandnotisreverserepeatretry。
	_, err := (webhookChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("坏templateshouldjudgepermanentfailed，getto %v", err)
	}
}

// TestTemplateCanOnlyProduceJSON coverage「templaterenderresultmustismergeway JSON」thisitemconstraint。
// itsmoothcarry挡住了「usetemplategeneratepuretextthisgotriggerdo notofprotocol」thisclassuseway。
func TestTemplateCanOnlyProduceJSON(t *testing.T) {
	// mergewaytemplatecanpassed。
	ok := map[string]any{"url": "https://example.com/hook", "body_template": `{"t":{{json .Title}}}`}
	if err := (webhookChannel{}).Validate(ok); err != nil {
		t.Fatalf("mergewaytemplateshouldpasspassedcheck: %v", err)
	}
	// renderoutputnon JSON whenmustreject（andnotisas issendoutputgo）。
	bad := map[string]any{"url": "http://127.0.0.1:1/hook", "body_template": `not json {{.Count}}`}
	_, err := (webhookChannel{}).Send(context.Background(), bad, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("renderoutputnon JSON shouldjudgepermanentfailed，getto %v", err)
	}
	if !strings.Contains(err.Error(), "mergeway JSON") {
		t.Errorf("errorinformationshouldinstructionis JSON issue，getto %v", err)
	}
}
