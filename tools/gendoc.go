// Command gendoc generates the Markdown API reference from Go declarations.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/doc/comment"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type module struct{ name, description string }

// This list is also the table of contents. New public packages can be added here.
var modules = []module{
	{"stock", "股票数据"},
	{"stock_feature", "股票特色数据"},
	{"stock_fundamental", "股票基本面"},
	{"stock_a", "A股数据"},
	{"fund", "基金数据"},
	{"qdii", "QDII基金"},
	{"futures", "期货数据"},
	{"futures_derivative", "期货衍生"},
	{"qhkc", "期货会员持仓"},
	{"qhkc_web", "期货会员持仓(网页版)"},
	{"bond", "债券数据"},
	{"reits", "REITs数据"},
	{"index", "指数数据"},
	{"option", "期权数据"},
	{"economic", "宏观经济"},
	{"pro", "专业数据"},
	{"interest_rate", "利率数据"},
	{"forex", "外汇数据"},
	{"fx", "外汇行情"},
	{"currency", "货币汇率"},
	{"crypto", "加密货币"},
	{"spot", "现货数据"},
	{"energy", "能源数据"},
	{"bank", "银行数据"},
	{"hf", "对冲基金"},
	{"air", "空气质量"},
	{"article", "文章资讯"},
	{"cal", "日历数据"},
	{"event", "事件数据"},
	{"fortune", "财富榜单"},
	{"movie", "电影票房"},
	{"news", "新闻资讯"},
	{"nlp", "NLP工具"},
	{"rate", "利率数据"},
	{"tool", "工具函数"},
	{"other", "其他数据"},
}

var examples = map[string]string{
	"stock": "examples/docstock/example_test.go",
	"pro":   "examples/docpro/example_test.go",
}

type entry struct {
	name, signature, file, description string
}

const generated = "<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->\n\n"

func main() {
	all := flag.Bool("all", false, "generate all API pages and the index")
	check := flag.Bool("check", false, "verify the generated pages without writing")
	flag.Parse()
	if *all && flag.NArg() != 0 || !*all && flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "用法: go run ./tools [-check] (-all | <包目录>)")
		os.Exit(2)
	}
	if err := generate(".", *all, flag.Arg(0), *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(root string, all bool, single string, check bool) error {
	selected := modules
	if !all {
		name := filepath.Base(filepath.Clean(single))
		if filepath.Clean(single) != name || name == "." || name == ".." {
			return fmt.Errorf("包目录必须位于模块根目录: %q", single)
		}
		selected = []module{{name: name}}
	}
	pages := make(map[string][]byte, len(selected)+1)
	var index bytes.Buffer
	if all {
		fmt.Fprint(&index, generated+"# AKShare-Go API 参考\n\n")
		fmt.Fprint(&index, "按包查找实际 Go 声明。签名和说明来自源码；列在这里不代表数据源当前可用。\n\n")
		fmt.Fprint(&index, "[快速开始](../README.md#快速开始) · [维护说明](maintenance.md)\n\n")
		fmt.Fprintln(&index, "| Go 包 | 说明 |\n| --- | --- |")
	}
	for _, m := range selected {
		entries, err := scan(root, m.name)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return fmt.Errorf("%s: 没有导出的函数或方法", m.name)
		}
		example, err := exampleSource(root, m.name)
		if err != nil {
			return err
		}
		pages[m.name+".md"] = render(m.name, entries, example)
		if all {
			fmt.Fprintf(&index, "| [%s](%s.md) | %s |\n", m.name, m.name, m.description)
		}
	}
	if all {
		pages["README.md"] = index.Bytes()
	}
	names := make([]string, 0, len(pages))
	for name := range pages {
		names = append(names, name)
	}
	slices.Sort(names)
	var stale []error
	for _, name := range names {
		path := filepath.Join(root, "docs", name)
		want := pages[name]
		if check {
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, want) {
				stale = append(stale, fmt.Errorf("文档需要重新生成: %s", path))
			}
		} else if err := os.WriteFile(path, want, 0644); err != nil {
			return err
		}
	}
	return errors.Join(stale...)
}

func scan(root, pkg string) ([]entry, error) {
	dir := filepath.Join(root, pkg)
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []entry
	fset := token.NewFileSet()
	for _, file := range files {
		name := file.Name()
		if file.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") ||
			strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(dir, name)
		src, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if src.Name.Name != pkg {
			return nil, fmt.Errorf("%s: 源码包为 %s，不是 %s", path, src.Name, pkg)
		}
		for _, decl := range src.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			label := fn.Name.Name
			if fn.Recv != nil {
				recv := fn.Recv.List[0].Type
				id := receiverName(recv)
				if !ast.IsExported(id) {
					continue
				}
				if _, ok := recv.(*ast.StarExpr); ok {
					label = "(*" + id + ")." + label
				} else {
					label = id + "." + label
				}
			}
			stub := *fn
			stub.Body, stub.Doc = nil, nil
			var sig bytes.Buffer
			if err := format.Node(&sig, fset, &stub); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			out = append(out, entry{
				name: label, signature: strings.TrimSpace(sig.String()), file: name, description: description(fn.Doc),
			})
		}
	}
	slices.SortFunc(out, func(a, b entry) int {
		if v := strings.Compare(a.name, b.name); v != 0 {
			return v
		}
		return strings.Compare(a.file, b.file)
	})
	return out, nil
}

func receiverName(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return receiverName(x.X)
	case *ast.IndexExpr:
		return receiverName(x.X)
	case *ast.IndexListExpr:
		return receiverName(x.X)
	}
	return ""
}

func description(group *ast.CommentGroup) string {
	if group == nil {
		return ""
	}
	var parser comment.Parser
	doc := parser.Parse(group.Text())
	blocks := doc.Content[:0]
	for _, b := range doc.Content {
		// Unverified inline examples live in historical comments. Keep their prose,
		// but publish runnable examples only from the compile-checked files below.
		if _, code := b.(*comment.Code); code {
			continue
		}
		switch p := b.(type) {
		case *comment.Heading:
			if exampleLabel(p.Text) {
				continue
			}
		case *comment.Paragraph:
			if exampleLabel(p.Text) {
				continue
			}
		}
		blocks = append(blocks, b)
	}
	doc.Content = blocks
	var printer comment.Printer
	return strings.TrimSpace(string(printer.Markdown(doc)))
}

func exampleLabel(text []comment.Text) bool {
	if len(text) != 1 {
		return false
	}
	plain, ok := text[0].(comment.Plain)
	if !ok {
		return false
	}
	switch strings.TrimRight(strings.TrimSpace(string(plain)), ":：") {
	case "示例", "使用示例", "代码示例", "Example":
		return true
	}
	return false
}

func exampleSource(root, pkg string) (string, error) {
	path, ok := examples[pkg]
	if !ok {
		return "", nil
	}
	body, err := fs.ReadFile(os.DirFS(root), path)
	if err != nil {
		return "", err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, body, parser.ParseComments)
	if err != nil {
		return "", err
	}
	// These files contain exactly one Go Example and its imports.
	if len(f.Decls) != 2 {
		return "", fmt.Errorf("%s: expected imports and a single Example", path)
	}
	fn, ok := f.Decls[1].(*ast.FuncDecl)
	if !ok || fn.Name.Name != "Example" || fn.Recv != nil {
		return "", fmt.Errorf("%s: expected func Example()", path)
	}
	f.Name.Name, fn.Name.Name = "main", "main"
	var out bytes.Buffer
	if err := format.Node(&out, fset, f); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func render(pkg string, entries []entry, example string) []byte {
	var out bytes.Buffer
	fmt.Fprintf(&out, "%s# %s\n\n[API 索引](README.md) · [Go 源码](../%s) · [维护说明](maintenance.md)\n\n", generated, pkg, pkg)
	if example != "" {
		fmt.Fprintf(&out, "## 用法示例\n\n```go\n%s\n```\n\n", example)
	}
	fmt.Fprint(&out, "## 目录\n\n")
	for _, e := range entries {
		fmt.Fprintf(&out, "- [`%s`](#%s)\n", e.name, anchor(e.name))
	}
	for _, e := range entries {
		fmt.Fprintf(&out, "\n<a id=\"%s\"></a>\n\n## %s\n\n```go\n%s\n```\n\n", anchor(e.name), e.name, e.signature)
		if e.description != "" {
			fmt.Fprintf(&out, "%s\n\n", e.description)
		}
		fmt.Fprintf(&out, "[源码](../%s/%s)\n", pkg, e.file)
	}
	return out.Bytes()
}

func anchor(name string) string {
	return strings.ToLower(strings.NewReplacer("(*", "", ")", "", ".", "-").Replace(name))
}
