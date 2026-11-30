// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"k8s.io/apimachinery/pkg/util/json"

	"github.com/crossplane-contrib/provider-alibabacloud/internal/legacyshape"
)

// repoLegacyShape is the Repo field that provider 1.x stored as an object and
// 2.0 types as a list, like the ACK fields in package legacyshape. It is status
// only, and the next observation sets it again, so dropping it loses nothing
// and, unlike ACK, the resource needs no migration.
var repoLegacyShape = []string{"status.atProvider.domainList"}

// UnmarshalJSON decodes a Repo, dropping the 1.x object-form domainList so
// that a Repo 1.x created does not stop the provider. Repo is deprecated, as
// Container Registry Personal Edition has shut down, and is to be removed in
// 2.0.
func (mg *Repo) UnmarshalJSON(data []byte) error {
	type plain Repo
	data, err := legacyshape.Drop(data, repoLegacyShape)
	if err != nil {
		return err
	}
	// The same decoder Kubernetes uses: case-sensitive keys, and integers kept
	// as integers.
	return json.Unmarshal(data, (*plain)(mg))
}
