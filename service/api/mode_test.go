package scraperapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	scraperapi "github.com/zenrows/zenrows-go-sdk/service/api"
)

func TestFetchSendsModeAuto(t *testing.T) {
	var gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := scraperapi.NewClient(scraperapi.WithBaseURL(server.URL), scraperapi.WithAPIKey("test-key"))

	params := &scraperapi.RequestParameters{Mode: scraperapi.ModeAuto}
	if _, err := client.Get(context.Background(), "https://example.com", params); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotQuery, "mode=auto") {
		t.Fatalf("expected query to contain mode=auto, got %q", gotQuery)
	}
}

func TestValidateRejectsInvalidMode(t *testing.T) {
	params := &scraperapi.RequestParameters{Mode: "bogus"}
	if err := params.Validate(); err == nil {
		t.Fatal("expected an error for an invalid mode")
	}
}

func TestValidateAcceptsModeAuto(t *testing.T) {
	params := &scraperapi.RequestParameters{Mode: scraperapi.ModeAuto}
	if err := params.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAcceptsEmptyMode(t *testing.T) {
	params := &scraperapi.RequestParameters{}
	if err := params.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// modeAutoParams returns one request per parameter that the API accepts with either its usual
// requirement (js_render or premium_proxy) or mode=auto.
func modeAutoParams() map[string]scraperapi.RequestParameters {
	return map[string]scraperapi.RequestParameters{
		"proxy_country":   {ProxyCountry: "us"},
		"js_instructions": {JSInstructions: `[{"click":"#id"}]`},
		"screenshot":      {Screenshot: true},
	}
}

func TestValidateAllowsParamsSupportedByModeAuto(t *testing.T) {
	for name, params := range modeAutoParams() {
		params.Mode = scraperapi.ModeAuto
		if err := params.Validate(); err != nil {
			t.Errorf("%s: expected no error with Mode set to ModeAuto, got: %v", name, err)
		}

		params.Mode = ""
		params.CustomParams = map[string]string{"mode": "auto"}
		if err := params.Validate(); err != nil {
			t.Errorf("%s: expected no error with a mode=auto custom param, got: %v", name, err)
		}
	}
}

func TestValidateRejectsParamsWhenCustomParamReplacesModeAuto(t *testing.T) {
	for name, params := range modeAutoParams() {
		// custom params are written last, so this request is sent with an empty mode
		params.Mode = scraperapi.ModeAuto
		params.CustomParams = map[string]string{"mode": ""}
		if err := params.Validate(); err == nil {
			t.Errorf("%s: expected an error when the request is not sent with mode=auto", name)
		}
	}
}

func TestValidateRejectsJSRenderOnlyFieldsWithModeAuto(t *testing.T) {
	cases := map[string]*scraperapi.RequestParameters{
		"wait":            {WaitMilliseconds: 100},
		"wait_for":        {WaitForSelector: "#id"},
		"block_resources": {BlockResources: []scraperapi.ResourceType{scraperapi.ResourceTypeImage}},
	}
	for name, p := range cases {
		p.Mode = scraperapi.ModeAuto
		if err := p.Validate(); err == nil {
			t.Errorf("%s: expected an error when JSRender is not enabled", name)
		}
	}
}

func TestExtractSendsParamsSupportedByModeAuto(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := scraperapi.NewClient(scraperapi.WithBaseURL(server.URL), scraperapi.WithAPIKey("test-key"))

	for name, params := range modeAutoParams() {
		gotQuery = nil
		if _, err := client.Extract(context.Background(), "https://example.com", &params); err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
			continue
		}
		if gotQuery.Get("mode") != "auto" || gotQuery.Get(name) == "" {
			t.Errorf("%s: expected it to be sent with mode=auto, got %q", name, gotQuery.Encode())
		}

		params.DisableAdaptiveStealth = true
		if _, err := client.Extract(context.Background(), "https://example.com", &params); err == nil {
			t.Errorf("%s: expected an error with DisableAdaptiveStealth", name)
		}
	}
}
