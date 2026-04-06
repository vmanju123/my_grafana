package api

import (
	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/silences"
)

var silencesLogger = log.New("silences")

func GetSilences(c *models.ReqContext) Response {
	query := models.GetSilencesQuery{}
	if err := bus.Dispatch(&query); err != nil {
		silencesLogger.Error(err.Error())
		return Error(500, "Failed to query silences", err)
	}

	return JSON(200, &query.Result)
}

func AddSilences(c *models.ReqContext, cmd models.AddSilencesCommand) Response {
	var err error
	cmd.StartEntryId, cmd.EndEntryId, err = silences.NewSilencesCron().Add(cmd.Silences)
	if err != nil {
		return Error(500, "Failed to add silences", err)
	}
	// fmt.Println("api entry_id", cmd.StartEntryId, cmd.EndEntryId)
	if err := bus.Dispatch(&cmd); err != nil {
		silencesLogger.Error(err.Error())
		silencesLogger.Error("Failed add silences after starting jobs")
		return Error(500, "Failed to add silences", err)
	}
	return JSON(200, &cmd.Result)
}

func UpdateSilences(c *models.ReqContext, cmd models.UpdateSilencesCommand) Response {
	var err error

	query := models.GetSilencesQuery{}
	if err := bus.Dispatch(&query); err != nil {
		silencesLogger.Error(err.Error())
		return Error(500, "Failed to query silences", err)
	}

	cmd.Silences.StartEntryId = query.Result.StartEntryId
	cmd.Silences.EndEntryId = query.Result.EndEntryId

	cmd.StartEntryId, cmd.EndEntryId, err = silences.NewSilencesCron().Update(cmd.Silences)
	if err != nil {
		return Error(500, "Failed to add silences", err)
	}
	// fmt.Println("updatesilences entry_id", cmd.StartEntryId, cmd.EndEntryId)
	if err := bus.Dispatch(&cmd); err != nil {
		silencesLogger.Error(err.Error())
		silencesLogger.Error("Failed update silences entry_id after starting jobs")
		return Error(500, "Failed to update silences", err)
	}
	return JSON(200, &cmd.Result)
}
