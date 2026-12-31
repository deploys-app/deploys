package runner

import (
	"os"
	"testing"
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
