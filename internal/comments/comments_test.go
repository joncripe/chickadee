package comments

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	root   = "../.."
	docMax = 80

	labelHelp = `use a label of up to five words with no period, or "See <path or https URL>". Put how it works in names, and why in an ADR`
	docHelp   = "a doc comment on an exported name is one line of up to 80 characters. Put the rest in names, tests or an ADR"
)

var (
	label     = regexp.MustCompile(`^[A-Z][\w'&/.-]*( [\w'&/.-]+){0,4}$`)
	marker    = regexp.MustCompile(`^(TODO|FIXME|HACK|XXX|NOTE)\b`)
	pointer   = regexp.MustCompile(`^See (\S+)$`)
	directive = regexp.MustCompile(`^//(go:[a-z]|nolint\b)`)
	yamlExtra = regexp.MustCompile(`^(v\d\S*|zizmor: ignore\[[\w,-]+\])$`)
	yamlStart = regexp.MustCompile(`(^|\s)#`)
	quoted    = regexp.MustCompile(`"[^"]*"|'[^']*'`)
)

func isShort(text string) bool {
	if match := pointer.FindStringSubmatch(text); match != nil {
		if strings.HasPrefix(match[1], "https://") {
			return true
		}
		_, err := os.Stat(filepath.Join(root, match[1]))
		return err == nil
	}
	return label.MatchString(text) && !strings.HasSuffix(text, ".") && !marker.MatchString(text)
}

func checkGo(name string, source []byte) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, source, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	docs := exportedDocs(file)
	var problems []string
	for _, group := range file.Comments {
		lines := slices.DeleteFunc(slices.Clone(group.List), func(c *ast.Comment) bool {
			return directive.MatchString(c.Text)
		})
		if len(lines) == 0 {
			continue
		}

		text, isLine := strings.CutPrefix(lines[0].Text, "// ")
		isOneLine := isLine && len(lines) == 1
		help := labelHelp
		ok := isOneLine && isShort(text)
		if docs[group] {
			help = docHelp
			ok = isOneLine && len(lines[0].Text) <= docMax
		}
		if !ok {
			problems = append(problems, fmt.Sprintf("%s:%d: %s\n\t%s", name, files.Position(lines[0].Pos()).Line, lines[0].Text, help))
		}
	}
	return problems, nil
}

func exportedDocs(file *ast.File) map[*ast.CommentGroup]bool {
	docs := map[*ast.CommentGroup]bool{file.Doc: true}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			docs[decl.Doc] = decl.Name.IsExported()
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					docs[spec.Doc] = spec.Name.IsExported()
					docs[decl.Doc] = docs[decl.Doc] || spec.Name.IsExported()
				case *ast.ValueSpec:
					exported := slices.ContainsFunc(spec.Names, (*ast.Ident).IsExported)
					docs[spec.Doc] = exported
					docs[decl.Doc] = docs[decl.Doc] || exported
				}
			}
		}
	}
	return docs
}

func checkYAML(name string, source []byte) []string {
	var problems []string
	previous := -1
	for i, line := range strings.Split(string(source), "\n") {
		line = strings.TrimRight(line, "\r")
		code := quoted.ReplaceAllStringFunc(line, func(s string) string { return strings.Repeat("_", len(s)) })
		start := yamlStart.FindStringIndex(code)
		if start == nil {
			continue
		}

		text := strings.TrimSpace(line[start[1]:])
		isStacked := false
		if strings.TrimSpace(code[:start[0]]) == "" {
			isStacked = previous == i-1 && previous >= 0
			previous = i
		}
		if isStacked || !isShort(text) && !yamlExtra.MatchString(text) {
			problems = append(problems, fmt.Sprintf("%s:%d: # %s\n\t%s", name, i+1, text, labelHelp))
		}
	}
	return problems
}

func TestCommentsAreShort(t *testing.T) {
	checked := map[string]int{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if strings.HasPrefix(name, ".") && name != ".." && name != ".github" || name == "_site" || name == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		extension := filepath.Ext(name)
		if !slices.Contains([]string{".go", ".yml", ".yaml"}, extension) {
			return nil
		}

		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		checked[extension]++

		var problems []string
		if extension == ".go" {
			problems, err = checkGo(relative, source)
		} else {
			problems = checkYAML(relative, source)
		}
		for _, problem := range problems {
			t.Error(problem)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked[".go"] == 0 || checked[".yml"] == 0 {
		t.Errorf("checked %v, want Go and YAML files", checked)
	}
}

func TestCheckGo(t *testing.T) {
	tests := map[string]struct {
		code string
		want int
	}{
		"exported doc":            {"// Feed drops a seed for the nearest bird to find.\nfunc Feed() {}", 0},
		"exported doc, two lines": {"// Feed drops a seed.\n// Birds eat it.\nfunc Feed() {}", 1},
		"exported doc, too long":  {"// Feed drops " + strings.Repeat("seed ", 20) + "\nfunc Feed() {}", 1},
		"exported type":           {"// Bird is a small animal that remembers seeds.\ntype Bird int", 0},
		"exported in a group":     {"// The birds that visit in every season of the year.\nconst (\n\tJay = 1\n)", 0},
		"unexported doc":          {"// feed drops a seed for the nearest bird to find.\nfunc feed() {}", 1},
		"struct field":            {"type bird struct {\n\t// Seeds is how many seeds it has hidden so far.\n\tSeeds int\n}", 1},
		"label":                   {"func f() {\n\t// Nearest bird first\n}", 0},
		"six words":               {"func f() {\n\t// The nearest bird always goes first\n}", 1},
		"sentence":                {"func f() {\n\t// Birds go first.\n}", 1},
		"to do":                   {"func f() {\n\t// TODO feed them\n}", 1},
		"stacked labels":          {"func f() {\n\t// Nearest bird\n\t// Then the rest\n}", 1},
		"trailing explanation":    {"var x = 1 // set to one because birds count from one", 1},
		"block":                   {"/* Nearest bird */\nvar x = 1", 1},
		"pointer to a URL":        {"// See https://example.com/birds\nvar x = 1", 0},
		"pointer to a file":       {"// See docs/adr/0001-shared-workflow.md\nvar x = 1", 0},
		"pointer to nothing":      {"// See docs/adr/no-such-file.md\nvar x = 1", 1},
		"directive":               {"//go:generate feed the birds now\nvar x = 1 //nolint:unused // Birds use it by name.", 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			problems, err := checkGo("bird.go", []byte("package bird\n\n"+test.code+"\n"))
			if err != nil {
				t.Fatal(err)
			}
			if len(problems) != test.want {
				t.Errorf("got %d problems, want %d: %q", len(problems), test.want, problems)
			}
		})
	}
}

func TestCheckYAML(t *testing.T) {
	tests := map[string]struct {
		source string
		want   int
	}{
		"none":           {"name: CI", 0},
		"label":          {"# Bird jobs\nname: CI", 0},
		"stacked labels": {"# Bird jobs\n# Seed jobs\nname: CI", 1},
		"explanation":    {"name: CI # this runs on every push to main", 1},
		"version":        {"uses: a/b@123 # v7.0.1", 0},
		"zizmor":         {"uses: ./a.yml # zizmor: ignore[self-repository]", 0},
		"in quotes":      {"run: echo \"# this is not a comment at all\"", 0},
		"not a comment":  {"url: https://example.com/#this-is-an-anchor", 0},
		"windows ending": {"# Bird jobs\r\nname: CI\r\n", 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if problems := checkYAML("bird.yml", []byte(test.source)); len(problems) != test.want {
				t.Errorf("got %d problems, want %d: %q", len(problems), test.want, problems)
			}
		})
	}
}
