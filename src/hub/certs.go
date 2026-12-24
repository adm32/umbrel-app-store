package main

import (
	"crypto/x509"
	_ "embed"
	_ "time/tzdata"
)

// The app's image is empty (FROM scratch), so it brings Mozilla's root certificates for checking websites
//
//go:embed certs/roots.pem
var roots []byte

func init() {
	if pool := x509.NewCertPool(); pool.AppendCertsFromPEM(roots) {
		x509.SetFallbackRoots(pool)
	}
}
