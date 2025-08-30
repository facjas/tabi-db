package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tabilabs/tabi-db/tools/cmd/tabidb/benchmark"
	"github.com/tabilabs/tabi-db/tools/cmd/tabidb/operations"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "tabidb",
		Short: "A tool to generate raw key value data from a node as well as benchmark different backends",
	}

	rootCmd.AddCommand(
		benchmark.GenerateCmd(),
		benchmark.DBWriteCmd(),
		benchmark.DBRandomReadCmd(),
		benchmark.DBIterationCmd(),
		benchmark.DBReverseIterationCmd(),
		operations.DumpDbCmd(),
		operations.PruneCmd(),
		operations.DumpIAVLCmd(),
		operations.StateSizeCmd(),
		operations.ReplayChangelogCmd())
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
