package reporting

import (
	"fmt"
	"strings"

	"github.com/grafana/grafana/pkg/api"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
)

// type ReportConfig struct {
// 	ReportId       string
// 	EntryId        int
// 	PanelList      []string
// 	TimeZone       string
// 	Schedule       string
// 	Duration       string
// 	Seconds        string
// 	Minute         string
// 	Hour           string
// 	DayMonth       string
// 	Month          string
// 	DayWeek        string
// 	State          bool
// 	Offset         int
// 	StartOffset    int
// 	Range          bool
// 	StartTime      string
// 	EndTime        string
// }

type GmailConfig struct {
	GmailId     string
	Credentials string
	Authcode    string
	Token       string
	Status      bool
}

var postgresFlag bool

func setDatabaseVar() {
	// envValue := os.Getenv("POSTGRES_FLAG")
	// myBool, err := strconv.ParseBool(envValue)
	// if err != nil {
	// 	myBool = false
	// }
	// postgresFlag = myBool
	// if postgresFlag {
	// 	setting.DbName = "postgres"
	// }
	if setting.DbType == "postgres" {
		postgresFlag = true
	}
}

// todo: v_offset and check for more
func createTableIfNotExists() {
	// x = sqlstore.GetEngine()
	var tableName []string
	// var gmailTable []string
	var rkTable []string
	// a, err := x.Exec("DROP TABLE IF EXISTS report_config")
	// fmt.Println(1, a, err)
	// a, err := x.Exec("DROP TABLE IF EXISTS report_keeper")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		// 	err1 = x.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'report_config';").Find(&tableName)
		return
	}
	// } else {
	err1 = x.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'report_config'").Find(&tableName)
	// }
	if err1 != nil {
		panic(err1)
	}

	if tableName == nil {
		// if postgresFlag {
		// 	a, err := x.Exec(`CREATE TABLE IF NOT EXISTS report_config
		// 	(
		// 			report_id      TEXT    PRIMARY KEY NOT NULL ,
		// 			entry_id       INT         NULL ,
		// 			panel_list     TEXT    NOT NULL ,
		// 			time_zone      TEXT    NOT NULL ,
		// 			schedule       TEXT    NOT NULL ,
		// 			duration       TEXT    NOT NULL ,
		// 			seconds        TEXT    NOT NULL ,
		// 			minute         TEXT    NOT NULL ,
		// 			hour           TEXT    NOT NULL ,
		// 			day_month      TEXT    NOT NULL ,
		// 			month          TEXT    NOT NULL ,
		// 			day_week       TEXT    NOT NULL ,
		// 			state          BOOLEAN NOT NULL ,
		// 			v_offset       INT         NULL DEFAULT 5,
		// 			start_offset   INT         NULL DEFAULT 5,
		// 			range          BOOLEAN     NULL ,
		// 			start_time     TEXT        NULL ,
		// 			end_time       TEXT        NULL
		// 	);
		// 			`)
		// 	fmt.Println(2, a, err)
		// } else {
		a, err := x.Exec(`CREATE TABLE report_config 
                (
                    report_id      TEXT    PRIMARY KEY NOT NULL ,
                    entry_id       INT         NULL ,
                    panel_list     TEXT    NOT NULL ,
                    time_zone      TEXT    NOT NULL ,
                    schedule       TEXT    NOT NULL ,
                    duration       TEXT    NOT NULL ,
                    seconds        TEXT    NOT NULL ,
                    minute         TEXT    NOT NULL ,
                    hour           TEXT    NOT NULL ,
                    day_month      TEXT    NOT NULL ,
                    month          TEXT    NOT NULL ,
                    day_week       TEXT    NOT NULL ,
                    state          BOOLEAN NOT NULL ,
					offset         INT         NULL DEFAULT 5,
					start_offset   INT         NULL DEFAULT 5,
					range          BOOLEAN     NULL ,
					start_time     TEXT        NULL ,
					end_time       TEXT        NULL , 
					iteration_status     BOOLEAN  NULL , 
					iterator_variable    TEXT     NULL
					mail_content         BOOLEAN  NULL , 
					mail_content_records INT      NULL
                );
            `)
		fmt.Println(2, a, err)
		// }
	} else {
		addEndTimeOffset()
		addStartTimeOffset()
		addStartEndTime()
		addIteration()
		addMailContent()
	}

	// if postgresFlag {
	// 	err1 = x.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'gmail_config';").Find(&gmailTable)
	// } else {
	// 	err1 = x.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'gmail_config'").Find(&gmailTable)
	// }
	// if err1 != nil {
	// 	panic(err1)
	// }

	// if gmailTable == nil {
	// 	if postgresFlag {
	// 		a, err := x.Exec(`CREATE TABLE IF NOT EXISTS gmail_config
	// 		(
	// 			gmail_id       TEXT    PRIMARY KEY NOT NULL ,
	// 			credentials    TEXT    NOT NULL ,
	// 			authcode       TEXT    NULL ,
	// 			token          TEXT    NULL
	// 			);
	// 			`)
	// 		fmt.Println(2, a, err)
	// 	} else {
	// 		a, err := x.Exec(`CREATE TABLE gmail_config
	// 			(
	// 				gmail_id       TEXT    PRIMARY KEY NOT NULL ,
	// 				credentials    TEXT    NOT NULL ,
	// 				authcode       TEXT    NULL ,
	// 				token          TEXT    NULL
	// 				);
	// 				`)
	// 		fmt.Println(2, a, err)

	// 	}
	// }

	if postgresFlag {
		err1 = x.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'report_keeper';").Find(&rkTable)
	} else {
		err1 = x.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'report_keeper'").Find(&rkTable)
	}
	if err1 != nil {
		panic(err1)
	}

	if rkTable == nil {
		// if postgresFlag {
		// 	a, err := x.Exec(`CREATE TABLE IF NOT EXISTS report_keeper
		// 	(
		// 		file_id       TEXT     PRIMARY KEY NOT NULL ,
		// 		report_id     TEXT     NOT NULL ,
		// 		file_name     TEXT     NULL ,
		// 		file_size     TEXT     NULL ,
		// 		file_location TEXT     NULL ,
		// 		status        TEXT     NULL ,
		// 		timestamp     INTEGER  NULL
		// 		);
		// 		`)
		// 	fmt.Println(2, a, err)
		// } else {
		a, err := x.Exec(`CREATE TABLE report_keeper 
                (
                    file_id       TEXT     PRIMARY KEY NOT NULL ,
                    report_id     TEXT     NOT NULL ,
                    file_name     TEXT     NULL ,
                    file_size     TEXT     NULL ,
                    file_location TEXT     NULL ,
                    status        TEXT     NULL ,
                    timestamp     INTEGER  NULL
                );
            `)
		fmt.Println(2, a, err)
		// }
	} else {
		// addErrorDetails()
	}

}

// func addErrorDetails() {
// 	var columnName []string

// 	err := x.SQL("SELECT name FROM pragma_table_info('report_config') WHERE name='error_details';").Find(&columnName)

// 	if err != nil {
// 		fmt.Println("unable get column name('error_details') from  report_config", "addErrorDetails", err)
// 		// panic(err)
// 	} else {
// 		if columnName == nil {
// 			_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN error_details TEXT NULL;`)
// 			if err != nil {
// 				fmt.Println("unable to alter table report_config to add error_details", "addErrorDetails", err)
// 				return
// 			}
// 		}
// 	}
// }

func addStartTimeOffset() {
	var columnName []string
	var err error
	if postgresFlag {
		err = x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_config' AND column_name = 'start_offset';").Find(&columnName)
	} else {
		err = x.SQL("SELECT name FROM pragma_table_info('report_config') WHERE name='start_offset';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('start_offset') from  report_config", "addStartTimeOffset", err)
		// panic(err)
	} else {
		// fmt.Println("reporting addStartTimeOffset columnName", columnName)
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN start_offset INTEGER NULL DEFAULT 5;`)
			if err != nil {
				fmt.Println("unable to alter table report_config to add start_offset", "addStartTimeOffset", err)
				return
			}
		}
	}
}

func addEndTimeOffset() {
	var columnName []string
	var err error
	if postgresFlag {
		err = x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'report_config' AND column_name = 'v_offset';").Find(&columnName)
	} else {
		err = x.SQL("SELECT name FROM pragma_table_info('report_config') WHERE name='offset';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('v_offset') from  report_config", "addEndTimeOffset", err)
		// panic(err)
	} else {
		if columnName == nil {
			if postgresFlag {
				_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN v_offset INTEGER NULL DEFAULT 5;`)
				if err != nil {
					fmt.Println("unable to alter table report_config to add v_offset", "addEndTimeOffset", err)
					return
				}
			} else {
				_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN offset INTEGER NULL DEFAULT 5;`)
				if err != nil {
					fmt.Println("unable to alter table report_config to add offset", "addEndTimeOffset", err)
					return
				}
			}

		}
	}
}

func addStartEndTime() {
	if postgresFlag {
		return
	}
	var columnName []string
	var err error
	{
		err = x.SQL("SELECT name FROM pragma_table_info('report_config') WHERE name='range';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('range') from  report_config", "addStartEndTime", err)
		// panic(err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN range BOOL NULL;
			                  ALTER TABLE report_config ADD COLUMN start_time TEXT NULL;
			                  ALTER TABLE report_config ADD COLUMN end_time TEXT NULL;
			`)
			if err != nil {
				fmt.Println("unable to alter table report_config to add range", "addStartEndTime", err)
				return
			}
		}
	}
}

func addIteration() {
	if postgresFlag {
		return
	}
	var columnName []string
	var err error
	{
		err = x.SQL("SELECT name FROM pragma_table_info('report_config') WHERE name='iteration_status';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('iteration_status') from  report_config", "addIteration", err)
		// panic(err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN iteration_status  BOOL NULL;
			                  ALTER TABLE report_config ADD COLUMN iterator_variable TEXT NULL;
			`)
			if err != nil {
				fmt.Println("unable to alter table report_config to add iteration_status", "addIteration", err)
				return
			}
		}
	}
}

func addMailContent() {
	if postgresFlag {
		return
	}
	var columnName []string
	var err error
	{
		err = x.SQL("SELECT name FROM pragma_table_info('report_config') WHERE name='mail_content';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('mail_content') from  report_config", "addMailContent", err)
		// panic(err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE report_config ADD COLUMN mail_content         BOOL NULL;
			                  ALTER TABLE report_config ADD COLUMN mail_content_records INT NULL;
			`)
			if err != nil {
				fmt.Println("unable to alter table report_config to add mail_content", "addMailContent", err)
				return
			}
		}
	}
}

func addGmailConfig(emailId string, credentials string) bool {
	gmail_config := GmailConfig{
		GmailId:     emailId,
		Credentials: credentials,
	}
	_, err := x.Insert(gmail_config)
	return err == nil
}

// func getGmailConfig(emailId string) GmailConfig {
// 	var gc []GmailConfig
// 	var gc1 GmailConfig
// 	err := x.SQL("SELECT * FROM gmail_config WHERE gmail_id = ?", emailId).Find(&gc)
// 	if err != nil {
// 		api.Error(500, "Error in getting config ", err)
// 	}
// 	if len(gc) > 0 {
// 		return gc[0]
// 	}
// 	return gc1
// }

// func removeAllGmailConfigs(emailId string) bool {
// 	var gc1 []GmailConfig
// 	err1 := x.SQL("DELETE FROM gmail_config where gmail_id = ?", emailId).Find(&gc1)
// 	return err1 == nil
// }

// func getGmailStatus() (GmailConfig, error) {
// 	var gcSlice []GmailConfig
// 	err := x.SQL("SELECT status, gmail_id FROM gmail_config LIMIT 1;").Find(&gcSlice)
// 	if err != nil {
// 		x.SQL("unable to get gmail_config status from table", "getGmailStatus", err)
// 		return GmailConfig{}, err
// 	}
// 	if len(gcSlice) == 1 {
// 		return gcSlice[0], nil
// 	}
// 	return GmailConfig{}, nil
// }

// func setGmailAuthToken(emailId string, token string, authCode string) bool {
// 	_, err := x.Exec(`UPDATE  gmail_config
//                          SET  authcode     = ? ,
//                               token        = ?
//                        WHERE  gmail_id     = ?`,
// 		authCode,
// 		token,
// 		emailId,
// 	)
// 	return err == nil
// }

func addFileDetailsToKeeper(fileDetails ReportKeeper) (err error) {
	_, err = x.Insert(fileDetails)
	return err
}

func addFileDetailsToKeeperSlice(fileDetails []ReportKeeper) (err error) {
	_, err = x.Insert(fileDetails)
	return
}

func getFileDetails(reportId string) []ReportKeeper {
	var rk []ReportKeeper
	err := x.SQL("SELECT * FROM report_keeper WHERE report_id = ? ORDER BY timestamp DESC", reportId).Find(&rk)
	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	return rk
}

func getFileDetailsFromFileId(fileId string) []ReportKeeper {
	var rk []ReportKeeper
	err := x.SQL("SELECT * FROM report_keeper WHERE file_id = ?", fileId).Find(&rk)
	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	return rk
}

func updateFileDetails(fileSize, status, fileId string, timestamp int64) bool {
	_, err := x.Exec(`UPDATE  report_keeper 
                         SET  file_size  = ? , 
                              status     = ? ,
                              timestamp  = ?
                       WHERE  file_id    = ?`,
		fileSize,
		status,
		timestamp,
		fileId,
	)
	return err == nil
}

func addFileDetailsOnError(fileId, reportId, file_name, status string, timestamp int64) bool {
	_, err := x.Exec(`INSERT INTO  report_keeper(file_id, report_id, file_name, status, timestamp) Values(?,?,?,?,?)`,
		fileId,
		reportId,
		file_name, //"File not found!",
		status,
		timestamp,
	)
	return err == nil
}

func updateFileDetailsOnError(fileSize, status, fileId string, timestamp int64) bool {
	_, err := x.Exec(`UPDATE  report_keeper 
                         SET  file_name  = ? , 
                              status     = ? ,
                              timestamp  = ?
                       WHERE  file_id    = ?`,
		"File not found!",
		status,
		timestamp,
		fileId,
	)
	return err == nil
}

func deleteFileDetails(fileId string) bool {
	var gc1 []GmailConfig
	err1 := x.SQL("DELETE FROM report_keeper WHERE file_id = ?", fileId).Find(&gc1)
	return err1 == nil
}

func addReportToTable(rconfig models.ReportConfig) bool {
	// x = sqlstore.GetEngine()
	_, err := x.Insert(rconfig)
	return err == nil
}

// func tmp_addNewColumn() bool {
//     res, err := x.Exec("ALTER TABLE report_config ADD COLUMN duration text NOT NULL DEFAULT '';")
//     res, err = x.Exec("ALTER TABLE report_config ADD COLUMN schedule text NOT NULL DEFAULT '';")
//     fmt.Println(res, err)
//     return err == nil
// }

func getConfigFromTable(id string) models.ReportConfig {
	var rc []models.ReportConfig
	var rc1 models.ReportConfig
	var err error
	if postgresFlag {
		err = x.SQL("select *, v_offset AS offset from report_config where report_id = ?", id).Find(&rc)
	} else {
		err = x.SQL("select * from report_config where report_id = ?", id).Find(&rc)
	}
	// fmt.Println("getConfigFromTable", id, rc)
	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	if len(rc) > 0 {
		return rc[0]
	}
	return rc1
}

func modifyTableReport(Rconfig models.ReportConfig, id string) {
	// x = sqlstore.GetEngine()
	// if postgresFlag {
	// 	a, err := x.Exec(`UPDATE  report_config
	// 		                 SET  seconds        = ? ,
	// 		                 	  minute         = ? ,
	// 		                 	  hour           = ? ,
	// 		                 	  day_month      = ? ,
	// 		                 	  month          = ? ,
	// 		                 	  day_week       = ? ,
	// 		                 	  state          = ? ,
	// 		                 	  panel_list     = ? ,
	// 		                 	  time_zone      = ? ,
	// 		                 	  schedule       = ? ,
	// 		                 	  duration       = ? ,
	// 							  v_offset       = ? ,
	// 							  start_offset   = ? ,
	// 							  range          = ? ,
	// 							  start_time     = ? ,
	// 							  end_time       = ?
	// 					   WHERE  report_id      = ?`,
	// 		Rconfig.Seconds,
	// 		Rconfig.Minute,
	// 		Rconfig.Hour,
	// 		Rconfig.DayMonth,
	// 		Rconfig.Month,
	// 		Rconfig.DayWeek,
	// 		Rconfig.State,
	// 		"[\""+strings.Join(Rconfig.PanelList, "\",\"")+"\"]",
	// 		Rconfig.TimeZone,
	// 		Rconfig.Schedule,
	// 		Rconfig.Duration,
	// 		Rconfig.Offset,
	// 		Rconfig.StartOffset,
	// 		Rconfig.Range,
	// 		Rconfig.StartTime,
	// 		Rconfig.EndTime,
	// 		Rconfig.ReportId,
	// 	)
	// 	fmt.Println(a, err)
	// } else {
	a, err := x.Exec(`UPDATE report_config
		                 SET seconds        = ? ,
				             minute         = ? ,
                             hour           = ? ,
                             day_month      = ? ,
                             month          = ? ,
                             day_week       = ? ,
                             state          = ? ,
                             panel_list     = ? ,
                             time_zone      = ? ,
                             schedule       = ? ,
                             duration       = ? ,
                             offset         = ? ,
                             start_offset   = ? ,
							 range          = ? ,
							 start_time     = ? ,
							 end_time       = ? , 
							 iteration_status     = ?, 
							 iterator_variable    = ?,
							 mail_content         = ?,
							 mail_content_records = ?
                      WHERE  report_id            = ?`,
		Rconfig.Seconds,
		Rconfig.Minute,
		Rconfig.Hour,
		Rconfig.DayMonth,
		Rconfig.Month,
		Rconfig.DayWeek,
		Rconfig.State,
		"[\""+strings.Join(Rconfig.PanelList, "\",\"")+"\"]",
		Rconfig.TimeZone,
		Rconfig.Schedule,
		Rconfig.Duration,
		Rconfig.Offset,
		Rconfig.StartOffset,
		Rconfig.Range,
		Rconfig.StartTime,
		Rconfig.EndTime,
		Rconfig.IterationStatus,
		Rconfig.IteratorVariable,
		Rconfig.MailContent,
		Rconfig.MailContentRecords,
		Rconfig.ReportId,
	)
	fmt.Println(a, err)
	// }
	// affected, err1 := x.ID(id).AllCols().Update(&Rconfig)

	// if err1 != nil {
	//     panic(err1)
	// }
	// fmt.Println(affected)
}

func updateEntryId(reportId string, entryId int) {
	a, err := x.Exec(`UPDATE report_config 
                         SET entry_id     = ?
                       WHERE report_id    = ?`,
		entryId,
		reportId,
	)
	fmt.Println(a, err)
}

func getAllEnabledReports() (recrs []models.ReportConfig) {
	var err1 error
	if postgresFlag {
		err1 = x.SQL("SELECT * , v_offset AS offset FROM report_config WHERE state = true AND entry_id > 0").Find(&recrs)
	} else {
		err1 = x.SQL("SELECT * FROM report_config WHERE state = true AND entry_id > 0").Find(&recrs)
	}
	fmt.Println(err1)
	return
}

func getEntryId(reportId string) int {
	var entryId []int
	err := x.SQL("select entry_id from report_config where report_id = ?", reportId).Find(&entryId)

	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	if len(entryId) > 0 {
		return entryId[0]
	}
	return 0
}

func deleteFromTable(id string) {
	var rc []models.ReportConfig
	// x = sqlstore.GetEngine()

	err1 := x.SQL("delete from report_config where report_id = ?", id).Find(&rc)
	if err1 != nil {
		panic(err1)
	}
}
