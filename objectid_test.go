package ipldgit

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/ipfs/go-cid"
	"github.com/ipld/go-ipld-prime"
	cidlink "github.com/ipld/go-ipld-prime/linking/cid"
	mh "github.com/multiformats/go-multihash"
)

func TestGitRawTreeLinks(t *testing.T) {
	ls := cidlink.DefaultLinkSystem()
	blob := []byte("blob 6\x00hello\n")
	short := sha1.Sum(blob)
	long := sha256.Sum256(blob)
	for _, tc := range []struct {
		name string
		hash uint64
		id   []byte
	}{
		{"sha1", mh.SHA1, short[:]},
		{"sha256", mh.SHA2_256, long[:]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := "100644 hello\x00" + string(tc.id)
			raw := fmt.Sprintf("tree %d\x00%s", len(body), body)
			// Both enclosing blocks use the same codec and multihash.
			p := cid.Prefix{Version: 1, Codec: cid.GitRaw, MhType: mh.SHA2_256, MhLength: -1}
			root, err := p.Sum([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			decode, err := ls.DecoderChooser(cidlink.Link{Cid: root})
			if err != nil {
				t.Fatal(err)
			}
			nb := Type.Tree.NewBuilder()
			if err := decode(nb, strings.NewReader(raw)); err != nil {
				t.Fatal(err)
			}
			tree := nb.Build()
			entry, err := tree.LookupByString("hello")
			if err != nil {
				t.Fatal(err)
			}
			hash, err := entry.LookupByString("hash")
			if err != nil {
				t.Fatal(err)
			}
			got, err := hash.AsLink()
			if err != nil {
				t.Fatal(err)
			}
			want, err := (cid.Prefix{Version: 1, Codec: cid.GitRaw, MhType: tc.hash, MhLength: -1}).Sum(blob)
			if err != nil || got != (cidlink.Link{Cid: want}) {
				t.Fatalf("blob link = %v, want %v (err %v)", got, want, err)
			}
			encoded, err := ls.ComputeLink(cidlink.LinkPrototype{Prefix: p}, tree)
			if err != nil || encoded != (cidlink.Link{Cid: root}) {
				t.Fatalf("encoded tree = %v, want %v (err %v)", encoded, root, err)
			}
		})
	}
}

func TestSHA256Objects(t *testing.T) {
	id := strings.Repeat("ab", 32)
	parent := strings.Repeat("cd", 32)
	person := "Test User <test@example.org> 1700000000 +0000"
	commit := "tree " + id + "\nparent " + parent + "\nauthor " + person + "\ncommitter " + person + "\n"
	for _, tc := range []struct {
		kind  string
		body  string
		proto ipld.NodePrototype
	}{
		{"blob", "hello\n", Type.Blob},
		{"tree", "100644 a\x00" + strings.Repeat("x", 32) + "100644 b\x00" + strings.Repeat("y", 32), Type.Tree},
		{"commit", commit + "\nmessage\n", Type.Commit},
		{"commit", commit + "mergetag object " + parent + "\n type commit\n tag v1\n tagger " + person + "\n \n message\n\nmerge\n", Type.Commit},
		{"tag", "object " + id + "\ntype commit\ntag v1\ntagger " + person + "\n\nmessage\n", Type.Tag},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			raw := fmt.Sprintf("%s %d\x00%s", tc.kind, len(tc.body), tc.body)
			n, err := ParseObject(strings.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			nb := tc.proto.NewBuilder()
			if err := Decode(nb, strings.NewReader(raw)); err != nil {
				t.Fatal(err)
			}
			for _, node := range []ipld.Node{n, nb.Build()} {
				var buf bytes.Buffer
				if err := Encode(node, &buf); err != nil {
					t.Fatal(err)
				}
				if buf.String() != raw {
					t.Fatalf("got %q, want %q", buf.String(), raw)
				}
			}
		})
	}
}

func TestInvalidGitIDs(t *testing.T) {
	short := strings.Repeat("a", 40)
	long := strings.Repeat("b", 64)
	for _, body := range []string{
		"tree " + short + "\nparent " + long + "\n",
		"tree " + long + "\nmergetag object " + short + "\n",
		"tree " + long[:62] + "\n",
	} {
		raw := fmt.Sprintf("commit %d\x00%s", len(body), body)
		if _, err := ParseObject(strings.NewReader(raw)); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	body := "100644 a\x00" + strings.Repeat("a", 20) + "100644 b\x00" + strings.Repeat("b", 20)
	n, err := ParseObject(strings.NewReader(fmt.Sprintf("tree %d\x00%s", len(body), body)))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []cid.Prefix{
		{Version: 1, Codec: cid.GitRaw, MhType: mh.SHA2_256, MhLength: -1}, // Mixed widths.
		{Version: 1, Codec: cid.GitRaw, MhType: mh.SHA2_256, MhLength: 20},
		{Version: 1, Codec: cid.Raw, MhType: mh.SHA1, MhLength: -1},
	} {
		c, err := p.Sum([]byte("blob 0\x00"))
		if err != nil {
			t.Fatal(err)
		}
		n.(Tree).t[1].v.hash.x = cidlink.Link{Cid: c}
		if err := Encode(n, io.Discard); err == nil {
			t.Errorf("accepted incompatible link %s", c)
		}
	}
}
