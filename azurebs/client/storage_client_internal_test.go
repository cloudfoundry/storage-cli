package client

import (
	"net/http"
	"testing"
	"time"

	"github.com/cloudfoundry/storage-cli/azurebs/config"
)

func TestBuildClientOptionsHTTP2Defaults(t *testing.T) {
	options, err := buildClientOptions(config.AZStorageConfig{
		HTTPRequestTimeout:        "30s",
		HTTPResponseHeaderTimeout: "10s",
	})
	if err != nil {
		t.Fatal(err)
	}
	if options == nil {
		t.Fatal("expected custom client options")
	}

	httpClient, ok := options.Transport.(*http.Client)
	if !ok {
		t.Fatalf("expected *http.Client, got %T", options.Transport)
	}
	if httpClient.Timeout != 30*time.Second {
		t.Errorf("request timeout = %s, want 30s", httpClient.Timeout)
	}

	transport, ok := httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("expected *http.Transport, got %T", httpClient.Transport)
	}
	if transport.ResponseHeaderTimeout != 10*time.Second {
		t.Errorf("response header timeout = %s, want 10s", transport.ResponseHeaderTimeout)
	}
	if !transport.ForceAttemptHTTP2 {
		t.Error("expected HTTP/2 to be enabled")
	}
	if transport.HTTP2 == nil {
		t.Fatal("expected native HTTP/2 configuration")
	}
	if transport.HTTP2.SendPingTimeout != 10*time.Second {
		t.Errorf("send ping timeout = %s, want 10s", transport.HTTP2.SendPingTimeout)
	}
	if transport.HTTP2.PingTimeout != 5*time.Second {
		t.Errorf("ping timeout = %s, want 5s", transport.HTTP2.PingTimeout)
	}
}
