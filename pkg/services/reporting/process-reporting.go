package reporting

import (
	"encoding/base64"
	"encoding/json"
)

type reportProcessConfg struct {
	locationString  string
	isAggPanel      bool
	date_histogram  string //keyname
	dHisto          bool
	hasTerms        bool
	hasCount        bool
	hasFilter       bool
	columnOrder     []string
	columnOrderMap  map[string]int
	fromDhisto      bool
	fieldForCount   string
	clearRcurKeyVal bool
	// files           []string
	// aliasId         map[string]string
	hasTermsParent bool
	hasTermsChild  bool
	hasPdfFile     bool
	hasCsvFile     bool
	hasExcelFile   bool
	// IteratorValue  string
}

type mailBody struct {
	reportName    string
	dashboardName string
	timeZone      string
	startTime     string
	endTime       string
	duration      string
	data          map[string][][]string
}

func (r *Report) process_reporting(id string) (files []string, hasData, hasRenderedPanels, mailStatus bool, rk ReportKeeper, err error) {
	return
}

func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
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
