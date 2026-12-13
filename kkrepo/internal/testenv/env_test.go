package testenv

import "testing"

func TestReadInsecureSettingOnlyForHTTPS(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		insecure    string
		wantInsecure bool
	}{
		{
			name:         "HTTPS defaults to false",
			url:          "https://example.test",
			insecure:     "",
			wantInsecure: false,
		},
		{
			name:         "HTTPS honors true",
			url:          "https://example.test",
			insecure:     "true",
			wantInsecure: true,
		},
		{
			name:         "HTTP ignores true",
			url:          "http://example.test",
			insecure:     "true",
			wantInsecure: false,
		},
		{
			name:         "HTTP ignores invalid value",
			url:          "http://example.test",
			insecure:     "not-a-bool",
			wantInsecure: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("KKREPO_URL", tt.url)
			t.Setenv("KKREPO_ADMIN", "admin")
			t.Setenv("KKREPO_PASSWORD", "secret")
			t.Setenv("KKREPO_INSECURE", tt.insecure)

			config := Read(t)
			if config.Insecure != tt.wantInsecure {
				t.Fatalf("Insecure = %t, want %t", config.Insecure, tt.wantInsecure)
			}
		})
	}
}
