package sqlstore

import (
	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/models"
)

func init() {
	bus.AddHandler("sql", GetSilences)
	bus.AddHandler("sql", GetSilencesById)
	bus.AddHandler("sql", AddSilences)
	bus.AddHandler("sql", UpdateSilences)
}

func GetSilences(query *models.GetSilencesQuery) error {
	var silences models.Silences
	has, err := x.Get(&silences)
	// fmt.Println("has, err", has, err)
	if !has {
		query.Result = nil
		return nil
	}
	query.Result = &silences
	return err
}

func GetSilencesById(query *models.GetSilencesByIdQuery) error {
	silences := models.Silences{Id: query.Id}
	has, err := x.Get(&silences)
	if !has {
		return models.ErrSilencesNotFound
	}
	query.Result = &silences
	return err
}

func AddSilences(query *models.AddSilencesCommand) error {
	query.OrgId = 1
	// silences := models.Silences{
	// 	OrgId:        query.OrgId,
	// 	Active:       query.Active,
	// 	Timezone:     query.Timezone,
	// 	StartEntryId: query.StartEntryId,
	// 	EndEntryId:   query.EndEntryId,
	// 	StartSecond:  query.StartSecond,
	// 	StartMinute:  query.StartMinute,
	// 	StartHour:    query.StartHour,
	// 	EndSecond:    query.EndSecond,
	// 	EndMinute:    query.EndMinute,
	// 	EndHour:      query.EndHour,
	// 	DayMonth:     query.DayMonth,
	// 	Month:        query.Month,
	// 	DayWeek:      query.DayWeek,
	// }
	_, err := x.Insert(&query.Silences)
	// if err != nil {
	// 	return err
	// }
	// has, err := x.Get(&silences)
	// if !has {
	// 	return models.ErrSilencesNotFound
	// }
	query.Result = &query.Silences
	return err
}

func UpdateSilences(query *models.UpdateSilencesCommand) error {
	query.OrgId = 1
	// fmt.Println(query.Silences.Id)
	_, err := x.ID(query.Silences.Id).AllCols().Update(&query.Silences)
	// if err != nil {
	// 	return err
	// }
	// has, err := x.Get(&silences)
	// if !has {
	// 	return models.ErrSilencesNotFound
	// }
	query.Result = &query.Silences
	return err
}
