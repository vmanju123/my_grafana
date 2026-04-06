package alerting

import (
	"encoding/json"
	"time"

	"github.com/grafana/grafana/pkg/models"
)

// const tagsConst []string = []string{
// 	"deviceIp",
// }

func NewAlertEvalData(evalctx *EvalContext) (evalDatas []models.AlertEvalData) {
	// Initialize the plaintext tokens map if not already done
	if evalctx.AckPlaintextTokens == nil {
		evalctx.AckPlaintextTokens = make(map[string]string)
	}

	for _, v := range evalctx.EvalMatches {
		tags, _ := json.Marshal(v.Tags)

		// Token generation disabled - using login-based acknowledgment instead
		// To re-enable token-based acknowledgment, uncomment the code below:
		/*
			// Always generate a new acknowledgment token for each alert firing
			// This invalidates any previous unacknowledged token for this metric
			hashedToken, plaintextToken, err := GenerateAckToken()
			if err != nil {
				// Log error but continue processing - token generation failure shouldn't stop alert
				// TODO: Add proper logging here
				hashedToken = "" // Set empty on error
				plaintextToken = ""
			} else {
				// Store plaintext token in context for use in notifications (not saved to DB)
				evalctx.AckPlaintextTokens[v.Metric] = plaintextToken
			}
		*/
		hashedToken := "" // No token generation

		eval := models.AlertEvalData{
			AlertId:                 evalctx.Rule.ID,
			OrgId:                   evalctx.Rule.OrgID,
			EvalMatchesValue:        v.Value,
			EvalMatchesMetric:       v.Metric,
			EvalMatchesTagsDeviceIp: getDeviceIp(v.Tags),
			EvalMatchesTagsHostname: getHostname(v.Tags),
			EvalMatchesTags:         string(tags),
			AlertState:              string(evalctx.Rule.State),
			AlertNewStateDate:       time.Now().UTC(),
			Annotation:              v.Annotation,
			AckTokenHash:            hashedToken, // Empty - no token stored
			// MetricType:              metricType,
			// MetricUnit:              metricUnit,
		}
		evalDatas = append(evalDatas, eval)
	}
	return
}

func getDeviceIp(tags map[string]string) string {
	if v, ok := tags["deviceIp"]; ok {
		return v
	}
	return ""
}
func getHostname(tags map[string]string) string {
	if v, ok := tags["hostName"]; ok {
		return v
	}
	return ""
}
