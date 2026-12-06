package views

import (
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"time"
)

const componentRoot = "views/templates/components/"

// NewComponentAssets bundles the colocated public component assets from the
// embedded app tree. Only the two resulting asset URLs are served.
func NewComponentAssets() (http.Handler, error) {
	return newComponentAssets(TemplateFiles)
}

func newComponentAssets(source fs.FS) (http.Handler, error) {
	type asset struct {
		contentType string
		data        []byte
	}
	assets := make(map[string]asset, 2)
	for _, spec := range []struct {
		extension, contentType, separator string
	}{
		{"css", "text/css; charset=utf-8", "\n"},
		{"js", "text/javascript; charset=utf-8", "\n;\n"},
	} {
		files, err := fs.Glob(source, componentRoot+"*/component."+spec.extension)
		if err != nil {
			return nil, err
		}
		var bundle bytes.Buffer
		if spec.extension == "css" {
			shared, err := fs.ReadFile(source, componentRoot+"shared.css")
			if err != nil {
				return nil, fmt.Errorf("read shared component styles: %w", err)
			}
			bundle.Write(shared)
			bundle.WriteString(spec.separator)
		}
		for _, name := range files {
			data, err := fs.ReadFile(source, name)
			if err != nil {
				return nil, fmt.Errorf("read component asset %s: %w", name, err)
			}
			bundle.Write(data)
			bundle.WriteString(spec.separator)
		}
		bundle.Truncate(len(bytes.TrimRight(bundle.Bytes(), "\r\n")))
		bundle.WriteByte('\n')
		assets["/static/components."+spec.extension] = asset{spec.contentType, bundle.Bytes()}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, ok := assets[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", file.contentType)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, path.Base(r.URL.Path), time.Time{}, bytes.NewReader(file.data))
	}), nil
}
