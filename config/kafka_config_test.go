package config

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestGetCertName(t *testing.T) {
	name1 := getCertName("https://example.com/certs/ca.pem")
	if !strings.HasPrefix(name1, "ca-") || !strings.HasSuffix(name1, ".cert") {
		t.Errorf("unexpected cert name: %s", name1)
	}

	name2 := getCertName("https://example.com/certs/ca.pem?v=2")
	if name1 == name2 {
		t.Error("expected different hash for different URLs")
	}

	rootName := getCertName("https://example.com/")
	if !strings.HasPrefix(rootName, "kafka-") || !strings.HasSuffix(rootName, ".cert") {
		t.Errorf("unexpected root cert name: %s", rootName)
	}

	badName := getCertName("://bad-url")
	if badName != "kafka.cert" {
		t.Errorf("expected kafka.cert for invalid URL, got %s", badName)
	}
}

func TestEnsureCert_DownloadAndCache(t *testing.T) {
	pemCert := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(pemCert))
	}))
	defer srv.Close()

	oldClient := httpClient
	httpClient = srv.Client()
	t.Cleanup(func() { httpClient = oldClient })

	certURL := srv.URL + "/test-ca.pem"
	certCache.Delete(certURL)

	path1 := ensureCert(certURL)
	t.Cleanup(func() {
		certCache.Delete(certURL)
		_ = os.Remove(path1)
	})

	data, err := os.ReadFile(path1)
	if err != nil {
		t.Fatalf("failed to read downloaded cert: %v", err)
	}
	if string(data) != pemCert {
		t.Errorf("unexpected cert content: %q", string(data))
	}

	// second call hits sync.Map cache
	path2 := ensureCert(certURL)
	if path1 != path2 {
		t.Errorf("expected cached path %s, got %s", path1, path2)
	}
}

func TestGetBaseKafkaConfig(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	// 1. Fallback to clusterName as bootstrap.servers and no ssl.ca.location
	cfg := GetBaseKafkaConfig("broker1:9092")
	if (*cfg)["bootstrap.servers"] != "broker1:9092" {
		t.Errorf("expected broker1:9092, got %v", (*cfg)["bootstrap.servers"])
	}
	if _, ok := (*cfg)["ssl.ca.location"]; ok {
		t.Error("expected no ssl.ca.location")
	}

	// 2. Global fallback + local cert file
	tmpDir := t.TempDir()
	certFile := filepath.Join(tmpDir, "ca.crt")
	if err := os.WriteFile(certFile, []byte("CERT"), 0600); err != nil {
		t.Fatal(err)
	}

	viper.Set("kafka.bootstrap.servers", "global:9092")
	viper.Set("kafka.security.protocol", "SASL_SSL")
	viper.Set("kafka.sasl.mechanism", "PLAIN")
	viper.Set("kafka.sasl.username", "global-user")
	viper.Set("kafka.sasl.password", "global-pass")
	viper.Set("kafka.ssl.ca.location", certFile)

	// 3. Per-cluster override
	viper.Set("kafka.mycluster.sasl.username", "cluster-user")

	cfg2 := GetBaseKafkaConfig("mycluster")
	if (*cfg2)["bootstrap.servers"] != "global:9092" {
		t.Errorf("expected global:9092, got %v", (*cfg2)["bootstrap.servers"])
	}
	if (*cfg2)["sasl.username"] != "cluster-user" {
		t.Errorf("expected cluster-user, got %v", (*cfg2)["sasl.username"])
	}
	if (*cfg2)["ssl.ca.location"] != certFile {
		t.Errorf("expected %s, got %v", certFile, (*cfg2)["ssl.ca.location"])
	}

	// 4. HTTPS cert URL
	pemCert := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(pemCert))
	}))
	defer srv.Close()

	oldClient := httpClient
	httpClient = srv.Client()
	t.Cleanup(func() { httpClient = oldClient })

	certURL := srv.URL + "/http-ca.crt"
	viper.Set("kafka.httpcluster.ssl.ca.location", certURL)
	cfg3 := GetBaseKafkaConfig("httpcluster")
	downloadedPath, ok := (*cfg3)["ssl.ca.location"].(string)
	if !ok || downloadedPath == "" {
		t.Fatalf("expected downloaded cert path, got %v", (*cfg3)["ssl.ca.location"])
	}
	t.Cleanup(func() {
		certCache.Delete(certURL)
		_ = os.Remove(downloadedPath)
	})
}

func TestGetBaseKafkaConfig_MissingCertPanics(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	viper.Set("kafka.bad.ssl.ca.location", "/nonexistent/path/ca.crt")
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for missing cert file")
		}
	}()
	_ = GetBaseKafkaConfig("bad")
}
