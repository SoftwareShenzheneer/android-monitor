//go:build windows

package main

import _ "embed"

//go:embed embed/mediamtx-windows-amd64.exe
var mediamtxBinary []byte

const mediamtxExeName = "mediamtx.exe"
