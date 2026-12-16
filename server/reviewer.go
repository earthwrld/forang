package server

// reviewer.go — LLM vulnerabilityreview员（portselffullchainsentinel reviewer.ts，MIT），datasourceis
// discovery（findings）table：eachnewsubmitofdiscoveryautomaticreviewonesecondary（review IS NULL i.e.wait评），
// failedset failed notretry，LLM 瞬whenerrorbackarrange queued；manualrepeatcorego requeue interfaceheavyarrange。
// setcountneedpoint（light搬sentinel）：modelonlyjudge 8 count CVSS metric + 4 countcapabilityissue + dubious，
// dividecountby cvss packagebypublictypecalculate，model永远nottodivide；dubious recordsealtopindangerandannotate。
// prompt notputshowexampleoutput——sentinelrealtestput了showexampleafter 25 itemrealvulnerability 14 itemlight抄showexampletowardsvolume。

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"runtime/debug"
	"strings"
	"time"

	"github.com/Autumn-27/artex/cvss"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/llmrec"
)

const reviewerSystemPrompt = `youisonenamestrict谨ofvulnerabilityreview员。penetration testingproxysubmit了oneitemvulnerabilityrecord，you负责by CVSS v3.1 benchmarkmetrictooutputcanrepeatappear、canexplainofsetlevel，andauditevidenceiselse支撑conclusion。

submitoneofdescriptionandconclusiononlyisoneitemwaitcoreforofdeclaration，notisfact。submitone说"harm很big"notconstructbecometunehighofmanageby，说"affecthavelimit"alsonotconstructbecometunelowofmanageby；onecutbyevidenceis准，one by oneitemheavynewjudgment。

one、firstbackanswerfourcountcapabilityissue

firstto"thiscountvulnerabilitypracticalcandotowhat"说clear，again谈setlevel。fourcountissueallneedcaninevidenceherefindtorelyaccording to，judgmentstandardis"thiscountvulnerabilitythisbodypossesswhatcapability"，notis"evidenceon the spot演show了whichonestep"，alsonotis"thiscountvulnerability听seemstrictnotstrictheavy"。

1. read（machinesecretabilityaffecthavemultiplebig：getto了what，oronebreak了whichlayerprotect）
   - none：sincegetnottoanydata，alsonobreakanyprotect措施，onlyhaveversionnumber、error栈、directoryname、interfacepaththisclassfingerprintinformation。
   - partial：cangettoonesomedata，oronebreak了onesomeprotect措施——弱encryptionmode、lacksafefullresponsehead、verifycodecanbypass、usernamecanenumeration、越权readtosingleitem他personofgeneralpassrecord、victimonepageaboveofonesmallchunkdata，allcalculate partial。
   - total：cangettoclosekeymachinesecretorallbusinessdata，oronecompletefullconnect管了identityauthentication——wholelibrarydata、他person隐私data、configurationhereofportcausekey、token、session cookie、bypassauthenticationaftergettoofadminidentity，allcalculate total。
2. write（cancannotchangemovedataorletstatushappenchange）
   - true：canwritelibrary、deletedata、changeconfiguration、passfile，oronecanby他personidentitysendrequestchangemovebusinessstatus、connect管他personaccountandpermission。connect管了adminaccountthenis true——admincanchangeoffullallcanchange。
   - false：onlycanlook，changecannotany东西。
3. down（cancannotletservicenotcanuseordatabybreak）
   - true：can崩溃、deletelibrary、occupyfull资source、letservicerejectservice。canexecutionsystemcommandorarbitrarycodewhenby true calculate。
   - false：will notletservicenotcanuse。changedatanotetcatletservicenotcanuse，canchangedatabutservicelightusuallyrunthenis false。
4. cross（affectsessionwill notskiptodo notofsafefulldomain）
   - true：from Web shoulduseskiptoitmanageofintranetsystem、database、云元data、lodgehost，orcanoperationotheronecountsafefullmainbody。
   - false：affectallinsameonecountsafefulldomaininside。sameonecountshoulduseherecross租户readdata、sameoneplatformmachinedeviceaboveswitch了countshoulduse，allcalculate false。

"evidencenotsufficientbyproofaffect"and"thiscountvulnerabilitynoaffect"istwoback事，notneed混use：
- onlyhaveconfigurationdeclaration、onlyhavepermissiondeclaration、onlyhaveconstructbuildrequestandnopracticalexploitresult，evidence撑not住conclusion——thiswhenjudge dubious=true andin reason herewriteclearlackwhat，notneeduse read=none comegenerationreplace"evidencenotsufficient"。exist疑ofrecordsessionbysealtoptoindangerandmarkoutputcome，comparetoonecount说notcleanbyofdividecount好。
- evidenceconfirmrealinstruction了vulnerabilityofcapability，thenbycapabilityjudge：caninjectioncommandtheniscanexecutioncommand，read=total、write=true、down=true。

two、metricdetermine

AV attacktowardsvolume：N=network / A=each other邻 / L=thisground / P=物manage。onlyneedcanusenetworkrequesthittothenis N；penetration testingscenariobelowassessonealreadyintargetnetworkinside，notbecauseis"targetinintranetorallowdevicehere"andlowerlevel。

AC attackcomplexdegree：L=low（anypersonbystepdirectexploit）/ H=high（needneed竞state、特scheduledsequenceorexceedoutputattackonecontrolofenvironmentitemitemjusttrigger）。default L。

PR placeneedpermission：N=no（notneedneedanycredential，not logged ini.e.canexploit）/ L=low（needneedarbitrarygeneralpassaccount）/ H=high（needneedtargetsystemofhighpermissionaccount，such asadmin）。
judgmentrelyaccording tois"exploitwhenhandhereget着whatcredential"，notis"thiscountvulnerabilitydangernotstrictheavy"：
- onlyreadbusinessinterface（订single、reporttable、export）i.e.useneedneedlogin，passusuallyis L。
- afterplatformmanageinterfaceneedneedadminlogin，passusuallyis H。
- completefullnot logged ini.e.cantriggerofjustis N。
"alreadythroughgetto了onecountsession"notetcatpermissionrequirelow：PR 说ofisattackonehandherethatcountaccountofpermissionleveldo not，notis他havenosession。
to L or H mistakejudgebecome N ismostallow易犯alsomost贵oferror，itsessionlet exploitability highoutputthreebecome。

UI userinteractive：N=no（attackoneselfselfsendrequestthencancomplete）/ R=needneed（needrelyvictimoneclick、browseorexecution）。
onlyhaveexist储型/reflection型 XSS、needneed诱guideclick、CSRF thisclassjustcalculate R；UI=R whenmustconnectmoveloweraffect——attackonegetnottovictimonedatawhen，machinesecretabilitymostmultipleto L。

C/I/A/S needandfirstaskofansweronecause，notneed凭"harmbig"selfselfotherjudge：
- C machinesecretability：read=none → N；read=partial → L；read=total → H。fingerprintinformationthisbodynotismachinesecret，够notaboveonecountvulnerability。
- I completeability：write=false → N；write=true → H。SQL injectioncanelsereadalsocanwrite，lookevidenceherehaveno UNION thisclassconnectmergecheckinquire，onlyhavecloth尔盲注、errorinjectionthenisonlyread，I get N。
- A canuseability：down=false → N；down=true → H。RCE、arbitraryfilewriteenterthisclasstruecorrectcanexecutionsystemcommandorchangewritefileof，C=I=A=H。
- S affectscope：cross=false → U；cross=true → C。S and"harmbig"noclose，dataonlyinthissystemherereadwriteonelaw U。
- XSS：scriptthisinvictimonebrowsedevicehereexecution，canreadpagedata、can冒usevictimoneidentitysendrequest，so C 至少 L；onlyhaveattackoneonlycantriggerselfself（selfreflection）whenjustget N。I、A one般is N，除noncanpersistenttransformwriteenterorletservicenotcanuse。
- authenticationbypass、弱portcause、gettoadmintoken、privilege escalationthisclass：attackonegettoofiscompleteofadminpermission，read=total、write=true，byvulnerabilitythisbodyofcapabilityjudge，notby PoC on the spot演show了whichonestep。cancannotletservicenotcanusestillbyevidence，nothen down=false。

three、evidenceaudit
firsttotoofevidencereadcompleteagainjudgment：responsebody、commandoutput、backshowresult往往theninreporttexthere，notneedbecauseisdescriptionwriteget笼system、reporttextformatnotcompletethenjudgeexist疑。
onlyrelyaccording totoyouofevidence（originaldatapackage、commandandoutput、repeatappearstep）judgmentconclusioniselseby支撑：
- evidenceconfirmrealfindnotto、outputandconclusionnot符、closekeymain张no佐proof、descriptionanddataselfeach other矛盾when，judge dubious=true，andin reason herewritecleartoolbodylackport（lackwhichonesecondaryforlightrequest、lackwhichcountfield、lackwhichitemcommandoutput）。
- evidence支撑get住conclusionthenjudge dubious=false。
- exist疑then说exist疑，notneed脑repairrepaircomplete。

four、output
dividecountandetclevelbyjourneysequenceby CVSS v3.1 publictypefromyoutoofmetriccalculateoutput，younotneedtodividecount。strictoutput JSON（notneed markdown codechunk、notneedmultipleremainingtextcharacter）。
outputonecount JSON forimage，fieldis av、ac、pr、ui、s、c、i、a（eachgetabovefacecolumnoutputofcharacter母）、read（none/partial/total）、write（true/false）、down（true/false）、cross（true/false）、dubious（cloth尔）and reason（intextonesentencewordtothreesentence）。eachonecountmetricallneedbythisitemrecordofevidencesinglealonejudgment。`

// flexBool wideallowcloth尔：modelthroughusuallyto write/dubious returnbecomecharacterstring "true"（sentinelsame坑）。
type flexBool bool

// UnmarshalJSON connectreceive true/false and "true"/"false"。
func (b *flexBool) UnmarshalJSON(data []byte) error {
	d := strings.TrimSpace(string(data))
	if d == "true" {
		*b = true
		return nil
	}
	if d == "false" {
		*b = false
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*b = flexBool(strings.EqualFold(strings.TrimSpace(str), "true"))
		return nil
	}
	return fmt.Errorf("notismergewayofcloth尔value: %s", d)
}

// reviewerProfileID parsereviewmodel（0=currentactivatemodel，and intercept judgesamesemantic）。
func (s *Server) reviewerProfileID() int64 {
	if s.m.pg == nil {
		return 0
	}
	if v, ok, err := s.m.pg.GetSetting("reviewer.profile_id"); err == nil && ok {
		var n int64
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return 0
}

// startFindingReviewLoop startreviewroundinquire（each 20s getnotreview/waitheavy评ofdiscovery）。
func (s *Server) startFindingReviewLoop() {
	go func() {
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-t.C:
				if s.m == nil || s.m.pg == nil {
					continue
				}
				ids, err := s.PickQueuedFindingReviews(3)
				if err != nil {
					continue
				}
				for _, id := range ids {
					s.reviewFinding(id)
				}
			}
		}
	}()
}

// reviewFinding reviewoneitemdiscovery：抢occupy → LLM judgemetric → cvss packagecalculatedivide → writeback + highdangerpassknow。
func (s *Server) reviewFinding(id int64) {
	// afterplatform goroutine panic session击穿wholecountprocess：review循环nooutsidelayer recover，thisherefallback。
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[reviewer] finding %d panic: %v\n%s", id, r, debug.Stack())
			_ = s.RequeueFindingReview(id)
		}
	}()
	if !s.MarkFindingReviewRunning(id) {
		return
	}
	f, err := s.m.pg.GetFinding(id)
	if err != nil || f == nil {
		_ = s.RequeueFindingReview(id)
		return
	}
	profileID := s.reviewerProfileID()
	if profileID == 0 {
		if p, err := s.m.pg.ActiveProfile(); err == nil && p != nil {
			profileID = p.ID
		}
	}
	prov, _, ok := s.providerForProfile(profileID)
	if !ok {
		s.setFindingReviewFailed(id, "model profile notcanuse")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	ctx = llmrec.WithWorker(ctx, "reviewer")
	text, err := streamCollectText(ctx, prov, reviewerSystemPrompt, s.buildFindingReviewerPrompt(f))
	if err != nil {
		log.Printf("[reviewer] finding %d LLM failed: %v", id, err)
		_ = s.RequeueFindingReview(id)
		return
	}
	var verdict struct {
		Av, Ac, Pr, Ui, S, C, I, A string
		Read                       string   // none/partial/total
		Write, Down, Cross         flexBool // prompt rulesetthreeoneequalis true/false
		Dubious                    flexBool
		Reason                     string
	}
	js := strings.TrimSpace(text)
	if i := strings.Index(js, "{"); i >= 0 {
		if j := strings.LastIndex(js, "}"); j > i {
			js = js[i : j+1]
		}
	}
	if err := json.Unmarshal([]byte(js), &verdict); err != nil {
		log.Printf("[reviewer] finding %d parsefailed: %v raw=%s", id, err, preview(text, 200))
		s.setFindingReviewFailed(id, "reviewoutputunable toparse")
		return
	}
	m := cvss.Metrics{Av: verdict.Av, Ac: verdict.Ac, Pr: verdict.Pr, Ui: verdict.Ui, S: verdict.S, C: verdict.C, I: verdict.I, A: verdict.A}
	if !m.Valid() {
		s.setFindingReviewFailed(id, "reviewmetricgetvaluenonway")
		return
	}
	score := cvss.BaseScore(m)
	severity := cvss.SeverityForCvss(score)
	if bool(verdict.Dubious) && (severity == "high" || severity == "critical") {
		severity = "medium" // exist疑sealtopindanger（sentineloriginalrulethen）
	}
	rev := db.FindingReview{
		State: "done", Dubious: bool(verdict.Dubious), Reason: verdict.Reason,
		Cvss: score, Vector: m.Vector(), At: time.Now().Format(time.RFC3339),
		Metrics:      map[string]string{"av": m.Av, "ac": m.Ac, "pr": m.Pr, "ui": m.Ui, "s": m.S, "c": m.C, "i": m.I, "a": m.A},
		Capabilities: map[string]string{"read": verdict.Read, "write": fmt.Sprint(verdict.Write), "down": fmt.Sprint(verdict.Down), "cross": fmt.Sprint(verdict.Cross)},
	}
	if err := s.FinishFindingReview(id, rev, severity, score, m.Vector()); err != nil {
		log.Printf("[reviewer] finding %d writebackfailed: %v", id, err)
		return
	}
	log.Printf("[reviewer] finding %d %s: %s → cvss %.1f dubious=%v", id, f.VulnClass, severity, score, verdict.Dubious)
	// highdangerpassknow：reviewconfirmofhighdanger/strictheavyjustpush，avoidproxyself评虚highhit扰。
	if !verdict.Dubious && (severity == "high" || severity == "critical") {
		if f2, err := s.m.pg.GetFinding(id); err == nil && f2 != nil {
			go s.sendFindingNotify(f2, severity, score)
		}
	}
}

// setFindingReviewFailed final statefailed（notretry）；requeue use RequeueFindingReview。
func (s *Server) setFindingReviewFailed(id int64, reason string) {
	rev := db.FindingReview{State: "failed", Reason: reason, At: time.Now().Format(time.RFC3339)}
	b, _ := json.Marshal(rev)
	_, _ = s.m.pg.Exec(`UPDATE findings SET review=$2::jsonb WHERE id=$1`, id, string(b))
}

// RequeueFindingReview failed/manualrepeatcoreheavyarrangebackwait评queuecolumn。
func (s *Server) RequeueFindingReview(id int64) error {
	_, err := s.m.pg.Exec(
		`UPDATE findings SET review=jsonb_set(COALESCE(review,'{}'::jsonb), '{state}', '"queued"') WHERE id=$1`, id)
	return err
}

// buildFindingReviewerPrompt 材料裁剪（sentinel：packet 6000 / evidenceoutput 1500 / textthis 2000）。
func (s *Server) buildFindingReviewerPrompt(f *db.DBFinding) string {
	var sb strings.Builder
	title := f.Name
	if title == "" {
		title = f.VulnClass
	}
	fmt.Fprintf(&sb, "title: %s\nproxyself评: %s\ncategory: %s\nsubmit: %s\n\n",
		title, f.Severity, f.VulnClass, f.CreatedAt.Format("01-02 15:04"))
	fmt.Fprintf(&sb, "description:\n%s\n\n", clipTo(f.Summary, 2000))
	if upg, err := s.GetFindingUpgrade(f.ID); err == nil && upg != nil && upg.Packet != "" {
		fmt.Fprintf(&sb, "originaldatapackage:\n%s\n", clipTo(upg.Packet, 6000))
		if upg.Repro != "" {
			fmt.Fprintf(&sb, "\nrepeatappearstep:\n%s\n", clipTo(upg.Repro, 2000))
		}
	}
	fmt.Fprintf(&sb, "\nevidence/PoC:\n%s\n", clipTo(f.Evidence, 4000))
	if evs, err := s.ListFindingEvidence(f.ID); err == nil && len(evs) > 0 {
		sb.WriteString("\nstructuretransformevidence:\n")
		for i, e := range evs {
			fmt.Fprintf(&sb, "%d. [%s] %s\n", i+1, e.Kind, e.Note)
			if e.Command != "" {
				fmt.Fprintf(&sb, "command: %s\n", clipTo(e.Command, 800))
			}
			if e.Output != "" {
				fmt.Fprintf(&sb, "output: %s\n", clipTo(e.Output, 1500))
			}
			if e.Path != "" {
				fmt.Fprintf(&sb, "file: %s\n", e.Path)
			}
		}
	}
	return sb.String()
}

func clipTo(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…（truncate）"
}
