// Copyright 2014 The Gogs Authors. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package notifications

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
	gomail "gopkg.in/mail.v2"
	"xorm.io/xorm"

	"github.com/grafana/grafana/pkg/api"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/grafana/grafana/pkg/util/errutil"

	"github.com/wneessen/go-mail"
	// mail "github.com/wneessen/go-mail/v2"
)

var x *xorm.Engine

func (ns *NotificationService) send(msg *Message) (int, error) {
	messages := []*Message{}

	if msg.SingleEmail {
		messages = append(messages, msg)
	} else {
		for _, address := range msg.To {
			copy := *msg
			copy.To = []string{address}
			messages = append(messages, &copy)
		}
	}
	// x = sqlstore.GetEngine()
	// gc, err := getGmailStatus()
	// if err != nil {
	// 	ns.log.Error("unable to get GmailAPI configuration", "alert mailer send", err)
	// }
	// if gc.Status {
	// 	return ns.sendMailUsingGmailAPI(messages...)
	// }

	// return ns.dialAndSend(messages...)
	return ns.dialAndSendNew(messages...)
}

func (ns *NotificationService) dialAndSendNew(messages ...*Message) (num int, err error) {
	// dialer.Timeout = 15 * time.Second
	for _, msg := range messages {
		message := mail.NewMsg()
		// fmt.Println(msg, message)
		if err1 := message.From(msg.From); err1 != nil {
			// log.Fatalf("failed to set From address: %s", err)
			err = errutil.Wrapf(err1, "failed to set From address: %s", msg.From)
			continue
		}
		if err1 := message.To(msg.To...); err1 != nil {
			// log.Fatalf("failed to set To address: %s", err)
			err = errutil.Wrapf(err1, "failed to set To address")
			continue
		}
		message.Subject(msg.Subject)

		ns.setFilesNew(message, msg)

		for _, replyTo := range msg.ReplyTo {
			message.ReplyTo(replyTo)
		}

		message.SetBodyString(mail.TypeTextHTML, msg.Body)

		traceid, err1 := generateShortID()
		if err1 != nil {
			err = errors.Join(err, err1)
		}

		if e := ns.DialAndSendWithRetryNew(message, msg.To, traceid); e != nil {
			err = errutil.Wrapf(e, "Failed to send notification to email_addresses: %s", strings.Join(msg.To, ";"))
			continue
		}
		num++
	}

	return
}

func (ns *NotificationService) dialAndSend(messages ...*Message) (num int, err error) {
	// dialer.Timeout = 15 * time.Second
	for _, msg := range messages {
		m := gomail.NewMessage()
		m.SetHeader("From", msg.From)
		m.SetHeader("To", msg.To...)
		m.SetHeader("Subject", msg.Subject)

		ns.setFiles(m, msg)

		for _, replyTo := range msg.ReplyTo {
			m.SetAddressHeader("Reply-To", replyTo, "")
		}

		m.SetBody("text/html", msg.Body)
		traceid, err1 := generateShortID()
		if err1 != nil {
			err = errors.Join(err, err1)
		}
		if e := ns.DialAndSendWithRetry(m, msg.To, traceid); e != nil {
			err = errutil.Wrapf(e, "Failed to send notification to email addresses: %s", strings.Join(msg.To, ";"))
			continue
		}
		num++
	}

	return
}

func (ns *NotificationService) DialAndSendWithRetry(m *gomail.Message, to []string, traceid string) (err error) {

	counter := 3
	for i := 0; i <= counter; i++ {
		dialer, err := ns.createDialer()
		if err != nil {
			ns.log.Info("failed to createDialer()", err.Error())
			continue
		}
		dialer.RetryFailure = false
		dialer.Timeout = 2 * time.Minute

		errd := dialer.DialAndSend(m)
		if errd == nil {
			if i > 0 {
				err1 := errors.New(time.Now().String() + " : Notification sucessfuly sent on retry:" + fmt.Sprintf("%d", i) + ", traceparent:" + traceid + ", email addresses:" + strings.Join(to, ";"))
				// err = errors.Join(err, err1)
				ns.log.Info(err1.Error())
			}
			//  else {
			// 	fmt.Println("sent without retry")
			// }
			break
		} else {
			err = errors.New("Failed to send notification to email addresses:" + strings.Join(to, ";") + ", " + errd.Error() + ", retry:" + fmt.Sprintf("%d", i) + ", traceparent:" + traceid)
			ns.log.Error(err.Error())
			time.Sleep(10 * time.Second)
		}
	}
	return
}

func (ns *NotificationService) DialAndSendWithRetryNew(message *mail.Msg, to []string, traceid string) (err error) {

	counter := 3
	for i := 0; i <= counter; i++ {
		dialer, err1 := ns.createDialerNew()
		if err1 != nil {
			ns.log.Info("failed to createDialer()", err1.Error())
			continue
		}
		// dialer.RetryFailure = false
		// dialer.Timeout = 2 * time.Minute

		errd := dialer.DialAndSend(message)
		if errd == nil {
			if i > 0 {
				err1 := errors.New(time.Now().String() + " : Notification sucessfuly sent on retry:" + fmt.Sprintf("%d", i) + ", traceparent:" + traceid + ", email addresses:" + strings.Join(to, ";"))
				// err = errors.Join(err, err1)
				ns.log.Info(err1.Error())
			}
			//  else {
			// 	fmt.Println("sent without retry")
			// }
			break
		} else if strings.Contains(errd.Error(), "failed to close") || strings.Contains(errd.Error(), "250 OK") {
			ns.log.Warn("ignore", ":", errd.Error())
			break
		} else {
			err1 = errors.New("Failed to send notification to email addresses:" + strings.Join(to, ";") + ", " + errd.Error() + ", retry:" + fmt.Sprintf("%d", i) + ", traceparent:" + traceid)
			ns.log.Error(err1.Error())
			// time.Sleep(10 * time.Second)
			if counter == 3 {
				err = err1
			}
		}
	}
	return
}

func generateShortID() (string, error) {
	b := make([]byte, 8) // 8 bytes = 16 hex chars
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// func (ns *NotificationService) DialAndSendWithRetry(dialer *gomail.Dialer, m *gomail.Message, to []string, retry int, original_dialer string) (err error) {
// 	err = dialer.DialAndSend(m)
// 	if err != nil {
// 		// dialer.
// 		retry += 1
// 		err = errutil.Wrapf(err, "retry:%d,  Failed to send notification to email addresses: %s, %s", retry, strings.Join(to, ";"), original_dialer)
// 		fmt.Println(time.Now(), err)
// 		if retry <= 3 {
// 			newdialer, err := ns.createDialer()
// 			if err != nil {
// 				return err
// 			}
// 			original_dialer += fmt.Sprintf(", next_dialer: %s:%d", dialer.Host, dialer.Port)
// 			// dialer.Timeout = 2 * time.Minute
// 			return ns.DialAndSendWithRetry(newdialer, m, to, retry, original_dialer)
// 		} else {
// 			err = errutil.Wrapf(err, "retry:%d,  Failed to send notification to email addresses: %s, %s", retry-1, strings.Join(to, ";"), original_dialer)
// 			fmt.Println(time.Now(), "Failed to send email. max retry limit reached:3", err)
// 		}
// 	}
// 	return
// }

// func DialAndSendWithRetry(dialer *gomail.Dialer, m *gomail.Message, to []string, retry int, original_dialer string) (err error) {
// 	err = dialer.DialAndSend(m)
// 	if err != nil {
// 		retry += 1
// 		// err = errutil.Wrapf(err, "retry:%d,  Failed to send notification to email addresses: %s, %s", retry, strings.Join(to, ";"), original_dialer)
// 		// fmt.Println(time.Now(), err)
// 		if retry <= 3 {
// 			original_dialer += fmt.Sprintf(", next_dialer: %s:%d", dialer.Host, dialer.Port)
// 			return DialAndSendWithRetry(dialer, m, to, retry, original_dialer)
// 		} else {
// 			// err = errutil.Wrapf(err, "retry:%d,  Failed to send notification to email addresses: %s, %s", retry-1, strings.Join(to, ";"), original_dialer)
// 			// fmt.Println(time.Now(), "Failed to send email. max retry limit reached:3", err)
// 		}
// 	}
// 	return
// }

// setFiles attaches files in various forms
func (ns *NotificationService) setFiles(
	m *gomail.Message,
	msg *Message,
) {
	for _, file := range msg.EmbeddedFiles {
		m.Embed(file)
	}

	for _, file := range msg.AttachedFiles {
		file := file
		m.Attach(file.Name, gomail.SetCopyFunc(func(writer io.Writer) error {
			_, err := writer.Write(file.Content)
			return err
		}))
	}
}

func (ns *NotificationService) setFilesNew(
	message *mail.Msg,
	msg *Message,
) {
	for _, file := range msg.EmbeddedFiles {
		message.EmbedFile(file)
	}

	for _, file := range msg.AttachedFiles {
		reader := io.NopCloser(io.NewSectionReader(
			bytes.NewReader(file.Content),
			0,
			int64(len(file.Content)),
		))
		_ = message.AttachReader(file.Name, reader)
	}
}

func (ns *NotificationService) createDialer() (*gomail.Dialer, error) {
	host, port, err := net.SplitHostPort(ns.Cfg.Smtp.Host)

	if err != nil {
		return nil, err
	}
	iPort, err := strconv.Atoi(port)
	if err != nil {
		return nil, err
	}

	tlsconfig := &tls.Config{
		InsecureSkipVerify: ns.Cfg.Smtp.SkipVerify,
		ServerName:         host,
	}

	if ns.Cfg.Smtp.CertFile != "" {
		cert, err := tls.LoadX509KeyPair(ns.Cfg.Smtp.CertFile, ns.Cfg.Smtp.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("could not load cert or key file. error: %v", err)
		}
		tlsconfig.Certificates = []tls.Certificate{cert}
	}

	d := gomail.NewDialer(host, iPort, ns.Cfg.Smtp.User, ns.Cfg.Smtp.Password)
	d.TLSConfig = tlsconfig
	d.StartTLSPolicy = getStartTLSPolicy(ns.Cfg.Smtp.StartTLSPolicy)

	if ns.Cfg.Smtp.EhloIdentity != "" {
		d.LocalName = ns.Cfg.Smtp.EhloIdentity
	} else {
		d.LocalName = setting.InstanceName
	}
	return d, nil
}

func (ns *NotificationService) createDialerNew() (*mail.Client, error) {
	host, port, err := net.SplitHostPort(ns.Cfg.Smtp.Host)
	if err != nil {
		return nil, err
	}

	iPort, err := strconv.Atoi(port)
	if err != nil {
		return nil, err
	}

	// --- TLS configuration ---
	tlsConfig := &tls.Config{
		InsecureSkipVerify: ns.Cfg.Smtp.SkipVerify,
		ServerName:         host,
	}

	if ns.Cfg.Smtp.CertFile != "" {
		cert, err := tls.LoadX509KeyPair(ns.Cfg.Smtp.CertFile, ns.Cfg.Smtp.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("could not load cert or key file: %v", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}
	var helo string
	if ns.Cfg.Smtp.EhloIdentity != "" {
		helo = ns.Cfg.Smtp.EhloIdentity
	} else {
		helo = setting.InstanceName
	}

	// --- Create mail client (acts like Dialer) ---
	// client, err := mail.NewClient(
	// 	host,
	// 	mail.WithPort(iPort),
	// 	mail.WithSMTPAuth(mail.SMTPAuthPlain),
	// 	mail.WithUsername(ns.Cfg.Smtp.User),
	// 	mail.WithPassword(ns.Cfg.Smtp.Password),
	// 	mail.WithTLSConfig(tlsConfig),
	// 	mail.WithHELO(helo),
	// 	mail.WithTimeout(120*time.Second),
	// )
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to create mail client: %v", err)
	// }

	opts := []mail.Option{
		mail.WithPort(iPort),
		mail.WithTLSConfig(tlsConfig),
		mail.WithHELO(helo),
		mail.WithTimeout(120 * time.Second),
	}

	if ns.Cfg.Smtp.User != "" && ns.Cfg.Smtp.Password != "" {
		opts = append(opts,
			mail.WithUsername(ns.Cfg.Smtp.User),
			mail.WithPassword(ns.Cfg.Smtp.Password),
			mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			// mail.WithSMTPAuth(mail.SMTPAuthPlain),
		)
	}
	client, err := mail.NewClient(host, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create mail client: %v", err)
	}

	// --- Set StartTLS policy ---
	switch ns.Cfg.Smtp.StartTLSPolicy {
	case "MandatoryStartTLS":
		client.SetTLSPolicy(mail.TLSMandatory)
	case "OpportunisticStartTLS":
		client.SetTLSPolicy(mail.TLSOpportunistic)
	case "NoStartTLS":
		client.SetTLSPolicy(mail.NoTLS)
	default:
		client.SetTLSPolicy(mail.TLSOpportunistic)
	}
	return client, nil
}

func getStartTLSPolicy(policy string) gomail.StartTLSPolicy {
	switch policy {
	case "NoStartTLS":
		return -1
	case "MandatoryStartTLS":
		return 1
	default:
		return 0
	}
}

func (ns *NotificationService) buildEmailMessage(cmd *models.SendEmailCommand) (*Message, error) {
	if !ns.Cfg.Smtp.Enabled {
		return nil, models.ErrSmtpNotEnabled
	}

	var buffer bytes.Buffer
	var err error

	data := cmd.Data
	if data == nil {
		data = make(map[string]interface{}, 10)
	}

	setDefaultTemplateData(data, nil)
	err = mailTemplates.ExecuteTemplate(&buffer, cmd.Template, data)
	if err != nil {
		return nil, err
	}

	subject := cmd.Subject
	if cmd.Subject == "" {
		var subjectText interface{}
		subjectData := data["Subject"].(map[string]interface{})
		subjectText, hasSubject := subjectData["value"]

		if !hasSubject {
			return nil, fmt.Errorf("Missing subject in Template %s", cmd.Template)
		}

		subjectTmpl, err := template.New("subject").Parse(subjectText.(string))
		if err != nil {
			return nil, err
		}

		var subjectBuffer bytes.Buffer
		err = subjectTmpl.ExecuteTemplate(&subjectBuffer, "subject", data)
		if err != nil {
			return nil, err
		}

		subject = subjectBuffer.String()
	}

	return &Message{
		To:            cmd.To,
		SingleEmail:   cmd.SingleEmail,
		From:          fmt.Sprintf("%s <%s>", ns.Cfg.Smtp.FromName, ns.Cfg.Smtp.FromAddress),
		Subject:       subject,
		Body:          buffer.String(),
		EmbeddedFiles: cmd.EmbeddedFiles,
		AttachedFiles: buildAttachedFiles(cmd.AttachedFiles),
		ReplyTo:       cmd.ReplyTo,
	}, nil
}

// buildAttachedFiles build attached files
func buildAttachedFiles(
	attached []*models.SendEmailAttachFile,
) []*AttachedFile {
	result := make([]*AttachedFile, 0)

	for _, file := range attached {
		result = append(result, &AttachedFile{
			Name:    file.Name,
			Content: file.Content,
		})
	}

	return result
}

func (ns *NotificationService) sendMailUsingGmailAPI(messages ...*Message) (num int, err error) {

	for _, msg := range messages {
		err = ns.sendMailAttachment(msg)
		num++
	}
	return
}

func getGoogleClient(emailId string) (client *http.Client, err error) {
	gc := getGmailConfig(emailId)

	config, err := google.ConfigFromJSON([]byte(gc.Credentials), gmail.GmailSendScope)
	if err != nil {
		return
	}

	tok := &oauth2.Token{}
	err = json.Unmarshal([]byte(gc.Token), tok)
	if err != nil {
		return
	}

	tokenSource := config.TokenSource(context.Background(), tok)
	newToken, err := tokenSource.Token()
	if err != nil {
		return
	}

	if newToken.AccessToken != tok.AccessToken {
		// saving new token
		setGmailAuthToken(gc.GmailId, gc.Token, gc.Authcode)
	}
	client = config.Client(context.Background(), newToken)
	return
}

func (ns *NotificationService) sendMailAttachment(msg *Message) (err error) {
	client, err := getGoogleClient(ns.Cfg.Smtp.FromAddress)
	if err != nil {
		ns.log.Error("Unable to get google client", "getGoogleClient", err)
		return
	}
	srv, err := gmail.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		ns.log.Error("Unable to retrieve Gmail client:", "gmail.NewService", err)
		return
	}

	boundaryText := "boundaryText"
	// Create message
	msgStr := "From:" + msg.From + "\r\n"
	msgStr += "To: " + msg.To[0] + "\r\n"
	msgStr += "Subject: " + msg.Subject + "\r\n"
	msgStr += "Content-Type: multipart/mixed; boundary=\"" + boundaryText + "\"\r\n\r\n"
	msgStr += "--" + boundaryText + "\r\n"
	msgStr += "Content-Type: text/html; \r\n"
	msgStr += msg.Body
	msgStr += "\r\n"
	msgStr += "--" + boundaryText + "\r\n"
	msgStr += "Content-Transfer-Encoding: Base64\r\n"
	msgStr += "--" + boundaryText + "--"

	// for _, file := range msg.EmbeddedFiles {
	// 	fileBytes, err := ioutil.ReadFile(file)
	// 	if err != nil {
	// 		ns.log.Error("alerting", "sendMailAttachment: ReadFile", err)
	// 	}
	// 	fileMIMEType := http.DetectContentType(fileBytes)
	// 	fileData := base64.StdEncoding.EncodeToString(fileBytes)
	// 	msgStr += "Content-Type: " + fileMIMEType + ";\r\n"
	// 	msgStr += fileData + "\r\n"
	// 	fmt.Println(file, string(fileBytes), fileData)
	// }
	// Send it
	gMessage := &gmail.Message{Raw: base64.URLEncoding.EncodeToString([]byte(msgStr))}
	_, err = srv.Users.Messages.Send("me", gMessage).Do()
	if err != nil {
		ns.log.Error("Unable to send alert mail:", msg.To, err)
		return
	}
	ns.log.Info("alert Email sent to ", "", msg.To)
	return
}

func getGmailConfig(emailId string) GmailConfig {
	var gc []GmailConfig
	var gc1 GmailConfig
	err := x.SQL("SELECT * FROM gmail_config WHERE gmail_id = ?", emailId).Find(&gc)
	if err != nil {
		api.Error(500, "Error in getting config ", err)
	}
	if len(gc) > 0 {
		return gc[0]
	}
	return gc1
}

func getGmailStatus() (GmailConfig, error) {
	var gcSlice []GmailConfig
	err := x.SQL("SELECT status, gmail_id FROM gmail_config LIMIT 1;").Find(&gcSlice)
	if err != nil {
		x.SQL("unable to get gmail_config status from table", "getGmailStatus", err)
		return GmailConfig{}, err
	}
	if len(gcSlice) == 1 {
		return gcSlice[0], nil
	}
	return GmailConfig{}, nil
}

func setGmailAuthToken(emailId string, token string, authCode string) bool {
	_, err := x.Exec(`UPDATE  gmail_config 
                         SET  authcode     = ? , 
                              token        = ? 
                       WHERE  gmail_id     = ?`,
		authCode,
		token,
		emailId,
	)
	return err == nil
}

type GmailConfig struct {
	GmailId     string
	Credentials string
	Authcode    string
	Token       string
	Status      bool
}
