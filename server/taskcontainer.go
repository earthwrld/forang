package server

// taskcontainer.go — eachtaskonecount Kali allowdevice（portselfsentinel docker.ts ofsemantic，适allocate
// ARTEX straightrun VM of架construct）：opencloseopenafter，taskinside（TaskID>0）of Bash callchangeis
// `docker exec artex-task-<id>` execution——toolsafeinstall/scan/爆破of污染and风险bycloseenter
// onesecondaryabilityallowdevice，VM lodgemainmaintain干净；forword（TaskID=0）notallowdevicetransform（needneedlodgemainof adb etc）。
// imagedefault kalilinux/kali-rolling（canconfigurationimagename/imagesourcefrontsuffix）；samepathmount
// <workDir> 保proof SDK filetool（lodgemainside）andallowdeviceinsidepathonecause；host network（canchange）。
// allowdevice懒create（firstsecondary Bash when ensureRunning），taskdeletewhenallowdevicekeep（canmanualclear），
// startwhenautomaticcleannomainallowdevice。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Autumn-27/artex/agent"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
)

const (
	containerSettingEnabled = "task_container.enabled"
	containerSettingImage   = "task_container.image"
	containerSettingNetwork = "task_container.network" // host / bridge
	defaultContainerImage   = "forang-agent:latest"    // 仓library docker/forang-agent.Dockerfile（built-intoolcollect）
	agentDockerfileName     = "forang-agent.Dockerfile"
	agentImageBuildTimeout  = 20 * time.Minute
)

func (s *Server) containerConfig() (on bool, image, network string) {
	image, network = defaultContainerImage, "host"
	if s.m.pg == nil {
		return
	}
	if v, ok, _ := s.m.pg.GetSetting(containerSettingEnabled); ok {
		on = v == "true" || v == "1"
	}
	if v, ok, _ := s.m.pg.GetSetting(containerSettingImage); ok && strings.TrimSpace(v) != "" {
		image = strings.TrimSpace(v)
	}
	if v, ok, _ := s.m.pg.GetSetting(containerSettingNetwork); ok && (v == "host" || v == "bridge") {
		network = v
	}
	return
}

func containerName(taskID int64) string { return fmt.Sprintf("artex-task-%d", taskID) }

func dockerCmd(ctx context.Context, args ...string) (string, error) {
	c, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var buf bytes.Buffer
	cmd := exec.CommandContext(c, "docker", args...)
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

// ensureAgentImage imagelacklosewhenfromrandompackage Dockerfile automaticconstructbuild（forang-agent built-in
// curl/python3/nmap/sqlmap etctoolcollect——naked kali imageconnect curl allno，agent onlycan
// exitback repeater_send）。non forang-agent imagenamenotdoautomaticconstructbuild（customimageself管）。
// Dockerfile findsmoothsequence：canexecutionfiledirectory/docker/ → workRoot/docker/。
func ensureAgentImage(ctx context.Context, image string) error {
	out, err := dockerCmd(ctx, "image", "inspect", image)
	if err == nil {
		return nil // already exists
	}
	_ = out
	if !strings.HasPrefix(image, "forang-agent") {
		return nil // customimage：notautomaticconstructbuild
	}
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	candidates := []string{
		filepath.Join(filepath.Dir(exe), "docker", agentDockerfileName),
		filepath.Join(workRoot, "docker", agentDockerfileName),
	}
	var dir string
	for _, c := range candidates {
		if st, serr := os.Stat(c); serr == nil && !st.IsDir() {
			dir = filepath.Dir(c)
			break
		}
	}
	if dir == "" {
		return fmt.Errorf("not found %s（imagenotconstructbuildandrandompackagedirectoryno Dockerfile），pleaseset docker/forang-agent.Dockerfile afterheavystartormanual docker build", agentDockerfileName)
	}
	log.Printf("[container] image %s lacklose，automaticconstructbuild（%s，mostlong %s）…", image, dir, agentImageBuildTimeout)
	if err := buildAgentImage(ctx, image, dir); err != nil {
		return fmt.Errorf("automaticconstructbuildfailed: %v（canmanualexecution: docker build -t %s %s）", err, image, dir)
	}
	log.Printf("[container] image %s constructbuildcomplete", image)
	return nil
}

// buildAgentImage docker build（longtimeout；国insideconstructbuildsuggestionfirstset APT_MIRROR build-arg
// point toimagestation，thisheredefaultgo Dockerfile built-insource）。
func buildAgentImage(ctx context.Context, image, dir string) error {
	c, cancel := context.WithTimeout(ctx, agentImageBuildTimeout)
	defer cancel()
	var buf bytes.Buffer
	cmd := exec.CommandContext(c, "docker", "build", "-t", image, "-f", filepath.Join(dir, agentDockerfileName), dir)
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		tail := buf.String()
		if len(tail) > 800 {
			tail = tail[len(tail)-800:]
		}
		return fmt.Errorf("%v: %s", err, tail)
	}
	return nil
}

// ensureTaskContainer: not existinthencreate+start，existinnotrunthen start。
func ensureTaskContainer(ctx context.Context, taskID int64, image, network string) error {
	name := containerName(taskID)
	out, err := dockerCmd(ctx, "inspect", "-f", "{{.State.Running}}", name)
	if err == nil {
		if strings.TrimSpace(out) == "true" {
			return nil
		}
		if _, serr := dockerCmd(ctx, "start", name); serr == nil {
			return nil
		}
		// existinbut坏了：deletedropheavybuild。
		_, _ = dockerCmd(ctx, "rm", "-f", name)
	}
	if err := ensureAgentImage(ctx, image); err != nil {
		return fmt.Errorf("taskimage %s notcanuse: %v", image, err)
	}
	args := []string{"run", "-d", "--name", name}
	if network == "host" {
		args = append(args, "--network", "host")
	}
	// samepathmount（sentinelsemantic）：lodgemain <workDir> == allowdeviceinsidepath，SDK filetooland
	// allowdevice Bash looktosameoneportionfile。workDir = m.dir（platformdataroot）。
	args = append(args, "-v", fmt.Sprintf("%s:%s", workRoot, workRoot), image, "sleep", "infinity")
	out, err = dockerCmd(ctx, args...)
	if err != nil {
		return fmt.Errorf("createallowdevicefailed: %v %s", err, strings.TrimSpace(out))
	}
	log.Printf("[container] task %d allowdevicealreadycreate（%s/%s）", taskID, image, network)
	return nil
}

// workRoot ismountenterallowdeviceofplatformroot（server New whenby m.dir fill）。
var workRoot = "/root/Desktop/artex"

// dockerBashTool constructbuildand SDK Bash samenamesame schema ofallowdeviceversion：callchangego
// docker exec -w <cwd>。cwd by toolcontext notcanget——SDK Bash of cwd semanticget
// sessionworkdirectory，thishereuse workRoot belowbyneed cd（commandselfself cd i.e.can；-w setplatformroot）。
func dockerBashTool(taskID int64, image, network string) actool.CoreTool {
	return actool.Build(actool.Spec{
		Name:        "Bash",
		Description: "intask专belong Kali allowdeviceinsideexecutioncommand（隔离environment；toolpleasefirst apt install）。parametersamestandard Bash。",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command":    map[string]any{"type": "string", "description": "needexecutionof shell command"},
				"timeout_ms": map[string]any{"type": "integer", "description": "timeout毫second，default 120000"},
			},
			"required": []string{"command"},
		},
		Permissions: func(context.Context, json.RawMessage, acperm.Context) acperm.Decision { return acperm.Allowed() },
		Run: func(ctx context.Context, in json.RawMessage, _ *actool.ToolContext) (actool.Result, error) {
			var a struct {
				Command   string `json:"command"`
				TimeoutMs int    `json:"timeout_ms"`
			}
			if err := json.Unmarshal(in, &a); err != nil || strings.TrimSpace(a.Command) == "" {
				return actool.Errorf("command required"), nil
			}
			if err := ensureTaskContainer(ctx, taskID, image, network); err != nil {
				return actool.Errorf("allowdevicenotthen绪: " + err.Error()), nil
			}
			timeout := time.Duration(a.TimeoutMs) * time.Millisecond
			if timeout <= 0 {
				timeout = 120 * time.Second
			}
			if timeout > 10*time.Minute {
				timeout = 10 * time.Minute
			}
			c, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			var buf bytes.Buffer
			cmd := exec.CommandContext(c, "docker", "exec", "-w", workRoot, containerName(taskID), "sh", "-c", a.Command)
			cmd.Stdout, cmd.Stderr = &buf, &buf
			err := cmd.Run()
			out := buf.String()
			const cap = 30000
			if len(out) > cap {
				out = out[:cap] + "\n…（outputalreadytruncate）"
			}
			if err != nil && c.Err() == context.DeadlineExceeded {
				return actool.Text(out + "\n（timeout终止）"), nil
			}
			if err != nil {
				return actool.Text(fmt.Sprintf("%s\n（exitoutputcodeexception: %v）", out, err)), nil
			}
			return actool.Text(out), nil
		},
	})
}

// swapBashForContainers hangin ToolResolve ofafter（server.assembly herecall）：
// allowdevicemodeopen && istaskrun && thistoolis SDK Bash → switchbecome docker exec version。
func (s *Server) swapBashForContainers(ctx context.Context, tools []actool.CoreTool) []actool.CoreTool {
	on, image, network := s.containerConfig()
	if !on {
		return tools
	}
	ri := agent.RunInfoFrom(ctx)
	if ri.TaskID == 0 {
		return tools
	}
	out := make([]actool.CoreTool, 0, len(tools))
	for _, t := range tools {
		if t.Name() == "Bash" {
			out = append(out, dockerBashTool(ri.TaskID, image, network))
			continue
		}
		out = append(out, t)
	}
	return out
}

// cleanupOrphanContainers startwhendeletetaskalreadynot existinof artex-task-* allowdevice。
func (s *Server) cleanupOrphanContainers() {
	if s.m.pg == nil {
		return // librarynotcanusewhenonelawnotclear：taskExists for nil 恒 false，sessionmistakedeletealltaskallowdevice
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := dockerCmd(ctx, "ps", "-a", "--format", "{{.Names}}")
	if err != nil {
		return
	}
	for _, name := range strings.Split(out, "\n") {
		name = strings.TrimSpace(name)
		if !strings.HasPrefix(name, "artex-task-") {
			continue
		}
		var id int64
		if _, err := fmt.Sscanf(strings.TrimPrefix(name, "artex-task-"), "%d", &id); err != nil || !s.taskExists(id) {
			_, _ = dockerCmd(ctx, "rm", "-f", name)
			log.Printf("[container] cleannomainallowdevice %s", name)
		}
	}
}

func (s *Server) taskExists(id int64) bool {
	if id <= 0 || s.m.pg == nil {
		return false
	}
	var one int
	return s.m.pg.QueryRow(`SELECT 1 FROM tasks WHERE id=$1`, id).Scan(&one) == nil
}

// ---------- HTTP ----------

func (s *Server) registerContainerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/task-container", s.containerGet)
	mux.HandleFunc("PUT /api/task-container", s.containerSet)
}

func (s *Server) containerGet(w http.ResponseWriter, r *http.Request) {
	on, image, network := s.containerConfig()
	writeJSON(w, 200, map[string]any{"enabled": on, "image": image, "network": network})
}

func (s *Server) containerSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled *bool   `json:"enabled"`
		Image   *string `json:"image"`
		Network *string `json:"network"`
	}
	if err := decode(r, &body); err != nil {
		writeErr(w, 400, "requestbodyinvalid")
		return
	}
	if body.Enabled != nil {
		_ = s.m.pg.SetSetting(containerSettingEnabled, boolStr(*body.Enabled))
	}
	if body.Image != nil && strings.TrimSpace(*body.Image) != "" {
		_ = s.m.pg.SetSetting(containerSettingImage, strings.TrimSpace(*body.Image))
	}
	if body.Network != nil && (*body.Network == "host" || *body.Network == "bridge") {
		_ = s.m.pg.SetSetting(containerSettingNetwork, *body.Network)
	}
	s.containerGet(w, r)
}
