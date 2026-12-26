// Command sync-data refreshes the offline portfolio data that is compiled into
// the terminal app. Run it from the repository root: go run ./cmd/sync-data
package main

import (
	"fmt"
	"os"

	"github.com/habibiahmada/habibiahmada-terminal/internal/data"
)

const snapshotDir = "internal/data/snapshot"

func main() {
	if err := data.WriteSnapshot(snapshotDir); err != nil {
		fmt.Fprintln(os.Stderr, "sync-data:", err)
		os.Exit(1)
	}
	fmt.Printf("Updated %s from %s\n", snapshotDir, data.APIBase())
}
