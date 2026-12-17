package fake

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

const testKey = "test-key"

// testClients holds the client of each test fake. The tests do not run in parallel.
var testClients = map[*Server]*http.Client{}

func (s *Server) httpClientForTest() *http.Client { return testClients[s] }

// start runs a fake and returns a client that trusts its certificate.
func start(t *testing.T, names []string) (*Server, func(method, path string, body any) (int, map[string]any)) {
	t.Helper()
	cert, caPEM, err := NewCertificate()
	if err != nil {
		t.Fatal(err)
	}
	s := New(names)
	s.RequireKey(testKey)
	if err := s.Start(cert); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(caPEM)
	// The client dials the fake directly, so the tests pass on a host that cannot resolve Host.
	addr := fmt.Sprintf("127.0.0.1:%d", s.Port())
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	client := &http.Client{Transport: &http.Transport{
		DialContext:     dial,
		TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
	}}
	testClients[s] = client

	call := func(method, path string, body any) (int, map[string]any) {
		t.Helper()
		var reader io.Reader
		if body != nil {
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			reader = bytes.NewReader(data)
		}
		url := fmt.Sprintf("https://%s:%d%s", Host, s.Port(), path)
		req, err := http.NewRequest(method, url, reader)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+testKey)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	return s, call
}

func TestAlertLifecycle(t *testing.T) {
	s, call := start(t, nil)

	s.SetPhase("create")
	status, created := call(http.MethodPost, "/mgmt/openapi/5/alerts/alerts/v3",
		map[string]any{"alertDefProperties": map[string]any{"name": "cpu"}, "requestId": "r"})
	if status != http.StatusOK {
		t.Fatalf("create: status %d", status)
	}
	def := created["alertDef"].(map[string]any)
	id := def["id"].(string)
	if def["alertDefProperties"].(map[string]any)["name"] != "cpu" {
		t.Fatalf("create echoes the properties: %v", def)
	}
	for _, field := range []string{"createdTime", "updatedTime", "alertVersionId"} {
		if def[field] == nil {
			t.Errorf("create response has no %s", field)
		}
	}

	s.SetPhase("before")
	status, _ = call(http.MethodPut, "/mgmt/openapi/5/alerts/alerts/v3",
		map[string]any{"id": id, "alertDefProperties": map[string]any{"name": "cpu 2"}})
	if status != http.StatusOK {
		t.Fatalf("replace: status %d", status)
	}
	// An older SDK calls another path and API version; it reaches the same store.
	status, got := call(http.MethodGet, "/mgmt/openapi/3/alerts/alerts-general/v3/"+id, nil)
	if status != http.StatusOK {
		t.Fatalf("get: status %d", status)
	}
	if name := got["alertDef"].(map[string]any)["alertDefProperties"].(map[string]any)["name"]; name != "cpu 2" {
		t.Fatalf("get after replace: name %v", name)
	}

	status, _ = call(http.MethodPut, "/mgmt/openapi/5/alerts/alerts/v3", map[string]any{"id": "missing"})
	if status != http.StatusNotFound {
		t.Fatalf("replace of an unknown id: status %d, want 404", status)
	}

	records := s.Records()
	if len(records) != 4 {
		t.Fatalf("records: %d, want 4", len(records))
	}
	if records[0].Phase != "create" || records[1].Phase != "before" {
		t.Errorf("phases: %q %q", records[0].Phase, records[1].Phase)
	}
	if records[2].Path != "/mgmt/openapi/3/alerts/alerts-general/v3/"+id {
		t.Errorf("the record keeps the full path: %q", records[2].Path)
	}
	if !records[1].IsWrite() || records[2].IsWrite() {
		t.Errorf("IsWrite: PUT %v, GET %v", records[1].IsWrite(), records[2].IsWrite())
	}

	// The API answers 404 to a Delete of an object that is gone.
	if status, _ := call(http.MethodDelete, "/mgmt/openapi/5/alerts/alerts/v3/"+id, nil); status != http.StatusOK {
		t.Fatalf("delete: status %d, want 200", status)
	}
	if status, _ := call(http.MethodDelete, "/mgmt/openapi/5/alerts/alerts/v3/"+id, nil); status != http.StatusNotFound {
		t.Fatalf("delete again: status %d, want 404", status)
	}
}

func TestUnsupportedEndpoint(t *testing.T) {
	s, call := start(t, nil)
	status, _ := call(http.MethodPost, "/mgmt/openapi/5/dashboards/v1", map[string]any{})
	if status != http.StatusNotImplemented {
		t.Fatalf("status %d, want 501", status)
	}
	if records := s.Records(); len(records) != 1 || !records[0].Unsupported {
		t.Fatalf("the record marks the request unsupported: %+v", records)
	}
}

func TestNameLookups(t *testing.T) {
	_, call := start(t, []string{"backend-hook"})

	_, hooks := call(http.MethodGet, "/mgmt/openapi/5/integrations/webhooks/v1", nil)
	deployed := hooks["deployed"].([]any)
	if len(deployed) != 1 {
		t.Fatalf("deployed: %v", deployed)
	}
	hook := deployed[0].(map[string]any)
	for _, field := range []string{"id", "externalId", "name", "type", "createdAt", "updatedAt"} {
		if hook[field] == nil {
			t.Errorf("the webhook summary has no %s (the SDK requires it)", field)
		}
	}
	if hook["name"] != "backend-hook" {
		t.Errorf("name %v", hook["name"])
	}

	_, alerts := call(http.MethodGet, "/mgmt/openapi/5/alerts/alerts/v3", nil)
	defs := alerts["alertDefs"].([]any)
	if len(defs) != 1 || defs[0].(map[string]any)["id"] != nameID(AlertKind, "backend-hook") {
		t.Fatalf("alertDefs: %v", defs)
	}

	_, slos := call(http.MethodGet, "/mgmt/openapi/5/slo/slos/v1", nil)
	items := slos["slos"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["sloTimeFrame"] == nil {
		t.Fatalf("slos: %v", items)
	}

	// The same name gives the same id in every run, so two versions get the same id.
	if nameID(webhookKind, "backend-hook") != hook["id"] {
		t.Errorf("the id of a looked-up name is not stable")
	}
}

func TestWebhookExternalID(t *testing.T) {
	_, call := start(t, nil)
	_, created := call(http.MethodPost, "/mgmt/openapi/5/integrations/webhooks/v1",
		map[string]any{"data": map[string]any{"name": "hook", "slack": map[string]any{"url": "https://example.com"}}})
	id := created["id"].(string)

	status, got := call(http.MethodGet, "/mgmt/openapi/5/integrations/webhooks/v1/"+id, nil)
	if status != http.StatusOK {
		t.Fatalf("get: status %d", status)
	}
	hook := got["webhook"].(map[string]any)
	if _, isNumber := hook["externalId"].(float64); !isNumber {
		t.Fatalf("externalId is not a number: %v", hook["externalId"])
	}
	if hook["slack"] == nil || hook["type"] != webhookTypeGeneric {
		t.Fatalf("the webhook echoes its data and has a type: %v", hook)
	}
}

func TestRoutePath(t *testing.T) {
	cases := map[string]string{
		"/mgmt/openapi/5/alerts/alerts/v3":     "/alerts/alerts/v3",
		"/mgmt/openapi/3/alerts/alerts/v3/abc": "/alerts/alerts/v3/abc",
		"/other":                               "/other",
	}
	for in, want := range cases {
		if got := RoutePath(in); got != want {
			t.Errorf("RoutePath(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestConnectorPatch checks the PATCH of newer SDKs: it writes the store of the PUT, sets the
// fields of the mask from the body, clears a masked field that the body leaves out, and keeps the rest.
func TestConnectorPatch(t *testing.T) {
	_, call := start(t, nil)
	status, out := call(http.MethodPost, ncBase+"/connectors", map[string]any{"connector": map[string]any{"name": "a", "description": "d", "type": "SLACK"}})
	created, _ := out["connector"].(map[string]any)
	id, _ := created["id"].(string)
	if status != http.StatusOK || id == "" {
		t.Fatalf("create: %d %v", status, out)
	}
	status, out = call(http.MethodPatch, ncBase+"/connectors/"+id+"?update_mask=name,description", map[string]any{"name": "b"})
	if status != http.StatusOK || out["name"] != "b" || out["description"] != nil || out["type"] != "SLACK" || out["id"] != id {
		t.Fatalf("patch: %d %v", status, out)
	}
	status, out = call(http.MethodGet, ncBase+"/connectors/"+id, nil)
	if got, _ := out["connector"].(map[string]any); status != http.StatusOK || got["name"] != "b" || got["description"] != nil {
		t.Errorf("get after patch: %d %v", status, out)
	}
	if status, out := call(http.MethodPatch, ncBase+"/connectors/"+id+"?updateMask=name", map[string]any{"name": "c"}); status != http.StatusOK || out["name"] != "c" {
		t.Errorf("patch with the JSON name of the mask: %d %v", status, out)
	}
	if status, _ := call(http.MethodPatch, ncBase+"/connectors/"+id, map[string]any{"name": "c"}); status != http.StatusBadRequest {
		t.Errorf("patch without a mask: %d", status)
	}
	if status, _ := call(http.MethodPatch, ncBase+"/connectors/unknown?update_mask=name", map[string]any{"name": "c"}); status != http.StatusNotFound {
		t.Errorf("patch of an unknown id: %d", status)
	}
}

// TestWrappedResources checks the connector, preset, and SLO APIs, with a flat body (newer SDKs)
// and a wrapped body (older SDKs).
func TestWrappedResources(t *testing.T) {
	_, call := start(t, nil)
	cases := []struct {
		create, replace, get, del, wrapper string
		flat                               bool
	}{
		{"POST " + ncBase + "/connectors", "PUT " + ncBase + "/connectors", ncBase + "/connectors/", ncBase + "/connectors/", "connector", false},
		{"POST " + ncBase + "/presets:createCustom", "PUT " + ncBase + "/presets:replaceCustom", ncBase + "/presets/", ncBase + "/presets/custom/", "preset", false},
		{"POST " + ncBase + "/presets/custom", "PUT " + ncBase + "/presets/custom", ncBase + "/presets/", ncBase + "/presets/custom/", "preset", false},
		{"POST /mgmt/openapi/5/slo/slos/v1", "PUT /mgmt/openapi/5/slo/slos/v1", "/mgmt/openapi/5/slo/slos/v1/", "/mgmt/openapi/5/slo/slos/v1/", "slo", true},
		{"POST /mgmt/openapi/4/slo/slos/v1", "PUT /mgmt/openapi/4/slo/slos/v1", "/mgmt/openapi/4/slo/slos/v1/", "/mgmt/openapi/4/slo/slos/v1/", "slo", false},
	}
	for _, c := range cases {
		t.Run(c.create, func(t *testing.T) {
			body := func(fields map[string]any) any {
				if c.flat {
					return fields
				}
				return map[string]any{c.wrapper: fields}
			}
			method, path, _ := strings.Cut(c.create, " ")
			status, out := call(method, path, body(map[string]any{"name": "a"}))
			created, _ := out[c.wrapper].(map[string]any)
			id, _ := created["id"].(string)
			if status != http.StatusOK || id == "" || created["name"] != "a" {
				t.Fatalf("create: %d %v", status, out)
			}
			method, path, _ = strings.Cut(c.replace, " ")
			if status, out := call(method, path, body(map[string]any{"id": id, "name": "b"})); status != http.StatusOK {
				t.Fatalf("replace: %d %v", status, out)
			}
			if status, _ := call(method, path, body(map[string]any{"id": "unknown"})); status != http.StatusNotFound {
				t.Errorf("replace of an unknown id: %d", status)
			}
			status, out = call(http.MethodGet, c.get+id, nil)
			got, _ := out[c.wrapper].(map[string]any)
			if status != http.StatusOK || got["name"] != "b" {
				t.Errorf("get: %d %v", status, out)
			}
			if status, _ := call(http.MethodDelete, c.del+id, nil); status != http.StatusOK {
				t.Errorf("delete: %d", status)
			}
			if status, _ := call(http.MethodGet, c.get+id, nil); status != http.StatusNotFound {
				t.Errorf("get after delete: %d", status)
			}
		})
	}
}

func TestKeyAndRecord(t *testing.T) {
	s, call := start(t, nil)
	status, created := call(http.MethodPost, "/mgmt/openapi/5/alerts/alerts/v3?x=1",
		map[string]any{"alertDefProperties": map[string]any{"name": "a"}})
	if status != http.StatusOK {
		t.Fatalf("create: %d", status)
	}
	id := created["alertDef"].(map[string]any)["id"].(string)

	// A request without the key fails, as on the real API.
	url := fmt.Sprintf("https://%s:%d/mgmt/openapi/5/alerts/alerts/v3/%s", Host, s.Port(), id)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer another-value")
	resp, err := s.httpClientForTest().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("no key: %d, want 401", resp.StatusCode)
	}

	records := s.Records()
	if len(records) != 2 {
		t.Fatalf("records: %+v", records)
	}
	create, denied := records[0], records[1]
	if create.ID != id || create.Query != "x=1" || create.Auth != "Bearer <key>" || create.Host != Host {
		t.Errorf("create record: %+v", create)
	}
	if denied.Auth != "<other>" || denied.Status != http.StatusUnauthorized {
		t.Errorf("a value that is not the key is never recorded: %+v", denied)
	}
	for _, rec := range records {
		data, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), testKey) || strings.Contains(string(data), "another-value") {
			t.Errorf("the record holds a key: %s", data)
		}
	}
}
