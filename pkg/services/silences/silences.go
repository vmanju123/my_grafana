package silences

import (
	"fmt"

	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/infra/log"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/registry"
	cron "github.com/robfig/cron/v3"
)

func init() {
	registry.RegisterService(&SilencesCronImpl{})
}

var silence *SilencesCronImpl

func (s *SilencesCronImpl) Init() error {
	s.log = log.New("silences")
	s.cron = cron.New(cron.WithSeconds())
	s.cron.Start()
	silence = s
	s.StartJobs()
	return nil
}

type SilencesCron interface {
	Add(silences models.Silences) (StartEntryId, EndEntryId int, err error)
	Update(silences models.Silences) (StartEntryId, EndEntryId int, err error)
	// Stop(StartEntryId, EndEntryId int)
}

type SilencesCronImpl struct {
	log  log.Logger
	cron *cron.Cron
}

func NewSilencesCron() SilencesCron {
	return silence
}

func (si *SilencesCronImpl) StartJobs() {
	query := models.GetSilencesQuery{}
	if err := bus.Dispatch(&query); err != nil {
		si.log.Error("Failed to get silences", err.Error())
		return
	}

	if query.Result == nil {
		si.log.Info("silence not configured")
		return
	}

	silences := query.Result
	silences.StartSecond = "0"
	silences.EndSecond = "0"
	go si.endSilence()
	si.log.Info("creating new silence", silences)

	if silences.Active {
		cronExp := "CRON_TZ=" + silences.Timezone +
			" " + silences.StartSecond +
			" " + silences.StartMinute +
			" " + silences.StartHour +
			" " + silences.DayMonth +
			" " + silences.Month +
			" " + silences.DayWeek
		s_entry_id, err1 := si.cron.AddFunc(cronExp, func() { go si.startSilence() })
		if err1 != nil {
			si.log.Error("Failed start start_silence job", err1)
			return
		}
		StartEntryId := int(s_entry_id)
		si.log.Info("created new start_silence job, entry_id:" + fmt.Sprintf("%d", StartEntryId))

		cronExp = "CRON_TZ=" + silences.Timezone +
			" " + silences.EndSecond +
			" " + silences.EndMinute +
			" " + silences.EndHour +
			" " + silences.DayMonth +
			" " + silences.Month +
			" " + silences.DayWeek
		e_entry_id, err1 := si.cron.AddFunc(cronExp, func() { go si.endSilence() })
		if err1 != nil {
			si.log.Error("Failed start end_silence job", err1)
			return
		}
		EndEntryId := int(e_entry_id)
		si.log.Info("created new end_silence job, entry_id" + fmt.Sprintf("%d", EndEntryId))

		silences.StartEntryId = StartEntryId
		silences.EndEntryId = EndEntryId
		uptcmd := models.UpdateSilencesCommand{
			Silences: *silences,
		}
		if err := bus.Dispatch(&uptcmd); err != nil {
			si.log.Error("Failed update silences entry_id after starting jobs: " + err.Error())
			return
		}
	} else {
		si.log.Info("silences are not active")
		return
	}

}

func (si *SilencesCronImpl) Add(silences models.Silences) (StartEntryId, EndEntryId int, err error) {
	si.log.Info("creating new silence", silences)
	silences.StartSecond = "0"
	silences.EndSecond = "0"

	cronExp := "CRON_TZ=" + silences.Timezone +
		" " + silences.StartSecond +
		" " + silences.StartMinute +
		" " + silences.StartHour +
		" " + silences.DayMonth +
		" " + silences.Month +
		" " + silences.DayWeek
	fmt.Println("si.cron", si.cron, cronExp)
	s_entry_id, err := si.cron.AddFunc(cronExp, func() { go si.startSilence() })
	if err != nil {
		si.log.Error("Failed start start_silence job", err)
		return
	}
	StartEntryId = int(s_entry_id)
	si.log.Info("created new start_silence job, entry_id" + fmt.Sprintf("%d", StartEntryId))

	cronExp = "CRON_TZ=" + silences.Timezone +
		" " + silences.EndSecond +
		" " + silences.EndMinute +
		" " + silences.EndHour +
		" " + silences.DayMonth +
		" " + silences.Month +
		" " + silences.DayWeek
	e_entry_id, err := si.cron.AddFunc(cronExp, func() { go si.endSilence() })
	if err != nil {
		si.log.Error("Failed start end_silence job", err)
		return
	}
	EndEntryId = int(e_entry_id)
	si.log.Info("created new end_silence job, entry_id:" + fmt.Sprintf("%d", EndEntryId))

	return
}

func (si *SilencesCronImpl) Update(silences models.Silences) (StartEntryId, EndEntryId int, err error) {
	si.log.Info("updating silence", silences.Id)
	si.log.Info("removing job start_silence", silences.StartEntryId)
	si.log.Info("removing job end_silence", silences.EndEntryId)

	si.cron.Remove(cron.EntryID(silences.StartEntryId))
	si.cron.Remove(cron.EntryID(silences.EndEntryId))
	si.log.Info("activating all alerts")
	go si.endSilence()
	silences.StartSecond = "0"
	silences.EndSecond = "0"

	if silences.Active {
		cronExp := "CRON_TZ=" + silences.Timezone +
			" " + silences.StartSecond +
			" " + silences.StartMinute +
			" " + silences.StartHour +
			" " + silences.DayMonth +
			" " + silences.Month +
			" " + silences.DayWeek
		s_entry_id, err1 := si.cron.AddFunc(cronExp, func() { go si.startSilence() })
		if err1 != nil {
			si.log.Error("Failed start start_silence job", err1)
			return 0, 0, err1
		}
		StartEntryId = int(s_entry_id)
		si.log.Info("created new start_silence job, entry_id:" + fmt.Sprintf("%d", StartEntryId))

		cronExp = "CRON_TZ=" + silences.Timezone +
			" " + silences.EndSecond +
			" " + silences.EndMinute +
			" " + silences.EndHour +
			" " + silences.DayMonth +
			" " + silences.Month +
			" " + silences.DayWeek
		e_entry_id, err1 := si.cron.AddFunc(cronExp, func() { go si.endSilence() })
		if err1 != nil {
			si.log.Error("Failed start end_silence job", err1)
			return 0, 0, err1
		}
		EndEntryId = int(e_entry_id)
		si.log.Info("created new end_silence job, entry_id" + fmt.Sprintf("%d", EndEntryId))
	} else {
		si.log.Info("deactivating silences, silences.Active: " + fmt.Sprintf("%v", silences.Active))
		return 0, 0, nil
	}

	return
}

// func (si *SilencesCronImpl) Stop(StartEntryId, EndEntryId int) {
// 	si.cron.Remove(cron.EntryID(StartEntryId))
// 	si.cron.Remove(cron.EntryID(EndEntryId))
// 	go si.endSilence()
// }

func (si *SilencesCronImpl) startSilence() {
	si.log.Info("startSilence()")
	updateCmd := models.PauseAllAlertCommand{
		Paused: true,
	}

	if err := bus.Dispatch(&updateCmd); err != nil {
		si.log.Error("Failed to pause alerts", err)
		return
	}

	var response models.AlertStateType = models.AlertStatePending
	pausedState := "un paused"
	if updateCmd.Paused {
		response = models.AlertStatePaused
		pausedState = "paused"
	}
	si.log.Info("state:" + string(response) + ", message:alerts " + pausedState + ", alertsAffected:" + fmt.Sprintf("%d", updateCmd.ResultCount))

}

func (si *SilencesCronImpl) endSilence() {
	si.log.Info("endSilence()")
	updateCmd := models.PauseAllAlertCommand{
		Paused: false,
	}

	if err := bus.Dispatch(&updateCmd); err != nil {
		si.log.Error("Failed to pause alerts", err)
		return
	}

	var response models.AlertStateType = models.AlertStatePending
	pausedState := "un paused"
	if updateCmd.Paused {
		response = models.AlertStatePaused
		pausedState = "paused"
	}
	si.log.Info("state:" + string(response) + ", message:alerts " + pausedState + ", alertsAffected:" + fmt.Sprintf("%d", updateCmd.ResultCount))
}
