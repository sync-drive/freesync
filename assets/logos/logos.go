// Package logos provides the FreeSync logo in native drive icon formats.
package logos

import _ "embed"

//go:embed freesync-logo-transparent.png
var PNG []byte

//go:embed freesync.icns
var ICNS []byte

//go:embed freesync.ico
var ICO []byte
