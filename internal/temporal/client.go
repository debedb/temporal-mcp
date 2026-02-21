package temporal

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mocksi/temporal-mcp/internal/config"
	"go.temporal.io/sdk/client"
)

// NewTemporalClient creates a Temporal client based on the provided configuration
func NewTemporalClient(cfg config.TemporalConfig) (client.Client, error) {
	// Validate timeout format if specified
	if cfg.Timeout != "" {
		_, err := time.ParseDuration(cfg.Timeout)
		if err != nil {
			return nil, fmt.Errorf("invalid timeout format: %w", err)
		}
		// Note: We're only validating the format, actual timeout handling would be implemented here
	}

	// Configure a logger that uses stderr
	tempLogger := log.New(os.Stderr, "[temporal] ", log.LstdFlags)

	// Create Temporal logger adapter that ensures all logs go to stderr
	temporalLogger := &StderrLogger{logger: tempLogger}

	// Set client options
	options := client.Options{
		HostPort:  cfg.HostPort,
		Namespace: cfg.Namespace,
		Logger:    temporalLogger,
	}

	// Handle environment-specific configuration
	switch cfg.Environment {
	case "local":
		// Local Temporal server (default settings)
	case "remote":
		tlsConfig, err := buildTLSConfig(cfg.TLS)
		if err != nil {
			return nil, fmt.Errorf("failed to configure TLS: %w", err)
		}
		options.ConnectionOptions = client.ConnectionOptions{
			TLS: tlsConfig,
		}
	default:
		return nil, fmt.Errorf("unsupported environment type: %s", cfg.Environment)
	}

	// Create the client
	temporalClient, err := client.Dial(options)
	if err != nil {
		return nil, fmt.Errorf("failed to create Temporal client: %w", err)
	}

	return temporalClient, nil
}

// buildTLSConfig creates a tls.Config for mTLS connections to Temporal Cloud.
// CertFile and KeyFile are required. CaFile and ServerName are optional.
// File paths support environment variable expansion (e.g. ${TEMPORAL_TLS_CERT}).
func buildTLSConfig(cfg config.TLSConfig) (*tls.Config, error) {
	certFile := os.ExpandEnv(cfg.CertFile)
	keyFile := os.ExpandEnv(cfg.KeyFile)

	if certFile == "" || keyFile == "" {
		return nil, fmt.Errorf("tls.certFile and tls.keyFile are required for remote environment")
	}

	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load client certificate: %w", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	if cfg.CaFile != "" {
		caFile := os.ExpandEnv(cfg.CaFile)
		caCert, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read CA file: %w", err)
		}
		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("failed to parse CA certificate")
		}
		tlsConfig.RootCAs = caCertPool
	}

	if cfg.ServerName != "" {
		tlsConfig.ServerName = cfg.ServerName
	}

	return tlsConfig, nil
}
