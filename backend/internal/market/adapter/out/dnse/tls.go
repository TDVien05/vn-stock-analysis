package dnse

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

// loadRootCAs returns the system roots plus the optional private CA (DNSE_CA_FILE). A nil pool means
// "system roots only". Verification is never disabled.
func loadRootCAs(caFile string) (*x509.CertPool, error) {
	if caFile == "" {
		return nil, nil
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read DNSE_CA_FILE: %w", err)
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, errors.New("DNSE_CA_FILE has no valid certificates")
	}
	return pool, nil
}
