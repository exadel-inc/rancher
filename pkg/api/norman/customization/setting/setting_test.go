package setting

import "testing"

func TestValidateServerURL(t *testing.T) {
	for value, wantErr := range map[string]bool{
		"":                            false,
		"https://rancher.example.com": false,
		"http://10.0.0.1:8443":        false,
		"rancher.example.com":         true,
		"rancher.example.com:443":     true,
		"ftp://rancher.example.com":   true,
		"https://":                    true,
	} {
		if err := validateServerURL(value); (err != nil) != wantErr {
			t.Errorf("validateServerURL(%q) error = %v, wantErr %v", value, err, wantErr)
		}
	}
}
