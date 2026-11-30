package scanner

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/bingooyong/oh-my-blueprint/internal/strictio"
)

var simpleName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,100}$`)
var makeTarget = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_. -]*):([^=]|$)`)
var moduleName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._~/-]*$`)

const goVersionPart = `(?:0|[1-9][0-9]*)`
const goPrereleaseIdentifier = `(?:` + goVersionPart + `|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)`
const goBuildIdentifier = `[0-9A-Za-z-]+`

var goModuleVersion = regexp.MustCompile(
	`^v` + goVersionPart +
		`(?:\.` + goVersionPart +
		`(?:\.` + goVersionPart +
		`(?:-` + goPrereleaseIdentifier + `(?:\.` + goPrereleaseIdentifier + `)*)?` +
		`(?:\+` + goBuildIdentifier + `(?:\.` + goBuildIdentifier + `)*)?)?)?$`,
)
var goSlashMajor = regexp.MustCompile(`/(v[0-9.]+)$`)
var goPkgInMajor = regexp.MustCompile(`\.(v0|v[1-9][0-9]*(?:-unstable)?)$`)
var goVersion = regexp.MustCompile(`^([1-9][0-9]*)\.(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*))?([a-z]+[0-9]+)?$`)
var goToolchain = regexp.MustCompile(`^default$|^go1($|\.)`)

func (s *scan) detect() error {
	names := make([]string, 0, len(s.files))
	for name := range s.files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		base := path.Base(name)
		if agentConfig(name) {
			s.profile.AgentConfigs = append(s.profile.AgentConfigs, name)
			continue
		}
		var err error
		switch {
		case base == "go.mod":
			err = s.goMod(name)
		case base == "package.json":
			err = s.packageJSON(name)
		case base == "tsconfig.json":
			err = s.tsconfig(name)
		case base == "pyproject.toml":
			err = s.pyProject(name)
		case base == "requirements.txt" || (strings.HasPrefix(base, "requirements-") && strings.HasSuffix(base, ".txt")):
			err = s.requirements(name)
		case base == "Makefile" || base == "makefile" || base == "GNUmakefile":
			err = s.makefile(name)
		case strings.HasPrefix(name, ".github/workflows/") && (strings.HasSuffix(base, ".yml") || strings.HasSuffix(base, ".yaml")):
			err = s.declaration(name, "ci", "github-actions")
		case base == ".gitlab-ci.yml":
			err = s.declaration(name, "ci", "gitlab-ci")
		case base == "Jenkinsfile":
			err = s.declaration(name, "ci", "jenkins")
		case base == "Dockerfile":
			err = s.declaration(name, "deployment", "docker")
		case base == "README" || base == "README.md" || base == "README.rst" || base == "README.txt":
			err = s.declaration(name, "documentation", "readme")
		case base == "docker-compose.yml" || base == "docker-compose.yaml" || base == "compose.yml" || base == "compose.yaml":
			err = s.declaration(name, "deployment", "docker-compose")
		}
		if err != nil {
			// Parser diagnostics can contain untrusted declaration values. Only
			// return our static path/message rather than the underlying payload.
			return fmt.Errorf("cannot parse supported declaration %q", name)
		}
	}
	return nil
}

func agentConfig(name string) bool {
	base := path.Base(name)
	if base == "AGENTS.md" || base == "AGENTS.override.md" || base == "CLAUDE.md" || base == "GEMINI.md" {
		return true
	}
	return strings.Contains("/"+name, "/.cursor/rules/") && strings.HasSuffix(name, ".mdc") ||
		strings.Contains("/"+name, "/.claude/rules/") && strings.HasSuffix(name, ".md") ||
		strings.Contains("/"+name, "/.agents/skills/") && base == "SKILL.md"
}

func (s *scan) declaration(name, kind, value string) error {
	data, err := s.read(name)
	if err != nil {
		return err
	}
	if !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
		return errors.New("empty or non-UTF8 declaration")
	}
	if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
		nullableEntriesOf := ""
		if value == "github-actions" {
			nullableEntriesOf = "on"
		}
		if err := strictio.CheckDeclarationMapping(data, nullableEntriesOf); err != nil {
			return errors.New("invalid YAML declaration")
		}
	}
	s.fact(kind, value, "", name, "")
	return nil
}

// Path-major rules follow the Go modfile parser for our unquoted token subset.
func validGoRequirement(fields []string) bool {
	if len(fields) != 2 || !moduleName.MatchString(fields[0]) || !goModuleVersion.MatchString(fields[1]) {
		return false
	}
	module, version := fields[0], fields[1]
	major, _, _ := strings.Cut(version, ".")
	if strings.HasPrefix(module, "gopkg.in/") {
		match := goPkgInMajor.FindStringSubmatch(module)
		if match == nil {
			return false
		}
		want := strings.TrimSuffix(match[1], "-unstable")
		// Go preserves legacy v0.0.0- pseudo-versions for .v1 modules.
		return major == want || want == "v1" && strings.HasPrefix(version, "v0.0.0-")
	}
	if match := goSlashMajor.FindStringSubmatch(module); match != nil {
		return major != "v0" && major != "v1" && major == match[1]
	}
	return major == "v0" || major == "v1" || strings.HasSuffix(version, "+incompatible")
}

func (s *scan) goMod(name string) error {
	data, err := s.read(name)
	if err != nil || !utf8.Valid(data) {
		return errors.New("invalid Go module")
	}
	lines := bufio.NewScanner(bytes.NewReader(data))
	hasModule, hasGoVersion, hasToolchain := false, false, false
	block := ""
	lineNo := 0
	for lines.Scan() {
		lineNo++
		line := strings.TrimSpace(strings.SplitN(lines.Text(), "//", 2)[0])
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if block == "require" && fields[0] != ")" {
			if !validGoRequirement(fields) {
				return errors.New("invalid module requirement")
			}
			s.dependency(fields[0], name, fmt.Sprintf("line:%d", lineNo), "go")
			continue
		}
		switch fields[0] {
		case "module":
			if block != "" || hasModule || len(fields) != 2 || !moduleName.MatchString(fields[1]) {
				return errors.New("invalid module directive")
			}
			hasModule = true
		case "go":
			if block != "" || hasGoVersion || len(fields) != 2 || !goVersion.MatchString(fields[1]) {
				return errors.New("invalid go directive")
			}
			hasGoVersion = true
			s.fact("runtime", "go", fields[1], name, fmt.Sprintf("line:%d", lineNo))
		case "toolchain":
			if block != "" || hasToolchain || len(fields) != 2 || !goToolchain.MatchString(fields[1]) {
				return errors.New("invalid toolchain directive")
			}
			hasToolchain = true
			s.profile.UnknownItems = append(s.profile.UnknownItems, name+": toolchain version is declared but not validated against installed runtime")
		case "require":
			if block != "" {
				return errors.New("nested require directive")
			}
			if len(fields) == 2 && fields[1] == "(" {
				block = "require"
			} else if validGoRequirement(fields[1:]) {
				s.dependency(fields[1], name, fmt.Sprintf("line:%d", lineNo), "go")
			} else {
				return errors.New("invalid require directive")
			}
		case ")":
			if block == "" || len(fields) != 1 {
				return errors.New("unmatched module block")
			}
			block = ""
		case "godebug", "replace", "exclude", "retract", "tool", "ignore":
			if len(fields) < 2 || block != "" {
				return errors.New("invalid module directive")
			}
			if fields[len(fields)-1] == "(" {
				if len(fields) != 2 {
					return errors.New("invalid module block")
				}
				block = fields[0]
			}
			// Go's evolving directive grammar is not a shell interface. These
			// declarations remain unexpanded and are explicit review items.
			s.profile.UnknownItems = append(s.profile.UnknownItems, name+": additional Go module directives are not evaluated")
		default:
			if block == "" || fields[len(fields)-1] == "(" {
				return errors.New("unsupported module syntax")
			}
		}
	}
	if lines.Err() != nil || !hasModule || block != "" {
		return errors.New("incomplete Go module")
	}
	cwd := path.Dir(name)
	s.module(cwd, name, "go")
	s.fact("language", "go", "", name, "module")
	s.fact("build_tool", "go", "", name, "module")
	s.command("build", []string{"go", "build", "./..."}, cwd, name, "module", "candidate")
	s.command("test", []string{"go", "test", "./..."}, cwd, name, "module", "candidate")
	return nil
}

func (s *scan) makefile(name string) error {
	data, err := s.read(name)
	if err != nil || !utf8.Valid(data) {
		return errors.New("invalid Makefile")
	}
	lines := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	hasTarget := false
	for lines.Scan() {
		lineNo++
		line := lines.Text()
		if strings.HasPrefix(line, "\t") || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		m := makeTarget.FindStringSubmatch(line)
		if len(m) == 0 {
			if strings.Contains(line, "$") && strings.Contains(line, ":") {
				s.profile.UnknownItems = append(s.profile.UnknownItems, name+": dynamic Make target requires review")
			}
			continue
		}
		for _, target := range strings.Fields(m[1]) {
			if strings.HasPrefix(target, ".") || !simpleName.MatchString(target) {
				continue
			}
			hasTarget = true
			s.command(target, []string{"make", target}, path.Dir(name), name, fmt.Sprintf("line:%d", lineNo), "candidate")
		}
	}
	if lines.Err() != nil {
		return errors.New("Makefile line budget exceeded")
	}
	if hasTarget {
		s.fact("build_tool", "make", "", name, "targets")
	}
	return nil
}

var pythonNameSeparators = regexp.MustCompile(`[-_.]+`)

func (s *scan) dependency(name, file, pointer, ecosystem string) {
	switch ecosystem {
	case "python":
		// Python distribution names fold case and runs of these separators.
		name = pythonNameSeparators.ReplaceAllString(strings.ToLower(name), "-")
	case "go":
		// goMod already validated the path-major suffix against the version.
		// Strip only that component, preserving case and any submodule path.
		name = goSlashMajor.ReplaceAllString(name, "")
	}

	var kind, detected string
	switch ecosystem + ":" + name {
	case "npm:react", "npm:react-dom":
		kind, detected = "framework", "react"
	case "python:fastapi", "python:django", "python:flask":
		kind, detected = "framework", name
	case "go:github.com/gin-gonic/gin":
		kind, detected = "framework", "gin"
	case "go:github.com/labstack/echo":
		kind, detected = "framework", "echo"
	case "npm:mysql", "npm:mysql2", "python:mysql", "python:mysqlclient", "python:pymysql",
		"python:mysql-connector-python", "go:github.com/go-sql-driver/mysql":
		kind, detected = "database", "mysql"
	case "npm:pg", "npm:postgres", "python:postgres", "python:psycopg", "python:psycopg2",
		"python:psycopg2-binary", "python:asyncpg", "go:github.com/lib/pq", "go:github.com/jackc/pgx":
		kind, detected = "database", "postgresql"
	case "npm:oracledb", "python:oracledb", "python:cx-oracle", "go:github.com/godror/godror":
		kind, detected = "database", "oracle"
	case "go:gorm.io/gorm":
		kind, detected = "orm", "gorm"
	case "python:sqlalchemy":
		kind, detected = "orm", "sqlalchemy"
	case "npm:prisma", "npm:@prisma/client", "python:prisma":
		kind, detected = "orm", "prisma"
	case "python:pytest", "npm:jest", "npm:vitest":
		kind, detected = "test_tool", name
	case "npm:playwright", "npm:@playwright/test", "python:playwright":
		kind, detected = "test_tool", "playwright"
	default:
		return
	}
	s.fact(kind, detected, ecosystem, file, pointer)
}
