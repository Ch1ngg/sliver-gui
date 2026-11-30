package main

import (
	"reflect"
	"testing"
)

func TestAppFacadePromotesFrontendMethods(t *testing.T) {
	appType := reflect.TypeOf(NewApp())
	for _, name := range []string{
		"Connect",
		"GenerateImplant",
		"ListScripts",
		"ArmoryList",
		"AppVersion",
	} {
		if _, ok := appType.MethodByName(name); !ok {
			t.Errorf("Wails-bound App does not expose %s", name)
		}
	}
}
