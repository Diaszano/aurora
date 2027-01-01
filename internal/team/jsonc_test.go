package team

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStripJSONC(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "line and block comments",
			in: "{\n  // lead\n  \"a\": \"1\", /* inline */\n" +
				"  /* multi\n  line */\n  \"b\": 2,\n}\n",
			want: `{"a":"1","b":2}`,
		},
		{
			name: "comment markers inside strings",
			in: `{"url": "https://example.com/*keep*/",` +
				` "quote": "a\"//keep", "slash": "x\\" // drop` + "\n}",
			want: "",
		},
		{
			name: "trailing comma after comment",
			in:   "{\n  \"nested\": {\n    \"k\": \"v\", // note\n  }, /* end */\n}",
			want: `{"nested":{"k":"v"}}`,
		},
		{
			name: "trailing comma in array",
			in:   `{"a": [1, 2, ]}`,
			want: `{"a":[1,2]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == "" {
				got, err := stripJSONC([]byte(tt.in))
				if err != nil {
					t.Fatal(err)
				}
				var m map[string]string
				if err := json.Unmarshal(got, &m); err != nil {
					t.Fatalf("unmarshal %q: %v", got, err)
				}
				if m["url"] != "https://example.com/*keep*/" ||
					m["quote"] != `a"//keep` ||
					m["slash"] != `x\` {
					t.Errorf("got = %#v", m)
				}
				return
			}
			got, err := stripJSONC([]byte(tt.in))
			if err != nil {
				t.Fatal(err)
			}
			if !json.Valid(got) {
				t.Fatalf("invalid JSON output: %q", got)
			}
			var gotVal, wantVal any
			if err := json.Unmarshal(got, &gotVal); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tt.want), &wantVal); err != nil {
				t.Fatal(err)
			}
			gb, _ := json.Marshal(gotVal)
			wb, _ := json.Marshal(wantVal)
			if string(gb) != string(wb) {
				t.Errorf("got %s, want %s", gb, wb)
			}
		})
	}
}

func TestStripJSONCErrors(t *testing.T) {
	if _, err := stripJSONC([]byte(`{"a": 1} /* open`)); err == nil ||
		!strings.Contains(err.Error(), "unterminated") {
		t.Errorf("unterminated block comment err = %v", err)
	}
	stripped, err := stripJSONC([]byte(`{"a": 1, , }`))
	if err != nil {
		t.Fatal(err)
	}
	if json.Valid(stripped) {
		t.Errorf("double comma should remain invalid JSON: %q", stripped)
	}
	commentsOnly, err := stripJSONC([]byte("// just a comment\n/* nothing */\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(commentsOnly)) != "" {
		t.Errorf("comments only produced %q", commentsOnly)
	}
}
