package alerting

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/grafana/grafana/pkg/components/null"
	"github.com/grafana/grafana/pkg/components/simplejson"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/rendering"
	"github.com/grafana/grafana/pkg/services/sqlstore"
	"github.com/grafana/grafana/pkg/setting"
)

var reminder *alertReminder
var Reminder alertReminderInf
var reminderLocal alertReminderInfL
var alertsUpdated atomic.Bool

type evalReminders struct {
	alert_eval_time *time.Time
	interval        *int64
	evalCtx         *EvalContext
	alertId         *int64
}

type alertReminder struct {
	activeReminders map[int64][]*evalReminders
	lock            sync.RWMutex
	notifier        *notificationService
	log             log.Logger
}

type alertReminderInf interface {
	Add(interval, alertId int64, alert_eval_time time.Time, evalCtx EvalContext) (added bool)
	Update(interval, alertId int64, alert_eval_time time.Time, evalCtx EvalContext) (updated bool)
	Remove(evalId int64) (removed bool)
	UpdateAck(aalertId int64, alertMetric string, ack bool) (updated bool)
}

type alertReminderInfL interface {
	Clean(epoch int64)
	CleanAll()
	CheckAndSendNotification(epoch int64)
}

func initReminders(ctx context.Context, renderService rendering.Service) error {
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("reminder scheduler panic: stopping reminderTicker", "error", err, "stack", log.Stack(1))
		}
	}()

	reminder = newReminder(renderService)
	Reminder = reminder
	reminderLocal = reminder
	tickerCheck := time.NewTicker(time.Minute)
	// tickerCheck := time.NewTicker(time.Second)
	defer tickerCheck.Stop()

	// tickerRefresh := time.NewTicker(time.Minute)
	// tickerRefresh := time.NewTicker(time.Second)
	// defer tickerRefresh.Stop()

	// tickerClean := time.NewTicker(24 * time.Hour)

	setReminders()

	for {
		select {
		case <-ctx.Done():
			tickerCheck.Stop()
			// tickerRefresh.Stop()
			return ctx.Err()
		case t := <-tickerCheck.C:
			if !alertsUpdated.Load() {
				go reminderLocal.CheckAndSendNotification(t.Unix())
			} else if alertsUpdated.Swap(false) {
				setReminders()
				go reminderLocal.CheckAndSendNotification(t.Unix())
			}
			// case <-tickerRefresh.C:
			// 	if alertsUpdated.Swap(false) {
			// 		setReminders()
			// 	}
			// case t := <-tickerClean.C:
			// 	reminderLocal.Clean(t.Add(-10 * time.Minute).Unix())
		}
	}
}

func setReminders() {
	reminderLocal.CleanAll()

	alerts, err := sqlstore.GetAlertsForReminders()
	if err != nil {
		reminder.log.Error(err.Error())
	}

	alertEvals, err := sqlstore.GetAlertEvalDataForReminders()
	if err != nil {
		reminder.log.Error(err.Error())
	}

	evalMatchesMetric := make(map[string]*struct {
		aed *models.AlertEvalData
		em  *EvalMatch
	})

	for _, aed := range alertEvals {
		evalMatchesMetric[aed.EvalMatchesMetric] = &struct {
			aed *models.AlertEvalData
			em  *EvalMatch
		}{
			aed: aed,
		}
	}

	for _, alert := range alerts {
		evalMatches, hasem := alert.EvalData.CheckGet("evalMatches")
		if !hasem {
			continue
		}

		rule, err := NewRuleFromDBAlert(alert)
		if err != nil {
			reminder.log.Error(err.Error())
		}

		for _, tag := range rule.AlertRuleTags {

			if tag.Key == "AlertReminder" {

				interval := getReminderIntervalInSeconds(tag.Value)
				ematches := evalMatches.MustArray()
				if setting.AlertingNotificationPerMetric {

					for _, ematch := range ematches {
						ematch := simplejson.NewFromAny(ematch)
						metric := ematch.Get("metric").MustString()

						if emm, ok := evalMatchesMetric[metric]; ok && alert.Id == emm.aed.AlertId {
							value, _ := ematch.Get("value").Float64()
							valueE := FormatUnit(emm.aed.MetricUnit, value)
							emm.em = &EvalMatch{
								// Annotation:  match.Get("annotation").MustString(),
								Annotation:   "(Reminder)",
								HasReminder:  ematch.Get("has_reminder").MustBool(),
								Metric:       metric,
								Value:        null.FloatFrom(value),
								ValueE:       valueE,
								Acknowledged: *emm.aed.Acknowledged,
								NewStateDate: alert.NewStateDate,
							}
							evalContext := NewEvalContext(context.Background(), rule)
							evalContext.MetricType = emm.aed.MetricType
							evalContext.EvalMatches = []*EvalMatch{
								emm.em,
							}
							// alertReminderInf.Add(reminder, interval, alert.Id, alert.NewStateDate, *evalContext)
							go func() {
								added := Reminder.Add(interval, alert.Id, alert.NewStateDate, *evalContext)
								if !added {
									reminder.log.Error("unable to add alert reminder", alert.Id, alert.PanelId)
								} else {
									reminder.log.Info("added alert reminder", alert.Id, alert.PanelId)
								}
							}()

						}
					}
				} else {
					// combine evalcontext
					evalContext := NewEvalContext(context.Background(), rule)
					evalContext.EvalMatches = make([]*EvalMatch, 0)
					for _, ematch := range ematches {
						ematch := simplejson.NewFromAny(ematch)
						metric := ematch.Get("metric").MustString()

						if emm, ok := evalMatchesMetric[metric]; ok && alert.Id == emm.aed.AlertId {
							value, _ := ematch.Get("value").Float64()
							valueE := FormatUnit(emm.aed.MetricUnit, value)
							emm.em = &EvalMatch{
								// Annotation:  match.Get("annotation").MustString(),
								Annotation:   "(Reminder)",
								HasReminder:  ematch.Get("has_reminder").MustBool(),
								Metric:       metric,
								Value:        null.FloatFrom(value),
								ValueE:       valueE,
								Acknowledged: *emm.aed.Acknowledged,
								NewStateDate: alert.NewStateDate,
							}
							evalContext.EvalMatches = append(evalContext.EvalMatches, emm.em)
							if evalContext.MetricType == "" {
								evalContext.MetricType = emm.aed.MetricType
							}

						}
					}
					go func() {
						added := Reminder.Add(interval, alert.Id, alert.NewStateDate, *evalContext)
						if !added {
							reminder.log.Error("unable to add alert reminder", alert.Id, alert.PanelId)
						} else {
							reminder.log.Info("added alert reminder", alert.Id, alert.PanelId)
						}
					}()
				}
			}
		}

	}
}

func getReminderIntervalInSeconds(tagValue string) (reminder int64) {
	switch tagValue {
	case "20s":
		reminder = 20
	case "1m":
		reminder = 60
	case "2m":
		reminder = 120
	case "5m":
		reminder = 300
	case "10m":
		reminder = 600
	case "15m":
		reminder = 900
	case "30m":
		reminder = 1800
	case "1h":
		reminder = 3600
	case "2h":
		reminder = 7200
	case "3h":
		reminder = 3600 * 3
	case "6h":
		reminder = 3600 * 6
	case "12h":
		reminder = 3600 * 12
	case "24h":
		reminder = 3600 * 24
	default:
		value, _ := strconv.Atoi(tagValue)
		if value > 0 {
			reminder = int64(value) * 60
		}
	}
	return
}

func newReminder(renderService rendering.Service) *alertReminder {
	return &alertReminder{
		activeReminders: make(map[int64][]*evalReminders),
		lock:            sync.RWMutex{},
		notifier:        newNotificationService(renderService),
		log:             log.New("alert.reminder"),
	}
}

func (ar *alertReminder) Add(intervalSec, alertId int64, alertNewStateDate time.Time, evalCtx EvalContext) (added bool) {
	// fmt.Println("add", intervalSec, alertId, len(evalCtx.EvalMatches))
	ar.lock.Lock()
	defer ar.lock.Unlock()
	// fmt.Println("alertNewStateDate", alertNewStateDate)
	nextReminderTime := alertNewStateDate.Add(time.Duration(intervalSec) * time.Second).Unix()
	timeNowUnix := time.Now().Unix()
	// fmt.Println("1, nextReminderTime", time.Unix(nextReminderTime, 0), intervalSec)

	if nextReminderTime < timeNowUnix {
		diffsec := timeNowUnix - nextReminderTime
		timesDiff := diffsec / intervalSec
		// for nextReminderTime+timesDiff*diffsec < timeNowUnix-2 { // 2sec buffer
		timesDiff += 1
		// }
		// fmt.Println("timesDiff,intervalSec", timesDiff, intervalSec, timesDiff*intervalSec)

		nextReminderTime += timesDiff * intervalSec
	}
	// fmt.Println("nextReminderTime", nextReminderTime, time.Unix(nextReminderTime, 0))
	if _, ok := ar.activeReminders[nextReminderTime]; !ok {
		ar.activeReminders[nextReminderTime] = make([]*evalReminders, 0)
	}

	ar.activeReminders[nextReminderTime] = append(ar.activeReminders[nextReminderTime], &evalReminders{
		alert_eval_time: &alertNewStateDate,
		interval:        &intervalSec,
		evalCtx:         &evalCtx,
		alertId:         &alertId,
	})

	// fmt.Println("ar.activeReminders", ar.activeReminders)
	// fmt.Println("add end")

	return true
}

func (ar *alertReminder) Update(interval, alertId int64, alert_eval_time time.Time, evalCtx EvalContext) (updated bool) {
	alertsUpdated.Store(true)
	return true
}

// todo: we have to split the context here -> and search of the eval in db(to get ack,...) -> update in reminder
// func (ar *alertReminder) UpdateTodo(interval, alertId int64, alert_eval_time time.Time, evalCtx EvalContext) (updated bool) {
// 	// fmt.Println()
// 	// fmt.Println("update", interval, alertId, len(evalCtx.EvalMatches))

// 	ar.lock.Lock()
// 	// evalMap := make(map[string]*EvalMatch)
// 	remindertHasAlert := true
// 	// reminderHasMetric := true

// 	// fmt.Println("update", 1)
// 	for _, evalrems := range ar.activeReminders {
// 		for _, evalrem := range evalrems {
// 			if *evalrem.alertId == alertId {
// 				if interval > 0 {
// 					evalrem.interval = &interval
// 				}
// 				evalrem.alert_eval_time = &alert_eval_time
// 				evalrem.evalCtx = &evalCtx
// 				for _, eval := range evalrem.evalCtx.EvalMatches {
// 					eval.NewStateDate = alert_eval_time
// 					// evalMap[eval.Metric] = eval
// 				}
// 			} else {
// 				remindertHasAlert = false
// 			}

// 		}
// 	}
// 	// fmt.Println("update", 2)

// 	// for i, evalMatch := range evalCtx.EvalMatches {
// 	// 	fmt.Println("i, evalMatch", i, evalMatch)
// 	// 	if evalMatch.Annotation == "" {
// 	// 		evalMatch.Annotation = "(New)"
// 	// 	}
// 	// 	// fmt.Println("new annonation", evalMatch.Annotation)
// 	// 	if eval, ok := evalMap[evalMatch.Metric]; ok {
// 	// 		if eval.Annotation == "(OK)" {
// 	// 			eval = nil
// 	// 		} else {
// 	// 			*eval = *evalMatch
// 	// 			eval.NewStateDate = alert_eval_time
// 	// 		}
// 	// 		fmt.Println("updated reminder", eval.Metric, eval.ValueE, eval.Annotation)
// 	// 		delete(evalMap, evalMatch.Metric)
// 	// 	} else {
// 	// 		reminderHasMetric = false
// 	// 	}
// 	// }
// 	// fmt.Println("update", 3)
// 	ar.lock.Unlock()

// 	// fmt.Println(evalMap)
// 	if !remindertHasAlert {
// 		setReminders() //todo:individually
// 	}

// 	// ar.lock.RLock()
// 	// for t, rem := range ar.activeReminders {
// 	// 	for _, remv := range rem {
// 	// 		for _, eval := range remv.evalCtx.EvalMatches {
// 	// 			fmt.Println("update list of actives:", t, remv.alertId, eval.Annotation)
// 	// 		}
// 	// 	}
// 	// }
// 	// ar.lock.RUnlock()
// 	return true
// }

func (ar *alertReminder) UpdateAck(alertId int64, alertMetric string, ack bool) (updated bool) {
	ar.lock.Lock()
	defer ar.lock.Unlock()
	reminderHasMetric := false
	remindertHasAlert := false
	for _, evalrems := range ar.activeReminders {
		for _, evalrem := range evalrems {
			if evalrem.alertId == &alertId {
				remindertHasAlert = true
				for _, eval := range evalrem.evalCtx.EvalMatches {
					if eval.Metric == alertMetric {
						reminderHasMetric = true
						eval.Acknowledged = ack
						// evalrem.ack = ack
					}
				}
				// reminder has alert but not this metric , todo: how result_handler.go skipped this metic
				if !reminderHasMetric {
					reminder.log.Info("alert metric not found in reminder", alertId, alertMetric)
				}
			}
		}
	}
	if !remindertHasAlert {
		reminder.log.Info("alert not found in reminde", alertId, alertMetric)

		// alert not found in reminder , todo: how result_handler.go skipped this metic
		// fmt.Println("alert not found in reminder")
		// check from db, tag enabled, get and append to reminders if permetric then individual or combine with existing if exist or add new
	}
	alertsUpdated.Store(true)
	return true
}

func (ar *alertReminder) Remove(evalId int64) (removed bool) {
	// ar.lock.Lock()
	// defer ar.lock.Unlock()
	// for epoch, evals := range ar.activeReminders {
	// 	for in, eval := range evals {
	// 		// if eval.evalId == evalId {
	// 		// 	removed = true
	// 		// 	ar.activeReminders[epoch] = append(ar.activeReminders[epoch][:in], ar.activeReminders[epoch][in+1:]...)
	// 		// 	break
	// 		// }
	// 	}
	// 	if removed {
	// 		break
	// 	}
	// }
	return
}

func (ar *alertReminder) Clean(epoch int64) {
	ar.lock.Lock()
	defer ar.lock.Unlock()
	for k := range ar.activeReminders {
		if k < epoch {
			delete(ar.activeReminders, k)
		}
	}
	return
}

func (ar *alertReminder) CleanAll() {
	ar.lock.Lock()
	defer ar.lock.Unlock()
	for k := range ar.activeReminders {
		delete(ar.activeReminders, k)
	}
	return
}

func (ar *alertReminder) CheckAndSendNotification(epoch int64) {
	if ar == nil {
		return
	}
	// fmt.Println("CheckAndSendNotification", epoch, ar.activeReminders)

	ar.lock.Lock()
	defer ar.lock.Unlock()

	if evals, ok := ar.activeReminders[epoch]; ok {
		for _, eval := range evals {

			evalRemNotification := *eval
			evalRemNotification.evalCtx.EvalMatches = make([]*EvalMatch, 0)
			for _, ematch := range eval.evalCtx.EvalMatches {
				if ematch != nil && ematch.HasReminder && !ematch.Acknowledged && ematch.Annotation != "(OK)" {
					evalRemNotification.evalCtx.EvalMatches = append(evalRemNotification.evalCtx.EvalMatches, ematch)
				}
			}
			if len(evalRemNotification.evalCtx.EvalMatches) > 0 {
				nextReminderTime := time.Unix(epoch, 0).Add(time.Duration(*eval.interval) * time.Second).Unix()
				// nextReminderTime := eval.alert_eval_time.Add(time.Duration(eval.interval) * time.Second).Unix()
				timeNowUnix := time.Now().Unix()
				if nextReminderTime < timeNowUnix {
					diffsec := timeNowUnix - nextReminderTime
					timesDiff := diffsec / *eval.interval
					timesDiff += 1
					nextReminderTime += timesDiff * *eval.interval
				}
				if _, ok := ar.activeReminders[nextReminderTime]; !ok {
					ar.activeReminders[nextReminderTime] = make([]*evalReminders, 0)
				}
				// fmt.Println("nextReminderTime", nextReminderTime, eval.interval)
				ar.activeReminders[nextReminderTime] = append(ar.activeReminders[nextReminderTime], eval)
				go func(eval evalReminders) {
					sendReminder := false
					alertingTime := eval.alert_eval_time.Add(time.Duration(*eval.interval)*time.Second).Unix() - 10 // 10 seconds buffer
					if epoch > alertingTime {
						sendReminder = true
					} else if !sendReminder {
						for _, ematch := range eval.evalCtx.EvalMatches {
							if epoch > ematch.NewStateDate.Add(time.Duration(*eval.interval)*time.Second).Unix()-10 { // 10 seconds buffer
								sendReminder = true
								// ematch.NewStateDate = time.Unix(epoch, 0)
							}
						}
					} else {
						reminder.log.Info("skip notification")
					}
					if sendReminder {
						reminder.log.Info("sending reminder notification", eval.alertId)
						// for _, evalm := range eval.evalCtx.EvalMatches {
						// 	fmt.Println(epoch, eval.alertId, evalm.Annotation, evalm.Metric)
						// }
						err := ar.notifier.SendReminder(eval.evalCtx)
						if err != nil {
							reminder.log.Error("unable to send reminder notification", eval.alertId, err.Error())
						}
					}
				}(evalRemNotification)
			}
		}
		delete(ar.activeReminders, epoch) // immediate delete after notification
	}
}
