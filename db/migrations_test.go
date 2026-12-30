package db_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/dinhtheloc/payments/db"
)

func TestMigrations(t *testing.T) {
	for _, service := range []string{"auth", "wallet", "transfer", "notification"} {
		files := db.Migrations(service)
		ups, err := fs.Glob(files, "*.up.sql")
		if err != nil || len(ups) == 0 {
			t.Fatalf("%s: no migrations (err: %v)", service, err)
		}
		for _, up := range ups {
			down := strings.TrimSuffix(up, ".up.sql") + ".down.sql"
			if _, err := fs.Stat(files, down); err != nil {
				t.Errorf("%s: %s has no down file", service, up)
			}
		}
	}
}
