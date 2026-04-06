package entityService

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	entityConfigs "github.com/grafana/grafana/pkg/services/entityConfigs"
	entityDao "github.com/grafana/grafana/pkg/services/entityConfigs/entityDao"
	"github.com/grafana/grafana/pkg/setting"
)

type UrlConfigProv interface {
	GetAllUrlConfigs() (urlConfList []*models.EntityUrlConfig, err error)
	GetUrlConfigById(id string) (urlConf *models.EntityUrlConfig, err error)
	InsertConfig(urlConf models.EntityUrlConfig) (err error)
	UpdateUrlConfig(urlConf models.EntityUrlConfig) (err error)
	DeleteUrlConfig(id string) (err error)
	ImportUrlConfig(urlConfigs []models.EntityUrlConfig) (err error)
}

type urlConfImpl struct {
	log log.Logger
}

var http_methods = map[string]bool{
	"GET":    true,
	"POST":   true,
	"PUT":    true,
	"DELETE": true,
}

var NewUrlConfig = func() UrlConfigProv {
	return &urlConfImpl{
		log: log.New("entityConfig_url"),
	}
}

func (uc *urlConfImpl) GetAllUrlConfigs() (urlConfList []*models.EntityUrlConfig, err error) {
	time.Sleep(1 * time.Second)
	urlConfList, err = entityDao.NewUrlDao().GetAllUrlConfigs()
	return
}

func (uc *urlConfImpl) GetUrlConfigById(id string) (urlConf *models.EntityUrlConfig, err error) {
	urlConf, err = entityDao.NewUrlDao().GetUrlConfigById(id)
	return
}

func (uc *urlConfImpl) InsertConfig(urlConf models.EntityUrlConfig) (err error) {
	urlConf.Id = uuid.New().String()
	if urlConf.Password != "" {
		urlConf.Password, err = getEncryptedUrlCred(urlConf.Id, urlConf.Password)
	}
	if err != nil {
		uc.log.Error("InsertConfig: getEncryptedUrlCred", "Unable to encrypt password", err)
		return
	}
	err = uc.validate(urlConf)
	if err != nil {
		uc.log.Error("InsertConfig: validate", "InvalidConfig", err)
		return
	}
	err = entityDao.NewUrlDao().InsertConfig(urlConf)
	if err != nil {
		return
	}
	go func() {
		err1 := uc.saveAndRefreshBin()
		if err1 != nil {
			uc.log.Error("InsertConfig url: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()
	return
}

func (uc *urlConfImpl) ImportUrlConfig(urlConfigs []models.EntityUrlConfig) (err error) {
	if len(urlConfigs) <= 0 {
		return errors.New("no data")
	}
	urlDAO := entityDao.NewUrlDao()

	// ping validation for duplicates and mixing other profiles with ping csv file AND uuid and password enc
	if urlConfigs[0].Profile == "ping" {
		urls, err := urlDAO.GetAllUrlConfigsURLForProfile(urlConfigs[0].Profile)
		if err != nil {
			return err
		}
		allUrls := make(map[string]struct{})
		for _, v := range urls {
			allUrls[v] = struct{}{}
		}
		for i, urlConf := range urlConfigs {
			if urlConf.Profile != "ping" {
				uc.log.Error("ImportUrlConfig: invalid profile in ping_csv:", urlConf.Profile+":"+urlConf.Url, "")
				return errors.New("invalid profile in ping_csv:" + urlConf.Profile + ":" + urlConf.Url)
			}
			if _, ok := allUrls[urlConf.Url]; ok {
				uc.log.Error("ImportUrlConfig: The URL already exists for this profile (ping)", urlConf.Url, "")
				return errors.New("The URL already exists for this profile (ping):" + urlConf.Url)
			}
			urlConfigs[i].Id = uuid.New().String()
			if urlConfigs[i].Password != "" {
				urlConfigs[i].Password, err = getEncryptedUrlCred(urlConfigs[i].Id, urlConfigs[i].Password)
			}
			if err != nil {
				uc.log.Error("ImportUrlConfig: getEncryptedUrlCred", "Unable to encrypt password", err)
				err = errors.New("unable to add misc configurations")
				return err
			}
		}

	} else {
		for i := range urlConfigs {
			urlConfigs[i].Id = uuid.New().String()
			if urlConfigs[i].Password != "" {
				urlConfigs[i].Password, err = getEncryptedUrlCred(urlConfigs[i].Id, urlConfigs[i].Password)
			}
			if err != nil {
				uc.log.Error("ImportUrlConfig: getEncryptedUrlCred", "Unable to encrypt password", err)
				err = errors.New("unable to add misc configurations")
				return
			}
			err = uc.validate(urlConfigs[i])
			if err != nil {
				uc.log.Error("ImportUrlConfig: validate", "InvalidConfigs", err)
				err = errors.New("unable to add misc configurations")
				return
			}
		}
	}

	err = urlDAO.ImportUrlConfig(urlConfigs)
	if err != nil {
		uc.log.Error("ImportUrlConfig dao.ImportUrlConfig", "unable to add into database", err)
		err = errors.New("unable to add misc configurations")
		return
	}
	go func() {
		err1 := uc.saveAndRefreshBin()
		if err1 != nil {
			uc.log.Error("InsertConfig url: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()
	return
}

// func isValidJSON(jsonStr string) bool {
// 	var js json.RawMessage
// 	return json.Unmarshal([]byte(jsonStr), &js) == nil
// }

func (uc *urlConfImpl) validate(urlConf models.EntityUrlConfig) (err error) {
	if urlConf.Profile == "web" {
		if !http_methods[urlConf.HttpMethod] {
			err = errors.New("invalid HttpMethod")
			return
		}
		// if !isValidJSON(urlConf.RequestBody) {
		// 	err = errors.New("invalid RequestBody")
		// 	return
		// }
	}
	if urlConf.Profile == "ping" {
		count, err := entityDao.NewUrlDao().GetUrlConfigCountByProfileAndURL(urlConf.Profile, urlConf.Url)
		if err != nil {
			return err
		}
		if count > 0 {
			fmt.Println(count)
			return errors.New("This URL already exists for this profile.")
		}
	}
	return
}

func (uc *urlConfImpl) UpdateUrlConfig(urlConf models.EntityUrlConfig) (err error) {
	urlDAO := entityDao.NewUrlDao()
	if urlConf.Password != "" {
		urlConf.Password, err = getEncryptedUrlCred(urlConf.Id, urlConf.Password)
		if err != nil {
			uc.log.Error("UpdateUrlConfig: getEncryptedUrlCred", "Unable to encrypt password", err)
			return
		}
	} else {
		urlConf_prev, err := urlDAO.GetUrlConfigByIdWithCred(urlConf.Id)
		if err != nil {
			uc.log.Error("UpdateUrlConfig: GetUrlConfigByIdWithCred", "Unable to get password", err)
			return err
		}
		urlConf.Password = urlConf_prev.Password
	}

	if urlConf.Profile == "ping" {
		count, err := urlDAO.GetUrlConfigCountByProfileAndURLwithId(urlConf.Profile, urlConf.Url, urlConf.Id)
		if err != nil {
			uc.log.Error("UpdateUrlConfig: GetUrlConfigCountByProfileAndURLwithId", "Unable to get configuration", err)
			return err
		}
		if count > 0 {
			return errors.New("This URL already exists for this profile.")
		}
	}

	err = urlDAO.UpdateUrlConfig(urlConf)
	if err != nil {
		return
	}
	go func() {
		err1 := uc.saveAndRefreshBin()
		if err1 != nil {
			uc.log.Error("UpdateUrlConfig: saveAndRefreshBin", "Unable to update or send bin file", err1)
		}
	}()
	return
}

func (uc *urlConfImpl) DeleteUrlConfig(id string) (err error) {
	err = entityDao.NewUrlDao().DeleteUrlConfig(id)
	if err != nil {
		return
	}
	go func() {
		err1 := uc.saveAndRefreshBin()
		if err1 != nil {
			uc.log.Error("DeleteUrlConfig: saveAndRefreshBin", "Unable to update or send bin file", err1)
		}
	}()
	return
}

func getEncryptedUrlCred(id, cred string) (encCred string, err error) {
	uuid16 := uuid.Must(uuid.Parse(id))
	iv, _ := uuid16.MarshalBinary()
	encCred, err = entityConfigs.EncryptText(cred, iv)
	if err != nil {
		return
	}
	return
}

func (uc *urlConfImpl) saveAndRefreshBin() (err error) {
	urlConfList, err := entityDao.NewUrlDao().GetAllUrlConfigsWithCred()
	if err != nil {
		return
	}

	for _, config := range urlConfList {
		vals := strings.Split(config.SensorName, "-")
		config.SensorName = vals[len(vals)-1]
		config.RequestBody = strings.ReplaceAll(config.RequestBody, "\n", "")
		config.Frequency, err = GetPollingInterval(config.FrequencyString)
		if err != nil {
			return
		}
	}

	fName := entityConfigs.Ecs.Cfg.DataPath + "/" + "thdata_url_cfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writing headers
	v := reflect.ValueOf(models.EntityUrlConfig{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(urlConfList) <= 0 {
		writer.Flush()
		err = uc.hostBinRefresh(fName, setting.PlatformUrl)
		return
	}
	// writing columns
	for _, host := range urlConfList {
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	err = uc.hostBinRefresh(fName, setting.PlatformUrl)
	return
}

func (uc *urlConfImpl) hostBinRefresh(fName string, url string) (err error) {
	file, err := os.Open(fName)
	if err != nil {
		return
	}
	defer file.Close()

	res, err := http.Post(url+"/face/refresh/url", "application/octet-stream", file)
	if err != nil {
		return
	}

	message, _ := io.ReadAll(res.Body)
	uc.log.Info("face refresh response: ", "", string(message))

	defer res.Body.Close()
	return
}
