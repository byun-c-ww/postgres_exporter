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

	"github.com/lib/pq"
	"github.com/prometheus-community/postgres_exporter/config"
)

// isFeatureNotSupported reports whether err is a PostgreSQL
// feature_not_supported (0A000) error.
func isFeatureNotSupported(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "0A000"
}

// isNoDataFound reports whether err is a PostgreSQL no_data_found (P0002)
// error.
func isNoDataFound(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "P0002"
}

// isObjectNotInPrerequisiteState reports whether err is a PostgreSQL
// object_not_in_prerequisite_state (55000) error.
func isObjectNotInPrerequisiteState(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "55000"
}

// isInvalidCatalogName reports whether err is a PostgreSQL
// invalid_catalog_name (3D000) error ("database ... does not exist").
func isInvalidCatalogName(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "3D000"
}

// decorateConnectionError appends a hint when PostgreSQL rejects a connection
// with invalid_catalog_name (3D000) and rawDSN omitted a database name,
// causing libpq/pq to default to the role name.
func decorateConnectionError(err error, rawDSN string) error {
	if !isInvalidCatalogName(err) {
		return err
	}
	d, parseErr := config.NewDSN(rawDSN)
	if parseErr != nil || d.HasDatabase() {
		return err
	}
	return fmt.Errorf("%w (no database specified in DSN, so PostgreSQL defaulted to the user name; specify a database name such as /postgres)", err)
}
