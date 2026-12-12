package modules_test

import (
	"slices"
	"testing"

	"app/modules"
	"app/modules/moduleapi"
)

func TestBundledRegistryIsValid(t *testing.T) {
	if err := modules.Registry.Validate(); err != nil {
		t.Fatalf("registry was rejected: %v", err)
	}
}

func TestBundledModulesAreRegisteredInOrder(t *testing.T) {
	want := []string{
		"platform",
		"identity",
		"documents",
		"academics",
		"people",
		"scheduling",
		"learning",
		"finance",
		"communication",
		"operations",
		"wellbeing",
		"automation",
	}

	metas := modules.Registry.Metadata()
	got := make([]string, len(metas))
	for i, meta := range metas {
		got[i] = meta.Key
	}

	if !slices.Equal(got, want) {
		t.Fatalf("module order is %v, want %v", got, want)
	}
}

func TestRequiredModulesAreAlwaysAvailable(t *testing.T) {
	want := []string{"platform", "identity", "documents", "automation"}

	var got []string
	for _, meta := range modules.Registry.Metadata() {
		if meta.Required {
			got = append(got, meta.Key)
		}
	}

	if !slices.Equal(got, want) {
		t.Fatalf("required modules are %v, want %v", got, want)
	}
}

func TestEveryModuleBelongsToTheRegistry(t *testing.T) {
	for _, meta := range modules.Registry.Metadata() {
		if meta.Tier != moduleapi.TierCore && meta.Tier != moduleapi.TierPlatformService && meta.Tier != moduleapi.TierDomain {
			t.Fatalf("module %q has tier %q", meta.Key, meta.Tier)
		}
		if _, ok := modules.Registry.Module(meta.Key); !ok {
			t.Fatalf("module %q cannot be looked up", meta.Key)
		}
	}
}

func TestRegistryIsInstalledAsTheOnlyPackage(t *testing.T) {
	if len(modules.All) != 1 || modules.All[0] != modules.Registry {
		t.Fatalf("packages are %v, want the registry", modules.All)
	}
}
