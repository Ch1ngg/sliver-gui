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

func TestAppFacadeUsesMainDTOs(t *testing.T) {
	appType := reflect.TypeOf(NewApp())
	tests := []struct {
		name string
		in   []reflect.Type
		out  []reflect.Type
	}{
		{name: "Connect", in: []reflect.Type{reflect.TypeOf("")}, out: []reflect.Type{reflect.TypeOf(ConnectResult{})}},
		{name: "GenerateImplant", in: []reflect.Type{reflect.TypeOf(GenerateRequest{})}, out: []reflect.Type{reflect.TypeOf(GenerateResult{})}},
		{name: "ListScripts", out: []reflect.Type{reflect.TypeOf([]ScriptInfo{})}},
		{name: "ArmoryList", out: []reflect.Type{reflect.TypeOf([]ArmoryPackage{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "AppVersion", out: []reflect.Type{reflect.TypeOf(BuildInfo{})}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			method, ok := appType.MethodByName(test.name)
			if !ok {
				t.Fatalf("method %s is missing", test.name)
			}
			if method.Type.NumIn() != len(test.in)+1 {
				t.Fatalf("%s has %d inputs, want receiver plus %d", test.name, method.Type.NumIn(), len(test.in))
			}
			for i, want := range test.in {
				if got := method.Type.In(i + 1); got != want {
					t.Errorf("%s input %d = %v, want %v", test.name, i, got, want)
				}
			}
			if method.Type.NumOut() != len(test.out) {
				t.Fatalf("%s has %d outputs, want %d", test.name, method.Type.NumOut(), len(test.out))
			}
			for i, want := range test.out {
				if got := method.Type.Out(i); got != want {
					t.Errorf("%s output %d = %v, want %v", test.name, i, got, want)
				}
			}
		})
	}
}

func TestAppFacadeExcludesInternalAppDTOs(t *testing.T) {
	appType := reflect.TypeOf(NewApp())
	for i := range appType.NumMethod() {
		method := appType.Method(i)
		for input := 1; input < method.Type.NumIn(); input++ {
			assertNoInternalAppDTO(t, method.Name, method.Type.In(input), map[reflect.Type]bool{})
		}
		for output := range method.Type.NumOut() {
			assertNoInternalAppDTO(t, method.Name, method.Type.Out(output), map[reflect.Type]bool{})
		}
	}
}

func assertNoInternalAppDTO(t *testing.T, method string, typ reflect.Type, visited map[reflect.Type]bool) {
	t.Helper()
	if typ.PkgPath() == "sliver-gui/internal/app" {
		t.Errorf("%s exposes internal DTO %v", method, typ)
		return
	}
	if visited[typ] {
		return
	}
	visited[typ] = true
	switch typ.Kind() {
	case reflect.Array, reflect.Chan, reflect.Pointer, reflect.Slice:
		assertNoInternalAppDTO(t, method, typ.Elem(), visited)
	case reflect.Map:
		assertNoInternalAppDTO(t, method, typ.Key(), visited)
		assertNoInternalAppDTO(t, method, typ.Elem(), visited)
	case reflect.Struct:
		for i := range typ.NumField() {
			assertNoInternalAppDTO(t, method, typ.Field(i).Type, visited)
		}
	}
}
