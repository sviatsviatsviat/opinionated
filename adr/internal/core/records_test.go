package core

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const valid = `# Store sessions in files

## Context and Problem Statement

Where do sessions live?

## Considered Options

- Files
- A "real" database,
  with a server

## Decision Outcome

Chosen option: "A "real" database, with a server", because
it is the only one that can be queried.

## Pros and Cons of the Options

### Files

- Good, because nothing has to run
- Bad, because they cannot be queried

### A "real" database, with a server

- Good, because it
  can be queried
- Neutral, because it is common
- Bad, because it has to run
`

const template = `# {short title, representative of solved problem and found solution}

## Context and Problem Statement

{Describe the context and problem statement, e.g., in free form using two to three sentences or in the form of an illustrative story. You may want to articulate the problem in form of a question and add links to collaboration boards or issue management systems.}

## Considered Options

* {title of option 1}
* {title of option 2}
* … <!-- numbers of options can vary -->

## Decision Outcome

Chosen option: "{title of option 1}", because {justification. e.g., only option, which meets k.o. criterion decision driver | which resolves force {force} | … | comes out best (see below)}.

<!-- This is an optional element. Feel free to remove. -->
### Consequences

* Good, because {positive consequence, e.g., improvement of one or more desired qualities, …}
* Bad, because {negative consequence, e.g., compromising one or more desired qualities, …}
* … <!-- numbers of consequences can vary -->

## Pros and Cons of the Options

### {title of option 1}

* Good, because {argument}
<!-- "Neutral, because" is for an argument that weighs neither way -->
* Bad, because {argument}

### {title of option 2}

* Good, because {argument}
* Bad, because {argument}
`

const (
	firstRecord  = "0001-a.md"
	secondRecord = "0002-b.md"
	badFileName  = "must be a file named NNNN-title-with-dashes.md"
	prosCons     = "## Pros and Cons of the Options"

	storeRecord      = "0001-store-sessions.md"
	sameNumberRecord = "0001-b.md"
	thirdRecord      = "0003-c.md"
	newTitle         = "New"
)

func filesOf(records map[string]string) []File {
	var files []File
	for name, text := range records {
		files = append(files, File{Name: name, Regular: true, Data: []byte(text)})
	}
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
	return files
}

func render(findings []Finding) []string {
	var lines []string
	for _, f := range findings {
		lines = append(lines, fmt.Sprintf("%s: %s", f.Name, f.Message))
	}
	return lines
}

func problems(t *testing.T, files []File) []string {
	t.Helper()
	return render(ParseRecords(files).Check())
}

func recordProblems(t *testing.T, records map[string]string) []string {
	t.Helper()
	return problems(t, filesOf(records))
}

func at(name, message string) string { return fmt.Sprintf("%s: %s", name, message) }

func replaceAll(text, pattern, repl string) string {
	return regexp.MustCompile(pattern).ReplaceAllLiteralString(text, repl)
}

func wantProblems(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("findings:\n%q\nwant:\n%q", got, want)
	}
}

func fillTemplate(text string) string {
	text = replaceAll(text, `(?m)^\* … .*\n`, "")
	text = regexp.MustCompile(`\{title of option (\d)\}`).ReplaceAllString(text, "Option $1")
	return regexp.MustCompile(`\{(?:[^{}]|\{[^{}]*\})*\}`).ReplaceAllString(text, "text")
}

func TestParseRecords_noRecords(t *testing.T) {
	wantProblems(t, problems(t, nil), nil)
}

func TestRecords_Check_valid(t *testing.T) {
	tests := []struct {
		name    string
		records map[string]string
	}{
		{name: "records numbered from 0001, one superseding the other", records: map[string]string{
			storeRecord:             valid,
			"0002-move-sessions.md": strings.Replace(valid, "\n## Context", "\nSupersedes ADR-0001\n\n## Context", 1),
		}},
		{name: "a sentence that names another record", records: map[string]string{
			storeRecord:             valid,
			"0002-move-sessions.md": strings.Replace(valid, "\n## Context", "\nSupersedes ADR-0001.\n\n## Context", 1),
		}},
		{name: "the template once it is filled in", records: map[string]string{"0001-filled.md": fillTemplate(template)}},
		{name: "technology names, data files, code examples and web pages", records: map[string]string{firstRecord: valid + `
We use Node.js and three.js with package.json, ` + "`await save()`" + ` and
[the docs](https://nodejs.org/api/modules.html). <!-- src/hidden.ts -->
`}},
		{name: "headings and placeholders in code and comments", records: map[string]string{firstRecord: valid + "\n```md\n## Considered Options\n{x}\n```\n\n<!--\n## Decision Outcome\n{y}\n-->\n"}},
		{name: "optional consequences of the outcome", records: map[string]string{firstRecord: valid, secondRecord: withConsequences}},
		{name: "a Status line is ordinary text", records: map[string]string{firstRecord: strings.Replace(valid, "\n## Context", "\nStatus: accepted\n\n## Context", 1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantProblems(t, recordProblems(t, tt.records), nil)
		})
	}
}

func TestRecords_Check_unfilledTemplate(t *testing.T) {
	got := recordProblems(t, map[string]string{"0001-empty.md": template})
	for _, want := range []string{
		at("0001-empty.md", "has an unfilled placeholder {short title, representative of solved problem and found solution}"),
		at("0001-empty.md", `has an unfilled "…" list item`),
	} {
		if !slices.Contains(got, want) {
			t.Errorf("findings %q lack %q", got, want)
		}
	}
	for _, finding := range got {
		if strings.Contains(finding, `"### …"`) {
			t.Errorf("finding %q reports a template item as a subsection", finding)
		}
	}
}

func TestRecords_Check_names(t *testing.T) {
	files := filesOf(map[string]string{firstRecord: valid, sameNumberRecord: valid, "Sessions.md": valid})
	files = append(files, File{Name: "backend"}, File{Name: "0003-link.md", Data: []byte(firstRecord)})
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Name, b.Name) })
	want := []string{
		at(sameNumberRecord, "number 0001 is already used by 0001-a.md"),
		at("0003-link.md", badFileName),
		at("Sessions.md", badFileName),
		at("backend", badFileName),
	}
	wantProblems(t, problems(t, files), want)
}

func TestRecords_Check_numbering(t *testing.T) {
	want := []string{"0001", "0003", "0004"}
	for i, number := range want {
		want[i] = fmt.Sprintf(": number %s is missing", number)
	}
	wantProblems(t, recordProblems(t, map[string]string{"0002-a.md": valid, "0005-b.md": valid}), want)
}

func TestRecords_Check_titleAndSections(t *testing.T) {
	text := "## Considered Options\n\n- Files\n\n## Context and Problem Statement\n\nWhere?\n"
	want := []string{
		at(firstRecord, "must start with a # title"),
		at(firstRecord, `missing "## Decision Outcome"`),
		at(firstRecord, `missing "`+prosCons+`"`),
		at(firstRecord, "must consider at least two options"),
		at(firstRecord, `"## Considered Options" must come after "## Context and Problem Statement"`),
	}
	got := recordProblems(t, map[string]string{firstRecord: text})
	slices.Sort(got)
	slices.Sort(want)
	wantProblems(t, got, want)
}

func TestRecords_Check_titleIsTheFirstBlock(t *testing.T) {
	tests := map[string]string{
		"text before the title":  "Intro\n\n" + valid,
		"a heading of level 2":   strings.Replace(valid, "# Store", "## Store", 1),
		"no space after the #":   strings.Replace(valid, "# Store", "#Store", 1),
		"a title without a text": strings.Replace(valid, "# Store sessions in files", "# ", 1),
	}
	for name, text := range tests {
		t.Run(name, func(t *testing.T) {
			wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), []string{at(firstRecord, "must start with a # title")})
		})
	}
	t.Run("a setext title", func(t *testing.T) {
		wantProblems(t, recordProblems(t, map[string]string{firstRecord: strings.Replace(valid, "# Store sessions in files", "Store sessions in files\n=====", 1)}), []string{at(firstRecord, "must start with a # title")})
	})
	t.Run("a comment before the title", func(t *testing.T) {
		wantProblems(t, recordProblems(t, map[string]string{firstRecord: "<!-- note -->\n\n" + valid}), nil)
	})
}

func TestRecords_Check_sectionLinesAreExact(t *testing.T) {
	for name, heading := range map[string]string{"extra spaces": "##  Decision  Outcome", "indented": " ## Decision Outcome", "setext": "Decision Outcome\n---"} {
		t.Run(name, func(t *testing.T) {
			text := strings.Replace(valid, "## Decision Outcome", heading, 1)
			got := recordProblems(t, map[string]string{firstRecord: text})
			if !slices.Contains(got, at(firstRecord, `missing "## Decision Outcome"`)) {
				t.Fatalf("findings %q lack the missing section", got)
			}
		})
	}
}

func TestRecords_Check_sectionLinesAreWhole(t *testing.T) {
	text := strings.Replace(valid, "## Decision Outcome", "## Decision Outcome and more", 1)
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), []string{at(firstRecord, `missing "## Decision Outcome"`)})
}

func TestRecords_Check_options(t *testing.T) {
	single := replaceAll(strings.Replace(valid, "- Files\n", "", 1), `(?s)### Files.*?### A`, "### A")
	twice := strings.Replace(single, `- A "real"`, "- A \"real\" database, with a server\n- A \"real\"", 1)
	unargued := strings.Replace(valid, "- Bad, because they cannot be queried\n", "", 1)
	unargued = strings.Replace(unargued, `### A "real" database, with a server`, "### Cloud", 1)
	unfilled := strings.Replace(valid, "- Files\n", "- Files\n- … more\n", 1)

	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "a single option", text: single, want: []string{"must consider at least two options"}},
		{name: "a single option listed twice", text: twice, want: []string{"must consider at least two options"}},
		{name: "an option without its argument, one without its subsection, a subsection for no option", text: unargued, want: []string{
			`missing "### A "real" database, with a server" under "` + prosCons + `"`,
			`option "Files" needs a "Bad, because" argument`,
			`"### Cloud" is not one of the considered options`,
		}},
		{name: "an unfilled item is not an option", text: unfilled, want: []string{`has an unfilled "…" list item`}},
		{name: "no good argument", text: strings.Replace(valid, "- Good, because nothing has to run\n", "", 1), want: []string{
			`option "Files" needs a "Good, because" argument`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var want []string
			for _, message := range tt.want {
				want = append(want, at(firstRecord, message))
			}
			got := recordProblems(t, map[string]string{firstRecord: tt.text})
			slices.Sort(got)
			slices.Sort(want)
			wantProblems(t, got, want)
		})
	}
}

func TestRecords_Check_outcome(t *testing.T) {
	want := []string{
		at(firstRecord, `chosen option "Cloud" is not one of the considered options`),
		at(secondRecord, `Decision Outcome must say Chosen option: "<option>", because <why>`),
	}
	records := map[string]string{
		firstRecord:  replaceAll(valid, `(?s)Chosen option: ".*", because`, `Chosen option: "Cloud", because`),
		secondRecord: replaceAll(valid, `(?s)Chosen option:.*?\n## Pros`, "We use files.\n\n## Pros"),
	}
	wantProblems(t, recordProblems(t, records), want)
}

func TestRecords_Check_adrReferences(t *testing.T) {
	text := valid + "\nSupersedes ADR 0009. `ADR-0008` is only an example.\n"
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), []string{at(firstRecord, "refers to ADR 0009, which does not exist")})
}

func TestRecords_Check_sourceReferences(t *testing.T) {
	text := fmt.Sprintf("%s\nSee [the store](../../app/store.ts), `checks/adr.mjs`, main.py:42 and src/control/.\n\n```js\nimport x from \"./helpers.js\";\n```\n", valid)
	var want []string
	for _, reference := range []string{storeRef, "checks/adr.mjs", lineRef, srcDir + "control/", helpersRef} {
		want = append(want, at(firstRecord, "refers to source code: "+reference))
	}
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), want)
}

func TestRecords_Check_superseding(t *testing.T) {
	supersedes := func(lines string) string {
		return strings.Replace(valid, "\n## Context", fmt.Sprintf("\n%s\n## Context", lines), 1)
	}
	tests := []struct {
		name    string
		records map[string]string
		want    []string
	}{
		{name: "a record that does not exist", records: map[string]string{firstRecord: supersedes("Supersedes ADR-0007\n")},
			want: []string{at(firstRecord, "refers to ADR 0007, which does not exist"), at(firstRecord, "supersedes ADR-0007, which is not older than this record")}},
		{name: "itself", records: map[string]string{firstRecord: supersedes("Supersedes ADR-0001\n")},
			want: []string{at(firstRecord, "supersedes ADR-0001, which is not older than this record")}},
		{name: "a newer record", records: map[string]string{firstRecord: supersedes("Supersedes ADR-0002\n"), secondRecord: valid},
			want: []string{at(firstRecord, "supersedes ADR-0002, which is not older than this record")}},
		{name: "two older records, one line each", records: map[string]string{firstRecord: valid, secondRecord: valid, thirdRecord: supersedes("Supersedes ADR-0001\nSupersedes ADR-0002\n")}},
		{name: "words in a sentence", records: map[string]string{firstRecord: supersedes("This Supersedes ADR-0005 in part.\n")},
			want: []string{at(firstRecord, "refers to ADR 0005, which does not exist")}},
		{name: "a line below the first heading", records: map[string]string{firstRecord: valid + "\nSupersedes ADR-0001\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recordProblems(t, tt.records)
			slices.Sort(got)
			slices.Sort(tt.want)
			wantProblems(t, got, tt.want)
		})
	}
}

func TestRecords_Check_lines(t *testing.T) {
	text := strings.Replace(valid, "Where do sessions live?", "Where do sessions live? {here}", 1) + "\nSee pkg/main.go.\n\nAnd main.go.\n\n```js\nrequire(\"helpers.js\")\n```\n"
	text = strings.Replace(text, "- Bad, because they cannot be queried\n", "", 1)
	findings := ParseRecords(filesOf(map[string]string{firstRecord: text})).Check()
	want := []Finding{
		{Name: firstRecord, Line: 5, Message: "has an unfilled placeholder {here}"},
		{Name: firstRecord, Line: 20, Message: `option "Files" needs a "Bad, because" argument`},
		{Name: firstRecord, Line: 31, Message: "refers to source code: pkg/main.go"},
		{Name: firstRecord, Line: 33, Message: "refers to source code: main.go"},
		{Name: firstRecord, Line: 36, Message: "refers to source code: helpers.js"},
	}
	if !slices.Equal(findings, want) {
		t.Fatalf("findings:\n%v\nwant:\n%v", findings, want)
	}
}

func TestRecords_All_byNumber(t *testing.T) {
	files := append(filesOf(map[string]string{thirdRecord: valid, firstRecord: valid, secondRecord: valid}), File{Name: "notes.txt", Regular: true})
	var names []string
	for _, r := range ParseRecords(files).All() {
		names = append(names, r.Name)
	}
	if want := []string{firstRecord, secondRecord, thirdRecord}; !slices.Equal(names, want) {
		t.Fatalf("All = %q, want %q", names, want)
	}
}

func TestRecords_SupersededBy(t *testing.T) {
	supersedes := func(lines string) string {
		return strings.Replace(valid, "\n## Context", fmt.Sprintf("\n%s\n## Context", lines), 1)
	}
	s := ParseRecords(filesOf(map[string]string{
		firstRecord: valid,
		"0002-b.md": supersedes("Supersedes ADR-0001\n"),
		thirdRecord: supersedes("Supersedes ADR-0001\nSupersedes ADR-0002\n"),
		"0004-d.md": supersedes("Supersedes ADR-0004\nSupersedes ADR-0009\n"),
		"0005-e.md": supersedes("Supersedes ADR-0001\nSupersedes ADR-0001\n"),
		"0006-f.md": strings.Replace(valid, "\n## Context", "\nSee also Supersedes ADR-0003.\n\n## Context", 1),
	}))
	tests := []struct {
		number int
		want   []int
	}{{1, []int{2, 3, 5}}, {2, []int{3}}, {3, nil}, {4, nil}, {9, nil}}
	for _, tt := range tests {
		if got := s.SupersededBy(tt.number); !slices.Equal(got, tt.want) {
			t.Errorf("SupersededBy(%d) = %v, want %v", tt.number, got, tt.want)
		}
	}
}

func TestRecords_New(t *testing.T) {
	tests := []struct {
		name       string
		records    map[string]string
		title      string
		supersedes int
		wantName   string
		wantHead   string
		wantErr    string
	}{
		{name: "the first record", title: "Store sessions", wantName: storeRecord, wantHead: "# Store sessions\n\n## Context"},
		{name: "after the highest number, leaving a gap as it is", records: map[string]string{"0002-a.md": valid, "0005-b.md": valid}, title: "Next", wantName: "0006-next.md", wantHead: "# Next\n"},
		{name: "punctuation and capitals", title: "Use Go 1.25: yes/no?", wantName: "0001-use-go-1-25-yes-no.md", wantHead: "# Use Go 1.25: yes/no?\n"},
		{name: "spaces and lines collapse", title: "  a \n b  ", wantName: "0001-a-b.md", wantHead: "# a b\n"},
		{name: "non-ASCII letters are left out of the name only", title: "Zażółć", wantName: "0001-za.md", wantHead: "# Zażółć\n"},
		{name: "nothing usable for a name", title: "日本語", wantErr: `the title "日本語" has no letter a-z or digit to name the file by`},
		{name: "an empty title", title: " ", wantErr: `the title "" has no letter a-z or digit to name the file by`},
		{name: "superseding", records: map[string]string{firstRecord: valid}, title: newTitle, supersedes: 1, wantName: "0002-new.md", wantHead: "# New\n\nSupersedes ADR-0001\n\n## Context"},
		{name: "superseding a record that does not exist", records: map[string]string{firstRecord: valid}, title: newTitle, supersedes: 3, wantErr: "cannot supersede ADR-0003: no record is numbered 0003"},
		{name: "superseding in an empty directory", title: newTitle, supersedes: 1, wantErr: "cannot supersede ADR-0001: no record is numbered 0001"},
		{name: "a repeated number", records: map[string]string{firstRecord: valid, sameNumberRecord: valid}, title: newTitle, wantName: "0002-new.md", wantHead: "# New\n"},
		{name: "no number left", records: map[string]string{"9999-a.md": valid}, title: newTitle, wantErr: "all numbers up to 9999 are used"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := ParseRecords(filesOf(tt.records)).New(template, tt.title, tt.supersedes)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || file.Name != tt.wantName || !file.Regular || !strings.HasPrefix(string(file.Data), tt.wantHead) {
				t.Fatalf("New = %q, %v, %v; want %q starting %q", file.Name, string(file.Data[:min(len(file.Data), 60)]), err, tt.wantName, tt.wantHead)
			}
			if _, rest, _ := strings.Cut(template, "\n"); !strings.HasSuffix(string(file.Data), rest) {
				t.Fatalf("the rest of the template changed: %q", file.Data)
			}
		})
	}
}

func TestRecords_New_checkedAndListed(t *testing.T) {
	first, err := ParseRecords(nil).New(template, "Store sessions", 0)
	if err != nil {
		t.Fatal(err)
	}
	first.Data = []byte(fillTemplate(string(first.Data)))
	second, err := ParseRecords([]File{first}).New(template, "Move sessions", 1)
	if err != nil {
		t.Fatal(err)
	}
	second.Data = []byte(fillTemplate(string(second.Data)))
	both := ParseRecords([]File{first, second})
	wantProblems(t, render(both.Check()), nil)
	if by := both.SupersededBy(1); !slices.Equal(by, []int{2}) {
		t.Fatalf("SupersededBy(1) = %v", by)
	}
}

func TestSlugOf(t *testing.T) {
	tests := []struct{ title, want string }{
		{"Store sessions in files", "store-sessions-in-files"},
		{"  Use  Go 1.25: yes/no? ", "use-go-1-25-yes-no"},
		{"Zażółć gęślą", "za-g-l"},
		{"Café", "caf"},
		{"---a---", "a"},
		{"日本語", ""},
		{"!!!", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := slugOf(tt.title); got != tt.want {
			t.Errorf("slugOf(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}
