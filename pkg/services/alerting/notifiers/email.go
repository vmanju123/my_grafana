package notifiers

import (
	"os"

	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/util"

	"github.com/grafana/grafana/pkg/services/alerting"
	"github.com/grafana/grafana/pkg/setting"
)

func init() {
	alerting.RegisterNotifier(&alerting.NotifierPlugin{
		Type:        "email",
		Name:        "Email",
		Description: "Sends notifications using Grafana server configured SMTP settings",
		Factory:     NewEmailNotifier,
		Heading:     "Email settings",
		Options: []alerting.NotifierOption{
			{
				Label:        "Single email",
				Description:  "Send a single email to all recipients",
				Element:      alerting.ElementTypeCheckbox,
				PropertyName: "singleEmail",
			},
			{
				Label:        "Addresses",
				Description:  "You can enter multiple email addresses using a \";\" separator",
				Element:      alerting.ElementTypeTextArea,
				PropertyName: "addresses",
				Required:     true,
			},
		},
	})
}

// EmailNotifier is responsible for sending
// alert notifications over email.
type EmailNotifier struct {
	NotifierBase
	Addresses   []string
	SingleEmail bool
	log         log.Logger
}

// NewEmailNotifier is the constructor function
// for the EmailNotifier.
func NewEmailNotifier(model *models.AlertNotification) (alerting.Notifier, error) {
	addressesString := model.Settings.Get("addresses").MustString()
	singleEmail := model.Settings.Get("singleEmail").MustBool(false)

	if addressesString == "" {
		return nil, alerting.ValidationError{Reason: "Could not find addresses in settings"}
	}

	// split addresses with a few different ways
	addresses := util.SplitEmails(addressesString)

	return &EmailNotifier{
		NotifierBase: NewNotifierBase(model),
		Addresses:    addresses,
		SingleEmail:  singleEmail,
		log:          log.New("alerting.notifier.email"),
	}, nil
}

// Notify sends the alert notification.
func (en *EmailNotifier) Notify(evalContext *alerting.EvalContext) error {
	en.log.Info("Sending alert notification to", "addresses", en.Addresses, "singleEmail", en.SingleEmail)

	ruleURL, err := evalContext.GetRuleURL()
	if err != nil {
		en.log.Error("Failed get rule link", "error", err)
		return err
	}

	error := ""
	if evalContext.Error != nil {
		error = evalContext.Error.Error()
	}

	subject := evalContext.GetNotificationTitle()
	if setting.InlineMetrics && len(evalContext.EvalMatches) > 0 {
		subject = evalContext.Rule.Name
		for _, evt := range evalContext.EvalMatches {
			if evt.Annotation == "(New)" && evalContext.Rule.State == models.AlertStateAlerting {
				subject = "[Problem]" + evalContext.Rule.Name + ", Key: " + evt.Metric + ", Value:" + evt.ValueE
				break
			} else if evt.Annotation == "(Reminder)" {
				subject = "[Reminder]" + evalContext.Rule.Name + ", Key: " + evt.Metric + ", Value:" + evt.ValueE
				break
			} else if evt.Annotation == "(OK)" {
				subject = "[Resolved]" + evalContext.Rule.Name + ", Key: " + evt.Metric
				break
			} else if evalContext.Rule.State == models.AlertStateOK {
				subject = "[Resolved]" + evalContext.Rule.Name + ", Key: " + evt.Metric
				break
			}
		}
	}

	cmd := &models.SendEmailCommandSync{}
	if setting.InlineMetrics {
		cmd = &models.SendEmailCommandSync{
			SendEmailCommand: models.SendEmailCommand{
				Subject: subject,
				Data: map[string]interface{}{
					"Name":               evalContext.Rule.Name,
					"StateModel":         evalContext.GetStateModel(),
					"Message":            evalContext.Rule.Message,
					"Error":              error,
					"RuleUrl":            ruleURL,
					"ImageLink":          "",
					"EmbeddedImage":      "",
					"AlertPageUrl":       setting.AppUrl + "alerting",
					"EvalMatches":        evalContext.EvalMatches,
					"MetricType":         evalContext.MetricType,
					"AckPlaintextTokens": evalContext.AckPlaintextTokens,
					"AppUrl":             setting.AppUrl,
					"AlertId":            evalContext.Rule.ID,
				},
				To:            en.Addresses,
				SingleEmail:   en.SingleEmail,
				Template:      "alert_notification.html",
				EmbeddedFiles: []string{},
			},
		}
	} else {
		cmd = &models.SendEmailCommandSync{
			SendEmailCommand: models.SendEmailCommand{
				Subject: subject,
				Data: map[string]interface{}{
					"Title":              evalContext.GetNotificationTitle(),
					"State":              evalContext.Rule.State,
					"Name":               evalContext.Rule.Name,
					"StateModel":         evalContext.GetStateModel(),
					"Message":            evalContext.Rule.Message,
					"Error":              error,
					"RuleUrl":            ruleURL,
					"ImageLink":          "",
					"EmbeddedImage":      "",
					"AlertPageUrl":       setting.AppUrl + "alerting",
					"EvalMatches":        evalContext.EvalMatches,
					"MetricType":         evalContext.MetricType,
					"AckPlaintextTokens": evalContext.AckPlaintextTokens,
					"AppUrl":             setting.AppUrl,
					"AlertId":            evalContext.Rule.ID,
				},
				To:            en.Addresses,
				SingleEmail:   en.SingleEmail,
				Template:      "alert_notification.html",
				EmbeddedFiles: []string{},
			},
		}
	}

	if en.NeedsImage() && evalContext.Rule.ImageRender {
		if evalContext.ImagePublicURL != "" {
			cmd.Data["ImageLink"] = evalContext.ImagePublicURL
		} else {
			file, err := os.Stat(evalContext.ImageOnDiskPath)
			if err == nil {
				cmd.EmbeddedFiles = []string{evalContext.ImageOnDiskPath}
				cmd.Data["EmbeddedImage"] = file.Name()
			}
		}
	}

	err = bus.DispatchCtx(evalContext.Ctx, cmd)

	if err != nil {
		en.log.Error("Failed to send alert notification email", "error", err)
		return err
	}

	return nil
}
