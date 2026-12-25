package admin

import (
	"context"
	"fmt"

	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/utils"
)

// BeforeSaveHook is called before saving a record (create or update)
type BeforeSaveHook func(ctx context.Context, data map[string]interface{}) error

// AfterLoadHook adjusts the Ent query before it loads records.
type AfterLoadHook func(ctx context.Context, query interface{}) interface{}

// ModelRegistration defines a simple model registration with hooks
type ModelRegistration struct {
	ModelType      interface{} // e.g., &models.User{}
	Icon           string
	NamePlural     string
	ListFields     []string
	Operations     WorkspaceOperations
	SearchFields   []string // Opt-in visible text fields, using Go field names
	HiddenFields   []string
	ReadonlyFields []string
	OptionalFields []string
	CustomFields   []FieldConfig  // Additional fields not in the struct (e.g., Password for User)
	BeforeSave     BeforeSaveHook // Hook to transform data before save
	BeforeCreate   BeforeSaveHook // Hook to transform data before create
	BeforeUpdate   BeforeSaveHook // Hook to transform data before update
	QueryModifier  AfterLoadHook  // Hook to modify query (e.g., eager load relations)
}

// RegisterModels registers all models with the admin registry
// This is the main entry point for setting up the admin panel
func RegisterModels(registry *Registry) {
	// Register User model - simple configuration!
	registry.RegisterModel(ModelRegistration{
		ModelType:      &models.User{},
		Icon:           "👤",
		NamePlural:     "Users",
		ListFields:     []string{"ID", "Email", "IsActive", "CreatedAt"},
		SearchFields:   []string{"Email"},
		HiddenFields:   []string{"PasswordHash", "IsStaff"},
		ReadonlyFields: []string{"ID", "CreatedAt", "UpdatedAt", "LastLogin", "IsStaff"},

		// Add virtual Password fields for the form
		CustomFields: []FieldConfig{
			{
				Name:      "Password",
				Label:     "Password",
				Type:      FieldTypePassword,
				Required:  true, // Required for create, but we'll make it optional on edit in the template
				Sensitive: true,
				Editable:  true,
				Visible:   false,
				Virtual:   true,
				Help:      "Must be at least 10 characters with uppercase, lowercase, and special character",
			},
			{
				Name:      "PasswordConfirmation",
				Label:     "Confirm Password",
				Type:      FieldTypePassword,
				Required:  true, // Required for create, but we'll make it optional on edit in the template
				Sensitive: true,
				Editable:  true,
				Visible:   false,
				Virtual:   true,
				Help:      "Re-enter password to confirm",
			},
		},

		// Only special logic: hash passwords before saving
		BeforeSave: func(ctx context.Context, data map[string]interface{}) error {
			password, hasPassword := data["Password"].(string)
			passwordConfirm, hasPasswordConfirm := data["PasswordConfirmation"].(string)

			// If password is provided, validate it
			if hasPassword && password != "" {
				// Validate password confirmation
				if !hasPasswordConfirm || password != passwordConfirm {
					return fmt.Errorf("password and password confirmation do not match")
				}

				// Validate password complexity
				if err := utils.ValidatePasswordComplexity(password); err != nil {
					return fmt.Errorf("password complexity validation failed: %w", err)
				}

				// Hash the password
				hashedPassword, err := utils.HashPassword(password)
				if err != nil {
					return fmt.Errorf("hashing password: %w", err)
				}
				data["PasswordHash"] = hashedPassword
			}

			// Clean up virtual fields
			delete(data, "Password")
			delete(data, "PasswordConfirmation")

			return nil
		},
	})

	// Register Post model - with author assignment!
	registry.RegisterModel(ModelRegistration{
		ModelType:    &models.Post{},
		Icon:         "📝",
		NamePlural:   "Posts",
		ListFields:   []string{"ID", "Subject", "Author", "CreatedAt"},
		SearchFields: []string{"Subject", "Body"},
		Operations: WorkspaceOperations{ExportFields: []string{"ID", "Subject", "Body", "CreatedAt", "UpdatedAt"}, ImportFields: []string{"Subject", "Body"}, BulkEditableFields: []string{"Subject", "Body"}, BulkDelete: true, ValidateImport: func(_ context.Context, data map[string]interface{}) error {
			if subject, ok := data["Subject"].(string); ok && len(subject) > 255 {
				return fmt.Errorf("Subject exceeds 255 bytes")
			}
			return nil
		}},
		ReadonlyFields: []string{"ID", "CreatedAt", "UpdatedAt"},

		// Set the author to the current user on create only.
		BeforeCreate: func(ctx context.Context, data map[string]interface{}) error {
			// Get the current user from context
			user := middleware.GetUser(ctx)
			if user == nil {
				return fmt.Errorf("no authenticated user found")
			}
			// Set the author ID
			data["AuthorID"] = user.ID
			return nil
		},

		// Eager load author relationship
		QueryModifier: func(ctx context.Context, query interface{}) interface{} {
			if q, ok := query.(*models.PostQuery); ok {
				return q.WithAuthor()
			}
			return query
		},
	})

}
