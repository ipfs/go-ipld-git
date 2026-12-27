package ipldgit

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	basicnode "github.com/ipld/go-ipld-prime/node/basic"
)

func TestIncompleteTree(t *testing.T) {
	body := "100644 hello\x00" + strings.Repeat("x", 20)
	for _, test := range []struct {
		name string
		raw  string
	}{
		{"TrailingBytes", "tree 36\x00" + body + "100"},
		{"NegativeSize", "tree -1\x00"},
		{"MissingBody", "tree 1\x00"},
		{"PartialMode", "tree 3\x00100"},
		{"PartialName", "tree 9\x00100644 he"},
		{"MissingID", "tree 13\x00100644 hello\x00"},
		{"PartialID", "tree 14\x00100644 hello\x00x"},
		{"ShortBody", "tree 34\x00" + body},
		{"ShortFrame", "tree 32\x00" + body},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ParseObject(strings.NewReader(test.raw)); err == nil {
				t.Error("ParseObject accepted incomplete tree")
			}
			nb := basicnode.Prototype.Any.NewBuilder()
			if err := Decode(nb, strings.NewReader(test.raw)); err == nil {
				t.Error("Decode accepted incomplete tree")
			}
		})
	}
}

func TestTreeBoundary(t *testing.T) {
	oid := sha1.Sum([]byte("blob 6\x00hello\n"))
	entry := "100644 hello\x00" + string(oid[:])
	for _, body := range []string{"", entry, entry + "100644 world\x00" + string(oid[:])} {
		raw := fmt.Sprintf("tree %d\x00%s", len(body), body)
		const next = "blob 1\x00x"
		rd := bufio.NewReader(strings.NewReader(raw + next))
		n, err := ParseObject(rd)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := Encode(n, &buf); err != nil {
			t.Fatal(err)
		}
		if buf.String() != raw {
			t.Fatalf("round trip got %q, want %q", buf.String(), raw)
		}
		if rest, err := io.ReadAll(rd); err != nil || string(rest) != next {
			t.Fatalf("remaining bytes = %q, %v, want %q", rest, err, next)
		}
	}
}

// Git accepts these gitlinks as a,b,d in SHA-1 and a,c12345 in SHA-256.
// Both parses use every byte. Neither interpretation can be preferred.
func TestAmbiguousTree(t *testing.T) {
	header := func(name string) string { return "160000 " + name + "\x00" }
	body := header("a") + strings.Repeat("X", 20) +
		header("b") + "YYY" + header("c12345") + "ZZZ" +
		header("d") + strings.Repeat("W", 20)
	raw := "tree 87\x00" + body
	if _, err := ParseObject(strings.NewReader(raw)); !errors.Is(err, ErrAmbiguousTree) {
		t.Fatalf("ParseObject: %v", err)
	}
	nb := Type.Tree.NewBuilder()
	if err := Decode(nb, strings.NewReader(raw)); !errors.Is(err, ErrAmbiguousTree) {
		t.Fatalf("Decode: %v", err)
	}
	// A failed attempt must leave the caller's builder untouched.
	if err := Decode(nb, strings.NewReader("tree 0\x00")); err != nil {
		t.Fatal(err)
	}
	for _, width := range []objectFormat{20, 32} {
		tree, err := parseTree([]byte(body), width)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := Encode(tree, &buf); !errors.Is(err, ErrAmbiguousTree) || buf.Len() != 0 {
			t.Fatalf("Encode width %d wrote %d bytes, err %v", width, buf.Len(), err)
		}
	}

	// Change only the apparent mode inside the second SHA-1 ID. Both
	// widths still consume the body, but only SHA-1 has canonical modes.
	raw = strings.Replace(raw, "160000 c12345", "999999 c12345", 1)
	tree, err := ParseObject(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if tree.Length() != 3 {
		t.Fatalf("got %d entries, want 3", tree.Length())
	}
}

func TestTreeModes(t *testing.T) {
	for _, width := range []int{20, 32} {
		oid := strings.Repeat("x", width)
		for _, mode := range []string{"40000", "100644", "100755", "120000", "160000"} {
			body := mode + " a\x00" + oid
			raw := fmt.Sprintf("tree %d\x00%s", len(body), body)
			n, err := ParseObject(strings.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			if err := Encode(n, &buf); err != nil || buf.String() != raw {
				t.Fatalf("mode %s, width %d: got %q, err %v", mode, width, buf.String(), err)
			}
			n.(Tree).t[0].v.mode.x = "100777"
			if err := Encode(n, io.Discard); err == nil {
				t.Fatal("encoded invalid mode")
			}
		}
		for _, head := range []string{" a", "040000 a", "100664 a", "100777 a", "bogus a",
			"100644 ", "100644 .", "100644 ..", "100644 a/b"} {
			body := head + "\x00" + oid
			if _, err := ParseObject(strings.NewReader(fmt.Sprintf("tree %d\x00%s", len(body), body))); err == nil {
				t.Errorf("accepted invalid entry %q with width %d", head, width)
			}
		}
	}
}

func TestTreeOrder(t *testing.T) {
	entry := func(head string) string { return head + "\x00" + strings.Repeat("x", 20) }
	file, dir := entry("100644 a.c"), entry("40000 a")
	for _, body := range []string{dir + file, file + file, entry("100644 a") + file + dir} {
		if _, err := ParseObject(strings.NewReader(fmt.Sprintf("tree %d\x00%s", len(body), body))); err == nil {
			t.Errorf("accepted duplicate or unsorted entries in %q", body)
		}
	}
	body := file + dir
	if _, err := ParseObject(strings.NewReader(fmt.Sprintf("tree %d\x00%s", len(body), body))); err != nil {
		t.Fatal(err)
	}
}
