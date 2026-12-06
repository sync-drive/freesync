//go:build macfuse && cgo

package drive

import (
	"context"
	"log"
	"strings"

	"github.com/devchux/freesync/assets/logos"
)

func brandedMount(_ context.Context, _ string) (string, string, func()) {
	const options = "volname=FreeSync,fsname=FreeSync,noappledouble"
	path, cleanup, err := temporaryVolumeIcon(".icns", logos.ICNS)
	if err != nil {
		log.Printf("Prepare FreeSync drive icon: %v", err)
		return options, "macFUSE", cleanup
	}
	// FUSE separates options at commas.
	path = strings.NewReplacer(`\`, `\\`, ",", `\,`).Replace(path)
	return options + ",volicon=" + path, "macFUSE", cleanup
}
