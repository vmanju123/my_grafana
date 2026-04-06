package reporting

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/grafana/grafana/pkg/api"
	"github.com/grafana/grafana/pkg/api/pluginproxy"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
	elastic "github.com/olivere/elastic/v7"
)

// type ReportFilterConfig struct {
// 	IndexName string `json:"index"`
// 	Field     string `json:"field"`
// 	Timestamp string `json:"timestamp"`
// 	Format    string `json:"format"`
// 	Gte       string `json:"gte"`
// 	Lte       string `json:"lte"`
// }

// type ReportPanel struct {
// 	PanelID     string
// 	PanelName   string
// 	PanelType   string
// 	PanelConf   string
// 	QueryString string
// 	IndexName   string
// 	IsCount     bool
// 	SourceURL   string
// 	// FilterConfig []ReportFilterConfig
// 	FieldConfig     string
// 	Transformations string
// 	Targets         string
// 	Description     string
// 	// CsvFile     bool
// 	// PieChart    bool
// 	// Graph       bool
// 	// TimeSeries  bool
// 	// Stat        bool
// 	// Guage       bool
// 	// BarGuage    bool
// 	// HeatMap     bool
// }

type ReportElasticConfig struct {
	EmailID              string
	ReportName           string
	DashboardID          string
	DashboardName        string
	DashboardDescription string
	ReportType           string
	FileType             string
	Filter               string
	RendFilter           string
	Resolution           string
	TableInPdf           bool
	ReportPanels         []models.ReportPanel `json:"rpanels"`
	Rconfig              models.ReportConfig  `json:"rconfig"`
}

func (rec *ReportElasticConfig) GetPostgresConfig() ReportPostgresConfig {
	return ReportPostgresConfig{
		ID:                   rec.Rconfig.ReportId,
		EmailID:              rec.EmailID,
		ReportName:           rec.ReportName,
		DashboardID:          rec.DashboardID,
		DashboardName:        rec.DashboardName,
		ReportType:           rec.ReportType,
		Filter:               rec.Filter,
		DashboardDescription: rec.DashboardDescription,
		FileType:             rec.FileType,
		Resolution:           rec.Resolution,
		RendFilter:           rec.RendFilter,
		ReportPanels:         rec.ReportPanels,
		Rconfig:              rec.Rconfig,
		TableInPdf:           rec.TableInPdf,
	}
}

var report Report

func createIndexIfnotExists(client *elastic.Client) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Println("report: elastic connection refused", ":", rec)
		}
	}()

	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	exists, err := client.IndexExists("report").Do(context.Background())
	if err != nil {
		panic(err)
	}
	if !exists {
		createIndex, err := client.CreateIndex("report").Do(context.Background())

		if err != nil {
			panic(err)
		}
		if !createIndex.Acknowledged {
			fmt.Printf("createIndex    Not acknowledged")
		}
	}
}

func (rec *ReportElasticConfig) addReportToIndex(client *elastic.Client) error {
	if rec.Rconfig.ReportId == "" {
		return nil
	}
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	_, err := client.Index().
		Index("report").
		Id(rec.Rconfig.ReportId).
		BodyJson(rec).
		Do(context.Background())
	if err != nil {
		return err
		// panic(err)
	}
	// fmt.Printf("Indexed report %s to index %s, type %s\n", put1.Id, put1.Index, put1.Type)
	return nil
}

func (rec *ReportElasticConfig) GetEReportConfigFromId(id string, client *elastic.Client) {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	rc := getConfigFromTable(id)

	if rc.ReportId == "" {
		// return
	} else {
		rec.getDataFromIndex(rc.ReportId, client)
	}
}

// func (rec *ReportElasticConfig) GetIteratorValues(iterator, index string, client *elastic.Client, startTime, endTime time.Time) (interations []string, err error) {
// 	iterator = strings.Join(strings.Split(iterator, ":")[1:], ":")
// 	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
// 	// qstring := `
// 	// 	{
// 	// 		"size": 0,
// 	// 		"aggs": {
// 	// 			"distinct_values": {
// 	// 			"terms": {
// 	// 				"field": "agent.name",
// 	// 				"size": 10000  // adjust size as needed
// 	// 			}
// 	// 			}
// 	// 		}
// 	// 	}
// 	// `
// 	// todo: get ts from datasource JsonData
// 	timeRangeQuery := elastic.NewRangeQuery("ts").
// 		Gte(startTime.UnixMilli()).
// 		Lte(endTime.UnixMilli())

// 	aggs := elastic.NewTermsAggregation().
// 		Field(iterator).
// 		Size(10000)

// 	searchResult, err := client.Search().
// 		Index(index).
// 		Size(0).               // We only want aggregation results
// 		Query(timeRangeQuery). // Apply the time range filter here
// 		Aggregation("distinct_values", aggs).
// 		Do(context.Background())
// 	if err != nil {
// 		fmt.Println("Search failed: %s", err)
// 		return
// 	}

// 	agg, found := searchResult.Aggregations.Terms("distinct_values")
// 	if !found {
// 		fmt.Println("Aggregations not found")
// 		return
// 	}

// 	// fmt.Println("Distinct Values:")
// 	for _, bucket := range agg.Buckets {
// 		interations = append(interations, bucket.Key.(string))
// 		// fmt.Printf("- %s (count: %d)\n", bucket.Key, bucket.DocCount)
// 	}
// 	// fmt.Println("interations len", len(interations))
// 	return
// }

// func getMassagedQueryString(qstring string, cfg *setting.Cfg) (newString string) {
// 	var proxy pluginproxy.DataSourceProxy
// 	ds := api.GetReportDataSource()
// 	_, newString = proxy.GetQueryString(&ds, cfg, 1, qstring)
// 	return
// }

func (rec *ReportElasticConfig) GetIteratorValues(iterator string, startTime, endTime time.Time, cfg *setting.Cfg) (interations []string, err error) {
	// iterator = strings.Join(strings.Split(iterator, ":")[1:], ":")
	// fmt.Println("iterator", iterator)
	field := ""
	query := "*"
	var min_doc_count float64 = 0
	var size float64 = 10000
	var iterationQuery map[string]interface{}
	index := ""
	if err := json.Unmarshal([]byte(iterator), &iterationQuery); err != nil {
		field = strings.Join(strings.Split(iterator, ":")[1:], ":")
	} else {
		if fieldl, ok := iterationQuery["field"]; ok {
			field = fieldl.(string)
			// fmt.Println("field", field)
		}
		if queryl, ok := iterationQuery["query"]; ok {
			query = queryl.(string)
		}
		if min_doc_countl, ok := iterationQuery["min_doc_count"]; ok {
			min_doc_count = min_doc_countl.(float64)
		}
		if sizel, ok := iterationQuery["size"]; ok {
			size = sizel.(float64)
		}
		if ds1, ok := iterationQuery["datasource"]; ok {
			db, ok := getdatabseIndexFromDatasource(ds1.(string))
			if ok {
				index = db
			}
		}
	}

	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	qstring := fmt.Sprintf(`
	    {
	        "size": 0,
	        "query": {
	            "bool": {
	                "filter": [{
	                        "range": {
	                            "%s": {
	                                "gte": %d,
	                                "lte": %d,
	                                "format": "epoch_millis"
	                            }
	                        }
	                    }, {
	                        "query_string": {
	                            "analyze_wildcard": true,
	                            "query": "%s"
	                        }
	                    }
	                ]
	            }
	        },
	        "aggs": {
	            "1": {
	                "terms": {
	                    "field": "%s",
	                    "size": %f,
	                    "order": {
	                        "_key": "desc"
	                    },
	                    "min_doc_count": %f
	                }
	            }
	        }
	    }`, "ts", startTime.UnixMilli(), endTime.UnixMilli(), query, field, size, min_doc_count)
	// }`, "@timstamp", startTime.UnixMilli(), endTime.UnixMilli(), iterator)
	qstring = strings.Join(strings.Fields(qstring), " ")
	// fmt.Println("iteration qstring", qstring)
	// fmt.Println("iteration index", index)
	var proxy pluginproxy.DataSourceProxy
	ds := api.GetReportDataSource()
	// ds := api.GetDataSource("TD-Server-Infra-Process")

	// fmt.Println("qstring before", qstring)
	newProxy, qstring := proxy.GetQueryString(&ds, cfg, 1, qstring)
	// fmt.Println("qstring after", qstring)
	apiUrl := ds.Url + "/_search?"

	var jsonStr = []byte(qstring)
	req, err := http.NewRequest("POST", apiUrl, bytes.NewBuffer(jsonStr))
	if err != nil {
		fmt.Println("Unable to make elastic request GetIteratorValues", "http.NewRequest", err)
		// panic(err)
		return
	}

	q := req.URL.Query()
	q.Add("search_type", "query_then_fetch")
	q.Add("ignore_unavailable", "true")
	q.Add("index", index)
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", "Basic "+basicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword()))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Unable to send http elastic request GetIteratorValues", "client.Do(req)", err)
		// panic(err)
		return
	}
	defer resp.Body.Close()
	defer client.CloseIdleConnections()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	// fmt.Println("result before massage", result)
	newProxy.GetMassagedData(&result, &ds, cfg, qstring)
	// fmt.Println("result after massage", result)

	aggs := getJson(result)["aggregations"]
	distinct_values := getJson(aggs)["1"]
	buckets := getJson(distinct_values)["buckets"]

	for _, bucketval := range getJsonArr(buckets) {
		interations = append(interations, fmt.Sprint(bucketval["key"]))
	}

	// for _, bucketval := range result["aggs"].(map[string]interface{})["distinct_values"].(map[string]interface{})["buckets"].([]interface{}) {
	// 	interations = append(interations, getJson(bucketval)["key"].(string))
	// }

	return
}

func (rec *ReportElasticConfig) getDataFromIndex(Id string, client *elastic.Client) {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Unable to get data from Index", r)
		}
	}()

	// var res ReportElasticConfig
	get1, err := client.Get().
		Index("report").
		Id(Id).
		Do(context.Background())
	if err != nil {
		switch {
		case elastic.IsNotFound(err):
			panic(fmt.Sprintf("Document not found: %v", err))
		case elastic.IsTimeout(err):
			panic(fmt.Sprintf("Timeout retrieving document: %v", err))
		case elastic.IsConnErr(err):
			panic(fmt.Sprintf("Connection problem: %v", err))
		default:
			// Some other kind of error
			panic(err)
		}
	}
	err = json.Unmarshal(get1.Source, &rec)
	if err != nil {
		panic(err)
	}

	// fmt.Printf("Got document %s in version %d from index %s, type %s\n", get1.Id, get1.Version, get1.Index, get1.Type)
}

func (rec *ReportElasticConfig) getAllEReports() ([]ReportElasticConfig, error) {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	client := report.getElasticClient()

	var res []ReportElasticConfig
	searchResult, err := client.Search().
		Size(100).
		Index("report").
		Do(context.Background())

	if err != nil {
		return nil, err
	}

	if searchResult.TotalHits() > 0 {
		for _, hit := range searchResult.Hits.Hits {
			var r ReportElasticConfig
			err := json.Unmarshal(hit.Source, &r)
			if err != nil {
				// Deserialization failed
				fmt.Println(err)
			}
			res = append(res, r)
		}
	} else {
		return nil, nil
	}
	return res, nil
}

func (rec *ReportElasticConfig) ModifyElasticReport(id string) error {
	if id == "" {
		return nil
	}
	if id != rec.Rconfig.ReportId {
		return nil
	}
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	client := report.getElasticClient()

	_, err := client.Update().Index("report").Id(id).
		// DocAsUpsert(true).
		Doc(rec).
		Do(context.Background())

	if err != nil {
		return err
		// panic(err)
	}
	// fmt.Printf("New version of report %q is now %d", update.Id, update.Version)
	return nil
}

func (rec *ReportElasticConfig) deleteFromElasticDB(id string) (string, error) {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	client := report.getElasticClient()

	q := elastic.NewTermQuery("_id", id)

	deleteIndex, err := client.DeleteByQuery().
		Index("report").
		Query(q).
		Do(context.TODO())
	if err != nil {
		return "", err
		// panic(err)
	}

	if deleteIndex.Total > 0 {
		return "Report Removed", nil
	} else {
		return "", nil
	}
}
