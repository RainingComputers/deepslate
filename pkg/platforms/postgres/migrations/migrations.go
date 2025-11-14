package migrations

import (
	"embed"
	"net/url"

	"github.com/amacneil/dbmate/v2/pkg/dbmate"
	_ "github.com/amacneil/dbmate/v2/pkg/driver/postgres"

	dupher "github.com/RainingComputers/dupher/pkg"
)

//go:embed *.sql
var MigrationsFS embed.FS

func RunMigrations(dburl string) error {
	u, err := url.Parse(dburl)
	if err != nil {
		return &dupher.PlatformError{Message: "error parsing database URL", Err: err}
	}

	db := dbmate.New(u)
	db.FS = MigrationsFS
	db.MigrationsDir = []string{"."}

	err = db.CreateAndMigrate()
	if err != nil {
		return &dupher.PlatformError{Message: "error running migrations", Err: err}
	}

	return nil
}
