package cc

import "testing"

func TestUpstreamValidateDownloadHost(t *testing.T) {
	tests := []struct {
		name string
		host string
		ok   bool
	}{
		{"valid", "https://repo.example", true},
		{"path", "https://repo.example/generic", false},
		{"query", "https://repo.example?x=1", false},
		{"userinfo", "https://user:password@repo.example", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := Upstream{FeedServerHost: "http://feed.example", StorageType: BkRepo, BkRepoHost: tt.host}
			err := upstream.validate()
			if (err == nil) != tt.ok {
				t.Fatalf("validate() error = %v, want valid = %v", err, tt.ok)
			}
		})
	}
}
