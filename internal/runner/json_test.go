package runner

import (
	"os"
	"strings"
	"testing"

	"github.com/deploys-app/api"
)

// -ojson is indented by four spaces, ends in a newline, and keeps map keys
// sorted and nil slices/maps null, as encoding/json v1 did.
func TestPrint_JSON(t *testing.T) {
	tmp, err := os.CreateTemp(t.TempDir(), "json")
	if err != nil {
		t.Fatal(err)
	}
	defer tmp.Close()

	rn := Runner{Output: tmp, OutputMode: "json"}
	v := struct {
		Name string            `json:"name"`
		Env  map[string]string `json:"env"`
		Args []string          `json:"args"`
		Tags map[string]string `json:"tags"`
	}{
		Name: "web",
		Env:  map[string]string{"D": "4", "B": "2", "A": "1", "C": "3", "F": "6", "E": "5"},
	}
	if err := rn.print(v); err != nil {
		t.Fatalf("print: %v", err)
	}

	b, err := os.ReadFile(tmp.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := `{
    "name": "web",
    "env": {
        "A": "1",
        "B": "2",
        "C": "3",
        "D": "4",
        "E": "5",
        "F": "6"
    },
    "args": null,
    "tags": null
}
`
	if string(b) != want {
		t.Errorf("print(json) = %q; want %q", b, want)
	}
}

// Both json outputs escape U+2028/U+2029 and replace invalid UTF-8, as
// encoding/json v1 did. A raw U+2028 would split an NDJSON event in consumers
// that treat it as a line break, and invalid UTF-8 would fail the command.
func TestJSONOutput_Strings(t *testing.T) {
	in := "a\u2028b\u2029c\xffd<&>ไทย"
	want := `"a\u2028b\u2029c` + "\ufffd" + `d<&>ไทย"`

	for name, print := range map[string]func(Runner) error{
		"print": func(rn Runner) error {
			return rn.print(authStatusItem{Account: in})
		},
		"event": func(rn Runner) error {
			return rn.printNotificationEvent(api.ChangeEventPayload{ResourceName: in})
		},
	} {
		t.Run(name, func(t *testing.T) {
			tmp, err := os.CreateTemp(t.TempDir(), "json")
			if err != nil {
				t.Fatal(err)
			}
			defer tmp.Close()

			if err := print(Runner{Output: tmp, OutputMode: "json"}); err != nil {
				t.Fatalf("print: %v", err)
			}
			b, err := os.ReadFile(tmp.Name())
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), want) {
				t.Errorf("output = %q; want it to contain %q", b, want)
			}
		})
	}
}
