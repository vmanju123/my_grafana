package api

import (
	"encoding/json"
	"time"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
)

type SoundNotificationRequest struct {
	Title       string `json:"title"`
	Message     string `json:"message"`
	RuleName    string `json:"ruleName"`
	State       string `json:"state"`
	DashboardId int64  `json:"dashboardId"`
	PanelId     int64  `json:"panelId"`
}

func (hs *HTTPServer) PlaySoundNotification(c *models.ReqContext, req SoundNotificationRequest) Response {
	if !setting.SoundAlert {
		return JSON(200, map[string]interface{}{
			"status":  "disabled",
			"message": "Sound notifications are disabled",
		})
	}

	// Publish to Grafana Live channel to trigger frontend notification
	if hs.Live != nil {
		notificationData := map[string]interface{}{
			"title":       req.Title,
			"message":     req.Message,
			"ruleName":    req.RuleName,
			"state":       req.State,
			"dashboardId": req.DashboardId,
			"panelId":     req.PanelId,
			"timestamp":   time.Now().Unix(),
		}

		// Convert to JSON bytes for WebSocket publish
		if jsonData, err := json.Marshal(notificationData); err == nil {
			hs.Live.Publish("sound-notifications", jsonData)
		} else {
			c.Logger.Error("Failed to marshal notification data", "error", err)
		}
	}

	return Success("Sound notification triggered successfully")
}
