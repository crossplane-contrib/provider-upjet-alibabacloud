// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"testing"

	providerconfig "github.com/crossplane-contrib/provider-alibabacloud/config"
)

func TestNASAccessGroupGetID(t *testing.T) {
	p, err := providerconfig.GetProvider(t.Context(), false)
	if err != nil {
		t.Fatalf("cannot build the provider configuration: %v", err)
	}
	getID := p.Resources["alicloud_nas_access_group"].ExternalName.GetIDFn

	tests := map[string]struct {
		params       map[string]any
		externalName string
		want         string
	}{
		"canonical name and explicit type": {
			params: map[string]any{"access_group_name": "group", "name": "legacy", "file_system_type": "extreme"},
			want:   "group:extreme",
		},
		"legacy name": {
			params: map[string]any{"name": "legacy", "file_system_type": "extreme"},
			want:   "legacy:extreme",
		},
		"default type": {
			params: map[string]any{"access_group_name": "group"},
			want:   "group:standard",
		},
		"explicit annotation wins": {
			params:       map[string]any{"access_group_name": "group", "file_system_type": "extreme"},
			externalName: "existing:standard",
			want:         "existing:standard",
		},
		"no name": {},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := getID(t.Context(), tt.externalName, tt.params, nil)
			if err != nil || got != tt.want {
				t.Fatalf("GetIDFn() = %q, %v; want %q, nil", got, err, tt.want)
			}
		})
	}
}
