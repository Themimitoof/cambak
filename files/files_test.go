package files

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/themimitoof/cambak/config"
)

func TestHiddenMedia(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{
		"DCIM/visible.jpg", "DCIM/.preview.jpg", "DCIM/.thumbs/nested.jpg",
		".Trash-1000/deleted.jpg", ".DS_Store/metadata.jpg", "notes.txt",
	} {
		path := filepath.Join(src, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		yaml string
		want []string
	}{
		{"default", "extract: {}", []string{"visible.jpg"}},
		{"include hidden", "extract: {include_hidden: true}", []string{".preview.jpg", "nested.jpg", "visible.jpg"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cambak.yaml")
			if err := os.WriteFile(path, []byte(tc.yaml), 0600); err != nil {
				t.Fatal(err)
			}
			conf, err := config.OpenConfigurationFile(path)
			if err != nil {
				t.Fatal(err)
			}
			conf.Extract.SourcePath = src
			conf.Extract.DestinationPath = t.TempDir()
			var got []string
			for _, file := range CollectFiles(conf).Pictures {
				got = append(got, file.File.Name())
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("collected %v, want %v", got, tc.want)
			}
		})
	}
}
