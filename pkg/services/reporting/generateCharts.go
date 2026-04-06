package reporting

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/grafana/grafana/pkg/models"
	"github.com/xuri/excelize/v2"
)

func generateChart(newXlsx *excelize.File, reportPanel models.ReportPanel, fullPanelName, date_histogram string) error {
	panelName := reportPanel.PanelName
	if reportPanel.PanelType == "graph" {
		// renderGraphChart(newXlsx, reportPanel.PanelName, reportPanel.PanelConf, dir)
		renderGraphChartEx(newXlsx, panelName, reportPanel.PanelConf, fullPanelName, date_histogram)
	} else if reportPanel.PanelType == "grafana-piechart-panel" {
		// renderPieChart(newXlsx, reportPanel.PanelName, reportPanel.PanelConf, dir)
		err := renderPieChartEx(newXlsx, panelName, reportPanel.PanelConf, fullPanelName)
		if err != nil {
			return err
		}
	}
	return nil
}

// render graph chart using excelize lib
func renderGraphChartEx(f *excelize.File, panelName, chartConf, fullPanelName, date_histogram string) {
	categories := make(map[string]string)
	values := make(map[string]interface{})
	var timeIndex int
	var cValues string
	var series []string

	panelchart := panelName + " chart"
	f.NewSheet(panelchart)

	rows, err := f.GetRows(panelName)
	if err != nil {
		panic(err)
	}
	if len(rows) < 1 {
		return
	}
	for i, row := range rows {
		// fmt.Println(i, row)
		if i == 0 {
			for j, rowCell := range row {
				if rowCell == "Time" || rowCell == "ts" || rowCell == date_histogram {
					timeIndex = j
					timecol := fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))
					cValues = panelName + "!$" + timecol + "$2:$" + timecol + "$" + strconv.Itoa(len(rows))
					categories[timecol+strconv.Itoa(i+1)] = rowCell
				}
				// fmt.Println(fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1), rowCell)
			}
		} else {
			for j, rowCell := range row {
				if rowCell == date_histogram {
					timeIndex = j
					timecol := fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))
					cValues = panelName + "!$" + timecol + "$2:$" + timecol + "$" + strconv.Itoa(len(rows))
					categories[timecol+strconv.Itoa(i+1)] = rowCell
				} else if j == timeIndex {
					categories[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowCell
				} else {
					if rowCell != "" {
						rowVal, err := strconv.Atoi(rowCell)
						if err != nil {
							rowValF, err := strconv.ParseFloat(fmt.Sprintf("%v", rowCell), 64)
							if err != nil {
								panic(err)
							}
							if j > 25 {
								values[fmt.Sprintf("%c", unicode.ToUpper(rune(j/26+64)))+fmt.Sprintf("%c", unicode.ToUpper(rune(j-26+65)))] = rowValF
							} else {
								values[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowValF
							}
						} else {
							if j > 25 {
								values[fmt.Sprintf("%c", unicode.ToUpper(rune(j/26+64)))+fmt.Sprintf("%c", unicode.ToUpper(rune(j-26+65)))] = rowVal
							} else {
								values[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowVal
							}
						}
					}
					if i == 1 {
						colcell := fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))
						if j > 25 {
							colcell = fmt.Sprintf("%c", unicode.ToUpper(rune(j/26+64))) + fmt.Sprintf("%c", unicode.ToUpper(rune(j-26+65)))
						}
						vValues := panelName + "!$" + colcell + "$2:$" + colcell + "$" + strconv.Itoa(len(rows))
						seriesStr := `{
							"name": "` + panelName + "!$" + colcell + "$1" + `",
							"categories": "` + cValues + `",
							"values": "` + vValues + `"
						}`
						series = append(series, seriesStr)
					}
				}
			}
		}
	}

	for k, v := range categories {
		f.SetCellValue(panelName, k, v)
	}
	for k, v := range values {
		f.SetCellValue(panelName, k, v)
	}

	if err := f.AddChart(panelchart, "A1", `{
		        "type": "line",
		        "series": [`+strings.Join(series, ",")+`],
		        "format":
		        {
		            "x_scale": 3.0,
		            "y_scale": 1.6,
		            "x_offset": 20,
		            "y_offset": 15,
		            "print_obj": true,
		            "lock_aspect_ratio": false,
		            "locked": false
		        },
		        "legend":
		        {
		            "position": "bottom",
		            "show_legend_key": false
		        },
		        "title":
		        {
		            "name": "`+fullPanelName+`"
		        },
		        "plotarea":
		        {
		            "show_bubble_size": false,
		            "show_cat_name": false,
		            "show_leader_lines": true,
		            "show_percent": false,
		            "show_series_name": false,
		            "show_val": false
		        },
		        "show_blanks_as": "gap"
		    }`); err != nil {
		fmt.Println(err)
	}
	f.Save()
}

// render pie chart using excelize
func renderPieChartEx(f *excelize.File, panelName, chartConf, fullPanelName string) error {
	chartConfVals := make(map[string]string)
	e := json.Unmarshal([]byte(chartConf), &chartConfVals)
	if e != nil {
		return e
	}

	rows, err := f.GetRows(panelName)
	if err != nil {
		panic(err)
	}
	if len(rows) < 1 {
		return nil
	}
	categories := make(map[string]string)
	values := make(map[string]int)

	// var rowlenth int

	// // // assert.NoError(t, f.AddChart("Sheet2", "X32", `{"type":"pie","series":[{"name":"Sheet1!$A$30","categories":"Sheet1!$A$30:$D$37","values":"Sheet1!$B$30:$B$37"}],"format":{"x_scale":1.0,"y_scale":1.0,"x_offset":15,"y_offset":10,"print_obj":true,"lock_aspect_ratio":false,"locked":false},"legend":{"position":"bottom","show_legend_key":false},"title":{"name":"Pie Chart"},"plotarea":{"show_bubble_size":true,"show_cat_name":false,"show_leader_lines":false,"show_percent":true,"show_series_name":false,"show_val":false},"show_blanks_as":"gap"}`))
	// for i, row := range rows {
	// 	if rowlenth == 0 {
	// 		rowlenth = len(row)
	// 	}
	// 	// fmt.Println(i, row)
	// 	if i == 0 {
	// 		for j, rowCell := range row {
	// 			categories[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowCell
	// 		}
	// 	} else {
	// 		for j, rowCell := range row {
	// 			if rowCell != "" {
	// 				rowVal, err := strconv.Atoi(rowCell)
	// 				if err != nil {
	// 					panic(err)
	// 				}
	// 				if len(rows) <= 2 {
	// 					values[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowVal
	// 				} else {
	// 					values[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+2)] = rowVal
	// 				}
	// 			}
	// 		}
	// 	}
	// }
	// for k, v := range categories {
	// 	f.SetCellValue(panelName, k, v)
	// }
	// for k, v := range values {
	// 	f.SetCellValue(panelName, k, v)
	// }

	// // // using excel formua to calculate rows
	// if len(rows) > 2 {
	// 	for i := 0; i < rowlenth; i++ {
	// 		cell := fmt.Sprintf("%c", unicode.ToUpper(rune(65+i)))
	// 		vformat := chartConfVals["valueName"]
	// 		if vformat == "min" {
	// 			err := f.SetCellFormula(panelName, cell+"2", "=MIN("+cell+"3:"+cell+strconv.Itoa(len(rows)+1)+")")
	// 			if err != nil {
	// 				panic(err)
	// 			}
	// 		} else if vformat == "max" {
	// 			err := f.SetCellFormula(panelName, cell+"2", "=MAX("+cell+"3:"+cell+strconv.Itoa(len(rows)+1)+")")
	// 			if err != nil {
	// 				panic(err)
	// 			}
	// 		} else if vformat == "total" {
	// 			err := f.SetCellFormula(panelName, cell+"2", "=SUM("+cell+"3:"+cell+strconv.Itoa(len(rows)+1)+")")
	// 			if err != nil {
	// 				panic(err)
	// 			}
	// 		} else if vformat == "avg" {
	// 			err := f.SetCellFormula(panelName, cell+"2", "=AVERAGE("+cell+"3:"+cell+strconv.Itoa(len(rows)+1)+")")
	// 			if err != nil {
	// 				panic(err)
	// 			}
	// 		} else if vformat == "current" {
	// 			// =Sheet1!A1.
	// 			err := f.SetCellFormula(panelName, cell+"2", "="+panelName+"!$"+cell+"$3")
	// 			if err != nil {
	// 				panic(err)
	// 			}
	// 		}
	// 	}
	// 	// hide the row with formula
	// 	// err = f.SetRowVisible(panelName, 2, false)
	// 	// if err != nil {
	// 	// 	panic(err)
	// 	// }
	// }

	// Manual calc
	cols, err := f.GetCols(panelName)
	if err != nil {
		panic(err)
	}
	if len(cols[0]) > 2 {
		for icol, col := range cols {
			categories[fmt.Sprintf("%c", unicode.ToUpper(rune(icol+65)))+"1"] = col[0]
			vformat := chartConfVals["valueName"]
			if vformat == "min" {
				var min int
				for i, cell := range col {
					icell, _ := strconv.Atoi(cell)
					if icell > 0 {
						if i == 0 || (icell < min || min == 0) {
							min = icell
						}
					}
				}
				values[fmt.Sprintf("%c", unicode.ToUpper(rune(icol+65)))+"2"] = min
			} else if vformat == "max" {
				var max int
				for i, cell := range col {
					icell, _ := strconv.Atoi(cell)
					if i == 0 || (icell > max) {
						max = icell
					}
				}
				values[fmt.Sprintf("%c", unicode.ToUpper(rune(icol+65)))+"2"] = max
			} else if vformat == "total" {
				var sum int
				for _, cell := range col {
					icell, _ := strconv.Atoi(cell)
					sum += icell
				}
				values[fmt.Sprintf("%c", unicode.ToUpper(rune(icol+65)))+"2"] = sum
			} else if vformat == "avg" {
				var sum int
				var min int
				for _, cell := range col {
					icell, _ := strconv.Atoi(cell)
					sum += icell
					if icell > 0 {
						if icol == 0 || (icell < min || min == 0) {
							min = icell
						}
					}
				}
				avg := sum / len(col)
				if avg <= 0 {
					avg = min
				}
				values[fmt.Sprintf("%c", unicode.ToUpper(rune(icol+65)))+"2"] = avg
			} else if vformat == "current" {
				icell, err := strconv.Atoi(rows[1][icol])
				if err != nil {
					return err
				}
				values[fmt.Sprintf("%c", unicode.ToUpper(rune(icol+65)))+"2"] = icell
			}
		}
		f.NewSheet(panelName + "temp")
		f.DeleteSheet(panelName)
		f.NewSheet(panelName)
		f.DeleteSheet(panelName + "temp")

		for k, v := range categories {
			f.SetCellValue(panelName, k, v)
		}
		for k, v := range values {
			f.SetCellValue(panelName, k, v)
		}
	} else {
		var rowlenth int
		for i, row := range rows {
			if rowlenth == 0 {
				rowlenth = len(row)
			}
			if i == 0 {
				for j, rowCell := range row {
					categories[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowCell
				}
			} else {
				for j, rowCell := range row {
					if rowCell != "" {
						rowVal, err := strconv.Atoi(rowCell)
						if err != nil {
							panic(err)
						}
						if len(rows) <= 2 {
							values[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+1)] = rowVal
						} else {
							values[fmt.Sprintf("%c", unicode.ToUpper(rune(j+65)))+strconv.Itoa(i+2)] = rowVal
						}
					}
				}
			}
		}
		for k, v := range categories {
			f.SetCellValue(panelName, k, v)
		}
		for k, v := range values {
			f.SetCellValue(panelName, k, v)
		}
	}

	var chartType string
	if chartConfVals["pieType"] == "donut" {
		chartType = "doughnut"
	} else {
		chartType = "pie"
	}

	// cValues := "!$A$1:$E$1"
	// vValues := "!$A$2:$E$2"
	cellStr := fmt.Sprintf("%c", unicode.ToUpper(rune(65+len(rows[0])-1)))
	cValues := panelName + "!$A$1:$" + cellStr + "$1"
	vValues := panelName + "!$A$2:$" + cellStr + "$2"

	panelchart := panelName + " chart"
	f.NewSheet(panelchart)

	if err := f.AddChart(panelchart, "A1", `{
        "type": "`+chartType+`",
        "series": [
        {
            "categories": "`+cValues+`",
            "values": "`+vValues+`"
        }],
        "format":
        {
            "x_scale": 1.5,
            "y_scale": 1.5,
            "x_offset": 15,
            "y_offset": 15,
            "print_obj": true,
            "lock_aspect_ratio": false,
            "locked": false
        },
        "legend":
        {
            "position": "right",
            "show_legend_key": false
        },
        "title":
        {
            "name": "`+fullPanelName+`"
        },
        "plotarea":
        {
            "show_bubble_size": true,
            "show_cat_name": false,
            "show_leader_lines": false,
            "show_percent": true,
            "show_series_name": false,
            "show_val": true
        },
        "show_blanks_as": "gap"
    }`); err != nil {
		fmt.Println(err)
	}
	f.Save()
	return nil
}

// func trimSheetName(name string) string {
// 	if strings.ContainsAny(name, ":\\/?*[]") || utf8.RuneCountInString(name) > 24 {
// 		r := make([]rune, 0, 24)
// 		for _, v := range name {
// 			switch v {
// 			case 58, 92, 47, 63, 42, 91, 93: // replace :\/?*[]
// 				continue
// 			default:
// 				r = append(r, v)
// 			}
// 			if len(r) == 24 {
// 				break
// 			}
// 		}
// 		name = string(r)
// 	}
// 	return name
// }

func trimSheetName(name string) string {
	if len(name) > 23 {
		name = name[:23]
	}
	r := make([]rune, 0, 23)
	for _, v := range name {
		if (v > 64 && v < 91) || (v > 96 && v < 123) || (v > 47 && v < 58) {
			r = append(r, v)
		}
	}
	return string(r)
}
