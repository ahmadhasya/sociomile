package bootstrap

import (
	"github.com/goravel/framework/contracts/database/seeder"

	"sociomile/database/seeders"
)

func Seeders() []seeder.Seeder {
	return []seeder.Seeder{
		&seeders.CreateUsers{},
	}
}
