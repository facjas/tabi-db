//go:build sqliteBackend
// +build sqliteBackend

package ss

import (
	"github.com/tabilabs/tabi-db/common/utils"
	"github.com/tabilabs/tabi-db/config"
	"github.com/tabilabs/tabi-db/ss/sqlite"
	"github.com/tabilabs/tabi-db/ss/types"
)

func init() {
	initializer := func(dir string, configs config.StateStoreConfig) (types.StateStore, error) {
		dbHome := utils.GetStateStorePath(dir, configs.Backend)
		if configs.DBDirectory != "" {
			dbHome = configs.DBDirectory
		}
		return sqlite.New(dbHome, configs)
	}
	RegisterBackend(SQLiteBackend, initializer)
}
