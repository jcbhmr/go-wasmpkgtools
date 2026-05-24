package linux_amd64

import _ "embed"

//go:generate curl --location --output ./wkg https://github.com/bytecodealliance/wasm-pkg-tools/releases/download/v0.15.0/wkg-x86_64-unknown-linux-gnu
//go:embed wkg
var Data []byte
