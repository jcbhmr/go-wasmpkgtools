package darwin_amd64

import _ "embed"

//go:generate curl --location --output ./wkg https://github.com/bytecodealliance/wasm-pkg-tools/releases/download/v0.15.0/wkg-x86_64-apple-darwin
//go:embed wkg
var Data []byte
