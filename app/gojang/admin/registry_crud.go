package admin

import (
	"context"
	"fmt"
	"reflect"

	"entgo.io/ent/dialect/sql"
	"github.com/gojangframework/gojang/app/gojang/http/usermanagement"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/google/uuid"
)

func (r *Registry) newModelQuery(ctx context.Context, modelName string, modifier AfterLoadHook) (interface{}, error) {
	modelClient := reflect.ValueOf(r.clientFor(ctx)).Elem().FieldByName(modelName)
	if !modelClient.IsValid() {
		return nil, fmt.Errorf("model %s not found on client", modelName)
	}
	method := modelClient.MethodByName("Query")
	if !method.IsValid() {
		return nil, fmt.Errorf("query method not found for model %s", modelName)
	}
	query := method.Call(nil)[0].Interface()
	if modifier != nil {
		query = modifier(ctx, query)
	}
	if query == nil {
		return nil, fmt.Errorf("query modifier for model %s returned nil", modelName)
	}
	return query, nil
}

func (r *Registry) queryAll(ctx context.Context, modelName string, modifier AfterLoadHook) ([]interface{}, error) {
	return r.queryAllPaginated(ctx, modelName, modifier, 0, 0)
}

func (r *Registry) queryAllPaginated(ctx context.Context, modelName string, modifier AfterLoadHook, limit, offset int) ([]interface{}, error) {
	query, err := r.newModelQuery(ctx, modelName, modifier)
	if err != nil {
		return nil, err
	}
	if limit > 0 {
		query, err = callQueryIntMethod(query, "Limit", limit, modelName)
		if err != nil {
			return nil, err
		}
	}
	if offset > 0 {
		query, err = callQueryIntMethod(query, "Offset", offset, modelName)
		if err != nil {
			return nil, err
		}
	}
	return callQueryAll(ctx, query, modelName)
}

func (r *Registry) countAll(ctx context.Context, modelName string) (int, error) {
	query, err := r.newModelQuery(ctx, modelName, nil)
	if err != nil {
		return 0, err
	}
	return callQueryCount(ctx, query, modelName)
}

// queryByID retrieves a single record by ID using reflection
func (r *Registry) queryByID(ctx context.Context, modelName string, id uuid.UUID, modifier AfterLoadHook) (interface{}, error) {
	// Get the model client using reflection (e.g., r.client.User)
	clientVal := reflect.ValueOf(r.clientFor(ctx)).Elem()
	modelClient := clientVal.FieldByName(modelName)

	if !modelClient.IsValid() {
		return nil, fmt.Errorf("model %s not found on client", modelName)
	}

	if modifier != nil {
		return r.queryByIDWithModifier(ctx, modelName, modelClient, id, modifier)
	}

	// Call Get(ctx, id) method
	getMethod := modelClient.MethodByName("Get")
	if !getMethod.IsValid() {
		return nil, fmt.Errorf("Get method not found for model %s", modelName)
	}
	getResults := getMethod.Call([]reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(id),
	})

	if len(getResults) != 2 {
		return nil, fmt.Errorf("Get method returned unexpected number of values for model %s", modelName)
	}

	// Check for error
	if !getResults[1].IsNil() {
		return nil, getResults[1].Interface().(error)
	}

	return getResults[0].Interface(), nil
}

func (r *Registry) queryByIDWithModifier(ctx context.Context, modelName string, modelClient reflect.Value, id uuid.UUID, modifier AfterLoadHook) (interface{}, error) {
	queryMethod := modelClient.MethodByName("Query")
	if !queryMethod.IsValid() {
		return nil, fmt.Errorf("query method not found for model %s", modelName)
	}
	queryResults := queryMethod.Call(nil)
	if len(queryResults) != 1 {
		return nil, fmt.Errorf("query method returned unexpected number of values for model %s", modelName)
	}

	query := modifier(ctx, queryResults[0].Interface())
	queryVal := reflect.ValueOf(query)
	whereMethod := queryVal.MethodByName("Where")
	if !whereMethod.IsValid() {
		return nil, fmt.Errorf("where method not found for model %s", modelName)
	}
	predicate, err := idPredicateForWhere(whereMethod, id)
	if err != nil {
		return nil, fmt.Errorf("%s ID predicate: %w", modelName, err)
	}
	whereResults := whereMethod.Call([]reflect.Value{predicate})
	if len(whereResults) != 1 {
		return nil, fmt.Errorf("where method returned unexpected number of values for model %s", modelName)
	}
	queryVal = whereResults[0]

	onlyMethod := queryVal.MethodByName("Only")
	if !onlyMethod.IsValid() {
		return nil, fmt.Errorf("only method not found for model %s", modelName)
	}
	onlyResults := onlyMethod.Call([]reflect.Value{reflect.ValueOf(ctx)})
	if len(onlyResults) != 2 {
		return nil, fmt.Errorf("only method returned unexpected number of values for model %s", modelName)
	}
	if !onlyResults[1].IsNil() {
		return nil, onlyResults[1].Interface().(error)
	}
	return onlyResults[0].Interface(), nil
}

func idPredicateForWhere(whereMethod reflect.Value, id uuid.UUID) (reflect.Value, error) {
	methodType := whereMethod.Type()
	if !methodType.IsVariadic() || methodType.NumIn() != 1 {
		return reflect.Value{}, fmt.Errorf("unexpected where signature")
	}
	sliceType := methodType.In(0)
	if sliceType.Kind() != reflect.Slice {
		return reflect.Value{}, fmt.Errorf("unexpected where argument type %s", sliceType)
	}
	predicateType := sliceType.Elem()
	if predicateType.Kind() != reflect.Func || predicateType.NumIn() != 1 || predicateType.NumOut() != 0 {
		return reflect.Value{}, fmt.Errorf("unexpected predicate type %s", predicateType)
	}
	return reflect.MakeFunc(predicateType, func(args []reflect.Value) []reflect.Value {
		selector, ok := args[0].Interface().(*sql.Selector)
		if ok {
			sql.FieldEQ("id", id)(selector)
		}
		return nil
	}), nil
}

// genericCreate creates a new record using reflection
func (r *Registry) genericCreate(ctx context.Context, modelName string, data map[string]interface{}) (interface{}, error) {
	if modelName == "User" {
		created, err := usermanagement.Create(ctx, r.client, func(create *models.UserCreate) error {
			return setFieldsOnBuilder(create, data)
		})
		if err != nil {
			return nil, err
		}
		return created, nil
	}
	// Get the model client using reflection (e.g., r.client.User)
	clientVal := reflect.ValueOf(r.clientFor(ctx)).Elem()
	modelClient := clientVal.FieldByName(modelName)

	if !modelClient.IsValid() {
		return nil, fmt.Errorf("model %s not found on client", modelName)
	}

	// Call Create() method
	createMethod := modelClient.MethodByName("Create")
	if !createMethod.IsValid() {
		return nil, fmt.Errorf("create method not found for model %s", modelName)
	}

	createResults := createMethod.Call([]reflect.Value{})
	if len(createResults) == 0 {
		return nil, fmt.Errorf("create method returned no results for model %s", modelName)
	}

	builder := createResults[0].Interface()

	// Set fields on builder
	if err := setFieldsOnBuilder(builder, data); err != nil {
		return nil, err
	}

	// Call Save(ctx) method
	builderVal := reflect.ValueOf(builder)
	saveMethod := builderVal.MethodByName("Save")
	if !saveMethod.IsValid() {
		return nil, fmt.Errorf("save method not found for model %s", modelName)
	}

	saveResults := saveMethod.Call([]reflect.Value{reflect.ValueOf(ctx)})
	if len(saveResults) != 2 {
		return nil, fmt.Errorf("save method returned unexpected number of values for model %s", modelName)
	}

	// Check for error
	if !saveResults[1].IsNil() {
		return nil, saveResults[1].Interface().(error)
	}

	return saveResults[0].Interface(), nil
}

// genericUpdate updates a record using reflection
func (r *Registry) genericUpdate(ctx context.Context, modelName string, id uuid.UUID, data map[string]interface{}) error {
	if modelName == "User" {
		_, err := usermanagement.Update(ctx, r.client, id, func(update *models.UserUpdateOne) error {
			return setFieldsOnBuilder(update, data)
		})
		return err
	}
	// Get the model client using reflection (e.g., r.client.User)
	clientVal := reflect.ValueOf(r.clientFor(ctx)).Elem()
	modelClient := clientVal.FieldByName(modelName)

	if !modelClient.IsValid() {
		return fmt.Errorf("model %s not found on client", modelName)
	}

	// Call UpdateOneID(id) method
	updateMethod := modelClient.MethodByName("UpdateOneID")
	if !updateMethod.IsValid() {
		return fmt.Errorf("UpdateOneID method not found for model %s", modelName)
	}

	updateResults := updateMethod.Call([]reflect.Value{reflect.ValueOf(id)})
	if len(updateResults) == 0 {
		return fmt.Errorf("UpdateOneID method returned no results for model %s", modelName)
	}

	builder := updateResults[0].Interface()

	// Set fields on builder
	if err := setFieldsOnBuilder(builder, data); err != nil {
		return err
	}

	// Call Save(ctx) method
	builderVal := reflect.ValueOf(builder)
	saveMethod := builderVal.MethodByName("Save")
	if !saveMethod.IsValid() {
		return fmt.Errorf("save method not found for model %s", modelName)
	}

	saveResults := saveMethod.Call([]reflect.Value{reflect.ValueOf(ctx)})
	if len(saveResults) != 2 {
		return fmt.Errorf("save method returned unexpected number of values for model %s", modelName)
	}

	// Check for error
	if !saveResults[1].IsNil() {
		return saveResults[1].Interface().(error)
	}

	return nil
}

// genericDelete deletes a record using reflection
func (r *Registry) genericDelete(ctx context.Context, modelName string, id uuid.UUID) error {
	if modelName == "User" {
		return usermanagement.Delete(ctx, r.client, id)
	}
	// Get the model client using reflection (e.g., r.client.User)
	clientVal := reflect.ValueOf(r.clientFor(ctx)).Elem()
	modelClient := clientVal.FieldByName(modelName)

	if !modelClient.IsValid() {
		return fmt.Errorf("model %s not found on client", modelName)
	}

	// Call DeleteOneID(id) method
	deleteMethod := modelClient.MethodByName("DeleteOneID")
	if !deleteMethod.IsValid() {
		return fmt.Errorf("DeleteOneID method not found for model %s", modelName)
	}

	deleteResults := deleteMethod.Call([]reflect.Value{reflect.ValueOf(id)})
	if len(deleteResults) == 0 {
		return fmt.Errorf("DeleteOneID method returned no results for model %s", modelName)
	}

	deleter := deleteResults[0]

	// Call Exec(ctx) method
	execMethod := deleter.MethodByName("Exec")
	if !execMethod.IsValid() {
		return fmt.Errorf("exec method not found for model %s", modelName)
	}

	execResults := execMethod.Call([]reflect.Value{reflect.ValueOf(ctx)})
	if len(execResults) != 1 {
		return fmt.Errorf("exec method returned unexpected number of values for model %s", modelName)
	}

	// Check for error
	if !execResults[0].IsNil() {
		return execResults[0].Interface().(error)
	}

	return nil
}

// setFieldsOnBuilder sets fields on an Ent builder using reflection
func setFieldsOnBuilder(builder interface{}, data map[string]interface{}) error {
	builderVal := reflect.ValueOf(builder)

	// For each field in data, call the appropriate Set method
	for fieldName, value := range data {
		if _, clear := value.(clearFieldValue); clear {
			clearerName := "Clear" + fieldName
			clearer := builderVal.MethodByName(clearerName)
			if !clearer.IsValid() {
				return fmt.Errorf("clearer not found for field %s", fieldName)
			}
			if clearer.Type().NumIn() != 0 {
				return fmt.Errorf("clearer %s has unexpected signature", clearerName)
			}
			clearer.Call(nil)
			continue
		}
		if value == nil {
			continue
		}

		// Build the setter method name (e.g., "SetEmail" for "Email")
		setterName := "Set" + fieldName
		method := builderVal.MethodByName(setterName)

		if !method.IsValid() {
			// Try with "ID" suffix for foreign keys (e.g., "SetAuthorID")
			setterName = "Set" + fieldName + "ID"
			method = builderVal.MethodByName(setterName)
			if !method.IsValid() {
				return fmt.Errorf("setter not found for field %s", fieldName)
			}
		}

		// Call the setter method
		valueToSet := reflect.ValueOf(value)
		methodType := method.Type()
		if methodType.NumIn() != 1 {
			return fmt.Errorf("setter %s has unexpected signature", setterName)
		}
		if !valueToSet.Type().AssignableTo(methodType.In(0)) {
			return fmt.Errorf("field %s has type %s, expected %s", fieldName, valueToSet.Type(), methodType.In(0))
		}
		method.Call([]reflect.Value{valueToSet})
	}

	return nil
}
