package migrations

import (
	. "github.com/grafana/grafana/pkg/services/sqlstore/migrator"
)

func addMaintenanceMigrations(mg *Migrator) {
	maintenanceV1 := Table{
		Name: "maintenance",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "name", Type: DB_NVarchar, Length: 255},
			{Name: "start_time", Type: DB_BigInt, Nullable: false},
			{Name: "end_time", Type: DB_BigInt, Nullable: false},
			{Name: "endpoints", Type: DB_Text, Nullable: false},      // JSON or TEXT list
			{Name: "endpoint_type", Type: DB_NVarchar, Length: 50},   // 'DeviceIP', 'DeviceName', 'Group' etc
			{Name: "alerts_impacted", Type: DB_Text, Nullable: true}, // '*' or JSON list of IDs
			{Name: "created", Type: DB_DateTime},
			{Name: "updated", Type: DB_DateTime},
		},
		Indices: []*Index{
			{Cols: []string{"org_id"}},
			{Cols: []string{"start_time"}},
			{Cols: []string{"end_time"}},
		},
	}

	mg.AddMigration("create maintenance table v1", NewAddTableMigration(maintenanceV1))
	mg.AddMigration("add index maintenance.org_id", NewAddIndexMigration(maintenanceV1, maintenanceV1.Indices[0]))
	mg.AddMigration("add index maintenance.start_time", NewAddIndexMigration(maintenanceV1, maintenanceV1.Indices[1]))
	mg.AddMigration("add index maintenance.end_time", NewAddIndexMigration(maintenanceV1, maintenanceV1.Indices[2]))

	mg.AddMigration("add column team to maintenance", NewAddColumnMigration(maintenanceV1, &Column{
		Name: "team", Type: DB_NVarchar, Length: 100, Nullable: true,
	}))
	mg.AddMigration("add column resolved_endpoints to maintenance", NewAddColumnMigration(maintenanceV1, &Column{
		Name: "resolved_endpoints", Type: DB_Text, Nullable: true,
	}))
}
