package sqlstore

import (
	"time"

	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/models"
	"xorm.io/xorm"
)

func init() {
	bus.AddHandler("sql", AddMaintenance)
	bus.AddHandler("sql", UpdateMaintenance)
	bus.AddHandler("sql", DeleteMaintenance)
	bus.AddHandler("sql", DeleteOldMaintenance)
	bus.AddHandler("sql", GetMaintenance)
	bus.AddHandler("sql", GetActiveMaintenance)
	bus.AddHandler("sql", GetUpcomingMaintenance)
}

func AddMaintenance(cmd *models.AddMaintenanceCommand) error {
	return inTransaction(func(sess *DBSession) error {
		maintenance := models.Maintenance{
			OrgId:             cmd.OrgId,
			Name:              cmd.Name,
			StartTime:         cmd.StartTime,
			EndTime:           cmd.EndTime,
			Endpoints:         cmd.Endpoints,
			EndpointType:      cmd.EndpointType,
			AlertsImpacted:    cmd.AlertsImpacted,
			Team:              cmd.Team,
			ResolvedEndpoints: cmd.ResolvedEndpoints,
			Created:           time.Now(),
			Updated:           time.Now(),
		}

		if _, err := sess.Insert(&maintenance); err != nil {
			return err
		}

		cmd.Result = &maintenance
		return nil
	})
}

func UpdateMaintenance(cmd *models.UpdateMaintenanceCommand) error {
	return inTransaction(func(sess *DBSession) error {
		maintenance := models.Maintenance{
			Id:                cmd.Id,
			OrgId:             cmd.OrgId,
			Name:              cmd.Name,
			StartTime:         cmd.StartTime,
			EndTime:           cmd.EndTime,
			Endpoints:         cmd.Endpoints,
			EndpointType:      cmd.EndpointType,
			AlertsImpacted:    cmd.AlertsImpacted,
			Team:              cmd.Team,
			ResolvedEndpoints: cmd.ResolvedEndpoints,
			Updated:           time.Now(),
		}

		// Update only provided fields? Or all? Usually UpdateCommand implies full update or specified fields.
		// For simplicity, we assume full update of editable fields.
		if _, err := sess.ID(cmd.Id).Update(&maintenance); err != nil {
			return err
		}

		cmd.Result = &maintenance
		return nil
	})
}

func DeleteMaintenance(cmd *models.DeleteMaintenanceCommand) error {
	return inTransaction(func(sess *DBSession) error {
		if _, err := sess.Exec("DELETE FROM maintenance WHERE id = ? AND org_id = ?", cmd.Id, cmd.OrgId); err != nil {
			return err
		}
		return nil
	})
}

func DeleteOldMaintenance(cmd *models.DeleteOldMaintenanceCommand) error {
	return inTransaction(func(sess *DBSession) error {
		if _, err := sess.Exec("DELETE FROM maintenance WHERE end_time < ?", cmd.Timestamp); err != nil {
			return err
		}
		return nil
	})
}

func GetMaintenance(query *models.GetMaintenanceQuery) error {
	var maintenance models.Maintenance
	has, err := x.Where("id = ? AND org_id = ?", query.Id, query.OrgId).Get(&maintenance)
	if err != nil {
		return err
	}
	if !has {
		return models.ErrMaintenanceNotFound
	}

	query.Result = &maintenance
	return nil
}

func GetActiveMaintenance(query *models.GetActiveMaintenanceQuery) error {
	var maintenances []*models.Maintenance
	// Find records where StartTime <= Timestamp AND EndTime >= Timestamp
	err := x.Where("org_id = ? AND start_time <= ? AND end_time >= ?", query.OrgId, query.Timestamp, query.Timestamp).Find(&maintenances)
	if err != nil {
		return err
	}

	query.Result = maintenances
	return nil
}

func GetUpcomingMaintenance(query *models.GetUpcomingMaintenanceQuery) error {
	var maintenances []*models.Maintenance
	// Find records where EndTime > Now, ordered by StartTime
	now := time.Now().Unix()

	// If OrgId is 0, we assume it's a system-wide fetch (for cache), so we ignore org_id filter
	var sess *xorm.Session
	if query.OrgId == 0 {
		sess = x.Where("end_time > ?", now).Asc("start_time")
	} else {
		sess = x.Where("org_id = ? AND end_time > ?", query.OrgId, now).Asc("start_time")
	}

	if query.Limit > 0 {
		sess.Limit(query.Limit)
	}

	err := sess.Find(&maintenances)
	if err != nil {
		return err
	}

	query.Result = maintenances
	return nil
}
