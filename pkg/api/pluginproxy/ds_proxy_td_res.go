// This file implements the reslutions that are specific to thoughtdata implementation of post capture
// allignent of data
// The implementation happens in 3 sections
//  1. Where we query certain tables to resolve certain dynamic data..
//	  a. Inventory table to resolve IPs to names and vice versa
//	  b. Connection table to dynamically generate the right hand side transaction on certain
//			  vpn deployments
//  2. Tap the query coming from the grafa UI in order to tap the fields that need to be resolved
//	  a. Also replace by their original fieldname counterparts while passing on to the db
//  3. Tap the returing response from the db to resolve the dynamic fields

// New Comment from MV
package pluginproxy

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/grafana/grafana/pkg/api/datasource"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/plugins"
	"github.com/grafana/grafana/pkg/setting"
	"github.com/ip2location/ip2location-go/v9"
	"github.com/tkuchiki/go-timezone"
	"gopkg.in/macaron.v1"
)

// holds the map of hostIP against the resolved names
// aging and timebased mapping has to be added
var reverseMapHN map[string]string
var reverseMapUN map[string]string
var reverseMapGI map[string]string
var reverseMapSF1 map[string]string
var reverseMapSF2 map[string]string
var hostNameMap map[string]string
var ipMap map[string]string
var userNameMap map[string]string
var geoIPMap map[string]string
var deviceNameMap map[string]string
var deviceGroupMap map[string]string
var deviceDescription map[string]string
var deviceUptime map[string]int
var javaSessionUN map[string]string
var reverseMapJavaUN map[string]string
var reverseMapDN map[string]string
var lock = sync.RWMutex{}
var lockRefresh = sync.RWMutex{}

var td_res_init int
var db *ip2location.DB
var res_entry_start_time uint64
var res_entry_last_time uint64
var lastSensorDetailRefresh int64
var lastDeviceDetailRefresh int64
var run_once int
var firstTime bool
var sensorRefreshInProgress bool

type extractFieldFromQuery func(proxy *DataSourceProxy, map_id int)

type dynField struct {
	name    string
	dyn_op  int
	extract extractFieldFromQuery
}

type teamGrp struct {
	id       int
	grpCount int
	grp      []int
}

var teams [512]teamGrp
var teamsConfigured int
var dynResNameToNameMap [512]map[string]dynField
var fieldIdMap map[string]map[int]string
var fieldEnumMap map[string]map[string]int

func getValFromBucket(bucket map[string]interface{}, index int) int {
	if child, ok := bucket[strconv.Itoa(index)].(map[string]interface{}); ok {
		if val, ok := child["value"].(float64); ok {
			return (int(val))
		} else {
			return 0
		}
	}
	return 0
}

type bucketIDHandler func(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition)

var collectionHandler [100]bucketIDHandler

func (proxy *DataSourceProxy) buildDockerServiceResponse(serviceHealth *DockerTierHealth, peerHealth *DockerTierHealth) {
	if run_once == 1 {
		proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + ","
	}
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `{"key":"` + serviceHealth.nodeName + `","doc_count":1,"` + strconv.Itoa(proxy.df.dockerRequest.service.peerServiceMapId) + `":{"doc_count_error_upper_bound":0,"sum_other_doc_count":0,"buckets":[{"key":"` + peerHealth.nodeName + `","doc_count":1,`
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `"` + strconv.Itoa(proxy.df.dockerRequest.metrics.diskIoReadBytes) + `":{"value":` + strconv.FormatUint(serviceHealth.diskIoReadBytes, 10) + `},`
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `"` + strconv.Itoa(proxy.df.dockerRequest.metrics.diskIoWriteBytes) + `":{"value":` + strconv.FormatUint(serviceHealth.diskIoWriteBytes, 10) + `},`
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `"` + strconv.Itoa(proxy.df.dockerRequest.metrics.cpuUtil) + `":{"value":` + strconv.Itoa(int(serviceHealth.cpuUtil)) + `},`
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `"` + strconv.Itoa(proxy.df.dockerRequest.metrics.memUsed) + `":{"value":` + strconv.FormatUint(serviceHealth.memUsed, 10) + `},`
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `"` + strconv.Itoa(proxy.df.dockerRequest.metrics.vmTotal) + `":{"value":` + strconv.FormatUint(serviceHealth.vmTotal, 10) + `},`
	proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `"` + strconv.Itoa(proxy.df.dockerRequest.metrics.threadCount) + `":{"value":` + strconv.Itoa(int(serviceHealth.threadCount)) + `}}]}}`
	run_once = 1
}

func (proxy *DataSourceProxy) rollupTier(keyName string, node string, child string) {
	var h DockerTierHealth
	if v, ok := proxy.df.healthMap[keyName]; ok {
		h = v
	}
	h.diskIoReadBytes += proxy.df.nodeData[constDiskIoReadBytes].val64
	h.diskIoWriteBytes += proxy.df.nodeData[constDiskIoWriteBytes].val64
	h.cpuUtil += uint32(proxy.df.nodeData[constCpuUtil].val64)
	h.memUsed += proxy.df.nodeData[constMemUsed].val64
	h.vmTotal += proxy.df.nodeData[constVmTotal].val64
	h.threadCount += uint16(proxy.df.nodeData[constThreadCount].val64)
	h.nodeName = node
	h.childName = append(h.childName, child)
	h.keyName = keyName
	proxy.df.healthMap[keyName] = h
	return
}

func (proxy *DataSourceProxy) updateServiceMapMetrics() {
	appName := proxy.df.nodeData[constAppName].valstr
	hostName := proxy.df.nodeData[constHostName].valstr
	containerId := proxy.df.nodeData[constContainerId].valstr
	processName := proxy.df.nodeData[constProcessName].valstr
	if appName != "0" {
		proxy.rollupTier(appName, appName, hostName)
		proxy.rollupTier(appName+hostName, hostName, containerId)
	}
	proxy.rollupTier(containerId, containerId, processName)
	proxy.rollupTier(containerId+processName, processName, "")
}

func handleBucketCallback(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if key_field, ok := bucket["key"]; ok {
		if val, ok := key_field.(string); ok {
			handlerBucket.valstr = val
		} else if val, ok := key_field.(float64); ok {
			handlerBucket.valstr = strconv.FormatUint(uint64(val), 10)
		}
		if _, ok := bucket[strconv.Itoa(constDiskIoReadBytes)]; ok {
			handleBucketCallback(proxy, bucket[strconv.Itoa(constDiskIoReadBytes)].(map[string]interface{}), constDiskIoReadBytes, &proxy.df.nodeData[constDiskIoReadBytes])
			handleBucketCallback(proxy, bucket[strconv.Itoa(constDiskIoWriteBytes)].(map[string]interface{}), constDiskIoWriteBytes, &proxy.df.nodeData[constDiskIoWriteBytes])
			handleBucketCallback(proxy, bucket[strconv.Itoa(constCpuUtil)].(map[string]interface{}), constCpuUtil, &proxy.df.nodeData[constCpuUtil])
			handleBucketCallback(proxy, bucket[strconv.Itoa(constMemUsed)].(map[string]interface{}), constMemUsed, &proxy.df.nodeData[constMemUsed])
			handleBucketCallback(proxy, bucket[strconv.Itoa(constVmTotal)].(map[string]interface{}), constVmTotal, &proxy.df.nodeData[constVmTotal])
			handleBucketCallback(proxy, bucket[strconv.Itoa(constThreadCount)].(map[string]interface{}), constThreadCount, &proxy.df.nodeData[constThreadCount])
			proxy.updateServiceMapMetrics()
		}
	} else if child, ok := bucket["value"].(float64); ok {
		handlerBucket.val64 = uint64(child)
	} else {
		return
	}
	return
}

// This function is primarily used to exctract the information that is used for dynamic
// resolution
func (proxy *DataSourceProxy) parseVal(m map[string]interface{}) {
	for k, val := range m {
		switch valV := val.(type) {
		case map[string]interface{}:
			bucket_id, _ := strconv.Atoi(k)
			if buckets, ok := valV["buckets"].([]interface{}); ok {
				for _, bucket := range buckets {
					switch bucketV := bucket.(type) {
					case map[string]interface{}:
						if doc_field, ok := bucketV["doc_count"]; ok {
							f, _ := doc_field.(float64)
							proxy.df.c.cToSIntranetSessions = int(f)
						}
						if collectionHandler[bucket_id] != nil {
							collectionHandler[bucket_id](proxy, bucketV, bucket_id, &proxy.df.nodeData[bucket_id])
						} else if bucket_id == constClientIp {
							proxy.df.c.cToSIntranetDataSize = getValFromBucket(bucketV, constClientTransportBytes)
							proxy.df.c.sToCIntranetDataSize = getValFromBucket(bucketV, constServerTransportBytes)
							proxy.df.c.cToSIntranetResp = getValFromBucket(bucketV, constServerResponseTime)
							proxy.df.c.cToSIntranetErrors = getValFromBucket(bucketV, constClientRetransmissionPackets)
							proxy.df.c.cToSIntranetErrors += getValFromBucket(bucketV, constServerRetransmissionPackets)
						}
						if key_field, ok := bucketV["key"]; ok {
							if bucket_id == constClientIp {
								proxy.df.c.clientIp = key_field.(string)
							} else if f, ok := key_field.(float64); ok && bucket_id == constInvTS {
								proxy.df.gTs = int(f)
							} else if subType, ok := key_field.(float64); ok && subType != 0 && bucket_id == constInvSubType {
								proxy.df.gSubType = int(subType)
							} else if bucket_id == constInvHostIp {
								proxy.df.h.ip = key_field.(string)
							} else if bucket_id == constInvData {
								proxy.df.h.name = key_field.(string)
								if proxy.df.gSubType == 3 {
									proxy.df.resolved++
									hostNameMap[proxy.df.h.ip] = proxy.df.h.name
								} else if proxy.df.gSubType == 25 && geoIPMap[proxy.df.h.ip] == "" {
									if td_res_init == 1 {
										res, err := db.Get_all(proxy.df.h.name)
										if err == nil {
											// logger.Info("IP: " + proxy.df.h.name + ", Lat: " + lat + ", Lon: " + lon)
											geoIPMap[proxy.df.h.ip] = Encode(float64(res.Latitude), float64(res.Longitude), 9)
										} else {
											geoIPMap[proxy.df.h.ip] = proxy.df.h.name
										}
									} else {
										geoIPMap[proxy.df.h.ip] = proxy.df.h.name
									}
								} else if proxy.df.gSubType == 26 {
									userNameMap[proxy.df.h.ip] = proxy.df.h.name
								}
							}
							proxy.parseVal(bucketV)
						}
					}
					if proxy.df.c.clientIp != "" {
						proxy.df.vpnClientMap[proxy.df.c.clientIp] = proxy.df.c
						proxy.df.c.clientIp = ""
					}
				}
			}
		}
	}
}

// This function extracts the json response in order to cache all the resolved data
// Primarily 1. IP to host resolution
//  2. vpnClientIP to metric data on connections
func (proxy *DataSourceProxy) parseResponseAndExtractResolvedValues(m map[string]interface{}) {
	proxy.df.h.ip = ""
	proxy.df.h.name = ""
	if resp, ok := m["responses"].([]interface{}); ok {
		if aggs, ok := resp[0].(map[string]interface{}); ok {
			if node, ok := aggs["aggregations"].(map[string]interface{}); ok {
				proxy.parseVal(node)
			}
		}
	}
}

func encloseBrackets(s string, open int, cls int) string {
	enclosed := ""
	if open == 1 {
		enclosed = "("
	}
	enclosed = enclosed + s
	if cls == 1 {
		enclosed = enclosed + ")"
	}
	return enclosed
}

func (proxy *DataSourceProxy) abstractData(s string) string {
	if proxy.df.filter != "" {
		if s != "" {
			s = "(" + s + ") AND " + proxy.df.filter
		} else {
			s = proxy.df.filter
		}
	}
	return s
}

// This function works both for requests and responses
// For requests, it resolves the query strings from hostnames/usernames/geolocations to actual IP fields
// For responses, it will resolves the IP to hostnames/usernames/geolocations
func (proxy *DataSourceProxy) parseJsonMapForDynFields(m map[string]interface{}) {
	mapCalled := false
	for k, v := range m {
		switch vv := v.(type) {
		case []interface{}:
			if k == "responses" {
				proxy.df.state = 4
			}
			if k == "stacktrace" {
				for trace_key, trace_value := range vv {
					trace := "<details><summary>"
					switch trace_type := trace_value.(type) {
					case map[string]interface{}:
						if value, ok := trace_type["filename"].(string); ok {
							trace = trace + value
							delete(trace_type, "filename")
						}
						if value, ok := trace_type["lineno"].(float64); ok {
							trace = trace + ":" + strconv.Itoa(int(value)) + "</summary><div><ul>"
							delete(trace_type, "lineno")
						}
						if value, ok := trace_type["classname"].(string); ok {
							trace = trace + "<div>Class:" + value + "</div>"
							delete(trace_type, "classname")
						} else if value, ok := trace_type["function"].(string); ok {
							trace = trace + "<div>Function:" + value + "</div>"
							delete(trace_type, "function")
						}
						trace = trace + "<details><summary>Trace</summary><ul>"
						if buckets, ok := trace_type["pre_context"].([]interface{}); ok {
							for _, bucket := range buckets {
								if value, ok := bucket.(string); ok {
									trace = trace + "<div>" + value + "</div>"
								}
							}
							delete(trace_type, "pre_context")
						}
						if value, ok := trace_type["context_line"].(string); ok {
							trace = trace + "<div><b>" + value + "</b></div>"
							delete(trace_type, "context_line")
						}
						if buckets, ok := trace_type["post_context"].([]interface{}); ok {
							for _, bucket := range buckets {
								if value, ok := bucket.(string); ok {
									trace = trace + "<div>" + value + "</div>"
								}
							}
							delete(trace_type, "post_context")
						}
						trace = trace + "</ul></details></ul></div></details>"
						break
					case []interface{}:
						break
					case string:
					}
					if trace != "" {
						vv[trace_key] = trace
					}
				}
			}
			if k == "dump" {
				var trace string
				var parent_started int
				var thread_class_info int
				var header_over int
				for trace_key, trace_value := range vv {
					switch trace_type := trace_value.(type) {
					case map[string]interface{}:
						break
					case []interface{}:
						break
					case string:
						if strings.HasPrefix(trace_type, "     ") {
							trace = trace + "<ul>" + trace_type + "</ul>"
						} else if strings.HasPrefix(trace_type, "    ") {
							trace = "<ul>" + trace_type + "</ul>"
						} else if strings.HasPrefix(trace_type, "   ") {
							trace = "<ul>" + trace_type + "</ul>"
						} else if strings.HasPrefix(trace_type, "  ") {
							trace = "<ul>" + trace_type + "</ul>"
						} else if strings.HasPrefix(trace_type, "\t") {
							trace = "<ul>" + trace_type + "</ul>"
						} else if strings.HasPrefix(trace_type, "Threads class SMR info:") {
							trace = "<details><summary>Threads class SMR info</summary>"
							thread_class_info = 1
						} else if strings.HasPrefix(trace_type, "_java_thread_list") {
							trace = trace + "<ul>_java_thread_list</ul>"
							thread_class_info = 1
						} else if strings.HasPrefix(trace_type, "0x") && thread_class_info == 1 {
							trace = trace + "<ul>" + trace_type + "</ul>"
						} else if strings.HasPrefix(trace_type, "}") && thread_class_info == 1 {
							thread_class_info = 0
							trace = trace + "}</details>"
							header_over = 1
						} else {
							if parent_started == 1 && header_over == 1 {
								trace = trace + "</details>"
							}
							if header_over == 1 {
								trace = trace + "<details><summary>" + trace_type + "</summary>"
							} else {
								trace = trace + trace_type + "<br>"
							}
							parent_started = 1
							thread_class_info = 0
						}
					}
					if trace != "" {
						vv[trace_key] = trace
						trace = ""
					}
				}
			}
			for _, u := range vv {
				switch uu := u.(type) {
				case []interface{}:
				case map[string]interface{}:
					proxy.parseJsonMapForDynFields(uu)
				default:
				}
			}
			break
		case string:
			if k == "index" {
				if index, ok := v.(string); ok {
					proxy.df.table = platformTables[index]
					if strings.HasPrefix(index, "mib-") {
						proxy.df.table = platformTables["mib-*"]
					}
					if proxy.cfg.MultiTenancy && proxy.ctx.OrgId != 1 {
						if _, ok := m["search_type"]; ok {
							if _, ok := m["index"]; ok {
								if _, ok := m["ignore_unavailable"]; ok {
									new_index := "org_" + strconv.FormatInt(proxy.ctx.OrgId, 10) + "_" + index
									m["index"] = new_index
								}
							}
						}
					}
				}
			}
			break
		case map[string]interface{}:
			if k == "ts" {
				if gte, ok := vv["gte"].(float64); ok {
					if lte, ok := vv["lte"].(float64); ok {
						proxy.df.lte = uint64(lte)
						proxy.df.gte = uint64(gte)
					}
				}
			} else if k == "match_phrase" {
				var nativeField dynField
				var dynFieldOk bool
				for dynName, u := range vv {
					switch ifnVal := u.(type) {
					case map[string]interface{}:
						if nativeField, dynFieldOk = dynResNameToNameMap[proxy.df.table][dynName]; !dynFieldOk {
							nativeField, dynFieldOk = dynResNameToNameMap[0][dynName]
						}
						if dynFieldOk {
							if nativeField.name != dynName {
								vv[nativeField.name] = vv[dynName]
								delete(vv, dynName)
							}
							if q, ok := ifnVal["query"].(string); ok {
								if unResData, ok := proxy.getUnResolvedData(nativeField.dyn_op, q); ok {
									unResData = strings.Replace(unResData, "\\-", "-", 1)
									ifnVal["query"] = unResData
								}
							}
						}
					}
				}
			} else if k == "query_string" {
				if q, ok := vv["query"].(string); ok {
					if proxy.df.table == constGranularServerProcess {
						proxy.df.dockerRequest.query = q
					}
					var new_s string
					var replaced int
					q = strings.Replace(q, "\\ ", "\\SP", -1)
					str := strings.Split(q, " ")
					// logger.Info("ori str = " + q)
					for i := 0; i < len(str); i++ {
						s := str[i]
						ori_s := strings.Replace(s, "\\SP", "\\ ", -1)
						// 	logger.Info("Before replace = " + s)
						s = strings.Replace(s, "\\:", "\\TD", -1) // hopefully the chances of naturally occuring is less
						// logger.Info("After replace = " + s)
						sub := strings.Split(s, ":")
						if len(sub) >= 2 {
							var value_open_bracket int
							var value_close_bracket int
							var key_open_bracket int
							var key_close_bracket int
							if sub[0] == "deviceIp" {
								proxy.df.vpnClientIp = sub[1]
							} else if sub[0] == "i_ip4_router" {
								proxy.df.vpnClientIp = sub[1]
							}
							// logger.Info("sub[1] = " + sub[1])
							r := strings.NewReplacer("\\SP", " ", "\\-", "-", "\\?", "?", "\\TD", ":", "\\*", "*", "\\/", "/", "\")", "", "(\"", "")
							decoded := r.Replace(sub[1])
							decoded = strings.TrimSpace(decoded)
							if len(decoded) > 0 && decoded[0] == '(' {
								value_open_bracket = 1
								decoded = decoded[1:]
							}
							if (len(decoded) > 2 && decoded[len(decoded)-1] == ')' && decoded[len(decoded)-2] != '\\') || (len(decoded) == 2 && decoded[len(decoded)-1] == ')') {
								value_close_bracket = 1
								decoded = decoded[0:(len(decoded) - 1)]
							}
							r = strings.NewReplacer("\\(", "(", "\\)", ")")
							decoded = r.Replace(decoded)
							// logger.Info("decoded = " + decoded)
							if decoded == "\\" {
								decoded = "*"
							}
							decoded_sub_0 := sub[0]
							if decoded_sub_0[0] == '(' {
								key_open_bracket = 1
								decoded_sub_0 = decoded_sub_0[1:]
							}
							if decoded_sub_0[len(decoded_sub_0)-1] == ')' {
								key_close_bracket = 1
								decoded_sub_0 = decoded_sub_0[0:(len(decoded_sub_0) - 1)]
							}
							// logger.Info("decoded_sub_0 = " + decoded_sub_0)
							var nativeField dynField
							var ok bool
							if strings.Contains(decoded_sub_0, "filter_epoch") {
								var starthr uint64
								var startmin uint64
								var endhr uint64
								var endmin uint64
								var mining_start uint64
								number_of_days := (proxy.df.lte - proxy.df.gte) / (24 * 3600 * 1000)
								segs := strings.Split(decoded_sub_0, "_filter_epoch")
								ts_range := strings.Split(decoded, "TO")
								if len(ts_range) > 1 {
									start, _ := strconv.Atoi(ts_range[0])
									starthr = uint64(start) / 100
									startmin = uint64(start) % 100
									end, _ := strconv.Atoi(ts_range[1][:4])
									endhr = uint64(end) / 100
									endmin = uint64(end) % 100
									mining_start = proxy.df.gte
									tz_string := ts_range[1][4:]
									tz := timezone.New()
									// logger.Info("TZ_string: " + tz_string + ", secpart: " + ts_range[1] + ",start: " + strconv.Itoa(start) + ", end: " + strconv.Itoa(end))
									tzAbbrInfos, _ := tz.GetTzAbbreviationInfo(tz_string)
									if (endhr > starthr || (endhr == starthr && endmin > startmin)) && len(tzAbbrInfos) > 0 {
										diff := tzAbbrInfos[0].Offset()
										if number_of_days == 0 {
											number_of_days = 1
										}
										number_of_days++
										ts_range_filter := "("
										mining_start = (mining_start / (3600 * 24 * 1000)) * 3600 * 24 * 1000
										for i := 0; i < int(number_of_days); i++ {
											time_offset := (24 * 3600 * i) * 1000
											day_start_ts := int64(mining_start) + int64(time_offset) + int64(starthr*3600*1000) + int64(startmin*60*1000) - (int64(diff) * 1000)
											day_end_ts := int64(mining_start) + int64(time_offset) + int64(endhr*3600*1000) + int64(endmin*60*1000) - (int64(diff) * 1000)
											ts_range_filter = ts_range_filter + segs[0] + ":[" + strconv.FormatUint(uint64(day_start_ts), 10) + " TO " + strconv.FormatUint(uint64(day_end_ts), 10) + "]"
											if i < (int(number_of_days) - 1) {
												ts_range_filter = ts_range_filter + " OR "
											}
										}
										ts_range_filter = ts_range_filter + ")"
										// logger.Info("Expanded time filter: " + tz_string + ":" + ts_range_filter + ": t_diff: " + strconv.Itoa(diff))
										new_s = new_s + encloseBrackets(ts_range_filter+" ", key_open_bracket, key_close_bracket)
										replaced = 1
									} else {
										new_s = new_s + encloseBrackets(segs[0]+":* ", key_open_bracket, key_close_bracket)
										replaced = 1
									}
								} else {
									new_s = new_s + segs[0] + encloseBrackets(":* ", key_open_bracket, key_close_bracket)
									replaced = 1
								}
							} else {
								if nativeField, ok = dynResNameToNameMap[proxy.df.table][decoded_sub_0]; !ok {
									nativeField, ok = dynResNameToNameMap[0][decoded_sub_0]
								}
								if ok {
									if unResData, ok := proxy.getUnResolvedData(nativeField.dyn_op, decoded); ok {
										decoded = unResData
										replaced = 1
										new_s = new_s + encloseBrackets(nativeField.name, key_open_bracket, key_close_bracket) + ":" + encloseBrackets(decoded, value_open_bracket, value_close_bracket) + " "
									} else {
										new_s = new_s + encloseBrackets(nativeField.name, key_open_bracket, key_close_bracket) + ":" + sub[1] + " "
									}
								} else {
									new_s = new_s + ori_s + " "
								}
							}
						} else {
							new_s = new_s + ori_s + " "
						}
					}
					if replaced > 0 {
						new_s = strings.Replace(new_s, ":-", ":\\-", -1)
						vv["query"] = new_s
					}
					vv["query"] = proxy.abstractData(vv["query"].(string))
				}
			} else if k == "aggs" {
				proxy.df.state = 1
			} else if k == "aggregations" {
				proxy.df.state = 3
			} else if k == "_source" {
				var nativeField dynField
				var dynFieldOk bool
				for key, u := range vv {
					switch uu := u.(type) {
					case float64:
						if nativeField, dynFieldOk = dynResNameToNameMap[proxy.df.table][key]; !dynFieldOk {
							nativeField, dynFieldOk = dynResNameToNameMap[0][key]
						}
						if dynFieldOk {
							val := strconv.Itoa(int(uu))
							if resData, ok := proxy.getResolvedData(nativeField.dyn_op, val); ok {
								vv[key] = resData
							}
						}
					}
				}
			} else if proxy.df.state == 3 && len(k) > 0 && k[0] >= '0' && k[0] <= '9' {
				for i := 0; i < proxy.df.num_fields; i++ {
					index, ok := strconv.Atoi(k)
					if ok == nil && proxy.df.f[i].map_id == index {
						if f, ok := vv["value"].(float64); ok {
							val := strconv.Itoa(int(f))
							if resData, ok := proxy.getResolvedData(proxy.df.f[i].dyn_op, val); ok {
								vv["value"] = resData
							}
							if resVpnData, ok := proxy.getVpnResolvedData(proxy.df.f[i].dyn_op, val, false); ok {
								vv["value"] = resVpnData
							}
						}
						if buckets, ok := vv["buckets"].([]interface{}); ok {
							for _, bucket := range buckets {
								bucketMap := bucket.(map[string]interface{})
								if proxy.df.f[i].dyn_op == 11 {
									if vpnClientIp, ok := bucketMap["key"].(string); ok {
										proxy.df.vpnClientIp = vpnClientIp
									}
								}
								if Ip, ok := bucketMap["key"].(string); ok {
									if resData, ok := proxy.getResolvedData(proxy.df.f[i].dyn_op, Ip); ok {
										bucketMap["key"] = resData
									}
								} else if f, ok := bucketMap["key"].(float64); ok {
									val := strconv.Itoa(int(f))
									if resData, ok := proxy.getResolvedData(proxy.df.f[i].dyn_op, val); ok {
										bucketMap["key"] = resData
									}
								}
							}
						}
						break
					}
				}
				proxy.df.state = 3
			}
			if proxy.df.state == 1 && len(k) > 0 && k[0] >= '0' && k[0] <= '9' {
				val, err := strconv.Atoi(k)
				if err == nil {
					if proxy.df.dockerRequest.aggregationMapId == 0 {
						proxy.df.dockerRequest.aggregationMapId = val
					}
					var aggs_ok bool
					var field_ok bool
					var term_ok bool
					var geohash_ok bool
					var aggs map[string]interface{}
					var term map[string]interface{}
					var field string
					if term, geohash_ok = vv["geohash_grid"].(map[string]interface{}); geohash_ok {
						aggs_ok = false
						field, field_ok = term["field"].(string)
					} else if term, term_ok = vv["terms"].(map[string]interface{}); term_ok {
						aggs, aggs_ok = vv["aggs"].(map[string]interface{})
						field, field_ok = term["field"].(string)
					} else if term, term_ok = vv["avg"].(map[string]interface{}); term_ok {
						aggs, aggs_ok = vv["aggs"].(map[string]interface{})
						field, field_ok = term["field"].(string)
					} else if term, term_ok = vv["max"].(map[string]interface{}); term_ok {
						aggs, aggs_ok = vv["aggs"].(map[string]interface{})
						field, field_ok = term["field"].(string)
					} else if term, term_ok = vv["sum"].(map[string]interface{}); term_ok {
						aggs, aggs_ok = vv["aggs"].(map[string]interface{})
						field, field_ok = term["field"].(string)
					} else if term, term_ok = vv["bucket_script"].(map[string]interface{}); term_ok {
						field, field_ok = term["script"].(string)
						if !strings.Contains(field, "time_") {
							field_ok = false
						} else {
							if strings.Contains(field, "uptime_5m_") {
								field = field[len("uptime_5m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 16
							} else if strings.Contains(field, "uptime_10m_") {
								field = field[len("uptime_10m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 17
							} else if strings.Contains(field, "uptime_15m_") {
								field = field[len("uptime_15m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 18
							} else if strings.Contains(field, "uptime_30m_") {
								field = field[len("uptime_30m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 19
							} else if strings.Contains(field, "downtime_5m_") {
								field = field[len("downtime_5m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 20
							} else if strings.Contains(field, "downtime_10m_") {
								field = field[len("downtime_10m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 21
							} else if strings.Contains(field, "downtime_15m_") {
								field = field[len("downtime_15m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 22
							} else if strings.Contains(field, "downtime_30m_") {
								field = field[len("downtime_30m_"):]
								proxy.df.f[proxy.df.num_fields].dyn_op = 23
							}
							proxy.df.f[proxy.df.num_fields].map_id = val
							term["script"] = field
							proxy.df.state = 1
							proxy.df.num_fields++
							field_ok = false
						}
					}
					if field_ok {
						var nativeField dynField
						var ok bool
						if nativeField, ok = dynResNameToNameMap[proxy.df.table][field]; !ok {
							nativeField, ok = dynResNameToNameMap[0][field]
						}
						if ok {
							proxy.df.f[proxy.df.num_fields].map_id = val
							if nativeField.extract != nil {
								nativeField.extract(proxy, proxy.df.f[proxy.df.num_fields].map_id)
							}
							term["field"] = nativeField.name
							proxy.df.f[proxy.df.num_fields].dyn_op = nativeField.dyn_op
							proxy.df.state = 1
							proxy.df.num_fields++
							if geohash_ok {
								vv["terms"] = vv["geohash_grid"]
								delete(vv, "geohash_grid")
								m[k] = vv
								delete(term, "precision")
							}
						}
					}
					if aggs_ok {
						proxy.parseJsonMapForDynFields(aggs)
						mapCalled = true
					}
				}
			}
			if !mapCalled {
				proxy.parseJsonMapForDynFields(vv)
			} else {
				if proxy.df.state == 1 {
				}
				proxy.df.state = 0
			}
			break
		default:
		}
	}
}

func (proxy *DataSourceProxy) ParseTeamsConfig(s string) {
	file, err := os.Open(s)
	var txtlines []string
	if err != nil {
		logger.Error("[TD]Failed to load teams.cfg")
		return
	}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		txtlines = append(txtlines, scanner.Text())
	}
	file.Close()
	for _, eachline := range txtlines {
		sub := strings.Split(eachline, ",")
		if teamId, err := strconv.Atoi(sub[0]); err == nil {
			if grpId, err := strconv.Atoi(sub[1]); err == nil {
				logger.Info("TeamId: " + sub[0] + ", GrpId: " + sub[1])
				index := teams[teamId].grpCount
				teams[teamId].grp = make([]int, 2048)
				teams[teamId].grp[index] = grpId
				teams[teamId].grpCount = teams[teamId].grpCount + 1
				teamsConfigured++
			}
		}
	}
}

func (proxy *DataSourceProxy) initializeTDResolutionDefinition() {
	lock.Lock()
	firstTime = true
	if td_res_init == 1 {
		logger.Error("[TD]Initialization already ongoing!!")
		lock.Unlock()
		return
	}
	var err error
	db, err = ip2location.OpenDB(proxy.cfg.ProvisioningPath + "/" + proxy.cfg.GeoMapDB)
	if err != nil {
		logger.Error("[TD]Failed to initialize DB, error:  " + err.Error() + ", path: " + proxy.cfg.ProvisioningPath + "/" + proxy.cfg.GeoMapDB)
		lock.Unlock()
		return
	}
	deviceNameMap = make(map[string]string)
	deviceGroupMap = make(map[string]string)
	deviceDescription = make(map[string]string)
	deviceUptime = make(map[string]int)
	javaSessionUN = make(map[string]string)
	reverseMapJavaUN = make(map[string]string)
	reverseMapDN = make(map[string]string)
	hostNameMap = make(map[string]string)
	ipMap = make(map[string]string)
	userNameMap = make(map[string]string)
	geoIPMap = make(map[string]string)
	reverseMapHN = make(map[string]string)
	reverseMapUN = make(map[string]string)
	reverseMapGI = make(map[string]string)
	reverseMapSF1 = make(map[string]string)
	reverseMapSF2 = make(map[string]string)
	if res_entry_start_time == 0 {
		res_entry_start_time = uint64(((time.Now().Unix() * 1000) - PRIMARY_MINING_WINDOW))
		res_entry_last_time = uint64((time.Now().Unix() * 1000))
	} else {
		res_entry_start_time = res_entry_last_time
		res_entry_last_time = uint64((time.Now().Unix() * 1000))
	}
	proxy.createConnQuery()
	proxy.createDockerQuery()

	enumDir := proxy.cfg.ProvisioningPath + "/definitions"
	proxy.loadAllEnums(enumDir)

	if proxy.cfg.PreNameResList != "" {
		proxy.GetFieldResolution(proxy.cfg.PreNameResList, res_entry_start_time, res_entry_last_time)
		logger.Info("Default Network configured for resolution", proxy.cfg.PreNameResList)
	}
	proxy.GetSensorDetails()
	lastSensorDetailRefresh = time.Now().Unix() + 60
	lastDeviceDetailRefresh = time.Now().Unix() + 60
	teamGrpConfig := proxy.cfg.ProvisioningPath + "/teams.cfg"
	proxy.ParseTeamsConfig(teamGrpConfig)

	td_res_init = 1
	lock.Unlock()
	logger.Error("[TD]Initialization successfully done!!")
}

// This function is called when the grafana UI makes certain query tothe db
// Here we tap and process the query IFF we find a certain pattern of field
// that needs dynamic resolution in the to or fro path from db
func (proxy *DataSourceProxy) ExtractDynamicFieldsAndManiulate() {
	var buffer []byte
	var err error
	if proxy.ctx.Req.Request.Body != nil {
		buffer, err = ioutil.ReadAll(proxy.ctx.Req.Request.Body)
		if err == nil {
			//			if !(strings.Contains(string(buffer), "dyn-res-")) {
			//				proxy.ctx.Req.Request.Body = ioutil.NopCloser(bytes.NewBuffer(buffer))
			//				return
		} else {
			return
		}
	}
	if td_res_init == 0 {
		proxy.initializeTDResolutionDefinition()
	}
	if td_res_init == 0 {
		return
	}

	var filter string
	filter = ""
	// logger.Info("Logged in context OrgId: " + strconv.Itoa(int(proxy.ctx.OrgId)) + ", UserId: " + strconv.Itoa(int(proxy.ctx.UserId)))
	if teamsConfigured > 0 {
		for i := 0; i < len(proxy.ctx.Teams); i++ {
			teamId := proxy.ctx.Teams[i]
			if filter == "" && teams[teamId].grpCount > 0 {
				filter = "("
			}
			for j := 0; j < teams[teamId].grpCount; j++ {
				if len(filter) > 5 {
					filter = filter + " OR "
				}
				filter = filter + "i_groupId:" + strconv.Itoa(teams[teamId].grp[j])
			}
		}
	}
	if filter != "" {
		filter = filter + ")"
	}
	proxy.df.filter = filter

	// logger.Info("[TD]Extracting dynamic fields & resolving the request")
	//	logger.Info("[TD]Before massage " + string(buffer))
	res := bytes.SplitN([]byte(buffer), []byte("\n"), 16)
	jsonMap := make(map[string]interface{})
	proxy.df.vpnClientIp = ""
	proxy.df.vpnClientMap = make(map[string]vpnRec)
	var new_bytes []byte
	var str_bytes string
	lock.RLock()
	defer lock.RUnlock()

	for _, m := range res {
		if len(m) < 2 {
			continue
		}
		err = json.Unmarshal([]byte(m), &jsonMap)
		if err != nil {
			logger.Error("[TD]Unmarshalling failed, json:")
			logger.Error(string(m))
			return
		}
		proxy.parseJsonMapForDynFields(jsonMap)
		new_bytes, _ = json.Marshal(jsonMap)
		str_bytes = str_bytes + string(new_bytes) + "\n"
		jsonMap = nil
	}
	proxy.df.dockerServiceMapResponse = ""
	if proxy.df.table == constGranularServerProcess && proxy.df.num_fields > 1 && proxy.df.dockerRequest.service.serviceMapId > 0 {
		logger.Info("[TD]Docker service map enabled")
		run_once = 0
		proxy.df.healthMap = make(map[string]DockerTierHealth)
		proxy.df.dockerServiceMapResponse = `"aggregations":{"` + strconv.Itoa(proxy.df.dockerRequest.service.serviceMapId) + `":{"doc_count_error_upper_bound":0,"sum_other_doc_count":0,"buckets":[`
		proxy.buildDockerServiceHierarchy(uint64(proxy.df.gte), uint64(proxy.df.lte), proxy.df.dockerRequest.query)
		proxy.df.dockerServiceMapResponse = proxy.df.dockerServiceMapResponse + `]}},"status":200}]}`
	} else if strings.Contains(string(buffer), "dyn-res-vpn-") {
		logger.Info("[TD]VPN metric corelation enabled")
		vpnNetwork := strings.Replace(proxy.cfg.PreNameResList, "hostIp", "clientIp", -1)
		proxy.corelateVPNTransactions(uint64(proxy.df.gte), uint64(proxy.df.lte), proxy.df.vpnClientMap, vpnNetwork)
	}
	// logger.Info("[TD]After  massage " + str_bytes)
	body := ioutil.NopCloser(bytes.NewBuffer([]byte(str_bytes)))
	proxy.ctx.Req.Request.Body = body
	proxy.ctx.Req.Request.ContentLength = int64(len(str_bytes))
	proxy.ctx.Req.Request.Header.Set("Content-Length", strconv.Itoa(len(str_bytes)))

	return
}

const (
	PRIMARY_MINING_WINDOW   = (72 * 60 * 60 * 1000)
	SECONDARY_MINING_WINDOW = (25 * 60 * 60 * 1000)
)

const (
	constGranularVpnTable      = 15
	constGranularDiskUsage     = 19
	constGranularCpuUsage      = 20
	constGranularContainerApp  = 21
	constGranularServerProcess = 34
	constGranularServerInfra   = 35
)

func (proxy *DataSourceProxy) GetQueryString(ds *models.DataSource, cfg *setting.Cfg, orgId int64, qString string) (*DataSourceProxy, string) {
	plugin, ok := plugins.DataSources[ds.Type]
	if !ok {
		logger.Error("Report: Unable to find datasource plugin")
	}

	req, err := http.NewRequest("POST", "", bytes.NewBuffer([]byte(qString)))
	if err != nil {
		logger.Error(fmt.Sprintf("%s", err))
	}

	mctx := macaron.Context{}
	sInUsr := models.SignedInUser{OrgId: orgId}
	ct := models.ReqContext{&mctx, &sInUsr, nil, false, false, false, false, nil}
	ct.Req = macaron.Request{Request: req}

	newProxy, err := NewDataSourceProxy(ds, plugin, &ct, "_msearch", cfg)
	if err != nil {
		if errors.Is(err, datasource.URLValidationError{}) {
			log.Fatalln(400, fmt.Sprintf("Invalid data source URL: %q", ds.Url), err)
		} else {
			log.Fatalln(500, "Failed creating data source proxy", err)
		}
		return nil, ""
	}
	newProxy.ExtractDynamicFieldsAndManiulate()
	buf := new(bytes.Buffer)
	buf.ReadFrom(newProxy.ctx.Req.Request.Body)
	return newProxy, buf.String()
}

func (proxy *DataSourceProxy) GetMassagedData(jsonMap *map[string]interface{}, ds *models.DataSource, cfg *setting.Cfg, qString string) {
	refreshCycle := false
REFRESH_REPORT:
	proxy.parseJsonMapForDynFields(*jsonMap)
	if !refreshCycle && proxy.RefreshHostResolutionList() {
		refreshCycle = true
		goto REFRESH_REPORT
	}
}

func (proxy *DataSourceProxy) RefreshHostResolutionList() bool {
	proxy.df.oldResolved = proxy.df.resolved
	proxy.GetFieldResolution(proxy.df.unresolvedHosts, uint64((time.Now().Unix()*1000)-SECONDARY_MINING_WINDOW), uint64((time.Now().Unix() * 1000)))
	if (proxy.df.resolved-proxy.df.oldResolved) > 10 || (proxy.df.oldResolved == 0 && proxy.df.resolved > 1) {
		logger.Info("Resolution data stale, forcing a refresh")
		return true
	}
	return false
}

// This function gets called after a response from the db
// Here we resolve all the fields that need a resolution before being presented to the user
func (proxy *DataSourceProxy) ResolveDynamicFields(r *http.Response) {
	if td_res_init == 0 {
		return
	}
	// logger.Info("[TD]Resolving the dynamic fields in the response")
	var reader io.ReadCloser
	var err error
	var body []byte
	var gzip_enabled int

	switch r.Header.Get("Content-Encoding") {
	case "gzip":
		reader, err = gzip.NewReader(r.Body)
		gzip_enabled = 1
		defer reader.Close()
	default:
		reader = r.Body
	}

	body, err = ioutil.ReadAll(reader) //Read html
	if err != nil {
		logger.Error("[TD]Reading response failed")
		return
	}
	err = r.Body.Close()
	if err != nil {
		return
	}
	if res_entry_start_time == 0 {
		res_entry_start_time = uint64(((time.Now().Unix() * 1000) - PRIMARY_MINING_WINDOW))
		res_entry_last_time = uint64((time.Now().Unix() * 1000))
	} else {
		res_entry_start_time = res_entry_last_time
		res_entry_last_time = uint64((time.Now().Unix() * 1000))
	}

	res := bytes.SplitN(body, []byte("\n"), 16)
	jsonMap := make(map[string]interface{})
	str_bytes := ""
	refreshCycle := false

	if lastSensorDetailRefresh < time.Now().Unix() && !sensorRefreshInProgress {
		lockRefresh.Lock()
		sensorRefreshInProgress = true
		lastSensorDetailRefresh = time.Now().Unix() + 300
		logger.Info("Refreshing sensor details")
		proxy.GetSensorDetails()
		sensorRefreshInProgress = false
		lockRefresh.Unlock()
	}
REFRESH:
	if proxy.df.table == constGranularServerProcess && proxy.df.num_fields > 1 && proxy.df.dockerRequest.service.serviceMapId > 0 {
		payload_index := strings.Index(string(body), `"aggregations":{`)
		if payload_index >= 0 {
			str_bytes = string(body)[0:payload_index] + proxy.df.dockerServiceMapResponse
		}
	} else {
		lock.Lock()
		str_bytes = ""
		proxy.df.unresolvedHosts = ""
		proxy.df.unresolvedHostCount = 0
		for _, m := range res {
			err = json.Unmarshal([]byte(m), &jsonMap)
			if err != nil {
				logger.Error("[TD]Unmarshaling JSON response failed, json:")
				logger.Error(string(m))
				lock.Unlock()
				return
			}
			proxy.parseJsonMapForDynFields(jsonMap)
			new_bytes, _ := json.Marshal(jsonMap)
			str_bytes = str_bytes + string(new_bytes) + "\n"
			jsonMap = nil
		}
		lock.Unlock()
	}
	if proxy.df.unresolvedHosts != "" && !refreshCycle {
		lock.Lock()
		if proxy.RefreshHostResolutionList() {
			refreshCycle = true
			lock.Unlock()
			goto REFRESH
		}
		lock.Unlock()
	}
	var l int
	var reader_1 io.Reader
	if gzip_enabled == 1 {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write([]byte(str_bytes)); err != nil {
			logger.Error("[TD]Failed in resolving dynamic fields")
			return
		}
		if err := zw.Close(); err != nil {
			logger.Error("[TD]Failed in resolving dynamic fields")
			return
		}
		l = len(buf.Bytes())
		reader_1 = bytes.NewReader(buf.Bytes())
	} else {
		l = len(str_bytes)
		reader_1 = bytes.NewReader([]byte(str_bytes))
	}

	bodyIO := ioutil.NopCloser(reader_1)
	r.Body = bodyIO
	// r.ContentLength = int64(len(buf.Bytes()))
	r.ContentLength = int64(l)
	r.Header.Set("Content-Length", strconv.Itoa(l))
	return
}

const (
	constClientIp                    = 1
	constClientTransportBytes        = 2
	constServerTransportBytes        = 3
	constServerResponseTime          = 4
	constClientRetransmissionPackets = 5
	constServerRetransmissionPackets = 6
	constAppName                     = 7
	constHostName                    = 8
	constContainerId                 = 9
	constProcessName                 = 10
	constDiskIoReadBytes             = 11
	constDiskIoWriteBytes            = 12
	constCpuUtil                     = 13
	constMemUsed                     = 14
	constVmTotal                     = 15
	constThreadCount                 = 16
	constSensorId                    = 17
	constSensorName                  = 18
	constSensorMachineIps            = 19
	constInterfaceSensorId           = 20
	constInterfaceId                 = 21
	constInterfaceName               = 22
	constAppId                       = 23
	constAppDescription              = 24
	constSiteSeq                     = 25
	constSite                        = 26
	constCommunity                   = 27
	constGeoLat                      = 28
	constGeoLon                      = 29
	constInfraMonHostIPv4            = 30
	constInfraMonHostIPv6            = 31
	constInfraMonHostName            = 32
	constInfraMonDeviceIp            = 33
	constInfraMonDeviceSysName       = 34
	constInfraMonDeviceAliasName     = 35
	constInfraMonDeviceDescription   = 36
	constJavaSessionId               = 37
	constJavaSessionUsername         = 38
	constDeviceInterfaceId           = 39
	constDeviceInterfaceName         = 40
	constDeviceInterfaceSpeed        = 41
	constInfraMonDeviceUptime        = 42
	constInvTS                       = 50
	constInvSubType                  = 51
	constInvHostIp                   = 52
	constInvData                     = 53
	constGroupSeq                    = 54
	constGroupTeamId                 = 55
)

const (
	constAppAggregationMessageId = 125
)

var connQuery string
var dockerQuery string

func (proxy *DataSourceProxy) createDockerQuery() {
	metricFieldSet := [6]string{"diskIoReadBytes", "diskIoWriteBytes", "cpuUtil", "memUsed", "vmTotal", "threadCount"}
	orderByFieldSet := [4]string{"appName", "hostName", "containerId", "processName"}
	for i := constAppName; i <= constThreadCount; i++ {
		collectionHandler[i] = handleBucketCallback
	}
	dockerQuery = proxy.createQuery(metricFieldSet[:], orderByFieldSet[:], constAppName)
}

func (proxy *DataSourceProxy) createConnQuery() {
	metricFieldSet := [5]string{"clientTransportBytes", "serverTransportBytes", "serverResponseTime", "clientRetransmissionPackets", "serverRetransmissionPackets"}
	orderByFieldSet := [1]string{"clientIp"}
	connQuery = proxy.createQuery(metricFieldSet[:], orderByFieldSet[:], constClientIp)
}

func (proxy *DataSourceProxy) createQuery(metrics []string, terms []string, start_index int) string {
	var query string
	i := start_index
	var number_of_closing_brackets int
	for _, m := range terms {
		query = query + `"aggs":{"` + strconv.Itoa(i) + `":{`
		query = query + `"terms":{"field":"` + string(m) + `","size":100,"order":{"_key":"desc"},"min_doc_count":1,"missing":"0"},`
		i++
		number_of_closing_brackets++
	}
	first_loop := i
	query = query + `"aggs":{`
	for _, m := range metrics {
		if i > first_loop {
			query = query + `,`
		}
		query = query + `"` + strconv.Itoa(i) + `":{"sum":{"field":"` + string(m) + `"}}`
		i++
	}
	query = query + `}`
	for i = 0; i < number_of_closing_brackets; i++ {
		query = query + `}}`
	}
	return query
}

func (proxy *DataSourceProxy) buildDockerServiceHierarchy(start_time uint64, end_time uint64, query string) {
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"granular_server_process"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"` + query + `"}}]}},` + dockerQuery + `}`
	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	proxy.executeQuery(bulkRequest)
	for key, value := range proxy.df.healthMap {
		for _, child := range value.childName {
			if h, ok := proxy.df.healthMap[child]; ok {
				proxy.buildDockerServiceResponse(&value, &h)
			} else if h, ok := proxy.df.healthMap[key+child]; ok {
				proxy.buildDockerServiceResponse(&value, &h)
			}
		}
	}
}

func (proxy *DataSourceProxy) corelateVPNTransactions(start_time uint64, end_time uint64, vpn map[string]vpnRec, clientNw string) {
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"granular_connection"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"(` + clientNw + `)"}}]}},` + connQuery + `}`
	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	proxy.executeQuery(bulkRequest)
}

// following function caches the inventory for configured addresses (currently hardcoded) for last 72 hours
// this will provide resolutions for host IPs, and further down will provide user resolutions &
// flag resolutions and more
func (proxy *DataSourceProxy) GetFieldResolution(hosts string, start_time uint64, end_time uint64) {
	if hosts == "" {
		return
	}
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"granular_inventory_v1"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"(` + hosts + `) AND inventoryType:2"}}]}},"aggs":{"50":{"terms":{"field":"ts","size":100,"order":{"_key":"asc"},"min_doc_count":1},"aggs":{"51":{"terms":{"field":"inventorySubType","size":100,"order":{"_count":"desc"},"min_doc_count":1},"aggs":{"52":{"terms":{"field":"hostIp","size":100,"order":{"_count":"desc"},"min_doc_count":1},"aggs":{"53":{"terms":{"field":"inventory","size":100,"order":{"_count":"desc"},"min_doc_count":1},"aggs":{}}}}}}}}}}`

	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	proxy.executeQuery(bulkRequest)
}

var sensorName [20480]string
var sensorCount uint32

var interfaceName [2148]string
var interfaceCount uint32

func handleTeamsData(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if f, ok := bucket["key"].(float64); ok {
		if index == constGroupSeq {
			handlerBucket.val64 = uint64(f)
		} else if index == constGroupTeamId {
			groupSeq := int(proxy.df.nodeData[constGroupSeq].val64)
			teamId := int(uint64(f))
			if teamId > 0 {
				index := teams[teamId].grpCount
				if index == 0 {
					teams[teamId].grp = make([]int, 2048)
				}
				teams[teamId].grp[index] = groupSeq
				teams[teamId].grpCount = teams[teamId].grpCount + 1
				logger.Info("Dynamic update TeamId: " + strconv.Itoa(teamId) + ", GrpId: " + strconv.Itoa(groupSeq) + ", Index = " + strconv.Itoa(index))
				teamsConfigured++
			}
		}
	}
}

func handleDeviceDetail(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if s, ok := bucket["key"].(string); ok {
		if index == constInfraMonDeviceIp {
			handlerBucket.valstr = s
		} else if index == constInfraMonDeviceSysName {
			if proxy.cfg.ShortFormRes {
				ip := proxy.df.nodeData[constInfraMonDeviceIp].valstr
				deviceNameMap[ip] = s
				reverseMapDN[deviceNameMap[ip]] = ip
			} else {
				ip := proxy.df.nodeData[constInfraMonDeviceIp].valstr
				deviceNameMap[ip] = ip + "-" + s
				reverseMapDN[deviceNameMap[ip]] = ip
			}
			proxy.df.nodeData[constInfraMonDeviceSysName].valstr = ""
		} else if index == constInfraMonDeviceAliasName && s != "" {
			if proxy.cfg.ShortFormRes {
				ip := proxy.df.nodeData[constInfraMonDeviceIp].valstr
				deviceNameMap[ip] = s
				reverseMapDN[deviceNameMap[ip]] = ip
			} else {
				ip := proxy.df.nodeData[constInfraMonDeviceIp].valstr
				deviceNameMap[ip] = ip + "-" + s
				reverseMapDN[deviceNameMap[ip]] = ip
			}
			proxy.df.nodeData[constInfraMonDeviceAliasName].valstr = ""
		} else if index == constInfraMonDeviceDescription && s != "" {
			ip := proxy.df.nodeData[constInfraMonDeviceIp].valstr
			deviceDescription[ip] = s
		}
	} else if f, ok := bucket["key"].(float64); ok {
		if index == constInfraMonDeviceUptime {
			ip := proxy.df.nodeData[constInfraMonDeviceIp].valstr
			deviceUptime[ip] = int(f)
		}
	}
}

func handleJavaSessionDetail(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if s, ok := bucket["key"].(string); ok {
		if index == constJavaSessionId {
			handlerBucket.valstr = s
		} else if index == constJavaSessionUsername {
			sessionId := proxy.df.nodeData[constJavaSessionId].valstr
			javaSessionUN[sessionId] = s
			reverseMapJavaUN[javaSessionUN[sessionId]] = sessionId
			proxy.df.nodeData[constJavaSessionUsername].valstr = ""
		} else {
		}
	}
}

func handleSensorDetail(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if f, ok := bucket["key"].(float64); ok {
		if index == constSensorId || index == constInterfaceId || index == constAppId || index == constSiteSeq || index == constGeoLat || index == constGeoLon {
			if index == constGeoLat || index == constGeoLon {
				handlerBucket.val64 = uint64(uint8(f))
			} else if index == constSensorId {
				handlerBucket.val64 = uint64(uint16(f))
			} else {
				handlerBucket.val64 = uint64(f)
			}
		}
		if index == constGeoLon {
			var key string
			var s string
			if proxy.df.nodeData[constCommunity].valstr == "Server" {
				key = "geoFormatServerSite"
			} else if proxy.df.nodeData[constCommunity].valstr == "Host" {
				key = "geoFormatHostSite"
			} else {
				key = "geoFormatClientSite"
			}
			s = Encode(float64(int8(proxy.df.nodeData[constGeoLat].val64)), float64(int8(proxy.df.nodeData[constGeoLon].val64)), 9)
			fieldIdMap[key][int(proxy.df.nodeData[constSiteSeq].val64)] = s
			fieldEnumMap[key][s] = int(proxy.df.nodeData[constSiteSeq].val64)
		}
	} else if s, ok := bucket["key"].(string); ok {
		var id int
		var key string
		if index == constSensorName {
			id = constSensorId
			key = "sensorId"
		} else if index == constInterfaceName {
			id = constInterfaceId
			key = "interfaceId"
		} else if index == constAppDescription {
			id = constAppId
			key = "application"
		} else if index == constCommunity {
			handlerBucket.valstr = s
			if s == "Server" {
				key = "serverSite"
			} else {
				key = "clientSite"
			}
			id = constSiteSeq
			s = proxy.df.nodeData[constSite].valstr
		} else if index == constSite {
			handlerBucket.valstr = s
		} else if index == constInfraMonHostName {
			if proxy.df.nodeData[constInfraMonHostIPv4].valstr != "" {
				reverseMapHN[s] = proxy.df.nodeData[constInfraMonHostIPv4].valstr
				ipMap[proxy.df.nodeData[constInfraMonHostIPv4].valstr] = s
			} else if proxy.df.nodeData[constInfraMonHostIPv6].valstr != "" {
				if !proxy.cfg.ResolveWithPeerIP {
					reverseMapHN[s] = proxy.df.nodeData[constInfraMonHostIPv6].valstr
					ipMap[proxy.df.nodeData[constInfraMonHostIPv6].valstr] = s
				}
			}
		} else {
			handlerBucket.valstr = s
		}
		if id != 0 {
			enum := fieldEnumMap[key][s]
			if enum == 0 {
				fieldIdMap[key][int(proxy.df.nodeData[id].val64)] = s
				fieldEnumMap[key][s] = int(proxy.df.nodeData[id].val64)
			} else {
				// retaining the very first configuration
				fieldIdMap[key][int(proxy.df.nodeData[id].val64)] = s
			}
			if id == constSensorId {
				sensorName[proxy.df.nodeData[id].val64] = s
			} else if id == constAppId {
				enum := fieldEnumMap["25-"+key][s]
				if enum == 0 {
					fieldIdMap["25-"+key][int(proxy.df.nodeData[id].val64)] = s
					fieldEnumMap["25-"+key][s] = int(proxy.df.nodeData[id].val64)
				} else {
					// retaining the very first configuration
					fieldIdMap["25-"+key][int(proxy.df.nodeData[id].val64)] = s
				}
			}
		}
	} else {
		logger.Info("Non string is coming here for index " + strconv.Itoa(index))
	}
}

func handleSnmpInterface(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if s, ok := bucket["key"].(float64); ok {
		handlerBucket.val64 = uint64(s)
	}
}

func handleSnmpInterfaceName(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if s, ok := bucket["key"].(string); ok {
		fieldIdMap[proxy.df.vpnClientIp][int(proxy.df.nodeData[constDeviceInterfaceId].val64)] = s
		fieldEnumMap[proxy.df.vpnClientIp][s] = int(proxy.df.nodeData[constDeviceInterfaceId].val64)
	}
}

func handleSnmpInterfaceSpeed(proxy *DataSourceProxy, bucket map[string]interface{}, index int, handlerBucket *BucketHandlerDefinition) {
	if s, ok := bucket["key"].(float64); ok {
		handlerBucket.val64 = uint64(s)
	}
}

func (proxy *DataSourceProxy) GetEndpointServiceName(deviceIp string) {
}

func (proxy *DataSourceProxy) GetDeviceInterfaces(deviceIp string) {
	collectionHandler[39] = handleSnmpInterface
	collectionHandler[40] = handleSnmpInterfaceName
	collectionHandler[41] = handleSnmpInterfaceSpeed
	bulkRequest3 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"mib-ifxentry*"}`
	bulkRequest0 := `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"`
	bulkRequest2 := `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"deviceIp:` + deviceIp + `"}}]}},"aggs":{"39":{"terms":{"field":"i_row_index","size":1000,"order":{"_key":"asc"},"min_doc_count":1},"aggs":{"40":{"terms":{"field":"i_ifName","size":1,"order":{"_count":"desc"},"min_doc_count":1},"aggs":{"41":{"terms":{"field":"ifSpeed","size":1,"order":{"_count":"desc"},"min_doc_count":1},"aggs":{}}}}}}}}`

	end_time := uint64((time.Now().Unix() * 1000))
	start_time := end_time - (1800000)

	bulkRequest1 := strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10)
	bulkRequest := bulkRequest3 + "\n" + bulkRequest0 + bulkRequest1 + bulkRequest2 + "\n"
	proxy.executeQuery(bulkRequest)

	collectionHandler[39] = nil
	collectionHandler[40] = nil
	collectionHandler[41] = nil
}

func getStringFormatInputSnmp(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if proxy.df.vpnClientIp == "" || key == "*" || key == "0" {
		return key
	}
	key_val, ok := strconv.Atoi(key)
	if proxy.df.vpnClientIp != "" && fieldIdMap[proxy.df.vpnClientIp] == nil {
		fieldIdMap[proxy.df.vpnClientIp] = make(map[int]string)
		fieldEnumMap[proxy.df.vpnClientIp] = make(map[string]int)
		lockRefresh.Lock()
		proxy.GetDeviceInterfaces(proxy.df.vpnClientIp)
		lockRefresh.Unlock()
	}
	if unResolve {
		if fieldEnumMap[proxy.df.vpnClientIp][key] == 0 {
			return key
		}
		return strconv.Itoa(fieldEnumMap[proxy.df.vpnClientIp][key])
	}
	if ok == nil {
		newKey := fieldIdMap[proxy.df.vpnClientIp][key_val]
		if newKey != "" {
			return newKey
		}
	}
	return key
}

func (proxy *DataSourceProxy) GetSensorDetails() {
	collectionHandler[17] = handleSensorDetail
	collectionHandler[18] = handleSensorDetail
	collectionHandler[19] = handleSensorDetail
	collectionHandler[20] = handleSensorDetail
	collectionHandler[21] = handleSensorDetail
	collectionHandler[22] = handleSensorDetail
	collectionHandler[23] = handleSensorDetail
	collectionHandler[24] = handleSensorDetail
	collectionHandler[25] = handleSensorDetail
	collectionHandler[26] = handleSensorDetail
	collectionHandler[27] = handleSensorDetail
	collectionHandler[28] = handleSensorDetail
	collectionHandler[29] = handleSensorDetail
	collectionHandler[30] = handleSensorDetail
	collectionHandler[31] = handleSensorDetail
	collectionHandler[32] = handleSensorDetail
	collectionHandler[33] = handleDeviceDetail
	collectionHandler[34] = handleDeviceDetail
	collectionHandler[35] = handleDeviceDetail
	collectionHandler[36] = handleDeviceDetail
	collectionHandler[42] = handleDeviceDetail
	collectionHandler[37] = handleJavaSessionDetail
	collectionHandler[38] = handleJavaSessionDetail
	collectionHandler[54] = handleTeamsData
	collectionHandler[55] = handleTeamsData

	bulkRequest0 := `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"sensor_machine_details"}`
	bulkRequest1 := `{"size":0,"aggs":{"17":{"terms":{"field":"sensorId","size":10000,"min_doc_count":1},"aggs":{"18":{"terms":{"field":"sensorName","size":200,"min_doc_count":1},"aggs":{"19":{"terms":{"field":"machineIps","size":200,"min_doc_count":1},"aggs":{}}}}}}}}`
	bulkRequest := bulkRequest0 + "\n" + bulkRequest1 + "\n"
	proxy.executeQuery(bulkRequest)

	bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"sensor_interface_details"}`
	bulkRequest1 = `{"size":0,"aggs":{"20":{"terms":{"field":"sensorId","size":10000,"min_doc_count":1},"aggs":{"21":{"terms":{"field":"interfaceId","size":200,"min_doc_count":1},"aggs":{"22":{"terms":{"field":"interfaceName","size":200,"min_doc_count":1},"aggs":{}}}}}}}}`
	bulkRequest = bulkRequest0 + "\n" + bulkRequest1 + "\n"
	proxy.executeQuery(bulkRequest)

	if proxy.cfg.ResolveWithPeerIP {
		end_time := uint64((time.Now().Unix() * 1000))
		start_time := end_time - (3600000)
		bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"static_host_ip_addr_det"}`
		bulkRequest1 = `{"size":0,"query":{"bool":{"filter":[{"range":{"d_lastActive":{"gte":"` + strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10) + `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"*"}}]}},"sort":{"d_lastActive":{"order":"desc","unmapped_type":"boolean"}},"aggs":{"30":{"terms":{"field":"i_ipv4","size":40000,"min_doc_count":1},"aggs":{"31":{"terms":{"field":"deviceIp","size":10,"min_doc_count":1,"missing":"0.0.0.0"},"aggs":{"32":{"terms":{"field":"hostName","size":1,"min_doc_count":1},"aggs":{}}}}}}}}`
	} else {
		bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"host_server_details"}`
		bulkRequest1 = `{"size":0,"aggs":{"30":{"terms":{"field":"ipv4","size":10000,"min_doc_count":1},"aggs":{"31":{"terms":{"field":"ipv6","size":1,"min_doc_count":1,"missing":"::"},"aggs":{"32":{"terms":{"field":"hostName","size":2,"min_doc_count":1},"aggs":{}}}}}}}}`
	}

	bulkRequest = bulkRequest0 + "\n" + bulkRequest1 + "\n"
	proxy.executeQuery(bulkRequest)

	if proxy.cfg.MultiTenancy && proxy.ctx.OrgId != 1 {
		bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":org_' + strconv.FormatInt(proxy.ctx.OrgId, 10) + '"_discovery*"}`
	} else {
		bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"discovery*"}`
	}
	end_time := uint64((time.Now().Unix() * 1000))
	start_time := end_time - (3600000 * 24 * 7)
	bulkRequest1 = `{"size":0,"query":{"bool":{"filter":[{"range":{"ts":{"gte":"` + strconv.FormatUint(start_time, 10) + `","lte":"` + strconv.FormatUint(end_time, 10) + `","format":"epoch_millis"}}},{"query_string":{"analyze_wildcard":true,"query":"_exists_:i_sysName"}}]}},"aggs":{"33":{"terms":{"field":"deviceIp","size":16000,"min_doc_count":1},"aggs":{"34":{"terms":{"field":"i_sysName","size":1,"min_doc_count":1,"missing":"-"},"aggs":{"35":{"terms":{"field":"i_aliasName","size":1,"min_doc_count":1, "missing":"-"},"aggs":{"36":{"terms":{"field":"description","size":1,"min_doc_count":1, "missing":"-"},"aggs":{"42":{"terms":{"field":"i_uptime","size":1,"min_doc_count":1, "missing":"0"}, "aggs":{}}}}}}}}}}}}`

	bulkRequest = bulkRequest0 + "\n" + bulkRequest1 + "\n"
	proxy.executeQuery(bulkRequest)
	lastDeviceDetailRefresh = time.Now().Unix() + 600
	//	}

	bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"user_session_det"}`
	bulkRequest1 = `{"size":0,"aggs":{"37":{"terms":{"field":"i_id","size":500,"min_doc_count":1},"aggs":{"38":{"terms":{"field":"i_username","size":1,"min_doc_count":1,"missing":"::"},"aggs":{}}}}}}`

	bulkRequest = bulkRequest0 + "\n" + bulkRequest1 + "\n"
	proxy.executeQuery(bulkRequest)

	proxy.loadDefaultSites()

	if proxy.refreshTeams == true {
		bulkRequest0 = `{"search_type":"query_then_fetch","ignore_unavailable":true,"index":"service_definitions"}`
		bulkRequest1 = `{"size":0,"aggs":{"54":{"terms":{"field":"seq","size":500,"min_doc_count":1},"aggs":{"55":{"terms":{"field":"teamId","size":1,"min_doc_count":1,"missing":"0"},"aggs":{}}}}}}`
		bulkRequest = bulkRequest0 + "\n" + bulkRequest1 + "\n"
		proxy.executeQuery(bulkRequest)
		proxy.refreshTeams = false
	}

	collectionHandler[17] = nil
	collectionHandler[18] = nil
	collectionHandler[19] = nil
	collectionHandler[20] = nil
	collectionHandler[21] = nil
	collectionHandler[22] = nil
	collectionHandler[23] = nil
	collectionHandler[24] = nil
	collectionHandler[25] = nil
	collectionHandler[26] = nil
	collectionHandler[27] = nil
	collectionHandler[28] = nil
	collectionHandler[29] = nil
	collectionHandler[30] = nil
	collectionHandler[31] = nil
	collectionHandler[32] = nil
	collectionHandler[33] = nil
	collectionHandler[34] = nil
	collectionHandler[35] = nil
	collectionHandler[36] = nil
	collectionHandler[37] = nil
	collectionHandler[38] = nil
	collectionHandler[54] = nil
	collectionHandler[55] = nil
}

func (proxy *DataSourceProxy) sourceConfigFile(f string, firstTime bool) bool {
	if firstTime {
		return (proxy.getConfigFile(f))
	} else {
		return (proxy.refreshConfigFile(f))
	}
}

func (proxy *DataSourceProxy) loadDefaultSites() {
	if proxy.sourceConfigFile("defaultSites", firstTime) {
		f, err := os.Open(proxy.cfg.DataPath + "/defaultSites.bin")
		if err != nil {
			return
		}

		bufType := make([]byte, 1)
		bufSeq := make([]byte, 2)
		bufIPV4 := make([]byte, 4)
		bufIPV6 := make([]byte, 16)
		for {
			_, err := f.Read(bufType)
			if err != nil {
				break
			}
			_, err = f.Read(bufSeq)
			if err != nil {
				break
			}
			var seq uint16
			seq = uint16(bufSeq[1]) | uint16((uint16(bufSeq[0])<<8)&0xff00)
			if seq == 0 || (bufType[0] != 4 && bufType[0] != 6) {
				logger.Info("Junk sites seen, aborting..." + strconv.Itoa(int(seq)) + " " + strconv.Itoa(int(bufSeq[0])) + " " + strconv.Itoa(int(bufSeq[1])) + " " + strconv.Itoa(int(bufType[0])))
				break
			}
			ip := ""
			if bufType[0] == 4 {
				_, err = f.Read(bufIPV4)
				if err != nil {
					break
				}
				ip = strconv.Itoa(int(bufIPV4[0])) + "." + strconv.Itoa(int(bufIPV4[1])) + "." + strconv.Itoa(int(bufIPV4[2])) + ".0/24"
			} else {
				_, err = f.Read(bufIPV6)
				if err != nil {
					break
				}
				for i := 0; i < 12; i += 2 {
					ip += strconv.FormatInt(int64(bufIPV6[i]), 16) + strconv.FormatInt(int64(bufIPV6[i+1]), 16) + ":"
				}
				ip += "0:0/96"
			}
			//	logger.Info("loading default site, seq: " + strconv.Itoa(int(seq)) + ", site: " + ip)
			fieldIdMap["clientSite"][int(seq)] = ip
			fieldEnumMap["clientSite"][ip] = int(seq)
			fieldIdMap["serverSite"][int(seq)] = ip
			fieldEnumMap["serverSite"][ip] = int(seq)
		}

		f.Close()
	}
	var records = false
	if proxy.sourceConfigFile("serviceDef", firstTime) {
		csvFile, err := os.Open(proxy.cfg.DataPath + "/serviceDef.bin")
		if err != nil {
			return
		}
		defer csvFile.Close()
		csvLines, err := csv.NewReader(csvFile).ReadAll()
		if err != nil {
			logger.Info("Loading services, error while creating reader")
			return
		}
		var s string
		for _, line := range csvLines {
			if line[0] == "id" {
				continue
			}
			if len(line) < 5 {
				logger.Info("Received fewer items in csv of serviceDef")
				continue
			}
			logger.Info("Record: " + line[1] + " " + line[2] + " " + line[3] + " " + line[4] + " " + line[5])
			records = true
			if seq, ok := strconv.Atoi(line[1]); ok == nil {
				if line[3] == "server" {
					fieldIdMap["serverSite"][int(seq)] = line[2]
					fieldEnumMap["serverSite"][line[2]] = int(seq)
					if lat, ok := strconv.ParseFloat(line[4], 0); ok == nil {
						if lon, ok := strconv.ParseFloat(line[5], 0); ok == nil {
							s = Encode(lat, lon, 9)
							fieldIdMap["geoFormatServerSite"][int(seq)] = s
							fieldEnumMap["geoFormatServerSite"][s] = int(seq)
						}
					}
				} else if line[3] == "client" {
					fieldIdMap["clientSite"][int(seq)] = line[2]
					fieldEnumMap["clientSite"][line[2]] = int(seq)
					if lat, ok := strconv.ParseFloat(line[4], 0); ok == nil {
						if lon, ok := strconv.ParseFloat(line[5], 0); ok == nil {
							s = Encode(lat, lon, 9)
							fieldIdMap["geoFormatClientSite"][int(seq)] = s
							fieldEnumMap["geoFormatClientSite"][s] = int(seq)
						}
					}
				} else {
					fieldIdMap["hostSite"][int(seq)] = line[2]
					fieldEnumMap["hostSite"][line[2]] = int(seq)
					if lat, ok := strconv.ParseFloat(line[4], 0); ok == nil {
						if lon, ok := strconv.ParseFloat(line[5], 0); ok == nil {
							s = Encode(lat, lon, 9)
							fieldIdMap["geoFormatHostSite"][int(seq)] = s
							fieldEnumMap["geoFormatHostSite"][s] = int(seq)
						}
					}
				}
			}
		}
	}
	if records {
		proxy.refreshTeams = true
	}
	firstTime = false
}

// The function executes any given query string by passing the query to underlying db configured
func (proxy *DataSourceProxy) executeQuery(query string) {
	buf := bytes.NewBuffer([]byte(query))
	// Default HTTP verb is "POST"
	verb := "POST"

	// Default domain and port for Elasticsearch cluster (currently hardcoded)
	requestStr := proxy.targetUrl.String() + "/_msearch?max_concurrent_shard_requests=5"

	// Call the HTTP package's NewRequest() method
	req, err := http.NewRequest(verb, requestStr, buf)
	if err != nil {
		logger.Error("[TD]Inventory fetch request failed #1, err ", err)
		return
	}

	cfg := &tls.Config{InsecureSkipVerify: true}

	tr := &http.Transport{
		MaxIdleConns:    10,
		IdleConnTimeout: 30 * time.Second,
		TLSClientConfig: cfg,
	}

	req.SetBasicAuth(proxy.ds.BasicAuthUser, proxy.ds.DecryptedBasicAuthPassword())
	req.Header.Set("Content-Type", "application/json")
	// Instantiate a new client object
	client := &http.Client{Transport: tr}

	// Pass HTTP request to Elasticsearch client and check for errors
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("[TD]Inventory fetch request failed #2, err ", err)
		return
	}

	// Close the response body after operations are complete
	defer resp.Body.Close()

	var reader io.ReadCloser
	var body []byte

	switch resp.Header.Get("Content-Encoding") {
	case "gzip":
		reader, err = gzip.NewReader(resp.Body)
		defer reader.Close()
	default:
		reader = resp.Body
	}

	// Check that the server actual sent compressed data
	body, err = ioutil.ReadAll(reader)
	if err != nil {
		logger.Error("[TD]Failed to read response for query")
		return
	}
	// logger.Info("Json = " + string(body))
	// Parse out the response body and check for errors
	res := bytes.SplitN(body, []byte("\r"), 16)
	jsonMap := make(map[string]interface{})

	for _, m := range res {
		err = json.Unmarshal([]byte(m), &jsonMap)
		if err != nil {
			logger.Error("[TD]Unmarshaling JSON response failed during inventory fetch: " + string(m))
			continue
		}
		proxy.parseResponseAndExtractResolvedValues(jsonMap)
		jsonMap = nil
	}
}

func (proxy *DataSourceProxy) getAddressType(Ip string) string {
	var newIp string
	if index := strings.IndexByte(Ip, ':'); index > 0 && index < 5 {
		var last byte
		n, err := fmt.Sscanf(Ip, "%2x", &last)
		if n == 1 && err == nil && last == 255 {
			newIp = "mcast_v6"
		}
	} else if index := strings.IndexByte(Ip, '.'); index > 0 && index < 4 {
		var first byte
		var second byte
		var third byte
		var fourth byte
		n, err := fmt.Sscanf(Ip, "%d.%d.%d.%d", &fourth, &third, &second, &first)
		if n == 4 && err == nil && fourth >= 224 && fourth <= 239 {
			switch fourth {
			case 224:
				if third == 0 {
					if second == 0 {
						newIp = "mcast_local"
					} else if second == 1 {
						newIp = "mcast_internw_control"
					} else if second > 1 {
						newIp = "mcast_adhoc_blk_1"
					}
				} else if third == 3 || third == 4 {
					newIp = "mcast_adhoc_blk_2"
				}
				break
			case 232:
				newIp = "mcast_source_specific"
				break
			case 233:
				if third >= 252 && third <= 255 {
					newIp = "mcast_adhoc_blk_3"
				} else {
					newIp = "mcast_glop_addr"
				}
				break
			case 234:
				newIp = "mcast_uni_prefix_based"
				break
			case 239:
				newIp = "mcast_admin"
				if third == 255 && second == 255 {
					if first == 250 {
						newIp = "mcast_ssdp"
					} else if first == 253 {
						newIp = "mcast_slp"
					}
				}
				break
			default:
				newIp = "mcast"
			}
		}
	}
	if newIp != "" && newIp != Ip {
		hostNameMap[Ip] = newIp
		reverseMapHN[newIp] = Ip
	} else {
		if hostNameMap[Ip] == "" && db != nil {
			res, err := db.Get_domain(Ip)
			if err == nil && !strings.HasPrefix(res.Domain, "This is IP2Location") && !strings.HasPrefix(res.Domain, "This parameter is unavailable") {
				hostNameMap[Ip] = res.Domain
				reverseMapHN[res.Domain] = Ip
			}
		}
	}
	return newIp
}

func getServerNameMap(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve && key == "internet_ip" {
		return "0.0.0.0"
	} else if !unResolve && key == "0.0.0.0" {
		return "internet_ip"
	}
	return (getHostNameMap(proxy, op, key, unResolve))
}

func getDeviceUptime(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	newKey := deviceUptime[key]
	return strconv.Itoa(newKey)
}

func getDeviceName(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		if reverseMapDN[key] == "" {
			return key
		}
		return reverseMapDN[key]
	}
	newKey := deviceNameMap[key]
	if newKey != "" {
		return newKey
	}
	return key
}

func findIP(input string) string {
	numBlock := "(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])"
	regexPattern := numBlock + "\\." + numBlock + "\\." + numBlock + "\\." + numBlock
	regEx := regexp.MustCompile(regexPattern)
	return regEx.FindString(input)
}

func (proxy *DataSourceProxy) GetHostFromIP(op int, metric string, addAdapter bool) string {
	firstIp := findIP(metric)
	index := 0
	ip := ""
	if firstIp != "" {
		ip = ipMap[firstIp]
		index = strings.Index(metric, firstIp)
		if ip == "" {
			ip = "UnknownHostA"
		}
		if index != -1 {
			index += len(firstIp)
			if index < (len(metric) - 5) {
				secondIp := findIP(metric[index-1:])
				if secondIp != "" {
					if ipMap[secondIp] != "" {
						ip = ip + "-" + ipMap[secondIp]
					} else {
						ip = ip + "-UnknownHostB"
					}
				}
			}
		}
		return ip
	}
	return ("")
}

func (proxy *DataSourceProxy) GetDeviceDescription(op int, key string, unResolve bool) string {
	firstIp := findIP(key)
	return (deviceDescription[firstIp])
}

func (proxy *DataSourceProxy) GetLocGroupName(op int, key string, unResolve bool) string {
	index := strings.Index(key, "LGRP:")
	if index != -1 {
		var num int
		_, err := fmt.Sscanf(key[index+5:], "%d", &num)
		if err == nil {
			name := getGroupName(proxy, 0, strconv.Itoa(num), false)
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetOrgGroupName(op int, key string, unResolve bool) string {
	index := strings.Index(key, "OGRP:")
	if index != -1 {
		var num int
		_, err := fmt.Sscanf(key[index+5:], "%d", &num)
		if err == nil {
			name := getGroupName(proxy, 0, strconv.Itoa(num), false)
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetGroupOfGroupName(op int, key string, unResolve bool) string {
	index := strings.Index(key, "GGRP:")
	if index != -1 {
		var num int
		_, err := fmt.Sscanf(key[index+5:], "%d", &num)
		if err == nil {
			name := getGroupName(proxy, 0, strconv.Itoa(num), false)
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetGroupOfLocGroupName(op int, key string, unResolve bool) string {
	index := strings.Index(key, "GLGRP:")
	if index != -1 {
		var num int
		_, err := fmt.Sscanf(key[index+6:], "%d", &num)
		if err == nil {
			name := getGroupName(proxy, 0, strconv.Itoa(num), false)
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetGroupOfOrgGroupName(op int, key string, unResolve bool) string {
	index := strings.Index(key, "GOGRP:")
	if index != -1 {
		var num int
		_, err := fmt.Sscanf(key[index+6:], "%d", &num)
		if err == nil {
			name := getGroupName(proxy, 0, strconv.Itoa(num), false)
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetGroupName(op int, key string, unResolve bool) string {
	index := strings.Index(key, "GRP:")
	if index != -1 {
		var num int
		_, err := fmt.Sscanf(key[index+4:], "%d", &num)
		if err == nil {
			name := getGroupName(proxy, 0, strconv.Itoa(num), false)
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetDeviceName(op int, key string, unResolve bool) string {
	firstIp := findIP(key)
	name := deviceNameMap[firstIp]
	if name != "" {
		index := strings.Index(name, "-")
		if index != 0 {
			return (deviceNameMap[firstIp][index+1:])
		} else {
			return (name)
		}
	}
	return ("")
}

func (proxy *DataSourceProxy) GetServiceName(op int, key string, unResolve bool) string {
	return ("")
}

func getJavaSessionUserName(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		if reverseMapJavaUN[key] == "" {
			return key
		}
		return reverseMapJavaUN[key]
	}
	newKey := javaSessionUN[key]
	if newKey != "" {
		return newKey
	}
	return key
}

func getGroupName(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		if key == "*" {
			return key
		}
		id := fieldEnumMap["hostSite"][key]
		return strconv.Itoa(id)
	}
	if id, ok := strconv.Atoi(key); ok == nil {
		newKey := fieldIdMap["hostSite"][id]
		if newKey != "" {
			return newKey
		}
	}
	return "default"
}

func getGroupGeo(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if id, ok := strconv.Atoi(key); ok == nil {
		return (fieldIdMap["geoFormatHostSite"][id])
	}
	return "0"
}

func getHostNameMap(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		if reverseMapHN[key] == "" {
			return key
		}
		return reverseMapHN[key]
	}
	newKey := ipMap[key]
	backupKey := newKey
	if newKey == "" {
		newKey = hostNameMap[key]
	} else if proxy.cfg.ResolveWithPeerIP {
		keys := make([]string, 0)
		for k, v := range ipMap {
			// logger.Info("key[%s] value[%s]\n", k, v)
			if v == backupKey && k != key {
				if !strings.Contains(newKey, k) {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
		}
		for _, k := range keys {
			newKey = newKey + ", " + k
		}
	}
	if newKey == "" {
		newKey = proxy.getAddressType(key)
	}
	if newKey != "" {
		reverseMapHN[newKey] = key
		return newKey
	} else {
		if proxy.df.unresolvedHostCount < 200 {
			if proxy.df.unresolvedHosts != "" {
				proxy.df.unresolvedHosts = proxy.df.unresolvedHosts + " OR hostIp:"
			} else {
				proxy.df.unresolvedHosts = "hostIp:"
			}
			proxy.df.unresolvedHosts = proxy.df.unresolvedHosts + `\"` + key + `\"`
			proxy.df.unresolvedHostCount++
		}
	}
	return key
}

func getUserNameMap(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		return reverseMapUN[key]
	}
	newKey := userNameMap[key]
	if newKey == "" {
		newKey = proxy.getAddressType(key)
	}
	if newKey != "" {
		reverseMapUN[newKey] = key
		return newKey
	} else {
		if proxy.df.unresolvedHostCount < 200 {
			if proxy.df.unresolvedHosts != "" {
				proxy.df.unresolvedHosts = proxy.df.unresolvedHosts + " OR hostIp:"
			} else {
				proxy.df.unresolvedHosts = "hostIp:"
			}
			proxy.df.unresolvedHosts = proxy.df.unresolvedHosts + `\"` + key + `\"`
			proxy.df.unresolvedHostCount++
		}
	}
	return key
}

func getGeoMap(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		return reverseMapGI[key]
	}
	newKey := geoIPMap[key]
	if newKey == "" {
		results, err := db.Get_all(key)
		if err == nil {
			// newKey = results.City
			// logger.Info("IP: " + key + ", Lat: " + lat + ", Lon: " + lon)
			newKey = Encode(float64(results.Latitude), float64(results.Longitude), 9)
		} else {
			newKey = proxy.getAddressType(key)
		}
	}
	if newKey != "" {
		reverseMapGI[newKey] = key
		return newKey
	}
	return key
}

func getSF1Map(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		return reverseMapSF1[key]
	}
	userKey := userNameMap[key]
	newKey := hostNameMap[key]
	geoKey := geoIPMap[key]
	if geoKey != "" && userKey != "" {
		newKey = userKey + "@" + geoKey
	} else if geoKey != "" && newKey != "" {
		newKey = newKey + "@" + geoKey
	} else if userKey != "" && newKey != "" {
		newKey = userKey + "@" + newKey
	} else if userKey != "" {
		newKey = userKey
	}
	if newKey == "" {
		newKey = proxy.getAddressType(key)
	}
	if newKey != "" {
		reverseMapSF1[newKey] = key
		return newKey
	} else {
		return key
	}
}

func getSF2Map(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		return reverseMapSF2[key]
	}
	newKey := hostNameMap[key]
	userKey := userNameMap[key]
	if newKey != "" && userKey != "" {
		newKey = userKey + "@" + newKey
	}
	if newKey == "" {
		newKey = proxy.getAddressType(key)
	}
	if newKey != "" {
		reverseMapSF2[newKey] = key
		return newKey
	} else {
		return key
	}
}

var bitVal [10]byte

func getEnumIdMapBitMap(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		return strconv.Itoa(fieldEnumMap[enumFieldName[op]][key])
	}
	enum := ""
	if i, ok := strconv.Atoi(key); ok == nil {
		j := uint8(i)
		for i = 0; i < 8; i++ {
			if (j & bitVal[i]) != 0 {
				if enum == "" {
					enum = fieldIdMap[enumFieldName[op]][i+1]
				} else {
					enum = enum + "|" + fieldIdMap[enumFieldName[op]][i+1]
				}
			}
		}
		if enum == "" {
			enum = key
		}
		return enum
	}
	return key
}

func getEnumIdMap(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		val, ok := fieldEnumMap[enumFieldName[op]][key]
		if ok {
			if op == 13 || op == 14 {
				val = int(int8(val))
			}
			return strconv.Itoa(val)
		} else {
			return key
		}
	}
	if i, ok := strconv.Atoi(key); ok == nil {
		j := uint8(i)
		enum := fieldIdMap[enumFieldName[op]][int(j)]
		if enum == "" {
			enum = strconv.Itoa(int(j))
		}
		return enum
	}
	return key
}

func getEnumIdMapShort(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		val, ok := fieldEnumMap[enumFieldName[op]][key]
		if ok {
			return strconv.Itoa(val)
		} else if (op == serviceMapClientSiteOp || op == serviceMapServerSiteOp) && strings.Contains(key, "_Client") {
			newKey := strings.Split(key, "_Client")
			if len(newKey) == 2 {
				val, ok := fieldEnumMap[enumFieldName[op]][newKey[0]]
				if ok {
					return strconv.Itoa(val)
				}
			}
			return key
		} else {
			return key
		}
	}
	if i, ok := strconv.Atoi(key); ok == nil {
		j := uint16(i)
		if op == 13 {
			//		logger.Info("Key = " + key + ", enumFieldName[op] = " + enumFieldName[op] + ", map = " + fieldIdMap[enumFieldName[op]][int(j)])
		}
		enum := fieldIdMap[enumFieldName[op]][int(j)]
		if enum == "" {
			if op == geoFormatClientSiteOp || op == geoFormatClientSiteOp {
				return "0"
			}
			enum = key
		} else if op == serviceMapClientSiteOp && proxy.df.serviceMap.clientSiteMapId > 0 {
			proxy.df.serviceMap.clientSite = enum
			if proxy.df.serviceMap.firstMapIdIsForServer == 1 {
				if proxy.df.serviceMap.clientSite == proxy.df.serviceMap.serverSite {
					proxy.df.serviceMap.clientSite = proxy.df.serviceMap.clientSite + "_Client"
					enum = proxy.df.serviceMap.clientSite
				}
			}
		} else if op == serviceMapServerSiteOp && proxy.df.serviceMap.serverSiteMapId > 0 {
			proxy.df.serviceMap.serverSite = enum
			if proxy.df.serviceMap.firstMapIdIsForServer == 0 {
				if proxy.df.serviceMap.clientSite == proxy.df.serviceMap.serverSite {
					proxy.df.serviceMap.serverSite = proxy.df.serviceMap.clientSite + "_Server"
					enum = proxy.df.serviceMap.serverSite
				}
			}
		}
		return enum
	}
	return key
}

const encodeMaxPrecision = 32
const (
	base32 = "0123456789bcdefghjkmnpqrstuvwxyz"
)

type Box struct {
	Lat, Lon Range
}

// Range represents a range (min/max) on latitude or longitude.
type Range struct {
	Min, Max float64
}

var (
	defaultBox = Box{Lat: Range{Min: -90, Max: 90}, Lon: Range{Min: -180, Max: 180}}
)

// Mid return the middle value between Min and Max.
func (r Range) Mid() float64 {
	return (r.Min + r.Max) / 2
}

// Encode encodes a location to a geohash.
//
// The maximum supported precision is 32.
func Encode(lat, lon float64, precision int) string {
	if precision > encodeMaxPrecision {
		precision = encodeMaxPrecision
	}
	var buf [encodeMaxPrecision]byte
	box := defaultBox
	even := true
	for i := 0; i < precision; i++ {
		ci := 0
		for mask := 1 << 4; mask != 0; mask >>= 1 {
			var r *Range
			var u float64
			if even {
				r = &box.Lon
				u = lon
			} else {
				r = &box.Lat
				u = lat
			}
			if mid := r.Mid(); u >= mid {
				ci += mask
				r.Min = mid
			} else {
				r.Max = mid
			}
			even = !even
		}
		buf[i] = base32[ci]
	}
	return string(buf[:precision])
}

func getEncodedMessage(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if unResolve {
		val, ok := fieldEnumMap[enumFieldName[op]][key]
		if ok {
			return strconv.Itoa(val)
		} else {
			return key
		}
	}
	if i, ok := strconv.Atoi(key); ok == nil {
		j := uint32(i)
		app := j >> 16
		msg := j & 0xffff
		var enum string
		enumHash := fieldIdMap[enumFieldName[op]][int(app)]
		if enumHash == "" {
			enum = key
		} else {
			enumHash = strings.Replace(enumHash, "\n", "", -1)
			enum = fieldIdMap[enumHash][int(msg)]
			if enum == "" {
				enum = key
			}
		}
		//logger.Info("Encoded message, app:" + strconv.Itoa(int(app)) + ", msg:" + strconv.Itoa(int(msg)) + ", enumHash:" + enumHash + ", enum: " + enum + ", key:" + key)
		return enum
	}
	return key
}

func getEnumIdMapInt(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	if op == ouiFormatNetFlowSrcMac || op == ouiFormatPhyAddress || op == ouiFormatNetFlowDstMac || op == ouiFormatFdbAddress || op == ouiFormatMacAddress {
		if unResolve {
			return key
		}
		if len(key) < 9 {
			return key
		}
		v2 := key[8:]
		v1 := strings.Replace(key, ":", "", -1)
		v1 = v1[0:6]
		if v_int, ok := strconv.ParseInt(v1, 16, 64); ok == nil {
			enum := fieldIdMap["112-i_in_src_mac"][int(v_int)]
			if enum == "" {
				enum = key
			} else {
				enum = enum + v2
			}
			return enum
		} else {
			return key
		}
	}
	if unResolve {
		val, ok := fieldEnumMap[enumFieldName[op]][key]
		if ok {
			return strconv.Itoa(val)
		} else {
			return key
		}
	}
	if i, ok := strconv.Atoi(key); ok == nil {
		j := uint32(i)
		enum := fieldIdMap[enumFieldName[op]][int(j)]
		if enum == "" {
			enum = key
		}
		return enum
	}
	return key
}

func (proxy *DataSourceProxy) getVpnResolvedData(op int, oriVal string, unResolve bool) (float64, bool) {
	var newVal int
	var ret bool
	ret = false
	newVal = 0
	if rec, ok := proxy.df.vpnClientMap[proxy.df.vpnClientIp]; ok {
		switch op {
		case 6:
			newVal = (rec.cToSIntranetDataSize)
			ret = true
			break
		case 7:
			newVal = (rec.sToCIntranetDataSize)
			ret = true
			break
		case 8:
			newVal = (rec.cToSIntranetSessions)
			ret = true
			break
		case 9:
			newVal = (rec.cToSIntranetErrors)
			ret = true
			break
		case 10:
			newVal = (rec.cToSIntranetResp)
			ret = true
			break
		}
	}
	return float64(newVal), ret
}

func (proxy *DataSourceProxy) getResolvedData(op int, key string) (string, bool) {
	if dynOps[op] != nil {
		return dynOps[op](proxy, op, key, false), true
	} else {
		return "", false
	}
}

func (proxy *DataSourceProxy) getUnResolvedData(op int, key string) (string, bool) {
	if dynOps[op] != nil {
		return dynOps[op](proxy, op, key, true), true
	} else {
		return "", false
	}
}

func extractDockerServiceMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.service.serviceMapId = map_id
	return
}

func extractDockerPeerServiceMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.service.peerServiceMapId = map_id
	return
}

func extractCpuUtilMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.metrics.cpuUtil = map_id
	return
}

func extractMemUsedMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.metrics.memUsed = map_id
	return
}

func extractVmTotalMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.metrics.vmTotal = map_id
	return
}

func extractThreadCount(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.metrics.threadCount = map_id
	return
}

func extractDiskIoReadBytesMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.metrics.diskIoReadBytes = map_id
	return
}

func extractDiskIoWriteBytesMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.dockerRequest.metrics.diskIoWriteBytes = map_id
	return
}

func extractClientSiteMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.serviceMap.clientSiteMapId = map_id
	if proxy.df.serviceMap.serverSiteMapId > 0 {
		proxy.df.serviceMap.firstMapIdIsForServer = 1
	}
	return
}

func extractServerSiteMapId(proxy *DataSourceProxy, map_id int) {
	proxy.df.serviceMap.serverSiteMapId = map_id
	if proxy.df.serviceMap.clientSiteMapId > 0 {
		proxy.df.serviceMap.firstMapIdIsForServer = 0
	}
	return
}

func get5mUptime(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	var window = proxy.df.lte - proxy.df.gte

	if v, ok := strconv.Atoi(key); ok == nil {
		var msec_5m uint64
		msec_5m = 300000
		if op == 17 {
			msec_5m = 600000
		} else if op == 18 {
			msec_5m = 900000
		} else if op == 19 {
			msec_5m = 1800000
		}
		var total_count = window / uint64(msec_5m)
		var uptime = (uint64(v) * 100) / total_count
		if uptime > 100 {
			uptime = 100
		}
		if uptime < 0 {
			uptime = 0
		}
		return (strconv.Itoa(int(uptime)))
	}
	return key
}

func get5mDowntime(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	var window = proxy.df.lte - proxy.df.gte

	if v, ok := strconv.Atoi(key); ok == nil {
		var msec_5m uint64
		msec_5m = 300000
		if op == 21 {
			msec_5m = 600000
		} else if op == 22 {
			msec_5m = 900000
		} else if op == 23 {
			msec_5m = 1800000
		}
		var total_count = window / msec_5m
		var downtime = ((total_count - uint64(v)) * 100) / total_count
		if downtime > 100 {
			downtime = 100
		}
		if downtime < 0 {
			downtime = 0
		}
		return (strconv.Itoa(int(downtime)))
	}
	return key
}

func short2UShort(proxy *DataSourceProxy, op int, key string, unResolve bool) string {
	var uValue uint16

	if unResolve {
		var sValue int16
		if key == "*" || key == "-" {
			return key
		}
		if v, ok := strconv.Atoi(key); ok == nil {
			sValue = int16(v)
			if sValue < 0 {
				return "\\" + strconv.Itoa(int(sValue))
			} else {
				return key
			}
		}
	}
	if v, ok := strconv.Atoi(key); ok == nil {
		if v < 0 {
			uValue = uint16(v)
			return strconv.Itoa(int(uValue))
		} else {
			return (key)
		}
	}
	return key
}

func (proxy *DataSourceProxy) GetEnumValue(ds string, field string, val string) string {
	var nativeField dynField
	var dynFieldOk bool
	tableId := platformTables[ds]
	if nativeField, dynFieldOk = dynResNameToNameMap[tableId][field]; !dynFieldOk {
		nativeField, dynFieldOk = dynResNameToNameMap[0][field]
	}
	if dynFieldOk {
		if resData, ok := proxy.getResolvedData(nativeField.dyn_op, val); ok {
			return (resData)
		}
	}
	return ""
}

type dynOpHandler func(proxy *DataSourceProxy, op int, key string, unResolve bool) string

var dynOps [256]dynOpHandler
var enumFieldName [256]string
var platformTables map[string]int
var serviceMapClientSiteOp int
var serviceMapServerSiteOp int
var geoFormatClientSiteOp int
var geoFormatServerSiteOp int
var ouiFormatNetFlowSrcMac int
var ouiFormatNetFlowDstMac int
var ouiFormatFdbAddress int
var ouiFormatPhyAddress int
var ouiFormatMacAddress int

func (proxy *DataSourceProxy) loadAllEnums(enumDir string) {
	dynOps[1] = getHostNameMap
	dynOps[2] = getUserNameMap
	dynOps[3] = getGeoMap
	dynOps[4] = getSF1Map
	dynOps[5] = getSF2Map
	dynOps[6] = getServerNameMap
	dynOps[15] = short2UShort
	dynOps[7] = getDeviceName
	dynOps[8] = getGroupName
	dynOps[11] = getGroupGeo
	dynOps[9] = getJavaSessionUserName
	dynOps[10] = getStringFormatInputSnmp
	dynOps[16] = get5mUptime
	dynOps[17] = get5mUptime
	dynOps[18] = get5mUptime
	dynOps[19] = get5mUptime
	dynOps[20] = get5mDowntime
	dynOps[21] = get5mDowntime
	dynOps[22] = get5mDowntime
	dynOps[23] = get5mDowntime
	dynOps[24] = getDeviceUptime

	dynResNameToNameMap[0] = make(map[string]dynField)
	dynResNameToNameMap[0]["hostFormatClientIp"] = dynField{"clientIp", 1, nil}
	dynResNameToNameMap[0]["hostFormatSrcIp"] = dynField{"srcIp", 1, nil}
	dynResNameToNameMap[0]["userFormatClientIp"] = dynField{"clientIp", 2, nil}
	dynResNameToNameMap[0]["geoFormatClientIp"] = dynField{"clientIp", 3, nil}
	dynResNameToNameMap[0]["geoFormatServerIp"] = dynField{"serverIp", 3, nil}
	dynResNameToNameMap[0]["geoFormati_fgVpnSslTunnelSrcIp"] = dynField{"i_fgVpnSslTunnelSrcIp", 3, nil}
	dynResNameToNameMap[0]["hostGeoFormatClientIp"] = dynField{"clientIp", 4, nil}
	dynResNameToNameMap[0]["custom2FormatClientIp"] = dynField{"clientIp", 5, nil}
	dynResNameToNameMap[0]["hostFormatServerIp"] = dynField{"serverIp", 6, nil}
	dynResNameToNameMap[0]["hostFormati_dst4_addr"] = dynField{"i_dst4_addr", 6, nil}
	dynResNameToNameMap[0]["hostFormatDstIp"] = dynField{"dstIp", 6, nil}
	dynResNameToNameMap[0]["hostFormatDeviceIp"] = dynField{"deviceIp", 7, nil}
	dynResNameToNameMap[0]["hostFormatSrcDeviceIp"] = dynField{"i_srcDeviceIp", 7, nil}
	dynResNameToNameMap[0]["hostFormatDstDeviceIp"] = dynField{"i_dstDeviceIp", 7, nil}
	dynResNameToNameMap[0]["uptimeFormatDeviceIp"] = dynField{"deviceIp", 24, nil}
	dynResNameToNameMap[0]["nameFormatGroupId"] = dynField{"i_groupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatGGroupId"] = dynField{"i_gGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatLGroupId"] = dynField{"i_lgGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatOGroupId"] = dynField{"i_ogGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatLocationId"] = dynField{"i_lGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatOrgId"] = dynField{"i_oGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatGroupId2"] = dynField{"groupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatSrcGroupId"] = dynField{"i_srcGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatDstGroupId"] = dynField{"i_dstGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatSrcLinkGroupId"] = dynField{"i_srcLinkGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatDstLinkGroupId"] = dynField{"i_dstLinkGroupId", 8, nil}
	dynResNameToNameMap[0]["nameFormatInLinkGroupId"] = dynField{"i_linkGroupIdIn", 8, nil}
	dynResNameToNameMap[0]["nameFormatOutLinkGroupId"] = dynField{"i_linkGroupIdOut", 8, nil}
	dynResNameToNameMap[0]["nameFormatLinkGroupId"] = dynField{"i_link_groupId", 8, nil}
	dynResNameToNameMap[0]["geoFormatGroupId"] = dynField{"i_groupId", 11, nil}
	dynResNameToNameMap[0]["geoFormatGroupId2"] = dynField{"groupId", 11, nil}
	dynResNameToNameMap[0]["userFormatSessionId"] = dynField{"context.request.cookies.JSESSIONID.keyword", 9, nil}
	dynResNameToNameMap[0]["stringFormatInputSnmp"] = dynField{"i_input_snmp", 10, nil}
	dynResNameToNameMap[0]["stringFormatOutputSnmp"] = dynField{"i_output_snmp", 10, nil}
	dynResNameToNameMap[0]["speedFormatInputSnmp"] = dynField{"i_input_snmp", 11, nil}
	dynResNameToNameMap[0]["serverIp-service"] = dynField{"serverIp", 1, nil}
	dynResNameToNameMap[0]["clientIp-service"] = dynField{"clientIp", 1, nil}
	dynResNameToNameMap[0]["custom2FormatVpnClientIp"] = dynField{"vpnClientIp", 4, nil}
	dynResNameToNameMap[0]["service"] = dynField{"clientIp", 1, nil}
	dynResNameToNameMap[0]["diskIoReadBytes"] = dynField{"diskIoReadBytes", 0, extractDiskIoReadBytesMapId}
	dynResNameToNameMap[0]["diskIoWriteBytes"] = dynField{"diskIoWriteBytes", 0, extractDiskIoWriteBytesMapId}
	dynResNameToNameMap[0]["cpuUtil"] = dynField{"cpuUtil", 0, extractCpuUtilMapId}
	dynResNameToNameMap[0]["memUsed"] = dynField{"memUsed", 0, extractMemUsedMapId}
	dynResNameToNameMap[0]["vmTotal"] = dynField{"vmTotal", 0, extractVmTotalMapId}
	dynResNameToNameMap[0]["threadCount"] = dynField{"threadCount", 0, extractThreadCount}

	dynResNameToNameMap[0]["clientPort"] = dynField{"clientPort", 15, nil}
	dynResNameToNameMap[0]["serverPort"] = dynField{"serverPort", 15, nil}
	dynResNameToNameMap[0]["vlan"] = dynField{"vlan", 15, nil}
	dynResNameToNameMap[0]["innerVlan"] = dynField{"innerVlan", 15, nil}
	dynResNameToNameMap[0]["anomalyCount"] = dynField{"anomalyCount", 15, nil}

	dynResNameToNameMap[constGranularVpnTable] = make(map[string]dynField)
	dynResNameToNameMap[constGranularVpnTable]["serverIpAddress-service"] = dynField{"serverIpAddress", 1, nil}
	dynResNameToNameMap[constGranularVpnTable]["service"] = dynField{"serverHostname", 1, nil}

	dynResNameToNameMap[constGranularContainerApp] = make(map[string]dynField)
	dynResNameToNameMap[constGranularContainerApp]["serviceName-service"] = dynField{"serviceName", 1, nil}
	dynResNameToNameMap[constGranularContainerApp]["managerIp-service"] = dynField{"managerIp", 1, nil}
	dynResNameToNameMap[constGranularContainerApp]["service"] = dynField{"nodeIp", 1, nil}

	dynResNameToNameMap[constGranularServerProcess] = make(map[string]dynField)
	dynResNameToNameMap[constGranularServerProcess]["hostIp"] = dynField{"hostName", 1, nil}
	dynResNameToNameMap[constGranularServerProcess]["service"] = dynField{"service", 12, extractDockerServiceMapId}
	dynResNameToNameMap[constGranularServerProcess]["docker-peer-service"] = dynField{"docker-peer-service", 12, extractDockerPeerServiceMapId}

	dynResNameToNameMap[constGranularServerInfra] = make(map[string]dynField)
	dynResNameToNameMap[constGranularServerInfra]["hostIp"] = dynField{"hostName", 1, nil}

	dynResNameToNameMap[constGranularCpuUsage] = make(map[string]dynField)
	dynResNameToNameMap[constGranularCpuUsage]["hostIp"] = dynField{"hostName", 1, nil}

	dynResNameToNameMap[constGranularDiskUsage] = make(map[string]dynField)
	dynResNameToNameMap[constGranularDiskUsage]["hostIp"] = dynField{"hostName", 1, nil}

	// scan a configured directory
	// populaate all the enum values against the field name that is to be presented by the filename
	// map[field][id] = "enum name"
	// map[field][enum name] = id
	files, err := ioutil.ReadDir(enumDir)
	if err != nil {
		logger.Error("[TD]Failed to read directory", enumDir)
		return
	}
	logger.Info("Loading all definitions" + enumDir + "\n")
	fieldIdMap = make(map[string]map[int]string)
	fieldEnumMap = make(map[string]map[string]int)

	file, err := os.Open(enumDir + "/table.def")
	if err != nil {
		logger.Error("[TD]Failed to load table.def")
		return
	}
	fieldIdMap["hostSite"] = make(map[int]string)
	fieldEnumMap["hostSite"] = make(map[string]int)
	fieldIdMap["geoFormatHostSite"] = make(map[int]string)
	fieldEnumMap["geoFormatHostSite"] = make(map[string]int)
	var txtlines []string
	platformTables = make(map[string]int)

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		txtlines = append(txtlines, scanner.Text())
	}
	file.Close()
	for _, eachline := range txtlines {
		sub := strings.Split(eachline, ",")
		if tableId, err := strconv.Atoi(sub[0]); err == nil {
			platformTables[sub[1]] = tableId
			if tableId > 0 {
				logger.Info("Table definition, table name ", sub[1], ", table id ", sub[0], "\n")
			}
		}
	}

	for i, f := range files {
		fqFieldName := strings.Split(f.Name(), ".def")
		if len(fqFieldName) < 2 {
			continue
		}
		fieldNameIndex := strings.Index(fqFieldName[0], "-")
		if fieldNameIndex == -1 {
			continue
		}
		tableId, ok := strconv.Atoi(fqFieldName[0][0:fieldNameIndex])
		if ok != nil {
			continue
		}
		tbFieldName := fqFieldName[0]
		fieldName := strings.TrimSpace(fqFieldName[0][fieldNameIndex+1:])
		if tableId == 0 {
			tbFieldName = fieldName
		}
		logger.Info("[TD]Loading definition for tableId " + strconv.Itoa(tableId) + ", tableName " + fieldName + "\n")
		if dynResNameToNameMap[tableId] == nil {
			dynResNameToNameMap[tableId] = make(map[string]dynField)
		}
		dynResNameToNameMap[tableId][fieldName] = dynField{fieldName, 25 + i, nil}
		enumFieldName[25+i] = tbFieldName
		if fieldName == "clientSite" {
			dynResNameToNameMap[0]["siteservice"] = dynField{"clientSite", 25 + i, extractClientSiteMapId}
			serviceMapClientSiteOp = 25 + i
		} else if fieldName == "serverSite" {
			dynResNameToNameMap[0]["server-siteservice"] = dynField{"serverSite", 25 + i, extractServerSiteMapId}
			serviceMapServerSiteOp = 25 + i
		} else if fieldName == "geoFormatClientSite" {
			geoFormatClientSiteOp = 25 + i
		} else if fieldName == "geoFormatServerSite" {
			geoFormatServerSiteOp = 25 + i
		} else if fieldName == "i_in_src_mac" {
			ouiFormatNetFlowSrcMac = 25 + i
		} else if fieldName == "i_out_dst_mac" {
			ouiFormatNetFlowDstMac = 25 + i
		} else if fieldName == "i_ifPhysAddress" {
			ouiFormatPhyAddress = 25 + i
		} else if fieldName == "i_dot1dTpFdbAddress" {
			ouiFormatFdbAddress = 25 + i
		} else if fieldName == "i_deviceMac" {
			ouiFormatMacAddress = 25 + i
		}
		file, err := os.Open(enumDir + "/" + f.Name())

		if err != nil {
			logger.Error("[TD]Failed to load ", f.Name())
			continue
		}
		fieldIdMap[tbFieldName] = make(map[int]string)
		fieldEnumMap[tbFieldName] = make(map[string]int)
		scanner := bufio.NewScanner(file)
		scanner.Split(bufio.ScanLines)
		var txtlines []string

		for scanner.Scan() {
			txtlines = append(txtlines, scanner.Text())
		}

		file.Close()
		var max int
		var bitMap bool
		for ii, eachline := range txtlines {
			sub := strings.SplitN(eachline, ",", 2)
			if len(sub) > 1 {
				if len(sub[0]) > 2 && sub[0][0:2] == "0x" {
					if fieldId, err := strconv.ParseUint(sub[0][2:], 16, 64); err == nil {
						fieldIdMap[tbFieldName][int(fieldId)] = sub[1]
						fieldEnumMap[tbFieldName][sub[1]] = int(fieldId)
						if max < int(fieldId) {
							max = int(fieldId)
						}
					}
				} else if sub[0][0:1] == "b" {
					bitMap = true
					if fieldId, err := strconv.Atoi(sub[0][1:]); err == nil {
						fieldIdMap[tbFieldName][fieldId] = sub[1]
						fieldEnumMap[tbFieldName][sub[1]] = fieldId
						if max < fieldId {
							max = fieldId
						}
					}
				} else if fieldId, err := strconv.ParseUint(sub[0], 0, 32); err == nil {
					fieldIdMap[tbFieldName][int(fieldId)] = sub[1]
					fieldEnumMap[tbFieldName][sub[1]] = int(fieldId)
					if max < int(fieldId) {
						max = int(fieldId)
					}
				}
			} else {
				fieldIdMap[tbFieldName][ii+1] = sub[0]
				fieldEnumMap[tbFieldName][sub[0]] = ii + 1
				if max < (ii + 1) {
					max = ii + 1
				}
			}
		}
		if bitMap {
			if max < 9 {
				dynOps[25+i] = getEnumIdMapBitMap
			}
		} else if max < 256 {
			dynOps[25+i] = getEnumIdMap
		} else if max <= 65535 {
			dynOps[25+i] = getEnumIdMapShort
		} else {
			dynOps[25+i] = getEnumIdMapInt
		}
		if tableId == 100 {
			dynOps[25+i] = getEncodedMessage
		}
	}

	fieldIdMap["sensorId"] = make(map[int]string)
	fieldEnumMap["sensorId"] = make(map[string]int)
	fieldIdMap["interfaceId"] = make(map[int]string)
	fieldEnumMap["interfaceId"] = make(map[string]int)
	dynResNameToNameMap[0]["sensorId"] = dynField{"sensorId", 13, nil}
	enumFieldName[13] = "sensorId"
	dynOps[13] = getEnumIdMapShort
	dynResNameToNameMap[0]["interfaceId"] = dynField{"interfaceId", 14, nil}
	enumFieldName[14] = "interfaceId"
	dynOps[14] = getEnumIdMapShort

	bitVal[0] = 1
	bitVal[1] = 2
	bitVal[2] = 4
	bitVal[3] = 8
	bitVal[4] = 16
	bitVal[5] = 32
	bitVal[6] = 64
	bitVal[7] = 128
}
