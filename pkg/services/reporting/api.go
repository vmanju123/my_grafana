package reporting

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"

	"github.com/go-macaron/binding"
	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/api"
	"github.com/grafana/grafana/pkg/api/routing"
	"github.com/grafana/grafana/pkg/middleware"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/grafana/grafana/pkg/util"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
)

func (r *Report) registerAPIEndpoints() {
	bind := binding.Bind
	// reqSignedIn := middleware.ReqSignedIn

	// r.RouteRegister.Get("/api/report/:id", reqSignedIn, api.Wrap(r.GetReportConfigFromId))
	r.RouteRegister.Get("/api/enable/report", middleware.ReqSignedIn, api.Wrap(r.EnableReportingService))
	r.RouteRegister.Get("/api/disable/report", middleware.ReqSignedIn, api.Wrap(r.DisableReportingService))
	r.RouteRegister.Get("/api/status/report", middleware.ReqSignedIn, api.Wrap(r.GetReportingStatus))
	r.RouteRegister.Get("/api/report/checkconfig", middleware.ReqSignedIn, api.Wrap(r.checkConfigForInitialSetup))

	if setting.ReportingService {
		r.RouteRegister.Group("/api/report", func(schedulerRouter routing.RouteRegister) {
			schedulerRouter.Get("/:id", api.Wrap(r.GetReportConfigFromId))
			schedulerRouter.Post("/new", bind(ReportElasticConfig{}), api.Wrap(r.AddNewReport))
			schedulerRouter.Delete("/:id", api.Wrap(r.DeleteReport))
			schedulerRouter.Put("/:id", bind(ReportElasticConfig{}), api.Wrap(r.ModifyReport))
			schedulerRouter.Get("/enable/:id", api.Wrap(r.EnableReport))
			schedulerRouter.Get("/disable/:id", api.Wrap(r.DisableReport))
			schedulerRouter.Get("/getall", api.Wrap(r.GetAllReports))
			// schedulerRouter.Post("/gauthurl", api.Wrap(r.GetUrlForGmailAuth))
			// schedulerRouter.Post("/setgauthcode", api.Wrap(r.gMailSetupTokenFromAuthCode))
			// schedulerRouter.Delete("/remove/gconfig", api.Wrap(r.purgeAllGconfigs))
			// schedulerRouter.Get("/download/adhoc/:id", api.Wrap(r.downloadAdhocReport))
			// schedulerRouter.Get("/download/adhoc/pdf/:id", api.Wrap(r.downloadAdhocReportPdf))
			schedulerRouter.Get("/getfiles/:id", api.Wrap(r.getAllFiles))
			schedulerRouter.Get("/download/scheduled/:id/:filename", api.Wrap(r.downloadScheduledReport))
			schedulerRouter.Get("/download/scheduled/v2/:id/:fileId", api.Wrap(r.downloadScheduledReportV2))
			schedulerRouter.Put("/savedownload/adhoc/v2/:id", bind(ReportElasticConfig{}), api.Wrap(r.saveDownloadAdhocV2))
			// schedulerRouter.Put("/savedownload/adhoc/pdf/:id/", bind(ReportElasticConfig{}), api.Wrap(r.saveDownloadAdhocPdf))
			// schedulerRouter.Put("/savedownload/adhoc/csv/:id/", bind(ReportElasticConfig{}), api.Wrap(r.saveDownloadAdhocPdf))
		}, middleware.ReqSignedIn)
	}
}

func (r *Report) EnableReportingService(ctx *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	setting.ReportingService = true
	r.StartJobs()
	return api.Respond(200, "Reporting Enabled")
}

func (r *Report) DisableReportingService(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	setting.ReportingService = false
	r.StopJobs()
	return api.Respond(200, "Reporting Disabled")
}

func (r *Report) GetReportingStatus(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	return api.Respond(200, setting.ReportingService)
}

func (r *Report) GetReportConfigFromId(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	if setting.ReportingService {
		id := c.Params(":id")
		if postgresFlag {
			r.recPg = GetEReportConfigFromIdPg(id)
			if r.recPg.Rconfig.ReportId == "" {
				return api.Respond(404, "Report Not Found")
			}
			return api.Respond(200, r.recPg).Header("Content-Type", "application/json")
		} else {
			r.rec.GetEReportConfigFromId(id, r.getElasticClient())
			if r.rec.Rconfig.ReportId == "" {
				return api.Respond(404, "Report Not Found")
			}
			r.rec.Rconfig = getConfigFromTable(r.rec.Rconfig.ReportId)
			return api.Respond(200, r.rec).Header("Content-Type", "application/json")
		}
	}
	return api.Respond(405, "Reporting Disabled")
}

func (r *Report) AddNewReport(c *models.ReqContext, reportEConfig ReportElasticConfig) api.Response {
	if postgresFlag {
		id := uuid.New().String()
		r.recPg = reportEConfig.GetPostgresConfig()
		// r.recPg = ReportPostgresConfig{
		// 	ID:                   id,
		// 	EmailID:              reportEConfig.EmailID,
		// 	ReportName:           reportEConfig.ReportName,
		// 	DashboardID:          reportEConfig.DashboardID,
		// 	DashboardName:        reportEConfig.DashboardName,
		// 	ReportType:           reportEConfig.ReportType,
		// 	Filter:               reportEConfig.Filter,
		// 	DashboardDescription: reportEConfig.DashboardDescription,
		// 	FileType:             reportEConfig.FileType,
		// 	RendFilter:           reportEConfig.RendFilter,
		// 	Resolution:           reportEConfig.Resolution,
		// 	ReportPanels:         reportEConfig.ReportPanels,
		// 	TableInPdf:           reportEConfig.TableInPdf,
		// 	Rconfig:              reportEConfig.Rconfig,
		// }
		r.recPg.Rconfig.ReportId = id
		r.recPg.ID = id
		err := r.recPg.addReportPg(id)
		if err != nil {
			r.log.Error("Unable to add report", err)
		}

		// createTableIfNotExists()
		// addReportToTable(r.recPg.Rconfig)
		if r.recPg.ReportType == "schedule" {
			r.runReportJob(r.recPg.Rconfig)
		} else if r.recPg.ReportType == "ad-hoc" {
			// go r.report_process(r.recPg.Rconfig.ReportId, false)
		}
		return api.JSON(200, util.DynMap{"id": r.recPg.ID})
	} else {

		r.rec = ReportElasticConfig{}
		if setting.ReportingService {
			r.rec = reportEConfig
			r.rec.Rconfig.ReportId = uuid.New().String()
			client := r.getElasticClient()
			createIndexIfnotExists(client)
			// createTableIfNotExists()

			hasadded := addReportToTable(r.rec.Rconfig)
			if !hasadded {
				return api.Respond(409, "Unable to add report")
			}
			r.rec.addReportToIndex(client)
			if r.rec.ReportType == "schedule" {
				r.runReportJob(r.rec.Rconfig)
			} else if r.rec.ReportType == "ad-hoc" {
				// go r.report_process(r.rec.Rconfig.ReportId, false)
			}

			return api.JSON(200, util.DynMap{"id": r.rec.Rconfig.ReportId})
		}
		return api.Respond(405, "Reporting Disabled")
	}
}

func (r *Report) DeleteReport(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	if setting.ReportingService {
		id := c.Params(":id")
		if postgresFlag {
			err := deleteReportFromPg(id)
			if err != nil {
				r.log.Error("Unable to delete postgres Report", err)
				return api.Empty(204)
				// return response.Error(,"Unable to delete Report")
			}
			r.removeReportJob(id)
			return api.Success("Report deleted")
		} else {
			deleteFromTable(id)
			res, err := r.rec.deleteFromElasticDB(id)

			if err != nil {
				r.log.Error("Unable to delete elastic Report", err)
				// return response.Error(,"Unable to delete Report")
			}

			r.removeReportJob(id)

			if res != "" {
				return api.Success(res)
			} else {
				return api.Empty(204)
			}
		}
	}
	return api.Respond(405, "Reporting Disabled")
}

func (r *Report) ModifyReport(c *models.ReqContext, reportEConfig ReportElasticConfig) api.Response {

	if setting.ReportingService {
		r.rec = ReportElasticConfig{}
		r.recPg = ReportPostgresConfig{}
		id := c.Params(":id")
		if reportEConfig.Rconfig.ReportId != "" && id != reportEConfig.Rconfig.ReportId {
			return api.Error(422, "invalid Id", nil)
		}
		if postgresFlag {
			// r.recPg = GetEReportConfigFromIdPg(id)
			// if r.recPg.Rconfig.ReportId == "" {
			// 	return api.Respond(404, "Report Not Found")
			// }

			// err := replaceConfig(r.recPg.Rconfig, &reportEConfig.Rconfig)
			// if err != nil {
			// 	panic(err)
			// }
			// err = replaceConfig(r.recPg, &reportEConfig)
			// if err != nil {
			// 	panic(err)
			// }
			r.rec = reportEConfig
			r.recPg = reportEConfig.GetPostgresConfig()
			// r.recPg = ReportPostgresConfig{
			// 	ID:                   reportEConfig.Rconfig.ReportId,
			// 	EmailID:              reportEConfig.EmailID,
			// 	ReportName:           reportEConfig.ReportName,
			// 	DashboardID:          reportEConfig.DashboardID,
			// 	DashboardName:        reportEConfig.DashboardName,
			// 	ReportType:           reportEConfig.ReportType,
			// 	Filter:               reportEConfig.Filter,
			// 	DashboardDescription: reportEConfig.DashboardDescription,
			// 	FileType:             reportEConfig.FileType,
			// 	RendFilter:           reportEConfig.RendFilter,
			// 	Resolution:           reportEConfig.Resolution,
			// 	TableInPdf:           reportEConfig.TableInPdf,
			// 	ReportPanels:         reportEConfig.ReportPanels,
			// 	Rconfig:              reportEConfig.Rconfig,
			// }
			r.recPg.modifyReportPg(id)
			// modifyTableReport(r.recPg.Rconfig, id)

			if r.recPg.ReportType == "schedule" {
				r.ModifyReportJob(r.recPg.Rconfig)
			}
			// else if r.recPg.ReportType == "ad-hoc" {
			// 	go r.report_process(r.recPg.Rconfig.ReportId, false)
			// 	r.removeReportJob(r.recPg.Rconfig.ReportId)
			// }
			return api.JSON(200, r.recPg)
		} else {

			r.rec.GetEReportConfigFromId(id, r.getElasticClient())
			if r.rec.Rconfig.ReportId == "" {
				return api.Respond(404, "Report Not Found")
			}
			rc := getConfigFromTable(id)
			offset := reportEConfig.Rconfig.Offset
			StartOffset := reportEConfig.Rconfig.StartOffset
			filter := reportEConfig.Filter

			err := replaceConfig(rc, &reportEConfig.Rconfig)
			if err != nil {
				panic(err)
			}

			err = replaceConfig(r.rec, &reportEConfig)
			if err != nil {
				panic(err)
			}
			reportEConfig.Rconfig.Offset = offset
			reportEConfig.Rconfig.StartOffset = StartOffset
			reportEConfig.Filter = filter
			r.rec = reportEConfig

			modifyTableReport(r.rec.Rconfig, id)

			r.rec.ModifyElasticReport(id)

			if r.rec.ReportType == "schedule" {
				r.ModifyReportJob(r.rec.Rconfig)
			}
			//  else if r.rec.ReportType == "ad-hoc" {
			// 	go r.report_process(r.rec.Rconfig.ReportId, false)
			// 	r.removeReportJob(r.rec.Rconfig.ReportId)
			// }

			// r.runReportJob(reportEConfig.Rconfig)

			return api.JSON(200, r.rec)

		}
	}
	return api.Respond(405, "Reporting Disabled")
}

func (r *Report) EnableReport(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	if setting.ReportingService {
		id := c.Params(":id")
		if postgresFlag {
			r.recPg = GetEReportConfigFromIdPg(id)
			r.rec = r.recPg.GetElasticConfig()
			// r.rec = ReportElasticConfig{
			// 	EmailID:              r.recPg.EmailID,
			// 	ReportName:           r.recPg.ReportName,
			// 	DashboardID:          r.recPg.DashboardID,
			// 	DashboardName:        r.recPg.DashboardName,
			// 	ReportType:           r.recPg.ReportType,
			// 	Filter:               r.recPg.Filter,
			// 	DashboardDescription: r.recPg.DashboardDescription,
			// 	FileType:             r.recPg.FileType,
			// 	RendFilter:           r.recPg.RendFilter,
			// 	Resolution:           r.recPg.Resolution,
			// 	TableInPdf:           r.recPg.TableInPdf,
			// 	ReportPanels:         r.recPg.ReportPanels,
			// 	Rconfig:              r.recPg.Rconfig,
			// }
		} else {
			r.rec.GetEReportConfigFromId(id, r.getElasticClient())
		}

		// r.rec.GetEReportConfigFromId(id, r.getElasticClient())
		if r.rec.Rconfig.ReportId == "" {
			return api.Respond(404, "Report Not Found")
		}
		r.rec.Rconfig.State = true
		r.recPg.Rconfig.State = true

		if !postgresFlag {
			modifyTableReport(r.rec.Rconfig, id)
			r.rec.ModifyElasticReport(id)
		} else {
			r.recPg.modifyReportPg(id)
		}

		r.runReportJob(r.rec.Rconfig)

		return api.JSON(200, r.rec)
	}
	return api.Respond(405, "Reporting Disabled")
}

func (r *Report) DisableReport(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	if setting.ReportingService {
		id := c.Params(":id")
		if postgresFlag {
			r.recPg = GetEReportConfigFromIdPg(id)
			r.rec = r.recPg.GetElasticConfig()
			// r.rec = ReportElasticConfig{
			// 	EmailID:              r.recPg.EmailID,
			// 	ReportName:           r.recPg.ReportName,
			// 	DashboardID:          r.recPg.DashboardID,
			// 	DashboardName:        r.recPg.DashboardName,
			// 	ReportType:           r.recPg.ReportType,
			// 	DashboardDescription: r.recPg.DashboardDescription,
			// 	FileType:             r.recPg.FileType,
			// 	RendFilter:           r.recPg.RendFilter,
			// 	Resolution:           r.recPg.Resolution,
			// 	Filter:               r.recPg.Filter,
			// 	ReportPanels:         r.recPg.ReportPanels,
			// 	TableInPdf:           r.recPg.TableInPdf,
			// 	Rconfig:              r.recPg.Rconfig,
			// }
		} else {
			r.rec.GetEReportConfigFromId(id, r.getElasticClient())
		}

		// r.rec.GetEReportConfigFromId(id, r.getElasticClient())
		if r.rec.Rconfig.ReportId == "" {
			return api.Respond(404, "Report Not Found")
		}
		r.rec.Rconfig.State = false
		r.recPg.Rconfig.State = false

		if !postgresFlag {
			modifyTableReport(r.rec.Rconfig, id)
			r.rec.ModifyElasticReport(id)
		} else {
			r.recPg.modifyReportPg(id)
		}
		r.removeReportJob(id)
		// fmt.Println(reflect.ValueOf(r.schedule.Jobs()[0]))
		return api.JSON(200, r.rec)
	}
	return api.Respond(405, "Reporting Disabled")
}

func (r *Report) GetAllReports(c *models.ReqContext) api.Response {
	if setting.ReportingService {
		if postgresFlag {
			r.recPg = ReportPostgresConfig{}
			reports, err := r.recPg.getAllReportsPg()
			if err != nil {
				fmt.Println(err)
			}
			sort.Slice(reports[:], func(i, j int) bool {
				return reports[i].ReportName < reports[j].ReportName
			})
			return api.Respond(200, reports).Header("Content-Type", "application/json")
		} else {
			r.rec = ReportElasticConfig{}
			reports, err := r.rec.getAllEReports()

			if err != nil {
				fmt.Println(err)
			}
			sort.Slice(reports[:], func(i, j int) bool {
				return reports[i].ReportName < reports[j].ReportName
			})
			return api.Respond(200, reports).Header("Content-Type", "application/json")
		}
	}
	return api.Respond(405, "Reporting Disabled")
}

func (r *Report) GetUrlForGmailAuth(ctx *models.ReqContext) api.Response {
	credentials, err := ctx.Req.Body().String()
	if err != nil {
		return api.Error(500, "Unable to parse json", err)
	}

	config, err := google.ConfigFromJSON([]byte(credentials), gmail.GmailSendScope)
	if err != nil {
		return api.Error(500, "Unable to parse client secret file config", err)
	}
	// addGmailConfig(r.Cfg.Smtp.FromAddress, credentials)

	authUrl := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	return api.Respond(200, authUrl)
}

// func (r *Report) gMailSetupTokenFromAuthCode(ctx *models.ReqContext) api.Response {
// 	// authcode vaild only once and expires in one hour. refresh to get new token from existing token

// 	authCode, err := ctx.Req.Body().String()
// 	if err != nil {
// 		return api.Error(500, "Unable to get authCode", err)
// 	}

// 	gc := getGmailConfig(r.Cfg.Smtp.FromAddress)

// 	config, err := google.ConfigFromJSON([]byte(gc.Credentials), gmail.GmailSendScope)
// 	if err != nil {
// 		return api.Error(500, "Unable to parse client secret config", err)
// 	}

// 	tok, err := config.Exchange(context.TODO(), authCode)
// 	if err != nil {
// 		return api.Error(500, "Unable to retrieve token", err)
// 	}

// 	b, _ := json.Marshal(tok)
// 	if tok != nil {
// 		setGmailAuthToken(r.Cfg.Smtp.FromAddress, string(b), authCode)
// 	}

// 	return api.Respond(200, true)
// }

func (r *Report) checkConfigForInitialSetup(ctx *models.ReqContext) api.Response {
	// if setting.GmailAPI {
	// 	if r.Cfg.Smtp.Host == "smtp.gmail.com:587" {
	// 		gc := getGmailConfig(r.Cfg.Smtp.FromAddress)
	// 		if gc.Token == "" {
	// 			return api.Respond(200, true)
	// 		}
	// 	}
	// }
	return api.Respond(200, false)
}

// func (r *Report) purgeAllGconfigs(ctx *models.ReqContext) api.Response {
// 	gmailJson, err := ctx.Req.Body().String()
// 	if err != nil {
// 		return api.Error(500, "Unable to retrieve gmail id", err)
// 	}
// 	var jsonMap map[string]string
// 	json.Unmarshal([]byte(gmailJson), &jsonMap)

// 	if removeAllGmailConfigs(jsonMap["gmail"]) {
// 		return api.Respond(200, true)
// 	}
// 	return api.Respond(500, "Unable remove config")
// }

// func (re *Report) downloadAdhocReport(c *models.ReqContext, w http.ResponseWriter, r *http.Request) api.Response {
// 	re.rec = ReportElasticConfig{}
// 	id := c.Params(":id")
// 	if postgresFlag {
// 		re.recPg = GetEReportConfigFromIdPg(id)
// 		re.rec = re.recPg.GetElasticConfig()
// 		// re.rec = ReportElasticConfig{
// 		// 	EmailID:              re.recPg.EmailID,
// 		// 	ReportName:           re.recPg.ReportName,
// 		// 	DashboardID:          re.recPg.DashboardID,
// 		// 	DashboardName:        re.recPg.DashboardName,
// 		// 	ReportType:           re.recPg.ReportType,
// 		// 	Filter:               re.recPg.Filter,
// 		// 	DashboardDescription: re.recPg.DashboardDescription,
// 		// 	FileType:             re.recPg.FileType,
// 		// 	RendFilter:           re.recPg.RendFilter,
// 		// 	Resolution:           re.recPg.Resolution,
// 		// 	ReportPanels:         re.recPg.ReportPanels,
// 		// 	Rconfig:              re.recPg.Rconfig,
// 		// 	TableInPdf:           re.recPg.TableInPdf,
// 		// }
// 	} else {
// 		re.rec.GetEReportConfigFromId(id, re.getElasticClient())
// 	}

// 	// re.rec.GetEReportConfigFromId(id, re.getElasticClient())
// 	if re.rec.Rconfig.ReportId == "" {
// 		return api.Respond(404, "Report Not Found")
// 	}
// 	_, loc, _, _ := re.report_process(re.rec.Rconfig.ReportId, true)
// 	f, err := os.Open(loc)
// 	if err != nil {
// 		re.log.Error("Error: reportId=", id, err)
// 		return api.Respond(500, "unable to process")
// 	}
// 	defer f.Close()

// 	fileInfo, err := f.Stat()
// 	if err != nil {
// 		re.log.Error("Error: reportId=", id, err)
// 		return api.Respond(500, "unable to process")
// 	}

// 	http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), f)
// 	return api.Respond(200, "")

// 	// w.Header().Add("Content-Description", "File Transfer")
// 	// w.Header().Add("Content-Disposition", "attachment; filename="+fileInfo.Name())
// 	// // w.Header().Del("Content-Type")
// 	// w.Header().Add("Content-Type", "application/octet-stream")
// 	// b, err := ioutil.ReadFile(loc)
// 	// if err != nil {
// 	// 	fmt.Println(err)
// 	// }
// 	// return api.Respond(200, b)
// }

// func (re *Report) downloadAdhocReportPdf(c *models.ReqContext, w http.ResponseWriter, r *http.Request) api.Response {
// 	re.rec = ReportElasticConfig{}
// 	id := c.Params(":id")
// 	if postgresFlag {
// 		re.recPg = GetEReportConfigFromIdPg(id)
// 		re.rec = re.recPg.GetElasticConfig()
// 		// re.rec = ReportElasticConfig{
// 		// 	EmailID:              re.recPg.EmailID,
// 		// 	ReportName:           re.recPg.ReportName,
// 		// 	DashboardID:          re.recPg.DashboardID,
// 		// 	DashboardName:        re.recPg.DashboardName,
// 		// 	ReportType:           re.recPg.ReportType,
// 		// 	DashboardDescription: re.recPg.DashboardDescription,
// 		// 	FileType:             re.recPg.FileType,
// 		// 	RendFilter:           re.recPg.RendFilter,
// 		// 	Resolution:           re.recPg.Resolution,
// 		// 	Filter:               re.recPg.Filter,
// 		// 	ReportPanels:         re.recPg.ReportPanels,
// 		// 	Rconfig:              re.recPg.Rconfig,
// 		// 	TableInPdf:           re.recPg.TableInPdf,
// 		// }
// 	} else {
// 		re.rec.GetEReportConfigFromId(id, re.getElasticClient())
// 	}

// 	// re.rec.GetEReportConfigFromId(id, re.getElasticClient())
// 	if re.rec.Rconfig.ReportId == "" {
// 		return api.Respond(404, "Report Not Found")
// 	}
// 	pdf, _, _, _ := re.report_process(re.rec.Rconfig.ReportId, true)
// 	f, err := os.Open(pdf)
// 	if err != nil {
// 		re.log.Error("Error: reportId=", id, err)
// 		return api.Respond(500, "unable to process")
// 	}
// 	defer f.Close()

// 	fileInfo, err := f.Stat()
// 	if err != nil {
// 		re.log.Error("Error: reportId=", id, err)
// 		return api.Respond(500, "unable to process")
// 	}

// 	http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), f)
// 	return api.Respond(200, "")

// }

// func (re *Report) saveDownloadAdhoc(c *models.ReqContext, reportEConfig ReportElasticConfig, w http.ResponseWriter, r *http.Request) api.Response {
// 	if setting.ReportingService {
// 		re.rec = ReportElasticConfig{}
// 		id := c.Params(":id")
// 		// if id == "new" {
// 		// 	fmt.Println(1, reportEConfig)
// 		// 	id = uuid.New().String()
// 		// 	reportEConfig.Rconfig.ReportId = id
// 		// 	client := re.getElasticClient()
// 		// 	createIndexIfnotExists(client)
// 		// 	createTableIfNotExists()
// 		// 	addReportToTable(reportEConfig.Rconfig)
// 		// 	reportEConfig.addReportToIndex(client)
// 		// 	fmt.Println(2, reportEConfig)
// 		// 	re.rec = reportEConfig
// 		// } else {
// 		if reportEConfig.Rconfig.ReportId != "" && id != reportEConfig.Rconfig.ReportId {
// 			return api.Error(422, "invalid Id", nil)
// 		}

// 		// if postgresFlag {
// 		// 	// re.recPg = GetEReportConfigFromIdPg(id)
// 		// 	// re.rec = ReportElasticConfig{
// 		// 	// 	EmailID:              reportEConfig.EmailID,
// 		// 	// 	ReportName:           reportEConfig.ReportName,
// 		// 	// 	DashboardID:          reportEConfig.DashboardID,
// 		// 	// 	DashboardName:        reportEConfig.DashboardName,
// 		// 	// 	ReportType:           reportEConfig.ReportType,
// 		// 	// 	Filter:               reportEConfig.Filter,
// 		// 	// 	DashboardDescription: reportEConfig.DashboardDescription,
// 		// 	// 	FileType:             reportEConfig.FileType,
// 		// 	// 	Resolution:           reportEConfig.Resolution,
// 		// 	// 	ReportPanels:         reportEConfig.ReportPanels,
// 		// 	// 	Rconfig:              reportEConfig.Rconfig,
// 		// 	// }
// 		// } else {
// 		// 	re.rec.GetEReportConfigFromId(id, re.getElasticClient())
// 		// 	if re.rec.Rconfig.ReportId == "" {
// 		// 		return api.Respond(404, "Report Not Found")
// 		// 	}
// 		// 	offset := reportEConfig.Rconfig.Offset
// 		// 	StartOffset := reportEConfig.Rconfig.StartOffset
// 		// 	filter := reportEConfig.Filter
// 		// 	rc := getConfigFromTable(id)

// 		// 	err := replaceConfig(rc, &reportEConfig.Rconfig)
// 		// 	if err != nil {
// 		// 		panic(err)
// 		// 	}

// 		// 	err = replaceConfig(re.rec, &reportEConfig)
// 		// 	if err != nil {
// 		// 		panic(err)
// 		// 	}
// 		// 	reportEConfig.Rconfig.Offset = offset
// 		// 	reportEConfig.Rconfig.StartOffset = StartOffset
// 		// 	reportEConfig.Filter = filter
// 		// }

// 		re.rec = reportEConfig
// 		re.recPg = reportEConfig.GetPostgresConfig()
// 		// re.recPg = ReportPostgresConfig{
// 		// 	ID:                   reportEConfig.Rconfig.ReportId,
// 		// 	EmailID:              reportEConfig.EmailID,
// 		// 	ReportName:           reportEConfig.ReportName,
// 		// 	DashboardID:          reportEConfig.DashboardID,
// 		// 	DashboardName:        reportEConfig.DashboardName,
// 		// 	ReportType:           reportEConfig.ReportType,
// 		// 	Filter:               reportEConfig.Filter,
// 		// 	DashboardDescription: reportEConfig.DashboardDescription,
// 		// 	FileType:             reportEConfig.FileType,
// 		// 	RendFilter:           reportEConfig.RendFilter,
// 		// 	Resolution:           reportEConfig.Resolution,
// 		// 	ReportPanels:         reportEConfig.ReportPanels,
// 		// 	Rconfig:              reportEConfig.Rconfig,
// 		// 	TableInPdf:           reportEConfig.TableInPdf,
// 		// }

// 		if !postgresFlag {
// 			re.rec.ModifyElasticReport(id)
// 			modifyTableReport(re.rec.Rconfig, id)
// 		} else {
// 			re.recPg.modifyReportPg(id)
// 		}

// 		if re.rec.ReportType == "ad-hoc" {
// 			re.removeReportJob(re.rec.Rconfig.ReportId)
// 		}

// 		_, loc, _, hasData := re.report_process(re.rec.Rconfig.ReportId, true)
// 		if !hasData {
// 			return api.Respond(503, "no data")
// 		}
// 		if loc == "" {
// 			return api.JSON(503, nil)
// 		}
// 		f, err := os.Open(loc)
// 		if err != nil {
// 			re.log.Error("Error: reportId=", id, err)
// 			return api.Respond(500, "unable to process")
// 		}
// 		defer f.Close()

// 		fileInfo, err := f.Stat()
// 		if err != nil {
// 			re.log.Error("Error: reportId=", id, err)
// 			return api.Respond(500, "unable to process")
// 		}

// 		http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), f)
// 		return api.JSON(200, nil)
// 	}
// 	return api.Respond(200, "")
// }

func (re *Report) saveDownloadAdhocV2(c *models.ReqContext, reportEConfig ReportElasticConfig, w http.ResponseWriter, r *http.Request) api.Response {
	if setting.ReportingService {
		re.rec = ReportElasticConfig{}
		id := c.Params(":id")
		// fmt.Println("api id", id, reportEConfig.Rconfig.ReportId)
		reportEConfig.Rconfig.ReportId = id
		// if reportEConfig.Rconfig.ReportId != "" && id != reportEConfig.Rconfig.ReportId {
		// 	return api.Error(422, "invalid Id", nil)
		// }
		re.rec = reportEConfig
		re.recPg = reportEConfig.GetPostgresConfig()

		if !postgresFlag {
			re.rec.ModifyElasticReport(id)
			modifyTableReport(re.rec.Rconfig, id)
		} else {
			re.recPg.modifyReportPg(id)
		}

		if re.rec.ReportType == "ad-hoc" {
			re.removeReportJob(re.rec.Rconfig.ReportId)
		}

		zipFile, hasData := re.report_process(re.rec.Rconfig.ReportId, true)
		if !hasData {
			return api.Respond(503, "no data")
		}

		f, err := os.Open(zipFile)
		if err != nil {
			re.log.Error("Error: reportId=", id, err)
			return api.Respond(500, "unable to process")
		}
		defer f.Close()

		fileInfo, err := f.Stat()
		if err != nil {
			re.log.Error("Error: reportId=", id, err)
			return api.Respond(500, "unable to process")
		}

		http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), f)

		// // fmt.Println(pdf)
		// // fmt.Println(excel)
		// // fmt.Println(csvFiles, len(csvFiles))

		// w.Header().Set("Content-Type", "application/zip")
		// w.Header().Set("Content-Disposition", "attachment; filename="+reportEConfig.ReportName+".zip")

		// // zipWriter := zip.NewWriter(w)
		// // defer zipWriter.Close()

		// // size := 0
		// // for _, filePath := range files {
		// // if zippedFile == "" {
		// // 	continue
		// // }
		// file, err := os.Open(zipFile)
		// if err != nil {
		// 	// http.Error(w, "Failed to open file: "+filePath, http.StatusInternalServerError)
		// 	// return api.JSON(503, nil)
		// 	re.log.Error("saveDownloadAdhocV2", "Failed to open file: "+zipFile, err.Error())
		// 	// continue
		// 	return api.Respond(503, "no data")
		// }
		// defer file.Close()

		// info, _ := file.Stat()
		// header, _ := zip.FileInfoHeader(info)
		// header.Name = filepath.Base(zipFile)
		// // size += int(info.Size())
		// // writer, _ := zipWriter.CreateHeader(header)
		// io.Copy(writer, file)
		// // }
		// // fmt.Println(size/1024, "KB")
		// // fmt.Println(len(files), "count")
		// if excel != "" {
		// 	// fmt.Println("excel")
		// 	file, err := os.Open(excel)
		// 	if err != nil {
		// 		http.Error(w, "Failed to open file: "+excel, http.StatusInternalServerError)
		// 		return api.JSON(503, nil)
		// 	}
		// 	defer file.Close()

		// 	info, err := file.Stat()
		// 	if err != nil {
		// 		fmt.Println(err)
		// 	}
		// 	header, err := zip.FileInfoHeader(info)
		// 	if err != nil {
		// 		fmt.Println(err)
		// 	}
		// 	header.Name = filepath.Base(excel)

		// 	writer, err := zipWriter.CreateHeader(header)
		// 	if err != nil {
		// 		fmt.Println(err)
		// 	}
		// 	io.Copy(writer, file)
		// }
		// if pdf != "" {
		// 	// fmt.Println("pdf")

		// 	file, err := os.Open(pdf)
		// 	if err != nil {
		// 		http.Error(w, "Failed to open file: "+pdf, http.StatusInternalServerError)
		// 		return api.JSON(503, nil)
		// 	}
		// 	defer file.Close()

		// 	info, _ := file.Stat()
		// 	header, _ := zip.FileInfoHeader(info)
		// 	header.Name = filepath.Base(pdf)

		// 	writer, _ := zipWriter.CreateHeader(header)
		// 	io.Copy(writer, file)
		// }

		// if len(csvFiles) > 0 {
		// 	// fmt.Println("csv")

		// 	for _, filePath := range csvFiles {
		// 		if filePath == "" {
		// 			continue
		// 		}
		// 		file, err := os.Open(filePath)
		// 		if err != nil {
		// 			http.Error(w, "Failed to open file: "+filePath, http.StatusInternalServerError)
		// 			return api.JSON(503, nil)
		// 		}
		// 		defer file.Close()

		// 		info, _ := file.Stat()
		// 		header, _ := zip.FileInfoHeader(info)
		// 		header.Name = filepath.Base(filePath)

		// 		writer, _ := zipWriter.CreateHeader(header)
		// 		io.Copy(writer, file)
		// 	}
		// }

		return api.JSON(200, nil)
	}
	return api.Respond(200, nil)
}

// func (re *Report) saveDownloadAdhocPdf(c *models.ReqContext, reportEConfig ReportElasticConfig, w http.ResponseWriter, r *http.Request) api.Response {
// 	// time.Sleep(10 * time.Second)
// 	// fmt.Println(1, reportEConfig.Filter)
// 	re.rec = ReportElasticConfig{}
// 	if setting.ReportingService {
// 		id := c.Params(":id")

// 		if reportEConfig.Rconfig.ReportId != "" && id != reportEConfig.Rconfig.ReportId {
// 			return api.Error(422, "invalid Id", nil)
// 		}

// 		// if postgresFlag {
// 		// 	// re.recPg = GetEReportConfigFromIdPg(id)
// 		// 	// re.rec = ReportElasticConfig{
// 		// 	// 	EmailID:              re.recPg.EmailID,
// 		// 	// 	ReportName:           re.recPg.ReportName,
// 		// 	// 	DashboardID:          re.recPg.DashboardID,
// 		// 	// 	DashboardName:        re.recPg.DashboardName,
// 		// 	// 	ReportType:           re.recPg.ReportType,
// 		// 	// 	Filter:               re.recPg.Filter,
// 		// 	// 	DashboardDescription: re.recPg.DashboardDescription,
// 		// 	// 	FileType:             re.recPg.FileType,
// 		// 	// 	Resolution:           re.recPg.Resolution,
// 		// 	// 	ReportPanels:         re.recPg.ReportPanels,
// 		// 	// 	Rconfig:              re.recPg.Rconfig,
// 		// 	// }
// 		// 	re.rec = reportEConfig
// 		// } else {
// 		// 	re.rec.GetEReportConfigFromId(id, re.getElasticClient())
// 		// 	if re.rec.Rconfig.ReportId == "" {
// 		// 		return api.Respond(404, "Report Not Found")
// 		// 	}
// 		// 	offset := reportEConfig.Rconfig.Offset
// 		// 	StartOffset := reportEConfig.Rconfig.StartOffset

// 		// 	rc := getConfigFromTable(id)

// 		// 	err := replaceConfig(rc, &reportEConfig.Rconfig)
// 		// 	if err != nil {
// 		// 		panic(err)
// 		// 	}

// 		// 	err = replaceConfig(re.rec, &reportEConfig)
// 		// 	if err != nil {
// 		// 		panic(err)
// 		// 	}
// 		// 	err = replaceConfig(re.recPg, &reportEConfig)
// 		// 	if err != nil {
// 		// 		panic(err)
// 		// 	}
// 		// 	reportEConfig.Rconfig.Offset = offset
// 		// 	reportEConfig.Rconfig.StartOffset = StartOffset
// 		// 	re.rec = reportEConfig
// 		// }

// 		re.rec = reportEConfig
// 		re.recPg = reportEConfig.GetPostgresConfig()
// 		// re.recPg = ReportPostgresConfig{
// 		// 	ID:                   reportEConfig.Rconfig.ReportId,
// 		// 	EmailID:              reportEConfig.EmailID,
// 		// 	ReportName:           reportEConfig.ReportName,
// 		// 	DashboardID:          reportEConfig.DashboardID,
// 		// 	DashboardName:        reportEConfig.DashboardName,
// 		// 	ReportType:           reportEConfig.ReportType,
// 		// 	Filter:               reportEConfig.Filter,
// 		// 	DashboardDescription: reportEConfig.DashboardDescription,
// 		// 	FileType:             reportEConfig.FileType,
// 		// 	Resolution:           reportEConfig.Resolution,
// 		// 	RendFilter:           reportEConfig.RendFilter,
// 		// 	ReportPanels:         reportEConfig.ReportPanels,
// 		// 	Rconfig:              reportEConfig.Rconfig,
// 		// 	TableInPdf:           reportEConfig.TableInPdf,
// 		// }

// 		if !postgresFlag {
// 			re.rec.ModifyElasticReport(id)
// 			modifyTableReport(re.rec.Rconfig, id)
// 		} else {
// 			// fmt.Println(2, reportEConfig.Filter)
// 			re.recPg.modifyReportPg(id)
// 		}

// 		if re.rec.ReportType == "ad-hoc" {
// 			re.removeReportJob(re.rec.Rconfig.ReportId)
// 		}

// 		// re.rec.ModifyElasticReport(id)
// 		re.recPg.FileType = "pdf"
// 		re.rec.FileType = "pdf"
// 		pdf, _, _, hasData := re.report_process(re.rec.Rconfig.ReportId, true)
// 		if !hasData {
// 			return api.Respond(503, "no data")
// 		}
// 		// fmt.Println("pdf", pdf)
// 		if pdf == "" {
// 			return api.JSON(503, nil)
// 		}
// 		f, err := os.Open(pdf)
// 		if err != nil {
// 			re.log.Error("Error: reportId=", id, err)
// 			return api.Respond(500, "unable to process")
// 		}
// 		defer f.Close()

// 		fileInfo, err := f.Stat()
// 		if err != nil {
// 			re.log.Error("Error: reportId=", id, err)
// 			return api.Respond(500, "unable to process")
// 		}

// 		http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), f)
// 		return api.JSON(200, nil)
// 	}
// 	return api.Respond(200, "")
// }

func (r Report) getAllFiles(c *models.ReqContext) api.Response {
	r.rec = ReportElasticConfig{}
	id := c.Params(":id")
	list := r.getReportList(id)
	if len(list) == 0 {
		return api.Respond(200, []ReportKeeper{}).Header("Content-Type", "application/json")
	}
	return api.Respond(200, list).Header("Content-Type", "application/json")
}

// deprecated
func (r Report) downloadScheduledReport(c *models.ReqContext, w http.ResponseWriter, req *http.Request) api.Response {
	r.rec = ReportElasticConfig{}
	id := c.Params(":id")
	filename := c.Params(":filename")

	filepath := r.getScheduledReportPath(id, filename)

	f, err := os.Open(filepath)
	if err != nil {
		r.log.Error("Error: reportId=", id, err)
		return api.Respond(500, "unable to process")
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		r.log.Error("Error: reportId=", id, err)
		return api.Respond(500, "unable to process")
	}

	http.ServeContent(w, req, fileInfo.Name(), fileInfo.ModTime(), f)
	return api.Respond(200, "")
}

func (r Report) downloadScheduledReportV2(c *models.ReqContext, w http.ResponseWriter, req *http.Request) api.Response {
	id := c.Params(":id")
	fileId := c.Params(":fileId")
	var rkeeper ReportKeeper

	rkeeperArr := getFileDetailsFromFileId(fileId)
	if len(rkeeperArr) > 0 {
		rkeeper = rkeeperArr[0]
	} else {
		return api.Respond(204, "")
	}
	filepathloc := filepath.Join(rkeeper.FileLocation, rkeeper.FileName)

	f, err := os.Open(filepathloc)
	if err != nil {
		r.log.Error("Error: reportId=", id, err)
		return api.Respond(500, "unable to process")
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		r.log.Error("Error: reportId=", id, err)
		return api.Respond(500, "unable to process")
	}

	http.ServeContent(w, req, fileInfo.Name(), fileInfo.ModTime(), f)
	return api.Respond(200, "")
}
