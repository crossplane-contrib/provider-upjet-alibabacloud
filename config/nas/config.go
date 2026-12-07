package nas

import (
	"context"

	"github.com/crossplane/upjet/pkg/config"

	"github.com/crossplane-contrib/provider-alibabacloud/config/common"
)

// Configure configures individual NAS resources.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("alicloud_nas_file_system", func(r *config.Resource) {
		r.ShortGroup = string(common.NAS)
		r.Kind = "FileSystem"
	})
	p.AddResourceConfigurator("alicloud_nas_mount_target", func(r *config.Resource) {
		r.ShortGroup = string(common.NAS)
		r.Kind = "MountTarget"
		r.References["file_system_id"] = config.Reference{TerraformName: "alicloud_nas_file_system"}
		r.References["vpc_id"] = config.Reference{TerraformName: "alicloud_vpc"}
		r.References["vswitch_id"] = config.Reference{TerraformName: "alicloud_vswitch"}
		r.References["access_group_name"] = accessGroupReference()
		delete(r.References, "network_type")
		// The registry example derives the network type from its access group.
		// Use the literal VPC type in the generated example.
		if r.MetaResource != nil {
			for _, ex := range r.MetaResource.Examples {
				if err := ex.SetPathValue("network_type", "Vpc"); err != nil {
					panic(err)
				}
			}
		}
	})
	p.AddResourceConfigurator("alicloud_nas_access_group", func(r *config.Resource) {
		r.ShortGroup = string(common.NAS)
		r.Kind = "AccessGroup"
		// Preserve the provider-assigned name behavior and derive an ID for
		// observation when the create result has not been recorded yet.
		r.ExternalName.GetIDFn = config.NewExternalNameFrom(r.ExternalName,
			config.WithGetIDFn(func(parent config.GetIDFn, ctx context.Context,
				externalName string, params, providerConfig map[string]any,
			) (string, error) {
				if externalName != "" {
					return parent(ctx, externalName, params, providerConfig)
				}

				name, _ := params["access_group_name"].(string)
				if name == "" {
					name, _ = params["name"].(string)
				}
				if name == "" {
					return "", nil
				}

				fileSystemType, _ := params["file_system_type"].(string)
				if fileSystemType == "" {
					fileSystemType = "standard"
				}
				return name + ":" + fileSystemType, nil
			}),
		).GetIDFn
	})
	p.AddResourceConfigurator("alicloud_nas_access_rule", func(r *config.Resource) {
		r.ShortGroup = string(common.NAS)
		r.Kind = "AccessRule"
		r.References["access_group_name"] = accessGroupReference()
	})
}

func accessGroupReference() config.Reference {
	return config.Reference{
		TerraformName: "alicloud_nas_access_group",
		Extractor:     `github.com/crossplane/upjet/pkg/resource.ExtractParamPath("access_group_name",true)`,
	}
}
