package servicedef

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/setting"
)

type ServiceDefinitions struct {
	Id        string
	Seq       int64
	Service   string
	Community string
	Geolat    int
	Geolon    int
	Pattern   string
	Subnets   string
}

type Hits struct {
	Total    TotalHits `json:"total"`
	MaxScore float64   `json:"max_score"`
	Hits     []Hit     `json:"hits"`
}

type TotalHits struct {
	Value    int    `json:"value"`
	Relation string `json:"relation"`
}

type Hit struct {
	Index  string      `json:"_index"`
	Type   string      `json:"_type"`
	ID     string      `json:"_id"`
	Score  float64     `json:"_score"`
	Source ServiceData `json:"_source"`
}

type ServiceData struct {
}

var postgresFlag bool

func setDatabaseVar() {
	// envValue := os.Getenv("POSTGRES_FLAG")
	// myBool, err := strconv.ParseBool(envValue)
	// if err != nil {
	// 	myBool = false
	// }
	// postgresFlag = myBool
	if setting.DbType == "postgres" {
		postgresFlag = true
	}
}

// func createServiceDefTableIfNotExistsElasticCompatible() {
// 	var columnName []string
// 	if setting.DbType == "postgres" {
// 		err1 := x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'service_definitions' AND column_name = 'community';").Find(&columnName)
// 		if err1 != nil {
// 			panic(err1)
// 		}
// 		if columnName == nil {
// 			a, err := x.Exec(`CREATE TABLE IF NOT EXISTS service_definitions
// 				(
// 					seq SERIAL  PRIMARY KEY,
// 					id  TEXT    NOT NULL
// 				);
//             `)
// 			if err != nil {
// 				fmt.Println("createServiceDefTableIfNotExistsElasticCompatible", a, err)
// 			}
// 		} else {
// 			a, err := x.Exec(`
// 			                BEGIN TRANSACTION;
//                             CREATE TABLE IF NOT EXISTS service_definitions_v1
//                             (
//                             	seq       BIGINT    NULL,
//                             	id        TEXT  NOT NULL,
//                             	service   TEXT,
//                             	community TEXT,
//                             	geolat    DOUBLE PRECISION,
//                             	geolon    DOUBLE PRECISION,
//                             	pattern   TEXT,
//                             	subnets   TEXT
//                             );
//                             INSERT INTO service_definitions_v1 SELECT * FROM service_definitions;
//                             DROP TABLE service_definitions;
//                             CREATE TABLE IF NOT EXISTS service_definitions
//                             (
//                             	seq SERIAL  PRIMARY KEY,
//                             	id  TEXT    NOT NULL
//                             );
//                             COMMIT;
//             `)
// 			if err != nil {
// 				fmt.Println("createServiceDefTableIfNotExistsElasticCompatible", a, err)
// 			}
// 		}
// 	} else {
// 		createServiceDefTableIfNotExists()
// 	}
// }

// todo: use uuid for id in postgres. CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
func createServiceDefTableIfNotExists() {
	var tableName []string
	// a, err := x.Exec("DROP TABLE IF EXISTS service_definitions")
	// fmt.Println(1, a, err)
	var err1 error
	if postgresFlag {
		err1 = x.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'service_definitions';").Find(&tableName)
	} else {
		err1 = x.SQL("SELECT name FROM sqlite_master WHERE type='table' AND name = 'service_definitions'").Find(&tableName)
	}
	if err1 != nil {
		panic(err1)
	}

	if tableName == nil {
		if !postgresFlag {
			a, err := x.Exec(`CREATE TABLE IF NOT EXISTS service_definitions 
				(
					seq SERIAL PRIMARY KEY,
					id  TEXT    NOT NULL
				);
            `)
			fmt.Println(2, a, err)
		} else {
			a, err := x.Exec(`CREATE TABLE IF NOT EXISTS service_definitions
			                 (
			                 	seq       SERIAL  PRIMARY KEY,
			                 	id        TEXT    NOT NULL,
			                 	service   TEXT,
			                 	community TEXT,
			                 	geolat    DOUBLE PRECISION,
			                 	geolon    DOUBLE PRECISION,
			                 	pattern   TEXT,
			                 	subnets   TEXT,
								team_id   BIGINT,
								context   TEXT
			                 );
            `)
			fmt.Println(2, a, err)
		}
	} else {
		// service_definitions_seq_seq
		addTeamIdForSrvDefIfNotExist()
		addContextInSrvDefIfNotExist()
		checkAndUpdateSeqSerial()
	}
}

func checkAndUpdateSeqSerial() {
	if postgresFlag {
		a, err := x.Exec(`
        DO $$
            BEGIN
               IF NOT EXISTS (SELECT 0 FROM pg_class where relname = 'service_definitions_seq_seq' )
               THEN
                   -- RAISE NOTICE 'NOT EXISTS';
                  DROP TABLE IF EXISTS service_definitions_v1_temp;
                  CREATE TABLE IF NOT EXISTS service_definitions_v1_temp
                   (
                     seq       SERIAL  PRIMARY KEY,
                     id        TEXT    NOT NULL,
                     service   TEXT,
                     community TEXT,
                     geolat    DOUBLE PRECISION,
                     geolon    DOUBLE PRECISION,
                     pattern   TEXT,
                     subnets   TEXT,
					 team_id   BIGINT,
					 context   TEXT
                  );
                  INSERT INTO service_definitions_v1_temp(id,service,community,geolat,geolon,pattern,subnets,team_id, context) 
                       SELECT id,service,community,geolat,geolon,pattern,subnets,team_id,context
                         FROM service_definitions;
                  DROP TABLE IF EXISTS service_definitions;
                  CREATE TABLE IF NOT EXISTS service_definitions
                   (
                     seq       SERIAL  PRIMARY KEY,
                     id        TEXT    NOT NULL,
                     service   TEXT,
                     community TEXT,
                     geolat    DOUBLE PRECISION,
                     geolon    DOUBLE PRECISION,
                     pattern   TEXT,
                     subnets   TEXT,
					 team_id   BIGINT,
					 context   TEXT
                   );
                  INSERT INTO service_definitions(id,service,community,geolat,geolon,pattern,subnets,team_id,context) 
                       SELECT id,service,community,geolat,geolon,pattern,subnets,team_id,context
                         FROM service_definitions_v1_temp;
                  DROP TABLE IF EXISTS service_definitions_v1_temp;
              END IF;
        END $$;
            `)
		fmt.Println(2, a, err)
	}
}

func addTeamIdForSrvDefIfNotExist() {
	var columnName []string
	var err error

	if postgresFlag {
		err = x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'service_definitions' AND column_name='team_id';").Find(&columnName)
	} else {
		err = x.SQL("SELECT name FROM pragma_table_info('service_definitions') WHERE name='team_id';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('team_id') from  service_definitions", "addTeamIdForSrvDefIfNotExist", err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE service_definitions ADD COLUMN team_id BIGINT;`)
			if err != nil {
				fmt.Println("unable to alter table service_definitions to add team_id", "addTeamIdForSrvDefIfNotExist", err)
				return
			}
		}
	}
}

func addContextInSrvDefIfNotExist() {
	var columnName []string
	var err error

	if postgresFlag {
		err = x.SQL("SELECT column_name FROM information_schema.columns WHERE table_name = 'service_definitions' AND column_name='context';").Find(&columnName)
	} else {
		err = x.SQL("SELECT name FROM pragma_table_info('service_definitions') WHERE name='context';").Find(&columnName)
	}
	if err != nil {
		fmt.Println("unable get column name('context') from  service_definitions", "addContextInSrvDefIfNotExist", err)
	} else {
		if columnName == nil {
			_, err := x.Exec(`ALTER TABLE service_definitions ADD COLUMN context TEXT;`)
			if err != nil {
				fmt.Println("unable to alter table service_definitions to add context", "addContextInSrvDefIfNotExist", err)
				return
			}
		}
	}
}

// func createServiceDefTableIfNotExistsV1() {
// 	var tableName []string
// 	// a, err := x.Exec("DROP TABLE IF EXISTS service_definitions")
// 	// fmt.Println(1, a, err)
// 	err1 := x.SQL("SELECT table_name FROM information_schema.tables WHERE table_name = 'service_definitions_v1'").Find(&tableName)
// 	if err1 != nil {
// 		panic(err1)
// 	}

// 	if tableName == nil {
// 		a, err := x.Exec(`CREATE TABLE IF NOT EXISTS service_definitions_v1
// 				(
// 					id UUID PRIMARY KEY,
// 					seq INTEGER,
// 					service VARCHAR,
// 					community VARCHAR,
// 					geolat INTEGER,
// 					geolon INTEGER,
// 					pattern VARCHAR,
// 					subnets TEXT[],
// 					hits JSONB
// 				);
//             `)
// 		fmt.Println(2, a, err)
// 	}
// }

func addServiceDefToTable(id string) int64 {
	var err error
	if postgresFlag {
		_, err = x.Exec("INSERT INTO service_definitions (id) VALUES ($1)", id)
	} else {
		_, err = x.Exec("INSERT INTO service_definitions(id) VALUES (\"" + id + "\")")
	}
	if err != nil {
		panic(err)
	}

	var sd []ServiceDefinitions
	if postgresFlag {
		_ = x.SQL("SELECT * FROM service_definitions WHERE id = $1", id).Find(&sd)
	} else {
		_ = x.SQL("SELECT * FROM service_definitions WHERE id = ?", id).Find(&sd)
	}

	return sd[0].Seq
}

func (sd *serviceDefImpl) face_refresh(id string, seq int64, fName string, url string) {
	time.Sleep(3 * time.Second)
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	_, err := client.Get(url + "/face/service-def-refresh")
	if err != nil {
		sd.log.Error("face_refresh:Error in calling face service", fName+", Id: "+id+", seq:"+strconv.Itoa(int(seq)), err)
	}
}

func (sd *serviceDefImpl) face_refresh_import(fnName, url string) {
	time.Sleep(3 * time.Second)
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	_, err := client.Get(url + "/face/service-def-refresh")
	if err != nil {
		sd.log.Error("face_refresh_import:Error in calling face service", fnName, err)
	}
}

func addServiceDefToTableV1(id string) int64 {
	var err error
	if postgresFlag {
		_, err = x.Exec("INSERT INTO service_definitions (id) VALUES ($1)", id)
	} else {
		_, err = x.Exec("INSERT INTO service_definitions(id) VALUES (\"" + id + "\")")
	}
	if err != nil {
		panic(err)
	}

	var sd []ServiceDefinitions
	if postgresFlag {
		_ = x.SQL("SELECT * FROM service_definitions WHERE id = $1", id).Find(&sd)
	} else {
		_ = x.SQL("SELECT * FROM service_definitions WHERE id = ?", id).Find(&sd)
	}

	return sd[0].Seq
}

func updateBinFile() {
	if postgresFlag {
		ds := NewServiceDef(models.DataSource{})
		err := ds.SaveAndRefreshBin()
		if err != nil {
			fmt.Println(err)
		}
	}
}
