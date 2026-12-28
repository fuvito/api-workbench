package application

import "testing"

func TestCheckBaseURL(t *testing.T) {
	for raw, ok := range map[string]bool{
		"http://localhost:8090": true, "https://api.example.com/v1": true, "{{baseUrl}}": true, "http://{{host}}/v1": true,
		"localhost:8090": false, "127.0.0.1:8090": false, "api.example.com": false, "ftp://example.com": false, "http://": false,
	} {
		if err := CheckBaseURL("--base-url", raw); (err == nil) != ok {
			t.Errorf("%q: %v", raw, err)
		}
	}
}
