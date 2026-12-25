package admin

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
)

type gridCriteria struct {
	advanced     FilterGroup
	selectedIDs  []uuid.UUID
	idColumn     string
	filter       GridFilter
	sort         GridSort
	search       string
	searchFields []FieldConfig
}

func queryGridPage(ctx context.Context, name string, newQuery func() (interface{}, error), criteria gridCriteria, related bool, limit, offset int) ([]interface{}, int, error) {
	filter, sqlFilter, err := gridFilterPredicate(criteria.filter, related)
	if err != nil {
		return nil, 0, err
	}
	sortField := criteria.sort.Field
	sqlSort := criteria.sort.Valid && sortField.Column != "" && !sortField.Relation &&
		!sortField.Virtual && (sortField.orderableColumn || related)
	makeQuery := func() (interface{}, error) {
		query, err := newQuery()
		if err != nil {
			return nil, err
		}
		if len(criteria.selectedIDs) > 0 {
			values := make([]interface{}, 0, len(criteria.selectedIDs))
			for _, id := range criteria.selectedIDs {
				values = append(values, id)
			}
			query, err = callQueryWhere(query, func(s *entsql.Selector) { s.Where(entsql.In(s.C(criteria.idColumn), values...)) }, name)
			if err != nil {
				return nil, err
			}
		}
		if sqlFilter {
			query, err = callQueryWhere(query, filter, name)
			if err != nil {
				return nil, err
			}
		}
		if criteria.advanced.Active() {
			query, err = callQueryWhere(query, criteria.advanced.predicate, name)
			if err != nil {
				return nil, err
			}
		}
		if criteria.search != "" {
			query, err = callQueryWhere(query, func(s *entsql.Selector) {
				predicates := make([]*entsql.Predicate, 0, len(criteria.searchFields))
				for _, field := range criteria.searchFields {
					predicates = append(predicates, gridTextMatch(s, field.Column, criteria.search, false))
				}
				s.Where(entsql.Or(predicates...))
			}, name)
		}
		return query, err
	}

	pageQuery, err := makeQuery()
	if err != nil {
		return nil, 0, err
	}
	if sqlSort || criteria.search != "" || criteria.idColumn != "" {
		sortState := criteria.sort
		sortState.Valid = sqlSort
		pageQuery, err = callQueryOrder(pageQuery, gridOrder(sortState, criteria.idColumn, related), name)
		if err != nil {
			return nil, 0, err
		}
	}
	// Formatted values and custom fields may still require in-memory filtering
	// or sorting. Apply any database predicates before reading those rows.
	if (criteria.filter.Valid && !sqlFilter) || (criteria.sort.Valid && !sqlSort) {
		records, err := callQueryAll(ctx, pageQuery, name)
		if err != nil {
			return nil, 0, err
		}
		criteria.filter.Valid = criteria.filter.Valid && !sqlFilter
		criteria.sort.Valid = criteria.sort.Valid && !sqlSort
		return paginateGridRecords(records, criteria.filter, criteria.sort, limit, offset)
	}

	countQuery, err := makeQuery()
	if err != nil {
		return nil, 0, err
	}
	count, err := callQueryCount(ctx, countQuery, name)
	if err != nil {
		return nil, 0, err
	}
	if offset >= count {
		return nil, count, nil
	}
	pageQuery, err = callQueryIntMethod(pageQuery, "Limit", limit, name)
	if err != nil {
		return nil, 0, err
	}
	if offset > 0 {
		pageQuery, err = callQueryIntMethod(pageQuery, "Offset", offset, name)
		if err != nil {
			return nil, 0, err
		}
	}
	records, err := callQueryAll(ctx, pageQuery, name)
	return records, count, err
}

func gridOrder(sort GridSort, idColumn string, related bool) func(*entsql.Selector) {
	return func(s *entsql.Selector) {
		if sort.Valid {
			// An explicit grid sort takes precedence over the query modifier.
			s.ClearOrder()
			column := s.C(sort.Field.Column)
			dir := " ASC"
			if sort.Dir == "desc" {
				dir = " DESC"
			}
			fold := sort.Field.textColumn && !related
			postgres := s.Dialect() == dialect.Postgres
			writeKey := func(b *entsql.Builder) {
				if !fold {
					b.Ident(column)
					return
				}
				writeFoldedGridText(b, column, false)
				if postgres {
					b.WriteString(" COLLATE \"C\"")
				}
			}
			// PostgreSQL requires DISTINCT sort keys in the SELECT list.
			if postgres && (fold || len(s.FindSelection(sort.Field.Column)) == 0) {
				alias := "gojang_grid_sort_key"
				for len(s.FindSelection(alias)) > 0 {
					alias += "_"
				}
				s.AppendSelectExprAs(entsql.ExprFunc(writeKey), alias)
				writeKey = func(b *entsql.Builder) { b.Ident(alias) }
			}
			s.OrderExprFunc(func(b *entsql.Builder) {
				writeKey(b)
				b.WriteString(dir)
			})
			if sort.Field.Column == idColumn {
				return
			}
		}
		if idColumn != "" {
			s.OrderBy(s.C(idColumn))
		}
	}
}

func gridFilterPredicate(filter GridFilter, related bool) (func(*entsql.Selector), bool, error) {
	column := filter.Field.Column
	if !filter.Valid || column == "" || filter.Field.Relation || filter.Field.Virtual {
		return nil, false, nil
	}
	if !related {
		if !filter.Field.orderableColumn {
			return nil, false, nil
		}
		switch {
		case filter.Field.textColumn:
			return func(s *entsql.Selector) {
				s.Where(gridTextMatch(s, column, filter.Value, filter.Op == "equals"))
			}, true, nil
		case filter.Field.Type == FieldTypeBool && (filter.Value == "✓" || filter.Value == "✗"):
			return entsql.FieldEQ(column, filter.Value == "✓"), true, nil
		case filter.Field.Type == FieldTypeInt && filter.Op == "equals":
			number, err := strconv.ParseInt(filter.Value, 10, 64)
			if err != nil || strconv.FormatInt(number, 10) != filter.Value {
				return nil, false, nil
			}
			return entsql.FieldEQ(column, number), true, nil
		case filter.Field.Name == "ID" && filter.Op == "equals":
			id, err := uuid.Parse(filter.Value)
			if err != nil || !strings.EqualFold(id.String(), filter.Value) {
				return nil, false, nil
			}
			return entsql.FieldEQ(column, id), true, nil
		default:
			return nil, false, nil
		}
	}
	switch filter.Op {
	case "equals":
		value, supported, err := queryFilterEqualValue(filter.Field, filter.Value)
		if err != nil || !supported {
			return nil, supported, err
		}
		return entsql.FieldEQ(column, value), true, nil
	default:
		switch filter.Field.Type {
		case FieldTypeString, FieldTypeEmail, FieldTypeText, FieldTypePassword:
		default:
			return nil, false, nil
		}
		return entsql.FieldContainsFold(column, filter.Value), true, nil
	}
}

func queryFilterEqualValue(field FieldConfig, raw string) (interface{}, bool, error) {
	if field.Name == "ID" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, true, fmt.Errorf("%s must be a valid UUID", field.Label)
		}
		return id, true, nil
	}
	switch field.Type {
	case FieldTypeString, FieldTypeText, FieldTypeEmail, FieldTypePassword:
		return raw, true, nil
	case FieldTypeBool:
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "true", "1", "yes", "on", "✓":
			return true, true, nil
		case "false", "0", "no", "off", "✗":
			return false, true, nil
		default:
			return nil, true, fmt.Errorf("%s must be true or false", field.Label)
		}
	case FieldTypeInt:
		value, err := strconv.Atoi(raw)
		if err != nil {
			return nil, true, fmt.Errorf("%s must be a whole number", field.Label)
		}
		return value, true, nil
	case FieldTypeFloat:
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, true, fmt.Errorf("%s must be a number", field.Label)
		}
		return value, true, nil
	case FieldTypeTime:
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02", time.RFC3339, "Jan 2, 2006 3:04 PM"} {
			if value, err := time.Parse(layout, raw); err == nil {
				return value, true, nil
			}
		}
		return nil, true, fmt.Errorf("%s must be a valid date/time", field.Label)
	default:
		return nil, false, nil
	}
}

func callQueryCount(ctx context.Context, query interface{}, name string) (int, error) {
	if query, ok := query.(interface {
		CountEntities(context.Context) (int, error)
	}); ok {
		return query.CountEntities(ctx)
	}
	queryVal := reflect.ValueOf(query)
	countMethod := queryVal.MethodByName("Count")
	if !countMethod.IsValid() {
		return 0, fmt.Errorf("grid query %s cannot count records", name)
	}
	countResults := countMethod.Call([]reflect.Value{reflect.ValueOf(ctx)})
	if len(countResults) != 2 {
		return 0, fmt.Errorf("grid query %s returned unexpected count values", name)
	}
	if !countResults[1].IsNil() {
		return 0, countResults[1].Interface().(error)
	}
	return int(countResults[0].Int()), nil
}

func callQueryWhere(query interface{}, predicate func(*entsql.Selector), name string) (interface{}, error) {
	queryVal := reflect.ValueOf(query)
	whereMethod := queryVal.MethodByName("Where")
	if !whereMethod.IsValid() {
		return nil, fmt.Errorf("grid query %s cannot apply filter", name)
	}
	predicateValue, err := makeQueryFuncArg(whereMethod, predicate)
	if err != nil {
		return nil, fmt.Errorf("grid query %s filter predicate: %w", name, err)
	}
	whereResults := whereMethod.Call([]reflect.Value{predicateValue})
	if len(whereResults) != 1 {
		return nil, fmt.Errorf("grid query %s returned unexpected filter values", name)
	}
	return whereResults[0].Interface(), nil
}

func callQueryOrder(query interface{}, orderFn func(*entsql.Selector), name string) (interface{}, error) {
	orderMethod := reflect.ValueOf(query).MethodByName("Order")
	if !orderMethod.IsValid() {
		return nil, fmt.Errorf("grid query %s cannot apply sort", name)
	}
	orderValue, err := makeQueryFuncArg(orderMethod, orderFn)
	if err != nil {
		return nil, fmt.Errorf("grid query %s sort option: %w", name, err)
	}
	return orderMethod.Call([]reflect.Value{orderValue})[0].Interface(), nil
}

func makeQueryFuncArg(method reflect.Value, fn interface{}) (reflect.Value, error) {
	methodType := method.Type()
	if !methodType.IsVariadic() || methodType.NumIn() != 1 {
		return reflect.Value{}, fmt.Errorf("unexpected method signature")
	}
	sliceType := methodType.In(0)
	if sliceType.Kind() != reflect.Slice {
		return reflect.Value{}, fmt.Errorf("unexpected variadic argument type %s", sliceType)
	}
	funcType := sliceType.Elem()
	if funcType.Kind() != reflect.Func || funcType.NumIn() != 1 || funcType.NumOut() != 0 {
		return reflect.Value{}, fmt.Errorf("unexpected function argument type %s", funcType)
	}
	sourceValue := reflect.ValueOf(fn)
	if sourceValue.Type().AssignableTo(funcType) {
		return sourceValue, nil
	}
	if sourceValue.Type().ConvertibleTo(funcType) {
		return sourceValue.Convert(funcType), nil
	}
	return reflect.MakeFunc(funcType, func(args []reflect.Value) []reflect.Value {
		if len(args) == 1 && !args[0].IsNil() {
			if selector, ok := args[0].Interface().(*entsql.Selector); ok {
				sourceValue.Call([]reflect.Value{reflect.ValueOf(selector)})
			}
		}
		return nil
	}), nil
}

func callQueryIntMethod(query interface{}, methodName string, value int, name string) (interface{}, error) {
	queryVal := reflect.ValueOf(query)
	method := queryVal.MethodByName(methodName)
	if !method.IsValid() {
		return nil, fmt.Errorf("grid query %s cannot apply %s", name, methodName)
	}
	methodResults := method.Call([]reflect.Value{reflect.ValueOf(value)})
	if len(methodResults) != 1 {
		return nil, fmt.Errorf("grid query %s returned unexpected %s values", name, methodName)
	}
	return methodResults[0].Interface(), nil
}

func callQueryAll(ctx context.Context, query interface{}, name string) ([]interface{}, error) {
	queryVal := reflect.ValueOf(query)
	allMethod := queryVal.MethodByName("All")
	if !allMethod.IsValid() {
		return nil, fmt.Errorf("grid query %s cannot list records", name)
	}
	allResults := allMethod.Call([]reflect.Value{reflect.ValueOf(ctx)})
	if len(allResults) != 2 {
		return nil, fmt.Errorf("grid query %s returned unexpected list values", name)
	}
	if !allResults[1].IsNil() {
		return nil, allResults[1].Interface().(error)
	}

	recordsVal := allResults[0]
	records := make([]interface{}, recordsVal.Len())
	for i := 0; i < recordsVal.Len(); i++ {
		records[i] = recordsVal.Index(i).Interface()
	}
	return records, nil
}
