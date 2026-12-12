package moduleapi_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"

	"app/modules/moduleapi"
)

type testModule struct {
	meta moduleapi.Metadata
}

func (m testModule) Metadata() moduleapi.Metadata {
	return m.meta
}

func (testModule) Register(*laravel.Registrar) error {
	return nil
}

func metadata(key string, change ...func(*moduleapi.Metadata)) moduleapi.Metadata {
	meta := moduleapi.Metadata{
		Key:               key,
		Name:              key,
		Description:       "Modul " + key + ".",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		RouteNamePrefix:   key + ".",
		FrontendNamespace: key,
		DataPolicy:        moduleapi.DataBlocked,
	}
	for _, apply := range change {
		apply(&meta)
	}

	return meta
}

func module(key string, change ...func(*moduleapi.Metadata)) testModule {
	return testModule{meta: metadata(key, change...)}
}

func TestRegistryAcceptsModulesInDependencyOrder(t *testing.T) {
	registry := moduleapi.NewRegistry(
		module("platform", func(m *moduleapi.Metadata) {
			m.Tier = moduleapi.TierCore
			m.Required = true
		}),
		module("academics", func(m *moduleapi.Metadata) {
			m.Dependencies = []string{"platform"}
		}),
	)

	if err := registry.Validate(); err != nil {
		t.Fatalf("registry was rejected: %v", err)
	}
}

func TestRegistryRejectsAnEmptyRegistry(t *testing.T) {
	if err := moduleapi.NewRegistry().Validate(); err == nil {
		t.Fatal("an empty registry was accepted")
	}
}

func TestRegistryRejectsANilModule(t *testing.T) {
	if err := moduleapi.NewRegistry(nil).Validate(); err == nil {
		t.Fatal("a nil module was accepted")
	}
}

func TestRegistryRejectsADuplicateModuleKey(t *testing.T) {
	registry := moduleapi.NewRegistry(module("academics"), module("academics"))

	err := registry.Validate()
	if err == nil || !strings.Contains(err.Error(), "registered at index") {
		t.Fatalf("got %v, want a duplicate key error", err)
	}
}

func TestRegistryRejectsAnUnknownDependency(t *testing.T) {
	registry := moduleapi.NewRegistry(module("academics", func(m *moduleapi.Metadata) {
		m.Dependencies = []string{"missing"}
	}))

	err := registry.Validate()
	if err == nil || !strings.Contains(err.Error(), "unknown module") {
		t.Fatalf("got %v, want an unknown dependency error", err)
	}
}

func TestRegistryRejectsADependencyRegisteredTooLate(t *testing.T) {
	registry := moduleapi.NewRegistry(
		module("academics", func(m *moduleapi.Metadata) {
			m.Dependencies = []string{"platform"}
		}),
		module("platform", func(m *moduleapi.Metadata) {
			m.Tier = moduleapi.TierCore
			m.Required = true
		}),
	)

	err := registry.Validate()
	if err == nil || !strings.Contains(err.Error(), "must be registered after") {
		t.Fatalf("got %v, want an order error", err)
	}
}

func TestRegistryRejectsARequiredDomainModule(t *testing.T) {
	registry := moduleapi.NewRegistry(module("academics", func(m *moduleapi.Metadata) {
		m.Required = true
	}))

	err := registry.Validate()
	if err == nil || !strings.Contains(err.Error(), "cannot be required") {
		t.Fatalf("got %v, want a required domain error", err)
	}
}

func TestRegistryRejectsAFrontendNamespaceThatDiffersFromTheKey(t *testing.T) {
	registry := moduleapi.NewRegistry(module("academics", func(m *moduleapi.Metadata) {
		m.FrontendNamespace = "school"
	}))

	err := registry.Validate()
	if err == nil || !strings.Contains(err.Error(), "frontend namespace") {
		t.Fatalf("got %v, want a frontend namespace error", err)
	}
}

func TestRegistryRejectsDuplicateEntitlementKeys(t *testing.T) {
	registry := moduleapi.NewRegistry(
		module("platform", func(m *moduleapi.Metadata) {
			m.Tier = moduleapi.TierCore
			m.Required = true
			m.EntitlementKeys = []string{"students"}
		}),
		module("identity", func(m *moduleapi.Metadata) {
			m.Dependencies = []string{"platform"}
			m.EntitlementKeys = []string{"students"}
		}),
	)

	err := registry.Validate()
	if err == nil || !strings.Contains(err.Error(), "entitlement") {
		t.Fatalf("got %v, want a duplicate entitlement error", err)
	}
}

func TestMetadataReturnsADefensiveCopy(t *testing.T) {
	registry := moduleapi.NewRegistry(module("academics", func(m *moduleapi.Metadata) {
		m.Dependencies = []string{"platform"}
	}))

	metas := registry.Metadata()
	metas[0].Dependencies[0] = "changed"

	if got := registry.Metadata()[0].Dependencies[0]; got != "platform" {
		t.Fatalf("dependency is %q after changing a copy, want platform", got)
	}
}
