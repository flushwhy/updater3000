package updater

import "testing"

func TestValidateHTTPSURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		ok   bool
	}{
		{"valid", "https://updates.example.com/metadata", true},
		{"http", "http://updates.example.com/metadata", false},
		{"relative", "/metadata", false},
		{"missing host", "https:///metadata", false},
		{"userinfo", "https://user:pass@updates.example.com/metadata", false},
		{"query", "https://updates.example.com/metadata?token=x", false},
		{"fragment", "https://updates.example.com/metadata#root", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHTTPSURL(tt.url)
			if (err == nil) != tt.ok {
				t.Fatalf("validateHTTPSURL(%q) error = %v, want success %v", tt.url, err, tt.ok)
			}
		})
	}
}

func TestValidateTargetName(t *testing.T) {
	tests := []struct {
		name string
		ok   bool
	}{
		{"app.exe", true},
		{"runtime/engine.dll", true},
		{"plugins/libengine.so", true},
		{"", false},
		{"/app.exe", false},
		{"../app.exe", false},
		{"runtime/../app.exe", false},
		{"runtime\\engine.dll", false},
		{"runtime//engine.dll", false},
		{".", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTargetName(tt.name)
			if (err == nil) != tt.ok {
				t.Fatalf("validateTargetName(%q) error = %v, want success %v", tt.name, err, tt.ok)
			}
		})
	}
}
