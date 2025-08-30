//go:build sqliteBackend
// +build sqliteBackend

package sqlite

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/tabilabs/tabi-db/config"
	sstest "github.com/tabilabs/tabi-db/ss/test"
	"github.com/tabilabs/tabi-db/ss/types"
)

// TODO: Update Sqlite to latest
func TestStorageTestSuite(t *testing.T) {
	s := &sstest.StorageTestSuite{
		NewDB: func(dir string) (types.StateStore, error) {
			return New(dir, config.DefaultStateStoreConfig())
		},
		EmptyBatchSize: 0,
	}

	suite.Run(t, s)
}
