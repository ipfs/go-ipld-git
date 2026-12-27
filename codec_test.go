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
	"github.com/ipld/go-ipld-prime/multicodec"
	mh "github.com/multiformats/go-multihash"
)

const localGitSHA256 = 0x300001 // Test registry only.

func TestGitCodecDispatch(t *testing.T) {
	sha256Codec, err := NewSHA256Codec(localGitSHA256)
	if err != nil {
		t.Fatal(err)
	}
	var registry multicodec.Registry
	registry.RegisterEncoder(cid.GitRaw, Encode)
	registry.RegisterDecoder(cid.GitRaw, Decode)
	registry.RegisterEncoder(localGitSHA256, sha256Codec.Encode)
	registry.RegisterDecoder(localGitSHA256, sha256Codec.Decode)
	ls := cidlink.LinkSystemUsingMulticodecRegistry(registry)

	blob := []byte("blob 6\x00hello\n")
	short := sha1.Sum(blob)
	long := sha256.Sum256(blob)
	for _, tc := range []struct {
		name string
		code uint64
		hash uint64
		id   []byte
	}{
		{"sha1", cid.GitRaw, mh.SHA1, short[:]},
		{"sha256", localGitSHA256, mh.SHA2_256, long[:]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := "100644 hello\x00" + string(tc.id)
			raw := fmt.Sprintf("tree %d\x00%s", len(body), body)
			// Both enclosing blocks use SHA2-256. Only the codec selects
			// the width of the object IDs stored inside the tree.
			p := cid.Prefix{Version: 1, Codec: tc.code, MhType: mh.SHA2_256, MhLength: -1}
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
			want, err := (cid.Prefix{Version: 1, Codec: tc.code, MhType: tc.hash, MhLength: -1}).Sum(blob)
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
	f, err := NewSHA256Codec(localGitSHA256)
	if err != nil {
		t.Fatal(err)
	}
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
			n, err := f.ParseObject(strings.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			nb := tc.proto.NewBuilder()
			if err := f.Decode(nb, strings.NewReader(raw)); err != nil {
				t.Fatal(err)
			}
			for _, node := range []ipld.Node{n, nb.Build()} {
				var buf bytes.Buffer
				if err := f.Encode(node, &buf); err != nil {
					t.Fatal(err)
				}
				if buf.String() != raw {
					t.Fatalf("got %q, want %q", buf.String(), raw)
				}
				if tc.kind != "blob" && Encode(node, io.Discard) == nil {
					t.Fatal("SHA-1 encoder accepted SHA-256 links")
				}
			}
		})
	}
}

func TestWrongGitFormat(t *testing.T) {
	if _, err := NewSHA256Codec(cid.GitRaw); err == nil {
		t.Fatal("accepted git-raw as a SHA-256 codec")
	}
	f, err := NewSHA256Codec(localGitSHA256)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		"tree 29\x00100644 a\x00" + strings.Repeat("x", 20),
		"commit 46\x00tree " + strings.Repeat("a", 40) + "\n",
		"tag 48\x00object " + strings.Repeat("a", 40) + "\n",
	} {
		if _, err := f.ParseObject(strings.NewReader(raw)); err == nil {
			t.Errorf("accepted short object ID in %q", raw)
		}
	}
	for _, p := range []cid.Prefix{
		{Version: 1, Codec: localGitSHA256, MhType: mh.SHA1, MhLength: -1},
		{Version: 1, Codec: localGitSHA256, MhType: mh.SHA2_256, MhLength: 20},
		{Version: 1, Codec: cid.GitRaw, MhType: mh.SHA2_256, MhLength: -1},
	} {
		c, err := p.Sum([]byte("blob 0\x00"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.objectID(cidlink.Link{Cid: c}); err == nil {
			t.Errorf("accepted incompatible link %s", c)
		}
	}
}

// TestAmbiguousTree uses one payload accepted by Git in both formats.
// The entries are gitlinks, so the commits live outside the superproject.
// With either object format, ls-tree | mktree preserves the tree ID and
// git fsck --strict accepts the tree. Only the entry boundaries differ.
func TestAmbiguousTree(t *testing.T) {
	header := func(name string) string { return "160000 " + name + "\x00" }
	raw := "tree 87\x00" + header("a") + strings.Repeat("X", 20) +
		header("b") + "YYY" + header("c12345") + "ZZZ" +
		header("d") + strings.Repeat("W", 20)

	git256, err := NewSHA256Codec(localGitSHA256)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		codec Codec
		names []string
	}{
		{Codec{}, []string{"a", "b", "d"}},
		{git256, []string{"a", "c12345"}},
	} {
		tree, err := tc.codec.ParseObject(strings.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if tree.Length() != int64(len(tc.names)) {
			t.Fatalf("got %d entries, want %v", tree.Length(), tc.names)
		}
		for _, name := range tc.names {
			if _, err := tree.LookupByString(name); err != nil {
				t.Fatalf("missing %q: %v", name, err)
			}
		}
		var buf bytes.Buffer
		if err := tc.codec.Encode(tree, &buf); err != nil {
			t.Fatal(err)
		}
		if buf.String() != raw {
			t.Fatalf("round trip changed tree with names %v", tc.names)
		}
	}
}
