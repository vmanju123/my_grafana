package reporting

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"reflect"

	// "github.com/go-co-op/gocron"

	"github.com/grafana/grafana/pkg/api"
	"github.com/grafana/grafana/pkg/api/routing"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/registry"
	"github.com/grafana/grafana/pkg/services/rendering"
	"github.com/grafana/grafana/pkg/services/sqlstore"
	"github.com/grafana/grafana/pkg/setting"
	elastic "github.com/olivere/elastic/v7"
	cron "github.com/robfig/cron/v3"
	"xorm.io/xorm"
)

var x *xorm.Engine

// todo: bring recPg and rec together
type Report struct {
	RenderService  rendering.Service     `inject:""`
	Cfg            *setting.Cfg          `inject:""`
	RouteRegister  routing.RouteRegister `inject:""`
	log            log.Logger
	cron           *cron.Cron
	rec            ReportElasticConfig
	recPg          ReportPostgresConfig
	rProcessConfig reportProcessConfg
	// mu             sync.Mutex
	// wg             sync.WaitGroup
	// esClient      *elastic.Client
	// SQLStore      *sqlstore.SqlStore `inject:""`
	// x             *xorm.Engine
}

func init() {
	registry.RegisterService(&Report{})
}

func (r *Report) Init() error {
	r.log = log.New("report")
	if r.Cfg.Smtp.Host == "" || r.Cfg.Smtp.FromAddress == "" {
		setting.ReportingService = false
	}
	r.cron = cron.New(cron.WithSeconds())
	// r.esClient = r.getElasticClient()
	x = sqlstore.GetEngine()
	// x = r.sQLStore.getEngine()

	r.registerAPIEndpoints()
	setDatabaseVar()

	if postgresFlag {
		createPostgresTableIfNotExist()
	} else {
		createTableIfNotExists()
	}
	r.PurgeOldReports()
	r.PurgeOldAlertEvalData()
	if setting.ReportingService {
		r.StartJobs()
	}

	NewReportMailer().Start()
	return nil
}

func (r *Report) PurgeOldReports() {
	id, err := r.cron.AddFunc("0 0 1 * * *", func() { go r.purgeReportFilesAndData() })
	if err != nil {
		r.log.Error("unable to add cron", "PurgeOldReports", err.Error())
		return
	}
	// id, err := r.cron.AddFunc("*/10 * * * * *", func() { go r.purgeReportFilesAndData() })
	r.log.Info("created cron to delete old report files and data, PurgingReportDataInDays:"+fmt.Sprint(setting.PurgingReportDataInDays), "PurgeOldReports()", id)
}

func (r *Report) PurgeOldAlertEvalData() {
	id, err := r.cron.AddFunc("0 0 1 * * *", func() { go r.purgeAlertEvalHistData() })
	if err != nil {
		r.log.Error("unable to add cron", "PurgeOldAlertEvalData", err.Error())
		return
	}
	// id, err = r.cron.AddFunc("*/10 * * * * *", func() { go r.purgeAlertEvalHistData() })
	r.log.Info("created cron to delete old alert_eval_data_history records from table, PurgingAlertEvalDataInDays:"+fmt.Sprint(setting.PurgingAlertEvalDataInDays), "PurgeOldAlertEvalData", id)
}

func (r *Report) StartJobs() {
	r.cron.Start()
	defer r.start_report_jobs()
}

func (r *Report) StopJobs() {
	r.cron.Stop()
}

func (r *Report) getElasticClient() *elastic.Client {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	ds := api.GetReportDataSource()
	client, err := elastic.NewClient(elastic.SetURL(ds.Url),
		elastic.SetSniff(false),
		elastic.SetHealthcheck(false),
		elastic.SetBasicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword()))

	if err != nil {
		fmt.Printf("elasticsearch init failed: %v\n", err)
		panic(err)
	}
	return client
}

func replaceConfig(a, b interface{}) error {
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	vb = vb.Elem()

	for i := 0; i < vb.NumField(); i++ {
		field := vb.Field(i)
		if field.CanInterface() && (isZeroOfUnderlyingType(field.Interface(), field, vb.Field(i))) {
			name := vb.Type().Field(i).Name
			// fmt.Println(a)
			fa := va.FieldByName(name)
			if fa.IsValid() {
				if field.CanSet() {
					field.Set(fa)
				}
			}
		}
	}
	return nil
}

func isZeroOfUnderlyingType(x interface{}, field reflect.Value, field2 reflect.Value) bool {
	if fmt.Sprint(reflect.TypeOf(field.Interface())) == "bool" {
		return false
	}
	return reflect.DeepEqual(x, reflect.Zero(reflect.TypeOf(x)).Interface())
}
