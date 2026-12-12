package connection

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/magalab/dbl/internal/credentials"
)

// EffectiveConnectTimeout returns the remaining time until ctx's deadline when
// set, or fallback if ctx has no deadline.
func EffectiveConnectTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	if ctx != nil {
		if deadline, ok := ctx.Deadline(); ok {
			if remaining := time.Until(deadline); remaining > 0 {
				return remaining
			}
			return time.Millisecond
		}
	}
	return fallback
}

// LoadClientCertificate loads an optional mTLS client certificate and private
// key pair from the encrypted credential vault, wiping key material from memory
// after parsing.
func LoadClientCertificate(vault *credentials.Vault, certRef, keyRef string) (tls.Certificate, bool, error) {
	if certRef == "" && keyRef == "" {
		return tls.Certificate{}, false, nil
	}
	if certRef == "" || keyRef == "" {
		return tls.Certificate{}, false, errors.New("client certificate and key must be configured together")
	}
	if vault == nil {
		return tls.Certificate{}, false, credentials.ErrUnavailable
	}
	certPEM, err := vault.Load(credentials.Reference(certRef))
	if err != nil {
		return tls.Certificate{}, false, fmt.Errorf("load client certificate: %w", err)
	}
	defer clear(certPEM)
	keyPEM, err := vault.Load(credentials.Reference(keyRef))
	if err != nil {
		return tls.Certificate{}, false, fmt.Errorf("load client key: %w", err)
	}
	defer clear(keyPEM)
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, false, fmt.Errorf("parse client certificate: %w", err)
	}
	return pair, true, nil
}

// LoadRootCAs returns a root certificate pool augmented with the PEM file at
// caPath (or the system cert pool when caPath is empty).
func LoadRootCAs(caPath string) (*x509.CertPool, error) {
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		roots = x509.NewCertPool()
	}
	if caPath == "" {
		return roots, nil
	}
	data, err := os.ReadFile(caPath)
	if err != nil {
		return nil, fmt.Errorf("read CA certificate: %w", err)
	}
	if !roots.AppendCertsFromPEM(data) {
		return nil, errors.New("CA certificate file does not contain valid PEM certificates")
	}
	return roots, nil
}
