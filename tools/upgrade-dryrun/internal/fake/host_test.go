package fake

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
)

func TestCheckHosts(t *testing.T) {
	cases := []struct {
		name    string
		answer  []net.IPAddr
		err     error
		wantErr bool
	}{
		{"loopback", []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}, {IP: net.ParseIP("::1")}}, nil, false},
		{"IPv6 only", []net.IPAddr{{IP: net.ParseIP("::1")}}, nil, true},
		{"another address", []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}, {IP: net.ParseIP("10.0.0.1")}}, nil, true},
		{"no answer", nil, errors.New("no such host"), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lookup := func(_ context.Context, name string) ([]net.IPAddr, error) {
				if name == "localhost" {
					return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
				}
				return c.answer, c.err
			}
			err := checkHosts(context.Background(), lookup)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, want error %v", err, c.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), "127.0.0.1 "+Host) {
				t.Errorf("the error must say how to fix it: %v", err)
			}
		})
	}
}
