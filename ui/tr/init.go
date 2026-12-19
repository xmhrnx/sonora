package tr

import (
	"embed"
	"io/fs"
	"log"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// Give Giode's directory loader just the catalog in use. It keeps
// parsed messages for the process lifetime.
type catalog struct {
	embed.FS
	file string
}

func (c catalog) ReadDir(dir string) ([]fs.DirEntry, error) {
	entries, err := c.FS.ReadDir(dir)
	return slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return e.Name() != c.file }), err
}

func loadCatalog(code string) {
	lang, _, _ := strings.Cut(strings.ToLower(code), "-")
	if slices.Contains(i18n.Locales(), lang) {
		return
	}
	if err := i18n.Load(catalog{files, lang + ".json"}, "locales"); err != nil {
		log.Printf("translations: %v", err)
	}
}

func init() {
	loadCatalog("en") // English plural forms also serve as the fallback.
}
