package pebbledb

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/tabilabs/tabi-db/config"
	sstest "github.com/tabilabs/tabi-db/ss/test"
	"github.com/tabilabs/tabi-db/ss/types"
)

func TestStorageTestSuite(t *testing.T) {
	s := &sstest.StorageTestSuite{
		NewDB: func(dir string, config config.StateStoreConfig) (types.StateStore, error) {
			return New(dir, config)
		},
		Config:         config.DefaultStateStoreConfig(),
		EmptyBatchSize: 12,
	}

	suite.Run(t, s)
}
