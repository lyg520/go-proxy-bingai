package common

import (
	"net"
	"testing"
)

func TestIpToUint32(t *testing.T) {
	cases := []struct {
		ip   string
		want uint32
	}{
		{"0.0.0.0", 0},
		{"0.0.0.1", 1},
		{"0.0.1.0", 256},
		{"1.2.3.4", 1<<24 | 2<<16 | 3<<8 | 4},
		{"255.255.255.255", 4294967295},
	}
	for _, c := range cases {
		if got := ipToUint32(net.ParseIP(c.ip)); got != c.want {
			t.Errorf("ipToUint32(%s) = %d, want %d", c.ip, got, c.want)
		}
	}
}

func TestUint32ToIP(t *testing.T) {
	cases := []struct {
		in   uint32
		want string
	}{
		{0, "0.0.0.0"},
		{1, "0.0.0.1"},
		{256, "0.0.1.0"},
		{4294967295, "255.255.255.255"},
	}
	for _, c := range cases {
		if got := uint32ToIP(c.in); got != c.want {
			t.Errorf("uint32ToIP(%d) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestIpConversionRoundTrip(t *testing.T) {
	for _, ip := range []string{"3.2.50.0", "13.107.255.1", "16.0.89.255"} {
		if got := uint32ToIP(ipToUint32(net.ParseIP(ip))); got != ip {
			t.Errorf("round trip of %s = %s", ip, got)
		}
	}
}

func TestIPRangeEntriesAreValidAndOrdered(t *testing.T) {
	for i, r := range IP_RANGE {
		if len(r) != 2 {
			t.Fatalf("IP_RANGE[%d] has %d elements, want 2", i, len(r))
		}
		start := net.ParseIP(r[0])
		end := net.ParseIP(r[1])
		if start == nil || start.To4() == nil {
			t.Errorf("IP_RANGE[%d] start %q is not a valid IPv4 address", i, r[0])
			continue
		}
		if end == nil || end.To4() == nil {
			t.Errorf("IP_RANGE[%d] end %q is not a valid IPv4 address", i, r[1])
			continue
		}
		if ipToUint32(start) > ipToUint32(end) {
			t.Errorf("IP_RANGE[%d] start %s is after end %s", i, r[0], r[1])
		}
	}
}

func TestGetRandomIPReturnsAddressInsideAKnownRange(t *testing.T) {
	for i := 0; i < 200; i++ {
		got := GetRandomIP()
		ip := net.ParseIP(got)
		if ip == nil || ip.To4() == nil {
			t.Fatalf("GetRandomIP() = %q, not a valid IPv4 address", got)
		}
		val := ipToUint32(ip)
		inRange := false
		for _, r := range IP_RANGE {
			if val >= ipToUint32(net.ParseIP(r[0])) && val <= ipToUint32(net.ParseIP(r[1])) {
				inRange = true
				break
			}
		}
		if !inRange {
			t.Fatalf("GetRandomIP() = %s, outside of IP_RANGE", got)
		}
	}
}

func TestGetRandomIPVaries(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 50; i++ {
		seen[GetRandomIP()] = true
	}
	if len(seen) < 2 {
		t.Errorf("GetRandomIP() returned only %d distinct values over 50 calls", len(seen))
	}
}
