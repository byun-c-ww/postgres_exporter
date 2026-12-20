// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package collector

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lib/pq"
)

func TestPQErrorHelpers(t *testing.T) {
	noDataFound := &pq.Error{Code: "P0002"}
	featureNotSupported := &pq.Error{Code: "0A000"}

	for _, tc := range []struct {
		name                      string
		err                       error
		noDataFound, notSupported bool
	}{
		{"no_data_found", noDataFound, true, false},
		{"wrapped no_data_found", fmt.Errorf("query: %w", noDataFound), true, false},
		{"feature_not_supported", featureNotSupported, false, true},
		{"wrapped feature_not_supported", fmt.Errorf("query: %w", featureNotSupported), false, true},
		{"other PostgreSQL error", &pq.Error{Code: "42883"}, false, false},
		{"not a PostgreSQL error", errors.New("connection refused"), false, false},
		{"nil", nil, false, false},
	} {
		if got := isNoDataFound(tc.err); got != tc.noDataFound {
			t.Errorf("%s: isNoDataFound = %v, want %v", tc.name, got, tc.noDataFound)
		}
		if got := isFeatureNotSupported(tc.err); got != tc.notSupported {
			t.Errorf("%s: isFeatureNotSupported = %v, want %v", tc.name, got, tc.notSupported)
		}
	}
}

func TestIsObjectNotInPrerequisiteState(t *testing.T) {
	notInPrerequisiteState := &pq.Error{Code: "55000"}

	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"object_not_in_prerequisite_state", notInPrerequisiteState, true},
		{"wrapped object_not_in_prerequisite_state", fmt.Errorf("query: %w", notInPrerequisiteState), true},
		{"other PostgreSQL error", &pq.Error{Code: "0A000"}, false},
		{"not a PostgreSQL error", errors.New("connection refused"), false},
		{"nil", nil, false},
	} {
		if got := isObjectNotInPrerequisiteState(tc.err); got != tc.want {
			t.Errorf("%s: isObjectNotInPrerequisiteState = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestIsInvalidCatalogName(t *testing.T) {
	invalidCatalog := &pq.Error{Code: "3D000", Message: `database "postgres_exporter" does not exist`}

	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"invalid_catalog_name", invalidCatalog, true},
		{"wrapped invalid_catalog_name", fmt.Errorf("query: %w", invalidCatalog), true},
		{"other PostgreSQL error", &pq.Error{Code: "0A000"}, false},
		{"not a PostgreSQL error", errors.New("connection refused"), false},
		{"nil", nil, false},
	} {
		if got := isInvalidCatalogName(tc.err); got != tc.want {
			t.Errorf("%s: isInvalidCatalogName = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestDecorateConnectionError(t *testing.T) {
	missingDBErr := &pq.Error{Code: "3D000", Message: `database "postgres_exporter" does not exist`}
	otherErr := &pq.Error{Code: "28P01", Message: "password authentication failed"}

	for _, tc := range []struct {
		name     string
		err      error
		dsn      string
		wantHint bool
	}{
		{
			name:     "3D000 with URL missing database",
			err:      missingDBErr,
			dsn:      "postgresql://postgres_exporter:secret@localhost:5432/?sslmode=disable",
			wantHint: true,
		},
		{
			name:     "3D000 with key-value missing dbname",
			err:      missingDBErr,
			dsn:      "host=localhost user=postgres_exporter sslmode=disable",
			wantHint: true,
		},
		{
			name:     "3D000 with explicit database in URL",
			err:      missingDBErr,
			dsn:      "postgresql://postgres_exporter:secret@localhost:5432/customdb?sslmode=disable",
			wantHint: false,
		},
		{
			name:     "3D000 with explicit dbname in key-value",
			err:      missingDBErr,
			dsn:      "host=localhost user=postgres_exporter dbname=customdb",
			wantHint: false,
		},
		{
			name:     "other PostgreSQL error without database",
			err:      otherErr,
			dsn:      "postgresql://postgres_exporter:secret@localhost:5432/?sslmode=disable",
			wantHint: false,
		},
		{
			name:     "unparsable DSN",
			err:      missingDBErr,
			dsn:      "not a dsn",
			wantHint: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := decorateConnectionError(tc.err, tc.dsn)
			if !errors.Is(got, tc.err) {
				t.Fatalf("decorated error %v does not wrap %v", got, tc.err)
			}
			hasHint := strings.Contains(got.Error(), "no database specified in DSN")
			if hasHint != tc.wantHint {
				t.Fatalf("hasHint = %v, want %v (err = %q)", hasHint, tc.wantHint, got.Error())
			}
			if strings.Contains(got.Error(), "secret") {
				t.Fatalf("decorated error leaked DSN secret: %q", got.Error())
			}
		})
	}
}
