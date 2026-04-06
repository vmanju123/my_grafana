package migrations

import (
	"fmt"

	. "github.com/grafana/grafana/pkg/services/sqlstore/migrator"
	"github.com/grafana/grafana/pkg/setting"
)

func addAlertMigrations(mg *Migrator) {
	alertV1 := Table{
		Name: "alert",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "version", Type: DB_BigInt, Nullable: false},
			{Name: "dashboard_id", Type: DB_BigInt, Nullable: false},
			{Name: "panel_id", Type: DB_BigInt, Nullable: false},
			{Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "name", Type: DB_NVarchar, Length: 255, Nullable: false},
			{Name: "message", Type: DB_Text, Nullable: false},
			{Name: "state", Type: DB_NVarchar, Length: 190, Nullable: false},
			{Name: "settings", Type: DB_Text, Nullable: false},
			{Name: "frequency", Type: DB_BigInt, Nullable: false},
			{Name: "handler", Type: DB_BigInt, Nullable: false},
			{Name: "severity", Type: DB_Text, Nullable: false},
			{Name: "silenced", Type: DB_Bool, Nullable: false},
			{Name: "execution_error", Type: DB_Text, Nullable: false},
			{Name: "eval_data", Type: DB_Text, Nullable: true},
			{Name: "eval_date", Type: DB_DateTime, Nullable: true},
			{Name: "new_state_date", Type: DB_DateTime, Nullable: false},
			{Name: "state_changes", Type: DB_Int, Nullable: false},
			{Name: "created", Type: DB_DateTime, Nullable: false},
			{Name: "updated", Type: DB_DateTime, Nullable: false},
		},
		Indices: []*Index{
			{Cols: []string{"org_id", "id"}, Type: IndexType},
			{Cols: []string{"state"}, Type: IndexType},
			{Cols: []string{"dashboard_id"}, Type: IndexType},
		},
	}

	// create table
	mg.AddMigration("create alert table v1", NewAddTableMigration(alertV1))

	// create indices
	mg.AddMigration("add index alert org_id & id ", NewAddIndexMigration(alertV1, alertV1.Indices[0]))
	mg.AddMigration("add index alert state", NewAddIndexMigration(alertV1, alertV1.Indices[1]))
	mg.AddMigration("add index alert dashboard_id", NewAddIndexMigration(alertV1, alertV1.Indices[2]))

	alertRuleTagTable := Table{
		Name: "alert_rule_tag",
		Columns: []*Column{
			{Name: "alert_id", Type: DB_BigInt, Nullable: false},
			{Name: "tag_id", Type: DB_BigInt, Nullable: false},
		},
		Indices: []*Index{
			{Cols: []string{"alert_id", "tag_id"}, Type: UniqueIndex},
		},
	}

	mg.AddMigration("Create alert_rule_tag table v1", NewAddTableMigration(alertRuleTagTable))
	mg.AddMigration("Add unique index alert_rule_tag.alert_id_tag_id", NewAddIndexMigration(alertRuleTagTable, alertRuleTagTable.Indices[0]))

	alert_notification := Table{
		Name: "alert_notification",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "name", Type: DB_NVarchar, Length: 190, Nullable: false},
			{Name: "type", Type: DB_NVarchar, Length: 255, Nullable: false},
			{Name: "settings", Type: DB_Text, Nullable: false},
			{Name: "created", Type: DB_DateTime, Nullable: false},
			{Name: "updated", Type: DB_DateTime, Nullable: false},
		},
		Indices: []*Index{
			{Cols: []string{"org_id", "name"}, Type: UniqueIndex},
		},
	}

	mg.AddMigration("create alert_notification table v1", NewAddTableMigration(alert_notification))
	mg.AddMigration("Add column is_default", NewAddColumnMigration(alert_notification, &Column{
		Name: "is_default", Type: DB_Bool, Nullable: false, Default: "0",
	}))
	mg.AddMigration("Add column frequency", NewAddColumnMigration(alert_notification, &Column{
		Name: "frequency", Type: DB_BigInt, Nullable: true,
	}))
	mg.AddMigration("Add column send_reminder", NewAddColumnMigration(alert_notification, &Column{
		Name: "send_reminder", Type: DB_Bool, Nullable: true, Default: "0",
	}))
	mg.AddMigration("Add column disable_resolve_message", NewAddColumnMigration(alert_notification, &Column{
		Name: "disable_resolve_message", Type: DB_Bool, Nullable: false, Default: "0",
	}))

	mg.AddMigration("add index alert_notification org_id & name", NewAddIndexMigration(alert_notification, alert_notification.Indices[0]))

	mg.AddMigration("Update alert table charset", NewTableCharsetMigration("alert", []*Column{
		{Name: "name", Type: DB_NVarchar, Length: 255, Nullable: false},
		{Name: "message", Type: DB_Text, Nullable: false},
		{Name: "state", Type: DB_NVarchar, Length: 190, Nullable: false},
		{Name: "settings", Type: DB_Text, Nullable: false},
		{Name: "severity", Type: DB_Text, Nullable: false},
		{Name: "execution_error", Type: DB_Text, Nullable: false},
		{Name: "eval_data", Type: DB_Text, Nullable: true},
	}))

	mg.AddMigration("Update alert_notification table charset", NewTableCharsetMigration("alert_notification", []*Column{
		{Name: "name", Type: DB_NVarchar, Length: 190, Nullable: false},
		{Name: "type", Type: DB_NVarchar, Length: 255, Nullable: false},
		{Name: "settings", Type: DB_Text, Nullable: false},
	}))

	notification_journal := Table{
		Name: "alert_notification_journal",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "alert_id", Type: DB_BigInt, Nullable: false},
			{Name: "notifier_id", Type: DB_BigInt, Nullable: false},
			{Name: "sent_at", Type: DB_BigInt, Nullable: false},
			{Name: "success", Type: DB_Bool, Nullable: false},
		},
		Indices: []*Index{
			{Cols: []string{"org_id", "alert_id", "notifier_id"}, Type: IndexType},
		},
	}

	mg.AddMigration("create notification_journal table v1", NewAddTableMigration(notification_journal))
	mg.AddMigration("add index notification_journal org_id & alert_id & notifier_id", NewAddIndexMigration(notification_journal, notification_journal.Indices[0]))

	mg.AddMigration("drop alert_notification_journal", NewDropTableMigration("alert_notification_journal"))

	alert_notification_state := Table{
		Name: "alert_notification_state",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "alert_id", Type: DB_BigInt, Nullable: false},
			{Name: "notifier_id", Type: DB_BigInt, Nullable: false},
			{Name: "state", Type: DB_NVarchar, Length: 50, Nullable: false},
			{Name: "version", Type: DB_BigInt, Nullable: false},
			{Name: "updated_at", Type: DB_BigInt, Nullable: false},
			{Name: "alert_rule_state_updated_version", Type: DB_BigInt, Nullable: false},
		},
		Indices: []*Index{
			{Cols: []string{"org_id", "alert_id", "notifier_id"}, Type: UniqueIndex},
		},
	}

	mg.AddMigration("create alert_notification_state table v1", NewAddTableMigration(alert_notification_state))
	mg.AddMigration("add index alert_notification_state org_id & alert_id & notifier_id",
		NewAddIndexMigration(alert_notification_state, alert_notification_state.Indices[0]))

	mg.AddMigration("Add for to alert table", NewAddColumnMigration(alertV1, &Column{
		Name: "for", Type: DB_BigInt, Nullable: true,
	}))

	mg.AddMigration("Add column uid in alert_notification", NewAddColumnMigration(alert_notification, &Column{
		Name: "uid", Type: DB_NVarchar, Length: 40, Nullable: true,
	}))

	mg.AddMigration("Update uid column values in alert_notification", new(RawSqlMigration).
		Sqlite("UPDATE alert_notification SET uid=printf('%09d',id) WHERE uid IS NULL;").
		Postgres("UPDATE alert_notification SET uid=lpad('' || id::text,9,'0') WHERE uid IS NULL;").
		Mysql("UPDATE alert_notification SET uid=lpad(id,9,'0') WHERE uid IS NULL;"))

	mg.AddMigration("Add unique index alert_notification_org_id_uid", NewAddIndexMigration(alert_notification, &Index{
		Cols: []string{"org_id", "uid"}, Type: UniqueIndex,
	}))

	mg.AddMigration("Remove unique index org_id_name", NewDropIndexMigration(alert_notification, &Index{
		Cols: []string{"org_id", "name"}, Type: UniqueIndex,
	}))

	mg.AddMigration("Add column secure_settings in alert_notification", NewAddColumnMigration(alert_notification, &Column{
		Name: "secure_settings", Type: DB_Text, Nullable: true,
	}))

	// change column type of alert.settings
	mg.AddMigration("alter alert.settings to mediumtext", NewRawSqlMigration("").
		Mysql("ALTER TABLE alert MODIFY settings MEDIUMTEXT;"))

	alertEval := Table{
		Name: "alert_eval_data",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "alert_id", Type: DB_BigInt, Nullable: false},
			{Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "incident_id", Type: DB_Text, Nullable: true},
			{Name: "eval_matches_value", Type: DB_Float, Nullable: true},
			{Name: "eval_matches_metric", Type: DB_Text, Nullable: false},
			{Name: "eval_matches_tags_device_ip", Type: DB_NVarchar, Length: 255, Nullable: true},
			{Name: "eval_matches_tags_hostname", Type: DB_NVarchar, Length: 255, Nullable: true},
			{Name: "eval_matches_tags", Type: DB_Text, Nullable: true},
			{Name: "alert_state", Type: DB_NVarchar, Length: 190, Nullable: true},
			{Name: "alert_new_state_date", Type: DB_DateTime, Nullable: false},
			{Name: "metric_type", Type: DB_NVarchar, Length: 255, Nullable: true},
			{Name: "metric_unit", Type: DB_NVarchar, Length: 255, Nullable: true},
		},
		Indices: []*Index{
			{Cols: []string{"org_id", "id"}, Type: IndexType},
			{Cols: []string{"alert_id", "incident_id"}, Type: IndexType},
			{Cols: []string{"alert_id", "eval_matches_metric"}, Type: IndexType},
		},
	}

	// create table
	mg.AddMigration("create alert_eval_data table", NewAddTableMigration(alertEval))

	mg.AddMigration("Add column ticket_id_encrypted in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "ticket_id_encrypted", Type: DB_NVarchar, Length: 255, Nullable: true,
	}))

	mg.AddMigration("Add column alert_count in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "alert_count", Type: DB_BigInt, Nullable: true,
	}))
	mg.AddMigration("Add column incident_count in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "incident_count", Type: DB_BigInt, Nullable: true,
	}))

	mg.AddMigration("Add column itsm_alert_id in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "itsm_alert_id", Type: DB_NVarchar, Length: 255, Nullable: true,
	}))

	mg.AddMigration("Add column ack_token_hash in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "ack_token_hash", Type: DB_Text, Nullable: true,
	}))

	mg.AddMigration("Add column acknowledged in alert_eval_data2", NewAddColumnMigration(alertEval, &Column{
		Name: "acknowledged", Type: DB_Bool, Nullable: false, Default: "0",
	}))

	mg.AddMigration("Add column ack_value in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "ack_value", Type: DB_Float, Nullable: true,
	}))

	mg.AddMigration("Add column annotation in alert_eval_data2", NewAddColumnMigration(alertEval, &Column{
		Name: "annotation", Type: DB_Text, Nullable: true,
	}))

	mg.AddMigration("Alter column incident_id in alert_eval_data", NewRawSqlMigration(`
	 ALTER TABLE alert_eval_data ADD COLUMN incident_id_txt VARCHAR;
     UPDATE alert_eval_data SET incident_id_txt = CAST(incident_id AS VARCHAR);
	 DROP INDEX IF EXISTS IDX_alert_eval_data_alert_id_incident_id; /*for sqlite*/
     ALTER TABLE alert_eval_data DROP COLUMN incident_id;
     ALTER TABLE alert_eval_data RENAME COLUMN incident_id_txt TO incident_id;
    `))

	// create indices
	mg.AddMigration("add index alert_eval_data org_id & id ", NewAddIndexMigration(alertEval, alertEval.Indices[0]))
	mg.AddMigration("add index alert_eval_data alert_id & incident_id", NewAddIndexMigration(alertEval, alertEval.Indices[1]))
	mg.AddMigration("add index alert_eval_data alert_id & eval_matches_metric", NewAddIndexMigration(alertEval, alertEval.Indices[2]))

	mg.AddMigration("Add index alert_eval_data alert_id & alert_count", NewAddIndexMigration(alertEval, &Index{
		Cols: []string{"alert_id", "alert_count"}, Type: IndexType,
	}))

	// mg.AddMigration("Add index alert_eval_data alert_id & incident_count", NewAddIndexMigration(alertEval, &Index{
	// 	Cols: []string{"alert_id", "incident_count"}, Type: IndexType,
	// }))
	mg.AddMigration("Add column alert_message in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "alert_message", Type: DB_Text, Nullable: true,
	}))

	// mg.AddMigration("Add column dashboard_status in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
	// 	Name: "dashboard_status", Type: DB_Bool, Nullable: true,
	// }))

	mg.AddMigration("Add column alert_metric in alert_eval_data", NewAddColumnMigration(alertEval, &Column{
		Name: "alert_metric", Type: DB_Text, Nullable: true,
	}))

	alertEvalHist := Table{
		Name: "alert_eval_data_history",
		Columns: []*Column{
			{Name: "id", Type: DB_BigInt, IsPrimaryKey: true, IsAutoIncrement: true},
			{Name: "alert_eval_data_id", Type: DB_BigInt, Nullable: false},
			// {Name: "alert_id", Type: DB_BigInt, Nullable: false},
			// {Name: "org_id", Type: DB_BigInt, Nullable: false},
			{Name: "incident_id", Type: DB_BigInt, Nullable: true},
			{Name: "eval_matches_value", Type: DB_Float, Nullable: true},
			// {Name: "eval_matches_metric", Type: DB_Text, Nullable: false},
			// {Name: "eval_matches_tags_device_ip", Type: DB_NVarchar, Length: 255, Nullable: true},
			// {Name: "eval_matches_tags_hostname", Type: DB_NVarchar, Length: 255, Nullable: true},
			// {Name: "eval_matches_tags", Type: DB_Text, Nullable: true},
			{Name: "alert_state", Type: DB_NVarchar, Length: 64, Nullable: true},
			{Name: "alert_new_state_date", Type: DB_DateTime, Nullable: false},
			// {Name: "metric_type", Type: DB_NVarchar, Length: 255, Nullable: true},
			// {Name: "metric_unit", Type: DB_NVarchar, Length: 255, Nullable: true},
			{Name: "ticket_id_encrypted", Type: DB_NVarchar, Length: 255, Nullable: true},
		},
		Indices: []*Index{
			{Cols: []string{"alert_eval_data_id"}, Type: IndexType},
			// {Cols: []string{"org_id", "id"}, Type: IndexType},
			// {Cols: []string{"alert_id", "eval_matches_metric"}, Type: IndexType},
		},
	}
	// create table
	mg.AddMigration("create alert_eval_data_history1 table", NewAddTableMigration(alertEvalHist))

	mg.AddMigration("Add column annotation in alert_eval_data_history", NewAddColumnMigration(alertEvalHist, &Column{
		Name: "annotation", Type: DB_Text, Nullable: true,
	}))
	// mg.AddMigration("Add column date_created in alert_eval_data_history", NewAddColumnMigration(alertEvalHist, &Column{
	// 	Name: "date_created", Type: DB_DateTime, Nullable: true,
	// }))
	// mg.AddMigration("Add column date_closed in alert_eval_data_history", NewAddColumnMigration(alertEvalHist, &Column{
	// 	Name: "date_closed", Type: DB_DateTime, Nullable: true,
	// }))
	// mg.AddMigration("Add column incident_count in alert_eval_data_history1", NewAddColumnMigration(alertEvalHist, &Column{
	// 	Name: "incident_count", Type: DB_BigInt, Nullable: true,
	// }))
	// create indices
	mg.AddMigration("add index alert_eval_data_history1 alert_eval_data_id", NewAddIndexMigration(alertEvalHist, alertEvalHist.Indices[0]))
	// mg.AddMigration("add index alert_eval_data_history1 org_id & id ", NewAddIndexMigration(alertEvalHist, alertEvalHist.Indices[1]))
	// mg.AddMigration("add index alert_eval_data_history1 alert_id & eval_matches_metric", NewAddIndexMigration(alertEvalHist, alertEvalHist.Indices[2]))

	orgIdIndex := &Index{Cols: []string{"org_id", "id"}, Type: IndexType}
	metricIdIndex := &Index{Cols: []string{"alert_id", "eval_matches_metric"}, Type: IndexType}
	mg.AddMigration("Drop org_id index", NewDropIndexMigration(alertEvalHist, orgIdIndex))
	mg.AddMigration("Drop eval_matches_metric index", NewDropIndexMigration(alertEvalHist, metricIdIndex))

	if setting.DbType == "postgres" {
		mg.AddMigration("remove columns in alert_eval_data_history", NewRawSqlMigration(`
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS alert_id;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS org_id;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS eval_matches_metric;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS eval_matches_tags_device_ip;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS eval_matches_tags_hostname;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS eval_matches_tags;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS metric_type;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS metric_unit;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS alert_message;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS dashboard_status;
		ALTER TABLE alert_eval_data_history DROP COLUMN IF EXISTS alert_metric;
	`))
	} else {
		var columnName []string
		err := mg.GetEnginex().SQL("SELECT name FROM pragma_table_info('alert_eval_data_history') WHERE name='alert_id';").Find(&columnName)
		if err != nil {
			fmt.Println("unable get column name('alert_id') from  alert_eval_data_history", "sqlite drop columns alert_eval_data_history", err)
		}
		if len(columnName) > 0 {
			mg.AddMigration("remove columns in alert_eval_data_history", NewRawSqlMigration(`
			ALTER TABLE alert_eval_data_history DROP COLUMN alert_id;
			ALTER TABLE alert_eval_data_history DROP COLUMN org_id;
			ALTER TABLE alert_eval_data_history DROP COLUMN eval_matches_metric;
			ALTER TABLE alert_eval_data_history DROP COLUMN eval_matches_tags_device_ip;
			ALTER TABLE alert_eval_data_history DROP COLUMN eval_matches_tags_hostname;
			ALTER TABLE alert_eval_data_history DROP COLUMN eval_matches_tags;
			ALTER TABLE alert_eval_data_history DROP COLUMN metric_type;
			ALTER TABLE alert_eval_data_history DROP COLUMN metric_unit;
			ALTER TABLE alert_eval_data_history DROP COLUMN alert_message;
			ALTER TABLE alert_eval_data_history DROP COLUMN alert_metric;
		`))
		}
		// ALTER TABLE alert_eval_data_history DROP COLUMN dashboard_status;
	}

}
