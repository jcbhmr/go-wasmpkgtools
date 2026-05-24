package windows_amd64

import _ "embed"

//go:generate curl --location --output ./wkg.exe https://github.com/bytecodealliance/wasm-pkg-tools/releases/download/v0.15.0/wkg-x86_64-pc-windows-gnu
//go:embed wkg.exe
var Data []byte
