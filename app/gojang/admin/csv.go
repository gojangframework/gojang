package admin

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"net/http"
	"reflect"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gojangframework/gojang/app/gojang/http/middleware"
)

func parseOperationValue(f FieldConfig, raw string) (interface{}, error) {
	if raw == "" {
		if f.Required {
			return nil, fmt.Errorf("%s is required", f.Label)
		}
		if f.Type == FieldTypeTime {
			return clearFieldValue{}, nil
		}
		if f.textColumn {
			return "", nil
		}
		return nil, fmt.Errorf("%s requires a value", f.Label)
	}
	if f.textColumn {
		return raw, nil
	}
	v, supported, err := queryFilterEqualValue(f, raw)
	if err != nil || !supported {
		return nil, fmt.Errorf("invalid %s", f.Label)
	}
	if n, ok := v.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
		return nil, fmt.Errorf("invalid %s", f.Label)
	}
	return v, nil
}

func csvSafe(value string) string {
	trimmed := strings.TrimLeftFunc(value, func(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' })
	if (trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0]))) || strings.HasPrefix(value, "\t") || strings.HasPrefix(value, "\r") || strings.HasPrefix(value, "\n") {
		return "'" + value
	}
	return value
}
func csvValue(record interface{}, f FieldConfig) string {
	v := rawFieldValue(record, f.Name)
	if v == nil {
		return ""
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return ""
		}
		rv = rv.Elem()
	}
	v = rv.Interface()
	if t, ok := v.(time.Time); ok {
		return t.UTC().Format(time.RFC3339Nano)
	}
	s := fmt.Sprint(v)
	if f.textColumn {
		return csvSafe(s)
	}
	return s
}
func csvHeaders(w http.ResponseWriter, c *ModelConfig, suffix string) {
	// Force a download: WebKit may render a CSV POST response inline even
	// with Content-Disposition: attachment. The filename still identifies CSV.
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", strings.ToLower(c.Name)+suffix+".csv"))
	w.Header().Set("Cache-Control", "no-store")
}
func (h *Handler) ImportTemplate(w http.ResponseWriter, r *http.Request) {
	c, ok := h.publicResourceConfig(w, r, "view")
	if !ok {
		return
	}
	fields := c.ImportFields()
	if len(fields) == 0 {
		http.Error(w, "Forbidden", 403)
		return
	}
	csvHeaders(w, c, "-template")
	writer := csv.NewWriter(w)
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name)
	}
	_ = writer.Write(names)
	writer.Flush()
}
func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	c, ok := h.publicResourceConfig(w, r, "view")
	if !ok {
		return
	}
	allowed := c.ExportFields()
	if len(allowed) == 0 {
		http.Error(w, "Forbidden", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	criteria, related, err := h.workspaceCriteria(r, c)
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	// Streaming must never use the unbounded formatted-value fallback.
	if c.newGridQuery == nil || criteria.sort.Valid && (!criteria.sort.Field.orderableColumn || criteria.sort.Field.Relation || criteria.sort.Field.Virtual) {
		http.Error(w, "Export requires a database-backed sort", 422)
		return
	}
	if criteria.filter.Valid {
		_, supported, e := gridFilterPredicate(criteria.filter, related.Valid)
		if e != nil || !supported {
			http.Error(w, "Use advanced filters for this export", 422)
			return
		}
	}
	if criteria.idColumn == "" {
		http.Error(w, "Resource has no supported ID", 422)
		return
	}

	var fields []FieldConfig
	requested := r.PostForm["columns"]
	if len(requested) == 0 && !r.PostForm.Has("columns_chosen") {
		selected := parseSelectedGridFields(r.URL.Query()["fields"], allWorkspaceFields(c), workspaceFields(c))
		for _, f := range allowed {
			if selected[f.Name] {
				fields = append(fields, f)
			}
		}
	} else {
		wanted := map[string]bool{}
		for _, n := range requested {
			wanted[n] = true
		}
		for _, f := range allowed {
			if wanted[f.Name] {
				fields = append(fields, f)
				delete(wanted, f.Name)
			}
		}
		if len(wanted) > 0 {
			http.Error(w, "An export column is unavailable", 422)
			return
		}
	}
	if len(fields) == 0 {
		http.Error(w, "Select an exportable column", 422)
		return
	}
	scope := r.PostForm.Get("scope")
	offset, limit := 0, 500
	switch scope {
	case "selected":
		ids, e := parseIDs(r.PostForm["ids"])
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		criteria.selectedIDs = ids
	case "page":
		// Check bounds before multiplication.
		page := currentGridPage(r)
		limit = currentGridPerPage(r)
		if page > 100000 {
			http.Error(w, "Page unavailable", 422)
			return
		}
		offset = (page - 1) * limit
	case "all":
	default:
		http.Error(w, "Invalid export scope", 422)
		return
	}
	// A serializable read transaction keeps the result stable across batches.
	tx, e := h.DB.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if e != nil {
		http.Error(w, "Export unavailable", 500)
		return
	}
	defer tx.Rollback()

	ctx := context.WithValue(r.Context(), mutationClientKey{}, tx.Client())
	r = r.WithContext(ctx)
	rows, total, err := h.queryWorkspaceRecords(r, c, criteria, related, limit, offset)
	if err != nil {
		http.Error(w, "Export query failed", 422)
		return
	}
	if scope != "page" && total > 100000 {
		http.Error(w, "Export exceeds 100,000 records. Narrow your filters.", 422)
		return
	}
	if scope == "selected" && total != len(criteria.selectedIDs) {
		http.Error(w, "A selected record is no longer available", 422)
		return
	}
	csvHeaders(w, c, "")
	writer := csv.NewWriter(w)
	if r.PostForm.Get("bom") == "true" {
		_, _ = io.WriteString(w, "\ufeff")
	}
	headers := make([]string, 0, len(fields))
	for _, f := range fields {
		n := f.Name
		if r.PostForm.Get("headers") == "labels" {
			n = f.Label
		}
		headers = append(headers, csvSafe(n))
	}
	err = writer.Write(headers)
	written := 0
	for err == nil {
		for _, record := range rows {
			row := make([]string, 0, len(fields))
			for _, f := range fields {
				row = append(row, csvValue(record, f))
			}
			if err = writer.Write(row); err != nil {
				break
			}
			written++
		}
		writer.Flush()
		if err == nil {
			err = writer.Error()
		}
		if err != nil || scope == "page" || len(rows) == 0 || offset+len(rows) >= total {
			break
		}
		offset += len(rows)
		rows, _, err = h.queryWorkspaceRecords(r, c, criteria, related, limit, offset)
	}
	if u := middleware.GetUser(r.Context()); u != nil {
		middleware.NewAuditLogger().LogAction(u.ID, u.Email, "export", c.Name, r.RemoteAddr, r.UserAgent(), err == nil, fmt.Sprintf("records=%d", written))
	}
}
func (h *Handler) ImportPreview(w http.ResponseWriter, r *http.Request) {
	c, ok := h.publicResourceConfig(w, r, "view")
	if !ok {
		return
	}
	fields := c.ImportFields()
	if len(fields) == 0 {
		http.Error(w, "Forbidden", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "Invalid CSV upload or file exceeds 10 MB", 422)
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Upload a CSV file", 422)
		return
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil || len(header) == 0 || len(header) > 200 {
		http.Error(w, "Invalid CSV headers", 422)
		return
	}
	header[0] = strings.TrimPrefix(header[0], "\ufeff")
	mapped := make([]*FieldConfig, len(header))
	seen := map[string]bool{}
	used := map[string]bool{}
	for i, name := range header {
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" || seen[key] || !utf8.ValidString(name) {
			http.Error(w, "Blank, invalid or duplicate CSV header", 422)
			return
		}
		seen[key] = true
		for _, f := range fields {
			// An optional mapping input can override automatic field or label matching.
			mapping := strings.TrimSpace(r.PostForm.Get("map_" + f.Name))
			if (mapping != "" && strings.EqualFold(mapping, name)) || (mapping == "" && (strings.EqualFold(f.Name, key) || strings.EqualFold(f.Label, key))) {
				if used[f.Name] || mapped[i] != nil {
					http.Error(w, "Ambiguous CSV mapping", 422)
					return
				}
				ff := f
				mapped[i] = &ff
				used[f.Name] = true
			}
		}
	}
	for _, f := range fields {
		if (f.Required || strings.TrimSpace(r.PostForm.Get("map_"+f.Name)) != "") && !used[f.Name] {
			http.Error(w, "Missing required column "+f.Label, 422)
			return
		}
	}
	if len(used) == 0 {
		http.Error(w, "No importable columns matched", 422)
		return
	}
	var rows []map[string]interface{}
	var errors []string
	size := 0
	line := 1
	for {
		raw, e := reader.Read()
		if e == io.EOF {
			break
		}
		line++
		if line > maxImportRows+1 {
			http.Error(w, "CSV exceeds 1,000 rows", 422)
			return
		}
		if e != nil {
			errors = append(errors, fmt.Sprintf("Row %d: invalid CSV row", line))
			if len(errors) >= 100 {
				break
			}
			continue
		}
		data := map[string]interface{}{}
		for i, f := range mapped {
			if f == nil {
				continue
			}
			value := raw[i]
			size += len(value)
			if !utf8.ValidString(value) {
				errors = append(errors, fmt.Sprintf("Row %d, %s: invalid UTF-8", line, f.Label))
				continue
			}
			if value == "" && !f.Required {
				continue
			}
			v, e := parseOperationValue(*f, value)
			if e != nil {
				errors = append(errors, fmt.Sprintf("Row %d: %s", line, e))
				continue
			}
			// Ent validates schema constraints at execution. Check generated text validators
			// through registered model validation where available.

			data[f.Name] = v
		}
		if c.Operations.ValidateImport != nil {
			if e := c.Operations.ValidateImport(r.Context(), data); e != nil {
				errors = append(errors, fmt.Sprintf("Row %d: %s", line, e))
			}
		}
		rows = append(rows, data)
		if len(errors) >= 100 {
			break
		}
	}
	if len(errors) > 100 {
		errors = errors[:100]
	}
	if len(errors) > 0 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(422)
		h.Renderer.Render(w, r, "import_errors.html", &TemplateData{Title: "Import validation", Data: map[string]interface{}{"Config": c, "Errors": errors, "Query": currentGridQuery(r)}})
		return
	}
	if len(rows) == 0 {
		http.Error(w, "CSV contains no records", 422)
		return
	}
	h.operationPreview(w, r, c, pendingOperation{Action: "import", Rows: rows, Bytes: size}, len(rows))
}
