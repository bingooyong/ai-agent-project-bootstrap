// Package renderer compiles resolved engineering rules into static instructions.
package renderer

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	"github.com/bingooyong/oh-my-blueprint/internal/adapters"
	"github.com/bingooyong/oh-my-blueprint/internal/model"
	"github.com/bingooyong/oh-my-blueprint/internal/rules"
	"github.com/bingooyong/oh-my-blueprint/internal/safeio"
)

const TemplateVersion = "1.1.1"
const AdapterVersion = adapters.CodexVersion

// TemplateFingerprint binds both the page layout and its rule formatting.
func TemplateFingerprint() string { return safeio.Digest([]byte(documentTemplate)) }

type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type module struct {
	path      string
	manifests []string
	languages []string
}

type commandView struct{ Name, Invocation, Cwd, Status, Sources string }
type ruleView struct {
	ID, Title, Severity, Scope, Content string
	InlineBody                          bool
}

type ruleSection struct {
	Title string
	Rules []ruleView
}

type view struct {
	Root                                      bool
	Module, Manifests, Languages, Fingerprint string
	Commands                                  []commandView
	Authorization                             []ruleView
	Sections                                  []ruleSection
	Children, Unknown, Warnings               []string
}

const documentTemplate = `{{define "rules"}}{{range .}}
{{if .InlineBody}}- {{end}}**{{.Title}}**{{if .Scope}}（{{.Scope}}）{{end}}{{if .InlineBody}}：{{else}}

{{end}}{{.Content}}{{end}}{{end -}}
<!-- ombp:begin id=project-core schema=1 -->
# 工程协作规则

规则指纹 {{.Fingerprint}}。{{if .Root}}版本与摘要见工程根目录的 .ombp/lock.yaml。{{else}}本文件补充根规则，当前模块为 {{.Module}}。{{end}}
{{if .Authorization}}
## 授权边界
{{template "rules" .Authorization}}{{end}}
## 开工前核对项目命令
{{if .Manifests}}
本目录清单 {{.Manifests}}。{{if .Languages}}声明语言 {{.Languages}}。{{end}}
{{end}}{{if .Commands}}
以下命令由静态扫描发现，执行状态为 **NOT_RUN**。按任务授权运行，记录实际结果。

{{range .Commands}}- {{.Name}} {{.Invocation}}（{{.Status}}）；目录 {{.Cwd}}，依据 {{.Sources}}。
{{end}}{{else}}
{{if .Manifests}}尚未发现本目录的构建或测试命令。{{else}}本目录缺少可识别的项目清单和构建、测试命令。{{end}}先查项目配置，未执行记为 NOT_RUN。
{{end}}{{if .Children}}
目录规则按工作位置加载：{{range $i, $child := .Children}}{{if $i}}、{{end}}{{$child}}{{end}}。
{{end}}{{if .Unknown}}
待核实：
{{range .Unknown}}- {{.}}
{{end}}{{end}}{{range .Sections}}
## {{.Title}}
{{template "rules" .Rules}}{{end}}
{{if .Warnings}}规则审查：
{{range .Warnings}}- {{.}}
{{end}}
{{end}}{{if .Root}}未标级别的通用规则均为 P1。{{end}}子目录规则不得放宽 P0/P1 约束。硬性限制由系统权限、CI 和分支保护执行。修改受管规则时，更新规则源并审阅计划；项目约定写在标记外。
<!-- ombp:end id=project-core -->
`

var document = template.Must(template.New("agents").Parse(documentTemplate))

// Presentation order belongs to the adapter. The resolver and lock retain their
// dependency order, and every selected rule keeps its original body.
func arrangeRules(input []ruleView) (authorization []ruleView, sections []ruleSection) {
	remaining := make(map[string]ruleView, len(input))
	for _, r := range input {
		remaining[r.ID] = r
	}
	take := func(ids ...string) []ruleView {
		var found []ruleView
		for _, id := range ids {
			if rule, ok := remaining[id]; ok {
				if rule.Severity != "P1" || id == "core.git-authorization" {
					rule.Title = rule.Severity + " · " + rule.Title
				}
				found = append(found, rule)
				delete(remaining, id)
			}
		}
		return found
	}
	authorization = take("security.production-authorization")
	for _, r := range input {
		if r.Severity == "P0" {
			authorization = append(authorization, take(r.ID)...)
		}
	}
	authorization = append(authorization, take("core.git-authorization")...)
	implementation := take("core.requirements-scope", "core.pre-change-investigation", "core.architecture", "core.code-quality")
	byTask := take("core.api-compatibility", "core.database-safety", "core.frontend-behavior", "core.dependency-governance", "core.environment-release")
	verification := take("core.test-evidence", "core.adversarial-review", "core.documentation-consistency", "core.delivery-report")
	var technical []ruleView
	for _, r := range input {
		if _, ok := remaining[r.ID]; ok {
			r.Title = r.Severity + " · " + r.Title
			technical = append(technical, r)
		}
	}
	for _, section := range []ruleSection{
		{"调查与实施", implementation},
		{"按变更内容检查", byTask},
		{"技术栈与项目规则", technical},
		{"验证与交付", verification},
	} {
		if len(section.Rules) > 0 {
			sections = append(sections, section)
		}
	}
	return authorization, sections
}

// Render emits root and explicit module instructions with deterministic bytes.
// It performs no file access, command execution, source loading or template
// evaluation of rule bodies. The caller owns existing-file/override checks.
func Render(profile model.Profile, resolved rules.Resolution) ([]File, error) {
	if profile.SchemaVersion != "1.0" || profile.Coverage.Status != "complete" {
		return nil, errors.New("render requires a complete supported project profile")
	}
	if !hexDigest(resolved.Fingerprint) {
		return nil, errors.New("render requires a resolved rule fingerprint")
	}
	modules, err := aggregate(profile.Modules)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(modules))
	for name := range modules {
		paths = append(paths, name)
	}
	sort.Strings(paths)
	selected := map[string]map[string]bool{}
	for _, c := range profile.Commands {
		if _, err := renderCommand(c); err != nil {
			return nil, err
		}
	}
	var files []File
	for _, name := range paths {
		m := modules[name]
		v := view{Root: name == ".", Module: inline(name), Fingerprint: inline(resolved.Fingerprint)}
		if len(m.manifests) > 0 {
			v.Manifests = inlineList(m.manifests)
		}
		if len(m.languages) > 0 {
			v.Languages = inlineList(m.languages)
		}
		for _, c := range profile.Commands {
			if owner(path.Join(c.Cwd, "_command"), modules) != name {
				continue
			}
			cv, err := renderCommand(c)
			if err != nil {
				return nil, err
			}
			v.Commands = append(v.Commands, cv)
		}
		sort.Slice(v.Commands, func(i, j int) bool {
			a, b := v.Commands[i], v.Commands[j]
			return a.Name+"\x00"+a.Invocation+"\x00"+a.Sources < b.Name+"\x00"+b.Invocation+"\x00"+b.Sources
		})
		selected[name] = map[string]bool{}
		var visible []ruleView
		for _, r := range resolved.Rules {
			if !moduleScope(r.Scope.Modules, name) || !conditionsMatch(profile, modules, name, r.When) {
				continue
			}
			if inherited(selected, name, r.ID) {
				continue
			}
			var applicable []string
			for _, target := range paths {
				if moduleScope(r.Scope.Modules, target) && conditionsMatch(profile, modules, target, r.When) {
					applicable = append(applicable, target)
				}
			}
			rv, err := renderRule(r, applicable)
			if err != nil {
				return nil, err
			}
			visible = append(visible, rv)
			selected[name][r.ID] = true
		}
		for _, r := range resolved.Rules {
			if !selected[name][r.ID] {
				continue
			}
			for _, dependency := range r.Dependencies {
				if !selected[name][dependency.ID] && !inherited(selected, name, dependency.ID) {
					return nil, fmt.Errorf("rule dependency is not available in module scope: %s", r.ID)
				}
			}
		}
		if name == "." {
			for _, child := range paths {
				if child != "." {
					v.Children = append(v.Children, inline(path.Join(child, "AGENTS.md")))
				}
			}
			for _, unknown := range profile.UnknownItems {
				if unknown == "project technical stack is unknown: no supported manifest evidence" && v.Manifests == "" && len(v.Commands) == 0 {
					continue // The empty-project fallback already explains this.
				}
				v.Unknown = append(v.Unknown, escape(unknown))
			}
			for _, warning := range resolved.Warnings {
				if warning == "Natural-language rule conflicts require human review; deterministic checks cover metadata and typed constraints only." {
					warning = "结构化检查覆盖元数据与类型化约束；规则正文之间的冲突需人工核对。"
				}
				v.Warnings = append(v.Warnings, escape(warning))
			}
			sort.Strings(v.Unknown)
			sort.Strings(v.Warnings)
		}
		v.Authorization, v.Sections = arrangeRules(visible)
		var out bytes.Buffer
		if err := document.Execute(&out, v); err != nil {
			return nil, errors.New("cannot render static instruction template")
		}
		files = append(files, File{Path: path.Join(name, "AGENTS.md"), Content: out.String()})
	}
	for _, rule := range resolved.Rules {
		delivered := false
		for _, ids := range selected {
			delivered = delivered || ids[rule.ID]
		}
		if !delivered {
			return nil, fmt.Errorf("selected rule cannot be represented in a detected module scope: %s", rule.ID)
		}
	}
	if err := budget(files); err != nil {
		return nil, err
	}
	return files, nil
}

func aggregate(input []model.Module) (map[string]*module, error) {
	result := map[string]*module{".": {path: "."}}
	caseNames := map[string]string{".": "."}
	for _, m := range input {
		if safeio.ValidatePath(m.Path) != nil || safeio.ValidatePath(m.Manifest) != nil || safeio.Sensitive(m.Path) || path.Dir(m.Manifest) != m.Path || strings.ContainsAny(m.Path, "`<>[]") || strings.Contains("/"+m.Path+"/", "/.ombp/") {
			return nil, errors.New("module has an unsafe path or mismatched manifest")
		}
		key := strings.ToLower(m.Path)
		if previous, exists := caseNames[key]; exists && previous != m.Path {
			return nil, errors.New("case-colliding module paths are unsupported")
		}
		caseNames[key] = m.Path
		if result[m.Path] == nil {
			if len(result) >= 256 {
				return nil, errors.New("rendered module count budget exceeded")
			}
			result[m.Path] = &module{path: m.Path}
		}
		x := result[m.Path]
		x.manifests = append(x.manifests, m.Manifest)
		x.languages = append(x.languages, m.Languages...)
	}
	for _, m := range result {
		m.manifests = sortedUnique(m.manifests)
		m.languages = sortedUnique(m.languages)
	}
	return result, nil
}

func renderCommand(c model.Command) (commandView, error) {
	if safeio.ValidatePath(c.Cwd) != nil || c.ExecutionStatus != "NOT_RUN" || len(c.Argv) == 0 || len(c.Argv) > 32 || (c.Status != "declared" && c.Status != "candidate" && c.Status != "unknown") {
		return commandView{}, errors.New("command declaration has unsafe path, state or arguments")
	}
	if len(c.Evidence) == 0 {
		return commandView{}, errors.New("command declaration requires evidence")
	}
	for _, evidence := range c.Evidence {
		if safeio.ValidatePath(evidence.Path) != nil || !hexDigest(evidence.SHA256) {
			return commandView{}, errors.New("command declaration has invalid evidence")
		}
	}
	if c.Status == "unknown" {
		return commandView{Name: escape(c.Name), Invocation: "unavailable; review declaration", Cwd: inline(c.Cwd), Status: inline(c.Status), Sources: sources(c.Evidence)}, nil
	}
	var args []string
	for _, arg := range c.Argv {
		if arg == "" || len(arg) > 256 || strings.IndexFunc(arg, unicode.IsControl) >= 0 || strings.ContainsAny(arg, "`$;&|<>\\()") || strings.HasPrefix(arg, "/") || (len(arg) > 1 && arg[1] == ':') {
			return commandView{}, errors.New("command invocation contains unsupported unsafe tokens")
		}
		if strings.ContainsAny(arg, " \t\"'") {
			arg = strconv.Quote(arg)
		}
		args = append(args, arg)
	}
	return commandView{Name: escape(c.Name), Invocation: inline(strings.Join(args, " ")), Cwd: inline(c.Cwd), Status: inline(c.Status), Sources: sources(c.Evidence)}, nil
}

func renderRule(r rules.Rule, applicable []string) (ruleView, error) {
	if r.ID == "" || !hexDigest(r.SHA256) || strings.Contains(r.Content, "<!-- ombp:") || !utf8.ValidString(r.Content) || strings.ContainsRune(r.Content, '\x00') {
		return ruleView{}, errors.New("resolved rule has invalid identity, digest or body")
	}
	if r.Source.Path != "" && safeio.ValidatePath(r.Source.Path) != nil {
		return ruleView{}, errors.New("rule source path is not relative")
	}
	var scope []string
	if !contains(r.Scope.Modules, "*") {
		scope = append(scope, "模块匹配 "+inlineList(r.Scope.Modules))
	}
	if !contains(r.Scope.Paths, "**/*") && !contains(r.Scope.Paths, "**") {
		scope = append(scope, "仓库相对路径 "+inlineList(r.Scope.Paths))
	}
	for _, selector := range []struct {
		name   string
		values []string
	}{{"语言", r.When.Languages}, {"框架", r.When.Frameworks}, {"数据库", r.When.Databases}, {"工程类型", r.When.ProjectTypes}} {
		if len(selector.values) > 0 && !contains(selector.values, "*") {
			scope = append(scope, selector.name+" "+inlineList(selector.values))
		}
	}
	if len(scope) > 0 {
		scope = append(scope, "仅适用模块 "+inlineList(applicable))
	}
	title := escape(r.Title)
	switch r.ID {
	case "core.api-compatibility":
		title = "变更接口或数据格式时"
	case "core.database-safety":
		title = "修改数据库时"
	case "core.frontend-behavior":
		title = "修改界面交互时"
	case "core.dependency-governance":
		title = "引入或升级依赖时"
	case "core.environment-release":
		title = "切换环境或发布时"
	}
	return ruleView{ID: r.ID, Title: title, Severity: r.Severity, Scope: strings.Join(scope, "，"), Content: r.Content,
		InlineBody: strings.HasPrefix(r.Source.Path, "builtin/") && !strings.Contains(strings.TrimSuffix(r.Content, "\n"), "\n")}, nil
}

func conditionsMatch(profile model.Profile, modules map[string]*module, name string, conditions rules.Conditions) bool {
	for _, selector := range []struct {
		kind   string
		values []string
	}{{"language", conditions.Languages}, {"framework", conditions.Frameworks}, {"database", conditions.Databases}, {"project_type", conditions.ProjectTypes}} {
		if len(selector.values) == 0 || contains(selector.values, "*") {
			continue
		}
		found := false
		for _, fact := range profile.Facts {
			if fact.Kind != selector.kind || fact.Conflict || fact.Confidence <= 0 || (fact.Status != "declared" && fact.Status != "detected" && fact.Status != "confirmed") || (!contains(selector.values, fact.Name) && !contains(selector.values, fact.Value)) {
				continue
			}
			for _, evidence := range fact.Evidence {
				if owner(evidence.Path, modules) == name {
					found = true
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func owner(filename string, modules map[string]*module) string {
	result := "."
	for name := range modules {
		if name != "." && (strings.HasPrefix(filename, name+"/")) && len(name) > len(result) {
			result = name
		}
	}
	return result
}

func inherited(selected map[string]map[string]bool, name, id string) bool {
	if name == "." {
		return false
	}
	for parent := path.Dir(name); ; parent = path.Dir(parent) {
		if selected[parent][id] {
			return true
		}
		if parent == "." {
			return false
		}
	}
}

func moduleScope(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if pattern == "*" || glob(pattern, name) {
			return true
		}
	}
	return false
}

func glob(pattern, name string) bool {
	p, n := strings.Split(pattern, "/"), strings.Split(name, "/")
	type state struct{ a, b int }
	cache := map[state]bool{}
	known := map[state]bool{}
	var match func(int, int) bool
	match = func(i, j int) bool {
		key := state{i, j}
		if known[key] {
			return cache[key]
		}
		known[key] = true
		value := false
		defer func() { cache[key] = value }()
		if i == len(p) {
			value = j == len(n)
		} else if p[i] == "**" {
			value = match(i+1, j) || j < len(n) && match(i, j+1)
		} else if j < len(n) {
			ok, _ := path.Match(p[i], n[j])
			value = ok && match(i+1, j+1)
		}
		return value
	}
	return match(0, 0)
}

func budget(files []File) error {
	for _, current := range files {
		total := 0
		for _, parent := range files {
			if parent.Path == "AGENTS.md" || current.Path == parent.Path || strings.HasPrefix(path.Dir(current.Path)+"/", path.Dir(parent.Path)+"/") {
				total += len(parent.Content)
			}
		}
		if total > adapters.CodexInstructionBudget {
			return errors.New("Codex cumulative instruction byte budget exceeded; no rules were truncated")
		}
	}
	return nil
}

func sources(evidence []model.Evidence) string {
	var values []string
	for _, e := range evidence {
		if safeio.ValidatePath(e.Path) == nil {
			value := e.Path
			if e.Pointer != "" {
				value += "#" + e.Pointer
			}
			values = append(values, inline(value))
		}
	}
	if len(values) == 0 {
		return "unavailable; review source"
	}
	return strings.Join(sortedUnique(values), ", ")
}

func escape(value string) string {
	var out strings.Builder
	for _, r := range value {
		if unicode.IsControl(r) {
			out.WriteString(" ")
		} else if strings.ContainsRune("\\`*_{}[]<>()!#|", r) {
			fmt.Fprintf(&out, "&#%d;", r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func inline(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	longest, current := 0, 0
	for _, r := range value {
		if r == '`' {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	delimiter := strings.Repeat("`", longest+1)
	return delimiter + " " + value + " " + delimiter
}
func inlineList(values []string) string {
	values = sortedUnique(values)
	if len(values) == 0 {
		return "unknown"
	}
	for i := range values {
		values[i] = inline(values[i])
	}
	return strings.Join(values, ", ")
}
func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func sortedUnique(values []string) []string {
	values = append([]string{}, values...)
	sort.Strings(values)
	var out []string
	for _, value := range values {
		if len(out) == 0 || out[len(out)-1] != value {
			out = append(out, value)
		}
	}
	return out
}
func hexDigest(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, c := range value {
		if c < '0' || c > '9' {
			if c < 'a' || c > 'f' {
				return false
			}
		}
	}
	return true
}
