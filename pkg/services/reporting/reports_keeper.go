package reporting

import (
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// type ReportKeeper struct {
// 	FileId       string
// 	ReportId     string
// 	FileName     string
// 	FileSize     string
// 	FileLocation string
// 	Status       string
// 	Timestamp    int64
// 	// errorDetails string
// 	// type string adhoc/scheuled
// }

// todo: r.recPg r.rec check everywhere

func (r Report) report_process(id string, download bool) (zipfile string, hasData bool) {
	// var dirloc string
	// var pdfFilename string
	// var filename string

	// timeNow := time.Now()
	// fileId := uuid.New().String()
	// pdfFileId := uuid.New().String()

	// fmt.Println("report_process func called")
	// var reportData ReportElasticConfig
	// if postgresFlag {
	// 	r.recPg = GetEReportConfigFromIdPg(id)
	// 	reportData = ReportElasticConfig{
	// 		EmailID:              r.recPg.EmailID,
	// 		ReportName:           r.recPg.ReportName,
	// 		DashboardID:          r.recPg.DashboardID,
	// 		DashboardName:        r.recPg.DashboardName,
	// 		ReportType:           r.recPg.ReportType,
	// 		DashboardDescription: r.recPg.DashboardDescription,
	// 		Resolution:           r.recPg.Resolution,
	// 		FileType:             r.recPg.FileType,
	// 		Filter:               r.recPg.Filter,
	// 		ReportPanels:         r.recPg.ReportPanels,
	// 		Rconfig:              r.recPg.Rconfig,
	// 	}
	// 	r.rec = reportData
	// } else {
	// 	r.rec = ReportElasticConfig{}
	// 	r.rec.GetEReportConfigFromId(id, r.getElasticClient())
	// 	reportData = ReportElasticConfig{
	// 		EmailID:              r.rec.EmailID,
	// 		ReportName:           r.rec.ReportName,
	// 		DashboardID:          r.rec.DashboardID,
	// 		DashboardName:        r.rec.DashboardName,
	// 		ReportType:           r.rec.ReportType,
	// 		Filter:               r.rec.Filter,
	// 		DashboardDescription: r.rec.DashboardDescription,
	// 		Resolution:           r.rec.Resolution,
	// 		FileType:             r.rec.FileType,
	// 		ReportPanels:         r.rec.ReportPanels,
	// 		Rconfig:              r.rec.Rconfig,
	// 	}
	// }

	// getFileType := func(fileType, check string) bool {
	// 	return strings.Contains(fileType, check)
	// }
	// r.rProcessConfig.hasCsvFile = getFileType(r.rec.FileType, "csv")
	// r.rProcessConfig.hasPdfFile = getFileType(r.rec.FileType, "pdf")
	// r.rProcessConfig.hasExcelFile = getFileType(r.rec.FileType, "excel")

	// fmt.Println(fileId, pdfFileId)

	// dir := r.Cfg.DataPath + "/"
	// if download || reportData.ReportType == "ad-hoc" {
	// 	dirloc = r.Cfg.DataPath + "/reportDocs/adhoc/csv/" + id + "/"
	// } else {
	// 	dirloc = r.Cfg.DataPath + "/reportDocs/csv/" + id + "/"
	// }
	// err := os.MkdirAll(dirloc, 0777)
	// if err != nil {
	// 	r.log.Error("Reporting error: report_process", id, err)
	// }

	// fileNameStr := reportData.ReportName + "-" + reportData.DashboardName + "-" + time.Unix(timeNow.Unix(), 0).String() + ".xlsx"
	// filename = path.Join(dirloc, fileNameStr)

	// if r.rProcessConfig.hasExcelFile {

	// if download || reportData.ReportType == "ad-hoc" {
	// 	dirloc = r.Cfg.DataPath + "/reportDocs/adhoc/excel/" + id + "/"
	// } else {
	// 	dirloc = r.Cfg.DataPath + "/reportDocs/scheduled/excel/" + id + "/"
	// }
	// err := os.MkdirAll(dirloc, 0777)
	// if err != nil {
	// 	r.log.Error("Reporting error: report_process, unable to create report csv files folder", id, err)
	// }
	// fileNameStr := reportData.ReportName + "-" + reportData.DashboardName + "-" + time.Unix(timeNow.Unix(), 0).String() + ".xlsx"
	// filename = path.Join(dirloc, fileNameStr)

	// // if !download || reportData.ReportType == "schedule" {
	// if reportData.ReportType != "ad-hoc" {
	// 	rk := ReportKeeper{
	// 		FileId:       fileId,
	// 		ReportId:     id,
	// 		FileName:     fileNameStr,
	// 		FileLocation: dirloc,
	// 	}
	// 	addFileDetailsToKeeper(rk)
	// }
	// }

	// if !download || reportData.ReportType == "schedule" {
	// 	rk := ReportKeeper{
	// 		FileId:       fileId,
	// 		ReportId:     id,
	// 		FileName:     fileNameStr,
	// 		FileLocation: dirloc,
	// 	}
	// 	addFileDetailsToKeeper(rk)
	// }

	// if r.rProcessConfig.hasPdfFile {
	// 	create_report_file(id, reportData.ReportName, reportData.DashboardName, r.Cfg.DataPath, "pdf", ".pdf", reportData.ReportType == "ad-hoc")
	// var pdfLoc string
	// if download || reportData.ReportType == "ad-hoc" {
	// 	pdfLoc = r.Cfg.DataPath + "/reportDocs/adhoc/pdf/" + id
	// } else {
	// 	pdfLoc = r.Cfg.DataPath + "/reportDocs/scheduled/pdf/" + id
	// }
	// err := os.MkdirAll(pdfLoc, 0777)
	// if err != nil {
	// 	r.log.Error("Reporting error2: report_process, unable to create report pdf files folder", id, err)
	// }

	// pdfNameStr := reportData.ReportName + "-" + reportData.DashboardName + "-" + time.Unix(timeNow.Unix(), 0).String() + ".pdf"
	// pdfFilename = path.Join(pdfLoc, pdfNameStr)

	// if reportData.ReportType != "ad-hoc" { //(!download || reportData.ReportType == "schedule") &&
	// 	rk := ReportKeeper{
	// 		FileId:       pdfFileId,
	// 		ReportId:     id,
	// 		FileName:     pdfNameStr,
	// 		FileLocation: pdfLoc,
	// 	}
	// 	addFileDetailsToKeeper(rk)
	// }
	// }
	// csvReportFileKeepers := make([]ReportKeeper, len(reportData.ReportPanels))
	// csvReportFiles := make([]string, len(reportData.ReportPanels))
	// if r.rProcessConfig.hasCsvFile {
	// 	for i := 0; i < len(reportData.ReportPanels); i++ {
	// 		rk, err := create_report_file_keeper(id, reportData.ReportName, reportData.DashboardName, r.Cfg.DataPath, "csv", ".csv", reportData.ReportType == "ad-hoc")
	// 		csvReportFileKeepers[i] = rk
	// 		fmt.Println(err)
	// 		// if reportData.ReportPanels[i].PanelType != "table" {
	// 		// 	continue
	// 		// }
	// 		// var csvLoc string
	// 		// if download || reportData.ReportType == "ad-hoc" {
	// 		// 	csvLoc = r.Cfg.DataPath + "/reportDocs/adhoc/csv/" + id
	// 		// } else {
	// 		// 	csvLoc = r.Cfg.DataPath + "/reportDocs/scheduled/csv/" + id
	// 		// }
	// 		// err := os.MkdirAll(csvLoc, 0777)
	// 		// if err != nil {
	// 		// 	r.log.Error("Reporting error2: report_process, unable to create report pdf files folder", id, err)
	// 		// }

	// 		// csvFileName := reportData.ReportName + "-" + reportData.DashboardName + "-" + reportData.ReportPanels[i].PanelName + "-" + time.Unix(timeNow.Unix(), 0).String() + ".csv"
	// 		// csvFileId := uuid.New().String()
	// 		// rk := ReportKeeper{
	// 		// 	FileId:       csvFileId,
	// 		// 	ReportId:     id,
	// 		// 	FileName:     csvFileName,
	// 		// 	FileLocation: csvLoc,
	// 		// }
	// 		// csvReportFileKeepers[i] = rk
	// 		// csvReportFiles[i] = path.Join(rk.FileLocation, rk.FileName)
	// 	}
	// 	if reportData.ReportType != "ad-hoc" {
	// 		addFileDetailsToKeeperSlice(csvReportFileKeepers)
	// 	}
	// }

	// res, hasData, noRenderedPanels := r.process_reporting(reportData.Rconfig.ReportId, filename, pdfFilename, download)
	// rkeepers := r.process_reporting(id)

	// fmt.Println(mailStatus, hasData, hasRenderedPanels)
	// if noRenderedPanels && (reportData.FileType == "pdf" || reportData.FileType == "pdf/excel") {
	// 	deleteFileDetails(pdfFileId)
	// }

	// not to update table if empty hourly report
	// if !hasData && !hasRenderedPanels && reportData.Rconfig.Schedule == "Hourly" {
	// 	return
	// }
	// if download || reportData.ReportType == "ad-hoc" {
	// 	if hasData || hasRenderedPanels {
	// 		time.AfterFunc(1*time.Hour, func() {
	// 			os.Remove(filename)
	// 			os.Remove(pdfFilename)
	// 		})
	// 	} else {
	// 		return
	// 	}
	// } else {

	// 	if r.rProcessConfig.hasExcelFile {
	// 		fileStat, err := os.Stat(filename)
	// 		if err != nil {
	// 			// r.log.Error("Reporting error: report_process, unable to locate report file", id, err)
	// 			if !hasData && !hasRenderedPanels {
	// 				updateFileDetailsOnError("", "No Data", fileId, timeNow.Unix())
	// 			} else {
	// 				updateFileDetailsOnError("", "Failed", fileId, timeNow.Unix())
	// 			}
	// 		} else {
	// 			if !mailStatus {
	// 				if !hasData && !hasRenderedPanels {
	// 					updateFileDetails(getSize(fileStat.Size()), "No Data", fileId, timeNow.Unix())
	// 				} else {
	// 					updateFileDetails(getSize(fileStat.Size()), "Failed", fileId, timeNow.Unix())
	// 				}
	// 			} else {
	// 				updateFileDetails(getSize(fileStat.Size()), "Success", fileId, timeNow.Unix())
	// 			}
	// 		}
	// 	}
	// 	// if (reportData.FileType == "pdf" || reportData.FileType == "pdf/excel") && !noRenderedPanels {
	// 	if r.rProcessConfig.hasPdfFile {
	// 		fileStat, err := os.Stat(pdfFilename)
	// 		if err != nil {
	// 			if !hasData && !hasRenderedPanels {
	// 				updateFileDetailsOnError("", "No Data", pdfFileId, timeNow.Unix())
	// 			} else {
	// 				updateFileDetailsOnError("", "Failed", pdfFileId, timeNow.Unix())
	// 			}
	// 		} else {
	// 			if !mailStatus {
	// 				if !hasData && !hasRenderedPanels {
	// 					updateFileDetails(getSize(fileStat.Size()), "No Data", pdfFileId, timeNow.Unix())
	// 				} else {
	// 					updateFileDetails(getSize(fileStat.Size()), "Failed", pdfFileId, timeNow.Unix())
	// 				}
	// 			} else {
	// 				updateFileDetails(getSize(fileStat.Size()), "Success", pdfFileId, timeNow.Unix())
	// 			}
	// 		}
	// 	}
	// 	if r.rProcessConfig.hasCsvFile {
	// 		for _, reportKeeper := range csvReportFileKeepers {
	// 			csvFilePath := path.Join(reportKeeper.FileLocation, reportKeeper.FileName)
	// 			fileStat, err := os.Stat(csvFilePath)
	// 			if err != nil {
	// 				if !hasData && !hasRenderedPanels {
	// 					updateFileDetailsOnError("", "No Data", reportKeeper.FileId, timeNow.Unix())
	// 				} else {
	// 					updateFileDetailsOnError("", "Failed", reportKeeper.FileId, timeNow.Unix())
	// 				}
	// 			} else {
	// 				if !mailStatus {
	// 					if !hasData && !hasRenderedPanels {
	// 						updateFileDetails(getSize(fileStat.Size()), "No Data", reportKeeper.FileId, timeNow.Unix())
	// 					} else {
	// 						updateFileDetails(getSize(fileStat.Size()), "Failed", reportKeeper.FileId, timeNow.Unix())
	// 					}
	// 				} else {
	// 					updateFileDetails(getSize(fileStat.Size()), "Success", reportKeeper.FileId, timeNow.Unix())
	// 				}
	// 			}
	// 		}

	// 	}
	// }

	// for i, _ := range r.rProcessConfig.files {
	// 	if !download || reportData.ReportType == "schedule" {
	// 		if r.rProcessConfig.files[i] != "" && r.rProcessConfig.files[i] != filename && r.rProcessConfig.files[i] != pdfFilename {
	// 			fullName := strings.Split(r.rProcessConfig.files[i], "/")
	// 			fileStat, err := os.Stat(r.rProcessConfig.files[i])
	// 			if err != nil {
	// 				fmt.Println(err)
	// 				rk := ReportKeeper{
	// 					FileId:   uuid.New().String(),
	// 					ReportId: id,
	// 					FileName: fullName[len(fullName)-1],
	// 					// FileSize:     getSize(fileStat.Size()),
	// 					FileLocation: strings.Join(fullName[:len(fullName)-1], "/"),
	// 					Status:       "Failed",
	// 					Timestamp:    timeNow.Unix(),
	// 					// error_details
	// 				}
	// 				addFileDetailsToKeeper(rk)
	// 			} else {
	// 				rk := ReportKeeper{
	// 					FileId:       uuid.New().String(),
	// 					ReportId:     id,
	// 					FileName:     fullName[len(fullName)-1],
	// 					FileSize:     getSize(fileStat.Size()),
	// 					FileLocation: strings.Join(fullName[:len(fullName)-1], "/"),
	// 					Status:       "Success",
	// 					Timestamp:    timeNow.Unix(),
	// 					// error_details
	// 				}
	// 				addFileDetailsToKeeper(rk)
	// 			}
	// 		}
	// 	}
	// 	if download && r.rec.TableInPdf && noRenderedPanels {
	// 		// pdfFilename = r.rProcessConfig.files[i]
	// 		break
	// 	}
	// }
	// todo : return pdfFilename, filename, hasData
	// if hasRenderedPanels {
	// 	hasData = true
	// }
	// files = append(files, pdfFilename)
	// files = append(files, filename)
	// files = append(files, csvReportFiles...)
	timeNow := time.Now()
	var status string

	files, hasData, hasRenderedPanels, mailStatus, rk, err := r.process_reporting(id)
	if err != nil {
		r.log.Error("error in r.process_reporting(id)", id, err.Error())
		if !download {
			addFileDetailsOnError(uuid.New().String(), id, "File not found!", "Failed", timeNow.Unix())
		}
		return "", false
	}
	if hasRenderedPanels {
		hasData = true
	}
	// for _, rkeeper := range rk {
	// 	filename := path.Join(rkeeper.FileLocation, rkeeper.FileName)
	// 	files = append(files, filename)
	// }
	// fmt.Println(files)
	if mailStatus {
		status = "Success"
	} else {
		status = "Failed"
	}
	if !hasData && !hasRenderedPanels {
		status = "No Data"
	}
	if !download {
		// // var rk ReportKeeper
		// // if r.rec.Rconfig.IterationStatus {
		// // fileId := uuid.New().String()
		// dirloc := r.Cfg.DataPath + "/reportDocs/scheduled/zip/" + id + "/"
		// timeStr := timeNow.Format("20060102_150405_-0700")
		// fileNameStr := r.rec.ReportName + "_" + r.rec.DashboardName + "_" + timeStr + ".zip"
		// rk.FileName = fileNameStr
		// rk.FileLocation = dirloc
		// // fullFileName := dirloc + fileNameStr
		// // fmt.Println(fullFileName, files)
		// // fmt.Println("makedir all. dirloc", dirloc)
		// err = os.MkdirAll(dirloc, 0777)
		// if err != nil {
		// 	fmt.Println(31, err.Error())
		// 	// r.log.Error("Reporting error: report_process, unable to create report csv files folder", id, err)
		// 	// return err
		// }
		// err := createZip(filepath.Join(dirloc, fileNameStr), files)
		// if err != nil {
		// 	r.log.Error("Reporting error: createZip()", "", err.Error())
		// 	if mailStatus {
		// 		addFileDetailsOnError(uuid.New().String(), id, "Unable To Create Zip File!", "Success", timeNow.Unix())
		// 	} else {
		// 		addFileDetailsOnError(uuid.New().String(), id, "Unable To Create Zip File!", "Failed", timeNow.Unix())
		// 	}
		// } else {
		fileStat, err := os.Stat(filepath.Join(rk.FileLocation, rk.FileName))
		if err != nil {
			r.log.Error("Reporting error: Stat()1", "", err.Error())
			if mailStatus {
				if hasData {
					addFileDetailsOnError(uuid.New().String(), id, "Unable To Locate Compressed File!", "Success", timeNow.Unix())
				} else {
					addFileDetailsOnError(uuid.New().String(), id, "no data", "Success", timeNow.Unix())
				}
			} else {
				if hasData {
					addFileDetailsOnError(uuid.New().String(), id, "Unable To Locate Compressed File!", "Failed", timeNow.Unix())
				} else {
					addFileDetailsOnError(uuid.New().String(), id, "no data", "Failed", timeNow.Unix())
				}
			}
		} else {
			rk.FileId = uuid.New().String()
			rk.ReportId = id
			rk.FileSize = getSize(fileStat.Size())
			rk.Status = status
			rk.Timestamp = timeNow.Unix()

			// rkepper := ReportKeeper{
			// 	FileId:       fileId,
			// 	ReportId:     id,
			// 	FileName:     fileNameStr,
			// 	FileSize:     getSize(fileStat.Size()),
			// 	FileLocation: dirloc,
			// 	Status:       status,
			// 	Timestamp:    timeNow.Unix(),
			// 	// FileType:     "zip",
			// }
			// rk = append(rk, rkepper)
			// fmt.Println(rk)
			err = addFileDetailsToKeeper(rk)
			if err != nil {
				r.log.Error("Reporting: Unable to add reporting files to table", "addFileDetailsToKeeper", err.Error())
			}
		}
		// }
		// removeFiles(files)

		// }  else {
		// 	for _, file := range files {
		// 		fileId := uuid.New().String()
		// 		fileNameStr := strings.Split(file, "/")[len(strings.Split(file, "/"))-1]
		// 		fileStat, err := os.Stat(file)
		// 		if err != nil {
		// 			r.log.Error("Reporting error: Stat()", "", err.Error())
		// 			if mailStatus {
		// 				addFileDetailsOnError(fileId, id, "Unable To Locate File!", "Success", timeNow.Unix())
		// 			} else {
		// 				addFileDetailsOnError(fileId, id, "Unable To Locate File!", "Failed", timeNow.Unix())
		// 			}
		// 		}
		// 		dirloc := strings.Join(strings.Split(file, "/")[:len(strings.Split(file, "/"))-1], "/")
		// 		// filetype := strings.Split(file, ".")[len(strings.Split(file, "."))-1]
		// 		rkepper := ReportKeeper{
		// 			FileId:       fileId,
		// 			ReportId:     id,
		// 			FileName:     fileNameStr,
		// 			FileSize:     getSize(fileStat.Size()),
		// 			FileLocation: dirloc,
		// 			Status:       status,
		// 			Timestamp:    timeNow.Unix(),
		// 			// FileType:     filetype,
		// 		}
		// 		rk = append(rk, rkepper)
		// 	}
		// }
		// fmt.Println(rk)
		// err = addFileDetailsToKeeper(rk)
		// if err != nil {
		// 	r.log.Error("Reporting: Unable to add reporting files to table", "addFileDetailsToKeeper", err.Error())
		// }
		return
	} else {
		dirloc := r.Cfg.DataPath + "/reportDocs/adhoc/zip/" + id + "/"
		// timestr := strings.ReplaceAll(time.Unix(timeNow.Unix(), 0).String(), "-", "_")
		timeStr := timeNow.Format("20060102_150405_-0700")
		// fileNameStr := r.rec.ReportName + "_" + r.rec.DashboardName + "_" + timeStr + ".zip"
		fileNameStr := r.rec.ReportName + "_" + timeStr + ".zip"
		// fullFileName := dirloc + fileNameStr
		// fmt.Println(fullFileName, files)
		// fmt.Println("makedir all. dirloc", dirloc)
		err = os.MkdirAll(dirloc, 0777)
		if err != nil {
			fmt.Println(31, err.Error())
			// r.log.Error("Reporting error: report_process, unable to create report csv files folder", id, err)
			// return err
		}
		err := createZip(filepath.Join(dirloc, fileNameStr), files)
		removeFiles(files)
		if err != nil {
			r.log.Error("Reporting error: createZip()", "", err.Error())
		}
		return filepath.Join(dirloc, fileNameStr), hasData
	}
}

// func createZip(dir, output string, files []string) error {
// 	// Create the zip file
// 	err := os.MkdirAll(dir, 0777)
// 	if err != nil {
// 		// r.log.Error("Reporting error: report_process, unable to create report csv files folder", id, err)
// 		return err
// 	}
// 	zipFile, err := os.Create(output)
// 	if err != nil {
// 		return fmt.Errorf("could not create zip file: %w", err)
// 	}
// 	defer zipFile.Close()

// 	// Create a new zip archive
// 	zipWriter := zip.NewWriter(zipFile)
// 	defer zipWriter.Close()

// 	for _, file := range files {
// 		// Open the file to be zipped
// 		f, err := os.Open(file)
// 		if err != nil {
// 			return fmt.Errorf("could not open file %s: %w", file, err)
// 		}
// 		defer f.Close()

// 		// Create a writer for the file in the zip archive
// 		w, err := zipWriter.Create(file)
// 		if err != nil {
// 			return fmt.Errorf("could not create entry for file %s: %w", file, err)
// 		}

// 		// Copy the file content into the zip
// 		_, err = io.Copy(w, f)
// 		if err != nil {
// 			return fmt.Errorf("could not write file %s to zip: %w", file, err)
// 		}
// 	}

// 	return nil
// }

func (r Report) getReportList(id string) (list []ReportKeeper) {
	var rec ReportElasticConfig
	if postgresFlag {
		r.recPg = GetEReportConfigFromIdPg(id)
		rec = ReportElasticConfig{
			EmailID:              r.recPg.EmailID,
			ReportName:           r.recPg.ReportName,
			DashboardID:          r.recPg.DashboardID,
			DashboardName:        r.recPg.DashboardName,
			ReportType:           r.recPg.ReportType,
			Filter:               r.recPg.Filter,
			DashboardDescription: r.recPg.DashboardDescription,
			Resolution:           r.recPg.Resolution,
			FileType:             r.recPg.FileType,
			ReportPanels:         r.recPg.ReportPanels,
			Rconfig:              r.recPg.Rconfig,
		}
	} else {
		rec.GetEReportConfigFromId(id, r.getElasticClient())
	}

	// to remove older files
	// // rec.GetEReportConfigFromId(id, r.getElasticClient())
	// duration := getValidDate(rec.Rconfig.Schedule)

	// to remove older files
	// rklist := getFileDetails(id)
	list = getFileDetails(id)

	// if duration.IsZero() {
	// 	return []ReportKeeper{}
	// }

	// to remove older files
	// for i := 0; i < len(rklist); i++ {
	// 	reportK := rklist[i]
	// 	if time.Unix(reportK.Timestamp, 0).Before(duration) {
	// 		deleteFileDetails(reportK.FileId)
	// 		os.Remove(reportK.FileLocation + reportK.FileName)
	// 		rklist = append(rklist[:i], rklist[i+1:]...)
	// 	} else {
	// 		list = append(list, reportK)
	// 	}
	// }

	// to remove older files
	// dirloc := r.Cfg.DataPath + "/" + id + "/" // older path
	// files, err := ioutil.ReadDir(dirloc)
	// if err != nil {
	// 	// r.log.Error("no files", reportData.ReportName, err)
	// 	return []ReportKeeper{}
	// }
	// for _, f := range files {
	// 	fileName := f.Name()
	// 	if !hasFile(rklist, fileName) {
	// 		os.Remove(dirloc + fileName)
	// 	}
	// }
	return
}

func hasFile(s []ReportKeeper, e string) bool {
	for _, a := range s {
		if a.FileName == e {
			return true
		}
	}
	return false
}

func getValidDate(duration string) time.Time {
	if duration == "Monthly" {
		return time.Now().AddDate(0, -12, 0)
	} else if duration == "Daily" {
		return time.Now().AddDate(0, 0, -7)
	} else if duration == "Weekly" {
		return time.Now().AddDate(0, -1, 0)
	} else if duration == "Hourly" {
		return time.Now().AddDate(0, 0, -7)
	}
	return time.Time{}
}

func getSize(sizeInByte int64) string {
	size := float64(sizeInByte)
	var suffixes [5]string
	suffixes[0] = "B"
	suffixes[1] = "KB"
	suffixes[2] = "MB"
	suffixes[3] = "GB"
	suffixes[4] = "TB"

	base := math.Log(size) / math.Log(1024)
	getSize := Round(math.Pow(1024, base-math.Floor(base)), .5, 2)
	getSuffix := suffixes[int(math.Floor(base))]
	return strconv.FormatFloat(getSize, 'f', -1, 64) + " " + string(getSuffix)
}

func Round(val float64, roundOn float64, places int) (newVal float64) {
	var round float64
	pow := math.Pow(10, float64(places))
	digit := pow * val
	_, div := math.Modf(digit)
	if div >= roundOn {
		round = math.Ceil(digit)
	} else {
		round = math.Floor(digit)
	}
	newVal = round / pow
	return
}

func (r Report) getScheduledReportPath(id, filename string) string {
	dirloc := filepath.Join(r.Cfg.DataPath, id) + "/"
	return path.Join(dirloc, filename)
}

func (r *Report) purgeReportFilesAndData() {
	files, err := r.getAllFileNamesToRemoveFromDisk()
	if err != nil {
		return
	}
	i := 0
	for _, file := range files {
		fileStat, err := os.Stat(file)
		if err != nil {
			r.log.Error("Reporting error: purgeReportFilesAndData(), unable to remove file", file, err.Error())
			continue
		}
		if !fileStat.IsDir() {
			os.Remove(fileStat.Name())
			i++
		}
	}
	r.deleteOldFileData()
	r.log.Info("purgeReportFilesAndData: removed older reporting files: " + fmt.Sprint(i))
	r.clearAdhocFiles()
}

func (r *Report) clearAdhocFiles() error {
	r.log.Info("clearAdhocFiles: removing adhoc folder")
	dir := path.Join(r.Cfg.DataPath, "/reportDocs/adhoc")
	// entries, err := os.ReadDir(dir)
	// if err != nil {
	// 	return err
	// }
	// for _, e := range entries {
	// 	p := filepath.Join(dir, e.Name())
	// 	if err := os.RemoveAll(p); err != nil {
	// 		return err
	// 	}
	// }
	if err := os.RemoveAll(dir); err != nil {
		r.log.Error("report: adhoc folder remove failed: %v", err)
	}
	return nil
}

func (r *Report) purgeAlertEvalHistData() {
	r.deleteOldAlertEvalHistData()
}
