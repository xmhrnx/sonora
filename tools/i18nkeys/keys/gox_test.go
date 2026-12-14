package keys

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestViewKeys(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	files := map[string]string{
		"controller.go": "package demo\nvar title = tr.Msg(\"Settings\")",
		"view.gox": `package demo
func view() giode.Element {
	// tr.T("comment")
	ignore := "tr.Msg(\"string\")"
	tr.Bind(func(s string) { label(s) }, "Set" + "tings")
	return <stack>
		<text>{tr.N("{n} files", len(files))}</text>
		<text>{tr.T(("First " + "line"), "key", tr.T("Inner"))}</text>
		<text>{tr.T(dynamic)}</text>
	</stack>
}`,
		"view_test.gox": "tr.T(\"test fixture\")",
		"test_test.go":  "tr.T(\"test fixture\")",
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got := map[Key]int{}
	err := goKeys(root, root, func(text, where string, plural bool) {
		got[Key{Text: text, Where: where, Plural: plural}]++
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[Key]int{
		{Text: "Settings", Where: "controller.go"}:           1,
		{Text: "Settings", Where: "view.gox"}:                1,
		{Text: "{n} files", Where: "view.gox", Plural: true}: 1,
		{Text: "Inner", Where: "view.gox"}:                   1,
		{Text: "First line", Where: "view.gox"}:              1,
	}
	if !maps.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
