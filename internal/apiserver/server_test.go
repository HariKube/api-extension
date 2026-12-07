package apiserver

import (
	"testing"
	"time"
)

func TestNewPopulatesSearchAPIServer(t *testing.T) {
	sas := New(nil, ":7443", "cert.pem", "key.pem",
		[]string{"", "v1"},
		[]string{"https://harikube:2379"},
		"harikube.crt", "harikube.key", "harikube.ca", true,
		"http://decision:8088/system-one", 5*time.Second)

	if sas.port != ":7443" {
		t.Errorf("port = %q, want %q", sas.port, ":7443")
	}
	if sas.certFile != "cert.pem" || sas.keyFile != "key.pem" {
		t.Errorf("certs = %q/%q, want cert.pem/key.pem", sas.certFile, sas.keyFile)
	}
	if len(sas.coreResources) != 2 {
		t.Errorf("coreResources = %v", sas.coreResources)
	}
	if len(sas.harikubeUrls) != 1 || sas.harikubeUrls[0] != "https://harikube:2379" {
		t.Errorf("harikubeUrls = %v", sas.harikubeUrls)
	}
	if !sas.harikubeSkipVerify {
		t.Error("harikubeSkipVerify = false, want true")
	}
	if sas.decisionMakerURL != "http://decision:8088/system-one" {
		t.Errorf("decisionMakerURL = %q", sas.decisionMakerURL)
	}
	if sas.decisionMakerTimeout != 5*time.Second {
		t.Errorf("decisionMakerTimeout = %v", sas.decisionMakerTimeout)
	}
}

func TestClientConfig(t *testing.T) {
	t.Run("no TLS configured allows plain http", func(t *testing.T) {
		sas := &searchAPIServer{}

		cfg, err := sas.clientConfig([]string{"http://harikube:2379"})
		if err != nil {
			t.Fatalf("clientConfig() error = %v", err)
		}
		if cfg != nil {
			t.Errorf("clientConfig() = %v, want nil for http endpoints", cfg)
		}
	})

	t.Run("https without TLS config is rejected", func(t *testing.T) {
		sas := &searchAPIServer{}

		if _, err := sas.clientConfig([]string{"https://harikube:2379"}); err == nil {
			t.Error("expected error for https endpoint without TLS config, got nil")
		}
	})

	t.Run("missing cert file is an error", func(t *testing.T) {
		sas := &searchAPIServer{
			harikubeCertFile: "does-not-exist.crt",
			harikubeKeyFile:  "does-not-exist.key",
			harikubeCAFile:   "does-not-exist.ca",
		}

		if _, err := sas.clientConfig([]string{"https://harikube:2379"}); err == nil {
			t.Error("expected error for missing cert files, got nil")
		}
	})
}
