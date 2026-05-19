package service

import "testing"

func TestNormalizeAPIBaseExamples(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in  string
		out string
	}{
		{"https://api2.opcl.cloud", "https://api2.opcl.cloud/v1"},
		{"https://api2.opcl.cloud/", "https://api2.opcl.cloud/v1"},
		{"https://api2.opcl.cloud/v1", "https://api2.opcl.cloud/v1"},
		{"https://api2.opcl.cloud/v1/", "https://api2.opcl.cloud/v1"},
	}

	for _, tc := range cases {
		got, err := NormalizeAPIBase(tc.in)
		if err != nil {
			t.Fatalf("NormalizeAPIBase(%q) error: %v", tc.in, err)
		}
		if got != tc.out {
			t.Fatalf("NormalizeAPIBase(%q) = %q, want %q", tc.in, got, tc.out)
		}
	}
}

func TestValidateAPIBaseRejectsPrivateIPs(t *testing.T) {
	t.Parallel()
	allowed := []string{"api2.opcl.cloud"}
	for _, in := range []string{
		"http://127.0.0.1:8080",
		"http://169.254.169.254",
		"http://localhost",
	} {
		if err := ValidateAPIBase(in, allowed, false); err == nil {
			t.Fatalf("ValidateAPIBase(%q) expected error", in)
		}
	}
}

func TestValidateAPIBaseAllowsWhitelistedHost(t *testing.T) {
	t.Parallel()
	if err := ValidateAPIBase("https://api2.opcl.cloud/v1", []string{"api2.opcl.cloud"}, false); err != nil {
		t.Fatalf("ValidateAPIBase whitelist error: %v", err)
	}
}
