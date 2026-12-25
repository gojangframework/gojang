package admin

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gojangframework/gojang/app/gojang/authz"
)

// Keep shared metadata immutable. Relations require access to both resources.
func (h *Handler) visibleResource(r *http.Request, name string) (*ModelConfig, error) {
	base, err := h.Registry.Get(name)
	if err != nil {
		return nil, err
	}
	p := authz.From(r.Context())
	key := resourceKey(base.Name)
	if base.Internal || !p.Can(key+".view") {
		return nil, fmt.Errorf("resource not found")
	}
	cfg := *base
	cfg.DenyCreate = !p.Can(key + ".create")
	cfg.DenyUpdate = !p.Can(key + ".update")
	cfg.DenyDelete = !p.Can(key + ".delete")
	cfg.Fields = nil
	for _, f := range base.Fields {
		if f.Relation && !p.Can(resourceKey(f.RelationTarget)+".view") {
			continue
		}
		cfg.Fields = append(cfg.Fields, f)
	}
	restrictOperations(r.Context(), &cfg)
	return &cfg, nil
}

func (h *Handler) visibleResources(r *http.Request) []*ModelConfig {
	var list []*ModelConfig
	for _, m := range h.Registry.List() {
		if cfg, err := h.visibleResource(r, m.Name); err == nil {
			list = append(list, cfg)
		}
	}
	return list
}

// Manual resources must explicitly register their actions in the catalog.
func resourceKey(name string) string {
	if key := authz.Resource(name); key != "" {
		return key
	}
	return strings.ToLower(name)
}
