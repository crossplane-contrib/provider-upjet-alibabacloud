// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"
	"testing"

	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clusterv1beta1 "github.com/crossplane-contrib/provider-alibabacloud/apis/cluster/v1beta1"
	clustervpc "github.com/crossplane-contrib/provider-alibabacloud/apis/cluster/vpc/v1alpha1"
	namespacedv1beta1 "github.com/crossplane-contrib/provider-alibabacloud/apis/namespaced/v1beta1"
	namespacedvpc "github.com/crossplane-contrib/provider-alibabacloud/apis/namespaced/vpc/v1alpha1"
)

// The offline setup exists to make the diff server independent of the host it
// runs on. Unlike the AWS provider, the Alibaba Cloud SDK has no implicit
// credential chain once static keys are configured, so static placeholder
// keys are sufficient to guarantee that. What still needs pinning are the two
// provider fields whose lazy resolution makes network calls: account_id
// (resolved via an STS GetCallerIdentity call) and account_type (probed via a
// BssOpenApi QueryAvailableInstances call).

func TestOfflineCredentialsAreStatic(t *testing.T) {
	// An empty key would send the alicloud provider down its fallback path -
	// profile files, credentials_uri, ECS role name - any of which can read
	// the host's environment or make network calls.
	if offlineAccessKeyID == "" || offlineSecretAccessKey == "" {
		t.Error("the offline placeholder credentials must not be empty, or the alicloud provider falls back to its credential discovery path and the setup stops being offline")
	}
}

func TestOfflineSetupPinsNetworkResolvingFields(t *testing.T) {
	// The diff server runs without credentials, so it cannot ask Alibaba
	// Cloud for the account ID or the account type. The provider resolves
	// both lazily over the network the first time a resource needs them,
	// which an offline plan must never trigger. Both have to be pinned in
	// the configuration.
	if DefaultOfflineAccountID == "" {
		t.Error("the offline account ID placeholder must not be empty, or the provider resolves it with an STS GetCallerIdentity call")
	}
	if offlineAccountType == "" {
		t.Error("the offline account type placeholder must not be empty, or the provider probes BssOpenApi for it")
	}
}

// recordingProvider is a Terraform provider with the configuration keys the
// offline setup sets, which records what it was configured with instead of
// building an Alibaba Cloud client.
func recordingProvider(got map[string]any) *schema.Provider {
	keys := []string{"region", "access_key", "secret_key", "security_token", "account_id", "account_type"}
	s := map[string]*schema.Schema{
		"endpoints": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"location": {Type: schema.TypeString, Optional: true},
			"log":      {Type: schema.TypeString, Optional: true},
		}}},
		"assume_role": {Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"role_arn": {Type: schema.TypeString, Optional: true},
		}}},
	}
	for _, k := range keys {
		s[k] = &schema.Schema{Type: schema.TypeString, Optional: true}
	}
	return &schema.Provider{
		Schema: s,
		ConfigureContextFunc: func(_ context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
			for _, k := range append(keys, "assume_role") {
				got[k] = d.Get(k)
			}
			return "meta", nil
		},
	}
}

func TestOfflineTerraformSetup(t *testing.T) {
	// The secret the configs name is absent from every store: the diff
	// server's object store may not carry it.
	creds := xpv1.CommonCredentialSelectors{SecretRef: &xpv1.SecretKeySelector{
		SecretReference: xpv1.SecretReference{Name: "creds", Namespace: "crossplane-system"}, Key: "credentials",
	}}
	assumeRole := &namespacedv1beta1.AssumeRoleOptions{RoleARN: "acs:ram::123:role/x"}

	cluster := &clustervpc.VPC{ObjectMeta: metav1.ObjectMeta{Name: "vpc", UID: "uid"}}
	cluster.SetGroupVersionKind(clustervpc.VPC_GroupVersionKind)
	cluster.Spec.ForProvider.Region = ptr.To("us-west-1")
	cluster.Spec.ProviderConfigReference = &xpv1.Reference{Name: "default"}

	namespaced := &namespacedvpc.VPC{ObjectMeta: metav1.ObjectMeta{Name: "vpc", Namespace: "team-a", UID: "uid"}}
	namespaced.SetGroupVersionKind(namespacedvpc.VPC_GroupVersionKind)
	namespaced.Spec.ForProvider.Region = ptr.To("cn-hangzhou")
	namespaced.Spec.ProviderConfigReference = &xpv1.ProviderConfigReference{Kind: namespacedv1beta1.ClusterProviderConfigKind, Name: "default"}

	cases := map[string]struct {
		mg         xpresource.Managed
		objects    []client.Object
		wantRegion string
	}{
		"ClusterScopedWithLegacyProviderConfig": {
			mg: cluster,
			objects: []client.Object{&clusterv1beta1.ProviderConfig{
				ObjectMeta: metav1.ObjectMeta{Name: "default"},
				Spec: clusterv1beta1.ProviderConfigSpec{
					Credentials: clusterv1beta1.ProviderCredentials{Source: xpv1.CredentialsSourceSecret, CommonCredentialSelectors: creds},
					AssumeRole:  &clusterv1beta1.AssumeRoleOptions{RoleARN: "acs:ram::123:role/x"},
				},
			}},
			wantRegion: "us-west-1",
		},
		"NamespacedWithClusterProviderConfig": {
			mg: namespaced,
			objects: []client.Object{&namespacedv1beta1.ClusterProviderConfig{
				ObjectMeta: metav1.ObjectMeta{Name: "default"},
				Spec: namespacedv1beta1.ProviderConfigSpec{
					Credentials: namespacedv1beta1.ProviderCredentials{Source: xpv1.CredentialsSourceSecret, CommonCredentialSelectors: creds},
					AssumeRole:  assumeRole,
				},
			}},
			wantRegion: "cn-hangzhou",
		},
		"NamespacedWithoutItsProviderConfig": {
			mg:         namespaced,
			wantRegion: "cn-hangzhou",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := runtime.NewScheme()
			for _, add := range []func(*runtime.Scheme) error{
				corev1.AddToScheme, clusterv1beta1.SchemeBuilder.AddToScheme, namespacedv1beta1.SchemeBuilder.AddToScheme,
				clustervpc.SchemeBuilder.AddToScheme, namespacedvpc.SchemeBuilder.AddToScheme,
			} {
				if err := add(s); err != nil {
					t.Fatal(err)
				}
			}
			c := fake.NewClientBuilder().WithScheme(s).WithObjects(tc.objects...).Build()
			got := map[string]any{}

			ps, err := OfflineTerraformSetupBuilder(recordingProvider(got))(context.Background(), c, tc.mg)
			if err != nil {
				t.Fatalf("OfflineTerraformSetupBuilder(...): unexpected error: %v", err)
			}
			want := map[string]any{
				"region":         tc.wantRegion,
				"access_key":     offlineAccessKeyID,
				"secret_key":     offlineSecretAccessKey,
				"security_token": offlineSecurityToken,
				"account_id":     DefaultOfflineAccountID,
				"account_type":   offlineAccountType,
			}
			for k, v := range want {
				if got[k] != v {
					t.Errorf("provider configured with %s = %v, want %v", k, got[k], v)
				}
			}
			if ar, _ := got["assume_role"].([]any); len(ar) != 0 {
				t.Errorf("provider configured with assume_role %v; assuming a role needs STS, so the offline setup must drop it", ar)
			}
			if ps.Meta != "meta" {
				t.Errorf("setup meta = %v, want the configured provider's meta", ps.Meta)
			}

			// The diff server's store is the request's, so resolving the
			// config must not write a usage into it.
			for _, l := range []client.ObjectList{&clusterv1beta1.ProviderConfigUsageList{}, &namespacedv1beta1.ProviderConfigUsageList{}} {
				if err := c.List(context.Background(), l); err != nil {
					t.Fatal(err)
				}
				if n := len(l.(interface {
					GetItems() []xpresource.ProviderConfigUsage
				}).GetItems()); n != 0 {
					t.Errorf("the offline setup tracked %d provider config usages; it must not write to the request's store", n)
				}
			}
		})
	}
}

func TestOfflineRegionCredentials(t *testing.T) {
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, clusterv1beta1.SchemeBuilder.AddToScheme, clustervpc.SchemeBuilder.AddToScheme} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}
	// A cluster-scoped VPC without spec.forProvider.region, so the region can
	// only come from the credentials.
	mg := &clustervpc.VPC{ObjectMeta: metav1.ObjectMeta{Name: "vpc", UID: "uid"}}
	mg.SetGroupVersionKind(clustervpc.VPC_GroupVersionKind)
	mg.Spec.ProviderConfigReference = &xpv1.Reference{Name: "default"}

	secretRef := xpv1.CommonCredentialSelectors{SecretRef: &xpv1.SecretKeySelector{
		SecretReference: xpv1.SecretReference{Name: "creds", Namespace: "crossplane-system"}, Key: "credentials",
	}}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: "crossplane-system"},
		Data:       map[string][]byte{"credentials": []byte(`{"access_key": "real-ak", "secret_key": "real-sk", "region": "eu-central-1"}`)},
	}
	pc := func(source xpv1.CredentialsSource, sel xpv1.CommonCredentialSelectors) *clusterv1beta1.ProviderConfig {
		return &clusterv1beta1.ProviderConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "default"},
			Spec:       clusterv1beta1.ProviderConfigSpec{Credentials: clusterv1beta1.ProviderCredentials{Source: source, CommonCredentialSelectors: sel}},
		}
	}

	t.Setenv("OFFLINE_TEST_CREDS", `{"region": "ap-southeast-1"}`)
	cases := map[string]struct {
		objects []client.Object
		want    map[string]any
	}{
		"SecretRegionKept": {
			objects: []client.Object{pc(xpv1.CredentialsSourceSecret, secretRef), secret},
			want:    map[string]any{"region": "eu-central-1"},
		},
		"SecretMissing": {
			objects: []client.Object{pc(xpv1.CredentialsSourceSecret, secretRef)},
			want:    map[string]any{},
		},
		// The host's environment must not decide an offline plan.
		"EnvironmentNotRead": {
			objects: []client.Object{pc(xpv1.CredentialsSourceEnvironment, xpv1.CommonCredentialSelectors{Env: &xpv1.EnvSelector{Name: "OFFLINE_TEST_CREDS"}})},
			want:    map[string]any{},
		},
		"NoProviderConfig": {
			want: map[string]any{},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(s).WithObjects(tc.objects...).Build()
			got := offlineRegionCredentials(context.Background(), c, mg)
			if len(got) != len(tc.want) {
				t.Fatalf("offlineRegionCredentials(...) = %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("offlineRegionCredentials(...)[%q] = %v, want %v", k, got[k], v)
				}
			}
		})
	}
}
