package servicedef

import (
	"context"
	"crypto/tls"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/entityConfigs"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/olivere/elastic/v7"
)

type serviceDefImpl struct {
	esClient *elastic.Client
	log      log.Logger
	ds       models.DataSource
}

type ServiceDefProvision interface {
	GetallServiceDefs() ([]models.ServiceDefinitions, error)
	GetServiceDef(id string) (models.ServiceDefinitions, error)
	UpdateServiceDef(sevDef models.ServiceDefinitions, id string) (models.ServiceDefinitions, error)
	DeleteServiceDef(id string) (string, error)
	AddNewServiceDef(sevDef models.ServiceDefinitions) (string, error)
	ImportServiceDefs(sevDefs []models.ServiceDefPg) (resp string, err error)
	SaveAndRefreshBin() (err error)
}

// type ServiceDefProvisionPG interface {
// 	// todo: bring all pg changes to this interface
// 	// GetallServiceDefs() ([]models.ServiceDefinitions, error)
// 	// GetServiceDef(id string) (models.ServiceDefinitions, error)
// 	// UpdateServiceDef(sevDef models.ServiceDefinitions, id string) (models.ServiceDefinitions, error)
// 	// DeleteServiceDef(id string) (string, error)
// 	// AddNewServiceDef(sevDef models.ServiceDefinitions) (string, error)
// 	SaveAndRefreshBin()
// }

var NewServiceDef = func(ds models.DataSource) ServiceDefProvision {
	return &serviceDefImpl{
		log: log.New("service-definition"),
		ds:  ds,
	}
}

// var NewServiceDefPG = func() ServiceDefProvisionPG {
// 	return &serviceDefImpl{
// 		log: log.New("service-definition"),
// 	}
// }

func (sd *serviceDefImpl) GetallServiceDefs() (sevDefArr []models.ServiceDefinitions, err error) {
	if !postgresFlag {

		var sevDefArrEs []models.ServiceDefinitions
		time.Sleep(1 * time.Second)
		sd.esClient = sd.getElasticClient()

		searchResult, err := sd.esClient.
			Search().
			Size(100).
			Index("service_definitions").
			Do(context.Background())
		if err != nil {
			sd.log.Error(fmt.Sprint(err))
		}

		if searchResult.TotalHits() > 0 {
			for _, hit := range searchResult.Hits.Hits {
				var srvDef models.ServiceDefinitions
				err := json.Unmarshal(hit.Source, &srvDef)
				if err != nil {
					// Deserialization failed
					sd.log.Error(fmt.Sprint(err))
				}
				sevDefArrEs = append(sevDefArrEs, srvDef)
			}
		} else {
			return nil, nil
		}
		sevDefArr = sevDefArrEs
		// return sevDefArr, nil
	} else {

		var sevDefArrPg []models.ServiceDefPg
		var rawSql = `SELECT id, seq, service, community, geolat, geolon, pattern, subnets, team_id, context FROM service_definitions ORDER BY service;`
		err = x.SQL(rawSql).Find(&sevDefArrPg)

		if err != nil {
			sd.log.Error("unable to get service definitions from table", "GetServDefConfigPg", err)
			return
		}

		var serviceDef []models.ServiceDefinitions

		for _, o := range sevDefArrPg {
			// fmt.Println("Sf: ", o)
			var subnetsArray []string
			subnetsArray = append(subnetsArray, o.Subnets)

			obj := models.ServiceDefinitions{
				Id:        o.Id,
				Seq:       o.Seq,
				Service:   o.Service,
				Community: o.Community,
				Geolat:    o.Geolat,
				Geolon:    o.Geolon,
				Pattern:   o.Pattern,
				Subnets:   subnetsArray,
				TeamId:    o.TeamId,
				Context:   o.Context,
			}
			serviceDef = append(serviceDef, obj)
		}
		sevDefArr = serviceDef
	}
	return sevDefArr, nil
}

func (sd *serviceDefImpl) GetServiceDef(id string) (srvDef models.ServiceDefinitions, err error) {
	if !postgresFlag {

		sd.esClient = sd.getElasticClient()

		searchResult, err := sd.esClient.Get().
			Index("service_definitions").
			Id(id).
			Do(context.Background())

		if err != nil {
			sd.log.Error(fmt.Sprint(err))
			// return
		}

		var temp models.ServiceDefinitions
		err = json.Unmarshal(searchResult.Source, &temp)
		if err != nil {
			panic(err)
		}
		// fmt.Println("Service def by Id: ", srvDef)
		srvDef = temp

	} else {

		var sevDefPg []models.ServiceDefPg
		var rawSql = `SELECT id, seq, service, community, geolat, geolon, pattern, subnets, team_id, context FROM service_definitions WHERE id = $1;`
		err = x.SQL(rawSql, id).Find(&sevDefPg)

		if err != nil {
			sd.log.Error("unable to get service definitions with id from table", "GetServDefConfigPg", err)
			return
		}

		var serviceDef models.ServiceDefinitions
		if len(sevDefPg) > 0 {
			var o = sevDefPg[0]
			// var subnetsArray []string
			// subnetsArray = append(subnetsArray, o.Subnets)
			serviceDef.Id = o.Id
			serviceDef.Seq = o.Seq
			serviceDef.Service = o.Service
			serviceDef.Community = o.Community
			serviceDef.Geolat = o.Geolat
			serviceDef.Geolon = o.Geolon
			serviceDef.Pattern = o.Pattern
			if o.Subnets != "" {
				serviceDef.Subnets = strings.Split(o.Subnets, ",")
			}
			serviceDef.TeamId = o.TeamId
			serviceDef.Context = o.Context

		}
		srvDef = serviceDef

	}
	return
}

func (sd *serviceDefImpl) AddNewServiceDef(srvDef models.ServiceDefinitions) (id string, err error) {
	sdArr, err := sd.GetallServiceDefs()
	if err != nil {
		sd.log.Error(fmt.Sprint(err))
		return
	}
	for _, conf := range sdArr {
		if srvDef.Service == conf.Service {
			err = errors.New("service/group already exists")
			sd.log.Error("unable to add new service/group configuration", "", err)
			id = "service/group already exists"
			return
		}
	}
	srvDef.Id = uuid.New().String()
	// fmt.Println("New serv: ", srvDef)
	if !postgresFlag {
		seqLcl := addServiceDefToTable(srvDef.Id)
		sd.esClient = sd.getElasticClient()
		sd.createIndexIfnotExists(sd.esClient)

		seqES := getSequece(sd.esClient)
		if seqES > 1899 && seqLcl > 1899 {
			id = "Service Definitions limit Exceeded"
			return
		}
		if seqLcl > seqES {
			srvDef.Seq = seqLcl
		} else {
			srvDef.Seq = seqES
			if seqLcl < seqES {
				rem := seqES - seqLcl
				for i := 0; i < int(rem); i++ {
					addServiceDefToTable("Unknown")
				}
			}
		}

		_, err := sd.esClient.Index().
			Index("service_definitions").
			Id(srvDef.Id).
			BodyJson(srvDef).
			Do(context.Background())
		if err != nil {
			sd.log.Error(fmt.Sprint(err))
			// return
		} else {
			id = srvDef.Id
			go sd.face_refresh(id, srvDef.Seq, "AddNewServiceDef", setting.PlatformUrl)
		}

		// id = srvDef.Id
		// if resp.Result == "created" {
		// 	go sd.face_refresh(id, srvDef.Seq, "AddNewServiceDef", setting.PlatformUrl)
		// }
	} else {
		id = srvDef.Id

		// srvDef.Subnets = strings.Join(srvDef.Subnets, ",")
		_, err1 := x.Exec(`INSERT INTO service_definitions
								(
									id,
									service,
									community,
									geolat,
									geolon,
									pattern,
									subnets,
									team_id,
									context
								)
								VALUES  (?,?,?,?,?,?,?,?,?);`,
			srvDef.Id,
			srvDef.Service,
			srvDef.Community,
			srvDef.Geolat,
			srvDef.Geolon,
			srvDef.Pattern,
			strings.Join(srvDef.Subnets, ","),
			srvDef.TeamId,
			srvDef.Context,
		)

		// var rawSql = `UPDATE service_definitions SET service = $2, community = $3, geolat = $4, geolon = $5, pattern = $6, subnets = $7 WHERE id = $8;`
		// _, err1 := x.Exec(rawSql,
		// 	srvDef.Service,
		// 	srvDef.Community,
		// 	srvDef.GeoLat,
		// 	srvDef.GeoLon,
		// 	srvDef.Pattern,
		// 	subnetsCsv,
		// 	id,
		// )
		if err1 != nil {
			sd.log.Error("unable to add service definitions configuration postgres table", "AddNewServiceDef", err1)
			return
		}
		// newsevDef, err1 = sd.GetServiceDef(id)
		// if err1 != nil {
		// 	go sd.face_refresh(id, srvDef.Seq, "AddNewServiceDef", setting.PlatformUrl)
		// }

		srvDef, err1 = sd.GetServiceDef(id)
		if err1 != nil {
			sd.log.Error("unable to get service definitions configuration", "AddNewServiceDef", err1)
			return
		}

		sd.esClient = sd.getElasticClient()
		sd.createIndexIfnotExists(sd.esClient)
		_, err := sd.esClient.Index().
			Index("service_definitions").
			Id(srvDef.Id).
			BodyJson(srvDef).
			Do(context.Background())
		if err != nil {
			sd.log.Error(fmt.Sprint(err))
			// return
		} else {
			go sd.face_refresh(id, srvDef.Seq, "AddNewServiceDef", setting.PlatformUrl)

		}
		// if resp.Result == "created" {
		// 	go sd.face_refresh(id, srvDef.Seq, "AddNewServiceDef", setting.PlatformUrl)
		// }

		go func() {
			err1 := sd.SaveAndRefreshBin()
			if err1 != nil {
				sd.log.Error("AddNewServiceDef: saveAndRefreshBin", "Unable to update or send bin file", err1)
			}
		}()
	}

	// id = srvDef.Id
	// res, err := UpdateServiceDef(srvDef, id)
	// go sd.face_refresh(id, 0, "AddNewServiceDef", setting.PlatformUrl)

	return
}

func (sd *serviceDefImpl) UpdateServiceDef(srvDef models.ServiceDefinitions, id string) (newsevDef models.ServiceDefinitions, err error) {
	sdArr, err := sd.GetallServiceDefs()
	if err != nil {
		sd.log.Error(fmt.Sprint(err))
		// return
	}
	for _, conf := range sdArr {
		if srvDef.Service == conf.Service && srvDef.Id != conf.Id {
			err = errors.New("service/group already exists")
			sd.log.Error("unable to update service/group configuration", "", err)
			// return
		}
	}
	if !postgresFlag {

		sd.esClient = sd.getElasticClient()

		_, err := sd.esClient.
			Update().
			Index("service_definitions").
			Id(id).
			Doc(srvDef).
			Do(context.Background())

		if err != nil {
			sd.log.Error(fmt.Sprint(err))
			// return
		} else {
			go sd.face_refresh(id, srvDef.Seq, "UpdateServiceDef", setting.PlatformUrl)
		}
		// newsevDef, err = sd.GetServiceDef(id)

		// if resp.Result == "updated" {
		// 	go sd.face_refresh(id, srvDef.Seq, "UpdateServiceDef", setting.PlatformUrl)
		// }
	} else {
		subnetsCsv := strings.Join(srvDef.Subnets, ",")
		var rawSql = `UPDATE service_definitions SET service = $1, community = $2, geolat = $3, geolon = $4, pattern = $5, subnets = $6, team_id = $7 , context = $8 WHERE id = $9;`
		_, err1 := x.Exec(rawSql,
			srvDef.Service,
			srvDef.Community,
			srvDef.Geolat,
			srvDef.Geolon,
			srvDef.Pattern,
			subnetsCsv,
			srvDef.TeamId,
			srvDef.Context,
			id,
		)
		if err1 != nil {
			sd.log.Error("unable to update service definitions configuration postgres table", "UpdateServiceDef", err1)
			return
		}
		newsevDef, err = sd.GetServiceDef(id)
		if err != nil {
			sd.log.Error(fmt.Sprint(err))
		}

		sd.esClient = sd.getElasticClient()
		_, err := sd.esClient.
			Update().
			Index("service_definitions").
			Id(id).
			Doc(newsevDef).
			Do(context.Background())

		if err != nil {
			sd.log.Error(fmt.Sprint(err))
			// return
		} else {
			go sd.face_refresh(id, srvDef.Seq, "UpdateServiceDef", setting.PlatformUrl)
		}
		// if resp.Result == "updated" {
		// 	go sd.face_refresh(id, srvDef.Seq, "UpdateServiceDef", setting.PlatformUrl)
		// }

		// if err1 != nil {
		// 	go sd.face_refresh(id, srvDef.Seq, "UpdateServiceDef", setting.PlatformUrl)
		// }
		go func() {
			err1 := sd.SaveAndRefreshBin()
			if err1 != nil {
				sd.log.Error("UpdateServiceDef: saveAndRefreshBin", "Unable to update or send bin file", err1)
			}
		}()
	}
	return
}

func (sd *serviceDefImpl) DeleteServiceDef(id string) (res string, err error) {
	if !postgresFlag {

		sd.esClient = sd.getElasticClient()

		q := elastic.NewTermQuery("_id", id)

		_, err := sd.esClient.
			DeleteByQuery().
			Index("service_definitions").
			Query(q).
			Do(context.TODO())
		if err != nil {
			return "", err
		} else {
			go sd.face_refresh(id, 0, "DeleteServiceDef", setting.PlatformUrl)
		}

		// if len(resp.Failures) == 0 {
		// 	go sd.face_refresh(id, 0, "DeleteServiceDef", setting.PlatformUrl)
		// }
	} else {
		_, err := x.Exec("DELETE FROM service_definitions WHERE id = ?;", id)
		if err != nil {
			sd.log.Error("unable to delete service definitions configuration", "DeleteServiceDef", err)
			return "", err
		}

		sd.esClient = sd.getElasticClient()
		q := elastic.NewTermQuery("_id", id)
		_, err = sd.esClient.
			DeleteByQuery().
			Index("service_definitions").
			Query(q).
			Do(context.TODO())
		if err != nil {
			return "", err
		} else {
			go sd.face_refresh(id, 0, "DeleteServiceDef", setting.PlatformUrl)
		}
		// if len(resp.Failures) == 0 {
		// 	go sd.face_refresh(id, 0, "DeleteServiceDef", setting.PlatformUrl)
		// }

		go func() {
			err1 := sd.SaveAndRefreshBin()
			if err1 != nil {
				sd.log.Error("DeleteServiceDef: saveAndRefreshBin", "Unable to update or send bin file", err1)
			}
		}()
		return "", err
	}
	return "", nil
}

/* testcase
test1,url,1,1,pattern,"1.1.1.1",0
test2,url,1,1,pattern,"1.1.1.1/1",0
test3,url,1,1,pattern,"1.1.1.1/1:[1-2]",0
test4,url,1,1,pattern,"1.1.1.1/1:[1-4294967295]",0
test5,url,1,1,pattern,"1.1.1.1/1:[0-2]",0
test6,url,1,1,pattern,"1.1.1.1/1:[1-0]",0
test7,url,1,1,pattern,"1.1.1.1/1:[4294967295-4294967296]",0
test3,url,1,1,pattern,"1.1.1.1/1:[4294967295-4294967296]",0

todo: import completed in postgres, but error in elastic. revert changes in postgres.
*/

func (sd *serviceDefImpl) ImportServiceDefs(sevDefs []models.ServiceDefPg) (resp string, err error) {
	// fmt.Println("sevDefs", sevDefs)
	bulkInsert := false
	serviceNamesExist := make(map[string]bool)
	serviceNamesNew := make(map[string]bool)
	if len(sevDefs) <= 0 {
		err = errors.New("nil entry")
		sd.log.Error("unable to import new service/group configuration", "", err)
		resp = "Error: nil entry"
		return
	}
	sdArr, err := sd.GetallServiceDefs()
	if err != nil {
		sd.log.Error(fmt.Sprint(err))
		resp = "Error: Unable to Import Service Definitions, 1"
		return
	}

	for _, conf := range sdArr {
		serviceNamesExist[conf.Service] = true
	}

	for i := range sevDefs {
		if sevDefs[i].Service == "" {
			err = errors.New("nil service name on " + strconv.Itoa(i))
			sd.log.Error("unable to add new service/group configuration", "", err)
			resp = "nil service/group name on " + strconv.Itoa(i)
			return
		}
		if serviceNamesExist[sevDefs[i].Service] {
			err = errors.New("service/group already exists")
			sd.log.Error("unable to add new service/group configuration", "", err)
			resp = "service/group already exists " + sevDefs[i].Service
			return
		}
		if serviceNamesNew[sevDefs[i].Service] {
			err = errors.New("duplicate service/group")
			sd.log.Error("unable to add new service/group configuration", "", err)
			resp = "duplicate service/group: " + sevDefs[i].Service
			return
		}
		serviceNamesNew[sevDefs[i].Service] = true
		sevDefs[i].Id = uuid.New().String()
		if valid, err1 := validateServiceDef(sevDefs[i]); !valid {
			resp = "Error: Unable to Import Service Definitions: " + sevDefs[i].Service + ", " + err1.Error()
			return resp, err1
		}
	}
	// fmt.Println("sevDefs0m, ", sevDefs)

	sd.esClient = sd.getElasticClient()
	sd.createIndexIfnotExists(sd.esClient)

	for i := range sevDefs {
		// fmt.Println("sevDefs[i].Id", sevDefs[i].Id)
		if !postgresFlag {
			seqLcl := addServiceDefToTable(sevDefs[i].Id)
			seqES := getSequece(sd.esClient)
			if seqES > 1899 && seqLcl > 1899 {
				err = errors.New("service definitions limit Exceeded")
				sd.log.Error(err.Error())
				resp = "Service Definitions limit Exceeded"
				return
			}

			if seqLcl > seqES {
				sevDefs[i].Seq = seqLcl
			} else {
				sevDefs[i].Seq = seqES
				if seqLcl < seqES {
					rem := seqES - seqLcl
					for i := 0; i < int(rem); i++ {
						addServiceDefToTable("Unknown")
					}
				}
			}

			// esResp, err := sd.esClient.Index().
			_, err = sd.esClient.Index().
				Index("service_definitions").
				Id(sevDefs[i].Id).
				BodyJson(sevDefs[i]).
				Do(context.Background())
			if err != nil {
				err = errors.New("2, Unable to Import service_definitions: " + err.Error())
				sd.log.Error(err.Error())
				resp = "Error: Unable to Import Service Definitions, 2"
				return
			}
			// if esResp.Result == "created" {
			// 	go sd.face_refresh(sevDefs[i].Id, sevDefs[i].Seq, "ImportServiceDefs", setting.PlatformUrl)
			// }

		} else {
			if !bulkInsert {
				batchSize := 50
				for i := 0; i < len(sevDefs); i += batchSize {
					end := i + batchSize
					if end > len(sevDefs) {
						end = len(sevDefs)
					}

					batch := sevDefs[i:end]
					_, err = x.
						Table("service_definitions").
						Cols("id", "service", "community", "geolat", "geolon", "pattern", "subnets", "team_id", "context").
						Insert(&batch)
					if err != nil {
						err = errors.New("3, Unable to Import service_definitions: " + err.Error())
						sd.log.Error(err.Error())
						resp = "Error: Unable to Import Service Definitions, 3"
						return
					}
				}
				for j := range sevDefs {
					var srvDefLcl models.ServiceDefinitions
					res, err := x.Select("seq, id").
						Table("service_definitions").
						Where("id = ?", sevDefs[j].Id).
						Get(&srvDefLcl)
					if err != nil {
						err = errors.New("5, Unable to Import service_definitions: " + err.Error())
						sd.log.Error(err.Error())
						resp = "Error: Unable to Import Service Definitions, 5"
					}
					// fmt.Println("srvDefLcl", srvDefLcl)
					if res && srvDefLcl.Id == sevDefs[j].Id {
						sevDefs[j].Seq = srvDefLcl.Seq
					}
				}

				// fmt.Println("sevDefs[i]", sevDefs[i])
				// fmt.Println("sevDefs[i]", sevDefs[i].Seq)
				// resp, err := sd.esClient.Index().
				var subnets []string
				if sevDefs[i].Subnets != "" {
					subnets = append(subnets, strings.Split(sevDefs[i].Subnets, ",")...)
				}
				srvDefIndex := models.ServiceDefinitions{
					Id:        sevDefs[i].Id,
					Seq:       sevDefs[i].Seq,
					Service:   sevDefs[i].Service,
					Community: sevDefs[i].Community,
					Geolat:    sevDefs[i].Geolat,
					Geolon:    sevDefs[i].Geolon,
					Pattern:   sevDefs[i].Pattern,
					Subnets:   subnets,
					TeamId:    sevDefs[i].TeamId,
					Context:   sevDefs[i].Context,
				}

				_, err = sd.esClient.Index().
					Index("service_definitions").
					Id(sevDefs[i].Id).
					BodyJson(srvDefIndex).
					Do(context.Background())
				if err != nil {
					sd.log.Error("4, Unable to Import service_definitions: " + err.Error())
					resp = "Unable to Import service_definitions"
					return
				}
				// if resp.Result == "created" {
				// 	go sd.face_refresh(sevDefs[i].Id, sevDefs[i].Seq, "AddNewServiceDef", setting.PlatformUrl)
				// }

				bulkInsert = true
			} else {

				var subnets []string
				if sevDefs[i].Subnets != "" {
					subnets = append(subnets, strings.Split(sevDefs[i].Subnets, ",")...)
				}
				srvDefIndex := models.ServiceDefinitions{
					Id:        sevDefs[i].Id,
					Seq:       sevDefs[i].Seq,
					Service:   sevDefs[i].Service,
					Community: sevDefs[i].Community,
					Geolat:    sevDefs[i].Geolat,
					Geolon:    sevDefs[i].Geolon,
					Pattern:   sevDefs[i].Pattern,
					Subnets:   subnets,
					TeamId:    sevDefs[i].TeamId,
					Context:   sevDefs[i].Context,
				}
				// resp, err := sd.esClient.Index().
				_, err = sd.esClient.Index().
					Index("service_definitions").
					Id(sevDefs[i].Id).
					BodyJson(srvDefIndex).
					Do(context.Background())
				if err != nil {
					sd.log.Error("6, Unable to Import service_definitions: " + err.Error())
					resp = "Unable to Import service_definitions"
					return
				}
				// if resp.Result == "created" {
				// 	go sd.face_refresh(srvDef.Id, srvDef.Seq, "AddNewServiceDef", setting.PlatformUrl)
				// }
			}

		}
	}
	go sd.face_refresh_import("ImportServiceDefs", setting.PlatformUrl)

	go func() {
		err1 := sd.SaveAndRefreshBin()
		if err1 != nil {
			sd.log.Error("AddNewServiceDef: saveAndRefreshBin", "Unable to update or send bin file", err1)
		}
	}()
	return
}

func validateServiceDef(srvDef models.ServiceDefPg) (valid bool, err error) {
	// fmt.Println("validateServiceDef ", srvDef)
	if strings.TrimSpace(srvDef.Service) == "" {
		return false, errors.New("invalid Service/Group")
	}
	if strings.TrimSpace(srvDef.Subnets) != "" {
		subnets := strings.Split(srvDef.Subnets, ",")
		for i := range subnets {
			valid = validateSubnet(subnets[i])
			if !valid {
				return valid, errors.New("invalid subnet:" + subnets[i])
			}
		}
	}

	return
}

func validateSubnet(subnet string) (valid bool) {
	subnet = strings.TrimSpace(subnet)
	if strings.ContainsAny(subnet, "/") {
		combo := strings.Split(subnet, "/")
		if len(combo) > 2 {
			return false
		}
		if strings.ContainsAny(combo[1], ":") {
			combo2 := strings.Split(combo[1], ":")
			if len(combo2) > 2 {
				return false
			}
			// fmt.Println("validateSubnetType(combo2[0])", combo2[1], validatePort(combo2[1]))
			return validateIP(combo[0]) && validatePort(combo2[1]) && validateSubnetType(combo2[0])
		} else {
			return validateIP(combo[0]) && validateSubnetType(combo[1])
		}
	} else {
		if strings.ContainsAny(subnet, ":[") {
			combo3 := strings.Split(subnet, ":[")
			if len(combo3) > 2 {
				return false
			}
			return validateIP(combo3[0]) && validatePort("["+combo3[1])
		} else {
			if strings.ContainsAny(subnet, ":") {
				combo4 := strings.Split(subnet, ":")
				if len(combo4) == 2 {
					return validateIP(combo4[0]) && validatePort(combo4[1])
				}
			}
			return validateIP(subnet)
		}
	}
}

func validateSubnetType(subnet string) (valid bool) {
	if _, err := strconv.Atoi(subnet); err == nil {
		return true
	}
	return
}

func validateIP(ip string) (valid bool) {
	return net.ParseIP(ip) != nil
}

func validatePort(port string) (valid bool) {
	if strings.HasPrefix(port, "[") && strings.HasSuffix(port, "]") {
		ports := strings.Split(strings.TrimSuffix(strings.TrimPrefix(port, "["), "]"), "-")
		if len(ports) > 2 {
			return
		}
		if len(ports) == 1 {
			iport, err := strconv.Atoi(ports[0])
			if err != nil {
				return
			}
			if iport >= 1 && iport <= 4294967295 {
				return true
			}
			return
		}
		min, err := strconv.Atoi(ports[0])
		if err != nil {
			return
		}
		max, err := strconv.Atoi(ports[1])
		if err != nil {
			return
		}
		if min == 0 && max == 0 {
			return
		}
		if min >= 1 && max <= 4294967295 {
			if max >= 1 && min <= 4294967295 {
				return true
			}
		}
		return
	} else {
		iport, err := strconv.Atoi(port)
		if err != nil {
			return
		}
		if iport >= 1 && iport <= 4294967295 {
			return true
		}
	}
	return
}

func (sd *serviceDefImpl) getElasticClient() *elastic.Client {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	ds := sd.ds
	client, err := elastic.NewClient(elastic.SetURL(ds.Url),
		elastic.SetSniff(false),
		elastic.SetHealthcheck(false),
		elastic.SetBasicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword()))

	if err != nil {
		sd.log.Error("elasticsearch init failed: %v\n", err)
	}
	return client
}

func (sd *serviceDefImpl) createIndexIfnotExists(client *elastic.Client) {
	defer func() {
		if rec := recover(); rec != nil {
			sd.log.Error("service_definitions: elastic connection refused", ":", rec)
		}
	}()

	exists, err := client.IndexExists("service_definitions").Do(context.Background())
	if err != nil {
		sd.log.Error(fmt.Sprint(err))
		panic(err)
	}
	if !exists {
		createIndex, err := client.CreateIndex("service_definitions").Do(context.Background())

		if err != nil {
			sd.log.Error(fmt.Sprint(err))
			panic(err)
		}
		if !createIndex.Acknowledged {
			sd.log.Error("createIndex service_definitions Not acknowledged")
		}
	}
}

func getSequece(esClient *elastic.Client) int64 {
	searchResult, err := elastic.
		NewCountService(esClient).
		Index("service_definitions").
		Do(context.Background())
	if err != nil {
		panic(err)
	}
	return searchResult + 1
}

func (sd *serviceDefImpl) SaveAndRefreshBin() (err error) {
	serviceDefinitions, err := sd.GetallServiceDefs()
	if err != nil {
		return
	}

	var serviceDefPg []*models.ServiceDefPg
	for _, config := range serviceDefinitions {
		srvDef := models.ServiceDefPg{
			Id:        config.Id,
			Seq:       config.Seq,
			Service:   config.Service,
			Community: config.Community,
			Geolat:    config.Geolat,
			Geolon:    config.Geolon,
			Pattern:   config.Pattern,
			Subnets:   strings.Join(config.Subnets, ","),
			TeamId:    config.TeamId,
			Context:   config.Context,
		}
		serviceDefPg = append(serviceDefPg, &srvDef)
	}

	fName := entityConfigs.Ecs.Cfg.DataPath + "/" + "thdata_service_definition.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writing headers
	v := reflect.ValueOf(models.ServiceDefPg{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(serviceDefPg) <= 0 {
		writer.Flush()
		return
	}
	// writing columns
	for _, host := range serviceDefPg {
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int64 {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int64)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Float64 {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(float64)))
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	return
}
