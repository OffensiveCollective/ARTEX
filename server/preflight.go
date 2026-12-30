package server

import (
	"log"
	"os/exec"
	"sort"
	"strings"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/internal/sandbox"
)

// toolBinaryRequirements maps a custom-tool key to the external binaries its
// script shells out to. The panel image is deliberately minimal (see Dockerfile):
// the scanners live in the worker sandbox image, and a deployment that runs the
// panel with ARTEX_SANDBOX_MODE=local needs them inside the panel container
// instead. When they are missing the tool does not fail at start-up — it fails on
// every single call, deep inside an agent turn, and the agent records facts like
// "http_probe is not available" while the operator sees a task that "works".
//
// Keeping the mapping here (and warning at boot) turns that silent breakage into
// one explicit log line, which is what a fresh image tends to need.
var toolBinaryRequirements = map[string][]string{
	"content_discovery": {"ffuf"},
	"port_scan":         {"nmap"},
	"subdomain_enum":    {"python3"},
	"http_probe":        {"python3"},
	"tls_info":          {"python3"},
	"jwt_toolkit":       {"python3"},
	"cors_test":         {"python3"},
	"browser_capture":   {"python3"},
}

// missingToolBinaries reports which required binaries are absent for the enabled
// custom tools. It is pure (look is injected) so the mapping stays testable
// without a container.
func missingToolBinaries(enabledTools []string, look func(string) bool) map[string][]string {
	missing := map[string][]string{}
	for _, key := range enabledTools {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		for _, bin := range toolBinaryRequirements[key] {
			if look(bin) {
				continue
			}
			missing[key] = append(missing[key], bin)
		}
	}
	return missing
}

// preflightToolBinaries logs, once per start, whether the enabled custom tools can
// actually run in the current execution mode. It never blocks start-up: an
// operator may deliberately disable a tool, and a missing scanner must not take
// the panel down.
func (s *Server) preflightToolBinaries() {
	if s == nil || s.m == nil || s.m.pg == nil {
		return
	}
	rows, err := s.m.pg.ListCustomTools()
	if err != nil {
		log.Printf("[preflight] 无法读取自定义工具列表: %v", err)
		return
	}
	enabled := make([]string, 0, len(rows))
	for _, t := range rows {
		if t.Kind == "shell" || !t.Enabled {
			continue
		}
		enabled = append(enabled, t.Key)
	}
	if len(enabled) == 0 {
		return
	}
	sort.Strings(enabled)
	missing := missingToolBinaries(enabled, func(bin string) bool {
		_, lookErr := exec.LookPath(bin)
		return lookErr == nil
	})
	mode := "local"
	if mgr := sandbox.Default(); mgr != nil && mgr.Enabled() {
		mode = "docker"
	}
	names := make([]string, 0, len(missing))
	for key := range missing {
		names = append(names, key)
	}
	sort.Strings(names)
	if len(names) == 0 {
		log.Printf("[preflight] 自定义脚本工具依赖检查通过 (sandbox=%s, 已启用 %d 个)", mode, len(enabled))
		return
	}
	for _, key := range names {
		log.Printf("[preflight] 警告: 工具 %q 已启用但缺少可执行文件 %s (sandbox=%s)；该工具每次调用都会失败，"+
			"请把依赖装进当前执行环境，或改用 ARTEX_SANDBOX_MODE=docker 让工具跑在 sandbox 镜像里",
			key, strings.Join(missing[key], ", "), mode)
	}
}

// toolEnabled reports whether a custom tool row is enabled; kept next to the
// preflight so both agree on what "enabled" means.
func toolEnabled(t db.CustomTool) bool { return t.Enabled }
