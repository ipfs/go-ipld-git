package ipldgit

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"testing"

	basicnode "github.com/ipld/go-ipld-prime/node/basic"
)

func TestIncompleteTree(t *testing.T) {
	// A Git SHA-256 tree leaves 12 bytes after a SHA-1 decoder reads the
	// first object ID. They must not disappear as an unfinished next mode.
	oid := sha256.Sum256([]byte("blob 6\x00hello\n"))
	body := "100644 hello\x00" + string(oid[:])
	for _, test := range []struct {
		name string
		raw  string
	}{
		{"LongObjectID", fmt.Sprintf("tree %d\x00%s", len(body), body)},
		{"NegativeSize", "tree -1\x00"},
		{"MissingBody", "tree 1\x00"},
		{"PartialMode", "tree 3\x00100"},
		{"PartialName", "tree 9\x00100644 he"},
		{"MissingID", "tree 13\x00100644 hello\x00"},
		{"PartialID", "tree 14\x00100644 hello\x00x"},
		{"ShortBody", "tree 34\x00" + body[:33]},
		{"ShortFrame", "tree 32\x00" + body[:33]},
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
