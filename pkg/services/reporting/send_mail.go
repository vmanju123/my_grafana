package reporting

import (
	"crypto/tls"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
	gomail "gopkg.in/mail.v2"
)

type mailConfig struct {
	userMailId        string
	ReportName        string
	report            *Report
	resp              chan bool
	files             []string
	zipfile           string
	mailbody          mailBody
	enableMailContent bool
	useCompression    bool
	fieldConfigs      map[string][]*models.FieldConfig
}

type reportMailer struct {
	queue   chan mailConfig
	workers int
}

var repMailer = &reportMailer{
	queue:   make(chan mailConfig, 100), // buffer size for report mailer
	workers: 1,                          // active goroutines processing emails
}

func NewReportMailer() *reportMailer {
	return repMailer
}

func (tq *reportMailer) Start() {
	for i := 0; i < tq.workers; i++ {
		go tq.worker(i)
	}
}

func (tq *reportMailer) AddTask(mc mailConfig) {
	// fmt.Println("add task", len(tq.queue))
	tq.queue <- mc
}

func (tq *reportMailer) worker(workerID int) {
	// fmt.Println("worker ", workerID)
	for task := range tq.queue {
		// fmt.Printf("Worker %d processing task ID: %d with message: %s\n", workerID, task.userMailId, task.ReportName)
		task.report.log.Info("Reporting: starting email worker...", "", workerID)
		task.sendEmail()
		// time.Sleep(1 * time.Second)
	}
}

func (tq *reportMailer) Stop() {
	close(tq.queue)
}

func (rm *mailConfig) sendEmail() (status bool) {
	start := time.Now()
	defer func() {
		if rec := recover(); rec != nil {
			rm.report.log.Error("Reporting: Unable to process_reporting", "recover()", rec)
			rm.report.log.Error("Reporting: Backtrace", "recover()", string(debug.Stack()))
			// res = false
			rm.resp <- false
			return
		}
		fmt.Println(time.Since(start))
	}()
	// fmt.Println("MailCSVFile", rm.ReportName)
	// rm.mu.Lock()
	// defer rm.mu.Unlock()

	if !rm.report.Cfg.Smtp.Enabled {
		rm.report.log.Error("Reporting: Unable to send mail", "SMTP configuration disabled", "func: MailCSVFile")
		rm.resp <- false
		return
	}
	if rm.userMailId != "" {
		var d *gomail.Dialer
		m := gomail.NewMessage()
		m.SetHeader("From", rm.report.Cfg.Smtp.FromAddress)
		m.SetHeader("To", strings.Split(rm.userMailId, ";")...)

		// TODO
		// m.SetAddressHeader("Cc", "emailid@gmail.com", "Dan")
		m.SetHeader("Subject", "Report: "+rm.ReportName)

		if rm.enableMailContent {
			mailbodystr := generateReportBody(rm.mailbody, rm.report.Cfg.Smtp.FromName, rm.report.Cfg.Smtp.FromAddress, rm.fieldConfigs)
			m.SetBody("text/html", mailbodystr)
		}

		// TODO
		// m.SetBody("text/html", "Hello <b>User</b> <br> <i>PFA</i>!")
		// for _, file := range fileNames {
		// rm.report.log.Info("Reporting: attaching file to send email" + fileName)
		// m.Attach(fileName)
		// if rm.report.rec.FileType == "pdf" {
		// 	m.Attach(pdfName)
		// } else if rm.report.rec.FileType == "excel" {
		// 	m.Attach(fileName)
		// } else if rm.report.rec.FileType == "pdf/excel" {
		// 	m.Attach(pdfName)
		// 	m.Attach(fileName)
		// }
		// for i := range rm.files {
		// 	if rm.files[i] != "" {
		// 		if _, err := os.Stat(rm.files[i]); !errors.Is(err, os.ErrNotExist) {
		// 			// path/to/whatever does not exist
		// 			m.Attach(rm.files[i])
		// 		}
		// 	}
		// }
		// m.Attach(rm.zipfile)
		// }
		hasfile := false
		if rm.useCompression {
			if _, err := os.Stat(rm.zipfile); !errors.Is(err, os.ErrNotExist) {
				m.Attach(rm.zipfile)
				hasfile = true
			}
		} else {
			for _, f := range rm.files {
				if f == "" {
					continue
				}

				if _, err := os.Stat(f); err != nil {
					if os.IsNotExist(err) {
						rm.report.log.Error("Report: file does not exist: %s\n", f)
						continue
					}
					// Other errors (permission, etc.)
					rm.report.log.Error("Report: error checking file %s: %v\n", f, err)
					continue
				}

				// File exists, attach
				m.Attach(f)

				hasfile = true
			}
		}
		if !hasfile || len(rm.files) <= 0 {
			rm.report.log.Error("Reporting: no data to send mail. " + rm.ReportName)
			rm.resp <- false
			return
		}

		host, port, err := net.SplitHostPort(rm.report.Cfg.Smtp.Host)
		if err != nil {
			rm.report.log.Error("Reporting: SplitHostPort", "MailCSVFile", err)
			// panic(err)
			rm.resp <- false
			return
		}

		iPort, err := strconv.Atoi(port)
		if err != nil {
			rm.report.log.Error("Reporting: strconv.Atoi(port)", "MailCSVFile", err)
			// panic(err)
			rm.resp <- false
			return
		}

		tlsconfig := &tls.Config{
			InsecureSkipVerify: rm.report.Cfg.Smtp.SkipVerify,
			ServerName:         host,
		}

		if rm.report.Cfg.Smtp.CertFile != "" {
			cert, err := tls.LoadX509KeyPair(rm.report.Cfg.Smtp.CertFile, rm.report.Cfg.Smtp.KeyFile)
			if err != nil {
				rm.report.log.Error("Reporting: could not load cert or key file: "+rm.report.Cfg.Smtp.CertFile, "MailCSVFile", err)
				// panic(err)
			} else {
				tlsconfig.Certificates = []tls.Certificate{cert}
			}
		}

		d = gomail.NewDialer(host, iPort, rm.report.Cfg.Smtp.User, rm.report.Cfg.Smtp.Password)
		d.TLSConfig = tlsconfig
		d.Timeout = 15 * time.Minute
		// d.StartTLSPolicy = getStartTLSPolicy(rm.report.Cfg.Smtp.StartTLSPolicy)
		getStartTLSPolicy(rm.report.Cfg.Smtp.StartTLSPolicy, &d.StartTLSPolicy)

		if rm.report.Cfg.Smtp.EhloIdentity != "" {
			d.LocalName = rm.report.Cfg.Smtp.EhloIdentity
		} else {
			d.LocalName = setting.InstanceName
		}

		// if rm.report.Cfg.Smtp.ServiceProvider == "Others" {
		// 	// if rm.report.Cfg.Smtp.User == "" {
		// 	d = &gomail.Dialer{Host: host, Port: iPort}
		// 	// }
		// 	fmt.Println(isValidEmail(rm.report.Cfg.Smtp.User))
		// 	if rm.report.Cfg.Smtp.User != "" {
		// 		d.Username = rm.report.Cfg.Smtp.User
		// 	}
		// 	if rm.report.Cfg.Smtp.Password != "" {
		// 		d.Username = rm.report.Cfg.Smtp.Password
		// 	}
		// 	fmt.Println(iPort)
		// 	if iPort == 25 {
		// 		d.TLSConfig = nil
		// 	}
		// }
		// fmt.Println(m.FormatAddress("bob@example.com", "Bob"))

		// d.TLSConfig = nil
		// d.StartTLSPolicy = -1
		// d.Username = ""
		rm.report.log.Info("Reporting: sending Email...")
		// Send the email
		// return
		if err := d.DialAndSend(m); err != nil {
			// err = errutil.Wrapf(err, "Failed to send notification to email addresses: %s \n", rm.userMailId)
			rm.report.log.Error("Failed to send Report to email address: "+rm.userMailId, "", err)
			// panic(err)
			rm.resp <- false
			return
		} else {
			// fmt.Println("Done", rm.ReportName)
			rm.report.log.Info("Reporting: Email sent to " + rm.userMailId)
			rm.resp <- true
			return true
		}
	} else {
		rm.report.log.Error("Reporting:Unable to Send Mail - SMTP not configured ")
		rm.resp <- false
		return
	}
}

// Basic CSS color map (can extend later)
var cssColors = map[string][3]int{
	"red":    {255, 0, 0},
	"green":  {0, 128, 0},
	"blue":   {0, 0, 255},
	"yellow": {255, 255, 0},
	// "black":  {0, 0, 0},
	"white":  {255, 255, 255},
	"orange": {255, 165, 0},
	"purple": {128, 0, 128},
	"gray":   {128, 128, 128},
}

func GetRGBAColor(input string, alpha float64) (string, error) {
	input = strings.ToLower(strings.TrimSpace(input))
	// Check if HEX
	if rgb, ok := cssColors[input]; ok {
		// fmt.Println(" 2 input, cssColors[input], rgb", input, cssColors[input], rgb)
		if !ok {
			return "", fmt.Errorf("unknown color: %s", input)
		}
		return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", rgb[0], rgb[1], rgb[2], alpha), nil
	} else if strings.HasPrefix(input, "#") {
		r, g, b, err := hexToRGB(input)
		if err != nil {
			return "", err
		}
		// fmt.Println(" 1 input, r, g, b, alpha", input, r, g, b, alpha)
		return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", r, g, b, alpha), nil
	}
	return "rgba(255, 255, 255, 1)", nil
}

// HEX -> RGB converter
func hexToRGB(hex string) (int, int, int, error) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return 0, 0, 0, errors.New("invalid hex format")
	}

	r, _ := strconv.ParseInt(hex[0:2], 16, 0)
	g, _ := strconv.ParseInt(hex[2:4], 16, 0)
	b, _ := strconv.ParseInt(hex[4:6], 16, 0)

	return int(r), int(g), int(b), nil
}

func generateReportBody(mailbody mailBody, fromName, fromEmail string, fieldConfigs map[string][]*models.FieldConfig) string {
	var body strings.Builder

	body.WriteString("<html>")
	body.WriteString("<body>")

	body.WriteString("<p> Dear Team, </p>")
	body.WriteString("<p> Please find the attached file containing the detailed report. Below is a brief outline of the contents for your quick reference. </p>")
	body.WriteString(`<table border="1" cellpadding="5" cellspacing="0" style="border-collapse: collapse;">`)

	body.WriteString(`<tr><td style="background-color: rgba(200, 200, 200, 0.4);">`)
	body.WriteString("Report Name")
	body.WriteString("</td><td>")
	body.WriteString(mailbody.reportName)
	body.WriteString("</td></tr>")

	body.WriteString(`<tr><td style="background-color: rgba(200, 200, 200, 0.4);">`)
	body.WriteString("Dashboard Name")
	body.WriteString("</td><td>")
	body.WriteString(mailbody.dashboardName)
	body.WriteString("</td></tr>")

	body.WriteString(`<tr><td style="background-color: rgba(200, 200, 200, 0.4);">`)
	body.WriteString("Timezone")
	body.WriteString("</td><td>")
	body.WriteString(mailbody.timeZone)
	body.WriteString("</td></tr>")

	body.WriteString(`<tr><td style="background-color: rgba(200, 200, 200, 0.4);">`)
	body.WriteString("Start Time")
	body.WriteString("</td><td>")
	body.WriteString(mailbody.startTime)
	body.WriteString("</td></tr>")

	body.WriteString(`<tr><td style="background-color: rgba(200, 200, 200, 0.4);">`)
	body.WriteString("End Time")
	body.WriteString("</td><td>")
	body.WriteString(mailbody.endTime)
	body.WriteString("</td></tr>")

	body.WriteString(`<tr><td style="background-color: rgba(200, 200, 200, 0.4);">`)
	body.WriteString("Duration")
	body.WriteString("</td><td>")
	body.WriteString(mailbody.duration)
	body.WriteString("</td></tr>")

	body.WriteString("</table>")
	count := 1
	remainingPanels := make([]string, 0)
	for panelName, data := range mailbody.data {
		// fmt.Println("panelName", panelName)
		if len(data) > 0 {
			thresholds := getThresholds(data[0], fieldConfigs[panelName])
			if count > 10 {
				remainingPanels = append(remainingPanels, panelName)
				continue
			}
			if len(data) <= 1 {
				continue
			}
			// body.WriteString(`<br> <h3 style="text-align: center;">` + fmt.Sprint(count) + ". " + panelName + "</h3><br>")
			body.WriteString(`<br><h3>` + fmt.Sprint(count) + ". " + panelName + "</h3><br>")
			body.WriteString(`<table border="1" cellpadding="5" cellspacing="0" style="border-collapse: collapse;">`)
			body.WriteString("<tr>")
			for _, header := range data[0] {
				body.WriteString(`<th style="background-color: rgba(200, 200, 200, 0.7);">`)
				body.WriteString(header)
				body.WriteString("</th>")
			}
			body.WriteString("</tr>")
			for _, row := range data[1:] {
				body.WriteString("<tr>")
				for i, cell := range row {
					// fmt.Println(i, cell, thresholds, thresholds[i])
					if thres, ok := thresholds[i]; ok {
						cellnumneric := extractNumber(cell)
						if cellval, err := strconv.ParseFloat(cellnumneric, 64); err == nil {
							limit := math.MaxFloat64
							limitkey := 0
							for threslimit := range thres {
								if cellval > float64(threslimit) {
									if cellval-float64(threslimit) < limit {
										limitkey = threslimit
										limit = cellval - float64(threslimit)
									}
								}
							}
							// fmt.Println(data, limitkey)
							// var colorstr string =
							if thres[limitkey] == "" {
								body.WriteString("<td>")
								body.WriteString(cell)
								body.WriteString("</td>")
							} else {
								colorstr, err := GetRGBAColor(thres[limitkey], 0.4)
								// fmt.Println(colorstr)
								if err == nil {
									body.WriteString(`<td style="background-color:` + colorstr + `;">`)
									body.WriteString(cell)
									body.WriteString("</td>")
								} else {
									body.WriteString("<td>")
									body.WriteString(cell)
									body.WriteString("</td>")
								}
							}

						} else {
							// body.WriteString(`<td style="background-color: rgba(255, 0, 0, 0.4);">`)
							body.WriteString("<td>")
							body.WriteString(cell)
							body.WriteString("</td>")
						}
					} else {
						// body.WriteString(`<td style="background-color: rgba(14, 241, 40, 0.4);">`)
						body.WriteString("<td>")
						body.WriteString(cell)
						body.WriteString("</td>")
					}

				}
				body.WriteString("</tr>")
			}

			count++
			body.WriteString("</table>")
		} else {
			body.WriteString(`<br><h3>` + fmt.Sprint(count) + ". " + panelName + "</h3>")
			body.WriteString(`<p>no data</p>`)
			count++
		}
	}
	if len(remainingPanels) >= 1 {
		body.WriteString("<br><br><h3>Please refer document for following panels:</h3>")
		for i, panelName := range remainingPanels {
			body.WriteString("<p>")
			body.WriteString("&nbsp;&nbsp;&nbsp;" + fmt.Sprint(i+1) + "." + panelName)
			body.WriteString("</p>")
		}
	}
	body.WriteString("<br><br><p>Best regards,<br>" + getname(fromName, fromEmail) + "</p>")
	body.WriteString("</body>")
	body.WriteString("</html>")
	return body.String()
}

func extractNumber(input string) string {
	re := regexp.MustCompile(`([0-9]+\.?[0-9]*)`)
	match := re.FindString(input)
	return match
}

func getThresholds(data []string, fiedConfigs []*models.FieldConfig) map[int]map[int]string {
	// fmt.Println(data, fiedConfigs)
	thresholds := make(map[int]map[int]string)

	for _, field := range fiedConfigs {
		for di, dv := range data {
			if field.FinalizedName == dv || field.AliasName == dv || field.Matcher == dv || field.KeyName == dv {
				thresholds[di] = make(map[int]string)
				thresholds[di] = field.Thresholds
			}
			// else {
			// 	fmt.Println(dv, field)
			// }

		}
	}
	return thresholds
}

func getname(fromName, fromEmail string) string {
	if fromName != "" {
		return fromName
	} else {
		name, _, _ := strings.Cut(fromEmail, "@")
		return name
	}
}

func getStartTLSPolicy(policy string, StartTLSPolicy *gomail.StartTLSPolicy) {
	switch policy {
	case "NoStartTLS":
		*StartTLSPolicy = gomail.NoStartTLS
	case "MandatoryStartTLS":
		*StartTLSPolicy = gomail.MandatoryStartTLS
	case "OpportunisticStartTLS":
		*StartTLSPolicy = gomail.OpportunisticStartTLS
	default:
		*StartTLSPolicy = gomail.OpportunisticStartTLS
	}
}

// func isValidEmail(email string) bool {
// 	_, err := mail.ParseAddress(email)
// 	return err == nil
// }

// func getStartTLSPolicy1(policy string) gomail.StartTLSPolicy {
// 	switch policy {
// 	case "NoStartTLS":
// 		return -1
// 	case "MandatoryStartTLS":
// 		return 1
// 	case "OpportunisticStartTLS":
// 		return 0
// 	default:
// 		return 0
// 	}
// }

// for GmailAPI

// import (
// 	"context"
// 	"encoding/base64"
// 	"encoding/json"
// 	"io/ioutil"
// 	"net/http"
// 	"strings"

// 	"golang.org/x/oauth2"
// 	"golang.org/x/oauth2/google"
// 	"google.golang.org/api/gmail/v1"
// 	"google.golang.org/api/option"
// )
// func (r *Report) sendMailAttachment(fileNamePath, toAddress, title string) (err error) {
// 	fileNameArr := strings.Split(fileNamePath, "/")
// 	fileName := fileNameArr[len(fileNameArr)-1]
// 	client, err := getGoogleClient(r.Cfg.Smtp.FromAddress)
// 	if err != nil {
// 		r.log.Error("Unable to get google client", "getGoogleClient", err)
// 		return
// 	}
// 	srv, err := gmail.NewService(context.Background(), option.WithHTTPClient(client))
// 	if err != nil {
// 		r.log.Error("Unable to retrieve Gmail client:", "gmail.NewService", err)
// 		return
// 	}

// 	boundaryText := "boundaryText"
// 	// Read file
// 	fileBytes, err := ioutil.ReadFile(fileNamePath)
// 	if err != nil {
// 		r.log.Error("Unable to read file", "ioutil.ReadFile", err)
// 		return
// 	}

// 	fileMIMEType := http.DetectContentType(fileBytes)
// 	fileData := base64.StdEncoding.EncodeToString(fileBytes)

// 	// Create message
// 	msgStr := "From:" + r.Cfg.Smtp.FromAddress + "\r\n"
// 	msgStr += "To: " + toAddress + "\r\n"
// 	msgStr += "Subject: Report: " + title + "\r\n"
// 	msgStr += "Content-Type: multipart/mixed; boundary=\"" + boundaryText + "\"\r\n\r\n"
// 	msgStr += "--" + boundaryText + "\r\n"
// 	msgStr += "Content-Type: text/plain; charset=\"UTF-8\"\r\n"
// 	// msgStr += message
// 	msgStr += "\r\n"
// 	msgStr += "--" + boundaryText + "\r\n"
// 	msgStr += "Content-Type: " + fileMIMEType + ";\r\n"
// 	msgStr += "Content-Transfer-Encoding: Base64\r\n"
// 	msgStr += "Content-Disposition: attachment; filename=" + fileName + "\r\n\r\n"
// 	msgStr += fileData + "\r\n"
// 	msgStr += "--" + boundaryText + "--"

// 	// Send it
// 	gMessage := &gmail.Message{Raw: base64.URLEncoding.EncodeToString([]byte(msgStr))}
// 	_, err = srv.Users.Messages.Send("me", gMessage).Do()
// 	if err != nil {
// 		r.log.Error("Unable to send mail:", toAddress, err)
// 		return
// 	}
// 	r.log.Info("Email sent to " + toAddress)
// 	return
// }

// func getGoogleClient(emailId string) (client *http.Client, err error) {
// 	gc := getGmailConfig(emailId)

// 	config, err := google.ConfigFromJSON([]byte(gc.Credentials), gmail.GmailSendScope)
// 	if err != nil {
// 		return
// 	}

// 	tok := &oauth2.Token{}
// 	err = json.Unmarshal([]byte(gc.Token), tok)
// 	if err != nil {
// 		return
// 	}

// 	tokenSource := config.TokenSource(context.Background(), tok)
// 	newToken, err := tokenSource.Token()
// 	if err != nil {
// 		return
// 	}

// 	if newToken.AccessToken != tok.AccessToken {
// 		setGmailAuthToken(gc.GmailId, gc.Token, gc.Authcode)
// 		// log.Println("Saved new token:", newToken.AccessToken)
// 	}
// 	client = config.Client(context.Background(), newToken)
// 	return
// }
