package moduleapi

import (
	"context"
	"errors"
	"fmt"
	"slices"

	laravel "go.laravel.com"
)

type Registry struct {
	modules []Module
}

func NewRegistry(modules ...Module) *Registry {
	return &Registry{modules: slices.Clone(modules)}
}

func (r *Registry) Register(app *laravel.Registrar) error {
	if err := r.Validate(); err != nil {
		return err
	}
	app.Services(r)
	for _, module := range r.modules {
		if err := module.Register(app); err != nil {
			return fmt.Errorf("module %s: %w", module.Metadata().Key, err)
		}
	}

	return nil
}

func (r *Registry) Validate() error {
	if r == nil || len(r.modules) == 0 {
		return errors.New("the module registry is empty")
	}

	positions := make(map[string]int, len(r.modules))
	metas := make([]Metadata, len(r.modules))
	for i, module := range r.modules {
		if module == nil {
			return fmt.Errorf("the module at index %d is nil", i)
		}
		meta := module.Metadata()
		if err := meta.validate(); err != nil {
			return fmt.Errorf("module %q: %w", meta.Key, err)
		}
		if earlier, taken := positions[meta.Key]; taken {
			return fmt.Errorf("module key %q is registered at index %d and %d", meta.Key, earlier, i)
		}
		positions[meta.Key] = i
		metas[i] = meta
	}

	if err := checkOrder(metas, positions); err != nil {
		return err
	}
	if err := checkUniqueKeys(metas); err != nil {
		return err
	}

	return nil
}

func (r *Registry) Modules() []Module {
	if r == nil {
		return nil
	}

	return slices.Clone(r.modules)
}

func (r *Registry) Metadata() []Metadata {
	if r == nil {
		return nil
	}

	metas := make([]Metadata, len(r.modules))
	for i, module := range r.modules {
		metas[i] = module.Metadata().clone()
	}

	return metas
}

func (r *Registry) Module(key string) (Module, bool) {
	if r == nil {
		return nil, false
	}
	for _, module := range r.modules {
		if module.Metadata().Key == key {
			return module, true
		}
	}

	return nil, false
}

func (r *Registry) Packages() []laravel.Package {
	if r == nil {
		return nil
	}

	return []laravel.Package{r}
}

func FromRegistry(ctx context.Context) *Registry {
	return laravel.ServicesOf[*Registry](ctx)
}

func checkOrder(metas []Metadata, positions map[string]int) error {
	for i, meta := range metas {
		for _, dependency := range meta.Dependencies {
			j, known := positions[dependency]
			if !known {
				return fmt.Errorf("module %q depends on unknown module %q", meta.Key, dependency)
			}
			if j >= i {
				return fmt.Errorf("module %q must be registered after its dependency %q", meta.Key, dependency)
			}
		}
	}

	return nil
}

func checkUniqueKeys(metas []Metadata) error {
	owners := map[string]string{}

	claim := func(kind, key, owner string) error {
		if previous, taken := owners[kind+"\x00"+key]; taken {
			return fmt.Errorf("%s %q is declared by modules %q and %q", kind, key, previous, owner)
		}
		owners[kind+"\x00"+key] = owner

		return nil
	}

	for _, meta := range metas {
		for _, entitlement := range meta.EntitlementKeys {
			if err := claim("entitlement", entitlement, meta.Key); err != nil {
				return err
			}
		}
		for _, permission := range meta.PermissionKeys {
			if err := claim("permission", permission, meta.Key); err != nil {
				return err
			}
		}
		for _, flag := range meta.FeatureKeys {
			if err := claim("feature", flag, meta.Key); err != nil {
				return err
			}
		}
		for _, table := range meta.Tables {
			if err := claim("table", table, meta.Key); err != nil {
				return err
			}
		}
	}

	return nil
}
