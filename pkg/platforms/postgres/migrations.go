package postgres

import (
	"embed"
	"net/url"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

//go:embed *.sql
var migrationsFS embed.FS

func runMigrations(dburl string) error {
	u, err := url.Parse(dburl)
	if err != nil {
		return &platforms.PlatformError{Message: "error parsing database URL", Err: err}
	}

	db := dbmate.New(u)
	db.FS = migrationsFS
	db.MigrationsDir = []string{"."}

	err = db.CreateAndMigrate()
	if err != nil {
		return &platforms.PlatformError{Message: "error running migrations", Err: err}
	}

	return nil
}
