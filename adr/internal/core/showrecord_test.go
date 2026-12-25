package core

import (
	"strings"
	"testing"
)

const withConsequences = `# Store sessions in files

Supersedes ADR-0001

## Context and Problem Statement

Where do sessions live?

## Considered Options

- Files
- A database

## Decision Outcome

Chosen option: "Files", because  nothing has to run.

<!-- optional -->
### Consequences

- Good, because it is simple
- Bad, because no queries

## Pros and Cons of the Options

### Files

- Good, because the format is plain
- Bad, because there is no index

### A database

- Good, because it answers questions
- Bad, because a server must run
`

const outcomeText = "## Decision Outcome\n\nChosen option: \"Files\", because  nothing has to run.\n\n<!-- optional -->\n"

const consequencesText = "### Consequences\n\n- Good, because it is simple\n- Bad, because no queries"

func TestRecords_Show(t *testing.T) {
	tests := []struct {
		name    string
		records map[string]string
		number  int
		view    View
		want    string
		wantErr string
	}{
		{name: "short form keeps the outcome with its consequences as written", records: map[string]string{secondRecord: withConsequences}, number: 2,
			want: "# Store sessions in files\n\n" + outcomeText + consequencesText + "\n"},
		{name: "short form of a record without consequences", records: map[string]string{firstRecord: valid}, number: 1,
			want: "# Store sessions in files\n\n" + shortValid},
		{name: "superseded", records: map[string]string{firstRecord: valid, secondRecord: withConsequences}, number: 1,
			want: "# Store sessions in files\n\nsuperseded by 0002\n\n" + shortValid},
		{name: "one section", records: map[string]string{secondRecord: withConsequences}, number: 2, view: View{Sections: []SectionName{consequencesName}},
			want: consequencesText + "\n"},
		{name: "sections in the order asked, the superseded line on top", records: map[string]string{firstRecord: valid, secondRecord: withConsequences}, number: 1,
			view: View{Sections: []SectionName{outcomeName, contextName}},
			want: "superseded by 0002\n\n## Decision Outcome\n\nChosen option: \"A \"real\" database, with a server\", because\nit is the only one that can be queried.\n\n## Context and Problem Statement\n\nWhere do sessions live?\n"},
		{name: "options and arguments", records: map[string]string{secondRecord: withConsequences}, number: 2, view: View{Sections: []SectionName{optionsName, argumentsName}},
			want: "## Considered Options\n\n- Files\n- A database\n\n## Pros and Cons of the Options\n\n### Files\n\n- Good, because the format is plain\n- Bad, because there is no index\n\n### A database\n\n- Good, because it answers questions\n- Bad, because a server must run\n"},
		{name: "full, as written", records: map[string]string{secondRecord: withConsequences}, number: 2, view: View{Full: true}, want: withConsequences},
		{name: "full of a superseded record has the line under the title", records: map[string]string{firstRecord: valid, secondRecord: withConsequences}, number: 1, view: View{Full: true},
			want: strings.Replace(valid, "files\n", "files\n\nsuperseded by 0002\n", 1)},
		{name: "full of a record superseded by two", records: map[string]string{firstRecord: valid, secondRecord: withConsequences, thirdRecord: supersedesFirst(valid)}, number: 1, view: View{Full: true},
			want: strings.Replace(valid, "files\n", "files\n\nsuperseded by 0002, 0003\n", 1)},
		{name: "full of a record that is not superseded is the file", records: map[string]string{secondRecord: withConsequences}, number: 2, view: View{Full: true}, want: withConsequences},
		{name: "a heading after the consequences is in them and in the short form", records: map[string]string{secondRecord: withConfirmation}, number: 2, view: View{Sections: []SectionName{consequencesName}},
			want: consequencesText + "\n\n### Confirmation\n\nBy review.\n"},
		{name: "a section the record lacks", records: map[string]string{firstRecord: valid}, number: 1, view: View{Sections: []SectionName{consequencesName}},
			wantErr: "0001-a.md has no consequences section"},
		{name: "a record without a decision", records: map[string]string{firstRecord: "# T\n"}, number: 1, wantErr: "0001-a.md has no outcome section"},
		{name: "no such record", records: map[string]string{firstRecord: valid}, number: 3, wantErr: "no record is numbered 0003"},
		{name: "two files with the number", records: map[string]string{firstRecord: valid, sameNumberRecord: valid}, number: 1, wantErr: "number 0001 is used by 0001-a.md and 0001-b.md"},
		{name: "a record without a title has none printed", records: map[string]string{firstRecord: strings.Replace(valid, "# Store sessions in files\n\n", "", 1)}, number: 1,
			want: shortValid},
		{name: "a record superseded by two", records: map[string]string{firstRecord: valid, secondRecord: withConsequences, thirdRecord: strings.Replace(valid, "\n## Context", "\nSupersedes ADR-0001\n\n## Context", 1)}, number: 1,
			want: "# Store sessions in files\n\nsuperseded by 0002, 0003\n\n" + shortValid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRecords(filesOf(tt.records)).Show(tt.number, tt.view)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("Show = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

const shortValid = "## Decision Outcome\n\nChosen option: \"A \"real\" database, with a server\", because\nit is the only one that can be queried.\n"

func TestRecords_Show_consequencesOnlyInsideTheOutcome(t *testing.T) {
	elsewhere := strings.Replace(valid, "### Files\n", "### Consequences\n", 1)
	fenced := valid + "\n```md\n### Consequences\n```\n"
	for name, text := range map[string]string{"under the pros and cons": elsewhere, "in code": fenced} {
		if _, err := ParseRecords(filesOf(map[string]string{firstRecord: text})).Show(1, View{Sections: []SectionName{consequencesName}}); err == nil {
			t.Errorf("%s: a Consequences heading outside the outcome counted as a section", name)
		}
	}
}

var withConfirmation = strings.Replace(withConsequences, "- Bad, because no queries\n", "- Bad, because no queries\n\n### Confirmation\n\nBy review.\n", 1)

func TestRecords_Show_shortKeepsWhatFollowsTheConsequences(t *testing.T) {
	got, err := ParseRecords(filesOf(map[string]string{secondRecord: withConfirmation})).Show(2, View{})
	if want := "# Store sessions in files\n\n" + outcomeText + consequencesText + "\n\n### Confirmation\n\nBy review.\n"; err != nil || got != want {
		t.Fatalf("Show = %q, %v; want %q", got, err, want)
	}
}

func supersedesFirst(text string) string {
	return strings.Replace(text, "\n## Context", "\nSupersedes ADR-0001\n\n## Context", 1)
}

func TestRecords_Show_full(t *testing.T) {
	named := supersedesFirst(valid)
	noTitle := strings.Replace(valid, "# Store sessions in files\n\n", "", 1)
	tests := []struct {
		name  string
		first string
		by    string
		want  string
	}{
		{name: "not superseded, no trailing newline", first: strings.TrimRight(valid, "\n"), want: strings.TrimRight(valid, "\n")},
		{name: "not superseded, several trailing newlines", first: valid + "\n\n", want: valid + "\n\n"},
		{name: "superseded, no trailing newline", first: strings.TrimRight(valid, "\n"), by: named, want: strings.Replace(strings.TrimRight(valid, "\n"), "files\n", "files\n\nsuperseded by 0002\n", 1)},
		{name: "superseded, several trailing newlines", first: valid + "\n\n", by: named, want: strings.Replace(valid, "files\n", "files\n\nsuperseded by 0002\n", 1) + "\n\n"},
		{name: "superseded, no title: the line comes first", first: noTitle, by: named, want: "superseded by 0002\n\n" + noTitle},
		{name: "superseded, CRLF", first: strings.ReplaceAll(valid, "\n", "\r\n"), by: named, want: strings.ReplaceAll(strings.Replace(valid, "files\n", "files\n\nsuperseded by 0002\n", 1), "\n", "\r\n")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			records := map[string]string{firstRecord: tt.first}
			if tt.by != "" {
				records[secondRecord] = tt.by
			}
			if got, err := ParseRecords(filesOf(records)).Show(1, View{Full: true}); err != nil || got != tt.want {
				t.Fatalf("Show full = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
