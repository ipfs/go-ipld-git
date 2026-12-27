package ipldgit

import (
	"bufio"
	"bytes"
	"fmt"
	"io"

	"github.com/ipld/go-ipld-prime"
	cidlink "github.com/ipld/go-ipld-prime/linking/cid"
)

// DecodeTree fills a NodeAssembler (from `Type.Tree__Repr.NewBuilder()`) from a stream of bytes
func DecodeTree(na ipld.NodeAssembler, rd *bufio.Reader) error {
	return (Codec{}).decodeTree(na, rd)
}

func (f Codec) decodeTree(na ipld.NodeAssembler, rd *bufio.Reader) error {
	size, err := readNullTerminatedNumber(rd)
	if err != nil {
		return err
	}
	if size < 0 {
		return fmt.Errorf("invalid tree size: %d", size)
	}

	t := Type.Tree__Repr.NewBuilder()
	ma, err := t.BeginMap(-1)
	if err != nil {
		return err
	}
	// The reader may buffer the last bytes of the body before the last
	// entry is complete. Only finish when both sources are exhausted.
	body := &io.LimitedReader{R: rd, N: int64(size)}
	entries := bufio.NewReader(body)
	for body.N > 0 || entries.Buffered() > 0 {
		name, node, err := f.decodeTreeEntry(entries)
		if err != nil {
			if err == io.EOF {
				return io.ErrUnexpectedEOF
			}
			return err
		}
		ee, err := ma.AssembleEntry(name)
		if err != nil {
			return err
		}
		if err = ee.AssignNode(node); err != nil {
			return err
		}
	}
	if err := ma.Finish(); err != nil {
		return err
	}
	return na.AssignNode(t.Build())
}

// DecodeTreeEntry fills a NodeAssembler (from `Type.TreeEntry__Repr.NewBuilder()`) from a stream of bytes
func DecodeTreeEntry(rd *bufio.Reader) (string, ipld.Node, error) {
	return (Codec{}).decodeTreeEntry(rd)
}

func (f Codec) decodeTreeEntry(rd *bufio.Reader) (string, ipld.Node, error) {
	data, err := rd.ReadString(' ')
	if err != nil {
		return "", nil, err
	}
	data = data[:len(data)-1]

	name, err := rd.ReadString(0)
	if err != nil {
		return "", nil, err
	}
	name = name[:len(name)-1]

	sha := make([]byte, f.prefix().MhLength)
	_, err = io.ReadFull(rd, sha)
	if err != nil {
		return "", nil, err
	}

	c, err := f.shaToCid(sha)
	if err != nil {
		return "", nil, err
	}

	te := _TreeEntry{
		mode: _String{data},
		hash: _Link{cidlink.Link{Cid: c}},
	}
	return name, &te, nil
}

func (f Codec) encodeTree(n ipld.Node, w io.Writer) error {
	buf := new(bytes.Buffer)

	mi := n.MapIterator()
	for !mi.Done() {
		key, te, err := mi.Next()
		if err != nil {
			return err
		}
		name, err := key.AsString()
		if err != nil {
			return err
		}
		if err := f.encodeTreeEntry(name, te, buf); err != nil {
			return err
		}
	}
	cnt := buf.Len()
	if _, err := fmt.Fprintf(w, "tree %d\x00", cnt); err != nil {
		return err
	}

	_, err := buf.WriteTo(w)
	return err
}

func (f Codec) encodeTreeEntry(name string, n ipld.Node, w io.Writer) error {
	m, err := n.LookupByString("mode")
	if err != nil {
		return err
	}
	ms, err := m.AsString()
	if err != nil {
		return err
	}
	ha, err := n.LookupByString("hash")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s %s\x00", ms, name)
	if err != nil {
		return err
	}

	hal, err := ha.AsLink()
	if err != nil {
		return err
	}
	oid, err := f.objectID(hal)
	if err != nil {
		return err
	}
	_, err = w.Write(oid)
	if err != nil {
		return err
	}

	return nil
}
