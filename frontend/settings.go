package main

import (
	"os"
	"reflect"
	"strconv"

	"github.com/joho/godotenv"
)

type Settings struct {
	// The endpoint for the Open Match Frontend service.
	CLIENT_CRT           string `default:"client.crt"`
	CLIENT_KEY           string `default:"client.key"`
	CA_CRT               string `default:"ca.crt"`
	AGONES_ALLOCATOR_URL string `default:"agones-allocator.agones-system.svc.cluster.local"`
	NAMESPACE            string `default:"default"`
	MULTICLUSTER         bool   `default:"false"`
}

func load_Env(settings interface{}) {
	// load data from env
	godotenv.Load()
	v := reflect.ValueOf(settings).Elem()

	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		value := os.Getenv(field.Name)
		if value == "" {
			value = field.Tag.Get("default")
		}
		can_set := v.Field(i).CanSet()
		_type := field.Type.Kind()
		if can_set && _type == reflect.String {
			v.Field(i).SetString(value)
		}
		if can_set && _type == reflect.Int || _type == reflect.Int32 || _type == reflect.Int64 {
			val, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				continue
			}
			v.Field(i).SetInt(val)
		}
		if can_set && _type == reflect.Bool {
			if value == "true" {
				v.Field(i).SetBool(true)
			} else {
				v.Field(i).SetBool(false)
			}
		}
	}
}

func Get_Settings() Settings {
	var settings Settings
	load_Env(&settings)
	return settings
}
