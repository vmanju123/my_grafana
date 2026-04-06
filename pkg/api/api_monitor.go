package api

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/grafana/grafana/pkg/setting"
	"github.com/robfig/cron/v3"
	macaron "gopkg.in/macaron.v1"
)

// todo: worker pool
// const numWorkers = 5 // Number of workers in the pool
// var wg sync.WaitGroup
var csvFileName string
var configCsvFileName string

func initiateApiMonitor() {
	csvFileName = setting.DataPath + "/api/" + fmt.Sprintf("api_log_%s.csv", time.Now().Format("2006-01-02"))
	os.MkdirAll(setting.DataPath+"/api", 0777)
	_, err := os.Stat(csvFileName)
	if os.IsNotExist(err) {
		data := []string{"Time", "RemoteAddr", "Method", "Status", "Latency", "RequestHost", "RequestURI", "UserAgent"}
		var dataChan = make(chan []string)
		var done = make(chan int)
		var mu sync.Mutex
		go worker(csvFileName, dataChan, done, &mu)
		dataChan <- data
		_, ok := <-done
		if !ok {
			close(dataChan)
		}
	}
	updatecsvFileName()
}

func updatecsvFileName() {
	c := cron.New()
	c.AddFunc("0 0 * * *", func() {
		csvFileName = setting.DataPath + "/api/" + fmt.Sprintf("api_log_%s.csv", time.Now().Format("2006-01-02"))
	})
	c.Start()
}

func initiateEntityConfigMonitor() {
	configCsvFileName = setting.DataPath + "/api/config/" + fmt.Sprintf("entity_api_log_%s.csv", time.Now().Format("2006-01-02"))
	os.MkdirAll(setting.DataPath+"/api/config/", 0777)
	_, err := os.Stat(configCsvFileName)
	if os.IsNotExist(err) {
		data := []string{"Time", "RemoteAddr", "Method", "Status", "Latency", "RequestHost", "RequestURI", "UserAgent"}
		var dataChan = make(chan []string)
		var done = make(chan int)
		var mu sync.Mutex
		go worker(configCsvFileName, dataChan, done, &mu)
		dataChan <- data
		_, ok := <-done
		if !ok {
			close(dataChan)
		}
	}
	updateConfigCsvFileName()
}

func updateConfigCsvFileName() {
	c := cron.New()
	c.AddFunc("0 0 * * *", func() {
		csvFileName = setting.DataPath + "/api/config/" + fmt.Sprintf("entity_api_log_%s.csv", time.Now().Format("2006-01-02"))
	})
	c.Start()
}

// API Request Activity Monitor
type apiMonitor struct {
	req macaron.Request
	res macaron.ResponseWriter
}

// API Request Activity Monitor Handler
func AMHandler(ctx *macaron.Context) {
	if !setting.ApiLog {
		return
	}
	ctx.Header().Set("X-Content-Type-Options", "nosniff")

	t := time.Now()
	ctx.Next()
	latency := time.Since(t)

	logger := &apiMonitor{ctx.Req, ctx.Resp}
	ctx.Map(logger) // mapped as *apiMonitor

	wrireToCSv(logger, t, latency)
}

func wrireToCSv(clogger *apiMonitor, currentTime time.Time, latency time.Duration) {
	var dataChan = make(chan []string, 1)
	var data = []string{}
	var done = make(chan int)
	var mu sync.Mutex

	data = []string{currentTime.Format("2006-01-02 15:04:05"), clogger.req.RemoteAddr, clogger.req.Method, fmt.Sprint(clogger.res.Status()), latency.String(), clogger.req.Host, clogger.req.RequestURI, clogger.req.UserAgent()}

	go worker(csvFileName, dataChan, done, &mu)
	dataChan <- data

	_, ok := <-done
	if !ok {
		close(dataChan)
	}
}

// func worker(fileName string, dataChan <-chan []string, mu *sync.Mutex, i int) {
func worker(csvFileName string, dataChan <-chan []string, done chan int, mu *sync.Mutex) {
	file, err := os.OpenFile(csvFileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Error opening file: %s", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for data := range dataChan {
		mu.Lock()
		if err := writer.Write(data); err != nil {
			log.Printf("Error writing to CSV: %s", err)
			mu.Unlock()
			return
		}
		mu.Unlock()
		close(done)
	}
}

// API Request Activity Monitor Handler for entityConfigurations
func ConfigLogHandler(ctx *macaron.Context) {
	if !setting.EntityConfigLog {
		return
	}
	ctx.Header().Set("X-Content-Type-Options", "nosniff")

	t := time.Now()
	ctx.Next()
	latency := time.Since(t)

	logger := &apiMonitor{ctx.Req, ctx.Resp}
	ctx.Map(logger) // mapped as *apiMonitor

	wrireToConfigCSv(logger, t, latency)
}

func wrireToConfigCSv(clogger *apiMonitor, currentTime time.Time, latency time.Duration) {
	var dataChan = make(chan []string, 1)
	var data = []string{}
	var done = make(chan int)
	var mu sync.Mutex

	data = []string{currentTime.Format("2006-01-02 15:04:05"), clogger.req.RemoteAddr, clogger.req.Method, fmt.Sprint(clogger.res.Status()), latency.String(), clogger.req.Host, clogger.req.RequestURI, clogger.req.UserAgent()}

	go worker(configCsvFileName, dataChan, done, &mu)
	dataChan <- data

	_, ok := <-done
	if !ok {
		close(dataChan)
	}
}
