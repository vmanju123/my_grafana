package alerting

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/grafana/grafana/pkg/api/pluginproxy"
	"github.com/grafana/grafana/pkg/bus"
	"github.com/grafana/grafana/pkg/components/null"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/infra/metrics"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/sqlstore"
)

// DefaultEvalHandler is responsible for evaluating the alert rule.
type DefaultEvalHandler struct {
	log             log.Logger
	alertJobTimeout time.Duration
}

type alertLog struct {
	val          float64
	eventT       int64
	reminderT    int64
	acknowledged bool
	ackValue     float64
	tagValue     map[string]string
}

var metricLock = sync.RWMutex{}
var metricLog = make(map[int64]map[string]alertLog)

// func initMetricTracker() {
// 	//proxy = pluginproxy.NewDummyProxy()
// 	if metricLog == nil {
// 		metricLog = make(map[int64]map[string]alertLog)
// 	}
// }

// NewEvalHandler is the `DefaultEvalHandler` constructor.
func NewEvalHandler() *DefaultEvalHandler {
	return &DefaultEvalHandler{
		log:             log.New("alerting.evalHandler"),
		alertJobTimeout: time.Second * 5,
	}
}

func FormatUnit(unit string, val float64) string {
	var ustring string
	switch unit {
	case "boolean":
		{
			if int(val) == 0 {
				ustring = "down(0)"
			} else {
				ustring = "up(" + strconv.Itoa(int(val)) + ")"
			}
		}
	case "percentage":
		{
			ustring = strconv.FormatFloat(float64(val), 'f', 2, 64) + "%"
		}
	case "short":
		{
			if val > 1000000000 {
				ustring = strconv.FormatFloat(float64(val/(1000*1000*1000)), 'f', 2, 64) + "G"
			} else if val > 1000000 {
				ustring = strconv.FormatFloat(float64(val/(1000*1000)), 'f', 2, 64) + "M"
			} else if val > 1000 {
				ustring = strconv.FormatFloat(float64(val/(1000)), 'f', 2, 64) + "M"
			} else {
				ustring = strconv.FormatFloat((val), 'f', 2, 64)
			}
		}
	case "bps":
		{
			if val > 1000000000 {
				ustring = strconv.Itoa(int(val/(1000*1000*1000))) + "Gbps"
			} else if val > 1000000 {
				ustring = strconv.Itoa(int(val/(1000*1000))) + "Mbps"
			} else if val > 1000 {
				ustring = strconv.Itoa(int(val/(1000))) + "Kbps"
			} else {
				ustring = strconv.Itoa(int(val)) + "bps"
			}
		}
	case "usec":
		{
			if val > 1000000 {
				ustring = strconv.FormatFloat((val/(1000000)), 'f', 2, 64) + "s"
			} else if val > 1000 {
				ustring = strconv.FormatFloat((val/(1000)), 'f', 2, 64) + "ms"
			} else {
				ustring = strconv.FormatFloat((val), 'f', 2, 64) + "us"
			}
		}
	case "msec":
		{
			if val > 3600000 {
				ustring = strconv.Itoa(int(val/(3600000))) + "hour"
			} else if val > 1000 {
				ustring = strconv.Itoa(int(val/(1000))) + "s"
			} else {
				ustring = strconv.Itoa(int(val)) + "ms"
			}
		}
	case "sec":
		{
			if val > (86400 * 30) {
				ustring = strconv.FormatFloat((val/(86400*30)), 'f', 2, 64) + "months"
			} else if val > (86400 * 7) {
				ustring = strconv.FormatFloat((val/(86400*7)), 'f', 2, 64) + "weeks"
			} else if val > (86400) {
				ustring = strconv.FormatFloat((val/(86400)), 'f', 2, 64) + "days"
			} else if val > 3600 {
				ustring = strconv.FormatFloat((val/(3600)), 'f', 2, 64) + "hours"
			} else if val > 60 {
				ustring = strconv.FormatFloat((val/(60)), 'f', 2, 64) + "minutes"
			} else {
				ustring = strconv.FormatFloat((val), 'f', 2, 64) + "seconds"
			}
		}
	case "bytes":
		{
			if val > (1024 * 1024 * 1024 * 1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024*1024*1024*1024)), 'f', 2, 64) + "PB"
			} else if val > (1024 * 1024 * 1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024*1024*1024)), 'f', 2, 64) + "TB"
			} else if val > (1024 * 1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024*1024)), 'f', 2, 64) + "GB"
			} else if val > (1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024)), 'f', 2, 64) + "MB"
			} else if val > 1024 {
				ustring = strconv.FormatFloat((val/(1000)), 'f', 2, 64) + "KB"
			} else {
				ustring = strconv.FormatFloat((val), 'f', 2, 64) + "B"
			}
		}
	case "kilobytes":
		{
			if val > (1024 * 1024 * 1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024*1024*1024)), 'f', 2, 64) + "PB"
			} else if val > (1024 * 1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024*1024)), 'f', 2, 64) + "TB"
			} else if val > (1024 * 1024) {
				ustring = strconv.FormatFloat((val/(1024*1024)), 'f', 2, 64) + "GB"
			} else if val > 1024 {
				ustring = strconv.FormatFloat((val/(1000)), 'f', 2, 64) + "MB"
			} else {
				ustring = strconv.FormatFloat((val), 'f', 2, 64) + "KB"
			}
		}
	default:
		{
			ustring = strconv.Itoa(int(val))
		}
	}
	return ustring
}

func GetDataSource(ds_name string) models.DataSource {
	query1 := models.GetDataSourceByNameQuery{
		Name:  ds_name,
		OrgId: 1,
	}

	if err := bus.Dispatch(&query1); err != nil {
		//datasourcesLogger.Error(fmt.Sprintf("%v", err))
	}

	ds1 := query1.Result
	return *ds1
}

func findIP(input string) string {
	numBlock := "(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])"
	regexPattern := numBlock + "\\." + numBlock + "\\." + numBlock + "\\." + numBlock
	regEx := regexp.MustCompile(regexPattern)
	return regEx.FindString(input)
}

func getPresenseOfMetric(dataSource string, metrics []string, start_time uint64, end_time uint64) map[string]bool {
	var mapDeviceDoc map[string]bool
	mapDeviceDoc = make(map[string]bool)
	filterQuery := ""
	for _, metric := range metrics {
		firstIp := findIP(metric)
		if filterQuery == "" {
			filterQuery = "deviceIp:" + firstIp
		} else {
			filterQuery = filterQuery + " OR deviceIp:" + firstIp
		}
	}
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"` + dataSource + `*"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"` + filterQuery + `"}}]}},"aggs":{"2":{"terms":{"field":"deviceIp","size":1000,"order":{"_key":"desc"},"min_doc_count":1},"aggs":{}}}}`
	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	result := executeQueryDirectPresence(bulkRequest, dataSource)
	if result != nil {
		new_resp := result["responses"]
		aggs_arr := getJsonArr(new_resp)
		aggs := getJson(aggs_arr[0])["aggregations"]
		if aggs != nil {
			distinct_values := getJson(aggs)["2"]
			if distinct_values != nil {
				buckets := getJson(distinct_values)["buckets"]
				for _, m := range getJsonArr(buckets) {
					mapDeviceDoc[fmt.Sprint(m["key"])] = true
					logger.Error("Presence: doc found for key " + fmt.Sprint(m["key"]))
				}
			}
		}
	}
	logger.Error("Presence: Total metrics with docCount: " + strconv.Itoa(len(mapDeviceDoc)))
	return (mapDeviceDoc)
}

func GetTopProcessesByMEM(start_time uint64, end_time uint64, deviceIp string) string {
	firstIp := findIP(deviceIp)
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"granular_server_process*"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"deviceIp:` + firstIp + `"}}]}},"aggs":{"2":{"terms":{"field":"processName","size":5,"order":{"3":"desc"},"min_doc_count":1},"aggs":{"1":{"avg":{"field":"cpuUtil"}},"3":{"max":{"field":"vmTotal"}},"4":{"max":{"field":"memUsed"}},"5":{"min":{"field":"uptimeSec"}}}}}}`
	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	result := executeQueryDirect(bulkRequest)
	if result != nil {
		tab := "<table><thead><tr>"
		tab = addHeader(tab, "Process")
		tab = addHeader(tab, "cpuUtil")
		tab = addHeader(tab, "vmTotal")
		tab = addHeader(tab, "memUsed")
		tab = addHeader(tab, "upTime")
		tab = tab + "</tr></thead>"
		new_resp := result["responses"]
		aggs_arr := getJsonArr(new_resp)
		aggs := getJson(aggs_arr[0])["aggregations"]
		if aggs != nil {
			distinct_values := getJson(aggs)["2"]
			if distinct_values != nil {
				buckets := getJson(distinct_values)["buckets"]
				tab = tab + "<tbody>"
				for _, bucketval := range getJsonArr(buckets) {
					tab = tab + "<tr>"
					tab = addValKey(bucketval, tab)
					tab = addValNumber(bucketval, "1", tab, "percentage")
					tab = addValNumber(bucketval, "3", tab, "kilobytes")
					tab = addValNumber(bucketval, "4", tab, "kilobytes")
					tab = addValNumber(bucketval, "5", tab, "sec")
					tab = tab + "</tr>"
				}
				tab = tab + "</tbody>"
			}
		}
		tab = tab + "</table>"
		return tab
	}
	return ""
}

func GetTopProcessesByCPU(start_time uint64, end_time uint64, deviceIp string) string {
	firstIp := findIP(deviceIp)
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"granular_server_process*"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"deviceIp:` + firstIp + `"}}]}},"aggs":{"2":{"terms":{"field":"processName","size":5,"order":{"1":"desc"},"min_doc_count":1},"aggs":{"1":{"avg":{"field":"cpuUtil"}},"3":{"max":{"field":"vmTotal"}},"4":{"max":{"field":"memUsed"}},"5":{"min":{"field":"uptimeSec"}}}}}}`
	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	result := (executeQueryDirect(bulkRequest))
	if result != nil {
		tab := "<table><thead><tr>"
		tab = addHeader(tab, "Process")
		tab = addHeader(tab, "cpuUtil")
		tab = addHeader(tab, "vmTotal")
		tab = addHeader(tab, "memUsed")
		tab = addHeader(tab, "upTime")
		tab = tab + "</tr></thead>"
		new_resp := result["responses"]
		aggs_arr := getJsonArr(new_resp)
		aggs := getJson(aggs_arr[0])["aggregations"]
		if aggs != nil {
			distinct_values := getJson(aggs)["2"]
			if distinct_values != nil {
				buckets := getJson(distinct_values)["buckets"]
				tab = tab + "<tbody>"
				for _, bucketval := range getJsonArr(buckets) {
					tab = tab + "<tr>"
					tab = addValKey(bucketval, tab)
					tab = addValNumber(bucketval, "1", tab, "percentage")
					tab = addValNumber(bucketval, "3", tab, "kilobytes")
					tab = addValNumber(bucketval, "4", tab, "kilobytes")
					tab = addValNumber(bucketval, "5", tab, "sec")
					tab = tab + "</tr>"
				}
				tab = tab + "</tbody>"
			}
		}
		tab = tab + "</table>"
		return tab
	}
	return ""
}

func getJson(v interface{}) map[string]interface{} {
	jbArray1, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	jsoninf1 := make(map[string]interface{})
	e = json.Unmarshal(jbArray1, &jsoninf1)
	if e != nil {
		panic(e)
	}
	return jsoninf1
}

func getJsonStringVal(v interface{}) map[string]string {
	jbArray1, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	jsoninf1 := make(map[string]string)
	e = json.Unmarshal(jbArray1, &jsoninf1)
	if e != nil {
		panic(e)
	}
	return jsoninf1
}

func getJsonArr(v interface{}) []map[string]interface{} {
	jbArray1, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}

	jsoninf1 := []map[string]interface{}{}
	e = json.Unmarshal(jbArray1, &jsoninf1)
	if e != nil {
		panic(e)
	}
	return jsoninf1
}

func addHeader(row string, h string) string {
	row = row + "<th>" + h + "</th>"
	return row
}

func addValKey(m map[string]interface{}, row string) string {
	row = row + "<td>" + fmt.Sprint(m["key"]) + "</td>"
	return row
}

func addValNumber(m map[string]interface{}, key string, row string, val_type string) string {
	val := getJson(m[key])
	//row = row + "<td>" + FormatUnit(fmt.Sprintf("%.2f", val["value"]), val_type) + "</td>"
	row = row + "<td>" + FormatUnit(val_type, val["value"].(float64)) + "</td>"
	return row
}

func executeQueryDirectPresence(query string, dataSource string) map[string]interface{} {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	ds := GetDataSource("TD-" + dataSource)

	buf := bytes.NewBuffer([]byte(query))
	// Default HTTP verb is "POST"
	verb := "POST"

	// Default domain and port for Elasticsearch cluster (currently hardcoded)
	requestStr := ds.Url + "/_msearch?max_concurrent_shard_requests=5"

	// Call the HTTP package's NewRequest() method
	req, err := http.NewRequest(verb, requestStr, buf)
	if err != nil {
		logger.Error("[TD]Inventory fetch request failed #1, err ", err)
		return nil
	}

	cfg := &tls.Config{InsecureSkipVerify: true}

	tr := &http.Transport{
		MaxIdleConns:    10,
		IdleConnTimeout: 30 * time.Second,
		TLSClientConfig: cfg,
	}

	req.SetBasicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword())
	req.Header.Set("Content-Type", "application/json")
	// Instantiate a new client object
	client := &http.Client{Transport: tr}

	// Pass HTTP request to Elasticsearch client and check for errors
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("[TD]Inventory fetch request failed #2, err ", err)
		return nil
	}
	// Close the response body after operations are complete
	defer resp.Body.Close()
	defer client.CloseIdleConnections()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

func executeQueryDirect(query string) map[string]interface{} {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	ds := GetDataSource("TD-Server-Infra-Process")

	buf := bytes.NewBuffer([]byte(query))
	// Default HTTP verb is "POST"
	verb := "POST"

	// Default domain and port for Elasticsearch cluster (currently hardcoded)
	requestStr := ds.Url + "/_msearch?max_concurrent_shard_requests=5"

	// Call the HTTP package's NewRequest() method
	req, err := http.NewRequest(verb, requestStr, buf)
	if err != nil {
		logger.Error("[TD]Inventory fetch request failed #1, err ", err)
		return nil
	}

	cfg := &tls.Config{InsecureSkipVerify: true}

	tr := &http.Transport{
		MaxIdleConns:    10,
		IdleConnTimeout: 30 * time.Second,
		TLSClientConfig: cfg,
	}

	req.SetBasicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword())
	req.Header.Set("Content-Type", "application/json")
	// Instantiate a new client object
	client := &http.Client{Transport: tr}

	// Pass HTTP request to Elasticsearch client and check for errors
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("[TD]Inventory fetch request failed #2, err ", err)
		return nil
	}
	// Close the response body after operations are complete
	defer resp.Body.Close()
	defer client.CloseIdleConnections()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

func updateTagValue(evt *EvalMatch, logs map[string]alertLog, metric string, tag string, value string) {
	log, _ := logs[metric]
	if log.tagValue == nil {
		log.tagValue = make(map[string]string)
	}
	log.tagValue[tag] = value
	logs[metric] = log

	if evt != nil {
		if evt.Tags == nil {
			evt.Tags = make(map[string]string)
		}
		evt.Tags[tag] = value
	}
}

// Eval evaluated the alert rule.
func (e *DefaultEvalHandler) Eval(context *EvalContext) {
	firing := true
	noDataFound := true
	conditionEvals := ""
	metricLock.RLock()
	log, ok := metricLog[context.Rule.ID]
	metricLock.RUnlock()
	if !ok {
		metricLock.Lock()
		context.MetricType = "Value"
		for _, tag := range context.Rule.AlertRuleTags {
			if tag.Key == "MetricType" {
				context.MetricType = tag.Value
			}
		}
		activeAlerts := len(metricLog)
		logger.Info("[TD]Creating metricLog for Rule: " + strconv.Itoa(int(context.Rule.ID)) + ", Active Alerts: " + strconv.Itoa(activeAlerts) + ", MetricType: " + context.MetricType)
		metricLog[context.Rule.ID] = make(map[string]alertLog)
		log = metricLog[context.Rule.ID]

		existingEvalData, err := sqlstore.GetAlertingAlertEvalData(context.Rule.ID)
		if err == nil {
			for _, existing := range existingEvalData {
				if existing.Acknowledged == nil {
					fls := false
					existing.Acknowledged = &fls
				}
				log[existing.EvalMatchesMetric] = alertLog{
					val:          existing.EvalMatchesValue.Float64,
					eventT:       existing.AlertNewStateDate.Unix(),
					reminderT:    existing.AlertNewStateDate.Unix(),
					acknowledged: *existing.Acknowledged,
					ackValue:     existing.AckValue.Float64,
				}
			}
		}

		metricLock.Unlock()
	}
	context.Rule.MetricChange = false

	for i := 0; i < len(context.Rule.Conditions); i++ {
		condition := context.Rule.Conditions[i]
		cr, err := condition.Eval(context)
		if err != nil {
			context.Error = err
		}

		// break if condition could not be evaluated
		if context.Error != nil {
			break
		}

		if i == 0 {
			firing = cr.Firing
			noDataFound = cr.NoDataFound
		}

		// calculating Firing based on operator
		if cr.Operator == "or" {
			firing = firing || cr.Firing
			noDataFound = noDataFound || cr.NoDataFound
		} else {
			firing = firing && cr.Firing
			noDataFound = noDataFound && cr.NoDataFound
		}

		if i > 0 {
			conditionEvals = "[" + conditionEvals + " " + strings.ToUpper(cr.Operator) + " " + strconv.FormatBool(cr.Firing) + "]"
		} else {
			conditionEvals = strconv.FormatBool(firing)
		}

		context.EvalMatches = append(context.EvalMatches, cr.EvalMatches...)
	}
	var unit string
	var metricAnnotate string
	var valueResolve string
	var reminder int64
	var OKMetricsPresenceInterval int
	var OKMetrics []string
	nilCleared := false
	context.Rule.OKNotify = true
	context.Rule.ImageRender = true
	context.MetricType = "Value"
	hasReminder := false
	dataSource := ""
	for _, tag := range context.Rule.AlertRuleTags {
		if tag.Key == "MetricType" {
			context.MetricType = tag.Value
		} else if tag.Key == "MetricUnit" {
			unit = tag.Value
		} else if tag.Key == "MetricAnnotate" {
			metricAnnotate = tag.Value
		} else if tag.Key == "AlertReminder" {
			hasReminder = true
			switch tag.Value {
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
				value, _ := strconv.Atoi(tag.Value)
				if value > 0 {
					reminder = int64(value) * 60
				}
			}
		} else if tag.Key == "AlertOKOnPresenceOfData" {
			data := strings.Split(tag.Value, "@")
			dataSource = data[0]
			if len(data) > 1 {
				OKMetricsPresenceInterval, _ = strconv.Atoi(data[1])
				OKMetricsPresenceInterval = OKMetricsPresenceInterval * 60
			} else {
				OKMetricsPresenceInterval = 600
			}
			logger.Error("Presence: dataSource: " + dataSource + ", duration: " + strconv.Itoa(OKMetricsPresenceInterval))
		} else if tag.Key == "AlertOKNotification" {
			if tag.Value == "disable" {
				context.Rule.OKNotify = false
			}
		} else if tag.Key == "AlertImageRender" {
			if tag.Value == "disable" {
				context.Rule.ImageRender = false
			}
		} else if tag.Key == "ValueResolve" {
			valueResolve = tag.Value
		}
	}
	termLen := len(log)
	if (context.EvalMatches == nil || len(context.EvalMatches) == 0) && termLen > 0 {
		nilCleared = true
		logger.Info("[TD]No EvalMatches, hence resetting cached terms, Rule: " + context.Rule.Name + ", ActiveMetrics: " + strconv.Itoa(termLen))
		for k := range log {
			if dataSource == "" {
				context.EvalMatches = append(context.EvalMatches, &EvalMatch{Tags: log[k].tagValue, Metric: k, Value: null.FloatFromPtr(nil), ValueE: "-", Annotation: "(OK)"})
				if context.Rule.OKNotify {
					context.Rule.MetricChange = true
				}
				delete(log, k)
			} else {
				OKMetrics = append(OKMetrics, k)
				logger.Error("Presence: OKMetric: " + k)
			}
		}
		var mapDeviceDoc map[string]bool
		if dataSource != "" && len(OKMetrics) > 0 {
			mapDeviceDoc = getPresenseOfMetric(dataSource, OKMetrics, uint64(time.Now().Unix()-int64(OKMetricsPresenceInterval))*1000, uint64(time.Now().Unix()*1000))
		}
		for m := range OKMetrics {
			ip := findIP(OKMetrics[m])
			if mapDeviceDoc[ip] {
				context.EvalMatches = append(context.EvalMatches, &EvalMatch{Tags: log[OKMetrics[m]].tagValue, Metric: OKMetrics[m], Value: null.FloatFromPtr(nil), ValueE: "-", Annotation: "(OK)"})
				if context.Rule.OKNotify {
					context.Rule.MetricChange = true
				}
				delete(log, OKMetrics[m])
				logger.Error("Presence: Good OK metric: " + OKMetrics[m])
			}
		}
	}
	if !nilCleared && context.EvalMatches != nil && len(context.EvalMatches) > 0 && (firing || context.PrevAlertState == models.AlertStateAlerting) {
		var match bool
		for k := range log {
			match = false
			for _, evt := range context.EvalMatches {
				if k == evt.Metric {
					match = true
					break
				} else if strings.Contains(k, evt.Metric) && (metricAnnotate == "DeviceName" || metricAnnotate == "DeviceDescription" || metricAnnotate == "GroupName" || metricAnnotate == "LocGroupName" || metricAnnotate == "OrgGroupName" || metricAnnotate == "GroupOfGroupName" || metricAnnotate == "GroupOfLocGroupName" || metricAnnotate == "GroupOfOrgGroupName") {
					evt.Metric = k
					match = true
					break
				}
			}
			if !match {
				if dataSource == "" {
					context.EvalMatches = append(context.EvalMatches, &EvalMatch{Tags: log[k].tagValue, Metric: k, Value: null.FloatFromPtr(nil), ValueE: "-", Annotation: "(OK)"})
					if context.Rule.OKNotify {
						context.Rule.MetricChange = true
					}
					delete(log, k)
				} else {
					OKMetrics = append(OKMetrics, k)
					logger.Error("Presence: OKMetric: " + k)
				}
			}
		}
		var mapDeviceDoc map[string]bool
		if dataSource != "" && len(OKMetrics) > 0 {
			mapDeviceDoc = getPresenseOfMetric(dataSource, OKMetrics, uint64(time.Now().Unix()-int64(OKMetricsPresenceInterval))*1000, uint64(time.Now().Unix()*1000))
			for m := range OKMetrics {
				if mapDeviceDoc[OKMetrics[m]] {
					context.EvalMatches = append(context.EvalMatches, &EvalMatch{Tags: log[OKMetrics[m]].tagValue, Metric: OKMetrics[m], Value: null.FloatFromPtr(nil), ValueE: "-", Annotation: "(OK)"})
					if context.Rule.OKNotify {
						context.Rule.MetricChange = true
					}
					delete(log, OKMetrics[m])
					logger.Error("Presence: Good OK metric: " + OKMetrics[m])
				}
			}
		}
		for _, evt := range context.EvalMatches {
			evt.HasReminder = hasReminder
			cur, ok := log[evt.Metric]
			if !ok && evt.Annotation != "(OK)" {
				log[evt.Metric] = alertLog{
					val:          evt.Value.Float64,
					eventT:       time.Now().Unix(),
					reminderT:    time.Now().Unix(),
					acknowledged: false,
					ackValue:     0,
				}
				evt.Annotation = "(New)"
				logger.Info("[TD]New metric for alert: " + context.Rule.Name + ", metricName: " + evt.Metric + ", ActiveMetrics: " + strconv.Itoa(termLen))
				context.Rule.MetricChange = true
				evt.ValueE = FormatUnit(unit, evt.Value.Float64)
			} else {
				if evt.Annotation != "(OK)" {
					evt.ValueE = FormatUnit(unit, evt.Value.Float64)
					if reminder > 0 && (time.Now().Unix()-cur.reminderT) >= reminder && !cur.acknowledged {
						context.Rule.MetricChange = true
						evt.Annotation = "(Reminder)"
						cur.reminderT = time.Now().Unix()
						log[evt.Metric] = cur
						logger.Info("[TD]Reminder for alert: " + context.Rule.Name + ", metricName: " + evt.Metric + ", ActiveMetrics: " + strconv.Itoa(termLen))
					} else if cur.acknowledged {
						logger.Info("[TD]Acked metric for alert: " + context.Rule.Name + ", metricName: " + evt.Metric + ", ActiveMetrics: " + strconv.Itoa(termLen) + ", Ack: " + strconv.FormatBool(cur.acknowledged) + ", AckValue" + strconv.Itoa(int(cur.ackValue)))
						cur.reminderT = time.Now().Unix()
						log[evt.Metric] = cur
					}
				}
			}
			if ok && evt.Tags == nil && cur.tagValue != nil {
				evt.Tags = make(map[string]string)
				for k, v := range cur.tagValue {
					evt.Tags[k] = v
				}
			}
			if metricAnnotate != "" {
				annotations := strings.Split(metricAnnotate, ",")
				for _, annotation := range annotations {
					annotation = strings.TrimSpace(annotation)
					if annotation == "DeviceDescription" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var description string
						description = proxy.GetDeviceDescription(0, evt.Metric, false)
						if description != "" {
							evt.Metric = evt.Metric + "(" + description + ")"
						}
					} else if annotation == "ProcessDetailsByMEM" && evt.Annotation == "(New)" {
						supportedMetric := GetTopProcessesByMEM(uint64(time.Now().Unix()-1800)*1000, uint64(time.Now().Unix()*1000), evt.Metric)
						if supportedMetric != "" {
							evt.SupportM = template.HTML(supportedMetric)
						}
					} else if annotation == "ProcessDetailsByCPU" && evt.Annotation == "(New)" {
						supportedMetric := GetTopProcessesByCPU(uint64(time.Now().Unix()-1800)*1000, uint64(time.Now().Unix()*1000), evt.Metric)
						if supportedMetric != "" {
							evt.SupportM = template.HTML(supportedMetric)
						}
					} else if annotation == "GroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupName", name)
						}
					} else if annotation == "LocGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetLocGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "LocGroupName", name)
						}
					} else if annotation == "OrgGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetOrgGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "OrgGroupName", name)
						}
					} else if annotation == "GroupOfGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupOfGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupOfGroupName", name)
						}
					} else if annotation == "GroupOfLocGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupOfLocGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupOfLocGroupName", name)
						}
					} else if annotation == "GroupOfOrgGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupOfOrgGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupOfOrgGroupName", name)
						}
					} else if annotation == "DeviceName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetDeviceName(0, evt.Metric, false)
						if name != "" {
							cur, _ := log[evt.Metric]
							delete(log, evt.Metric)
							evt.Metric = evt.Metric + "(" + name + ")"
							log[evt.Metric] = cur
							updateTagValue(evt, log, evt.Metric, "DeviceName", name)
						}
					} else if annotation == "IpToHostName" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetHostFromIP(0, evt.Metric, false)
						if name != "" {
							evt.Metric = evt.Metric + "(" + name + ")"
						}
					} else if annotation == "IpToHostAdapter" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetHostFromIP(0, evt.Metric, true)
						if name != "" {
							evt.Metric = evt.Metric + "(" + name + ")"
						}
					}
				}
			}
			if valueResolve != "" {
				var proxy pluginproxy.DataSourceProxy
				proxy.GetEnumValue("", valueResolve, strconv.Itoa(int(evt.Value.Float64)))
			}
		}
	} else if !nilCleared && context.EvalMatches != nil && len(context.EvalMatches) > 0 {
		logger.Info("Eval Matches, new cond Rule = " + context.Rule.Name + ", Matches = " + strconv.Itoa(len(context.EvalMatches)) + ", lastState = " + string(context.PrevAlertState) + ", Firing = " + strconv.FormatBool(firing) + ", logs = " + strconv.Itoa(len(log)))
		for _, evt := range context.EvalMatches {
			evt.ValueE = FormatUnit(unit, evt.Value.Float64)
			if cur, ok := log[evt.Metric]; ok && evt.Tags == nil && cur.tagValue != nil {
				evt.Tags = make(map[string]string)
				for k, v := range cur.tagValue {
					evt.Tags[k] = v
				}
			}
			if metricAnnotate != "" {
				annotations := strings.Split(metricAnnotate, ",")
				for _, annotation := range annotations {
					annotation = strings.TrimSpace(annotation)
					if annotation == "DeviceDescription" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var description string
						description = proxy.GetDeviceDescription(0, evt.Metric, false)
						if description != "" {
							evt.Metric = evt.Metric + "(" + description + ")"
						}
					} else if annotation == "GroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupName", name)
						}
					} else if annotation == "LocGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetLocGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "LocGroupName", name)
						}
					} else if annotation == "OrgGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetOrgGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "OrgGroupName", name)
						}
					} else if annotation == "GroupOfGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupOfGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupOfGroupName", name)
						}
					} else if annotation == "GroupOfLocGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupOfLocGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupOfLocGroupName", name)
						}
					} else if annotation == "GroupOfOrgGroupName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetGroupOfOrgGroupName(0, evt.Metric, false)
						if name != "" {
							updateTagValue(evt, log, evt.Metric, "GroupOfOrgGroupName", name)
						}
					} else if annotation == "DeviceName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetDeviceName(0, evt.Metric, false)
						if name != "" {
							cur, _ := log[evt.Metric]
							delete(log, evt.Metric)
							evt.Metric = evt.Metric + "(" + name + ")"
							log[evt.Metric] = cur
							updateTagValue(evt, log, evt.Metric, "DeviceName", name)
						}
					} else if annotation == "IpToHostName" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetHostFromIP(0, evt.Metric, false)
						if name != "" {
							evt.Metric = evt.Metric + "(" + name + ")"
						}
					} else if annotation == "IpToHostAdapter" && evt.Annotation == "(New)" {
						var proxy pluginproxy.DataSourceProxy
						var name string
						name = proxy.GetHostFromIP(0, evt.Metric, true)
						if name != "" {
							evt.Metric = evt.Metric + "(" + name + ")"
						}
					}
				}
			}
			if valueResolve != "" {
				var proxy pluginproxy.DataSourceProxy
				proxy.GetEnumValue("", valueResolve, strconv.Itoa(int(evt.Value.Float64)))
			}
		}
	}

	context.ConditionEvals = conditionEvals + " = " + strconv.FormatBool(firing)
	context.Firing = firing
	context.NoDataFound = noDataFound
	context.EndTime = time.Now()

	elapsedTime := context.EndTime.Sub(context.StartTime).Nanoseconds() / int64(time.Millisecond)
	metrics.MAlertingExecutionTime.Observe(float64(elapsedTime))
}

func UpdateMetricAckStatus(alertId int64, metricName string, acknowledged bool, ackValue float64) {
	metricLock.Lock()
	defer metricLock.Unlock()

	if log, ok := metricLog[alertId]; ok {
		if entry, exists := log[metricName]; exists {
			entry.acknowledged = acknowledged
			entry.ackValue = ackValue
			log[metricName] = entry
		}
	}
}

func RefreshAckStatusFromDB() (err error) {
	metricLock.Lock()
	defer metricLock.Unlock()

	alert_ids := []int64{}
	for id := range metricLog {
		alert_ids = append(alert_ids, id)
	}
	// fmt.Println("alert_ids", alert_ids)
	evalAcks, err := sqlstore.GetAckStatusForIds(alert_ids)
	if err != nil {
		return
	}
	for _, ack := range evalAcks {
		if _, ok := metricLog[ack.AlertId]; ok {
			if _, ok := metricLog[ack.AlertId][ack.EvalMatchesMetric]; ok {
				metric := metricLog[ack.AlertId][ack.EvalMatchesMetric]
				metric.acknowledged = ack.Acknowledged
				metric.ackValue = ack.AckValue
				metricLog[ack.AlertId][ack.EvalMatchesMetric] = metric
				// fmt.Println("ack", ack)
			}
		}
	}
	// for id, log := range metricLog {
	// 	fmt.Println(id)
	// 	for k, v := range log {
	// 		fmt.Println(k, v)
	// 	}
	// }
	return
}
