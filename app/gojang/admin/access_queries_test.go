package admin

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/models"
)

func TestAccessPermissionCatalog(t *testing.T) {
	resources := models.ResourceKeys()
	keys := authz.Keys()
	descriptions := map[string]string{}
	for _, k := range keys {
		descriptions[k] = authz.Description(k)
	}
	for i := 0; i < 100; i++ {
		ns := fmt.Sprintf("sample_%03d", i)
		resources[fmt.Sprintf("Sample%03d", i)] = ns
		for _, action := range []string{"view", "create", "update", "delete", "export"} {
			k := ns + "." + action
			keys = append(keys, k)
			descriptions[k] = action + " sample"
		}
	}
	sort.Strings(keys)
	e := presentRoleEditor(nil, false, resources, keys, func(k string) string { return descriptions[k] })
	sampleGroups := 0
	for _, g := range e.Custom {
		if strings.HasPrefix(g.Name, "Sample ") {
			sampleGroups++
		}
	}
	if len(e.Matrix) != len(resources) || sampleGroups != 100 {
		t.Fatalf("catalog: got %d matrix rows and %d sample custom groups", len(e.Matrix), sampleGroups)
	}
	r, err := NewAdminRenderer(false)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err = r.templates["access_permissions.partial.html"].ExecuteTemplate(&b, "access_permissions.partial.html", &TemplateData{Data: map[string]any{"Access": &accessData{RoleEditor: e}}}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"sample_099.export", "sample_099.delete", "posts.view"} {
		if !strings.Contains(b.String(), key) {
			t.Fatalf("permission %s was not rendered", key)
		}
	}
}
