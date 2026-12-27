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

### Git object formats

The package functions and the global `git-raw` registration use SHA-1 Git
object IDs. For a SHA-256 repository, select the format at import time with
`git rev-parse --show-object-format=storage` or use the negotiated Git
protocol format. A binary tree has no field specifying its object ID width.
The enclosing block's multihash can be independent of Git's object IDs.

For local experiments, configure an application registry with both codecs.
The example uses `github.com/ipfs/go-cid`, the `multicodec` package from
`go-ipld-prime` and its `linking/cid` package imported as `cidlink`.

```go
const localGitSHA256 = 0x300001 // Private example only.
git256, err := ipldgit.NewSHA256Codec(localGitSHA256)
if err != nil {
    return err
}
var registry multicodec.Registry
registry.RegisterEncoder(cid.GitRaw, ipldgit.Encode)
registry.RegisterDecoder(cid.GitRaw, ipldgit.Decode)
registry.RegisterEncoder(localGitSHA256, git256.Encode)
registry.RegisterDecoder(localGitSHA256, git256.Decode)
ls := cidlink.LinkSystemUsingMulticodecRegistry(registry)
```

The SHA-256 codec creates links with the selected code and a full SHA2-256
multihash. Both encoders check the codec, hash function and digest length of
embedded links. For a direct typed decode use `git256.ParseObject(r)`.

All participants must agree on the same [private-use code](https://github.com/multiformats/multicodec#private-use-area).
There is no public assignment for this example. Do not publish these CIDs
as interoperable identifiers.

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
