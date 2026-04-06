package migrations

import (
	. "github.com/grafana/grafana/pkg/services/sqlstore/migrator"
)

func addSilencesMigrations(mg *Migrator) {
	silencesV1 := Table{
		Name: "silences",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "org_id", Type: DB_BigInt, Nullable: true},
			{Name: "active", Type: DB_Bool, Nullable: true},
			{Name: "timezone", Type: DB_NVarchar, Length: 64},
			{Name: "start_entry_id", Type: DB_Int},
			{Name: "end_entry_id", Type: DB_Int},
			{Name: "start_second", Type: DB_NVarchar, Length: 24},
			{Name: "start_minute", Type: DB_NVarchar, Length: 24},
			{Name: "start_hour", Type: DB_NVarchar, Length: 24},
			{Name: "end_second", Type: DB_NVarchar, Length: 24},
			{Name: "end_minute", Type: DB_NVarchar, Length: 24},
			{Name: "end_hour", Type: DB_NVarchar, Length: 24},
			{Name: "day_month", Type: DB_NVarchar, Length: 24},
			{Name: "month", Type: DB_NVarchar, Length: 24},
			{Name: "day_week", Type: DB_NVarchar, Length: 24},
		},
	}
	// create table
	mg.AddMigration("create silences table v13", NewAddTableMigration(silencesV1))

	// silencesHistory := Table{
	// 	Name: "silences_history",
	// 	Columns: []*Column{
	// 		{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
	// 		{Name: "silences_id", Type: DB_BigInt},
	// 		{Name: "start_entry_id", Type: DB_Int},
	// 		{Name: "end_entry_id", Type: DB_Int},
	// 		{Name: "start_time", Type: DB_BigInt},
	// 		{Name: "end_time", Type: DB_BigInt},
	// 		{Name: "start_status", Type: DB_NVarchar, Length: 24},
	// 		{Name: "end_status", Type: DB_NVarchar, Length: 24},
	// 		{Name: "status", Type: DB_NVarchar, Length: 256},
	// 	},
	// }
	// // create table
	// mg.AddMigration("create silences_history table v13", NewAddTableMigration(silencesHistory))

}
