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

// objectFormat is the width of the object IDs embedded in one Git object.
// The first link sets the width. Every subsequent link must agree.
type objectFormat int

func (f *objectFormat) check(size int) (uint64, error) {
	var code uint64
	switch size {
	case sha1.Size:
		code = mh.SHA1
	case sha256.Size:
		code = mh.SHA2_256
	default:
		return 0, fmt.Errorf("invalid Git object ID length %d", size)
	}
	if *f != 0 && int(*f) != size {
		return 0, fmt.Errorf("mixed Git object ID lengths %d and %d", *f, size)
	}
	*f = objectFormat(size)
	return code, nil
}

func (f *objectFormat) shaToCid(sha []byte) (cid.Cid, error) {
	code, err := f.check(len(sha))
	if err != nil {
		return cid.Undef, err
	}
	h, err := mh.Encode(sha, code)
	if err != nil {
		return cid.Undef, err
	}
	return cid.NewCidV1(cid.GitRaw, h), nil
}

func (f *objectFormat) objectID(l ipld.Link) ([]byte, error) {
	cl, ok := l.(cidlink.Link)
	if !ok || !cl.Cid.Defined() || cl.Cid.Type() != cid.GitRaw {
		return nil, fmt.Errorf("expected a git-raw CID link")
	}
	h, err := mh.Decode(cl.Cid.Hash())
	if err != nil {
		return nil, err
	}
	code, err := f.check(len(h.Digest))
	if err != nil {
		return nil, err
	}
	if h.Code != code {
		return nil, fmt.Errorf("invalid multihash %#x for %d-byte Git object ID", h.Code, len(h.Digest))
	}
	return h.Digest, nil
}
