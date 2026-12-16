package notify

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// emailDialTimeout / emailSessionTimeout dividedo notconstraintbuildconnectandwholesegment SMTP session。
// net/smtp itselfnoanytimeoutmechanism，notsetthistwowayofword，onecount卡住offorendsessionlet
// delivery goroutine permanenthanginthathere——and dispatcher issingle goroutine stringrowprocessof，
// etcatwholecountpassknowsystemstop摆。
const (
	emailDialTimeout    = 10 * time.Second
	emailSessionTimeout = 45 * time.Second
)

// emailChannel implement SMTP 邮itemdelivery。
type emailChannel struct{}

func (emailChannel) Kind() string { return KindEmail }

// 邮itemnoplatformlimitflow，butnotthisuseit刷屏；toonecountlooseofdefaultvalue。
func (emailChannel) DefaultRatePerMin() int { return 60 }

// onlycovercodepassword。SMTP host、account、receiveitempersonallnotcalculate秘secret，covercodeit们onlysessionleteditchange麻烦。
func (emailChannel) SecretKeys() []string { return []string{"password"} }

// host/port decidesettopasswordexchangetowhichplatformservicedevice；tls decidesetiselseencryptiontransmit。threeone任onechangeall
// requireheavynewtablestatepassword——smoothcarrylet「closedrop TLS」thisonestepmustexplicitcarryabovecredential，andnotissmoothhandonechange。
func (emailChannel) DestinationKeys() []string { return []string{"host", "port", "tls"} }

func (emailChannel) Validate(cfg map[string]any) error {
	if cfgString(cfg, "host") == "" {
		return errors.New("lack SMTP servicedeviceaddress")
	}
	port := cfgInt(cfg, "port")
	if port <= 0 || port > 65535 {
		return errors.New("SMTP portinvalid（shouldis 1-65535）")
	}
	if cfgString(cfg, "from") == "" {
		return errors.New("lacksenditempersonaddress")
	}
	if len(cfgStrings(cfg, "to")) == 0 {
		return errors.New("至少needneedonecountreceiveitempersonaddress")
	}
	return nil
}

func (c emailChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	host := cfgString(cfg, "host")
	port := cfgInt(cfg, "port")
	from := cfgString(cfg, "from")
	to := cfgStrings(cfg, "to")
	username := cfgString(cfg, "username")
	password := cfgString(cfg, "password")
	implicitTLS := cfgBool(cfg, "tls")

	msg, err := buildEmailMessage(from, to, m)
	if err != nil {
		return 0, Permanent(err)
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	client, err := emailDial(ctx, addr, host, implicitTLS)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	// STARTTLS：forendsupportthenupgradelevel。brighttextsessionbelowcannotsendcredential（seebelowfaceof auth instruction）。
	if !implicitTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
				return 0, fmt.Errorf("STARTTLS failed: %w", err)
			}
		}
	}
	if username != "" {
		if err := client.Auth(smtp.PlainAuth("", username, password, host)); err != nil {
			// smtp.PlainAuth sessionrejectinnotencryptionconnectionabovesendcredential（除nontargetis localhost）。
			// thisis**correctconfirm**ofsafefullrowis，cannotbypass，butneedneedtoreason翻译clear——
			// elsethenuseuseoneonlysessionlookto「unencrypted connection」andunknownwaythishow办。
			if strings.Contains(err.Error(), "unencrypted connection") {
				return 0, Permanent(fmt.Errorf("拒sendcredential：connectionnotencryption。pleaseenable TLS，orchangeuse 465 port(隐type TLS)，orto「enable TLS」勾above (%w)", err))
			}
			return 0, Permanent(fmt.Errorf("SMTP authenticationfailed: %w", err))
		}
	}
	if err := client.Mail(from); err != nil {
		return 0, smtpStageError(fmt.Sprintf("senditemperson %s by拒", from), err)
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return 0, smtpStageError(fmt.Sprintf("receiveitemperson %s by拒", rcpt), err)
		}
	}
	w, err := client.Data()
	if err != nil {
		return 0, fmt.Errorf("SMTP DATA failed: %w", err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return 0, fmt.Errorf("writeenter邮itembodyfailed: %w", err)
	}
	if err := w.Close(); err != nil {
		return 0, fmt.Errorf("submit邮itemfailed: %w", err)
	}
	// Quit failednotaffect「邮itemalreadybyservicedevicereceive」thiscountfact，thereforeignorethaterror。
	_ = client.Quit()
	// 邮itemnolengthtruncate（HTML bodyallsend），wholebatchallcalculatesendreach。
	return len(m.Items), nil
}

// emailDial establish SMTP connection。
//
// implicitTLS=true go 465 thisclass「connectabovei.e. TLS」ofway；false go 25/587 brighttextbuildconnectafteragain
// STARTTLS。twoonecannot混：for 465 portsendbrighttext greeting sessionbydirectbreakopen。
//
// sessionperiodlimitin**buildconnectplace**thenset好（andnon事afterrepairset），becauseis net/smtp of Client to底layer
// connection藏innotexportfieldhere，externalgetnottoit；connectionone旦exchangeoutputgothenonlycanrelypredictfirstsettingsof deadline
// fallback。thisalsosmoothcarrycoverage了握handranksegmentof阻塞。
// Control hang blockInternalDial and HTTP 系channeltotalusesameoneway守卫。nothangofword SMTP
// theniswholeset SSRF protectionoflackport：host fill 169.254.169.254 or 127.0.0.1 candirectconnectabove，
// and smtp.NewClient 握handfailedwhensessiontoforendreturnofthatonerowpackageentererror、through last_error
// bydeliveryhistoryinterfacebackshow，constructbecome半盲readoriginallanguage；「connectionby拒 vs timeout」of耗when差异stillcan
// usecomeprobeport。拨numberranksegmentisfinaltake effectpoint，alsocoverage DNS heavybind。
func emailDial(ctx context.Context, addr, host string, implicitTLS bool) (*smtp.Client, error) {
	d := &net.Dialer{Timeout: emailDialTimeout, Control: blockInternalDial}
	var conn net.Conn
	var err error
	if implicitTLS {
		conn, err = tls.DialWithDialer(d, "tcp", addr, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = d.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, fmt.Errorf("connection SMTP servicedevicefailed: %w", err)
	}
	_ = conn.SetDeadline(time.Now().Add(emailSessionTimeout))
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("SMTP 握handfailed: %w", err)
	}
	return client, nil
}

// smtpStageError by SMTP shouldanswercodetocertainranksegmentoffaileddividebecome「canretry」and「permanentfailed」。
//
// iswhatmustareadivide：SMTP of 4xx and 5xx semanticcompletefullnotsame——
//   - 4xx（450 灰namesingle、451 thisgrounderror、452 exist储notsufficient）is**temporary**reject，
//     correctruledowayis稍afterretry；尤thatis灰namesingle，almosteachsecondaryfirstsecondarydeliveryallsession遇to。
//   - 5xx（550 usernot existin、553 addressnonway）ispermanentreject，retrynomeaningmeaning。
//
// ifonelawjudgepermanentfailed，onecountenable灰namesingleof邮itemservicedevicesessionlet**eachoneitem**pushallinfirstsecondary
// attemptafterfallenter failed——andthisclassfailed恰恰isautomaticretrymostthissend挥douseofscenario。
// shouldanswercodegeterrortextthisoffrontthreebitcountcharacter；getnottocodewhenbycanretryprocess（宁canmultiple试onesecondary，
// alsonotneedbecauseisparsenotoutputthentocancanof瞬whenfailurejudge死）。
func smtpStageError(what string, err error) error {
	code := smtpReplyCode(err.Error())
	if code >= 500 && code < 600 {
		return Permanent(fmt.Errorf("%s: %w", what, err))
	}
	return fmt.Errorf("%s: %w", what, err)
}

// smtpReplyCode from SMTP errortextthisheregetfrontguideofthreebitshouldanswercode，getnottoreturn 0。
// net/smtp notexporterrorcodefield，onlycanfromtextthishereget；formatis「450 4.7.1 ...」。
func smtpReplyCode(text string) int {
	if len(text) < 3 {
		return 0
	}
	n, err := strconv.Atoi(text[:3])
	if err != nil {
		return 0
	}
	return n
}

// buildEmailMessage groupinstallcompleteof RFC 5322 邮item。
//
// bodyuse base64 encodinghavetwocountreason：oneis SMTP rulesetsinglerownotexceedpassed 1000 byte，and HTML
// body（尤thatsummary邮item）很allow易appearexceedlongrow；twois base64 day然will notappearby "." openhead
// ofrow，省go SMTP pointnumberconvertmeaningof麻烦。
func buildEmailMessage(from string, to []string, m Message) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", strings.Join(to, ", "))
	// intextmain题mustdo RFC 2047 encoding，elsethensessionbycustomerendshowbecome乱code。
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", htmlTitle(m)))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n")
	// 邮itemnolengthhardlimit，thereforenottruncatebody。
	b.WriteString("\r\n")
	encoded := base64.StdEncoding.EncodeToString([]byte(htmlBody(m, 0)))
	// base64 by 76 character折row，符merge RFC 2045。
	for len(encoded) > 76 {
		b.WriteString(encoded[:76] + "\r\n")
		encoded = encoded[76:]
	}
	b.WriteString(encoded + "\r\n")
	return b.String(), nil
}
