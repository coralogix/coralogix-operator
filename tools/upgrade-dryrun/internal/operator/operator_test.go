package operator

import (
	"net"
	"strings"
	"testing"
)

func TestEnvironmentKeepsUserValuesOut(t *testing.T) {
	t.Setenv("KUBECONFIG", "/home/user/.kube/config")
	t.Setenv("CORALOGIX_API_KEY", "user-key")
	t.Setenv("CORALOGIX_REGION", "EU2")
	t.Setenv("USE_EXISTING_CLUSTER", "true")

	env := environment(Config{
		Kubeconfig: "/tmp/run/kubeconfig",
		Domain:     "localhost:1234",
		CAFile:     "/tmp/run/ca.pem",
		Kinds:      []string{"Alert"},
		LogFile:    "/tmp/run/operator.log",
	})
	values := map[string]string{}
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		if _, dup := values[name]; dup {
			t.Errorf("%s is set twice", name)
		}
		values[name] = value
	}

	want := map[string]string{
		"KUBECONFIG":                       "/tmp/run/kubeconfig",
		"CORALOGIX_DOMAIN":                 "localhost:1234",
		"CORALOGIX_API_KEY":                DummyAPIKey,
		"SSL_CERT_FILE":                    "/tmp/run/ca.pem",
		"ALERT_RECONCILE_INTERVAL_SECONDS": longInterval,
	}
	for name, value := range want {
		if values[name] != value {
			t.Errorf("%s = %q, want %q", name, values[name], value)
		}
	}
	for _, name := range []string{"CORALOGIX_REGION", "USE_EXISTING_CLUSTER"} {
		if _, found := values[name]; found {
			t.Errorf("%s of the user reached the operator", name)
		}
	}
}

func TestAtLeastGo127(t *testing.T) {
	cases := map[string]bool{
		"go1.27.3": true, "go1.27": true, "go1.28.0": true, "go1.27rc1": true,
		"go1.26.10": false, "go1.24.0": false, "devel": false,
	}
	for version, want := range cases {
		if got := atLeastGo127(version); got != want {
			t.Errorf("atLeastGo127(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestWaitForPort(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	if err := waitForPort(address, 0); err == nil {
		t.Error("a port in use is an error")
	}
	_ = l.Close()
	if err := waitForPort(address, 0); err != nil {
		t.Errorf("a free port: %v", err)
	}
}
