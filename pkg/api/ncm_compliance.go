package api

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	entityConfigs "github.com/grafana/grafana/pkg/services/entityConfigs"
)

var ncmLog = log.New("ncm_compliance")

func GetNcmPolicyReports(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	results, err := entityConfigs.Ecs.Engine.QueryString(`
		SELECT
			r.policy_report_id,
			r.policy_report_name,
			r.policy_report_grouping,
			r.policy_report_comment,
			r.policy_report_status,
			COUNT(a.policy_id)::text AS total_policies
		FROM entity_ncm_policy_reports r
		LEFT JOIN entity_ncm_policy_assignment a ON a.policy_report_id = r.policy_report_id
		GROUP BY r.policy_report_id, r.policy_report_name, r.policy_report_grouping, r.policy_report_comment, r.policy_report_status, r.policy_last_modified
		ORDER BY r.policy_last_modified DESC
	`)
	if err != nil {
		ncmLog.Error("GetNcmPolicyReports failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to get NCM policy reports: %s", err.Error()))
	}
	if results == nil {
		results = []map[string]string{}
	}
	return Respond(200, results)
}

func GetNcmPolicies(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	results, err := entityConfigs.Ecs.Engine.QueryString(`
		SELECT
			p.policy_id,
			p.policy_name,
			p.policy_grouping,
			p.policy_comment,
			COUNT(a.rule_id)::text AS no_of_rules
		FROM entity_ncm_policies p
		LEFT JOIN entity_ncm_policy_rule_assignment a ON a.policy_id = p.policy_id
		GROUP BY p.policy_id, p.policy_name, p.policy_grouping, p.policy_comment, p.policy_last_modified
		ORDER BY p.policy_last_modified DESC
	`)
	if err != nil {
		ncmLog.Error("GetNcmPolicies failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to get NCM policies: %s", err.Error()))
	}
	if results == nil {
		results = []map[string]string{}
	}
	return Respond(200, results)
}

func GetNcmRules(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	results, err := entityConfigs.Ecs.Engine.QueryString(`
		SELECT
			rule_id,
			rule_name,
			rule_description,
			rule_pattern,
			rule_pattern_type,
			rule_pattern_must_exist,
			rule_error_level,
			rule_grouping,
			rule_adv_mode,
			rule_config_block_start,
			rule_config_block_end,
			rule_config_block_pat_type,
			rule_config_must_exist,
			rule_remediate_script
		FROM entity_ncm_rules
		ORDER BY rule_last_modified DESC
	`)
	if err != nil {
		ncmLog.Error("GetNcmRules failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to get NCM rules: %s", err.Error()))
	}
	if results == nil {
		results = []map[string]string{}
	}
	return Respond(200, results)
}

func CreateNcmPolicyReport(c *models.ReqContext) Response {
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err = entityConfigs.Ecs.Engine.Exec(
		`INSERT INTO entity_ncm_policy_reports (policy_report_id, policy_report_name, policy_report_comment, policy_report_grouping, policy_last_modified) VALUES ($1, $2, $3, $4, $5)`,
		id, data["policy_report_name"], data["policy_report_comment"], data["policy_report_grouping"], now,
	)
	if err != nil {
		ncmLog.Error("CreateNcmPolicyReport failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to create policy report: %s", err.Error()))
	}
	return Respond(200, map[string]string{"id": id})
}

func CreateNcmPolicy(c *models.ReqContext) Response {
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err = entityConfigs.Ecs.Engine.Exec(
		`INSERT INTO entity_ncm_policies (policy_id, policy_name, policy_comment, policy_config_type, policy_grouping, policy_last_modified) VALUES ($1, $2, $3, $4, $5, $6)`,
		id, data["policy_name"], data["policy_comment"], data["policy_config_type"], data["policy_grouping"], now,
	)
	if err != nil {
		ncmLog.Error("CreateNcmPolicy failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to create policy: %s", err.Error()))
	}
	return Respond(200, map[string]string{"id": id})
}

func GetNcmPolicyReportPolicies(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	id := c.Params(":id")
	results, err := entityConfigs.Ecs.Engine.QueryString(`
		SELECT p.policy_id, p.policy_name, p.policy_grouping, p.policy_comment
		FROM entity_ncm_policies p
		INNER JOIN entity_ncm_policy_assignment a ON a.policy_id = p.policy_id
		WHERE a.policy_report_id = $1
		ORDER BY p.policy_name ASC
	`, id)
	if err != nil {
		ncmLog.Error("GetNcmPolicyReportPolicies failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to get policies for report: %s", err.Error()))
	}
	if results == nil {
		results = []map[string]string{}
	}
	return Respond(200, results)
}

func AttachPolicyToReport(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	reportID := c.Params(":id")
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	policyID := data["policy_id"]
	if policyID == "" {
		return Respond(400, "policy_id is required")
	}
	_, err = entityConfigs.Ecs.Engine.Exec(
		`INSERT INTO entity_ncm_policy_assignment (policy_report_id, policy_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		reportID, policyID,
	)
	if err != nil {
		ncmLog.Error("AttachPolicyToReport failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to attach policy: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func DetachPolicyFromReport(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	reportID := c.Params(":id")
	policyID := c.Params(":policyId")
	_, err := entityConfigs.Ecs.Engine.Exec(
		`DELETE FROM entity_ncm_policy_assignment WHERE policy_report_id = $1 AND policy_id = $2`,
		reportID, policyID,
	)
	if err != nil {
		ncmLog.Error("DetachPolicyFromReport failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to detach policy: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func GetNcmPolicyRules(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	id := c.Params(":id")
	results, err := entityConfigs.Ecs.Engine.QueryString(`
		SELECT r.rule_id, r.rule_name, r.rule_description, r.rule_pattern, r.rule_pattern_type, r.rule_grouping
		FROM entity_ncm_rules r
		INNER JOIN entity_ncm_policy_rule_assignment a ON a.rule_id = r.rule_id
		WHERE a.policy_id = $1
		ORDER BY r.rule_name ASC
	`, id)
	if err != nil {
		ncmLog.Error("GetNcmPolicyRules failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to get rules for policy: %s", err.Error()))
	}
	if results == nil {
		results = []map[string]string{}
	}
	return Respond(200, results)
}

func AttachRuleToPolicy(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	policyID := c.Params(":id")
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	ruleID := data["rule_id"]
	if ruleID == "" {
		return Respond(400, "rule_id is required")
	}
	_, err = entityConfigs.Ecs.Engine.Exec(
		`INSERT INTO entity_ncm_policy_rule_assignment (policy_id, rule_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		policyID, ruleID,
	)
	if err != nil {
		ncmLog.Error("AttachRuleToPolicy failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to attach rule: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func DetachRuleFromPolicy(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	policyID := c.Params(":id")
	ruleID := c.Params(":ruleId")
	_, err := entityConfigs.Ecs.Engine.Exec(
		`DELETE FROM entity_ncm_policy_rule_assignment WHERE policy_id = $1 AND rule_id = $2`,
		policyID, ruleID,
	)
	if err != nil {
		ncmLog.Error("DetachRuleFromPolicy failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to detach rule: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func CreateNcmRule(c *models.ReqContext) Response {
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	id := uuid.New().String()
	now := time.Now()
	_, err = entityConfigs.Ecs.Engine.Exec(
		`INSERT INTO entity_ncm_rules (rule_id, rule_name, rule_description, rule_pattern, rule_pattern_type, rule_grouping, rule_last_modified) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id, data["rule_name"], data["rule_description"], data["rule_pattern"], data["rule_pattern_type"], data["rule_grouping"], now,
	)
	if err != nil {
		ncmLog.Error("CreateNcmRule failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to create rule: %s", err.Error()))
	}
	return Respond(200, map[string]string{"id": id})
}

func GetNcmPolicyReport(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	results, err := entityConfigs.Ecs.Engine.QueryString(
		`SELECT * FROM entity_ncm_policy_reports WHERE policy_report_id = $1`, c.Params(":id"))
	if err != nil {
		return Respond(500, err.Error())
	}
	if len(results) == 0 {
		return Respond(404, "Not found")
	}
	return Respond(200, results[0])
}

func UpdateNcmPolicyReport(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	_, err = entityConfigs.Ecs.Engine.Exec(
		`UPDATE entity_ncm_policy_reports SET policy_report_name=$1, policy_report_comment=$2, policy_report_grouping=$3, policy_last_modified=$4 WHERE policy_report_id=$5`,
		data["policy_report_name"], data["policy_report_comment"], data["policy_report_grouping"], time.Now(), c.Params(":id"),
	)
	if err != nil {
		ncmLog.Error("UpdateNcmPolicyReport failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to update policy report: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func DeleteNcmPolicyReport(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	id := c.Params(":id")
	entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_policy_assignment WHERE policy_report_id = $1`, id)
	_, err := entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_policy_reports WHERE policy_report_id = $1`, id)
	if err != nil {
		ncmLog.Error("DeleteNcmPolicyReport failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to delete policy report: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func GetNcmPolicy(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	results, err := entityConfigs.Ecs.Engine.QueryString(
		`SELECT * FROM entity_ncm_policies WHERE policy_id = $1`, c.Params(":id"))
	if err != nil {
		return Respond(500, err.Error())
	}
	if len(results) == 0 {
		return Respond(404, "Not found")
	}
	return Respond(200, results[0])
}

func UpdateNcmPolicy(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	_, err = entityConfigs.Ecs.Engine.Exec(
		`UPDATE entity_ncm_policies SET policy_name=$1, policy_comment=$2, policy_config_type=$3, policy_grouping=$4, policy_last_modified=$5 WHERE policy_id=$6`,
		data["policy_name"], data["policy_comment"], data["policy_config_type"], data["policy_grouping"], time.Now(), c.Params(":id"),
	)
	if err != nil {
		ncmLog.Error("UpdateNcmPolicy failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to update policy: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func DeleteNcmPolicy(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	id := c.Params(":id")
	entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_policy_assignment WHERE policy_id = $1`, id)
	entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_policy_rule_assignment WHERE policy_id = $1`, id)
	_, err := entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_policies WHERE policy_id = $1`, id)
	if err != nil {
		ncmLog.Error("DeleteNcmPolicy failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to delete policy: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func GetNcmRule(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	results, err := entityConfigs.Ecs.Engine.QueryString(
		`SELECT * FROM entity_ncm_rules WHERE rule_id = $1`, c.Params(":id"))
	if err != nil {
		return Respond(500, err.Error())
	}
	if len(results) == 0 {
		return Respond(404, "Not found")
	}
	return Respond(200, results[0])
}

func UpdateNcmRule(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	body, err := c.Req.Body().Bytes()
	if err != nil {
		return Respond(400, "Invalid request body")
	}
	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return Respond(400, "Invalid JSON")
	}
	_, err = entityConfigs.Ecs.Engine.Exec(
		`UPDATE entity_ncm_rules SET rule_name=$1, rule_description=$2, rule_pattern=$3, rule_pattern_type=$4, rule_grouping=$5, rule_last_modified=$6 WHERE rule_id=$7`,
		data["rule_name"], data["rule_description"], data["rule_pattern"], data["rule_pattern_type"], data["rule_grouping"], time.Now(), c.Params(":id"),
	)
	if err != nil {
		ncmLog.Error("UpdateNcmRule failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to update rule: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}

func DeleteNcmRule(c *models.ReqContext) Response {
	if entityConfigs.Ecs.Engine == nil {
		return Respond(500, "Database engine not initialized")
	}
	id := c.Params(":id")
	entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_policy_rule_assignment WHERE rule_id = $1`, id)
	_, err := entityConfigs.Ecs.Engine.Exec(`DELETE FROM entity_ncm_rules WHERE rule_id = $1`, id)
	if err != nil {
		ncmLog.Error("DeleteNcmRule failed", "error", err)
		return Respond(500, fmt.Sprintf("Unable to delete rule: %s", err.Error()))
	}
	return Respond(200, map[string]string{"status": "ok"})
}