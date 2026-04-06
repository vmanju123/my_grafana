package reporting

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/grafana/grafana/pkg/api"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
)

type ReportPostgresConfig struct {
	ID                   string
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
	EntryId              int
}

func (rpc *ReportPostgresConfig) GetElasticConfig() ReportElasticConfig {
	return ReportElasticConfig{
		EmailID:              rpc.EmailID,
		ReportName:           rpc.ReportName,
		DashboardID:          rpc.DashboardID,
		DashboardName:        rpc.DashboardName,
		ReportType:           rpc.ReportType,
		Filter:               rpc.Filter,
		RendFilter:           rpc.RendFilter,
		Resolution:           rpc.Resolution,
		FileType:             rpc.FileType,
		DashboardDescription: rpc.DashboardDescription,
		TableInPdf:           rpc.TableInPdf,
		ReportPanels:         rpc.ReportPanels,
		Rconfig:              rpc.Rconfig,
	}
}

type ReportData struct {
	ID                   string `xorm:"'id'"`
	EmailID              string `xorm:"'email_id'"`
	ReportName           string `xorm:"'report_name'"`
	DashboardID          string `xorm:"'dashboard_id'"`
	DashboardName        string `xorm:"'dashboard_name'"`
	DashboardDescription string `xorm:"'dashboard_description'"`
	ReportType           string `xorm:"'report_type'"`
	FileType             string `xorm:"'file_type'"`
	FilterText           string `xorm:"'filter_text'"`
	RendFilter           string `xorm:"'render_filter'"`
	Resolution           string `xorm:"'resolution'"`
	TableInPdf           bool   `xorm:"'table_in_pdf'"`
	RPanels              string `xorm:"'rpanels'"`
	RConfig              string `xorm:"'rconfig'"`
	EntryId              int
}

func GetReportPostgresConfigFromReportData(rd ReportData) (rpc ReportPostgresConfig) {
	var rpanels []models.ReportPanel
	if err := json.Unmarshal([]byte(rd.RPanels), &rpanels); err != nil {
		fmt.Println("Error unmarshaling rpanel:", err)
	}
	var rconfig models.ReportConfig
	if err := json.Unmarshal([]byte(rd.RConfig), &rconfig); err != nil {
		fmt.Println("Error unmarshaling rconfig:", err)
	}
	rconfig.EntryId = rd.EntryId
	return ReportPostgresConfig{
		ID:                   rd.ID,
		EmailID:              rd.EmailID,
		ReportName:           rd.ReportName,
		DashboardID:          rd.DashboardID,
		DashboardName:        rd.DashboardName,
		DashboardDescription: rd.DashboardDescription,
		ReportType:           rd.ReportType,
		FileType:             rd.FileType,
		Resolution:           rd.Resolution,
		TableInPdf:           rd.TableInPdf,
		Filter:               rd.FilterText,
		RendFilter:           rd.RendFilter,
		ReportPanels:         rpanels,
		Rconfig:              rconfig,
		EntryId:              rd.EntryId,
	}
}

func GetReportDataFromReportPostgresConfig(rpc ReportPostgresConfig) (rd ReportData) {
	rpc.Rconfig.EntryId = rpc.EntryId

	rpanelJSON, err := json.Marshal(rpc.ReportPanels)
	if err != nil {
		fmt.Println("error in marshaling report panels ", err)
	}

	reportConfigJSON, err := json.Marshal(rpc.Rconfig)
	if err != nil {
		fmt.Println("error in marshaling report config ", err)
	}
	return ReportData{
		ID:                   rpc.ID,
		EmailID:              rpc.EmailID,
		ReportName:           rpc.ReportName,
		DashboardID:          rpc.DashboardID,
		DashboardName:        rpc.DashboardName,
		DashboardDescription: rpc.DashboardDescription,
		ReportType:           rpc.ReportType,
		FileType:             rpc.FileType,
		Resolution:           rpc.Resolution,
		TableInPdf:           rpc.TableInPdf,
		FilterText:           rpc.Filter,
		RendFilter:           rpc.RendFilter,
		RPanels:              string(rpanelJSON),
		RConfig:              string(reportConfigJSON),
		EntryId:              rpc.EntryId,
	}
}

func (recPg *ReportPostgresConfig) getAllReportsPg() ([]ReportPostgresConfig, error) {
	var res []ReportData
	err := x.Find(&res)
	if err != nil {
		fmt.Println("Error fetching data:", err)
	}
	var response []ReportPostgresConfig
	for _, record := range res {
		// var rpanels []ReportPanel
		// if err := json.Unmarshal([]byte(record.RPanels), &rpanels); err != nil {
		// 	fmt.Println("Error unmarshaling rpanel:", err)
		// }
		// var rconfig ReportConfig
		// if err := json.Unmarshal([]byte(record.RConfig), &rconfig); err != nil {
		// 	fmt.Println("Error unmarshaling rconfig:", err)
		// }
		// rconfig.EntryId = record.EntryId
		// reportData := ReportPostgresConfig{
		// 	ID:                   record.ID,
		// 	EmailID:              record.EmailID,
		// 	ReportName:           record.ReportName,
		// 	DashboardID:          record.DashboardID,
		// 	DashboardName:        record.DashboardName,
		// 	DashboardDescription: record.DashboardDescription,
		// 	ReportType:           record.ReportType,
		// 	FileType:             record.FileType,
		// 	Resolution:           record.Resolution,
		// 	TableInPdf:           record.TableInPdf,
		// 	Filter:               record.FilterText,
		// 	ReportPanels:         rpanels,
		// 	Rconfig:              rconfig,
		// 	EntryId:              record.EntryId,
		// }
		rpc := GetReportPostgresConfigFromReportData(record)
		response = append(response, rpc)
	}
	return response, nil
}

func getdatabseIndexFromDatasource(datasource string) (index string, has bool) {
	has, err := x.SQL("SELECT database FROM data_source WHERE name = ?", datasource).Get(&index)
	if err != nil {
		fmt.Println(err)
		has = false
	}
	return
}

func GetEReportConfigFromIdPg(id string) ReportPostgresConfig {
	var res []ReportData
	var rdata ReportPostgresConfig

	err := x.SQL(`SELECT * FROM report_data WHERE id = ?`, id).Find(&res)
	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	var response []ReportPostgresConfig
	for _, record := range res {
		// var rpanels []ReportPanel
		// if err := json.Unmarshal([]byte(record.RPanels), &rpanels); err != nil {
		// 	fmt.Println("Error unmarshaling rpanel:", err)
		// }
		// var rconfig ReportConfig
		// if err := json.Unmarshal([]byte(record.RConfig), &rconfig); err != nil {
		// 	fmt.Println("Error unmarshaling rconfig:", err)
		// }
		// rconfig.EntryId = record.EntryId
		// reportData := ReportPostgresConfig{
		// 	ID:                   record.ID,
		// 	EmailID:              record.EmailID,
		// 	ReportName:           record.ReportName,
		// 	DashboardID:          record.DashboardID,
		// 	DashboardName:        record.DashboardName,
		// 	ReportType:           record.ReportType,
		// 	Filter:               record.FilterText,
		// 	Resolution:           record.Resolution,
		// 	TableInPdf:           record.TableInPdf,
		// 	FileType:             record.FileType,
		// 	DashboardDescription: record.DashboardDescription,
		// 	ReportPanels:         rpanels,
		// 	Rconfig:              rconfig,
		// 	EntryId:              record.EntryId,
		// }
		rpc := GetReportPostgresConfigFromReportData(record)
		response = append(response, rpc)
	}
	if len(response) > 0 {
		return response[0]
	}
	return rdata
}

func deleteReportFromPg(id string) error {
	var res []ReportData
	err := x.SQL("DELETE from report_data where id = ?", id).Find(&res)
	if err != nil {
		api.Error(500, "Error in getting config ", err)
		return err
	}
	return nil
}

func (recPg *ReportPostgresConfig) addReportPg(id string) error {
	// rpanelJSON, err := json.Marshal(recPg.ReportPanels)
	// if err != nil {
	// 	fmt.Println("error in marshaling report panels ", err)
	// }

	// reportConfigJSON, err := json.Marshal(recPg.Rconfig)
	// if err != nil {
	// 	fmt.Println("error in marshaling report config ", err)
	// }
	// newData := ReportData{
	// 	ID:                   recPg.ID,
	// 	EmailID:              recPg.EmailID,
	// 	ReportName:           recPg.ReportName,
	// 	DashboardID:          recPg.DashboardID,
	// 	DashboardName:        recPg.DashboardName,
	// 	ReportType:           recPg.ReportType,
	// 	FilterText:           recPg.Filter,
	// 	Resolution:           recPg.Resolution,
	// 	FileType:             recPg.FileType,
	// 	DashboardDescription: recPg.DashboardDescription,
	// 	TableInPdf:           recPg.TableInPdf,
	// 	RPanels:              string(rpanelJSON),
	// 	RConfig:              string(reportConfigJSON),
	// }
	newData := GetReportDataFromReportPostgresConfig(*recPg)
	// _, err = x.Table("report_data").Update(&newData)
	rawSql := `INSERT INTO report_data (id, email_id, report_name, dashboard_id, dashboard_name, report_type, filter_text,render_filter, dashboard_description, resolution, file_type, table_in_pdf, rpanels, rconfig)
			   VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`
	_, err := x.Exec(rawSql, newData.ID, newData.EmailID, newData.ReportName, newData.DashboardID, newData.DashboardName, newData.ReportType, newData.FilterText, newData.RendFilter, newData.DashboardDescription, newData.Resolution, newData.FileType, newData.TableInPdf, newData.RPanels, newData.RConfig)
	if err != nil {
		fmt.Println("Error in adding new report to table report_data", err)
		return err
	}
	return nil
}

func (recPg *ReportPostgresConfig) modifyReportPg(id string) {
	// rpanelJSON, err := json.Marshal(recPg.ReportPanels)
	// if err != nil {
	// 	fmt.Println("error in marshaling report panels ", err)
	// }

	// reportConfigJSON, err := json.Marshal(recPg.Rconfig)
	// if err != nil {
	// 	fmt.Println("error in marshaling report config ", err)
	// }

	// newData := ReportData{
	// 	ID:                   recPg.ID,
	// 	EmailID:              recPg.EmailID,
	// 	ReportName:           recPg.ReportName,
	// 	DashboardID:          recPg.DashboardID,
	// 	DashboardName:        recPg.DashboardName,
	// 	ReportType:           recPg.ReportType,
	// 	FilterText:           recPg.Filter,
	// 	Resolution:           recPg.Resolution,
	// 	FileType:             recPg.FileType,
	// 	DashboardDescription: recPg.DashboardDescription,
	// 	RPanels:              string(rpanelJSON),
	// 	RConfig:              string(reportConfigJSON),
	// }
	// fmt.Println(newData.FilterText, "newData.FilterText")
	recPg.update()
	// _, err = x.Table("report_data").Where("id = ?", id).Update(&newData, "filter_text")
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println(newData.Resolution)
}

func (recPg *ReportPostgresConfig) update() {
	recPg.Rconfig.EntryId = recPg.EntryId
	rpanelJSON, err := json.Marshal(recPg.ReportPanels)
	if err != nil {
		fmt.Println("error in marshaling report panels ", err)
	}

	reportConfigJSON, err := json.Marshal(recPg.Rconfig)
	if err != nil {
		fmt.Println("error in marshaling report config ", err)
	}
	_, err = x.Exec(`UPDATE report_data
                        SET email_id              = ?,
					        report_name           = ?,
					        dashboard_id          = ?,
					        dashboard_name        = ?,
					        report_type           = ?,
					        filter_text           = ?,
							render_filter         = ?,
					        rpanels               = ?,
					        rconfig               = ?,
					        resolution            = ?,
					        dashboard_description = ?,
					        file_type             = ?,
							table_in_pdf          = ?					 
                      WHERE id                    = ?;`,

		recPg.EmailID,
		recPg.ReportName,
		recPg.DashboardID,
		recPg.DashboardName,
		recPg.ReportType,
		recPg.Filter,
		recPg.RendFilter,
		string(rpanelJSON),
		string(reportConfigJSON),
		recPg.Resolution,
		recPg.DashboardDescription,
		recPg.FileType,
		recPg.TableInPdf,
		recPg.ID,
	)
	if err != nil {
		fmt.Println("error", err)
	}
}

func createPostgresTableIfNotExist() {
	// Create the table
	_, err := x.Exec(`CREATE TABLE IF NOT EXISTS report_data (
		id TEXT PRIMARY KEY,
		email_id TEXT,
		report_name TEXT,
		dashboard_id TEXT,
		dashboard_name TEXT,
		report_type TEXT,
		resolution TEXT,         
		file_type TEXT,
		dashboard_description TEXT,
		filter_text TEXT,
		render_filter TEXT,
		table_in_pdf BOOLEAN,
		rpanels TEXT,
		rconfig TEXT,
		entry_id INT
	);`)
	if err != nil {
		fmt.Println("error", err)
	}
	addResolutionIfnotExist()
	addEntryIdIfnotExist()
	addTableInPDFIfnotExist()
	addRenderFilterIfnotExist()

	a, err := x.Exec(`CREATE TABLE IF NOT EXISTS report_keeper 
	(
		file_id       TEXT     PRIMARY KEY,
		report_id     TEXT     NOT NULL ,
		file_name     TEXT     NULL ,
		file_size     TEXT     NULL ,
		file_location TEXT     NULL ,
		status        TEXT     NULL ,
		timestamp     INTEGER  NULL
	);
    `)
	deleteFalseRecordInReportKeeper()
	// addErrorDetailsPg()
	fmt.Println(2, a, err)
}

// func addErrorDetailsPg() {
// 	var columnName []string

// 	err := x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_data' AND column_name='error_details';").Find(&columnName)

// 	if err != nil {
// 		fmt.Println("unable get column name('error_details') from  report_data", "addErrorDetailsPg", err)
// 		// panic(err)
// 	} else {
// 		if columnName == nil {
// 			_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN error_details TEXT;`)
// 			if err != nil {
// 				fmt.Println("unable to alter table report_config to add error_details", "addErrorDetailsPg", err)
// 				return
// 			}
// 		}
// 	}
// }

func addResolutionIfnotExist() {
	var columnName []string
	var err error

	err = x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_data' AND column_name='resolution';").Find(&columnName)

	if err != nil {
		fmt.Println("error", err)
		// log.Error("unable get column name('polling_interval') from  entity_host_config", "addPollingIntervalForHostTable", err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE report_data ADD COLUMN resolution TEXT;
			                  ALTER TABLE report_data ADD COLUMN dashboard_description TEXT;
			                  ALTER TABLE report_data ADD COLUMN file_type TEXT;
			                  ALTER TABLE report_data ADD COLUMN entry_id INT;
							  `)
			if err != nil {
				fmt.Println("error", err)
				// log.Error("unable to alter table entity_host_config to add polling_interval", "addPollingIntervalForHostTable", err)
				return
			}
		}
	}
}

func addEntryIdIfnotExist() {
	var columnName []string
	var err error

	err = x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_data' AND column_name='entry_id';").Find(&columnName)

	if err != nil {
		fmt.Println("error", err)
		// log.Error("unable get column name('polling_interval') from  entity_host_config", "addPollingIntervalForHostTable", err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE report_data ADD COLUMN entry_id INT; `)
			if err != nil {
				fmt.Println("error", err)
				// log.Error("unable to alter table entity_host_config to add polling_interval", "addPollingIntervalForHostTable", err)
				return
			}
		}
	}
}

func deleteFalseRecordInReportKeeper() {
	_, err := x.Exec(`DELETE FROM report_keeper k1
	                        WHERE status = 'Failed' 
	                          AND timestamp 
	                           IN ( SELECT timestamp 
			                          FROM report_keeper k2 
			                         WHERE status       = 'Success' 
			                           AND k1.report_id = k2.report_id
		                          )
		        `)

	if err != nil {
		fmt.Println("error", err)
	}
}

func addTableInPDFIfnotExist() {
	var columnName []string
	err := x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_data' AND column_name='table_in_pdf';").Find(&columnName)
	if err != nil {
		fmt.Println("error", err)
		// log.Error("unable get column name('polling_interval') from  entity_host_config", "addPollingIntervalForHostTable", err)
	}

	if columnName == nil {
		_, err := x.Exec(`ALTER TABLE report_data ADD COLUMN table_in_pdf BOOLEAN;`)
		if err != nil {
			fmt.Println("error", err)
			// log.Error("unable to alter table entity_host_config to add polling_interval", "addPollingIntervalForHostTable", err)
			return
		}
	}
}

func addRenderFilterIfnotExist() {
	var columnName []string
	err := x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_data' AND column_name='render_filter';").Find(&columnName)
	if err != nil {
		fmt.Println("error", err)
		// log.Error("unable get column name('polling_interval') from  entity_host_config", "addPollingIntervalForHostTable", err)
	}

	if columnName == nil {
		_, err := x.Exec(`ALTER TABLE report_data ADD COLUMN render_filter TEXT;`)
		if err != nil {
			fmt.Println("error", err)
			// log.Error("unable to alter table entity_host_config to add polling_interval", "addPollingIntervalForHostTable", err)
			return
		}
	}
}

func updateEntryIdPg(reportId string, entryId int) {
	a, err := x.Exec(`UPDATE report_data
                         SET entry_id     = ?
                       WHERE id           = ?;`,
		entryId,
		reportId,
	)
	if err != nil {
		fmt.Println("updateEntryIdPg(): ", a, err)
	}
}

func getAllEnabledReportsPg() (recrs []models.ReportConfig) {
	allrecrs := []struct {
		Rconfig  string
		Entry_id int
	}{}
	err1 := x.SQL("SELECT rconfig, entry_id FROM report_data WHERE entry_id > 0").Find(&allrecrs)
	if err1 != nil {
		fmt.Println("getAllEnabledReportsPg", err1)
		return
	}
	for i := range allrecrs {
		var rc models.ReportConfig
		err := json.Unmarshal([]byte(allrecrs[i].Rconfig), &rc)
		if err != nil {
			fmt.Println("getAllEnabledReportsPg", err)
			return
		}
		if rc.State {
			rc.EntryId = allrecrs[i].Entry_id
			recrs = append(recrs, rc)
		}
	}
	// fmt.Println("recrs", recrs)
	return
}

func getEntryIdPg(reportId string) int {
	var entryId []int
	err := x.SQL("select entry_id from report_data where id = ?", reportId).Find(&entryId)

	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	if len(entryId) > 0 {
		return entryId[0]
	}
	return 0
}

func (r *Report) getAllFileNamesToRemoveFromDisk() (filenames []string, err error) {
	var repotK []ReportKeeper
	var qstring string
	if setting.DbType == "postgres" {
		qstring = fmt.Sprintf(` SELECT  file_name, 
										file_location
								  FROM  report_keeper 
								 WHERE  TO_TIMESTAMP(timestamp) < CURRENT_DATE - INTERVAL '%d days'`,
			setting.PurgingReportDataInDays)
	} else {
		qstring = fmt.Sprintf(` SELECT  file_name, 
									    file_location
								  FROM  report_keeper 
								 WHERE  datetime(timestamp) < datetime('now', '-%d days');`,
			setting.PurgingReportDataInDays)
	}

	err = x.SQL(qstring).Find(&repotK)
	if err != nil {
		r.log.Error("Reporting: unable to get files from database, getAllFileNamesToRemoveFromDisk()", 1, err.Error())
		return
	}
	for i := range repotK {
		filenames = append(filenames, filepath.Join(repotK[i].FileLocation, repotK[i].FileName))
	}
	return
}

func (r *Report) deleteOldFileData() {
	var qstring string
	if setting.DbType == "postgres" {
		qstring = fmt.Sprintf(`DELETE FROM report_keeper WHERE TO_TIMESTAMP(timestamp) < CURRENT_DATE - INTERVAL '%d days'`, setting.PurgingReportDataInDays)
	} else {
		qstring = fmt.Sprintf(`DELETE FROM report_keeper WHERE datetime(timestamp) < datetime('now', '-%d days');`, setting.PurgingReportDataInDays)
	}
	res, err := x.Exec(qstring)
	if err != nil {
		r.log.Error("Reporting: unable to delete old reporting files from database, deleteOldFileData()", "", err.Error())
		return
	}
	rows, _ := res.RowsAffected()
	r.log.Info("removed old records from report_keeper, RowsAffected:" + fmt.Sprint(rows))
}

func (r *Report) deleteOldAlertEvalHistData() {
	r.log.Info("removing old records from alert_eval_data_history ")
	var qstring string
	if setting.DbType == "postgres" {
		qstring = fmt.Sprintf(`DELETE FROM alert_eval_data_history WHERE alert_new_state_date < CURRENT_DATE - INTERVAL '%d days'`, setting.PurgingAlertEvalDataInDays)
	} else {
		qstring = fmt.Sprintf(`DELETE FROM alert_eval_data_history WHERE alert_new_state_date < datetime('now', '-%d days');`, setting.PurgingAlertEvalDataInDays)
	}
	res, err := x.Exec(qstring)
	if err != nil {
		r.log.Error("Alerting: unable to delete old alert_eval_data_history data from database, deleteOldAlertEvalHistData()", "", err.Error())
		return
	}
	rows, _ := res.RowsAffected()
	r.log.Info("removed old records from alert_eval_data_history, RowsAffected:" + fmt.Sprint(rows))
}
