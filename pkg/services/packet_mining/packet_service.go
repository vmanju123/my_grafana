package packet_mining

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/models"
	"github.com/olivere/elastic/v7"
)

type packetMiningImpl struct {
	esClient *elastic.Client
	log      log.Logger
	ds       models.DataSource
}

type PacketMiningProvision interface {
	GetallSensorDetails() ([]*models.PacketDetails, error)
	GetPcapFile(rawQuery string, platformUrl string) (resp *http.Response)
}

var NewPacketDetails = func(ds models.DataSource) PacketMiningProvision {
	return &packetMiningImpl{
		log: log.New("packet-mining"),
		ds:  ds,
	}
}

func (pkt *packetMiningImpl) getElasticClient() *elastic.Client {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	ds := pkt.ds
	client, err := elastic.NewClient(elastic.SetURL(ds.Url),
		elastic.SetSniff(false),
		elastic.SetHealthcheck(false),
		elastic.SetBasicAuth(ds.BasicAuthUser, ds.DecryptedBasicAuthPassword()))

	if err != nil {
		pkt.log.Error("elasticsearch init failed: %v\n", err)
	}
	return client
}

func (pkt *packetMiningImpl) GetallSensorDetails() (pckDetailsSli []*models.PacketDetails, err error) {
	pkt.esClient = pkt.getElasticClient()
	var pckDetails *models.PacketDetails

	searchResult, err := pkt.esClient.
		Search().
		Size(100).
		Index("sensor_machine_details").
		Do(context.Background())
	if err != nil {
		pkt.log.Error(fmt.Sprint(err))
	}

	if searchResult.TotalHits() > 0 {
		for _, hit := range searchResult.Hits.Hits {

			var sMchnDetails *models.SensorMachineDetails
			err := json.Unmarshal(hit.Source, &sMchnDetails)
			if err != nil {
				// Deserialization failed
				pkt.log.Error(fmt.Sprint(err))
			}
			infDetailsSlice, _ := pkt.getSensorInterfaceDetails(sMchnDetails.SensorId)
			pckDetails = &models.PacketDetails{
				SensorId:   sMchnDetails.MachineUuid,
				SensorName: sMchnDetails.SensorName,
				InfDetails: infDetailsSlice,
			}
			pckDetailsSli = append(pckDetailsSli, pckDetails)
		}
	} else {
		return nil, nil
	}
	return
}

func (pkt *packetMiningImpl) getSensorInterfaceDetails(SensorId int64) (InfDetailsSlice []*models.InterfaceDetails, err error) {
	termQuery := elastic.NewTermQuery("sensorId", SensorId)
	searchResult, err := pkt.esClient.
		Search().
		Size(100).
		Index("sensor_interface_details").
		Sort("sensorId", true).
		Query(termQuery).
		Do(context.Background())
	if err != nil {
		pkt.log.Error(fmt.Sprint(err))
	}
	if searchResult.TotalHits() > 0 {
		for _, hit := range searchResult.Hits.Hits {
			var sInfDetails *models.InterfaceDetails
			err := json.Unmarshal(hit.Source, &sInfDetails)
			if err != nil {
				pkt.log.Error(fmt.Sprint(err))
			}
			InfDetailsSlice = append(InfDetailsSlice, sInfDetails)
		}
	} else {
		return nil, nil
	}
	return
}

func (pkt *packetMiningImpl) GetPcapFile(rawQuery string, platformUrl string) (resp *http.Response) {
	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

	timeout := time.Duration(5) * time.Second
	transport := &http.Transport{
		ResponseHeaderTimeout: timeout,
		Dial: func(network, addr string) (net.Conn, error) {
			return net.DialTimeout(network, addr, timeout)
		},
		DisableKeepAlives: true,
	}
	client := &http.Client{
		Transport: transport,
	}

	req, _ := http.NewRequest("GET", platformUrl+"/face/open-packet-download", nil)
	if rawQuery[0:1] == "?" {
		rawQuery = rawQuery[1:]
	}
	req.URL.RawQuery = rawQuery

	startTimestr := req.URL.Query().Get("startTime")
	endTimestr := req.URL.Query().Get("endTime")

	duration := pkt.getDurationInNanoSeconds(startTimestr, endTimestr)
	params := req.URL.Query()
	params.Set("duration", duration)
	params.Del("endTime")
	req.URL.RawQuery = params.Encode()

	resp, err := client.Do(req)
	if err != nil {
		pkt.log.Error("Unable to get pcap file:", fmt.Sprintf("%v", err))
		return nil
	}
	return
}

func (pkt *packetMiningImpl) getDurationInNanoSeconds(startTimestr string, endTimestr string) string {
	startTimeInt, err := strconv.ParseInt(startTimestr, 10, 64)
	if err != nil {
		pkt.log.Error(fmt.Sprint(err))
	}
	startTime := time.Unix(0, startTimeInt)

	endTimeInt, err := strconv.ParseInt(endTimestr, 10, 64)
	if err != nil {
		pkt.log.Error(fmt.Sprint(err))
	}
	endTime := time.Unix(0, endTimeInt)

	diff := endTime.Sub(startTime)
	// fmt.Println(diff.Nanoseconds())
	// return strconv.Itoa(int(diff / time.Nanosecond))

	return strconv.Itoa(int(diff.Nanoseconds()))
}
