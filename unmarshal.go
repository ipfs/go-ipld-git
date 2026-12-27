package ipldgit

import (
	"bufio"
	"fmt"
	"io"

	"github.com/ipld/go-ipld-prime"
)

// Decode reads from a reader to fill a NodeAssembler
func Decode(na ipld.NodeAssembler, r io.Reader) error {
	return (Codec{}).Decode(na, r)
}

// Decode fills na using the selected Git object format.
func (f Codec) Decode(na ipld.NodeAssembler, r io.Reader) error {
	rd := bufio.NewReader(r)

	typ, err := rd.ReadString(' ')
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	if err != nil {
		return err
	}
	typ = typ[:len(typ)-1]

	switch typ {
	case "tree":
		return f.decodeTree(na, rd)
	case "commit":
		return f.decodeCommit(na, rd)
	case "blob":
		return DecodeBlob(na, rd)
	case "tag":
		return f.decodeTag(na, rd)
	default:
		return fmt.Errorf("unrecognized object type: %q", typ)
	}
}

// ParseObject produces an ipld.Node from a stream / binary represnetation.
func ParseObject(r io.Reader) (ipld.Node, error) {
	return (Codec{}).ParseObject(r)
}

// ParseObject decodes a typed Git object using the selected object format.
func (f Codec) ParseObject(r io.Reader) (ipld.Node, error) {
	rd := bufio.NewReader(r)

	typ, err := rd.ReadString(' ')
	if err == io.EOF {
		return nil, io.ErrUnexpectedEOF
	}
	if err != nil {
		return nil, err
	}
	typ = typ[:len(typ)-1]

	var na ipld.NodeBuilder
	var decode func(ipld.NodeAssembler, *bufio.Reader) error
	switch typ {
	case "tree":
		na = Type.Tree.NewBuilder()
		decode = f.decodeTree
	case "commit":
		na = Type.Commit.NewBuilder()
		decode = f.decodeCommit
	case "blob":
		na = Type.Blob.NewBuilder()
		decode = DecodeBlob
	case "tag":
		na = Type.Tag.NewBuilder()
		decode = f.decodeTag
	default:
		return nil, fmt.Errorf("unrecognized object type: %q", typ)
	}
	// fmt.Printf("type %s\n", typ)

	if err := decode(na, rd); err != nil {
		return nil, err
	}
	return na.Build(), nil
}
