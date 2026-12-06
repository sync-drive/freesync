//go:build winfsp && !cgo

package drive

import (
	"log"

	"github.com/devchux/freesync/assets/logos"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var shellChangeNotify = windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify")

func brandWindowsDrive(letter string) func() {
	const driveIcons = `Software\Microsoft\Windows\CurrentVersion\Explorer\DriveIcons\`
	keyPath := driveIcons + letter + `\DefaultIcon`
	icon, removeIcon, err := temporaryVolumeIcon(".ico", logos.ICO)
	if err != nil {
		log.Printf("Prepare FreeSync drive icon: %v", err)
		return removeIcon
	}

	key, existing, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
	if err != nil {
		removeIcon()
		log.Printf("Register FreeSync drive icon: %v", err)
		return func() {}
	}
	if existing {
		key.Close()
		removeIcon()
		return func() {}
	}
	err = key.SetStringValue("", icon)
	key.Close()
	if err != nil {
		_ = registry.DeleteKey(registry.CURRENT_USER, keyPath)
		removeIcon()
		log.Printf("Register FreeSync drive icon: %v", err)
		return func() {}
	}
	refreshDriveIcons()
	return func() {
		key, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE)
		if err == nil {
			current, _, readErr := key.GetStringValue("")
			key.Close()
			if readErr == nil && current == icon {
				_ = registry.DeleteKey(registry.CURRENT_USER, keyPath)
			}
		}
		removeIcon()
		refreshDriveIcons()
	}
}

func refreshDriveIcons() {
	const associationChanged = 0x08000000
	shellChangeNotify.Call(associationChanged, 0, 0, 0)
}
