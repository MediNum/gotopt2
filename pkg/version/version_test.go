package version

import "testing"

func TestResolve(t *testing.T) {
	tests := []struct {
		name         string
		explicit     string
		buildVersion string
		want         string
	}{
		{
			name:         "explicit version wins",
			explicit:     "v2.9.0",
			buildVersion: "v2.8.9",
			want:         "v2.9.0",
		},
		{
			name:     "explicit version without build info",
			explicit: "v2.9.0",
			want:     "v2.9.0",
		},
		{
			name:         "build info is used when no explicit version",
			buildVersion: "v2.9.0",
			want:         "v2.9.0",
		},
		{
			name:         "devel build info falls back to dev",
			buildVersion: "(devel)",
			want:         "dev",
		},
		{
			name: "no version information falls back to dev",
			want: "dev",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolve(tc.explicit, tc.buildVersion); got != tc.want {
				t.Errorf("resolve(%q, %q) = %q, want %q", tc.explicit, tc.buildVersion, got, tc.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })

	Version = "v2.9.0"
	if got, want := String("gotopt2"), "gotopt2 version v2.9.0"; got != want {
		t.Errorf("String(%q) = %q, want %q", "gotopt2", got, want)
	}
	if got, want := String("gotopt2-generator"), "gotopt2-generator version v2.9.0"; got != want {
		t.Errorf("String(%q) = %q, want %q", "gotopt2-generator", got, want)
	}
}
