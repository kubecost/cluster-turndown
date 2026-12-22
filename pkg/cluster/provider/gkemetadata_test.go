package provider

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestGKEMetaData starts a fake GCE metadata server serving the provided
// instance attributes and returns a GKEMetaData pointed at it.
func newTestGKEMetaData(t *testing.T, attributes map[string]string) *GKEMetaData {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "/computeMetadata/v1/instance/attributes/"
		if len(r.URL.Path) > len(prefix) && r.URL.Path[:len(prefix)] == prefix {
			if v, ok := attributes[r.URL.Path[len(prefix):]]; ok {
				w.Header().Set("Metadata-Flavor", "Google")
				w.Write([]byte(v))
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	t.Setenv("GCE_METADATA_HOST", server.Listener.Addr().String())
	return NewGKEMetaData()
}

func TestGKEMetaDataGetMasterZone(t *testing.T) {
	cases := []struct {
		name       string
		attributes map[string]string
		expected   string
	}{
		{
			name: "kube-env with ZONE",
			attributes: map[string]string{
				"kube-env":         "CLUSTER_NAME: test\nZONE: us-central1-a\nOTHER: value\n",
				"cluster-location": "us-central1",
			},
			expected: "us-central1-a",
		},
		{
			name: "kube-env concealed falls back to cluster-location",
			attributes: map[string]string{
				"cluster-location": "europe-west2",
			},
			expected: "europe-west2",
		},
		{
			name: "kube-env without ZONE falls back to cluster-location",
			attributes: map[string]string{
				"kube-env":         "CLUSTER_NAME: test\n",
				"cluster-location": "europe-west2-b",
			},
			expected: "europe-west2-b",
		},
		{
			name:       "no location available",
			attributes: map[string]string{},
			expected:   "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			md := newTestGKEMetaData(t, tc.attributes)
			if got := md.GetMasterZone(); got != tc.expected {
				t.Errorf("GetMasterZone() = %q, want %q", got, tc.expected)
			}
		})
	}
}
