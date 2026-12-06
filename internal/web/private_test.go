package web

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Addresses that are never the public web: shared carrier space (also what
// some private networks use), "this network", and multicast.
func TestSharedAddressSpaceIsPrivate(t *testing.T) {
	for _, address := range []string{"100.64.0.1", "100.127.255.254", "0.0.0.5", "224.0.0.251", "ff02::1", "127.0.0.1", "10.0.0.1"} {
		if !isPrivate(net.ParseIP(address)) {
			t.Errorf("%s counted as on the web", address)
		}
	}
	for _, address := range []string{"8.8.8.8", "100.128.0.1", "2606:4700::1"} {
		if isPrivate(net.ParseIP(address)) {
			t.Errorf("%s counted as private", address)
		}
	}
}

// A page on a private network may reach its own host's addresses, never
// another address on that network.
func TestAPrivatePageReachesOnlyItsOwnAddress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()
	if res, err := newClient([]net.IP{net.ParseIP("127.0.0.1")}).Get(srv.URL); err != nil {
		t.Fatalf("the page's own address was refused: %v", err)
	} else {
		res.Body.Close()
	}
	if res, err := newClient([]net.IP{net.ParseIP("10.1.2.3")}).Get(srv.URL); err == nil {
		res.Body.Close()
		t.Fatal("a private page reached another address on the network")
	}
	if res, err := newClient(nil).Get(srv.URL); err == nil {
		res.Body.Close()
		t.Fatal("a public page reached the private network")
	}
}
