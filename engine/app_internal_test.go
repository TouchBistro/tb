package engine

import (
	"testing"

	"github.com/matryer/is"
)

func TestAppBuildKeys(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want []string
	}{
		{
			name: "single app build",
			keys: []string{"TouchBistro/master/abc123.TouchBistro.app.tgz"},
			want: []string{"TouchBistro/master/abc123.TouchBistro.app.tgz"},
		},
		{
			name: "app build with dSYMs",
			keys: []string{
				"TouchBistro/master/abc123.TouchBistro.app.tgz",
				"TouchBistro/master/abc123.TouchBistro.dSYMs.tgz",
			},
			want: []string{"TouchBistro/master/abc123.TouchBistro.app.tgz"},
		},
		{
			name: "single dSYM archive",
			keys: []string{
				"TouchBistro/master/abc123.TouchBistro.dSYM.tar.gz",
				"TouchBistro/master/abc123.TouchBistro.app.tar.gz",
			},
			want: []string{"TouchBistro/master/abc123.TouchBistro.app.tar.gz"},
		},
		{
			name: "only dSYMs",
			keys: []string{"TouchBistro/master/abc123.TouchBistro.dSYMs.tgz"},
			want: []string{},
		},
		{
			name: "two app builds are kept",
			keys: []string{
				"TouchBistro/master/abc123.TouchBistro.app.tgz",
				"TouchBistro/master/def456.TouchBistro.app.tgz",
			},
			want: []string{
				"TouchBistro/master/abc123.TouchBistro.app.tgz",
				"TouchBistro/master/def456.TouchBistro.app.tgz",
			},
		},
		{
			name: "desktop build",
			keys: []string{"TouchBistroServer/master/abc123.TouchBistroServer.app.tgz"},
			want: []string{"TouchBistroServer/master/abc123.TouchBistroServer.app.tgz"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := is.New(t)
			is.Equal(appBuildKeys(tt.keys), tt.want)
		})
	}
}

func TestAppBuildKeysDoesNotModifyInput(t *testing.T) {
	is := is.New(t)
	keys := []string{
		"TouchBistro/master/abc123.TouchBistro.dSYMs.tgz",
		"TouchBistro/master/abc123.TouchBistro.app.tgz",
	}
	_ = appBuildKeys(keys)
	is.Equal(keys, []string{
		"TouchBistro/master/abc123.TouchBistro.dSYMs.tgz",
		"TouchBistro/master/abc123.TouchBistro.app.tgz",
	})
}
