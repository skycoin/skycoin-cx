// Command hostseparation finds the places where the core, the compiler, the
// runtime and the libraries use the host, and checks that each one has a HOST
// code of host-codes.txt. It reads the source of every build at once, without
// types. make check-hostseparation runs it, see docs/HostSeparation.md.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const modulePath = "github.com/skycoin/skycoin-cx/"

var (
	codePattern    = regexp.MustCompile(`VIOLATION (HOST-[0-9]{3}): ([A-Z]?)`)
	folderPattern  = regexp.MustCompile(`^(t0-cx-library-driver/)?t[0-9]+-cx-(core|host|compiler|runtime|library)-[a-z0-9]+/[^/]+$`)
	includePattern = regexp.MustCompile(`^\s*#\s*include\s*<([^>]+)>`)
)

func main() {
	list := flag.Bool("l", false, "list every site with its code")
	codesPath := flag.String("codes", "host-codes.txt", "the HOST code table")
	documentUpdate := flag.Bool("document", false, "write the tables of docs/HostDefects.md")
	documentCheck := flag.Bool("check-document", false, "fail when the tables of docs/HostDefects.md are out of date")
	flag.Parse()
	codes, err := codesRead(*codesPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *documentUpdate || *documentCheck {
		if err := documentWrite(codes, *documentCheck); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	sites, comments, err := sourceScan(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	generatedSitesCode(sites, comments, codes)
	if *list {
		for _, site := range sites {
			fmt.Printf("%s\t%s:%d\t%s\t%s\n", site.siteCode, site.siteFile, site.siteLine, site.siteFunction, site.siteUse)
		}
		return
	}
	if !report(os.Stdout, sites, comments, codes) {
		os.Exit(1)
	}
}

// codesRead reads the code table. host-codes.txt explains its columns.
func codesRead(path string) (map[string]hostCode, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	codes := map[string]hostCode{}
	scanner := bufio.NewScanner(file)
	for lineCount := 1; scanner.Scan(); lineCount++ {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) < 9 || len(fields[1]) != 1 || !strings.Contains("FNTRPSGCEMDH", fields[1]) || !slices.Contains([]string{"open", "host", "accepted", "removed"}, fields[2]) {
			return nil, fmt.Errorf("%s:%d: want HOST-nnn CLASS open|host|accepted|removed SITES EFFECT SIZE COMMAND FILE FUNCTION", path, lineCount)
		}
		siteCount, err := strconv.Atoi(fields[3])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: sites: %w", path, lineCount, err)
		}
		if _, found := codes[fields[0]]; found {
			return nil, fmt.Errorf("%s:%d: %s listed twice", path, lineCount, fields[0])
		}
		codes[fields[0]] = hostCode{codeClass: fields[1], codeRemoved: fields[2] == "removed", codeSiteCount: siteCount, codeFile: fields[7],
			codeStatus: fields[2], codeEffects: fields[4], codeFunction: fields[8], codeNote: strings.Join(fields[9:], " ")}
	}
	return codes, scanner.Err()
}

// sourceScan returns the sites below root, and the file of each code that a
// comment names.
func sourceScan(root string) ([]hostSite, map[string]string, error) {
	var sites []hostSite
	comments := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if entry.Name() == "vendor" || entry.Name() == "testdata" || strings.HasPrefix(entry.Name(), ".") && relative != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !folderPattern.MatchString(relative) || strings.HasSuffix(relative, "_test.go") {
			return nil
		}
		var found []hostSite
		switch {
		case strings.HasSuffix(relative, ".go"):
			found, err = goFileScan(path, relative, comments)
		case strings.HasSuffix(relative, ".c.txt"):
			found, err = cFileScan(path, relative, comments)
		}
		if strings.Contains(relative, "-cx-host-") {
			// The host itself needs no code. One it has marks a defect that is left there.
			found = slices.DeleteFunc(found, func(site hostSite) bool { return site.siteCode == "" })
		}
		sites = append(sites, found...)
		return err
	})
	return sites, comments, err
}

// generatedSitesCode gives the sites of generated files, which hold no
// VIOLATION comment, the code that the table lists for their file.
func generatedSitesCode(sites []hostSite, comments map[string]string, codes map[string]hostCode) {
	for codeName, code := range codes {
		if code.codeRemoved || !strings.HasSuffix(code.codeFile, "_gen.go") {
			continue
		}
		for index := range sites {
			if site := &sites[index]; site.siteFile == code.codeFile && site.siteCode == "" {
				site.siteCode, site.siteCodeClass = codeName, code.codeClass
				comments[codeName] = code.codeFile
			}
		}
	}
}

// goFileScan returns the sites of one Go file.
func goFileScan(path string, relative string, comments map[string]string) ([]hostSite, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	commentOfLine := map[int]string{}
	fileCode, fileClass := "", ""
	for _, group := range file.Comments {
		text := group.Text()
		commentOfLine[files.Position(group.End()).Line] = text
		for _, match := range codePattern.FindAllStringSubmatch(text, -1) {
			comments[match[1]] = relative
		}
		if group.End() < file.Package && fileCode == "" {
			fileCode, fileClass = codeFind(text)
		}
	}
	hostNames := hostImports(file, relative)
	var sites []hostSite
	for _, declaration := range file.Decls {
		if general, ok := declaration.(*ast.GenDecl); ok && general.Tok == token.IMPORT {
			continue
		}
		functionName := declarationName(declaration)
		var stack []ast.Node
		ast.Inspect(declaration, func(node ast.Node) bool {
			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, node)
			use := hostUse(node, hostNames)
			if use == "" {
				return true
			}
			site := hostSite{siteFile: relative, siteLine: files.Position(node.Pos()).Line, siteFunction: functionName, siteUse: use, siteCode: fileCode, siteCodeClass: fileClass}
			for index := len(stack) - 1; index >= 0; index-- {
				switch stack[index].(type) {
				case ast.Stmt, ast.Decl, ast.Spec, *ast.Field:
				default:
					continue
				}
				if code, class := codeFind(commentOfLine[files.Position(stack[index].Pos()).Line-1]); code != "" {
					site.siteCode, site.siteCodeClass = code, class
					break
				}
			}
			sites = append(sites, site)
			return true
		})
	}
	return sites, nil
}

// cFileScan returns the host headers a C file includes. One code above the
// first include covers them all.
func cFileScan(path string, relative string, comments map[string]string) ([]hostSite, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fileCode, fileClass := "", ""
	var sites []hostSite
	for index, line := range strings.Split(string(source), "\n") {
		if code, class := codeFind(line); code != "" {
			comments[code] = relative
			if fileCode == "" && len(sites) == 0 {
				fileCode, fileClass = code, class
			}
		}
		if match := includePattern.FindStringSubmatch(line); match != nil && !hostHeadersPure[match[1]] {
			sites = append(sites, hostSite{siteFile: relative, siteLine: index + 1, siteFunction: "include", siteUse: match[1], siteCode: fileCode, siteCodeClass: fileClass})
		}
	}
	return sites, nil
}

// codeFind returns the first HOST code in text and its class.
func codeFind(text string) (code string, class string) {
	if match := codePattern.FindStringSubmatch(text); match != nil {
		return match[1], match[2]
	}
	return "", ""
}

// hostImports returns the host packages file imports by the name it uses.
func hostImports(file *ast.File, relative string) map[string]string {
	hostNames := map[string]string{}
	folder := relative[:strings.LastIndex(relative, "/")]
	for _, imported := range file.Imports {
		importPath, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			continue
		}
		if ownPath, own := strings.CutPrefix(importPath, modulePath); own {
			// A library is the host side, and a host package may use another.
			if !hostPackagesOwn[ownPath] || hostPackagesOwn[folder] || strings.Contains(folder, "-cx-library-") {
				continue
			}
			importPath = ownPath
		} else if _, found := hostPackageNames[importPath]; !found {
			continue
		}
		hostNames[importName(imported, importPath)] = importPath
	}
	return hostNames
}

// importName is the name a file uses for an import: the one it gives, or the
// last element of the path without its version, and without its tier.
func importName(imported *ast.ImportSpec, importPath string) string {
	if imported.Name != nil {
		return imported.Name.Name
	}
	elements := strings.Split(importPath, "/")
	last := elements[len(elements)-1]
	if len(elements) > 1 && len(last) > 1 && last[0] == 'v' && last[1] >= '0' && last[1] <= '9' {
		last = elements[len(elements)-2]
	}
	return last[strings.LastIndex(last, "-")+1:]
}

// hostUse returns what node uses of the host, or "".
func hostUse(node ast.Node, hostNames map[string]string) string {
	switch typed := node.(type) {
	case *ast.SelectorExpr:
		// The parser resolves a local variable, so an import has no object.
		packageIdentifier, ok := typed.X.(*ast.Ident)
		if !ok || packageIdentifier.Obj != nil {
			return ""
		}
		importPath, found := hostNames[packageIdentifier.Name]
		if !found {
			return ""
		}
		use := importPath + "." + typed.Sel.Name
		if allowed := hostPackageNames[importPath]; hostPackageNamesPure[use] || allowed != nil && !slices.Contains(allowed, typed.Sel.Name) {
			return ""
		}
		return use
	case *ast.GoStmt:
		return "go statement"
	case *ast.SelectStmt:
		return "select statement"
	case *ast.ChanType:
		return "channel"
	case *ast.SendStmt:
		return "channel send"
	case *ast.UnaryExpr:
		if typed.Op == token.ARROW {
			return "channel receive"
		}
	}
	return ""
}

// declarationName is Function, Type.Method, or the first name declared.
func declarationName(declaration ast.Decl) string {
	switch typed := declaration.(type) {
	case *ast.FuncDecl:
		if typed.Recv == nil {
			return typed.Name.Name
		}
		receiver := typed.Recv.List[0].Type
		if pointer, ok := receiver.(*ast.StarExpr); ok {
			receiver = pointer.X
		}
		if generic, ok := receiver.(*ast.IndexExpr); ok {
			receiver = generic.X
		}
		if receiverIdentifier, ok := receiver.(*ast.Ident); ok {
			return receiverIdentifier.Name + "." + typed.Name.Name
		}
		return typed.Name.Name
	case *ast.GenDecl:
		if len(typed.Specs) > 0 {
			switch spec := typed.Specs[0].(type) {
			case *ast.TypeSpec:
				return spec.Name.Name
			case *ast.ValueSpec:
				return spec.Names[0].Name
			}
		}
	}
	return ""
}

// report prints each site without a code and each difference between the
// comments and the code table, and returns whether there is none.
func report(w io.Writer, sites []hostSite, comments map[string]string, codes map[string]hostCode) bool {
	var problems []string
	siteCounts := map[string]int{}
	for _, site := range sites {
		position := fmt.Sprintf("%s:%d: %s: %s", site.siteFile, site.siteLine, site.siteFunction, site.siteUse)
		code, found := codes[site.siteCode]
		switch {
		case site.siteCode == "":
			problems = append(problems, position+" uses the host without a HOST code")
		case found && code.codeClass != site.siteCodeClass:
			problems = append(problems, fmt.Sprintf("%s: %s says class %q, host-codes.txt %s", position, site.siteCode, site.siteCodeClass, code.codeClass))
		}
		siteCounts[site.siteCode]++
	}
	for codeName, file := range comments {
		if _, found := codes[codeName]; !found {
			problems = append(problems, fmt.Sprintf("%s: %s is not in host-codes.txt", file, codeName))
		}
	}
	codeCount := 0
	for codeName, code := range codes {
		file, commented := comments[codeName]
		switch {
		case code.codeRemoved && commented:
			problems = append(problems, fmt.Sprintf("%s: %s is marked removed in host-codes.txt", file, codeName))
		case code.codeRemoved:
		case !commented:
			problems = append(problems, codeName+" has no comment left, mark it removed in host-codes.txt")
		case file != code.codeFile:
			problems = append(problems, fmt.Sprintf("%s: %s belongs to %s in host-codes.txt", file, codeName, code.codeFile))
		case siteCounts[codeName] > code.codeSiteCount:
			problems = append(problems, fmt.Sprintf("%s: %s covers %d sites, host-codes.txt allows %d", file, codeName, siteCounts[codeName], code.codeSiteCount))
		case siteCounts[codeName] < code.codeSiteCount:
			problems = append(problems, fmt.Sprintf("%s covers %d sites now, lower the %d in host-codes.txt", codeName, siteCounts[codeName], code.codeSiteCount))
		}
		if !code.codeRemoved {
			codeCount++
		}
	}
	sort.Strings(problems)
	for _, problem := range problems {
		fmt.Fprintln(w, problem)
	}
	fmt.Fprintf(w, "%d uses of the host outside cx-host, %d HOST codes\n", len(sites), codeCount)
	return len(problems) == 0
}
