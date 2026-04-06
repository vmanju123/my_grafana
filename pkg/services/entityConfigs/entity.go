package entityConfigs

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/grafana/grafana/pkg/models"
	"github.com/olivere/elastic/v7"
)

func GetAllEntities(ds models.DataSource) (entities models.EntityList) {
	sensorNames := GetSensorNames(ds)
	var entitiesList []models.Entity
	entitiesList = append(entitiesList,
		models.Entity{
			DisplayName: "Host",
			SensorNames: GetHostSensorNames(sensorNames),
		},
		models.Entity{
			DisplayName: "SNMP",
			SensorNames: GetSnmpSensorNames(sensorNames),
		},
		models.Entity{
			DisplayName: "SMTP",
		},
		models.Entity{
			DisplayName: "Discovery",
			SensorNames: GetDiscoverySensorNames(sensorNames),
		},
		models.Entity{
			DisplayName: "Misc",
			SensorNames: GetDiscoverySensorNames(sensorNames),
		})
	entities.Entities = entitiesList
	return entities
}

func GetHostSensorNames(sensorNamesList []string) (sensorNames []string) {
	for _, sensorName := range sensorNamesList {
		vals := strings.Split(sensorName, "-")
		if (vals[len(vals)-1]) == "LOG" {
			sensorName = strings.Join(vals[:len(vals)-1], "-")
			sensorNames = append(sensorNames, sensorName)
		}
	}
	return
}

func GetSnmpSensorNames(sensorNamesList []string) (sensorNames []string) {
	for _, sensorName := range sensorNamesList {
		vals := strings.Split(sensorName, "-")
		if (vals[len(vals)-1]) == "SNMP" {
			sensorName = strings.Join(vals[:len(vals)-1], "-")
			sensorNames = append(sensorNames, sensorName)
		}
	}
	return
}

func GetDiscoverySensorNames(sensorNamesList []string) (sensorNames []string) {
	for _, sensorName := range sensorNamesList {
		vals := strings.Split(sensorName, "-")
		if (vals[len(vals)-1]) == "SNMP" || (vals[len(vals)-1]) == "LOG" {
			sensorName = strings.Join(vals[:len(vals)-2], "-") + "-" + vals[len(vals)-1] + "-" + vals[len(vals)-2]
			sensorNames = append(sensorNames, sensorName)
		}
	}
	sensorNames = removeDuplicateStr(sensorNames)
	return
}

func removeDuplicateStr(strSlice []string) []string {
	allKeys := make(map[string]bool)
	list := []string{}
	for _, item := range strSlice {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}

func GetSensorNames(ds models.DataSource) []string {
	client := getElasticClient(ds)
	sensorNames, err := getAllSensorDetailsFromElastic(client)
	if err != nil {
		return []string{}
	}
	return sensorNames
}

func getElasticClient(ds models.DataSource) *elastic.Client {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	client, err := elastic.NewClient(elastic.SetURL(ds.Url),
		elastic.SetSniff(false),
		elastic.SetHealthcheck(false),
		elastic.SetBasicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword()))
	if err != nil {
		fmt.Printf("elasticsearch init failed : %v\n", err)
		panic(err)
	}
	return client
}

func getAllSensorDetailsFromElastic(client *elastic.Client) (res []string, err error) {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

	type sensorDetails struct {
		name                  string
		sensorTypeDescription []string
	}
	sensorMap := make(map[float64]sensorDetails)

	sensor_machine_details, err := client.Search().
		Size(500).
		Index("sensor_machine_details").
		Do(context.Background())
	if err != nil {
		return nil, err
	}

	if sensor_machine_details.TotalHits() > 0 {
		for _, hit := range sensor_machine_details.Hits.Hits {
			tempJson := make(map[string]interface{})
			err := json.Unmarshal(hit.Source, &tempJson)
			if err != nil {
				// Deserialization failed
				fmt.Println(err)
				return nil, err
			}
			if val, ok := tempJson["sensorName"]; ok {
				// res = append(res, val.(string))
				sensorMap[tempJson["sensorId"].(float64)] = sensorDetails{
					name: val.(string),
				}
			}
		}
	} else {
		return nil, nil
	}

	sensor_details, err := client.Search().
		Size(500).
		Index("sensor_details").
		Do(context.Background())
	if err != nil {
		return nil, err
	}

	if sensor_details.TotalHits() > 0 {
		for _, hit := range sensor_details.Hits.Hits {
			tempJson := make(map[string]interface{})
			err := json.Unmarshal(hit.Source, &tempJson)
			if err != nil {
				// Deserialization failed
				fmt.Println(err)
				return nil, err
			}
			if val, ok := tempJson["sensorType"]; ok {
				// res = append(res, val.(string))
				sensorMap[tempJson["sensorId"].(float64)] = sensorDetails{
					name: sensorMap[tempJson["sensorId"].(float64)].name,
					sensorTypeDescription: append(
						sensorMap[tempJson["sensorId"].(float64)].sensorTypeDescription,
						GetsensorTypeDescription(val.(float64)),
					),
				}
			}
		}
	} else {
		return nil, nil
	}

	for id, val := range sensorMap {
		if val.name != "" && len(val.sensorTypeDescription) > 0 {
			for _, tdes := range val.sensorTypeDescription {
				res = append(res, val.name+"-"+fmt.Sprint(id)+"-"+tdes)
			}
		} else {
			res = append(res, val.name)
		}
	}
	sort.Strings(res)
	return res, nil
}

func GetsensorTypeDescription(val float64) string {
	switch val {
	case 1:
		return "PACKET"
	case 2:
		return "LOG"
	case 3:
		return "AGENT_PACKET"
	case 4:
		return "AGENT_LOG"
	case 5:
		return "FLOW"
	case 6:
		return "SNMP"
	}
	return ""
}
