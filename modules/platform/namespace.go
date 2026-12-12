package platform

import (
	"context"
	"path"
	"strconv"
	"strings"
)

// CacheKey namespaces a cache key under the current school.
func CacheKey(ctx context.Context, parts ...string) (string, error) {
	school, err := RequireSchool(ctx)
	if err != nil {
		return "", err
	}

	segments := make([]string, 0, len(parts)+2)
	segments = append(segments, "school", strconv.FormatInt(school.ID, 10))
	for _, part := range parts {
		if part = strings.Trim(part, ":"); part != "" {
			segments = append(segments, part)
		}
	}

	return strings.Join(segments, ":"), nil
}

// StoragePath namespaces a storage path under the current school.
func StoragePath(ctx context.Context, parts ...string) (string, error) {
	school, err := RequireSchool(ctx)
	if err != nil {
		return "", err
	}

	segments := []string{"schools", strconv.FormatInt(school.ID, 10)}

	return path.Join(append(segments, parts...)...), nil
}
