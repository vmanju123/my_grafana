package entityDao

import (
	"errors"

	"github.com/grafana/grafana/pkg/models"
)

func (ec *EntityConfigDAO) GetAllUrlConfigs() (urlConfList []*models.EntityUrlConfig, err error) {
	err = ec.engine.SQL(`SELECT id,
                                sensor_name,
                                profile,
                                url,
                                is_tls_verified,
                                frequency,
								frequency_string
                           FROM entity_url_config;`).Find(&urlConfList)
	if err != nil {
		ec.log.Error("unable to get misc configurations from table", "GetAllUrlConfigs", err)
	}
	return
}

func (ec *EntityConfigDAO) GetAllUrlConfigsWithCred() (urlConfList []*models.EntityUrlConfig, err error) {
	err = ec.engine.SQL(`SELECT * FROM entity_url_config;`).Find(&urlConfList)
	if err != nil {
		ec.log.Error("unable to get misc configurations from table", "GetAllUrlConfigs", err)
	}
	return
}

func (ec *EntityConfigDAO) GetUrlConfigByIdWithCred(id string) (urlConf *models.EntityUrlConfig, err error) {
	var urlConfList []*models.EntityUrlConfig
	err = ec.engine.SQL(`SELECT * FROM entity_url_config WHERE id = ?;`, id).Find(&urlConfList)
	if err != nil {
		ec.log.Error("unable to get misc configuration from table", "GetUrlConfigByIdWithCred", err)
	}
	if len(urlConfList) > 0 {
		return urlConfList[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

func (ec *EntityConfigDAO) GetUrlConfigById(id string) (urlConf *models.EntityUrlConfig, err error) {
	var urlConfList []*models.EntityUrlConfig
	err = ec.engine.SQL(`SELECT * FROM entity_url_config WHERE id = ?;`, id).Find(&urlConfList)
	if err != nil {
		ec.log.Error("unable to get misc configuration from table", "GetUrlConfigById", err)
	}
	if len(urlConfList) > 0 {
		urlConfList[0].Password = ""
		return urlConfList[0], nil
	}
	err = errors.New("invalid Id")
	return nil, err
}

func (ec *EntityConfigDAO) GetUrlConfigCountByProfileAndURL(profile, ip string) (count int64, err error) {
	urlConfCount := &models.EntityUrlConfig{
		Profile: profile,
		Url:     ip,
	}
	count, err = ec.engine.Table("entity_url_config").Count(urlConfCount)
	if err != nil {
		ec.log.Error("unable to get misc configuration from table", "GetUrlConfigCountByProfileAndURL", err)
	}
	return
}

func (ec *EntityConfigDAO) GetUrlConfigCountByProfileAndURLwithId(profile, ip, id string) (count int64, err error) {
	urlConfCount := &models.EntityUrlConfig{
		Profile: profile,
		Url:     ip,
	}
	count, err = ec.engine.Table("entity_url_config").Where("id <> ?", id).Count(urlConfCount)
	if err != nil {
		ec.log.Error("unable to get misc configuration from table", "GetUrlConfigCountByProfileAndURL", err)
	}
	return
}

func (ec *EntityConfigDAO) GetAllUrlConfigsURLForProfile(profile string) (urls []string, err error) {
	err = ec.engine.SQL(`SELECT url FROM entity_url_config WHERE profile = ?;`, profile).Find(&urls)
	if err != nil {
		ec.log.Error("unable to get misc configurations from table", "GetAllUrlConfigsURLForProfile", err)
	}
	return
}

func (ec *EntityConfigDAO) InsertConfig(urlConf models.EntityUrlConfig) (err error) {
	_, err = ec.engine.Insert(urlConf)
	if err != nil {
		ec.log.Error("unable to insert misc configuration", "InsertConfig", err)
	}
	return
}

func (ec *EntityConfigDAO) UpdateUrlConfig(urlConf models.EntityUrlConfig) (err error) {
	// _, err = ec.engine.Where("id=?", urlConf.Id).Update(urlConf)
	_, err = ec.engine.Exec(`UPDATE entity_url_config
                                SET sensor_name        = ?,
                                    profile            = ?,
                                    url                = ?,
                                    is_tls_verified    = ?,
                                    frequency          = ?,
                                    username           = ?,
                                    password           = ?,
                                    web_whitelist_status = ?,
									service_name       = ?,
									http_method        = ?,
									request_body       = ?,
									content_type       = ?,
									frequency_string   = ?,
									connection_timeout = ?
                              WHERE id                 = ?;`,

		urlConf.SensorName,
		urlConf.Profile,
		urlConf.Url,
		urlConf.IsTlsVerified,
		urlConf.Frequency,
		urlConf.Username,
		urlConf.Password,
		urlConf.WebWhitelistStatus,
		urlConf.ServiceName,
		urlConf.HttpMethod,
		urlConf.RequestBody,
		urlConf.ContentType,
		urlConf.FrequencyString,
		urlConf.ConnectionTimeout,
		urlConf.Id,
	)
	if err != nil {
		ec.log.Error("unable to update misc configuration", "UpdateUrlConfig", err)
	}
	return
}

func (ec *EntityConfigDAO) DeleteUrlConfig(id string) (err error) {
	urlConf := models.EntityUrlConfig{
		Id: id,
	}
	_, err = ec.engine.Delete(urlConf)
	if err != nil {
		ec.log.Error("unable to delete misc configuration", "DeleteUrlConfig", err)
	}
	return
}

func (ec *EntityConfigDAO) ImportUrlConfig(urlConfigs []models.EntityUrlConfig) (err error) {
	batchSize := 50
	for i := 0; i < len(urlConfigs); i += batchSize {
		end := i + batchSize
		if end > len(urlConfigs) {
			end = len(urlConfigs)
		}

		batch := urlConfigs[i:end]
		_, err = ec.engine.Insert(&batch)
		if err != nil {
			ec.log.Error("unable to insert into url configuration table", "ImportUrlConfig", err)
			return
		}
	}
	return
}
