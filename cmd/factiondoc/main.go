// Command factiondoc writes the generated "Shipped cards" block of every docs/factions file from
// the card data (see cards.RenderFactionDocs). Run it through `make faction-docs`.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/vukyn/card-fight/internal/cards"
)

func main() {
	dataDir := flag.String("data", "data", "data directory (holds cards/)")
	outDir := flag.String("out", "docs/factions", "faction docs directory")
	flag.Parse()
	if err := run(*dataDir, *outDir); err != nil {
		fmt.Fprintln(os.Stderr, "factiondoc:", err)
		os.Exit(1)
	}
}

func run(dataDir, outDir string) error {
	docs, err := cards.LoadFactionDocs(filepath.Join(dataDir, "cards"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, doc := range docs {
		path := filepath.Join(outDir, doc.File)
		existing, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.WriteFile(path, cards.UpdateFactionDoc(existing, doc), 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}
