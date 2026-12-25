package core

import "testing"

func TestParseNumber(t *testing.T) {
	tests := []struct {
		text    string
		want    int
		wantErr bool
	}{
		{text: "2", want: 2},
		{text: "0002", want: 2},
		{text: "ADR-0002", want: 2},
		{text: "ADR-2", want: 2},
		{text: "9999", want: 9999},
		{text: "0", wantErr: true},
		{text: "", wantErr: true},
		{text: "adr-0002", wantErr: true},
		{text: "ADR-", wantErr: true},
		{text: "12345", wantErr: true},
		{text: "-1", wantErr: true},
		{text: "0002-store.md", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got, err := ParseNumber(tt.text)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Fatalf("ParseNumber(%q) = %d, %v; want %d, error %v", tt.text, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
