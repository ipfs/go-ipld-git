package ipldgit

import (
	"crypto/sha1"
	"crypto/sha256"
	"fmt"

	"github.com/ipfs/go-cid"
	"github.com/ipld/go-ipld-prime"
	cidlink "github.com/ipld/go-ipld-prime/linking/cid"
	mh "github.com/multiformats/go-multihash"
)

// Codec binds a Git object format to the multicodec used for its links.
// The zero value implements git-raw (SHA-1), like the package functions.
type Codec struct {
	sha256Code uint64
}

// NewSHA256Codec returns a codec for Git SHA-256 repositories. Use a distinct
// local multicodec in the private-use range until a public code is assigned.
// This does not register anything in the global IPLD registry.
func NewSHA256Codec(code uint64) (Codec, error) {
	if code < 0x300000 || code > 0x3fffff {
		return Codec{}, fmt.Errorf("expected a private-use multicodec for Git SHA-256, got %#x", code)
	}
	return Codec{sha256Code: code}, nil
}

func (f Codec) prefix() cid.Prefix {
	if f.sha256Code != 0 {
		return cid.Prefix{Version: 1, Codec: f.sha256Code, MhType: mh.SHA2_256, MhLength: sha256.Size}
	}
	return cid.Prefix{Version: 1, Codec: cid.GitRaw, MhType: mh.SHA1, MhLength: sha1.Size}
}

func (f Codec) shaToCid(sha []byte) (cid.Cid, error) {
	p := f.prefix()
	if len(sha) != p.MhLength {
		return cid.Undef, fmt.Errorf("invalid git sha of %d bytes, expected %d", len(sha), p.MhLength)
	}
	h, err := mh.Encode(sha, p.MhType)
	if err != nil {
		return cid.Undef, err
	}
	return cid.NewCidV1(p.Codec, h), nil
}

func (f Codec) objectID(l ipld.Link) ([]byte, error) {
	cl, ok := l.(cidlink.Link)
	if !ok || !cl.Cid.Defined() {
		return nil, fmt.Errorf("expected a Git CID link, got %T", l)
	}
	p := f.prefix()
	if cl.Cid.Type() != p.Codec {
		return nil, fmt.Errorf("unexpected Git link codec %#x, expected %#x", cl.Cid.Type(), p.Codec)
	}
	h, err := mh.Decode(cl.Cid.Hash())
	if err != nil {
		return nil, err
	}
	if h.Code != p.MhType || len(h.Digest) != p.MhLength {
		return nil, fmt.Errorf("expected Git multihash %#x with %d bytes, got %#x with %d", p.MhType, p.MhLength, h.Code, len(h.Digest))
	}
	return h.Digest, nil
}
