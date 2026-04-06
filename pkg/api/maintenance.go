package api

import (
	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/maintenance"
)

// List upcoming maintenance
func GetMaintenance(c *models.ReqContext) Response {
	query := models.GetUpcomingMaintenanceQuery{OrgId: c.OrgId, Limit: 100}

	if err := bus.Dispatch(&query); err != nil {
		return Error(500, "Failed to get maintenance records", err)
	}

	return JSON(200, query.Result)
}

func CreateMaintenance(c *models.ReqContext, cmd models.AddMaintenanceCommand) Response {
	cmd.OrgId = c.OrgId
	if err := bus.Dispatch(&cmd); err != nil {
		return Error(500, "Failed to create maintenance", err)
	}

	// Notify valid service to refresh cache
	if service, ok := maintenance.GetService(); ok {
		service.UpdateParams()
	}

	return JSON(200, cmd.Result)
}

func UpdateMaintenance(c *models.ReqContext, cmd models.UpdateMaintenanceCommand) Response {
	cmd.OrgId = c.OrgId
	cmd.Id = c.ParamsInt64(":id")

	if err := bus.Dispatch(&cmd); err != nil {
		return Error(500, "Failed to update maintenance", err)
	}

	if service, ok := maintenance.GetService(); ok {
		service.UpdateParams()
	}

	return JSON(200, cmd.Result)
}

func DeleteMaintenance(c *models.ReqContext) Response {
	cmd := models.DeleteMaintenanceCommand{OrgId: c.OrgId, Id: c.ParamsInt64(":id")}

	if err := bus.Dispatch(&cmd); err != nil {
		return Error(500, "Failed to delete maintenance", err)
	}

	if service, ok := maintenance.GetService(); ok {
		service.UpdateParams()
	}

	return JSON(200, map[string]interface{}{"message": "Maintenance deleted"})
}
