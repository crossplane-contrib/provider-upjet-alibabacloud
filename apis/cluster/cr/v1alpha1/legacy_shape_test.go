// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"testing"

	"k8s.io/apimachinery/pkg/util/json"
)

// A Repo that provider 1.x created must decode, or the provider cannot list
// Repos at startup and stops.
func TestDecodeLegacyShape(t *testing.T) {
	t.Run("RepoFrom1.5", func(t *testing.T) {
		var rl RepoList
		err := json.Unmarshal([]byte(`{"items": [{"metadata": {"name": "repo"},
			"spec": {"forProvider": {"namespace": "ns", "repoType": "PRIVATE"}},
			"status": {"atProvider": {"id": "ns/repo",
				"domainList": {"public": "registry.us-west-1.aliyuncs.com", "vpc": "registry-vpc.us-west-1.aliyuncs.com"}}}}]}`), &rl)
		if err != nil {
			t.Fatalf("cannot decode a 1.5 Repo: %v", err)
		}
		r := rl.Items[0]
		if r.Status.AtProvider.DomainList != nil {
			t.Errorf("the 1.x object-form domainList was kept: %+v", r.Status.AtProvider.DomainList)
		}
		if r.Status.AtProvider.ID == nil || *r.Status.AtProvider.ID != "ns/repo" || *r.Spec.ForProvider.Namespace != "ns" {
			t.Error("the rest of the resource did not decode")
		}
	})

	t.Run("RepoFrom1.4", func(t *testing.T) {
		var r Repo
		err := json.Unmarshal([]byte(`{"status": {"atProvider": {"domainList": {"public": "registry.us-west-1.aliyuncs.com"}}}}`), &r)
		if err != nil {
			t.Fatalf("cannot decode a 1.4 Repo: %v", err)
		}
		if r.Status.AtProvider.DomainList != nil {
			t.Error("the 1.x object-form domainList was kept")
		}
	})

	t.Run("RepoIn2.0Form", func(t *testing.T) {
		var r Repo
		err := json.Unmarshal([]byte(`{"status": {"atProvider": {"domainList": [{"public": "registry.us-west-1.aliyuncs.com"}]}}}`), &r)
		if err != nil {
			t.Fatalf("cannot decode a 2.0 Repo: %v", err)
		}
		if dl := r.Status.AtProvider.DomainList; len(dl) != 1 || *dl[0].Public != "registry.us-west-1.aliyuncs.com" {
			t.Errorf("the 2.0 list was not kept: %+v", dl)
		}
	})
}
