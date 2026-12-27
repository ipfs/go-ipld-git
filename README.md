Git ipld format
==================

[![](https://img.shields.io/badge/project-IPFS-blue.svg?style=flat-square)](http://ipfs.io/)
[![Build Status](https://img.shields.io/github/actions/workflow/status/ipfs/go-ipld-git/go-test.yml?branch=master)](https://github.com/ipfs/go-ipld-git/actions)
[![GoDoc](https://pkg.go.dev/badge/github.com/ipfs/go-ipld-git)](https://pkg.go.dev/github.com/ipfs/go-ipld-git)

> An IPLD codec for git objects allowing path traversals across the git graph.

## Table of Contents

- [Install](#install)
- [About](#about)
- [Contribute](#contribute)
- [License](#license)

## Install

```sh
go get github.com/ipfs/go-ipld-git
```

## About

This is an IPLD codec which handles git objects. Objects are transformed
into IPLD graph as detailed below. Objects are demonstrated here using both
[IPLD Schemas](https://ipld.io/docs/schemas/) and example JSON forms.

### Git object IDs

The `git-raw` codec handles SHA-1 and SHA-256 Git object IDs. Each link uses
`git-raw` with the full SHA-1 or SHA2-256 digest. The enclosing block's
multihash is independent of the format of its embedded links.

Commit and tag references have 40 or 64 hexadecimal digits. References within
one object must agree on the width. Blobs and empty trees have no references.

Binary trees have no width marker. The decoder buffers the declared tree
body and tries both 20-byte and 32-byte IDs. Each interpretation must consume
the entire body, with unique names in Git order and canonical on-disk modes
(`40000`, `100644`, `100755`, `120000` or `160000`). Historical noncanonical
modes such as `100664` are rejected.

If both interpretations succeed for a nonempty tree, decoding and encoding
return `ErrAmbiguousTree`. Use `errors.Is(err, ipldgit.ErrAmbiguousTree)`
to handle this case. When reading raw Git data, use `DecodeTree` for whole
trees. The single-entry helper `DecodeTreeEntry` assumes SHA-1.

### Commit

```ipldsch
type GpgSig string

type PersonInfo struct {
  date String
  timezone String
  email String
  name String
}

type Commit struct {
  tree &Tree # see "Tree" section below
  parents [&Commit]
  message String
  author optional PersonInfo
  committer optional PersonInfo
  encoding optional String
  signature optional GpgSig
  mergetag [Tag]
  other [String]
}
```

As JSON, real data would look something like:

```json
{
  "author": {
    "date": "1503667703",
    "timezone": "+0200",
    "email": "author@mail",
    "name": "Author Name"
  },
  "committer": {
    "date": "1503667703",
    "timezone": "+0200",
    "email": "author@mail",
    "name": "Author Name"
  },
  "message": "Commit Message\n",
  "parents": [
    <LINK>, <LINK>, ...
  ],
  "tree": <LINK>
}
```

### Tag

```ipldsch
type Tag struct {
  object &Any
  type String
  tag String
  tagger PersonInfo
  message String
}
```

As JSON, real data would look something like:

```json
{
  "message": "message\n",
  "object": {
    "/": "baf4bcfg3mbz3yj3njqyr3ifdaqyfv3prei6h6bq"
  },
  "tag": "tagname",
  "tagger": {
    "date": "1503667703 +0200",
    "email": "author@mail",
    "name": "Author Name"
  },
  "type": "commit"
}
```

### Tree

```ipldsch
type Tree {String:TreeEntry}

type TreeEntry struct {
  mode String
  hash &Any
}
```

As JSON, real data would look something like:

```json
{
  "file.name": {
    "mode": "100664",
    "hash": <LINK>
  },
  "directoryname": {
    "mode": "40000",
    "hash": <LINK>
  },
  ...
}
```

### Blob

```ipldsch
type Blob bytes
```

As JSON, real data would look something like:

```json
"<base64 of 'blob <size>\0<data>'>"
```

## Lead Maintainers

* [Will Scott](https://github.com/willscott)
* [Rod Vagg](https://github.com/rvagg)

## Contribute

PRs are welcome!

Small note: If editing the Readme, please conform to the [standard-readme](https://github.com/RichardLitt/standard-readme) specification.

## License

MIT © Jeromy Johnson
