// Package assets embeds the app's UI assets.
package assets

import (
	"embed"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// icons holds the UI glyph SVGs; protocols holds the connection brand
// icons (PNGs reused from the old project plus brand SVGs like doris).
// Lookup is by file stem: mysql.png serves protocol "mysql", copy.svg serves
// the copy button.
//
//go:embed icons/* protocols/*
var files embed.FS

var (
	iconsOnce sync.Once
	bitmaps   map[string]*ui.Bitmap
	svgs      map[string]*ui.SVG
)

func loadIcons() {
	bitmaps = map[string]*ui.Bitmap{}
	svgs = map[string]*ui.SVG{}
	for _, dir := range []string{"icons", "protocols"} {
		entries, err := files.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := strings.ToLower(entry.Name())
			ext := filepath.Ext(name)
			data, err := files.ReadFile(dir + "/" + entry.Name())
			if err != nil {
				continue
			}
			stem := strings.TrimSuffix(name, ext)
			switch ext {
			case ".png":
				if b, err := ui.DecodeBitmap(data); err == nil {
					bitmaps[stem] = b
				}
			case ".svg":
				if s, err := ui.ParseSVG(data); err == nil {
					svgs[stem] = s
				}
			}
		}
	}
}

// ProtocolBitmap returns the icon of a connection protocol. SSH shows the
// Linux icon and WinRM the Windows icon, matching the old app's mapping.
func ProtocolBitmap(protocol string) *ui.Bitmap {
	iconsOnce.Do(loadIcons)
	key := strings.ToLower(strings.TrimSpace(protocol))
	switch key {
	case "", "ssh":
		key = "linux"
	case "winrm":
		key = "windows"
	}
	return bitmaps[key]
}

// SVG returns an embedded UI icon by file stem, such as "copy" or "folder".
func SVG(name string) *ui.SVG {
	iconsOnce.Do(loadIcons)
	return svgs[strings.ToLower(name)]
}

// FolderSVG returns the folder icon.
func FolderSVG() *ui.SVG {
	return SVG("folder")
}

// AppBitmap returns the application icon used in the custom window title bar.
func AppBitmap() *ui.Bitmap {
	iconsOnce.Do(loadIcons)
	return bitmaps["nextopsx"]
}

// ObjectSVG returns one of the database object icons: table, view or field.
func ObjectSVG(name string) *ui.SVG {
	return SVG(name)
}
