package targets

import "testing"

func TestForHost(t *testing.T) {
	tests := []struct {
		goos, goarch string
		want         Target
	}{
		{"linux", "amd64", AMD64SysV},
		{"freebsd", "amd64", AMD64SysV},
		{"darwin", "amd64", AMD64Apple},
		{"linux", "arm64", ARM64},
		{"darwin", "arm64", ARM64Apple},
		{"ios", "arm64", ARM64Apple},
		{"linux", "riscv64", RV64},
		{"linux", "386", AMD64SysV},
	}
	for _, tt := range tests {
		if got := forHost(tt.goos, tt.goarch); got != tt.want {
			t.Errorf("forHost(%s, %s) = %s, want %s", tt.goos, tt.goarch, got, tt.want)
		}
	}
}
