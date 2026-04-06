package sqlstore

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/components/simplejson"
	"github.com/grafana/grafana/pkg/models"
)

// timeNow makes it possible to test usage of time
var timeNow = time.Now

var ErrAckNotFound = errors.New("not found")
var ErrAckAlreadyDone = errors.New("already done")

func init() {
	bus.AddHandler("sql", SaveAlerts)
	bus.AddHandler("sql", HandleAlertsQuery)
	bus.AddHandler("sql", GetAlertById)
	bus.AddHandler("sql", GetAllAlertQueryHandler)
	bus.AddHandler("sql", SetAlertState)
	bus.AddHandler("sql", GetAlertStatesForDashboard)
	bus.AddHandler("sql", PauseAlert)
	bus.AddHandler("sql", PauseAllAlerts)
}

func GetAlertById(query *models.GetAlertByIdQuery) error {
	alert := models.Alert{}
	has, err := x.ID(query.Id).Get(&alert)
	if !has {
		return fmt.Errorf("could not find alert")
	}
	if err != nil {
		return err
	}

	query.Result = &alert
	return nil
}

func GetAllAlertQueryHandler(query *models.GetAllAlertsQuery) error {
	var alerts []*models.Alert
	err := x.SQL("select * from alert").Find(&alerts)
	if err != nil {
		return err
	}

	query.Result = alerts
	return nil
}

func deleteAlertByIdInternal(alertId int64, reason string, sess *DBSession) error {
	sqlog.Debug("Deleting alert", "id", alertId, "reason", reason)

	if _, err := sess.Exec("DELETE FROM alert WHERE id = ?", alertId); err != nil {
		return err
	}

	if _, err := sess.Exec("DELETE FROM annotation WHERE alert_id = ?", alertId); err != nil {
		return err
	}

	if _, err := sess.Exec("DELETE FROM alert_notification_state WHERE alert_id = ?", alertId); err != nil {
		return err
	}

	if _, err := sess.Exec("DELETE FROM alert_rule_tag WHERE alert_id = ?", alertId); err != nil {
		return err
	}

	return nil
}

func HandleAlertsQuery(query *models.GetAlertsQuery) error {
	builder := SqlBuilder{}

	builder.Write(`SELECT
        alert.id,
        alert.dashboard_id,
        alert.panel_id,
        alert.name,
        alert.state,
        alert.new_state_date,
        alert.eval_data,
        alert.eval_date,
        alert.execution_error,
        dashboard.uid as dashboard_uid,
        dashboard.slug as dashboard_slug
        FROM alert
        INNER JOIN dashboard on dashboard.id = alert.dashboard_id `)

	builder.Write(`WHERE alert.org_id = ?`, query.OrgId)

	if len(strings.TrimSpace(query.Query)) > 0 {
		builder.Write(" AND alert.name "+dialect.LikeStr()+" ?", "%"+query.Query+"%")
	}

	if len(query.DashboardIDs) > 0 {
		builder.sql.WriteString(` AND alert.dashboard_id IN (?` + strings.Repeat(",?", len(query.DashboardIDs)-1) + `) `)

		for _, dbID := range query.DashboardIDs {
			builder.AddParams(dbID)
		}
	}

	if query.PanelId != 0 {
		builder.Write(` AND alert.panel_id = ?`, query.PanelId)
	}

	if len(query.State) > 0 && query.State[0] != "all" {
		builder.Write(` AND (`)
		for i, v := range query.State {
			if i > 0 {
				builder.Write(" OR ")
			}
			if strings.HasPrefix(v, "not_") {
				builder.Write("state <> ? ")
				v = strings.TrimPrefix(v, "not_")
			} else {
				builder.Write("state = ? ")
			}
			builder.AddParams(v)
		}
		builder.Write(")")
	}

	if query.User.OrgRole != models.ROLE_ADMIN {
		builder.writeDashboardPermissionFilter(query.User, models.PERMISSION_VIEW)
	}

	builder.Write(" ORDER BY name ASC")

	if query.Limit != 0 {
		builder.Write(dialect.Limit(query.Limit))
	}

	alerts := make([]*models.AlertListItemDTO, 0)
	if err := x.SQL(builder.GetSqlString(), builder.params...).Find(&alerts); err != nil {
		return err
	}

	for i := range alerts {
		if alerts[i].ExecutionError == " " {
			alerts[i].ExecutionError = ""
		}
	}

	query.Result = alerts
	return nil
}

func deleteAlertDefinition(dashboardId int64, sess *DBSession) error {
	alerts := make([]*models.Alert, 0)
	if err := sess.Where("dashboard_id = ?", dashboardId).Find(&alerts); err != nil {
		return err
	}

	for _, alert := range alerts {
		if err := deleteAlertByIdInternal(alert.Id, "Dashboard deleted", sess); err != nil {
			// If we return an error, the current transaction gets rolled back, so no use
			// trying to delete more
			return err
		}
	}

	return nil
}

func SaveAlerts(cmd *models.SaveAlertsCommand) error {
	return inTransaction(func(sess *DBSession) error {
		existingAlerts, err := GetAlertsByDashboardId2(cmd.DashboardId, sess)
		if err != nil {
			return err
		}

		if err := updateAlerts(existingAlerts, cmd, sess); err != nil {
			return err
		}

		if err := deleteMissingAlerts(existingAlerts, cmd, sess); err != nil {
			return err
		}

		return nil
	})
}

func updateAlerts(existingAlerts []*models.Alert, cmd *models.SaveAlertsCommand, sess *DBSession) error {
	for _, alert := range cmd.Alerts {
		update := false
		var alertToUpdate *models.Alert

		for _, k := range existingAlerts {
			if alert.PanelId == k.PanelId {
				update = true
				alert.Id = k.Id
				alertToUpdate = k
				break
			}
		}

		if update {
			if alertToUpdate.ContainsUpdates(alert) {
				alert.Updated = timeNow()
				alert.State = alertToUpdate.State
				sess.MustCols("message", "for")

				_, err := sess.ID(alert.Id).Update(alert)
				if err != nil {
					return err
				}

				sqlog.Debug("Alert updated", "name", alert.Name, "id", alert.Id)
			}
		} else {
			alert.Updated = timeNow()
			alert.Created = timeNow()
			alert.State = models.AlertStateUnknown
			alert.NewStateDate = timeNow()

			_, err := sess.Insert(alert)
			if err != nil {
				return err
			}

			sqlog.Debug("Alert inserted", "name", alert.Name, "id", alert.Id)
		}
		tags := alert.GetTagsFromSettings()
		if _, err := sess.Exec("DELETE FROM alert_rule_tag WHERE alert_id = ?", alert.Id); err != nil {
			return err
		}
		if tags != nil {
			tags, err := EnsureTagsExist(sess, tags)
			if err != nil {
				return err
			}
			for _, tag := range tags {
				if _, err := sess.Exec("INSERT INTO alert_rule_tag (alert_id, tag_id) VALUES(?,?)", alert.Id, tag.Id); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func deleteMissingAlerts(alerts []*models.Alert, cmd *models.SaveAlertsCommand, sess *DBSession) error {
	for _, missingAlert := range alerts {
		missing := true

		for _, k := range cmd.Alerts {
			if missingAlert.PanelId == k.PanelId {
				missing = false
				break
			}
		}

		if missing {
			if err := deleteAlertByIdInternal(missingAlert.Id, "Removed from dashboard", sess); err != nil {
				// No use trying to delete more, since we're in a transaction and it will be
				// rolled back on error.
				return err
			}
		}
	}

	return nil
}

func GetAlertsByDashboardId2(dashboardId int64, sess *DBSession) ([]*models.Alert, error) {
	alerts := make([]*models.Alert, 0)
	err := sess.Where("dashboard_id = ?", dashboardId).Find(&alerts)

	if err != nil {
		return []*models.Alert{}, err
	}

	return alerts, nil
}

func SetAlertState(cmd *models.SetAlertStateCommand) error {
	return inTransaction(func(sess *DBSession) error {
		alert := models.Alert{}

		if has, err := sess.ID(cmd.AlertId).Get(&alert); err != nil {
			return err
		} else if !has {
			return fmt.Errorf("Could not find alert")
		}

		if alert.State == models.AlertStatePaused {
			return models.ErrCannotChangeStateOnPausedAlert
		}

		//        TD: Changes to fire alerts when there is a new metric
		//        if alert.State == cmd.State {
		//            return models.ErrRequiresNewState
		//        }

		alert.State = cmd.State
		alert.StateChanges++
		alert.NewStateDate = timeNow()
		alert.EvalData = cmd.EvalData

		if cmd.Error == "" {
			alert.ExecutionError = " " //without this space, xorm skips updating this field
		} else {
			alert.ExecutionError = cmd.Error
		}

		_, err := sess.ID(alert.Id).Update(&alert)
		if err != nil {
			return err
		}

		cmd.Result = alert
		return nil
	})
}

func PauseAlert(cmd *models.PauseAlertCommand) error {
	return inTransaction(func(sess *DBSession) error {
		if len(cmd.AlertIds) == 0 {
			return fmt.Errorf("command contains no alertids")
		}

		var buffer bytes.Buffer
		params := make([]interface{}, 0)

		buffer.WriteString(`UPDATE alert SET state = ?, new_state_date = ?`)
		if cmd.Paused {
			params = append(params, string(models.AlertStatePaused))
			params = append(params, timeNow().UTC())
		} else {
			params = append(params, string(models.AlertStateUnknown))
			params = append(params, timeNow().UTC())
		}

		buffer.WriteString(` WHERE id IN (?` + strings.Repeat(",?", len(cmd.AlertIds)-1) + `)`)
		for _, v := range cmd.AlertIds {
			params = append(params, v)
		}

		sqlOrArgs := append([]interface{}{buffer.String()}, params...)

		res, err := sess.Exec(sqlOrArgs...)
		if err != nil {
			return err
		}
		cmd.ResultCount, _ = res.RowsAffected()
		return nil
	})
}

func PauseAllAlerts(cmd *models.PauseAllAlertCommand) error {
	return inTransaction(func(sess *DBSession) error {
		var newState string
		if cmd.Paused {
			newState = string(models.AlertStatePaused)
		} else {
			newState = string(models.AlertStateUnknown)
		}

		res, err := sess.Exec(`UPDATE alert SET state = ?, new_state_date = ?`, newState, timeNow().UTC())
		if err != nil {
			return err
		}
		cmd.ResultCount, _ = res.RowsAffected()
		return nil
	})
}

func GetAlertStatesForDashboard(query *models.GetAlertStatesForDashboardQuery) error {
	var rawSql = `SELECT
                    id,
                    dashboard_id,
                    panel_id,
                    state,
                    new_state_date
                    FROM alert
                    WHERE org_id = ? AND dashboard_id = ?`

	query.Result = make([]*models.AlertStateInfoDTO, 0)
	err := x.SQL(rawSql, query.OrgId, query.DashboardId).Find(&query.Result)

	return err
}

func GetAllAlertEvalData(alertId int64) (alerteval []*models.AlertEvalData, err error) {
	err = x.SQL("SELECT * FROM alert_eval_data where alert_id = ?;", alertId).Find(&alerteval)
	return
}

func GetAlertingAlertEvalData(alertId int64) (alerteval []*models.AlertEvalData, err error) {
	err = x.SQL("SELECT * FROM alert_eval_data where alert_id = ? and eval_matches_value IS NOT NULL;", alertId).Find(&alerteval)
	return
}

func getAckStatus(id int64) (status bool, err error) {
	rows, err := x.QueryString(
		"SELECT acknowledged FROM alert_eval_data WHERE id = ?",
		id,
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(rows) > 0 {
		// fmt.Println("acknowledged", rows[0]["acknowledged"])
		status = rows[0]["acknowledged"] == "true"
	}
	return
}

func GetAckStatusForIds(id []int64) (ackStatus []*models.AlertEvalDataAckId, err error) {
	err = x.Table("alert_eval_data").In("alert_id", id).Find(&ackStatus)
	return
}

func SetAckForId(id int64, status bool) (err error) {
	_, err = x.Table("alert_eval_data").ID(id).Cols("acknowledged").Update(&models.AlertEvalData{Acknowledged: &status})
	return
}

func UpdateAlertEvalData(alerteval *models.AlertEvalData) (err error) {
	if alerteval.EvalMatchesTagsDeviceIp == "" {
		_, err = x.Exec(`UPDATE alert_eval_data
                        SET eval_matches_value          = ?,
						    eval_matches_tags_hostname  = ?,
                            eval_matches_tags           = ?,
                            alert_state                 = ?,
                            alert_new_state_date        = ?,
                            metric_type                 = ?,
                            metric_unit                 = ?,
                            alert_count                 = coalesce(alert_count,0) + 1,
                            alert_message               = ?,
                            alert_metric                = ?
                      WHERE alert_id                    = ?
                        AND eval_matches_metric         = ?;`,
			alerteval.EvalMatchesValue,
			alerteval.EvalMatchesTagsHostname,
			alerteval.EvalMatchesTags,
			alerteval.AlertState,
			time.Now().UTC(),
			alerteval.MetricType,
			alerteval.MetricUnit,
			alerteval.AlertMessage,
			alerteval.AlertMetric,
			alerteval.AlertId,
			alerteval.EvalMatchesMetric,
		)
	} else {
		_, err = x.Exec(`UPDATE alert_eval_data
                        SET eval_matches_value          = ?,
                            eval_matches_tags_device_ip = ?,
                            eval_matches_tags_hostname  = ?,
                            eval_matches_tags           = ?,
                            alert_state                 = ?,
                            alert_new_state_date        = ?,
                            metric_type                 = ?,
                            metric_unit                 = ?,
                            alert_count                 = coalesce(alert_count,0) + 1,
                            alert_message               = ?,
                            alert_metric                = ?
                      WHERE alert_id                    = ?
                        AND eval_matches_metric         = ?;`,
			alerteval.EvalMatchesValue,
			alerteval.EvalMatchesTagsDeviceIp,
			alerteval.EvalMatchesTagsHostname,
			alerteval.EvalMatchesTags,
			alerteval.AlertState,
			time.Now().UTC(),
			alerteval.MetricType,
			alerteval.MetricUnit,
			alerteval.AlertMessage,
			alerteval.AlertMetric,
			alerteval.AlertId,
			alerteval.EvalMatchesMetric,
		)
	}
	if err != nil {
		return
	}
	rows, err := x.QueryString(
		"SELECT id FROM alert_eval_data WHERE alert_id = ? AND eval_matches_metric = ?", alerteval.AlertId, alerteval.EvalMatchesMetric,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	if len(rows) > 0 {
		alerteval.Id, err = strconv.ParseInt(rows[0]["id"], 10, 64)
	}

	// fmt.Println("alerteval", err, alerteval.EvalMatchesMetric, alerteval.AlertId, alerteval)
	return
}

func AddAlertEvalData(alerteval *models.AlertEvalData) (id int64, err error) {
	_, err = x.Exec(`INSERT INTO alert_eval_data
                    (
                        alert_id,
                        org_id,
                        eval_matches_value,
                        eval_matches_metric,
                        eval_matches_tags_device_ip,
                        eval_matches_tags_hostname,
                        eval_matches_tags,
                        alert_state,
                        alert_new_state_date,
                        metric_type,
                        metric_unit,
                        alert_count,
                        alert_message,
                        alert_metric
                    )
                    VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,

		alerteval.AlertId,
		alerteval.OrgId,
		alerteval.EvalMatchesValue,
		alerteval.EvalMatchesMetric,
		alerteval.EvalMatchesTagsDeviceIp,
		alerteval.EvalMatchesTagsHostname,
		alerteval.EvalMatchesTags,
		alerteval.AlertState,
		alerteval.AlertNewStateDate,
		alerteval.MetricType,
		alerteval.MetricUnit,
		1,
		alerteval.AlertMessage,
		alerteval.AlertMetric,
	)
	if err != nil {
		return
	}
	_, err = x.Table("alert_eval_data").Where("eval_matches_metric = ? AND alert_id = ?", alerteval.EvalMatchesMetric, alerteval.AlertId).Select("id").Get(&id)
	return
}

func GetEvalMatchesMericMap(alerteval []*models.AlertEvalData) (alertevalMap map[string]bool) {
	alertevalMap = make(map[string]bool)
	for _, v := range alerteval {
		alertevalMap[v.EvalMatchesMetric] = true
	}
	return
}

type alertData struct {
	metricType string
	metricUnit string
	message    string
	// status     bool
	metric string
}

func SaveAlertEvalData(alerteval []models.AlertEvalData, AlertRuleTags []*models.Tag) (err error) {
	// fmt.Println("SaveAlertEvalData", alerteval)
	if (len(alerteval)) <= 0 {
		return
	}
	existingEvalData, err := GetAllAlertEvalData(alerteval[0].AlertId)
	if err != nil {
		return
	}
	var alertData alertData
	existingEvalMap := GetEvalMatchesMericMap(existingEvalData)
	err = getDetailsFromAlert(alerteval[0].AlertId, &alertData)
	if err != nil {
		return
	}
	dismissAck := true
	for _, val := range AlertRuleTags {
		if val.Key == "AlertReminderAutoReArm" && val.Value == "dismissAck" {
			dismissAck = false
		}
	}
	// fmt.Println("dismissAck", dismissAck)
	for _, v := range alerteval {
		v.MetricType = alertData.metricType
		v.MetricUnit = alertData.metricUnit
		v.AlertMessage = alertData.message
		v.AlertMetric = alertData.metric
		v.AlertNewStateDate = time.Now().UTC()
		// v := v
		if existingEvalMap[v.EvalMatchesMetric] {
			// _, err = x.Table("alert_eval_data").Where("id=?", v.Id).Update(v)
			if v.Annotation != "" {
				err = UpdateAlertEvalData(&v)
				if err != nil {
					return
				}
				// fmt.Println(" v.Annotation", v.Annotation)
				if v.Annotation == "(OK)" {
					status, _ := getAckStatus(v.Id)
					// fmt.Println("status", v.Id, status, !dismissAck && status, err)

					if !dismissAck && status {
						SetAckForId(v.Id, false)
						// fmt.Println("err 2", err)
					}
				}
			}
		} else {
			// _, err = x.Insert(v)
			v.Id, err = AddAlertEvalData(&v)
			if err != nil {
				return
			}
		}
		if v.Annotation != "" && v.Annotation != "(Reminder)" {
			err = AddAlertEvalDataHist(&v)
			if err != nil {
				return
			}
		}
	}
	return
}

func getDetailsFromAlert(alertId int64, alertData *alertData) (err error) {
	var alert models.Alert
	metrics := simplejson.NewArray()
	// var metrics *simplejson.Json
	has, err := x.Id(alertId).Cols("settings,message").Get(&alert)
	if err != nil {
		return
	}
	if !has {
		return fmt.Errorf("no alert data found with ID %d", alertId)
	}
	if alertRuleTags := alert.Settings.Get("alertRuleTags"); alertRuleTags != nil {
		alertData.metricType = alertRuleTags.Get("MetricType").MustString()
		alertData.metricUnit = alertRuleTags.Get("MetricUnit").MustString()
	}
	alertData.message = alert.Message
	// conditions, err := alert.Settings.GetPath("conditions").Array()
	// if err != nil {
	// 	return fmt.Errorf("unable to parse alert settings conditions %d", alertId)
	// }
	for _, v := range alert.Settings.GetPath("conditions").MustArray() {
		metric := simplejson.NewFromAny(v).GetPath("query", "model", "metrics")
		// enc, _ := metric.Encode()
		// fmt.Println(string(enc))
		metrics.AppendArray(metric)
		break
	}
	encoded, err := metrics.Encode()
	if err != nil {
		return fmt.Errorf("unable to get metric from alert %d %s", alertId, err.Error())
	}
	alertData.metric = string(encoded)
	return
}

func GetAllAlertEvalDataHist(alertId int64) (alerteval []*models.AlertEvalData, err error) {
	err = x.SQL("SELECT * FROM alert_eval_data_history where alert_id = ?;", alertId).Find(&alerteval)
	return
}

func AddAlertEvalDataHist(alerteval *models.AlertEvalData) (err error) {
	_, err = x.Exec(`INSERT INTO alert_eval_data_history
					(
						alert_eval_data_id,
						eval_matches_value,
						alert_state,
						alert_new_state_date,
						annotation
					)
					VALUES (?,?,?,?,?)`,
		alerteval.Id,
		alerteval.EvalMatchesValue,
		alerteval.AlertState,
		alerteval.AlertNewStateDate,
		alerteval.Annotation,
	)
	return
}

// func AddAlertEvalDataHist(alerteval *models.AlertEvalData) (err error) {
// 	if alerteval.Annotation == "(New)" {
// 		// insert
// 		_, err = x.Exec(`INSERT INTO alert_eval_data_history
//                     (
//                         alert_eval_data_id,
//                         eval_matches_value,
//                         alert_state,
//                         alert_new_state_date,
//                         annotation,
//                         incident_count,
//                         date_created
//                     )
//                     VALUES (?,?,?,?,?,?,?)`,
// 			alerteval.Id,
// 			alerteval.EvalMatchesValue,
// 			alerteval.AlertState,
// 			alerteval.AlertNewStateDate,
// 			alerteval.Annotation,
// 			1,
// 			alerteval.AlertNewStateDate,
// 		)
// 	} else if alerteval.Annotation == "(OK)" {
// 		// fmt.Println("(OK)", alerteval.EvalMatchesMetric)
// 		// update date_closed , annotation
// 		// dont update AlertNewStateDate , consider it is last_incident_date
// 		_, err = x.Exec(`UPDATE  alert_eval_data_history
//                             SET  alert_state          = ?,
//                                  date_closed          = ?,
//                                  annotation           = ?
//                           FROM   (
//                                         SELECT  id
//                                           FROM  alert_eval_data_history
//                                          WHERE  alert_eval_data_id  = ?
//                                       ORDER BY  alert_new_state_date DESC LIMIT 1
//                                  ) AS sub
//                          WHERE   alert_eval_data_history.id = sub.id;`,
// 			alerteval.AlertState,
// 			alerteval.AlertNewStateDate,
// 			alerteval.Annotation,
// 			alerteval.Id,
// 		)
// 	} else {
// 		// update annotation,alert_new_state_date,alert_state  increment incident_count
// 		_, err = x.Exec(`UPDATE  alert_eval_data_history
//                             SET  incident_count       = incident_count + 1 ,
//                                  alert_state          = ?,
//                                  alert_new_state_date = ?,
//                                  annotation           = ?
//                           FROM  (
//                                             SELECT  id
//                                               FROM  alert_eval_data_history
//                                              WHERE  alert_eval_data_id  = ?
//                                           ORDER BY  alert_new_state_date DESC LIMIT 1
//                                 ) AS sub
//                          WHERE   alert_eval_data_history.id = sub.id;`,
// 			alerteval.AlertState,
// 			alerteval.AlertNewStateDate,
// 			alerteval.Annotation,
// 			alerteval.Id,
// 		)
// 	}
// 	if err != nil {
// 		err = errors.New("AddAlertEvalDataHist: " + err.Error())
// 	}
// 	return
// }

// func AddAlertEvalDataHist(alerteval *models.AlertEvalData) (err error) {
//     _, err = x.Exec(`INSERT INTO alert_eval_data_history
//                     (
//                         alert_eval_data_id,
//                         alert_id,
//                         org_id,
//                         eval_matches_value,
//                         eval_matches_metric,
//                         eval_matches_tags_device_ip,
//                         eval_matches_tags_hostname,
//                         eval_matches_tags,
//                         alert_state,
//                         alert_new_state_date,
//                         metric_type,
//                         metric_unit,
//                         alert_message,
//                         alert_metric
//                     )
//                     VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
//         alerteval.Id,
//         alerteval.AlertId,
//         alerteval.OrgId,
//         alerteval.EvalMatchesValue,
//         alerteval.EvalMatchesMetric,
//         alerteval.EvalMatchesTagsDeviceIp,
//         alerteval.EvalMatchesTagsHostname,
//         alerteval.EvalMatchesTags,
//         alerteval.AlertState,
//         alerteval.AlertNewStateDate,
//         alerteval.MetricType,
//         alerteval.MetricUnit,
//         alerteval.AlertMessage,
//         alerteval.AlertMetric,
//     )
//     return
// }

// AcknowledgeAlertByMetric finds an alert evaluation by alertId and metric name and marks it as acknowledged.
// This is used for login-based acknowledgment (no token required).
// Returns the alert eval data if found and successfully acknowledged, or an error.
func AcknowledgeAlertByMetric(alertId int64, metricName string, ackValue float64) (*models.AlertEvalData, error) {
	// Find the alert_eval_data record by alert_id and metric name
	var alertEval models.AlertEvalData
	has, err := x.Where("alert_id = ? AND eval_matches_metric = ?", alertId, metricName).Get(&alertEval)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrAckNotFound
	}

	// Check if already acknowledged
	if *alertEval.Acknowledged {
		return nil, ErrAckAlreadyDone
	}

	// Update the acknowledgment status
	_, err = x.Exec(`UPDATE alert_eval_data 
					 SET acknowledged = ?, 
					     ack_value = ?
					 WHERE id = ?`,
		true,
		ackValue,
		alertEval.Id,
	)
	if err != nil {
		return nil, err
	}
	val := true
	// Reload the updated record
	alertEval.Acknowledged = &val
	alertEval.AckValue.Float64 = ackValue
	alertEval.AckValue.Valid = true

	return &alertEval, nil
}

func RevokeAlertAckByMetric(alertId int64, metricName string, ackValue float64) (*models.AlertEvalData, error) {
	// Find the alert_eval_data record by alert_id and metric name
	var alertEval models.AlertEvalData
	has, err := x.Where("alert_id = ? AND eval_matches_metric = ?", alertId, metricName).Get(&alertEval)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, ErrAckNotFound
	}

	// Check if already revoked
	if !*alertEval.Acknowledged {
		return nil, ErrAckAlreadyDone
	}

	// Update the acknowledgment status
	_, err = x.Exec(`UPDATE  alert_eval_data 
                        SET  acknowledged = ?, 
                             ack_value    = ?
                      WHERE  id           = ?`,
		false,
		ackValue,
		alertEval.Id,
	)
	if err != nil {
		return nil, err
	}
	val := false
	// Reload the updated record
	alertEval.Acknowledged = &val
	alertEval.AckValue.Float64 = ackValue
	alertEval.AckValue.Valid = true

	return &alertEval, nil
}

func GetAlertsForReminders() (alerts []*models.Alert, err error) {
	err = x.SQL("SELECT * FROM alert WHERE state <> 'ok';").Find(&alerts)
	return
}

func GetAlertForReminder(id int64) (alert *models.Alert, err error) {
	var alerts []*models.Alert
	err = x.SQL("SELECT * FROM alert WHERE id = ? AND state <> 'ok';", id).Find(&alerts)
	if err == nil && len(alerts) > 0 {
		return alerts[0], nil
	}
	return
}

func GetAlertEvalDataForReminders() (alertEvals []*models.AlertEvalData, err error) {
	err = x.SQL("SELECT * FROM public.alert_eval_data WHERE annotation IS NOT NULL AND annotation <> '(OK)';").Find(&alertEvals)
	return
}

// AcknowledgeAlertByToken finds an alert evaluation by its token hash and marks it as acknowledged.
// Returns the alert eval data if found and successfully acknowledged, or an error.
// NOTE: Currently not used - kept for potential future token-based acknowledgment
// func AcknowledgeAlertByToken(tokenHash string, ackValue float64) (*models.AlertEvalData, error) {
// 	// Find the alert_eval_data record by token hash
// 	var alertEval models.AlertEvalData
// 	has, err := x.Where("ack_token_hash = ?", tokenHash).Get(&alertEval)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if !has {
// 		return nil, errors.New("alert not found for provided token")
// 	}

// 	// Check if already acknowledged
// 	if *alertEval.Acknowledged {
// 		return nil, errors.New("alert already acknowledged")
// 	}

// 	// Update the acknowledgment status
// 	_, err = x.Exec(`UPDATE alert_eval_data
// 					 SET acknowledged = ?,
// 					     ack_value = ?
// 					 WHERE id = ?`,
// 		true,
// 		ackValue,
// 		alertEval.Id,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}

// 	val := true
// 	// Reload the updated record
// 	alertEval.Acknowledged = &val
// 	alertEval.AckValue.Float64 = ackValue
// 	alertEval.AckValue.Valid = true

// 	return &alertEval, nil
// }

// GetAlertEvalDataByTokenHash retrieves an alert evaluation record by its token hash.
// This is useful for looking up alert details before acknowledgment.
// func GetAlertEvalDataByTokenHash(tokenHash string) (*models.AlertEvalData, error) {
// 	var alertEval models.AlertEvalData
// 	has, err := x.Where("ack_token_hash = ?", tokenHash).Get(&alertEval)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if !has {
// 		return nil, fmt.Errorf("alert not found for provided token")
// 	}
// 	return &alertEval, nil
// }
