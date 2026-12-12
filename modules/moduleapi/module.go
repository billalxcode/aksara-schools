package moduleapi

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	laravel "go.laravel.com"
)

type Tier string

const (
	TierCore            Tier = "core"
	TierPlatformService Tier = "platform_service"
	TierDomain          Tier = "domain"
)

func (t Tier) Valid() bool {
	return t == TierCore || t == TierPlatformService || t == TierDomain
}

type DataPolicy string

const (
	DataBlocked  DataPolicy = "blocked"
	DataReadOnly DataPolicy = "read_only"
	DataArchived DataPolicy = "archived"
)

func (p DataPolicy) Valid() bool {
	return p == DataBlocked || p == DataReadOnly || p == DataArchived
}

type Metadata struct {
	Key               string
	Name              string
	Description       string
	Version           string
	Tier              Tier
	Dependencies      []string
	Required          bool
	EntitlementKeys   []string
	PermissionKeys    []string
	FeatureKeys       []string
	RouteNamePrefix   string
	FrontendNamespace string
	DataPolicy        DataPolicy
	Tables            []string
}

type Module interface {
	laravel.Package
	Metadata() Metadata
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func (m Metadata) validate() error {
	switch {
	case m.Key == "":
		return errors.New("metadata has no key")
	case !identifier.MatchString(m.Key):
		return fmt.Errorf("key %q must contain only lowercase letters, digits, and underscores", m.Key)
	case strings.TrimSpace(m.Name) == "":
		return errors.New("metadata has no name")
	case strings.TrimSpace(m.Description) == "":
		return errors.New("metadata has no description")
	case m.Version == "":
		return errors.New("metadata has no version")
	case !m.Tier.Valid():
		return fmt.Errorf("tier %q must be %q, %q, or %q", m.Tier, TierCore, TierPlatformService, TierDomain)
	case m.Required && m.Tier == TierDomain:
		return errors.New("a domain module cannot be required")
	case m.RouteNamePrefix != m.Key+".":
		return fmt.Errorf("route name prefix %q must be %q", m.RouteNamePrefix, m.Key+".")
	case m.FrontendNamespace != m.Key:
		return fmt.Errorf("frontend namespace %q must be %q", m.FrontendNamespace, m.Key)
	case !m.DataPolicy.Valid():
		return fmt.Errorf("data policy %q must be %q, %q, or %q", m.DataPolicy, DataBlocked, DataReadOnly, DataArchived)
	}

	for _, dependency := range m.Dependencies {
		if !identifier.MatchString(dependency) {
			return fmt.Errorf("dependency %q is not a valid module key", dependency)
		}
		if dependency == m.Key {
			return errors.New("a module cannot depend on itself")
		}
	}
	if len(m.Dependencies) != len(slices.Compact(slices.Clone(m.Dependencies))) {
		return errors.New("dependencies contain duplicates")
	}

	for _, permission := range m.PermissionKeys {
		if !strings.HasPrefix(permission, m.Key+".") {
			return fmt.Errorf("permission %q must start with %q", permission, m.Key+".")
		}
	}
	for _, flag := range m.FeatureKeys {
		if !strings.HasPrefix(flag, m.Key+".") {
			return fmt.Errorf("feature %q must start with %q", flag, m.Key+".")
		}
	}
	for _, table := range m.Tables {
		if !identifier.MatchString(table) {
			return fmt.Errorf("table %q is not a valid table name", table)
		}
	}

	return nil
}

func (m Metadata) clone() Metadata {
	m.Dependencies = slices.Clone(m.Dependencies)
	m.EntitlementKeys = slices.Clone(m.EntitlementKeys)
	m.PermissionKeys = slices.Clone(m.PermissionKeys)
	m.FeatureKeys = slices.Clone(m.FeatureKeys)
	m.Tables = slices.Clone(m.Tables)

	return m
}
