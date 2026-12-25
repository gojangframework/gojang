package admin

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	entsql "entgo.io/ent/dialect/sql"
)

// GridCondition is a validated scalar predicate. Advanced filters use repeated
// adv_field, adv_op and adv_value parameters; legacy filters remain supported.
type GridCondition struct {
	Field     FieldConfig
	Op, Value string
	typed     interface{}
	list      []interface{}
}
type FilterGroup struct {
	Logic      string
	Conditions []GridCondition
}

func (g FilterGroup) Active() bool { return len(g.Conditions) > 0 }
func advancedField(f FieldConfig) bool {
	return f.Visible && f.Filterable && !f.Hidden && !f.Sensitive && !f.Virtual && !f.Relation && f.Column != "" &&
		(f.textColumn || f.Name == "ID" || f.Type == FieldTypeInt || f.Type == FieldTypeFloat || f.Type == FieldTypeBool || f.Type == FieldTypeTime)
}
func parseAdvanced(q url.Values, fields []FieldConfig) (FilterGroup, error) {
	g := FilterGroup{Logic: q.Get("adv_logic")}
	if g.Logic == "" {
		g.Logic = "and"
	}
	fs, ops, vs := q["adv_field"], q["adv_op"], q["adv_value"]
	if (g.Logic != "and" && g.Logic != "or") || len(fs) != len(ops) || len(fs) != len(vs) || len(fs) > 20 {
		return g, fmt.Errorf("invalid advanced filter")
	}
	for i, name := range fs {
		if name == "" && vs[i] == "" {
			continue
		}
		f, ok := findGridField(fields, name, advancedField)
		if !ok {
			return g, fmt.Errorf("unavailable filter field %q", name)
		}
		op, v := ops[i], vs[i]
		c := GridCondition{Field: f, Op: op, Value: v}
		if len(v) > 4096 {
			return g, fmt.Errorf("filter value too long")
		}
		switch op {
		case "empty", "not_empty":
		case "contains", "not_contains", "starts", "ends":
			if !f.textColumn || v == "" {
				return g, fmt.Errorf("text operator requires a text field and value")
			}
		case "between":
			if f.textColumn || f.Type == FieldTypeBool || f.Name == "ID" {
				return g, fmt.Errorf("between requires numeric or date field")
			}
			parts := strings.Split(v, "..")
			if len(parts) != 2 {
				return g, fmt.Errorf("use lower..upper for between")
			}
			for _, part := range parts {
				parsed, ok, e := queryFilterEqualValue(f, strings.TrimSpace(part))
				if e != nil || !ok {
					return g, fmt.Errorf("invalid range")
				}
				if n, ok := parsed.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
					return g, fmt.Errorf("invalid range")
				}
				c.list = append(c.list, parsed)
			}
		case "in":
			parts := strings.Split(v, ",")
			if len(parts) > 20 || v == "" {
				return g, fmt.Errorf("provide 1–20 comma-separated values")
			}
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if f.textColumn {
					c.list = append(c.list, part)
					continue
				}
				parsed, ok, e := queryFilterEqualValue(f, part)
				if e != nil || !ok {
					return g, fmt.Errorf("invalid list value")
				}
				if n, ok := parsed.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
					return g, fmt.Errorf("invalid list value")
				}
				c.list = append(c.list, parsed)
			}
		case "on":
			if f.Type != FieldTypeTime {
				return g, fmt.Errorf("on requires a date field")
			}
			day, e := time.Parse("2006-01-02", v)
			if e != nil {
				return g, fmt.Errorf("use YYYY-MM-DD")
			}
			c.list = []interface{}{day, day.AddDate(0, 0, 1)}
		case "eq", "ne", "gt", "gte", "lt", "lte":
			if op != "eq" && op != "ne" && (f.textColumn || f.Type == FieldTypeBool || f.Name == "ID") {
				return g, fmt.Errorf("comparison is unavailable for %s", f.Label)
			}
			if f.textColumn {
				c.typed = v
				break
			}
			var err error
			var supported bool
			c.typed, supported, err = queryFilterEqualValue(f, v)
			if err != nil || !supported {
				return g, fmt.Errorf("invalid value for %s", f.Label)
			}
			if n, ok := c.typed.(float64); ok && (math.IsNaN(n) || math.IsInf(n, 0)) {
				return g, fmt.Errorf("invalid number")
			}
		default:
			return g, fmt.Errorf("unknown filter operator")
		}
		g.Conditions = append(g.Conditions, c)
	}
	return g, nil
}
func (g FilterGroup) values(q url.Values) {
	if !g.Active() {
		return
	}
	q.Set("adv_logic", g.Logic)
	for _, c := range g.Conditions {
		q.Add("adv_field", c.Field.Name)
		q.Add("adv_op", c.Op)
		q.Add("adv_value", c.Value)
	}
}
func (g FilterGroup) predicate(s *entsql.Selector) {
	ps := make([]*entsql.Predicate, 0, len(g.Conditions))
	for _, c := range g.Conditions {
		col := s.C(c.Field.Column)
		var p *entsql.Predicate
		switch c.Op {
		case "empty", "not_empty":
			p = entsql.IsNull(col)
			if c.Field.textColumn {
				p = entsql.Or(p, entsql.EQ(col, ""))
			}
			if c.Op == "not_empty" {
				p = entsql.Not(p)
			}
		case "contains", "not_contains":
			p = gridTextMatch(s, c.Field.Column, c.Value, false)
			if c.Op == "not_contains" {
				p = entsql.Not(p)
			}
		case "starts", "ends":
			// Compare literal prefixes/suffixes without treating wildcard characters specially.
			p = entsql.P().Append(func(b *entsql.Builder) {
				if c.Op == "starts" {
					b.WriteString("SUBSTR(")
					writeFoldedGridText(b, col, false)
					b.WriteString(", 1, LENGTH(").Arg(strings.ToLower(c.Value)).WriteString("))")
				}
				if c.Op == "ends" {
					// Guard against a substring starting before the first character.
					b.WriteString("(LENGTH(")
					writeFoldedGridText(b, col, false)
					b.WriteString(") >= LENGTH(").Arg(strings.ToLower(c.Value)).WriteString(") AND ")
					// SQLite and PostgreSQL both support SUBSTR with a positive start position.
					b.WriteString("SUBSTR(")
					writeFoldedGridText(b, col, false)
					b.WriteString(", LENGTH(")
					writeFoldedGridText(b, col, false)
					b.WriteString(") - LENGTH(").Arg(strings.ToLower(c.Value)).WriteString(") + 1)")
				}
				b.WriteString(" = ").Arg(strings.ToLower(c.Value))
				if c.Op == "ends" {
					b.WriteString(")")
				}
			})
		case "between":
			p = entsql.And(entsql.GTE(col, c.list[0]), entsql.LTE(col, c.list[1]))
		case "on":
			p = entsql.And(entsql.GTE(col, c.list[0]), entsql.LT(col, c.list[1]))
		case "in":
			if c.Field.textColumn {
				matches := make([]*entsql.Predicate, 0, len(c.list))
				for _, v := range c.list {
					matches = append(matches, gridTextMatch(s, c.Field.Column, v.(string), true))
				}
				p = entsql.Or(matches...)
			} else {
				p = entsql.In(col, c.list...)
			}
		case "eq", "ne":
			if c.Field.textColumn {
				p = gridTextMatch(s, c.Field.Column, c.Value, true)
			} else {
				p = entsql.EQ(col, c.typed)
			}
			if c.Op == "ne" {
				p = entsql.Not(p)
			}
		case "gt":
			p = entsql.GT(col, c.typed)
		case "gte":
			p = entsql.GTE(col, c.typed)
		case "lt":
			p = entsql.LT(col, c.typed)
		case "lte":
			p = entsql.LTE(col, c.typed)
		}
		ps = append(ps, p)
	}
	if g.Logic == "or" {
		s.Where(entsql.Or(ps...))
	} else {
		s.Where(entsql.And(ps...))
	}
}

// workspaceCriteria is shared by grids, saved views and export. Invalid
// restrictive parameters fail closed instead of broadening the result.
func (h *Handler) workspaceCriteria(r *http.Request, c *ModelConfig) (gridCriteria, RelatedFilter, error) {
	q := r.URL.Query()
	fields := allWorkspaceFields(c)
	id, _ := findField(c, "ID")
	group, err := parseAdvanced(q, fields)
	if err != nil {
		return gridCriteria{}, RelatedFilter{}, err
	}
	criteria := gridCriteria{idColumn: id.Column, filter: parseGridFilter(r, fields), sort: parseGridSort(r, fields), advanced: group}
	if q.Get("filter_value") != "" && !criteria.filter.Valid {
		return criteria, RelatedFilter{}, fmt.Errorf("unavailable filter field")
	}
	if op := q.Get("filter_op"); q.Get("filter_value") != "" && op != "" && op != "equals" && op != "contains" {
		return criteria, RelatedFilter{}, fmt.Errorf("unavailable filter operator")
	}
	if q.Get("sort_field") != "" && !criteria.sort.Valid {
		return criteria, RelatedFilter{}, fmt.Errorf("unavailable sort field")
	}
	if len(c.searchFields) > 0 {
		criteria.search = strings.TrimSpace(q.Get("q"))
		criteria.searchFields = c.searchFields
	}
	if q.Get("q") != "" && len(c.searchFields) == 0 {
		return criteria, RelatedFilter{}, fmt.Errorf("search unavailable")
	}
	related := h.parseRelatedFilter(r, c)
	if (q.Has("related_from") || q.Has("related_field") || q.Has("related_id")) && !related.Valid {
		return criteria, related, fmt.Errorf("related resource unavailable")
	}
	if group.Active() && c.newGridQuery == nil {
		return criteria, related, fmt.Errorf("advanced filters require an Ent resource")
	}
	return criteria, related, nil
}
