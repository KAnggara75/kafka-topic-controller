package config

import (
	"encoding/pem"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/spf13/viper"
)

var (
	certCache  sync.Map // map[string]string: URL -> local path
	httpClient = http.DefaultClient
)

func getCertName(certURL string) string {
	u, err := url.Parse(certURL)
	if err != nil {
		return "kafka.cert"
	}
	base := filepath.Base(u.Path)
	if base == "." || base == "/" {
		base = "kafka"
	}
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	// Add a short hash of the URL to ensure uniqueness and re-download on URL change
	h := fnv.New32a()
	_, _ = h.Write([]byte(certURL))
	hash := fmt.Sprintf("%x", h.Sum32())

	return fmt.Sprintf("%s-%s.cert", name, hash)
}

func ensureCert(certURL string) string {
	if path, ok := certCache.Load(certURL); ok {
		return path.(string)
	}

	const dir = "/tmp/kafka"
	certName := getCertName(certURL)
	localPath := filepath.Join(dir, certName)

	if err := os.MkdirAll(dir, 0750); err != nil {
		panic("Failed to create dir for Kafka cert: " + err.Error())
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		panic("Failed to open Kafka cert dir: " + err.Error())
	}
	defer root.Close()

	if _, err := root.Stat(certName); os.IsNotExist(err) {
		u, err := url.Parse(certURL)
		if err != nil || u.Scheme != "https" {
			panic("Kafka cert URL must use https: " + certURL)
		}

		resp, err := httpClient.Get(certURL) //#nosec G107
		if err != nil {
			panic("Failed to download Kafka cert: " + err.Error())
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			panic(fmt.Sprintf("Failed to download Kafka cert: unexpected HTTP status %d", resp.StatusCode))
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			panic("Failed to read Kafka cert response: " + err.Error())
		}
		if block, _ := pem.Decode(data); block == nil {
			panic("Downloaded Kafka cert is not valid PEM data")
		}

		out, err := root.Create(certName)
		if err != nil {
			panic("Failed to create Kafka cert file: " + err.Error())
		}
		defer out.Close()

		if _, err := out.Write(data); err != nil {
			panic("Failed to write Kafka cert file: " + err.Error())
		}
	}

	certCache.Store(certURL, localPath)
	return localPath
}

func GetBaseKafkaConfig(clusterName string) *ckafka.ConfigMap {
	// Helper to get config with fallback to global kafka.*
	getConfig := func(key string) string {
		// 1. Try kafka.<clusterName>.<key>
		fullPath := fmt.Sprintf("kafka.%s.%s", clusterName, key)
		if val := viper.GetString(fullPath); val != "" {
			return val
		}

		// 2. Fallback to global kafka.<key>
		return viper.GetString("kafka." + key)
	}

	clusterBootstrap := viper.GetString(fmt.Sprintf("kafka.%s.bootstrap.servers", clusterName))
	globalBootstrap := viper.GetString("kafka.bootstrap.servers")
	isKnownCluster := clusterBootstrap != "" || (globalBootstrap != "" && clusterName == globalBootstrap)

	bootstrapServers := clusterBootstrap
	if bootstrapServers == "" {
		bootstrapServers = globalBootstrap
	}
	if bootstrapServers == "" {
		// Fallback to using clusterName as bootstrap server if not defined in config
		bootstrapServers = clusterName
	}

	certLocation := getConfig("ssl.ca.location")

	if certLocation != "" {
		// cek apakah certLocation adalah URL
		if u, err := url.Parse(certLocation); err == nil && (strings.HasPrefix(u.Scheme, "http")) {
			certLocation = ensureCert(certLocation)
		} else {
			// pastikan file ada
			if _, err := os.Stat(certLocation); os.IsNotExist(err) {
				panic("Kafka cert file not found: " + certLocation)
			}
		}
	}

	configMap := &ckafka.ConfigMap{
		"bootstrap.servers": bootstrapServers,
	}

	// Only attach security/SASL credentials for explicitly configured clusters
	// (or when a per-cluster override exists) to avoid leaking global credentials
	// to an attacker-controlled spec.cluster address (CWE-918).
	if isKnownCluster || viper.IsSet("kafka."+clusterName) {
		(*configMap)["security.protocol"] = getConfig("security.protocol")
		(*configMap)["sasl.mechanism"] = getConfig("sasl.mechanism")
		(*configMap)["sasl.username"] = getConfig("sasl.username")
		(*configMap)["sasl.password"] = getConfig("sasl.password")
	}

	if certLocation != "" {
		fmt.Printf("[DEBUG] Using SSL CA location for %s: %s\n", clusterName, certLocation)
		(*configMap)["ssl.ca.location"] = certLocation
	} else {
		fmt.Printf("[DEBUG] No SSL CA location found for %s, using system defaults\n", clusterName)
	}

	return configMap
}
