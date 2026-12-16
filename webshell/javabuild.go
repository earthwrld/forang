package webshell

// javabuild.go — Java dynamicpayloadofrunwhencompile。
//
// 仓libraryhereonlyexist .java source code（go:embed entertwoentermake，stilliscanreadbrighttext，notopenafterdoor），
// firstsecondaryuseusewhentunethismachine javac compileoutput class，ofafterby「source codecontent + javac version」hitbufferexist。
// thissamplesincenonotcanauditoftwoentermakeartifactenterversionlibrary，alsonotrequiretargetendhaveanycompileenvironment。
//
// bufferexistkeycontain javac version：switch JDK afterbytecodemainversionsessionchange（52.0 / 61.0 …），
// notareadividethensessiontoaboveonecount JDK editoutputcomeof class usetonewenvironmenthere。

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed java/forang/*.java
var javaSources embed.FS

// javaPayloadClass compileartifactinmainclasspathbelowofeach otherforbitset。
const javaPayloadClass = "forang/Payload.class"

var (
	javaBuildMu  sync.Mutex
	javaBuilt    bool
	javaClass    []byte
	javaBuildErr error
)

// BuildJavaPayload returncompile好of forang.Payload class byte。
// resultprocessinsidebufferexistonesecondary；磁diskbufferexistcrossprocessrepeatuse，heavystartafternotmustheavynewcompile。
func BuildJavaPayload() ([]byte, error) {
	javaBuildMu.Lock()
	defer javaBuildMu.Unlock()
	if javaBuilt {
		return javaClass, javaBuildErr
	}
	javaClass, javaBuildErr = buildJavaPayload()
	javaBuilt = true
	return javaClass, javaBuildErr
}

// ResetJavaPayloadCache discardprocessinsidebufferexist（changesource codeafteroftestuse）。
func ResetJavaPayloadCache() {
	javaBuildMu.Lock()
	defer javaBuildMu.Unlock()
	javaBuilt = false
	javaClass, javaBuildErr = nil, nil
}

func buildJavaPayload() ([]byte, error) {
	javac, err := findJavac()
	if err != nil {
		return nil, err
	}
	release, ver := javacRelease(javac)
	digest, err := javaSourceDigest()
	if err != nil {
		return nil, err
	}

	cacheDir, err := javaCacheDir()
	if err == nil {
		target := filepath.Join(cacheDir, digest+"-"+ver+".class")
		if b, readErr := os.ReadFile(target); readErr == nil && len(b) > 0 {
			return b, nil
		}
	}

	tmp, err := os.MkdirTemp("", "forang-java-*")
	if err != nil {
		return nil, fmt.Errorf("createcompiletemporarydirectoryfailed: %w", err)
	}
	defer os.RemoveAll(tmp)

	// source codeandartifactallputinsameonecounttemporarydirectorybelow，follow着 defer onestartclean，notkeep残keep
	srcs, err := javaWriteSources(filepath.Join(tmp, "src"))
	if err != nil {
		return nil, err
	}
	outDir := filepath.Join(tmp, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	args := []string{"-encoding", "UTF-8", "-nowarn", "-d", outDir}
	if release {
		args = append(args, "--release", "8")
	} else {
		args = append(args, "-source", "8", "-target", "8")
	}
	args = append(args, srcs...)

	cmd := exec.Command(javac, args...)
	cmd.Env = append(os.Environ(), "LANG=C.UTF-8")
	if out, runErr := cmd.CombinedOutput(); runErr != nil {
		return nil, fmt.Errorf("javac compilefailed: %v\n%s", runErr, strings.TrimSpace(string(out)))
	}

	classPath := filepath.Join(outDir, filepath.FromSlash(javaPayloadClass))
	b, err := os.ReadFile(classPath)
	if err != nil {
		return nil, fmt.Errorf("compilesuccessbutfindnotto %s: %w", javaPayloadClass, err)
	}
	// carrieronlysession defineClass thisonecountclass。source codehereone旦appearinsidedepartmentclass、匿nameclass、lambda generateof
	// 辅助class，javac sessionforeheadoutsideproduceoutput Payload$1.class，targetendloadwhenthenis NoClassDefFoundError
	// ——threadabovetableappearis「connectabove了buteachoperationallerror」，很难setbit。incompileranksegmentthen拦住。
	if extra := extraJavaClasses(outDir); len(extra) > 0 {
		return nil, fmt.Errorf("Java payloadmustissinglecountclass，butcompileproduceoutput了foreheadoutside class：%s。"+
			"pleaseremove匿nameinsidedepartmentclass/lambda（canchangeusegeneralpassstaticwaywayorhandwrite循环）", strings.Join(extra, ", "))
	}
	if len(b) < 4 || b[0] != 0xCA || b[1] != 0xFE || b[2] != 0xBA || b[3] != 0xBE {
		return nil, errors.New("compileartifactnotismergeway class（magic not符）")
	}
	if cacheDir != "" {
		if err := os.MkdirAll(cacheDir, 0o755); err == nil {
			_ = os.WriteFile(filepath.Join(cacheDir, digest+"-"+ver+".class"), b, 0o644)
		}
	}
	return b, nil
}

// findJavac excellentfirstuse JAVA_HOME，thatsecondary PATH。findnottowhentooutputcanexecutionoffixedprompt，
// andnotisletabovelayergettoonesentence "exec: javac: not found"。
func findJavac() (string, error) {
	if home := os.Getenv("JAVA_HOME"); home != "" {
		cand := filepath.Join(home, "bin", "javac")
		if _, err := os.Stat(cand); err == nil {
			return cand, nil
		}
		if _, err := os.Stat(cand + ".exe"); err == nil {
			return cand + ".exe", nil
		}
	}
	if p, err := exec.LookPath("javac"); err == nil {
		return p, nil
	}
	return "", errors.New("not found javac：Java dynamicpayloadneedneedthismachinesafeinstall JDK（JRE notcontaincompiledevice）。" +
		"pleasesafeinstall JDK 8+ aftersettings JAVA_HOME，orto javac addenter PATH")
}

// javacRelease judgment javac iselsesupport --release（JDK 9+），andreturnversionnumberuseatbufferexistkey。
func javacRelease(javac string) (bool, string) {
	out, err := exec.Command(javac, "-version").CombinedOutput()
	if err != nil {
		return false, "unknown"
	}
	// outputshapesuch as "javac 21.0.1" or "javac 1.8.0_431"，andnewold JDK allwritein stderr
	m := regexp.MustCompile(`javac\s+(\d+)`).FindStringSubmatch(string(out))
	if m == nil {
		return false, "unknown"
	}
	major, _ := strconv.Atoi(m[1])
	if major == 1 { // 1.8 form
		return false, "8"
	}
	return major >= 9, strconv.Itoa(major)
}

// javaSourceDigest only遍历insideembedsource codecalculatesummary，notfalldisk：bufferexisthitwhencanbyskippassed IO。
// filenamealsoentersummary——changeclassnameandnotchangecontentwhenbufferexistmustinvalid。
func javaSourceDigest() (string, error) {
	h := sha256.New()
	var walk func(dir string) error
	count := 0
	walk = func(dir string) error {
		list, err := javaSources.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range list {
			p := dir + "/" + e.Name()
			if e.IsDir() {
				if err := walk(p); err != nil {
					return err
				}
				continue
			}
			if !strings.HasSuffix(e.Name(), ".java") {
				continue
			}
			data, err := javaSources.ReadFile(p)
			if err != nil {
				return err
			}
			h.Write([]byte(strings.TrimPrefix(p, "java/")))
			h.Write([]byte{0})
			h.Write(data)
			h.Write([]byte{0})
			count++
		}
		return nil
	}
	if err := walk("java"); err != nil {
		return "", err
	}
	if count == 0 {
		return "", errors.New("insideembed Java source codeisempty")
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// javaWriteSources toinsideembedsource codebypackagepathdisplayopento baseDir，return javac needcompileoffilecolumntable。
func javaWriteSources(baseDir string) ([]string, error) {
	var files []string
	var walk func(dir string) error
	walk = func(dir string) error {
		list, err := javaSources.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range list {
			p := dir + "/" + e.Name()
			if e.IsDir() {
				if err := walk(p); err != nil {
					return err
				}
				continue
			}
			if !strings.HasSuffix(e.Name(), ".java") {
				continue
			}
			data, err := javaSources.ReadFile(p)
			if err != nil {
				return err
			}
			dst := filepath.Join(baseDir, filepath.FromSlash(strings.TrimPrefix(p, "java/")))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				return err
			}
			files = append(files, dst)
		}
		return nil
	}
	if err := walk("java"); err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func javaCacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "forang", "java-payload"), nil
}

// extraJavaClasses columnoutputmainclassofoutsideof .class artifact（insidedepartmentclass、匿nameclassetc）。
// each otherforpatharrangesequenceafterreturn，便aterrorinformationstablesetcancomparefor。
func extraJavaClasses(outDir string) []string {
	var extra []string
	main := filepath.Clean(filepath.FromSlash(javaPayloadClass))
	_ = filepath.Walk(outDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || !strings.HasSuffix(p, ".class") {
			return nil
		}
		rel, rerr := filepath.Rel(outDir, p)
		if rerr != nil {
			return nil
		}
		if filepath.Clean(rel) != main {
			extra = append(extra, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(extra)
	return extra
}
