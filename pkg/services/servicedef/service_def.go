package servicedef

import (
	"github.com/grafana/grafana/pkg/infra/log"
	"github.com/grafana/grafana/pkg/registry"
	"github.com/grafana/grafana/pkg/services/sqlstore"
	"xorm.io/xorm"
)

var x *xorm.Engine

func init() {
	registry.RegisterService(&serviceDefImpl{})
}

func (sd *serviceDefImpl) Init() error {
	sd.log = log.New("service definitions")
	x = sqlstore.GetEngine()
	setDatabaseVar()
	createServiceDefTableIfNotExists()
	updateBinFile()

	// createServiceDefTableIfNotExistsElasticCompatible()
	// sd.esClient = sd.getElasticClient()
	// if sd.esClient != nil {
	// 	sd.createIndexIfnotExists(sd.esClient)
	// }
	return nil
}
