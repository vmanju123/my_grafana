package reporting

import (
	"github.com/grafana/grafana/pkg/models"
	cron "github.com/robfig/cron/v3"
)

func (r *Report) runReportJob(rconfig models.ReportConfig) {
	cronExp := "CRON_TZ=" + rconfig.TimeZone +
		" " + rconfig.Seconds +
		" " + rconfig.Minute +
		" " + rconfig.Hour +
		" " + rconfig.DayMonth +
		" " + rconfig.Month +
		" " + rconfig.DayWeek
	entryID1, _ := r.cron.AddFunc(cronExp, func() { go r.report_process(rconfig.ReportId, false) })
	if postgresFlag {
		updateEntryIdPg(rconfig.ReportId, int(entryID1))
	} else {
		updateEntryId(rconfig.ReportId, int(entryID1))
	}
}

func (r *Report) ModifyReportJob(rconfig models.ReportConfig) {
	if rconfig.State {
		r.removeReportJob(rconfig.ReportId)
		r.runReportJob(rconfig)
	} else {
		r.removeReportJob(rconfig.ReportId)
	}
}

func (r *Report) start_report_jobs() {
	var recrs []models.ReportConfig
	if postgresFlag {
		recrs = getAllEnabledReportsPg()
	} else {
		recrs = getAllEnabledReports()
	}
	for _, rec := range recrs {
		if rec.EntryId > 0 {
			// fmt.Println(11, i, rec.State, rec.EntryId)
			r.runReportJob(rec)
		}
	}
}

func (r *Report) removeReportJob(id string) {
	var entryId int
	if postgresFlag {
		entryId = getEntryIdPg(id)
	} else {
		entryId = getEntryId(id)
	}

	r.cron.Remove(cron.EntryID(entryId))

	if postgresFlag {
		updateEntryIdPg(id, 0)
	} else {
		updateEntryId(id, 0)
	}
}
