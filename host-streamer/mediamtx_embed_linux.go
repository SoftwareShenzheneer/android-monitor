//go:build linux

package main

import _ "embed"

//go:embed embed/mediamtx-linux-amd64
var mediamtxBinary []byte

const mediamtxExeName = "mediamtx"
