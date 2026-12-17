package release

// 本文件把「版本要反映 API，而不是提交标题里的类型」这条不变量做成推导：
// classify 只看 Conventional Commits 的类型，`docs:`/`chore:`/`test:` 一类
// nonReleasingTypes 直接不触发发布。于是一个把导出符号删掉的 chore 提交
// ——完全合法地写着「chore: 清掉孤儿常量」——不会进任何发版计划，破坏性
// 变更随下一个真发版批次静默出去，CHANGELOG 里也没有 breaking 痕迹。
// 本文件按 tag..HEAD 的**导出面差分**兜底定级，不依赖作者标注。

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
)

// ApiDelta 是一个发布单元在「上次 tag..HEAD」区间内的导出面变化。
// 条目形如 `pkg/appkit.DiagInfo`（包目录 + 声明名；方法带类型前缀）。
type ApiDelta struct {
	Added   []string `json:"added,omitempty"`
	Removed []string `json:"removed,omitempty"`
}

// empty 报告差分是否无导出面变化。
func (d *ApiDelta) empty() bool {
	return d == nil || (len(d.Added) == 0 && len(d.Removed) == 0)
}

// nonPublicSegments 是导出面统计要跳过的目录段：internal 按 Go 的可见性规则
// 不属于对外 API；testdata 里的 Go 文件不参与构建。
var nonPublicSegments = []string{"internal", "testdata"}

// apiDelta 计算模块 m 的导出面差分。只看在本模块归属下、区间内被改动过的
// 非测试 .go 文件，逐个取 tag 与 HEAD 两份源码对比声明集合——注释与格式
// 改动不产生声明差异，因此不会误升版本。
func (r *Repo) apiDelta(m *Module) (*ApiDelta, error) {
	if m.Latest == "" {
		return nil, nil // 从未发布过：整个面都是新增，无「差分」可判
	}
	// --no-renames：重命名要展开成「旧路径删除 + 新路径新增」，否则改名会
	// 被 rename detection 合成一条，漏掉旧路径上的导出声明。
	out, err := r.git("diff", "--name-only", "--no-renames", m.Latest+"..HEAD", "--", m.Dir)
	if err != nil {
		return nil, err
	}
	tagNames := map[string]bool{}
	headNames := map[string]bool{}
	headAliases := map[string]aliasTarget{}
	for _, file := range strings.Split(out, "\n") {
		if !r.publicGoFile(m, file) {
			continue
		}
		dir := path.Dir(file)
		tagSrc, tagOK, err := r.fileAt(m.Latest, file)
		if err != nil {
			return nil, err
		}
		if tagOK {
			names, err := publicDecls(tagSrc, dir)
			if err != nil {
				return nil, err
			}
			for n := range names {
				tagNames[n] = true
			}
		}
		headSrc, headOK, err := r.fileAt("HEAD", file)
		if err != nil {
			return nil, err
		}
		if headOK {
			names, err := publicDecls(headSrc, dir)
			if err != nil {
				return nil, err
			}
			for n := range names {
				headNames[n] = true
			}
			aliases, err := r.publicTypeAliases(headSrc, dir)
			if err != nil {
				return nil, err
			}
			for alias, target := range aliases {
				headAliases[alias] = target
			}
		}
	}
	removed := missingNames(tagNames, headNames)
	removed, err = r.dropRetainedAliasMethods(removed, headAliases)
	if err != nil {
		return nil, err
	}
	delta := &ApiDelta{
		Added:   missingNames(headNames, tagNames),
		Removed: removed,
	}
	if delta.empty() {
		return nil, nil
	}
	return delta, nil
}

type aliasTarget struct {
	dir      string
	typeName string
}

// publicTypeAliases resolves exported aliases to their package and target type.
// This lets release planning retain methods that are still promoted through an
// alias, while still reporting a method removed from the target type.
func (r *Repo) publicTypeAliases(src, dir string) (map[string]aliasTarget, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path.Join(dir, "decl.go"), src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	imports := map[string]string{}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		name := path.Base(importPath)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[name] = importPath
	}
	out := map[string]aliasTarget{}
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || !typeSpec.Name.IsExported() || !typeSpec.Assign.IsValid() {
				continue
			}
			target := aliasTarget{dir: dir}
			switch value := ast.Unparen(typeSpec.Type).(type) {
			case *ast.Ident:
				target.typeName = value.Name
			case *ast.SelectorExpr:
				qualifier, ok := ast.Unparen(value.X).(*ast.Ident)
				if !ok {
					continue
				}
				importPath, ok := imports[qualifier.Name]
				if !ok {
					continue
				}
				target.dir, ok = r.packageDirForImport(importPath)
				if !ok {
					continue
				}
				target.typeName = value.Sel.Name
			default:
				continue
			}
			out[declKey(dir, typeSpec.Name.Name)] = target
		}
	}
	return out, nil
}

func (r *Repo) packageDirForImport(importPath string) (string, bool) {
	for _, module := range r.Modules {
		if importPath == module.Path {
			return module.Dir, true
		}
		prefix := module.Path + "/"
		if strings.HasPrefix(importPath, prefix) {
			rel := strings.TrimPrefix(importPath, prefix)
			if module.Dir != "." {
				rel = path.Join(module.Dir, rel)
			}
			return rel, true
		}
	}
	return "", false
}

func (r *Repo) dropRetainedAliasMethods(removed []string, aliases map[string]aliasTarget) ([]string, error) {
	if len(aliases) == 0 || len(removed) == 0 {
		return removed, nil
	}
	methodSets := map[aliasTarget]map[string]bool{}
	for _, target := range aliases {
		if _, ok := methodSets[target]; ok {
			continue
		}
		files, err := r.git("ls-tree", "-r", "--name-only", "HEAD", "--", target.dir)
		if err != nil {
			return nil, err
		}
		methods := map[string]bool{}
		for _, file := range strings.Split(files, "\n") {
			if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
				continue
			}
			src, ok, err := r.fileAt("HEAD", file)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			names, err := publicDecls(src, path.Dir(file))
			if err != nil {
				return nil, err
			}
			prefix := declKey(target.dir, target.typeName) + "."
			for name := range names {
				if strings.HasPrefix(name, prefix) {
					methods[strings.TrimPrefix(name, prefix)] = true
				}
			}
		}
		methodSets[target] = methods
	}
	out := make([]string, 0, len(removed))
	for _, name := range removed {
		retained := false
		for alias, target := range aliases {
			prefix := alias + "."
			if strings.HasPrefix(name, prefix) && methodSets[target][strings.TrimPrefix(name, prefix)] {
				retained = true
				break
			}
		}
		if !retained {
			out = append(out, name)
		}
	}
	return out, nil
}

// missingNames 返回在 a 里而不在 b 里的名字（升序，供计划文件稳定可比）。
func missingNames(a, b map[string]bool) []string {
	var out []string
	for n := range a {
		if !b[n] {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// publicGoFile 报告该路径是否计入对外导出面：属于模块 m（按最深 module
// 归属）、是 .go 且非 _test.go、路径里没有 internal/testdata 段。
func (r *Repo) publicGoFile(m *Module, file string) bool {
	file = strings.TrimSpace(file)
	if file == "" || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
		return false
	}
	if owner := r.owner(file); owner == nil || owner.Dir != m.Dir {
		return false
	}
	for _, seg := range strings.Split(path.Dir(file), "/") {
		if slices.Contains(nonPublicSegments, seg) {
			return false
		}
	}
	return true
}

// fileAt 读取某提交下的文件内容；第二个返回值区分「该版本里没有这个文件」
// 与真错误（后者必须冒出来，静默少算一个文件就等于静默漏一次发版）。
func (r *Repo) fileAt(rev, file string) (string, bool, error) {
	if _, err := r.git("cat-file", "-e", rev+":"+file); err != nil {
		if _, altErr := r.git("rev-parse", "--verify", rev); altErr != nil {
			return "", false, altErr // 版本本身不可解析：不是「文件不存在」
		}
		return "", false, nil
	}
	src, err := r.git("show", rev+":"+file)
	if err != nil {
		return "", false, err
	}
	return src, true, nil
}

// publicDecls 解析一段 Go 源码，返回导出声明的键集合。方法键带接收者类型名，
// 接收者类型本身不可导出时跳过（外部代码拿不到它，不构成对外承诺）。
func publicDecls(src, dir string) (map[string]bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path.Join(dir, "decl.go"), src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			if d.Recv == nil {
				out[declKey(dir, d.Name.Name)] = true
				continue
			}
			if recv := receiverName(d.Recv); recv != "" && ast.IsExported(recv) {
				out[declKey(dir, recv+"."+d.Name.Name)] = true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						out[declKey(dir, s.Name.Name)] = true
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.IsExported() {
							out[declKey(dir, name.Name)] = true
						}
					}
				}
			}
		}
	}
	return out, nil
}

// receiverName 取接收者的类型名（指针与泛型实例化都归到裸类型名）。
func receiverName(fields *ast.FieldList) string {
	if fields == nil || len(fields.List) == 0 {
		return ""
	}
	switch t := ast.Unparen(fields.List[0].Type).(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		if id, ok := ast.Unparen(t.X).(*ast.Ident); ok {
			return id.Name
		}
	case *ast.IndexExpr:
		if id, ok := ast.Unparen(t.X).(*ast.Ident); ok {
			return id.Name
		}
	case *ast.IndexListExpr:
		if id, ok := ast.Unparen(t.X).(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

// declKey 把声明名落到「包目录.名字」的读者口径上（根目录文件不带前缀）。
func declKey(dir, name string) string {
	if dir == "." || dir == "" {
		return name
	}
	return dir + "." + name
}

// apiBump 把导出面差分折算成版本等级，与 classify 的口径对齐：0.x 的
// breaking 由 minor 承载，1.x+ 才是 major。
func (m *Module) apiBump(delta *ApiDelta) string {
	if delta.empty() {
		return ""
	}
	if len(delta.Removed) > 0 {
		if major, _, _ := parseVersion(m.Latest); major >= 1 {
			return "major"
		}
		return "minor"
	}
	return "minor"
}
