package main

import (
	"encoding/json"
	"reflect"
	"testing"

	gui "sliver-gui/internal/app"
)

func TestAppFacadePromotesFrontendMethods(t *testing.T) {
	appType := reflect.TypeOf(NewApp())
	for _, name := range []string{
		"Connect",
		"GenerateImplant",
		"ListScripts",
		"ArmoryList",
		"GeoIPStatus",
		"ChooseGeoIPDatabase",
		"ReadHTTPC2ProfileFile",
		"ExportHTTPC2Profile",
		"ExecuteChildren",
		"FetchLoot",
		"ChooseLocalDirectory",
		"InstallExtension",
		"RemoveExtension",
		"LookupIPLocation",
		"AppVersion",
		"ChooseLocalFile",
		"WriteRemoteTextFile",
		"GetWebsite",
		"ReadWebsiteContent",
		"CreateWebsite",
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
		{name: "FileBrowserRoots", in: []reflect.Type{reflect.TypeOf("")}, out: []reflect.Type{reflect.TypeOf(FileBrowserRootsResult{})}},
		{name: "StartListener", in: []reflect.Type{reflect.TypeOf(ListenerRequest{})}, out: []reflect.Type{reflect.TypeOf(StartListenerResult{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "ChooseCertificatePair", out: []reflect.Type{reflect.TypeOf(CertificatePairSelection{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "GetWebsite", in: []reflect.Type{reflect.TypeOf("")}, out: []reflect.Type{reflect.TypeOf(WebsiteDetail{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "SetStagedBuilds", in: []reflect.Type{reflect.TypeOf([]string{})}, out: []reflect.Type{reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "ListHTTPStaging", out: []reflect.Type{reflect.TypeOf([]HTTPStagingView{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "ReadHTTPC2ProfileFile", in: []reflect.Type{reflect.TypeOf("")}, out: []reflect.Type{reflect.TypeOf(HTTPC2ProfileFile{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "ExecuteChildren", in: []reflect.Type{reflect.TypeOf(""), reflect.TypeOf(false)}, out: []reflect.Type{reflect.TypeOf([]ExecuteChildView(nil)), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "FetchLoot", in: []reflect.Type{reflect.TypeOf("")}, out: []reflect.Type{reflect.TypeOf(LootContentView{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "StopJobs", in: []reflect.Type{reflect.TypeOf([]uint32{})}, out: []reflect.Type{reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "ListScripts", out: []reflect.Type{reflect.TypeOf([]ScriptInfo{})}},
		{name: "ArmoryList", out: []reflect.Type{reflect.TypeOf([]ArmoryPackage{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "AppVersion", out: []reflect.Type{reflect.TypeOf(BuildInfo{})}},
		{name: "GeoIPStatus", out: []reflect.Type{reflect.TypeOf(GeoIPStatus{})}},
		{name: "ChooseGeoIPDatabase", out: []reflect.Type{reflect.TypeOf(GeoIPStatus{}), reflect.TypeOf((*error)(nil)).Elem()}},
		{name: "LookupIPLocation", in: []reflect.Type{reflect.TypeOf("")}, out: []reflect.Type{reflect.TypeOf(GeoIPLocation{}), reflect.TypeOf((*error)(nil)).Elem()}},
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

func TestConvertGeoIPLocationFromGUI(t *testing.T) {
	latitude, longitude := 37.5, -122.25
	input := gui.GeoIPLocation{
		IP:          "8.8.8.8",
		Kind:        "public",
		Found:       true,
		Country:     "United States",
		CountryCode: "US",
		Latitude:    &latitude,
		Longitude:   &longitude,
		TimeZone:    "America/Los_Angeles",
	}
	got := convertGeoIPLocationFromGUI(input)
	if got.Latitude == nil || *got.Latitude != latitude {
		t.Fatalf("converted latitude = %v, want %v", got.Latitude, latitude)
	}
	if got.Longitude == nil || *got.Longitude != longitude {
		t.Fatalf("converted longitude = %v, want %v", got.Longitude, longitude)
	}
	if got.CountryCode != "US" || got.TimeZone != "America/Los_Angeles" {
		t.Fatalf("converted location = %+v, want country code and timezone", got)
	}

	unknown := convertGeoIPLocationFromGUI(gui.GeoIPLocation{IP: "1.1.1.1", Kind: "public", Found: true, Country: "Australia"})
	if unknown.Latitude != nil || unknown.Longitude != nil {
		t.Fatalf("converted unknown coordinates = %v,%v, want nil", unknown.Latitude, unknown.Longitude)
	}
}

func TestConvertFileBrowserRootsResultFromGUI(t *testing.T) {
	input := gui.FileBrowserRootsResult{
		OS: "windows",
		Roots: []gui.FileRoot{{
			Name:       "D:",
			Path:       `D:\`,
			Label:      "Data",
			FileSystem: "NTFS",
			FreeSpace:  4096,
		}},
		Error: "partial failure",
	}
	want := FileBrowserRootsResult{
		OS: "windows",
		Roots: []FileRoot{{
			Name:       "D:",
			Path:       `D:\`,
			Label:      "Data",
			FileSystem: "NTFS",
			FreeSpace:  4096,
		}},
		Error: "partial failure",
	}
	if got := convertFileBrowserRootsResultFromGUI(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("convertFileBrowserRootsResultFromGUI() = %#v, want %#v", got, want)
	}
}

func TestConvertWebsiteDetailFromGUI(t *testing.T) {
	input := gui.WebsiteDetail{
		ID:   "website-id",
		Name: "docs",
		Contents: []gui.WebsiteContentView{
			{Path: "/index.html", ContentType: "text/html; charset=utf-8", Size: 128},
			{Path: "/about.txt", ContentType: "text/plain; charset=utf-8", Size: 64},
		},
	}
	want := WebsiteDetail{
		ID:   "website-id",
		Name: "docs",
		Contents: []WebsiteContentView{
			{Path: "/index.html", ContentType: "text/html; charset=utf-8", Size: 128},
			{Path: "/about.txt", ContentType: "text/plain; charset=utf-8", Size: 64},
		},
	}
	if got := convertWebsiteDetailFromGUI(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("convertWebsiteDetailFromGUI() = %#v, want %#v", got, want)
	}
}

func TestConvertHostViewFromGUI(t *testing.T) {
	input := gui.HostView{ID: "host-1", Hostname: "host", IOCs: []gui.HostIOCView{{ID: "ioc-1", Path: "C:\\tmp\\a.exe", FileHash: "hash"}}}
	want := HostView{ID: "host-1", Hostname: "host", IOCs: []HostIOCView{{ID: "ioc-1", Path: "C:\\tmp\\a.exe", FileHash: "hash"}}}
	if got := convertHostViewFromGUI(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("convertHostViewFromGUI() = %#v, want %#v", got, want)
	}
}

func TestConvertHTTPStagingViewFromGUI(t *testing.T) {
	input := []gui.HTTPStagingView{{
		Name:       "staged-build",
		ResourceID: 42,
		URLs:       []string{"https://stage.example:443/stage?id=42"},
		Error:      "",
	}}
	want := []HTTPStagingView{{
		Name:       "staged-build",
		ResourceID: 42,
		URLs:       []string{"https://stage.example:443/stage?id=42"},
		Error:      "",
	}}
	if got := convertHTTPStagingViewFromGUISlice(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("convertHTTPStagingViewFromGUISlice() = %#v, want %#v", got, want)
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

func TestListenerDTOsHaveIdenticalJSONFields(t *testing.T) {
	assertGenerateJSONShape(t, reflect.TypeOf(ListenerRequest{}), reflect.TypeOf(gui.ListenerRequest{}))
	assertGenerateJSONShape(t, reflect.TypeOf(JobView{}), reflect.TypeOf(gui.JobView{}))
	assertGenerateJSONShape(t, reflect.TypeOf(CertificatePairSelection{}), reflect.TypeOf(gui.CertificatePairSelection{}))
}

func TestBuildAndHTTPStagingDTOsHaveIdenticalJSONFields(t *testing.T) {
	assertGenerateJSONShape(t, reflect.TypeOf(BuildView{}), reflect.TypeOf(gui.BuildView{}))
	assertGenerateJSONShape(t, reflect.TypeOf(HTTPStagingView{}), reflect.TypeOf(gui.HTTPStagingView{}))
}

func TestGenerateRequestDTOsHaveIdenticalJSONFields(t *testing.T) {
	assertGenerateJSONShape(t, reflect.TypeOf(GenerateRequest{}), reflect.TypeOf(gui.GenerateRequest{}))
	assertGenerateJSONShape(t, reflect.TypeOf(ProfileView{}), reflect.TypeOf(GenerateRequest{}))
	assertGenerateJSONShape(t, reflect.TypeOf(gui.ProfileView{}), reflect.TypeOf(gui.GenerateRequest{}))
}

func assertGenerateJSONShape(t *testing.T, mainType, internalType reflect.Type) {
	t.Helper()
	if mainType.NumField() != internalType.NumField() {
		t.Fatalf("field count = %d/%d", mainType.NumField(), internalType.NumField())
	}
	for i := range mainType.NumField() {
		mainField := mainType.Field(i)
		internalField := internalType.Field(i)
		if mainField.Name != internalField.Name || mainField.Tag.Get("json") != internalField.Tag.Get("json") || mainField.Type.Kind() != internalField.Type.Kind() {
			t.Errorf("field %d = %v/%v, want matching names, JSON tags, and kinds", i, mainField, internalField)
		}
		if mainField.Name == "Shellcode" {
			assertGenerateJSONShape(t, mainField.Type.Elem(), internalField.Type.Elem())
		}
	}
}

func TestConvertGenerateRequestPreservesCompleteJSON(t *testing.T) {
	const input = `{
		"name":"build-1","goos":"windows","goarch":"amd64","format":"shellcode",
		"c2Url":"mtls://c2.example.test:8888","debug":true,"beacon":true,"interval":30,"jitter":5,"timingSet":true,
		"templateName":"custom","connectionStrategy":"rd","reconnectSeconds":0,"pollTimeoutSeconds":8,
		"maxConnectionErrors":10,"evasion":true,"obfuscateSymbols":false,"netGo":false,"runAtLoad":true,
		"exports":"Main","canaryDomains":"one.test","httpC2Profile":"web","wgPeerTunIp":"100.64.0.2",
		"wgKeyExchangePort":1337,"wgTcpCommsPort":8888,"limitDomainJoined":true,
		"limitDatetime":"2027-01-01","limitHostname":"host","limitUsername":"user",
		"limitFileExists":"marker","limitLocale":"en-US","shellcode":{
			"compress":false,"entropy":2,"exitOption":2,"bypass":1,"headers":2,
			"runInThread":true,"unicode":true,"originalEntryPoint":4096
		}
	}`
	var request GenerateRequest
	if err := json.Unmarshal([]byte(input), &request); err != nil {
		t.Fatal(err)
	}
	convertedJSON, err := json.Marshal(convertGenerateRequestToGUI(request))
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(convertedJSON, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("converted JSON = %s, want %s", convertedJSON, input)
	}
	profileJSON, err := json.Marshal(convertProfileViewFromGUI(gui.ProfileView(convertGenerateRequestToGUI(request))))
	if err != nil {
		t.Fatal(err)
	}
	got = nil
	if err := json.Unmarshal(profileJSON, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("profile JSON = %s, want %s", profileJSON, input)
	}
}
