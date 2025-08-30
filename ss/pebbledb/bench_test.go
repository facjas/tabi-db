package pebbledb

import (
	"testing"

	"github.com/tabilabs/tabi-db/config"
	sstest "github.com/tabilabs/tabi-db/ss/test"
	"github.com/tabilabs/tabi-db/ss/types"
)

func BenchmarkDBBackend(b *testing.B) {
	s := &sstest.StorageBenchSuite{
		NewDB: func(dir string) (types.StateStore, error) {
			return New(dir, config.DefaultStateStoreConfig())
		},
		BenchBackendName: "PebbleDB",
	}

	s.BenchmarkGet(b)
	s.BenchmarkApplyChangeset(b)
	s.BenchmarkIterate(b)
}
