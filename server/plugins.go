package server

// plugins.go — plugininheart（portselfsentinel plugin-center ofcanportsubcollect，MIT）。
// sentinelcompleteversioncontain Docker imagedeliver + VPS plugin-host + iframe frontend；thisversiontowardsintranet
// singlemachinedeploy裁剪is：plugin = zip（plugin.json manifest + arbitraryfile），uploadsolvepackageto
// <data>/plugins/<id>/，manifest declaration capabilities and mcp servers；enablewhento
// mcp servers by plugin-<id>-<name> writeenter mcp_servers table（stdio each otherforcommandparseis
// plugindirectoryinsideabsolutelyforpath），stopuse/deletewhenremove——toolthroughsincehave MCP passroutehangto agent。
// notdo（such asrealrecord）：VPS 远endlodgemain、Docker imageconstructbuild、pluginselfcarry iframe UI。

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"github.com/Autumn-27/artex/db"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type pluginManifest struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Capabilities []string `json:"capabilities"`
	MCP          []struct {
		Name      string            `json:"name"`
		Transport string            `json:"transport"` // stdio / http / sse
		Command   string            `json:"command"`
		Args      []string          `json:"args"`
		Env       map[string]string `json:"env"`
		URL       string            `json:"url"`
		Insecure  bool              `json:"insecure"`
	} `json:"mcp"`
}

type pluginEntry struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Capabilities []string `json:"capabilities"`
	Enabled      bool     `json:"enabled"`
	Dir          string   `json:"dir"`
}

func (s *Server) pluginsRoot() string { return filepath.Join(s.m.dir, "plugins") }

func (s *Server) loadPlugins() []pluginEntry {
	var out []pluginEntry
	if s.m.pg == nil {
		return out
	}
	if v, ok, _ := s.m.pg.GetSetting("plugins"); ok && v != "" {
		_ = json.Unmarshal([]byte(v), &out)
	}
	return out
}

func (s *Server) savePlugins(list []pluginEntry) error {
	b, _ := json.Marshal(list)
	return s.m.pg.SetSetting("plugins", string(b))
}

func (s *Server) registerPluginRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/plugins", s.pluginsList)
	mux.HandleFunc("POST /api/plugins", s.pluginsUpload)
	mux.HandleFunc("PUT /api/plugins/{id}", s.pluginsToggle)
	mux.HandleFunc("DELETE /api/plugins/{id}", s.pluginsDelete)
}

func (s *Server) pluginsList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"items": s.loadPlugins(), "root": s.pluginsRoot()})
}

// pluginsUpload receive zip：rootdirectoryorsinglelayersubdirectoryherehave plugin.json。
func (s *Server) pluginsUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, 400, "uploadparsefailed: "+err.Error())
		return
	}
	f, hdr, err := r.FormFile("package")
	if err != nil {
		writeErr(w, 400, "lack package filedomain")
		return
	}
	defer f.Close()
	zr, err := zip.NewReader(&readerAt{r: f}, hdr.Size)
	if err != nil {
		writeErr(w, 400, "notismergeway zip")
		return
	}
	// find manifest frontsuffix（root or onelayersubdirectory）
	var prefix string
	var manifest *pluginManifest
	for _, zf := range zr.File {
		name := zf.Name
		if base := filepath.Base(name); base == "plugin.json" {
			depth := strings.Count(strings.TrimSuffix(name, "/"), "/")
			if depth <= 1 {
				prefix = strings.TrimSuffix(strings.TrimSuffix(name, "plugin.json"), "/")
				prefix = strings.TrimSuffix(prefix, "/") + "/"
				rc, oerr := zf.Open()
				if oerr != nil {
					continue
				}
				b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
				rc.Close()
				var m pluginManifest
				if json.Unmarshal(b, &m) == nil {
					manifest = &m
				}
			}
		}
	}
	if manifest == nil || strings.TrimSpace(manifest.Name) == "" {
		writeErr(w, 400, "compresspackageinsidenot foundcontain name of plugin.json（rootdirectoryoronelayersubdirectory）")
		return
	}
	id := slugDoctrine(manifest.Name)
	list := s.loadPlugins()
	for _, p := range list {
		if p.ID == id {
			writeErr(w, 409, "samenamepluginalready exists："+id)
			return
		}
	}
	dir := filepath.Join(s.pluginsRoot(), id)
	_ = os.RemoveAll(dir)
	if err := extractZip(zr, dir, prefix); err != nil {
		writeErr(w, 500, "solvepackagefailed: "+err.Error())
		return
	}
	entry := pluginEntry{
		ID: id, Name: manifest.Name, Description: manifest.Description,
		Capabilities: manifest.Capabilities, Enabled: false, Dir: dir,
	}
	list = append(list, entry)
	if err := s.savePlugins(list); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, entry)
}

// pluginsToggle startstop：enable=by manifest sync mcp_servers row；stopuse=removeforshouldrow。
func (s *Server) pluginsToggle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct{ Enabled bool }
	if err := decode(r, &body); err != nil {
		writeErr(w, 400, "requestbodyinvalid")
		return
	}
	list := s.loadPlugins()
	idx := -1
	for i, p := range list {
		if p.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		writeErr(w, 404, "pluginnot existin")
		return
	}
	if body.Enabled {
		if err := s.syncPluginMCP(list[idx]); err != nil {
			writeErr(w, 500, "register MCP failed: "+err.Error())
			return
		}
	} else {
		s.removePluginMCP(id)
	}
	list[idx].Enabled = body.Enabled
	_ = s.savePlugins(list)
	writeJSON(w, 200, list[idx])
}

func (s *Server) pluginsDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	list := s.loadPlugins()
	var out []pluginEntry
	for _, p := range list {
		if p.ID == id {
			s.removePluginMCP(id)
			_ = os.RemoveAll(p.Dir)
			continue
		}
		out = append(out, p)
	}
	if len(out) == len(list) {
		writeErr(w, 404, "pluginnot existin")
		return
	}
	_ = s.savePlugins(out)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// syncPluginMCP by manifest writeenter mcp_servers（name=plugin-<id>-<srv>，幂etc upsert）。
func (s *Server) syncPluginMCP(p pluginEntry) error {
	mf, err := readPluginManifest(p.Dir)
	if err != nil {
		return err
	}
	existing, _ := s.m.pg.ListMCP()
	byName := map[string]int64{}
	for _, m := range existing {
		byName[m.Name] = m.ID
	}
	for _, srv := range mf.MCP {
		if srv.Name == "" {
			continue
		}
		name := fmt.Sprintf("plugin-%s-%s", p.ID, srv.Name)
		cmd := srv.Command
		if srv.Transport == "stdio" && cmd != "" && !filepath.IsAbs(cmd) {
			cmd = filepath.Join(p.Dir, cmd)
		}
		args, _ := json.Marshal(srv.Args)
		env, _ := json.Marshal(srv.Env)
		row := db.MCPServer{
			Name: name, Transport: srv.Transport, Command: cmd,
			Args: args, Env: env, URL: srv.URL, Enabled: true, Insecure: srv.Insecure,
		}
		if id, ok := byName[name]; ok {
			row.ID = id
		}
		if _, err := s.m.pg.SaveMCP(&row); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) removePluginMCP(id string) {
	existing, _ := s.m.pg.ListMCP()
	prefix := fmt.Sprintf("plugin-%s-", id)
	for _, m := range existing {
		if strings.HasPrefix(m.Name, prefix) {
			_ = s.m.pg.DeleteMCP(m.ID)
		}
	}
}

func readPluginManifest(dir string) (*pluginManifest, error) {
	b, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return nil, fmt.Errorf("plugindirectorylack plugin.json")
	}
	var m pluginManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("plugin.json parsefailed: %v", err)
	}
	return &m, nil
}

func extractZip(zr *zip.Reader, dest, prefix string) error {
	for _, zf := range zr.File {
		name := strings.TrimPrefix(zf.Name, prefix)
		if name == "" {
			continue
		}
		if strings.Contains(name, "..") {
			continue // 防穿越
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		if zf.FileInfo().IsDir() {
			_ = os.MkdirAll(target, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(rc, 100<<20))
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

type readerAt struct {
	r    io.Reader
	buf  []byte
	done bool
}

func (ra *readerAt) ReadAt(p []byte, off int64) (int, error) {
	// multipart filenotsupportrandommachineaccess；firstsecondarycallreadfullvolumeandbufferexist（zip.NewReader sessionmultiplesecondary ReadAt）。
	if !ra.done {
		b, err := io.ReadAll(ra.r)
		if err != nil && err != io.EOF {
			return 0, err
		}
		ra.buf, ra.done = b, true
	}
	if off >= int64(len(ra.buf)) {
		return 0, io.EOF
	}
	n := copy(p, ra.buf[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
