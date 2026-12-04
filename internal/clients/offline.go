// SPDX-FileCopyrightText: 2026 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package clients

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/crossplane/upjet/v2/pkg/terraform"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Placeholder credentials and identifiers the offline setup configures the
// Alibaba Cloud Terraform provider with.
//
// They are what makes the setup credential-free: the alicloud provider has no
// implicit credential chain once static keys are set, so handing it a static
// key pair keeps the diff server from both requiring and using the host's
// credentials. A key left empty would instead send the provider down its
// fallback path - profile files, credentials_uri, ECS role name - any of which
// can read the host's environment or make network calls.
const (
	offlineAccessKeyID     = "OFFLINEDIFFSRVRPLACEHLD" //nolint:gosec // a placeholder, never used to sign a request
	offlineSecretAccessKey = "offlineDiffServerPlaceholderSecretKey000"
	offlineSecurityToken   = "offlineDiffServerPlaceholderToken0000"

	// DefaultOfflineAccountID stands in for the Alibaba Cloud account ID. The
	// diff server cannot ask STS for the real account, but the alicloud
	// provider resolves the account ID lazily via a GetCallerIdentity call the
	// first time a resource needs it, and several resources template the
	// account ID into their Terraform IDs. Setting account_id in the provider
	// configuration short-circuits that call; the placeholder keeps those IDs
	// syntactically valid.
	DefaultOfflineAccountID = "0000000000000000"

	// offlineAccountType pins the provider's account type so the client does
	// not probe BssOpenApi for it the first time a resource consults the
	// billing API. "Domestic" is the provider's own default when probing
	// fails, so it is a safe placeholder.
	offlineAccountType = "Domestic"
)

const (
	errOfflineRegion             = "cannot get the region of the managed resource"
	errOfflineConfigureProvider  = "cannot configure the Alibaba Cloud provider offline"
	errOfflineNilTerraformSchema = "terraform provider cannot be nil"
)

// OfflineTerraformSetupBuilder returns a Terraform setup that configures the
// Alibaba Cloud Terraform provider without credentials and without contacting
// Alibaba Cloud.
//
// Use it in place of TerraformSetupBuilder in the diff server only: the
// resulting terraform.Setup carries a provider meta built from placeholder
// credentials, which is enough for the provider's schema and CustomizeDiff
// logic. It serves cluster-scoped and namespaced managed resources alike. The
// ProviderConfig, ClusterProviderConfig or legacy ProviderConfig the resource
// references is read - through the diff server's in-memory client, so no
// cluster access, and without tracking its usage - only for the region its
// credentials may declare; the region comes from the resource itself
// (spec.forProvider.region) first. Only a Secret source is read, from the
// request's object store, and only its region is kept: the Environment and
// Filesystem sources would read the host the diff server runs on. The object
// store may lack the config or its Secret, so a config that cannot be read is
// not an error.
//
// AssumeRole and AssumeRoleWithOIDC configurations are dropped: assuming a
// role requires an STS call, which is not possible offline.
//
// Unlike the AWS provider, there is no single egress-guard hook that covers
// every service client the alicloud provider can build, so a resource whose
// CustomizeDiff genuinely calls Alibaba Cloud fails with the connection or
// authentication error of the placeholder credentials rather than a clean
// DIFF_COMPUTATION_NOT_SUPPORTED. The account_id and account_type
// placeholders keep the two known construction-time probes (GetCallerIdentity
// and BssOpenApi QueryAvailableInstances) from firing; everything beyond that
// is left to the request failing on its own.
//
// As of the pinned provider (v2.2.0), six resources this provider exposes have
// a CustomizeDiff - alicloud_alb_server_group, alicloud_ecs_launch_template,
// alicloud_instance, alicloud_nlb_load_balancer, alicloud_polardb_backup_policy
// and alicloud_pvtz_zone_attachment - and all are pure computation over the
// diff; alicloud_instance's reads only a feature flag from the client's
// configuration. So the limitation is currently theoretical. Re-audit when the
// upstream provider pin changes or a resource is added.
func OfflineTerraformSetupBuilder(tfProvider *schema.Provider) terraform.SetupFn {
	return func(ctx context.Context, c client.Client, mg xpresource.Managed) (terraform.Setup, error) {
		if tfProvider == nil {
			return terraform.Setup{}, errors.New(errOfflineNilTerraformSchema)
		}
		region, err := getRegion(mg, offlineRegionCredentials(ctx, c, mg))
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, errOfflineRegion)
		}

		ps := terraform.Setup{
			Configuration: buildProviderConfiguration(region, map[string]any{
				"access_key":     offlineAccessKeyID,
				"secret_key":     offlineSecretAccessKey,
				"security_token": offlineSecurityToken,
			}, nil),
		}
		// Setting these two keeps the provider from making their lazy
		// network calls; see the constants above.
		ps.Configuration["account_id"] = DefaultOfflineAccountID
		ps.Configuration["account_type"] = offlineAccountType
		// Configuring with static placeholder keys builds the client purely
		// from configuration: no profile files, no metadata service, no STS.
		// The provider is configured per request, outside the online meta
		// cache, so that placeholder clients never mix with real ones.
		return ps, errors.Wrap(configureNoForkAlibabaCloudClient(ctx, &ps, *tfProvider), errOfflineConfigureProvider)
	}
}

// offlineRegionCredentials returns the region keys of the credentials the
// managed resource's provider config points at, or none. Only a Secret source
// is read, through the diff server's client; any failure to read it leaves the
// region to the resource itself.
func offlineRegionCredentials(ctx context.Context, c client.Client, mg xpresource.Managed) map[string]any {
	region := map[string]any{}
	spec, secretNamespace, err := getProviderConfig(ctx, c, mg, false)
	if err != nil || spec.Credentials.Source != xpv2.CredentialsSourceSecret {
		return region
	}
	creds, err := extractCredentials(ctx, c, spec, secretNamespace)
	if err != nil {
		return region
	}
	for _, k := range []string{"region", "region_id"} {
		if v, ok := creds[k]; ok {
			region[k] = v
		}
	}
	return region
}
