package main

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// objmodelgenSiteCategoryName is a category column of the sites CSV and of
// the counts table, such as ctor-call.
type objmodelgenSiteCategoryName string

// objmodelgenSitePhaseName is the phase column of the sites CSV.
type objmodelgenSitePhaseName string

// The phases of the sites CSV that a site is counted under.
const (
	objmodelgenSitePhaseAllocation objmodelgenSitePhaseName = "4-alloc"
	objmodelgenSitePhaseGid        objmodelgenSitePhaseName = "5-gid"
)

// objmodelgenSiteIdentifier is the id of a site, S and four digits.
type objmodelgenSiteIdentifier string

// objmodelgenDocumentPartName is a part of docs/ObjectModel.md that
// objmodelgenSitesDoc replaces.
type objmodelgenDocumentPartName string

// The parts of docs/ObjectModel.md that objmodelgenSitesDoc replaces.
const (
	objmodelgenDocumentPartSteps  objmodelgenDocumentPartName = "steps"
	objmodelgenDocumentPartCounts objmodelgenDocumentPartName = "counts"
	objmodelgenDocumentPartTotal  objmodelgenDocumentPartName = "total"
)

// objmodelgenSiteSteps are the steps of the Phases 4 and 5 table of
// docs/ObjectModel.md, contained objects first.
var objmodelgenSiteSteps = [][]objmodelgenObjectTypeName{
	{"CXArgumentDebug", "CXLine", "CXTypeSignatureArray", "CXTypeSignatureStruct"},
	{"CXArgument", "CXTypeSignature"},
	{"CXStruct"},
	{"CXAtomicOperator", "CXExpression"},
	{"CXFunction", "CXNativeFunction"},
	{"CXPackage", "CXCall", "CXProgram"},
}

// objmodelgenSiteCategories are the columns of the counts table, in order.
var objmodelgenSiteCategories = []objmodelgenSiteCategoryName{
	"ctor-def", "ctor-call", "arena-add", "arena-append", "alloc-literal-heap",
	"alloc-literal-value", "alloc-copy", "alloc-var", "make-slice", "release-call",
	"drop", "get-call", "get-addr-arena", "ptr-field", "ptr-global", "value-field",
}

// objmodelgenSiteCounts counts the rows of the sites CSV by object and
// category, and by object and phase. A row with no phase needs no change.
type objmodelgenSiteCounts struct {
	category map[objmodelgenObjectTypeName]map[objmodelgenSiteCategoryName]int
	phase4   map[objmodelgenObjectTypeName]int
	phase5   map[objmodelgenObjectTypeName]int
	total    int
}

func objmodelgenSitesRead(path objmodelgenFilePathText) (*objmodelgenSiteCounts, error) {
	f, err := os.Open(string(path))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	counts := &objmodelgenSiteCounts{category: map[objmodelgenObjectTypeName]map[objmodelgenSiteCategoryName]int{}, phase4: map[objmodelgenObjectTypeName]int{}, phase5: map[objmodelgenObjectTypeName]int{}}
	for _, row := range rows[1:] {
		objectTypeName, category, phase := objmodelgenObjectTypeName(row[1]), objmodelgenSiteCategoryName(row[2]), objmodelgenSitePhaseName(row[8])
		switch phase {
		case objmodelgenSitePhaseAllocation:
			counts.phase4[objectTypeName]++
		case objmodelgenSitePhaseGid:
			counts.phase5[objectTypeName]++
		default:
			continue
		}
		if counts.category[objectTypeName] == nil {
			counts.category[objectTypeName] = map[objmodelgenSiteCategoryName]int{}
		}
		counts.category[objectTypeName][category]++
		counts.total++
	}
	return counts, nil
}

// objmodelgenSitesDoc is the object model document with its site counts,
// the total, the Phases 4 and 5 table and the counts table, taken from
// the sites CSV.
func objmodelgenSitesDoc(docPath objmodelgenFilePathText, csvPath objmodelgenFilePathText) ([]byte, error) {
	fileBytes, err := os.ReadFile(string(docPath))
	if err != nil {
		return nil, err
	}
	counts, err := objmodelgenSitesRead(csvPath)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(fileBytes), "\r\n", "\n"), "\n")
	var steps, table []string
	steps = append(steps, "| Step | Objects (phase 4, phase 5 sites each) | Phase 4 sites | Phase 5 sites |", "| --- | --- | --- | --- |")
	for i, step := range objmodelgenSiteSteps {
		var objects []string
		p4, p5 := 0, 0
		for _, objectTypeName := range step {
			objects = append(objects, fmt.Sprintf("`%s` (%d, %d)", objectTypeName, counts.phase4[objectTypeName], counts.phase5[objectTypeName]))
			p4 += counts.phase4[objectTypeName]
			p5 += counts.phase5[objectTypeName]
		}
		steps = append(steps, fmt.Sprintf("| %d | %s | %d | %d |", i+1, strings.Join(objects, ", "), p4, p5))
	}
	header := "| Object |"
	for _, category := range objmodelgenSiteCategories {
		header += " " + string(category) + " |"
	}
	header += " phase 4 | phase 5 | total |"
	table = append(table, header, "|"+strings.Repeat(" --- |", len(objmodelgenSiteCategories)+4))
	sums := make([]int, len(objmodelgenSiteCategories)+3)
	for _, step := range objmodelgenSiteSteps {
		for _, objectTypeName := range step {
			row := "| `" + string(objectTypeName) + "` |"
			for i, category := range objmodelgenSiteCategories {
				n := counts.category[objectTypeName][category]
				sums[i] += n
				row += fmt.Sprintf(" %d |", n)
			}
			p4, p5 := counts.phase4[objectTypeName], counts.phase5[objectTypeName]
			sums[len(sums)-3] += p4
			sums[len(sums)-2] += p5
			sums[len(sums)-1] += p4 + p5
			table = append(table, row+fmt.Sprintf(" %d | %d | %d |", p4, p5, p4+p5))
		}
	}
	row := "| total |"
	for _, n := range sums {
		row += fmt.Sprintf(" %d |", n)
	}
	table = append(table, row)
	if sums[len(sums)-1] != counts.total {
		return nil, fmt.Errorf("%s: %d sites belong to no object of the steps", csvPath, counts.total-sums[len(sums)-1])
	}

	var out []string
	replaced := map[objmodelgenDocumentPartName]bool{}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "| Step | Objects"):
			out = append(out, steps...)
			i = objmodelgenTableEnd(lines, i)
			replaced[objmodelgenDocumentPartSteps] = true
		case strings.HasPrefix(line, "| Object | ctor-def"):
			out = append(out, table...)
			i = objmodelgenTableEnd(lines, i)
			replaced[objmodelgenDocumentPartCounts] = true
		case strings.HasPrefix(line, "that breaks the standard today, ") && strings.HasSuffix(line, " in all, plus one row for"):
			out = append(out, fmt.Sprintf("that breaks the standard today, %d in all, plus one row for", counts.total))
			replaced[objmodelgenDocumentPartTotal] = true
		default:
			out = append(out, line)
		}
	}
	for _, part := range []objmodelgenDocumentPartName{objmodelgenDocumentPartSteps, objmodelgenDocumentPartCounts, objmodelgenDocumentPartTotal} {
		if !replaced[part] {
			return nil, fmt.Errorf("%s: no %s to replace", docPath, part)
		}
	}
	return []byte(strings.Join(out, "\n")), nil
}

// objmodelgenTableEnd is the index of the last row of the table at start.
func objmodelgenTableEnd(lines []string, start int) int {
	i := start
	for i+1 < len(lines) && strings.HasPrefix(lines[i+1], "|") {
		i++
	}
	return i
}

// objmodelgenSiteComment matches the site ids of an OBJMODEL comment, as in
// "site S" and four digits, or "sites S" and several ids.
var objmodelgenSiteComment = regexp.MustCompile(`[Ss]ites?((?: S[0-9]{4})+)`)

// objmodelgenSitesCodeCheck reports the sites CSV and the site comments of
// the Go and grammar files under root that disagree: a row whose id no
// comment names, a comment id with no row, or a row whose file does not name
// its id.
func objmodelgenSitesCodeCheck(root string, csvPath objmodelgenFilePathText) ([]objmodelgenProblemText, error) {
	f, err := os.Open(string(csvPath))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", csvPath, err)
	}
	commented := map[objmodelgenSiteIdentifier]map[objmodelgenFilePathText]bool{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "vendor", ".git", ".claude", "bin":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, ".y") {
			return nil
		}
		fileBytes, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file := objmodelgenFilePathText(filepath.ToSlash(path))
		for _, line := range strings.Split(string(fileBytes), "\n") {
			at := strings.Index(line, "//")
			if at < 0 {
				continue
			}
			for _, match := range objmodelgenSiteComment.FindAllStringSubmatch(line[at:], -1) {
				for _, idText := range strings.Fields(match[1]) {
					siteIdentifier := objmodelgenSiteIdentifier(idText)
					if commented[siteIdentifier] == nil {
						commented[siteIdentifier] = map[objmodelgenFilePathText]bool{}
					}
					commented[siteIdentifier][file] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var problems []objmodelgenProblemText
	listed := map[objmodelgenSiteIdentifier]bool{}
	for _, row := range rows[1:] {
		siteIdentifier, file := objmodelgenSiteIdentifier(row[0]), objmodelgenFilePathText(row[3])
		if listed[siteIdentifier] {
			problems = append(problems, objmodelgenProblemText(fmt.Sprintf("%s: site %s has two rows", csvPath, siteIdentifier)))
		}
		listed[siteIdentifier] = true
		switch files := commented[siteIdentifier]; {
		case files == nil:
			problems = append(problems, objmodelgenProblemText(fmt.Sprintf("%s: site %s is named by no comment, remove the row", csvPath, siteIdentifier)))
		case !files[file]:
			problems = append(problems, objmodelgenProblemText(fmt.Sprintf("%s: site %s is not in %s", csvPath, siteIdentifier, file)))
		}
	}
	for siteIdentifier, files := range commented {
		if !listed[siteIdentifier] {
			for file := range files {
				problems = append(problems, objmodelgenProblemText(fmt.Sprintf("%s: site %s has no row in %s", file, siteIdentifier, csvPath)))
			}
		}
	}
	slices.Sort(problems)
	return problems, nil
}
