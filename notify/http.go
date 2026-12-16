package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
)

// allowLocalTargets decidesetiselseallowtomessagedeliveryto环back / chainroutethisgroundaddress。
//
// defaultreject。thishow manysegmentaddressnotis IM machinedevicepersonorpublicnet邮itemservicedevicesessionappearofgroundway，andit们can
// hittoof东西很sensitive：samemachineotheronecountserviceofmanageport、byand云environmentof元dataendpoint
// （169.254.169.254，canreadoutputrealexamplecredential）。deliveryaddressisadminallocateof，butonecountby XSS/CSRF
// 借useofmanagesession、ortotalusesameone JWT ofsecondcountperson，allcanrelychangeconfigurationtoresponsecontentreadbackcome
// ——doJSON sessionto 4xx/5xx ofresponsebodyfront 200 bytewriteenter last_error，anddeliveryhistoryinterface
// sessiontoitbackshowoutputcome，thisthenisoneitem半盲readoriginallanguage。
//
// but「thismachine SMTP in继」（127.0.0.1:25 aboveof postfix）isselfbuild邮itemofusuallyseeconfiguration，
// one刀cutsessiontoperson卡住。sokeeponecountexplicit逃generateportandnotishardencodingputrow：
// settings ARTEX_NOTIFY_ALLOW_LOCAL=1 i.e.allow。
//
// exportis AllowLocalTargetsEnv isis了lettestcanclarifygroundopenit——thispackageand server packageof
// useexamplebigvolumeuseuse 127.0.0.1 aboveof httptest falsereceiveend，notopenthenallby守卫拦below。
const AllowLocalTargetsEnv = "ARTEX_NOTIFY_ALLOW_LOCAL"

func allowLocalTargets() bool {
	v := strings.TrimSpace(os.Getenv(AllowLocalTargetsEnv))
	return v == "1" || strings.EqualFold(v, "true")
}

// isBlockedDialIP reporttarget IP iselsebelongat「defaultnotallowdelivery」ofaddresssegment。
//
// onlyreject环back、chainroutethisground（contain云元data 169.254.169.254）、notpointsetandgroupbroadcast。
// **notreject** RFC1918 私net：intranetselfbuild Mattermost / SMTP in继is很usuallyseeofmergewayuseway，
// toit们oneand挡dropsessionletfeatureinrealenvironmentheredirectnotcanuse。thisitemget舍is刻meaningof——
// protectionneed挡住truecorrectsensitiveoftarget，samewhencannottocorrectusuallydeployonestart废drop。
func isBlockedDialIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	// IPv4-mapped IPv6（::ffff:127.0.0.1）needrestorebecome IPv4 againjudge，elsethenbypasscheck。
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

// blockInternalDial is http.Transport 拨numberdeviceof Control 钩sub，in**connectionestablishwhen**
// checktargetaddress。
//
// iswhatsetin拨numberranksegmentandnotisonlyinsaveconfigurationwhencheck：thisherejustisfinaltake effectpoint。
// itsamewhencoveragetwotypebypassconfigurationcheckof情shape——DNS heavybind（checkwhenparsetopublicnet IP、
// truecorrectconnectionwhenparsetointranet）andheavytargeted（although然我们alreadyrejectcrosshostskipconvert，butsamehostskipconvert
// stillcancantopathpointtodo notplace）。
func blockInternalDial(_, address string, _ syscall.RawConn) error {
	if allowLocalTargets() {
		return nil
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("unable toparsetargetaddress %q", host)
	}
	if isBlockedDialIP(ip) {
		return fmt.Errorf("rejectdeliverytothismachine/chainroutethisgroundaddress %s（such asconfirmneeddeliverytothismachineservice，settings %s=1）", ip, AllowLocalTargetsEnv)
	}
	return nil
}

// notifyTransport indefault Transport ofbasicaboveonlyaddonecount拨number守卫。
// use Clone keepdefaultofalltuneexcellent（connection池、HTTP/2、timeout、proxy etc），
// avoidis了addonecountcheckandchangemovethatitrowis。
var notifyTransport = func() *http.Transport {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Transport{}
	}
	clone := t.Clone()
	clone.DialContext = (&net.Dialer{Timeout: 10 * time.Second, Control: blockInternalDial}).DialContext
	return clone
}()

// httpClient isallchanneldeliverytotaluseofcustomerend。
//
// 刻meaning**not**repeatuseitemeyeoffullscopeoutputportproxy（server sideof GlobalProxy）：thatcountproxyistopenetration
// targettrafficuseof，usuallyisnotstablesetoftunnel，andpassknowofcanuseabilitynotthisbytargetnetworkof抖move绑架。
// IM pushstraightconnecti.e.can。timeoutsetis 15 second——comparethismore慢offorendpracticalabovealreadythroughisfailurestatus。
//
// rejectcrosshostheavytargeted：thisfeatureofdeliveryaddressallis「onecountsolidset endpoint」shapestate，correctusuallywill not
// heavytargetedtodo notofhost；andthishow many家ofcredential（DingTalkof access_token、企微of key、Telegram of
// bot token）**thenin URL here**，followrandomcrosshostskipconvertetcattocredentialexchangetoheavytargetedtarget。samehost
// ofskipconvert（such as末tailrepair斜杠）stillallow。
var httpClient = &http.Client{
	Timeout:   15 * time.Second,
	Transport: notifyTransport,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("heavytargetedsecondarycountpassedmultiple")
		}
		if len(via) > 0 && req.URL.Host != via[0].URL.Host {
			return fmt.Errorf("rejectcrosshostheavytargeted（%s → %s）", via[0].URL.Host, req.URL.Host)
		}
		return nil
	},
}

// respBodyLimit limitreadresponsebodyofsize。forendexceptionwhencancan吐backexceedbigcontent，and我们onlyneedneed
// errorcodeandonesmallsegmenterrordescriptionuseatshowindeliveryhistoryhere。
const respBodyLimit = 8 << 10

// doJSON sendonesecondaryrequestandreturnresponsebody（alreadylimitlong）。
//
// payload is nil whensendempty body（useat GET orplatformnotrequire body ofscenario）。
// headers hereofkeyvalueas isadditional，useatpassuse Webhook ofcustomhead。
//
// errorcategoryisthiscountfunctioncountofcore职责：networklayerfailedand 5xx/408/429 returnis「canretry」，
// thatremaining 4xx returnis「permanentfailed」——retryonecount 403 onlyistosameonecounterror刷 3 遍log。
func doJSON(ctx context.Context, method, url string, headers map[string]string, payload any) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			// sequencecolumntransformfailedisthisground bug（configurationfieldtypenotfor），retryalsowill notchange好。
			return nil, Permanent(fmt.Errorf("constructbuildrequestbodyfailed: %w", err))
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		// URL nonway——multiple半isusertoaddressfillwrong了，belongatpermanentfailed。
		// thisheresamesamplecannot透pass err：url.Parse oferrortextthisherecontaincompleteaddress。
		return nil, Permanent(fmt.Errorf("requestaddressnonway: %s", redactRequestTarget(url)))
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		// connectionby拒、DNS failed、timeout——multipleis瞬whenfailure，exchangetoexitavoidretry。
		//
		// errortextthismust脱敏afteragain往outsidepass。reason：http.Client.Do returnofis *url.Error，
		// itof Error() is `Op "completeURL": 底layererror`，andthisfeaturethishow many家ofcredential**thenin URL here**
		// （DingTalk access_token、企微 key、Feishu hook id、Telegram /bot<token>/）。
		// not脱敏ofword，credentialsessionsmooth着thisitemerrorstringflowtofourcountgroundway：notification_deliveries
		// of last_error（brighttextfalllibrary）、deliveryhistoryinterfaceofresponse（**bypasschannelconfigurationofcovercode**）、
		// serviceendlog、byandtestsendinterfacebacktofrontendof 502 textthis。
		return nil, fmt.Errorf("requestfailed: %s", redactTransportError(err))
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, respBodyLimit))
	if readErr != nil {
		return nil, fmt.Errorf("readresponsefailed: %w", readErr)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return raw, nil
	}
	// 429（limitflow）and 408（timeout）valuegetretry；thatremaining 4xx isconfigurationorpermissionissue，retrynomeaningmeaning。
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout {
		return nil, fmt.Errorf("forwaylimitflowortimeout (HTTP %d): %s", resp.StatusCode, snippet(raw))
	}
	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("forwayserviceexception (HTTP %d): %s", resp.StatusCode, snippet(raw))
	}
	return nil, Permanent(fmt.Errorf("forwayrejectrequest (HTTP %d): %s", resp.StatusCode, snippet(raw)))
}

// snippet toresponsebodycompressbecomeonerow短textthis，useaterrorinformation。responseherecancancarryswitchrowandbigvolumeemptywhite，
// direct塞enter last_error sessionletdeliveryhistorypagearrangeversion崩drop。
func snippet(raw []byte) string {
	return OneLine(string(raw), 200)
}

// redactRequestTarget todeliveryaddresscompressbecome「scheme://host/…」，useaterrorinformation。
//
// thisisthispackageonlyoneofaddress脱敏port径，刻meaningdoget**enough粗暴**：除了 scheme and host，
// thatremainingonelawdiscard。reasonisnoonecount「passuseandsafefull」ofwayjudgment URL ofwhichonesegmentiscredential：
//
//	DingTalk   credentialin query      /robot/send?access_token=xxx
//	企微   credentialin query      /cgi-bin/webhook/send?key=xxx
//	Feishu   credentialin**path末segment** /open-apis/bot/v2/hook/<hook_id>
//	Telegram credentialin**pathinsegment** /bot<token>/sendMessage
//
// 想「onlykeephaveusesome」thengetbychannelhitrepair丁，and漏dropanyone家thenisonesecondarycredentialleak。
// keep host alreadythrough够useatarrangecheck（DNS parsecannot、connectnotabove、certificatenotforallcansetbit），
// toolbodyiswhichcountmachinedevicepersonbychannelconfigurationhereofcovercodetailnumberpromptgorecognize。
//
// parsefailedwhenreturnsolidsetoccupybit符——absolutelynottooriginalstringbackshowoutputgo。
func redactRequestTarget(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(addressnotcanparse)"
	}
	return u.Scheme + "://" + u.Host + "/…"
}

// redactTransportError fromtransmitlayererrorhere剥dropaddress，onlykeep底layerreason。
//
// *url.Error ofstructureis {Op, URL, Err}，Error() sessionto URL onestarthitoutputcome。
// thishereexplicitget Err field，绕openitof Error() ——compare事afterdocharacterstringreplaceswitchmorecanrely，
// becauseisreplaceswitchneedcorrectconfirmshouldfor URL encoding/convertmeaningafterofvariouschangebody，allow易漏。
func redactTransportError(err error) string {
	var uerr *url.Error
	if errors.As(err, &uerr) {
		host := ""
		if u, parseErr := url.Parse(uerr.URL); parseErr == nil {
			host = u.Host
		}
		if uerr.Err != nil {
			return fmt.Sprintf("%s %s: %s", uerr.Op, host, uerr.Err)
		}
		return fmt.Sprintf("%s %s: unknownerror", uerr.Op, host)
	}
	// non *url.Error（such asheavytargetedstrategyreturnoferror）alsocancancarryaddress，systemonego脱敏。
	return redactURLsInText(err.Error())
}

// redactURLsInText toonesegmenttextthishereappearof http(s) addressreplaceswitchbecome脱敏shapestate。
//
// useatfallbackthatsomegetnottostructuretransformfieldoferror（heavytargetedstrategyerror、ththreewaylibraryofcustomerror）。
// onlyidentify http/https frontsuffix，byemptywhiteandintroducenumbercutdivide——addresswill notpackagecontainthistwoclasscharacter。
func redactURLsInText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		rest := s[i:]
		if strings.HasPrefix(rest, "http://") || strings.HasPrefix(rest, "https://") {
			end := len(rest)
			if j := strings.IndexAny(rest, " \t\n\"'"); j >= 0 {
				end = j
			}
			b.WriteString(redactRequestTarget(rest[:end]))
			i += end
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
