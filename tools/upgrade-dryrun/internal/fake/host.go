package fake

import (
	"context"
	"fmt"
	"net"
)

// CheckHost checks that the names of the fake resolve to the loopback address on this host, as
// the operator resolves them. Go asks the system for a name such as api.localhost: a host with
// systemd-resolved or macOS answers with the loopback address, but a container that sends it to
// its DNS server gets no answer, and the operator then fails every call.
func CheckHost(ctx context.Context) error {
	return checkHosts(ctx, net.DefaultResolver.LookupIPAddr)
}

func checkHosts(ctx context.Context, lookup func(context.Context, string) ([]net.IPAddr, error)) error {
	for _, name := range hostNames {
		addrs, err := lookup(ctx, name)
		if err == nil && !loopbackV4(addrs) {
			err = fmt.Errorf("it resolves to %v", addrs)
		}
		if err != nil {
			return fmt.Errorf("the operator calls the fake Coralogix API at %s, which must resolve to 127.0.0.1 "+
				"on this host (%w). Add the line \"127.0.0.1 %s\" to /etc/hosts", name, err, name)
		}
	}
	return nil
}

// loopbackV4 reports whether every address is a loopback address and one is IPv4: the fake
// listens on 127.0.0.1.
func loopbackV4(addrs []net.IPAddr) bool {
	v4 := false
	for _, a := range addrs {
		if !a.IP.IsLoopback() {
			return false
		}
		v4 = v4 || a.IP.To4() != nil
	}
	return v4
}
