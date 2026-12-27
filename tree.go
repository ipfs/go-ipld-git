package ipldgit

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ipld/go-ipld-prime"
	cidlink "github.com/ipld/go-ipld-prime/linking/cid"
)

// ErrAmbiguousTree means a nonempty tree has two valid sets of links.
var ErrAmbiguousTree = errors.New("ambiguous Git tree: valid with both SHA-1 and SHA-256 object IDs")

// DecodeTree reads one size-prefixed Git tree. Binary IDs have no width marker.
func DecodeTree(na ipld.NodeAssembler, rd *bufio.Reader) error {
	size, err := readNullTerminatedNumber(rd)
	if err != nil {
		return err
	}
	if size < 0 {
		return fmt.Errorf("invalid tree size: %d", size)
	}
	// Buffer only the declared frame so we can try both widths without
	// seeking, reading into another object or modifying the caller's builder.
	body, err := io.ReadAll(io.LimitReader(rd, int64(size)))
	if err != nil {
		return err
	}
	if len(body) != size {
		return io.ErrUnexpectedEOF
	}
	short, shortErr := parseTree(body, sha1.Size)
	if size == 0 {
		// Both formats represent the same empty map.
		if shortErr != nil {
			return shortErr
		}
		return na.AssignNode(short)
	}
	long, longErr := parseTree(body, sha256.Size)
	switch {
	case shortErr == nil && longErr == nil:
		return ErrAmbiguousTree
	case shortErr == nil:
		return na.AssignNode(short)
	case longErr == nil:
		return na.AssignNode(long)
	default:
		return fmt.Errorf("invalid Git tree (SHA-1: %w, SHA-256: %w)", shortErr, longErr)
	}
}

func parseTree(body []byte, width objectFormat) (ipld.Node, error) {
	t := Type.Tree__Repr.NewBuilder()
	ma, err := t.BeginMap(-1)
	if err != nil {
		return nil, err
	}
	src := bytes.NewReader(body)
	rd := bufio.NewReader(src)
	var prev string
	for src.Len() > 0 || rd.Buffered() > 0 {
		name, node, err := decodeTreeEntry(rd, width)
		if err == io.EOF {
			return nil, io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, err
		}
		key := treeSortKey(name, node.mode.x)
		if key <= prev {
			return nil, errors.New("out-of-order Git tree entries")
		}
		prev = key
		ee, err := ma.AssembleEntry(name)
		if err != nil {
			return nil, err
		}
		if err = ee.AssignNode(node); err != nil {
			return nil, err
		}
	}
	if err := ma.Finish(); err != nil {
		return nil, err
	}
	return t.Build(), nil
}

// Git compares a directory as though its name ended in a slash.
func treeSortKey(name, mode string) string {
	if mode == "40000" {
		return name + "/"
	}
	return name
}

func validateTreeEntry(mode, name string) error {
	switch mode {
	case "40000", "100644", "100755", "120000", "160000":
	default:
		return errors.New("invalid Git tree mode")
	}
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\x00") {
		return errors.New("invalid Git tree entry name")
	}
	return nil
}

// DecodeTreeEntry reads a single SHA-1 entry for compatibility. Use DecodeTree
// to determine the object ID width from a complete tree.
func DecodeTreeEntry(rd *bufio.Reader) (string, ipld.Node, error) {
	name, entry, err := decodeTreeEntry(rd, sha1.Size)
	if err != nil {
		return "", nil, err
	}
	return name, entry, nil
}

func decodeTreeEntry(rd *bufio.Reader, width objectFormat) (string, TreeEntry, error) {
	mode, err := rd.ReadString(' ')
	if err != nil {
		return "", nil, err
	}
	mode = mode[:len(mode)-1]
	name, err := rd.ReadString(0)
	if err != nil {
		return "", nil, err
	}
	name = name[:len(name)-1]
	if err := validateTreeEntry(mode, name); err != nil {
		return "", nil, err
	}
	oid := make([]byte, width)
	if _, err := io.ReadFull(rd, oid); err != nil {
		return "", nil, err
	}
	c, err := width.shaToCid(oid)
	if err != nil {
		return "", nil, err
	}
	return name, &_TreeEntry{
		mode: _String{mode},
		hash: _Link{cidlink.Link{Cid: c}},
	}, nil
}

func encodeTree(n ipld.Node, w io.Writer) error {
	buf := new(bytes.Buffer)
	var width objectFormat
	var prev string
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
		m, err := te.LookupByString("mode")
		if err != nil {
			return err
		}
		mode, err := m.AsString()
		if err != nil {
			return err
		}
		if err := validateTreeEntry(mode, name); err != nil {
			return err
		}
		order := treeSortKey(name, mode)
		if order <= prev {
			return errors.New("out-of-order Git tree entries")
		}
		prev = order
		hash, err := te.LookupByString("hash")
		if err != nil {
			return err
		}
		link, err := hash.AsLink()
		if err != nil {
			return err
		}
		oid, err := width.objectID(link)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s %s\x00", mode, name)
		buf.Write(oid)
	}

	// Do not emit a tree the decoder would refuse to read.
	if buf.Len() > 0 {
		other := objectFormat(sha1.Size)
		if width == sha1.Size {
			other = sha256.Size
		}
		if _, err := parseTree(buf.Bytes(), other); err == nil {
			return ErrAmbiguousTree
		}
	}
	if _, err := fmt.Fprintf(w, "tree %d\x00", buf.Len()); err != nil {
		return err
	}
	_, err := buf.WriteTo(w)
	return err
}
