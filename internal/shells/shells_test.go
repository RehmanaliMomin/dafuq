package shells

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// testdata/shlex_python.json holds outputs of CPython's shlex.split/quote.
func TestShlexMatchesPython(t *testing.T) {
	raw, err := os.ReadFile("testdata/shlex_python.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Split [][2]any    `json:"split"`
		Quote [][2]string `json:"quote"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	for _, c := range data.Split {
		in := c[0].(string)
		got, err := ShlexSplit(in)
		if s, ok := c[1].(string); ok && s == "ERR" {
			if err == nil {
				t.Errorf("%q: expected error, got %q", in, got)
			}
			continue
		}
		var want []string
		for _, x := range c[1].([]any) {
			want = append(want, x.(string))
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q (%v) want %q", in, got, err, want)
		}
	}
	for _, q := range data.Quote {
		if got := Quote(q[0]); got != q[1] {
			t.Errorf("Quote(%q) = %q want %q", q[0], got, q[1])
		}
	}
}

func TestSplitCommandKeepsEscapedSpaces(t *testing.T) {
	if got := SplitCommand(`ls my\ file "a b"`); !reflect.DeepEqual(got, []string{"ls", `my\ file`, "a b"}) {
		t.Fatalf("%q", got)
	}
	if got := SplitCommand(`echo "unterminated`); !reflect.DeepEqual(got, []string{"echo", `"unterminated`}) {
		t.Fatalf("fallback: %q", got)
	}
}

func TestJoins(t *testing.T) {
	if (Fish{}).And("a", "b") != "a; and b" || (Generic{}).Or("a", "b") != "a || b" || (PowerShell{}).And("a", "b") != "(a) -and (b)" {
		t.Fatal("joins")
	}
}

func TestParentShell(t *testing.T) {
	tree := map[int]struct {
		ppid int
		comm string
	}{
		100: {90, "dafuq"},
		90:  {80, "/opt/homebrew/bin/fish"},
		80:  {1, "-zsh"},
		50:  {40, "sh"},
		40:  {1, "-zsh"},
		30:  {20, "go"},
		20:  {10, "node"},
		10:  {5, "launchd"},
		5:   {1, "init"},
	}
	info := func(pid int) (int, string, bool) {
		p, ok := tree[pid]
		return p.ppid, p.comm, ok
	}
	cases := map[int]string{
		100: "fish", // nearest shell wins over the login shell
		50:  "zsh",  // sh -c wrappers are skipped
		30:  "",     // no shell within 4 ancestors
		999: "",     // process info unavailable
	}
	for pid, want := range cases {
		if got := ParentShell(pid, info); got != want {
			t.Errorf("ParentShell(%d) = %q, want %q", pid, got, want)
		}
	}
}
