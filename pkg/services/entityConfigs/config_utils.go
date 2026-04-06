package entityConfigs

import (
	"strconv"
	"strings"
)

func containsInt(s []int, e int) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func ContainsString(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func GetPollingInterval(pis string) (int, error) {
	if pis == "" {
		return 0, nil
	}
	chars := strings.Split(pis, "")
	if chars[len(chars)-1] == "s" {
		return 0, nil
	} else {
		val, err := strconv.Atoi(pis)
		if err != nil {
			return 0, nil
		}
		return val, nil
	}
}

// mergeConfigurations(old, new to be changed)
// func MergeConfigurations(a, b interface{}) error {
// 	va := reflect.ValueOf(a).Elem()
// 	vb := reflect.ValueOf(b).Elem()
// 	// vb = vb.Elem()

// 	for i := 0; i < vb.NumField(); i++ {
// 		field := vb.Field(i)
// 		if field.CanInterface() && (isZeroOfUnderlyingType(field.Interface(), field, vb.Field(i))) {
// 			name := vb.Type().Field(i).Name
// 			// fmt.Println(a)
// 			fa := va.FieldByName(name)
// 			if fa.IsValid() {
// 				if field.CanSet() {
// 					field.Set(fa)
// 				}
// 			}
// 		}
// 	}
// 	return nil
// }

// func isZeroOfUnderlyingType(x interface{}, field reflect.Value, field2 reflect.Value) bool {
// 	if fmt.Sprint(reflect.TypeOf(field.Interface())) == "bool" {
// 		return !field.Bool()
// 	}
// 	return reflect.DeepEqual(x, reflect.Zero(reflect.TypeOf(x)).Interface())
// }
