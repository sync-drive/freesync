//go:build fuse3 && cgo

package drive

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/devchux/freesync/assets/logos"
)

func brandedMount(ctx context.Context, location string) (string, string, func()) {
	setFolderIcon(ctx, location)
	return "fsname=FreeSync,subtype=FreeSync", "FUSE 3", func() {}
}

func setFolderIcon(ctx context.Context, location string) {
	gio, err := exec.LookPath("gio")
	if err != nil {
		return
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir := filepath.Join(cacheDir, "freesync", "icons")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	icon, err := os.CreateTemp(dir, "icon-*.png")
	if err != nil {
		return
	}
	defer os.Remove(icon.Name())
	_, writeErr := icon.Write(logos.PNG)
	closeErr := icon.Close()
	if writeErr != nil || closeErr != nil {
		return
	}
	path := filepath.Join(dir, "FreeSync.png")
	if err := os.Rename(icon.Name(), path); err != nil {
		return
	}
	uri := url.URL{Scheme: "file", Path: path}
	iconCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	// Desktop metadata is optional, including when mounting from a headless session.
	_ = exec.CommandContext(iconCtx, gio, "set", "-t", "string", location, "metadata::custom-icon", uri.String()).Run()
}
