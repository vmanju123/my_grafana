package entityService

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/ioutil"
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

type DiscoveryProv interface {
	GetAllDiscoveryConfigs() (disConfList []*models.EntityDiscoveryConfig, err error)
	GetDiscoveryConfigById(id string) (disConf *models.EntityDiscoveryConfig, err error)
	AddDiscoveryConfig(disConf *models.EntityDiscoveryConfig, ds models.DataSource) (disConfList []*models.EntityDiscoveryConfig, err error)
	EditDiscoveryConfig(disConf *models.EntityDiscoveryConfig, ds models.DataSource) (newdisConf *models.EntityDiscoveryConfig, err error)
	// EditDiscoveryCredentials(disConf *models.EntityDiscoveryCredential, ds models.DataSource) (invalid bool, err error)
	DeleteDiscoveryConfigById(id string) (err error)
}

type discoveryConfigImpl struct {
	log log.Logger
}

var NewDiscoveryConf = func() DiscoveryProv {
	return &discoveryConfigImpl{
		log: log.New("entityConfig_discovery"),
	}
}

func (dc *discoveryConfigImpl) GetAllDiscoveryConfigs() (disConfList []*models.EntityDiscoveryConfig, err error) {
	time.Sleep(1 * time.Second)
	disConfList, err = entityDao.NewDiscoveryDao().GetAllDiscoveryConfigs()
	// for _, conf := range disConfList {
	// 	conf.HostUsername = ""
	// 	conf.HostPassword = ""
	// 	conf.SshUsername = ""
	// 	conf.SshPassword = ""
	// 	conf.WmiUsername = ""
	// 	conf.WmiPassword = ""
	// 	conf.SnmpCommunity = ""
	// }
	return
}

func (dc *discoveryConfigImpl) GetDiscoveryConfigById(id string) (disConf *models.EntityDiscoveryConfig, err error) {
	disConf, err = entityDao.NewDiscoveryDao().GetDiscoveryConfigById(id)
	if disConf.Instrumentation == "WMI" {
		disConf.WmiUsername, err = getDecryptedDiscoveryCred(disConf.Id, disConf.WmiUsername)
		if err != nil {
			dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt WMI username", err)
			return
		}
	} else if disConf.Instrumentation == "SSH" {
		disConf.SshUsername, err = getDecryptedDiscoveryCred(disConf.Id, disConf.SshUsername)
		if err != nil {
			dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt SSH username", err)
			return
		}
	} else if disConf.Instrumentation == "WMI/SSH" {
		disConf.WmiUsername, err = getDecryptedDiscoveryCred(disConf.Id, disConf.WmiUsername)
		if err != nil {
			dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt WMI username", err)
			return
		}
		disConf.SshUsername, err = getDecryptedDiscoveryCred(disConf.Id, disConf.SshUsername)
		if err != nil {
			dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt SSH username", err)
			return
		}
	} else if disConf.Instrumentation == "SNMP" {
		if disConf.SnmpVersion == "v1" || disConf.SnmpVersion == "v2c" {
			disConf.SnmpCommunity, err = getDecryptedDiscoveryCred(disConf.Id, disConf.SnmpCommunity)
			if err != nil {
				dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt snmp community", err)
				return
			}
		} else if disConf.SnmpVersion == "v3" {
			disConf.SnmpUserName, err = getDecryptedDiscoveryCred(disConf.Id, disConf.SnmpUserName)
			if err != nil {
				dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt SnmpUserName", err)
				return
			}
			disConf.SnmpAuthenticationProtocol, err = getDecryptedDiscoveryCred(disConf.Id, disConf.SnmpAuthenticationProtocol)
			if err != nil {
				dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt SnmpAuthenticationProtocol", err)
				return
			}
			disConf.SnmpEncryptionProtocol, err = getDecryptedDiscoveryCred(disConf.Id, disConf.SnmpEncryptionProtocol)
			if err != nil {
				dc.log.Error("GetDiscoveryConfigById: getDecryptedDiscoveryCred", "Unable to decrypt SnmpEncryptionProtocol", err)
				return
			}
		}
	}
	return
}

func (dc *discoveryConfigImpl) AddDiscoveryConfig(disConf *models.EntityDiscoveryConfig, ds models.DataSource) (disConfList []*models.EntityDiscoveryConfig, err error) {
	isValid, msg := validateDiscoveryConfig(disConf, ds)
	if isValid {
		disConf.Id = uuid.New().String()
		// encrypting credentials
		if disConf.Instrumentation == "WMI" || disConf.Instrumentation == "SSH" || disConf.Instrumentation == "WMI/SSH" {
			if disConf.Instrumentation == "WMI" {
				disConf.WmiUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiUsername)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI username", err)
					return
				}
				disConf.WmiPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiPassword)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI password", err)
					return
				}
			} else if disConf.Instrumentation == "SSH" {
				disConf.SshUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshUsername)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH username", err)
					return
				}
				disConf.SshPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshPassword)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH password", err)
					return
				}
			} else if disConf.Instrumentation == "WMI/SSH" {
				disConf.WmiUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiUsername)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI username", err)
					return
				}
				disConf.WmiPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiPassword)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI password", err)
					return
				}
				disConf.SshUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshUsername)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH username", err)
					return
				}
				disConf.SshPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshPassword)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH password", err)
					return
				}
			}
			// disConf.HostUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.HostUsername)
			// if err != nil {
			// 	dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt username", err)
			// 	return
			// }
			// disConf.HostPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.HostPassword)
			// if err != nil {
			// 	dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt password", err)
			// 	return
			// }
		} else if disConf.Instrumentation == "SNMP" {
			if disConf.SnmpVersion == "v1" || disConf.SnmpVersion == "v2c" {
				disConf.SnmpCommunity, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpCommunity)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt snmp community", err)
					return
				}
			} else if disConf.SnmpVersion == "v3" {
				err = encryptSNMPv3Cred(disConf)
				if err != nil {
					dc.log.Error("AddDiscoveryConfig", "encryptSNMPCred", err)
					return
				}
			}

		}
		disConfList, err = entityDao.NewDiscoveryDao().InsertDiscoveryConfig(disConf)
		if err != nil {
			return
		}
		// update bin
		go func() {
			err1 := dc.saveAndRefreshBin()
			if err1 != nil {
				dc.log.Error("AddDiscoveryConfig: saveAndRefreshBin", "Unable to add or send bin file", err1)
			}
		}()
	} else {
		err = errors.New(msg)
		dc.log.Error("unable to validate discovery config:", "AddDiscoveryConfig()", msg)
	}
	return
}

func (dc *discoveryConfigImpl) EditDiscoveryConfig(disConf *models.EntityDiscoveryConfig, ds models.DataSource) (newdisConf *models.EntityDiscoveryConfig, err error) {
	// data validation
	isValid, msg := validateDiscoveryConfig(disConf, ds)
	if isValid {
		// encrypting credentials
		if disConf.Instrumentation == "WMI" || disConf.Instrumentation == "SSH" || disConf.Instrumentation == "WMI/SSH" {
			if disConf.Instrumentation == "WMI" {
				disConf.WmiUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiUsername)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI username", err)
					return
				}
				disConf.WmiPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiPassword)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI password", err)
					return
				}
			} else if disConf.Instrumentation == "SSH" {
				disConf.SshUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshUsername)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH username", err)
					return
				}
				disConf.SshPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshPassword)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH password", err)
					return
				}
			} else if disConf.Instrumentation == "WMI/SSH" {
				disConf.WmiUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiUsername)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI username", err)
					return
				}
				disConf.WmiPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.WmiPassword)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt WMI password", err)
					return
				}
				disConf.SshUsername, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshUsername)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH username", err)
					return
				}
				disConf.SshPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SshPassword)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt SSH password", err)
					return
				}
			}
		} else if disConf.Instrumentation == "SNMP" {
			if disConf.SnmpVersion == "v1" || disConf.SnmpVersion == "v2c" {
				disConf.SnmpCommunity, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpCommunity)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getEncryptedDiscoveryCred", "Unable to encrypt snmp community", err)
					return
				}
			} else if disConf.SnmpVersion == "v3" {
				err = encryptSNMPv3Cred(disConf)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig", "encryptSNMPCred", err)
					return
				}

			}
		}
		newdisConf, err = entityDao.NewDiscoveryDao().UpdateDiscoveryConfig(disConf)
		if err != nil {
			return
		}
		// update credentials
		// hostCred := models.EntityDiscoveryCredential{
		// 	Id:              disConf.Id,
		// 	Instrumentation: disConf.Instrumentation,
		// 	// HostUsername:    disConf.HostUsername,
		// 	// HostPassword:    disConf.HostPassword,
		// 	SshUsername:   disConf.SshUsername,
		// 	SshPassword:   disConf.SshPassword,
		// 	WmiUsername:   disConf.WmiUsername,
		// 	WmiPassword:   disConf.WmiPassword,
		// 	SnmpCommunity: disConf.SnmpCommunity,
		// }
		// newdisConf, err = entityDao.NewDiscoveryDao().UpdateDiscoveryCredentials(hostCred)
		// if err != nil {
		// 	return
		// }
		// decrypting credentials
		if newdisConf.Instrumentation == "WMI" {
			newdisConf.WmiUsername, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.WmiUsername)
			if err != nil {
				dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt WMI username", err)
				return
			}
		} else if newdisConf.Instrumentation == "SSH" {
			newdisConf.SshUsername, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.SshUsername)
			if err != nil {
				dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt SSH username", err)
				return
			}
		} else if newdisConf.Instrumentation == "WMI/SSH" {
			newdisConf.WmiUsername, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.WmiUsername)
			if err != nil {
				dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt WMI username", err)
				return
			}
			newdisConf.SshUsername, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.SshUsername)
			if err != nil {
				dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt SSH username", err)
				return
			}
		} else if newdisConf.Instrumentation == "SNMP" {
			if disConf.SnmpVersion == "v1" || disConf.SnmpVersion == "v2c" {
				newdisConf.SnmpCommunity, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.SnmpCommunity)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt snmp community", err)
					return
				}
			} else if disConf.SnmpVersion == "v3" {
				newdisConf.SnmpUserName, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.SnmpUserName)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt SnmpUserName", err)
					return
				}
				newdisConf.SnmpAuthenticationProtocol, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.SnmpAuthenticationProtocol)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt SnmpAuthenticationProtocol", err)
					return
				}
				newdisConf.SnmpEncryptionProtocol, err = getDecryptedDiscoveryCred(newdisConf.Id, newdisConf.SnmpEncryptionProtocol)
				if err != nil {
					dc.log.Error("EditDiscoveryConfig: getDecryptedDiscoveryCred", "Unable to decrypt SnmpEncryptionProtocol", err)
					return
				}
			}

		}
		// update bin
		go func() {
			err1 := dc.saveAndRefreshBin()
			if err1 != nil {
				dc.log.Error("EditDiscoveryConfig: saveAndRefreshBin", "Unable to add or send bin file", err1)
			}
		}()
	} else {
		err = errors.New(msg)
		dc.log.Error("unable to validate discovery config:", "EditDiscoveryConfig()", msg)
	}
	return
}

func (dc *discoveryConfigImpl) DeleteDiscoveryConfigById(id string) (err error) {
	err = entityDao.NewDiscoveryDao().DeleteDiscoveryConfig(id)
	if err != nil {
		return
	}
	// update bin
	go func() {
		err1 := dc.saveAndRefreshBin()
		if err1 != nil {
			dc.log.Error("DeleteDiscoveryConfigById: saveAndRefreshBin", "Unable to add or send bin file", err1)
		}
	}()
	return
}

// func (dc *discoveryConfigImpl) EditDiscoveryCredentials(newDisCred *models.EntityDiscoveryCredential, ds models.DataSource) (invalid bool, err error) {
// 	// validation
// 	if newDisCred.Instrumentation == "WMI" {
// 		if newDisCred.WmiPassword == "" || newDisCred.OldWmiPassword == "" {
// 			return true, nil
// 		}
// 		if newDisCred.OldWmiPassword == newDisCred.WmiPassword {
// 			return true, nil
// 		}
// 		disCred, err1 := entityDao.NewDiscoveryDao().GetDiscoveryCredentialsById(newDisCred.Id)
// 		if err1 != nil {
// 			return false, err1
// 		}
// 		if disCred.WmiPassword != newDisCred.OldWmiPassword {
// 			return true, nil
// 		}
// 		newDisCred.SnmpCommunity = ""
// 	} else if newDisCred.Instrumentation == "SSH" {
// 		if newDisCred.SshPassword == "" || newDisCred.OldSshPassword == "" {
// 			return true, nil
// 		}
// 		if newDisCred.OldSshPassword == newDisCred.SshPassword {
// 			return true, nil
// 		}
// 		disCred, err1 := entityDao.NewDiscoveryDao().GetDiscoveryCredentialsById(newDisCred.Id)
// 		if err1 != nil {
// 			return false, err1
// 		}
// 		if disCred.SshPassword != newDisCred.OldSshPassword {
// 			return true, nil
// 		}
// 		newDisCred.SnmpCommunity = ""
// 	} else if newDisCred.Instrumentation == "WMI/SSH" {
// 		if newDisCred.WmiPassword == "" || newDisCred.OldWmiPassword == "" {
// 			return true, nil
// 		}
// 		if newDisCred.SshPassword == "" || newDisCred.OldSshPassword == "" {
// 			return true, nil
// 		}
// 		if newDisCred.OldWmiPassword == newDisCred.WmiPassword {
// 			return true, nil
// 		}
// 		if newDisCred.OldSshPassword == newDisCred.SshPassword {
// 			return true, nil
// 		}
// 		disCred, err1 := entityDao.NewDiscoveryDao().GetDiscoveryCredentialsById(newDisCred.Id)
// 		if err1 != nil {
// 			return false, err1
// 		}
// 		if disCred.WmiPassword != newDisCred.OldWmiPassword {
// 			return true, nil
// 		}
// 		if disCred.SshPassword != newDisCred.OldSshPassword {
// 			return true, nil
// 		}
// 		newDisCred.SnmpCommunity = ""
// 	} else if newDisCred.Instrumentation == "SNMP" && newDisCred.SnmpCommunity == "" {
// 		newDisCred.HostPassword = ""
// 		newDisCred.HostUsername = ""
// 		return true, nil
// 	} else {
// 		return true, nil
// 	}

// 	// if newDisCred.OldHostPassword == newDisCred.HostPassword {
// 	// 	return true, nil
// 	// }
// 	// temp, _ := json.Marshal(newDisCred)
// 	// fmt.Println(string(temp))

// 	// verification
// 	// if newDisCred.Instrumentation == "WMI" || newDisCred.Instrumentation == "SSH" {
// 	// 	disCred, err1 := entityDao.NewDiscoveryDao().GetDiscoveryCredentialsById(newDisCred.Id)
// 	// 	if err1 != nil {
// 	// 		return false, err1
// 	// 	}
// 	// 	if disCred.Instrumentation == "WMI" || disCred.Instrumentation == "SSH" {
// 	// 		if disCred.HostPassword != newDisCred.OldHostPassword {
// 	// 			return true, nil
// 	// 		}
// 	// 	}
// 	// 	newDisCred.SnmpCommunity = ""
// 	// } else if newDisCred.Instrumentation == "SNMP" {
// 	// 	newDisCred.HostPassword = ""
// 	// 	newDisCred.HostUsername = ""
// 	// } else {
// 	// 	return true, nil
// 	// }

// 	// update bin
// 	_, err = entityDao.NewDiscoveryDao().UpdateDiscoveryCredentials(*newDisCred)
// 	if err != nil {
// 		return
// 	}

// 	go func() {
// 		err1 := dc.saveAndRefreshBin()
// 		if err1 != nil {
// 			dc.log.Error("EditDiscoveryCredentials: saveAndRefreshBin", "Unable to add or send bin file", err1)
// 		}
// 	}()
// 	return
// }

func validateDiscoveryConfig(disConf *models.EntityDiscoveryConfig, ds models.DataSource) (isValid bool, msg string) {
	// todo: subnets validation
	// sensorname validation
	sensorNamesList := entityConfigs.GetDiscoverySensorNames(entityConfigs.GetSensorNames(ds))
	if !entityConfigs.ContainsString(sensorNamesList, disConf.SensorName) {
		msg = "invalid SensorName"
		return
	}

	// discovery type TCP or UDP
	if disConf.DiscoveryType != "UDP" && disConf.DiscoveryType != "TCP" {
		msg = "invalid DiscoveryType Protocol (TCP,UDP)"
		return
	}

	// schedule Daily, Weekly, Monthly
	if disConf.Schedule != "Daily" && disConf.Schedule != "Weekly" && disConf.Schedule != "Monthly" {
		msg = "invalid Schedule(Daily,Weekly,Monthly)"
		return
	}

	// top_ports hard limit 15000 ports
	if disConf.TopPorts > 15000 {
		msg = "Invalid TopPorts(>15000)"
		isValid = false
		return
	}

	// host_timeout_value hard limit 300seconds
	if disConf.HostTimeoutValue > 300 {
		msg = "invalid host_timeout_value(>300seconds)"
		return
	}

	if disConf.DnsResolve == nil {
		var tempbool bool
		disConf.DnsResolve = &tempbool
	}
	if !*disConf.DnsResolve {
		disConf.DnsServerip = ""
	}

	// instrumentation WMI/SSH or SNMP
	// if disConf.Instrumentation != "WMI/SSH" && disConf.Instrumentation != "SNMP" {
	// 	msg = "invalid Instrumentation(WMI/SSH, SNMP)"
	// 	return
	// }

	// host credentials should not empty
	// if (disConf.Instrumentation == "WMI" || disConf.Instrumentation == "SSH") && (disConf.HostPassword == "" || disConf.HostUsername == "") {
	// 	msg = "invalid Instrumentation credentials WMI/SSH"
	// 	return
	// }

	if !(disConf.Instrumentation == "" || disConf.Instrumentation == "WMI" || disConf.Instrumentation == "SSH" || disConf.Instrumentation == "WMI/SSH" || disConf.Instrumentation == "SNMP") {
		fmt.Println(disConf.Instrumentation)
		msg = "invalid Instrumentation"
		return
	}

	if (disConf.Instrumentation == "WMI" || disConf.Instrumentation == "WMI/SSH") && (disConf.WmiUsername == "" || disConf.WmiPassword == "") {
		msg = "invalid Instrumentation credentials WMI"
		return
	}
	if (disConf.Instrumentation == "SSH" || disConf.Instrumentation == "WMI/SSH") && (disConf.SshUsername == "" || disConf.SshPassword == "") {
		msg = "invalid Instrumentation credentials SSH"
		return
	}

	// polling interval limit 60 , %5
	// if disConf.PollingInterval > 60 || disConf.PollingInterval%5 != 0 {
	// 	msg = "invalid PollingInterval(>60 and value%5=0)"
	// 	return
	// }
	// remove invalid data
	if disConf.Instrumentation == "WMI" {
		disConf.SnmpCommunity = ""
		disConf.SshPassword = ""
		disConf.SshUsername = ""
		disConf.SnmpContext = ""
		disConf.SnmpUserName = ""
		disConf.SnmpAuthenticationProtocol = ""
		disConf.SnmpAuthenticationPassword = ""
		disConf.SnmpEncryptionProtocol = ""
		disConf.SnmpEncryptionPassword = ""
	} else if disConf.Instrumentation == "SSH" {
		disConf.SnmpCommunity = ""
		disConf.WmiUsername = ""
		disConf.WmiPassword = ""
		disConf.SnmpContext = ""
		disConf.SnmpUserName = ""
		disConf.SnmpAuthenticationProtocol = ""
		disConf.SnmpAuthenticationPassword = ""
		disConf.SnmpEncryptionProtocol = ""
		disConf.SnmpEncryptionPassword = ""
	} else if disConf.Instrumentation == "WMI/SSH" {
		disConf.SnmpCommunity = ""
		disConf.SnmpContext = ""
		disConf.SnmpUserName = ""
		disConf.SnmpAuthenticationProtocol = ""
		disConf.SnmpAuthenticationPassword = ""
		disConf.SnmpEncryptionProtocol = ""
		disConf.SnmpEncryptionPassword = ""
	} else if disConf.Instrumentation == "SNMP" {

		if disConf.SnmpVersion == "v1" || disConf.SnmpVersion == "v2c" {
			// snmp community should not empty
			if disConf.SnmpCommunity == "" {
				msg = "invalid Instrumentation credentials SNMP"
				return
			}
			disConf.HostPassword = ""
			disConf.HostUsername = ""
			disConf.SshPassword = ""
			disConf.SshUsername = ""
			disConf.WmiUsername = ""
			disConf.WmiPassword = ""
			disConf.SnmpContext = ""
			disConf.SnmpUserName = ""
			disConf.SnmpAuthenticationProtocol = ""
			disConf.SnmpAuthenticationPassword = ""
			disConf.SnmpEncryptionProtocol = ""
			disConf.SnmpEncryptionPassword = ""
		} else if disConf.SnmpVersion == "v3" {
			if disConf.SnmpUserName == "" {
				msg = "invalid snmp username"
				return
			}
			if disConf.SnmpAuthenticationProtocol != "None" &&
				disConf.SnmpAuthenticationProtocol != "MD5" &&
				disConf.SnmpAuthenticationProtocol != "SHA1" &&
				disConf.SnmpAuthenticationProtocol != "SHA256" {
				msg = "invalid snmp authentication protocol"
				return
			}
			if disConf.SnmpEncryptionProtocol != "None" &&
				disConf.SnmpEncryptionProtocol != "DES56" &&
				disConf.SnmpEncryptionProtocol != "AES128" &&
				disConf.SnmpEncryptionProtocol != "AES192" &&
				disConf.SnmpEncryptionProtocol != "AES256" {
				msg = "invalid snmp encryption protocol"
				return
			}

			if disConf.SnmpAuthenticationProtocol != "None" {
				if disConf.SnmpAuthenticationPassword == "" {
					msg = "invalid snmp authentication password"
					return
				}
				if disConf.SnmpEncryptionProtocol != "None" {
					if disConf.SnmpEncryptionPassword == "" {
						msg = "invalid snmp encryption password"
						return
					}
				}
			}

			if disConf.SnmpAuthenticationProtocol == "None" {
				disConf.SnmpAuthenticationPassword = ""
				disConf.SnmpEncryptionProtocol = ""
				disConf.SnmpEncryptionPassword = ""

			}
			if disConf.SnmpEncryptionProtocol == "None" {
				disConf.SnmpEncryptionPassword = ""
			}

			disConf.HostPassword = ""
			disConf.HostUsername = ""
			disConf.SshPassword = ""
			disConf.SshUsername = ""
			disConf.WmiUsername = ""
			disConf.WmiPassword = ""
			disConf.SnmpCommunity = ""
		} else {
			msg = "invalid SNMP version"
			return
		}

	}
	isValid = true
	return
}

func encryptSNMPv3Cred(disConf *models.EntityDiscoveryConfig) (err error) {
	disConf.SnmpUserName, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpUserName)
	if err != nil {
		err = errors.New("unable to encrypt SnmpUserName")
		return
	}
	disConf.SnmpAuthenticationProtocol, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpAuthenticationProtocol)
	if err != nil {
		err = errors.New("unable to encrypt SnmpAuthenticationProtocol")
		return
	}
	disConf.SnmpAuthenticationPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpAuthenticationPassword)
	if err != nil {
		err = errors.New("unable to encrypt SnmpAuthenticationPassword")
		return
	}
	disConf.SnmpEncryptionProtocol, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpEncryptionProtocol)
	if err != nil {
		err = errors.New("unable to encrypt SnmpEncryptionProtocol")
		return
	}
	disConf.SnmpEncryptionPassword, err = getEncryptedDiscoveryCred(disConf.Id, disConf.SnmpEncryptionPassword)
	if err != nil {
		err = errors.New("unable to encrypt SnmpEncryptionPassword")
		return
	}
	return
}

func getEncryptedDiscoveryCred(id, cred string) (encCred string, err error) {
	uuid16 := uuid.Must(uuid.Parse(id))
	iv, _ := uuid16.MarshalBinary()
	encCred, err = entityConfigs.EncryptText(cred, iv)
	if err != nil {
		return
	}
	return
}

func getDecryptedDiscoveryCred(id, encCred string) (decCred string, err error) {
	uuid16 := uuid.Must(uuid.Parse(id))
	iv, _ := uuid16.MarshalBinary()
	decCred, err = entityConfigs.DecryptText(encCred, iv)
	if err != nil {
		return
	}
	return
}

func (dc *discoveryConfigImpl) saveAndRefreshBin() (err error) {
	disConfList, err := entityDao.NewDiscoveryDao().GetAllDiscoveryConfigsWithCred()
	if err != nil {
		return
	}

	for _, config := range disConfList {
		vals := strings.Split(config.SensorName, "-")
		config.SensorName = vals[len(vals)-1]
		config.PollingInterval, err = GetPollingInterval(config.PollingIntervalString)
		if err != nil {
			err = errors.New("invalid Discovery Configurations: Invalid polling interval ")
			return
		}
	}

	fName := entityConfigs.Ecs.Cfg.DataPath + "/" + "thdata_discovery_cfg.bin"

	file, err := os.Create(fName)
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	// defer writer.Flush()
	headers := []string{}

	// writing headers
	v := reflect.ValueOf(models.EntityDiscoveryConfig{})
	for j := 0; j < v.NumField(); j++ {
		name := v.Type().Field(j).Name
		headers = append(headers, name)
	}

	err = writer.Write(headers)
	if err != nil {
		return
	}

	if len(disConfList) <= 0 {
		writer.Flush()
		err = dc.hostBinRefresh(fName, setting.PlatformUrl)
		return
	}
	// writing columns
	for _, host := range disConfList {
		val := reflect.Indirect(reflect.ValueOf(host))
		row := make([]string, 0)
		for i := 0; i < val.Type().NumField(); i++ {
			if val.Field(i).Addr().Elem().Type().Kind() == reflect.Int {
				row = append(row, fmt.Sprint(val.Field(i).Interface().(int)))
			} else if val.Field(i).Addr().Elem().Type().Kind() == reflect.Ptr {
				// if val.Field(i).Addr().Elem().Type().Elem().Kind() == reflect.Bool {
				row = append(row, fmt.Sprint(reflect.Indirect(val.Field(i))))
				// }
			} else {
				row = append(row, val.Field(i).String())
			}
		}
		err = writer.Write(row)
	}
	writer.Flush()
	err = dc.hostBinRefresh(fName, setting.PlatformUrl)
	return
}

func (dc *discoveryConfigImpl) hostBinRefresh(fName string, url string) (err error) {
	file, err := os.Open(fName)
	if err != nil {
		return
	}
	defer file.Close()

	res, err := http.Post(url+"/face/refresh/discovery", "application/octet-stream", file)
	if err != nil {
		return
	}

	message, _ := ioutil.ReadAll(res.Body)
	dc.log.Info("face refresh response: ", "", string(message))

	defer res.Body.Close()
	return
}
