package models

import "fmt"

type ReportElasticConfig struct {
	EmailID              string
	ReportName           string
	DashboardID          string
	DashboardName        string
	DashboardDescription string
	FileType             string
	Resolution           string
	ReportType           string
	Filter               string
	RendFilter           string
	TableInPdf           bool
	ReportPanels         []ReportPanel `json:"rpanels"`
	Rconfig              ReportConfig  `json:"rconfig"`
}

type ReportPanel struct {
	PanelID         string
	PanelName       string
	PanelType       string
	PanelConf       string
	QueryString     string
	IndexName       string
	IsCount         bool
	SourceURL       string
	FieldConfig     string
	Transformations string
	Targets         string
	Description     string
}

type ReportConfig struct {
	ReportId    string
	EntryId     int
	PanelList   []string
	TimeZone    string
	Schedule    string
	Duration    string
	Seconds     string
	Minute      string
	Hour        string
	DayMonth    string
	Month       string
	DayWeek     string
	State       bool
	Offset      int
	StartOffset int
	Range       bool
	StartTime   string
	EndTime     string
	// StartTimeRange   string
	// EndTimeRange     string
	IterationStatus         bool
	IteratorVariable        string
	MailContent             bool
	MailContentRecords      int
	ScheduledCustomDuration ScheduledCustomDuration
}

type FieldConfig struct {
	KeyName        string
	Matcher        string
	AliasName      string
	Unit           string
	CustomWidth    float64
	Mappings       map[string]string
	FinalizedName  string
	FinalizedIndex int
	Url            map[string]string
	Thresholds     map[int]string
	// transformations transformations
}

type ScheduledCustomDuration struct {
	StartMinute  int
	StartHour    int
	StartDay     int
	EndMinute    int
	EndHour      int
	EndDay       int
	DurationType string
}

// func (scd *ScheduledCustomDuration) UnmarshalJSON(data []byte) error {
// 	var infv map[string]any

// 	// var infOrig any
// 	// err := json.Unmarshal(data, &infOrig)
// 	// if err != nil {
// 	// 	fmt.Println(1, err)
// 	// 	return err
// 	// }
// 	// // fmt.Println(string(data))

// 	// switch infOrig.(type) {
// 	// case string:
// 	// 	fmt.Println("string")
// 	// 	var infstr any
// 	// 	err := json.Unmarshal([]byte(infOrig.(string)), &infstr)
// 	// 	if err != nil {
// 	// 		return err
// 	// 	}
// 	// 	datav, err := json.Marshal(infstr)
// 	// 	if err != nil {
// 	// 		return err
// 	// 	}
// 	// 	data = datav
// 	// }

// 	// fmt.Println(string(data))

// 	err := json.Unmarshal(data, &infv)
// 	if err != nil {
// 		fmt.Println(2, err)
// 		return err
// 	}
// 	for k, v := range infv {
// 		switch k {
// 		case "StartMinute":
// 			scd.StartMinute = v.(int)
// 			// if v.(string) != "" {
// 			// 	scd.StartMinute, err = strconv.Atoi(v.(string))
// 			// 	if err != nil {
// 			// 		return err
// 			// 	}
// 			// }
// 		case "StartHour":
// 			scd.StartHour = v.(int)
// 			// if v.(string) != "" {
// 			// 	scd.StartHour, err = strconv.Atoi(v.(string))
// 			// 	if err != nil {
// 			// 		return err
// 			// 	}
// 			// }
// 		case "StartDay":
// 			scd.StartDay = v.(int)
// 			// if v.(string) != "" {
// 			// 	scd.StartDay, err = strconv.Atoi(v.(string))
// 			// 	if err != nil {
// 			// 		return err
// 			// 	}
// 			// }
// 		case "EndMinute":
// 			scd.EndMinute = v.(int)

// 			// if v.(string) != "" {
// 			// scd.EndMinute, err = strconv.Atoi(v.(string))
// 			// if err != nil {
// 			// 	return err
// 			// }
// 			// }
// 		case "EndHour":
// 			scd.EndHour = v.(int)

// 			// if v.(string) != "" {
// 			// scd.EndHour, err = strconv.Atoi(v.(string))
// 			// if err != nil {
// 			// 	return err
// 			// }
// 			// }
// 		case "EndDay":
// 			scd.EndDay = v.(int)
// 			// if v.(string) != "" {
// 			// 	scd.EndDay, err = strconv.Atoi(v.(string))
// 			// 	if err != nil {
// 			// 		return err
// 			// 	}
// 			// }
// 		case "DurationType":
// 			scd.DurationType = v.(string)
// 		default:
// 		}

// 	}
// 	return nil
// }

// func (scd ScheduledCustomDuration) MarshalJSON() ([]byte, error) {
// 	return json.Marshal(struct {
// 		StartMinute  string
// 		StartHour    string
// 		StartDay     string
// 		EndMinute    string
// 		EndHour      string
// 		EndDay       string
// 		DurationType string
// 	}{
// 		StartMinute:  strconv.Itoa(scd.StartMinute),
// 		StartHour:    strconv.Itoa(scd.StartHour),
// 		StartDay:     strconv.Itoa(scd.StartDay),
// 		EndMinute:    strconv.Itoa(scd.EndMinute),
// 		EndHour:      strconv.Itoa(scd.EndHour),
// 		EndDay:       strconv.Itoa(scd.EndDay),
// 		DurationType: scd.DurationType,
// 	})
// }

func (f *FieldConfig) String() string {
	return fmt.Sprintf("keyName %s, matcher %s,aliasName %s,unit %s,customWidth %f, url %s etc...",
		f.KeyName,
		f.Matcher,
		f.AliasName,
		f.Unit,
		f.CustomWidth,
		f.Url,
	)
}
