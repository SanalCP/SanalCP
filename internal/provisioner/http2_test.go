package provisioner

import "testing"

func TestNginxSurumHTTP2Direktif(t *testing.T) {
	cases := []struct {
		out  string
		want bool
	}{
		{"nginx version: nginx/1.20.1", false},
		{"nginx version: nginx/1.24.0 (Ubuntu)", false},
		{"nginx version: nginx/1.25.0", false},
		{"nginx version: nginx/1.25.1", true},
		{"nginx version: nginx/1.26.2", true},
		{"nginx version: nginx/1.27.4", true},
		{"nginx version: nginx/2.0.0", true},
		{"bilinmiyor", false},
	}
	for _, tc := range cases {
		if got := nginxSurumHTTP2Direktif(tc.out); got != tc.want {
			t.Errorf("nginxSurumHTTP2Direktif(%q) = %v, beklenen %v", tc.out, got, tc.want)
		}
	}
}
