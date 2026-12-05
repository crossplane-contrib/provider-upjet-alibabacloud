/*
Copyright 2022 Upbound Inc.
*/

package config

import "github.com/crossplane/upjet/pkg/config"

// terraformPluginSDKExternalNameConfigs contains all external name
// configurations belonging to Terraform resources to be reconciled under the
// no-fork architecture for this provider.
var terraformPluginSDKExternalNameConfigs = map[string]config.ExternalName{
	// Import requires using a randomly generated ID from provider: nl-2e21sda

	// Ack
	"alicloud_cs_autoscaling_config":     config.IdentifierFromProvider,
	"alicloud_cs_edge_kubernetes":        config.IdentifierFromProvider,
	"alicloud_cs_kubernetes":             config.IdentifierFromProvider,
	"alicloud_cs_kubernetes_addon":       config.IdentifierFromProvider,
	"alicloud_cs_kubernetes_node_pool":   config.IdentifierFromProvider,
	"alicloud_cs_kubernetes_permissions": config.IdentifierFromProvider,
	"alicloud_cs_managed_kubernetes":     config.IdentifierFromProvider,
	"alicloud_cs_serverless_kubernetes":  config.IdentifierFromProvider,

	// Ack One
	"alicloud_ack_one_cluster":               config.IdentifierFromProvider,
	"alicloud_ack_one_membership_attachment": config.IdentifierFromProvider,

	// AliKafka
	"alicloud_alikafka_instance":                       config.IdentifierFromProvider,
	"alicloud_alikafka_topic":                          config.IdentifierFromProvider,
	"alicloud_alikafka_consumer_group":                 config.IdentifierFromProvider,
	"alicloud_alikafka_sasl_user":                      config.IdentifierFromProvider,
	"alicloud_alikafka_sasl_acl":                       config.IdentifierFromProvider,
	"alicloud_alikafka_instance_allowed_ip_attachment": config.IdentifierFromProvider,
	"alicloud_alikafka_scheduled_scaling_rule":         config.IdentifierFromProvider,

	// ALB
	"alicloud_alb_acl":                                        config.IdentifierFromProvider,
	"alicloud_alb_acl_entry_attachment":                       config.IdentifierFromProvider,
	"alicloud_alb_ascript":                                    config.IdentifierFromProvider,
	"alicloud_alb_health_check_template":                      config.IdentifierFromProvider,
	"alicloud_alb_listener":                                   config.IdentifierFromProvider,
	"alicloud_alb_listener_acl_attachment":                    config.IdentifierFromProvider,
	"alicloud_alb_listener_additional_certificate_attachment": config.IdentifierFromProvider,
	"alicloud_alb_load_balancer":                              config.IdentifierFromProvider,
	// "alicloud_alb_load_balancer_access_log_config_attachment": config.IdentifierFromProvider,
	// "alicloud_alb_load_balancer_common_bandwidth_package_attachment": config.IdentifierFromProvider,
	"alicloud_alb_load_balancer_security_group_attachment": config.IdentifierFromProvider,
	"alicloud_alb_load_balancer_zone_shifted_attachment":   config.IdentifierFromProvider,
	"alicloud_alb_rule":            config.IdentifierFromProvider,
	"alicloud_alb_security_policy": config.IdentifierFromProvider,
	"alicloud_alb_server_group":    config.IdentifierFromProvider,

	// ALIDNS
	// "alicloud_alidns_access_strategy":   config.IdentifierFromProvider,
	"alicloud_alidns_address_pool":      config.IdentifierFromProvider,
	"alicloud_alidns_custom_line":       config.IdentifierFromProvider,
	"alicloud_alidns_domain":            config.IdentifierFromProvider,
	"alicloud_alidns_domain_attachment": config.IdentifierFromProvider,
	"alicloud_alidns_domain_group":      config.IdentifierFromProvider,
	"alicloud_alidns_gtm_instance":      config.IdentifierFromProvider,
	"alicloud_alidns_instance":          config.IdentifierFromProvider,
	"alicloud_alidns_monitor_config":    config.IdentifierFromProvider,
	"alicloud_alidns_record":            config.IdentifierFromProvider,

	// CDN
	"alicloud_cdn_domain_config": config.IdentifierFromProvider,
	"alicloud_cdn_domain_new":    config.IdentifierFromProvider,
	"alicloud_cdn_fc_trigger":    config.IdentifierFromProvider,

	// CloudMonitorService
	"alicloud_cms_alarm_contact_group": config.IdentifierFromProvider,

	// CR - Container Registry
	"alicloud_cr_chain":                       config.IdentifierFromProvider,
	"alicloud_cr_chart_namespace":             config.IdentifierFromProvider,
	"alicloud_cr_chart_repository":            config.IdentifierFromProvider,
	"alicloud_cr_ee_instance":                 config.IdentifierFromProvider,
	"alicloud_cr_ee_namespace":                config.IdentifierFromProvider,
	"alicloud_cr_ee_repo":                     config.IdentifierFromProvider,
	"alicloud_cr_ee_sync_rule":                config.IdentifierFromProvider,
	"alicloud_cr_endpoint_acl_policy":         config.IdentifierFromProvider,
	"alicloud_cr_namespace":                   config.IdentifierFromProvider,
	"alicloud_cr_repo":                        config.IdentifierFromProvider,
	"alicloud_cr_scan_rule":                   config.IdentifierFromProvider,
	"alicloud_cr_storage_domain_routing_rule": config.IdentifierFromProvider,
	"alicloud_cr_vpc_endpoint_linked_vpc":     config.IdentifierFromProvider,

	// ECS
	"alicloud_auto_provisioning_group":             config.IdentifierFromProvider,
	"alicloud_ecs_activation":                      config.IdentifierFromProvider,
	"alicloud_ecs_auto_snapshot_policy":            config.IdentifierFromProvider,
	"alicloud_ecs_auto_snapshot_policy_attachment": config.IdentifierFromProvider,
	"alicloud_ecs_capacity_reservation":            config.IdentifierFromProvider,
	"alicloud_ecs_command":                         config.IdentifierFromProvider,
	"alicloud_ecs_dedicated_host":                  config.IdentifierFromProvider,
	"alicloud_ecs_dedicated_host_cluster":          config.IdentifierFromProvider,
	"alicloud_ecs_deployment_set":                  config.IdentifierFromProvider,
	"alicloud_ecs_disk":                            config.IdentifierFromProvider,
	"alicloud_ecs_disk_attachment":                 config.IdentifierFromProvider,
	"alicloud_ecs_elasticity_assurance":            config.IdentifierFromProvider,
	"alicloud_ecs_hpc_cluster":                     config.IdentifierFromProvider,
	"alicloud_ecs_image_component":                 config.IdentifierFromProvider,
	"alicloud_ecs_image_pipeline":                  config.IdentifierFromProvider,
	"alicloud_ecs_image_pipeline_execution":        config.IdentifierFromProvider,
	"alicloud_ecs_instance_set":                    config.IdentifierFromProvider,
	"alicloud_ecs_invocation":                      config.IdentifierFromProvider,
	"alicloud_ecs_key_pair":                        config.IdentifierFromProvider,
	"alicloud_ecs_key_pair_attachment":             config.IdentifierFromProvider,
	"alicloud_ecs_launch_template":                 config.IdentifierFromProvider,
	"alicloud_ecs_network_interface":               config.IdentifierFromProvider,
	"alicloud_ecs_network_interface_attachment":    config.IdentifierFromProvider,
	"alicloud_ecs_network_interface_permission":    config.IdentifierFromProvider,
	"alicloud_ecs_prefix_list":                     config.IdentifierFromProvider,
	"alicloud_ecs_session_manager_status":          config.IdentifierFromProvider,
	"alicloud_ecs_snapshot":                        config.IdentifierFromProvider,
	"alicloud_ecs_snapshot_group":                  config.IdentifierFromProvider,
	"alicloud_ecs_storage_capacity_unit":           config.IdentifierFromProvider,
	"alicloud_image":                               config.IdentifierFromProvider,
	"alicloud_image_copy":                          config.IdentifierFromProvider,
	"alicloud_image_export":                        config.IdentifierFromProvider,
	"alicloud_image_import":                        config.IdentifierFromProvider,
	"alicloud_image_share_permission":              config.IdentifierFromProvider,
	"alicloud_instance":                            config.IdentifierFromProvider,
	//	"alicloud_ram_role_attachment":                 config.IdentifierFromProvider,
	"alicloud_reserved_instance":   config.IdentifierFromProvider,
	"alicloud_security_group":      config.IdentifierFromProvider,
	"alicloud_security_group_rule": config.IdentifierFromProvider,

	// FCV3
	"alicloud_fcv3_alias":               config.IdentifierFromProvider,
	"alicloud_fcv3_async_invoke_config": config.IdentifierFromProvider,
	"alicloud_fcv3_concurrency_config":  config.IdentifierFromProvider,
	"alicloud_fcv3_custom_domain":       config.IdentifierFromProvider,
	"alicloud_fcv3_function":            config.IdentifierFromProvider,
	"alicloud_fcv3_function_version":    config.IdentifierFromProvider,
	"alicloud_fcv3_layer_version":       config.IdentifierFromProvider,
	"alicloud_fcv3_provision_config":    config.IdentifierFromProvider,
	"alicloud_fcv3_trigger":             config.IdentifierFromProvider,
	"alicloud_fcv3_vpc_binding":         config.IdentifierFromProvider,

	// KMS
	"alicloud_kms_alias":    config.IdentifierFromProvider,
	"alicloud_kms_instance": config.IdentifierFromProvider,
	"alicloud_kms_key":      config.IdentifierFromProvider,
	"alicloud_kms_secret":   config.IdentifierFromProvider,

	// MessageService
	"alicloud_message_service_endpoint":     config.IdentifierFromProvider,
	"alicloud_message_service_endpoint_acl": config.IdentifierFromProvider,
	"alicloud_message_service_queue":        config.IdentifierFromProvider,
	"alicloud_message_service_subscription": config.IdentifierFromProvider,
	"alicloud_message_service_topic":        config.IdentifierFromProvider,

	// NAS. The SDK supplies Terraform IDs, including composite IDs.
	"alicloud_nas_access_group": config.IdentifierFromProvider,
	"alicloud_nas_access_rule":  config.IdentifierFromProvider,
	"alicloud_nas_file_system":  config.IdentifierFromProvider,
	"alicloud_nas_mount_target": config.IdentifierFromProvider,

	// OOS
	"alicloud_oos_template":               config.IdentifierFromProvider,
	"alicloud_oos_parameter":              config.IdentifierFromProvider,
	"alicloud_oos_application":            config.IdentifierFromProvider,
	"alicloud_oos_application_group":      config.IdentifierFromProvider,
	"alicloud_oos_default_patch_baseline": config.IdentifierFromProvider,
	"alicloud_oos_execution":              config.IdentifierFromProvider,
	"alicloud_oos_patch_baseline":         config.IdentifierFromProvider,
	"alicloud_oos_secret_parameter":       config.IdentifierFromProvider,
	"alicloud_oos_service_setting":        config.IdentifierFromProvider,
	"alicloud_oos_state_configuration":    config.IdentifierFromProvider,

	// NLB - Network Load Balancer
	"alicloud_nlb_load_balancer": config.IdentifierFromProvider,

	// OSS
	"alicloud_oss_access_point":                      config.IdentifierFromProvider,
	"alicloud_oss_account_public_access_block":       config.IdentifierFromProvider,
	"alicloud_oss_bucket":                            config.IdentifierFromProvider,
	"alicloud_oss_bucket_access_monitor":             config.IdentifierFromProvider,
	"alicloud_oss_bucket_acl":                        config.IdentifierFromProvider,
	"alicloud_oss_bucket_cname":                      config.IdentifierFromProvider,
	"alicloud_oss_bucket_cname_token":                config.IdentifierFromProvider,
	"alicloud_oss_bucket_cors":                       config.IdentifierFromProvider,
	"alicloud_oss_bucket_data_redundancy_transition": config.IdentifierFromProvider,
	"alicloud_oss_bucket_https_config":               config.IdentifierFromProvider,
	"alicloud_oss_bucket_logging":                    config.IdentifierFromProvider,
	"alicloud_oss_bucket_meta_query":                 config.IdentifierFromProvider,
	"alicloud_oss_bucket_object":                     config.IdentifierFromProvider,
	"alicloud_oss_bucket_policy":                     config.IdentifierFromProvider,
	"alicloud_oss_bucket_public_access_block":        config.IdentifierFromProvider,
	"alicloud_oss_bucket_referer":                    config.IdentifierFromProvider,
	"alicloud_oss_bucket_replication":                config.IdentifierFromProvider,
	"alicloud_oss_bucket_request_payment":            config.IdentifierFromProvider,
	"alicloud_oss_bucket_server_side_encryption":     config.IdentifierFromProvider,
	"alicloud_oss_bucket_style":                      config.IdentifierFromProvider,
	"alicloud_oss_bucket_transfer_acceleration":      config.IdentifierFromProvider,
	"alicloud_oss_bucket_user_defined_log_fields":    config.IdentifierFromProvider,
	"alicloud_oss_bucket_versioning":                 config.IdentifierFromProvider,
	"alicloud_oss_bucket_website":                    config.IdentifierFromProvider,
	"alicloud_oss_bucket_worm":                       config.IdentifierFromProvider,

	// PolarDB
	"alicloud_polardb_account":                 config.IdentifierFromProvider,
	"alicloud_polardb_account_privilege":       config.IdentifierFromProvider,
	"alicloud_polardb_backup_policy":           config.IdentifierFromProvider,
	"alicloud_polardb_cluster":                 config.IdentifierFromProvider,
	"alicloud_polardb_cluster_endpoint":        config.IdentifierFromProvider,
	"alicloud_polardb_database":                config.IdentifierFromProvider,
	"alicloud_polardb_endpoint":                config.IdentifierFromProvider,
	"alicloud_polardb_endpoint_address":        config.IdentifierFromProvider,
	"alicloud_polardb_global_database_network": config.IdentifierFromProvider,
	"alicloud_polardb_parameter_group":         config.IdentifierFromProvider,
	"alicloud_polardb_primary_endpoint":        config.IdentifierFromProvider,

	// PrivateLink
	"alicloud_privatelink_vpc_endpoint":                  config.IdentifierFromProvider,
	"alicloud_privatelink_vpc_endpoint_connection":       config.IdentifierFromProvider,
	"alicloud_privatelink_vpc_endpoint_service":          config.IdentifierFromProvider,
	"alicloud_privatelink_vpc_endpoint_service_resource": config.IdentifierFromProvider,
	"alicloud_privatelink_vpc_endpoint_service_user":     config.IdentifierFromProvider,
	"alicloud_privatelink_vpc_endpoint_zone":             config.IdentifierFromProvider,

	// PVTZ (Private Zone)
	"alicloud_pvtz_endpoint":               config.IdentifierFromProvider,
	"alicloud_pvtz_rule":                   config.IdentifierFromProvider,
	"alicloud_pvtz_rule_attachment":        config.IdentifierFromProvider,
	"alicloud_pvtz_user_vpc_authorization": config.IdentifierFromProvider,
	"alicloud_pvtz_zone":                   config.IdentifierFromProvider,
	"alicloud_pvtz_zone_attachment":        config.IdentifierFromProvider,
	"alicloud_pvtz_zone_record":            config.IdentifierFromProvider,

	// Quotas
	"alicloud_quotas_quota_alarm":           config.IdentifierFromProvider,
	"alicloud_quotas_quota_application":     config.IdentifierFromProvider,
	"alicloud_quotas_template_applications": config.IdentifierFromProvider,
	"alicloud_quotas_template_quota":        config.IdentifierFromProvider,
	"alicloud_quotas_template_service":      config.IdentifierFromProvider,

	// RAM
	"alicloud_ram_access_key":              config.IdentifierFromProvider,
	"alicloud_ram_account_alias":           config.IdentifierFromProvider,
	"alicloud_ram_account_password_policy": config.IdentifierFromProvider,
	"alicloud_ram_group":                   config.IdentifierFromProvider,
	"alicloud_ram_group_membership":        config.IdentifierFromProvider,
	"alicloud_ram_group_policy_attachment": config.IdentifierFromProvider,
	"alicloud_ram_login_profile":           config.IdentifierFromProvider,
	"alicloud_ram_password_policy":         config.IdentifierFromProvider,
	"alicloud_ram_policy":                  config.IdentifierFromProvider,
	"alicloud_ram_role":                    config.IdentifierFromProvider,
	"alicloud_ram_role_policy_attachment":  config.IdentifierFromProvider,
	"alicloud_ram_saml_provider":           config.IdentifierFromProvider,
	"alicloud_ram_security_preference":     config.IdentifierFromProvider,
	"alicloud_ram_user":                    config.IdentifierFromProvider,
	"alicloud_ram_user_group_attachment":   config.IdentifierFromProvider,
	"alicloud_ram_user_policy_attachment":  config.IdentifierFromProvider,

	// SSL Certificates Service
	"alicloud_ssl_certificates_service_certificate": config.IdentifierFromProvider,
	// RDS
	"alicloud_db_backup_policy":                   config.IdentifierFromProvider,
	"alicloud_db_account_privilege":               config.IdentifierFromProvider,
	"alicloud_db_connection":                      config.IdentifierFromProvider,
	"alicloud_db_database":                        config.IdentifierFromProvider,
	"alicloud_db_instance":                        config.IdentifierFromProvider,
	"alicloud_db_read_write_splitting_connection": config.IdentifierFromProvider,
	"alicloud_db_readonly_instance":               config.IdentifierFromProvider,
	"alicloud_rds_account":                        config.IdentifierFromProvider,
	"alicloud_rds_backup":                         config.IdentifierFromProvider,
	"alicloud_rds_db_instance_endpoint":           config.IdentifierFromProvider,
	"alicloud_rds_db_instance_endpoint_address":   config.IdentifierFromProvider,
	"alicloud_rds_db_node":                        config.IdentifierFromProvider,
	"alicloud_rds_db_proxy":                       config.IdentifierFromProvider,
	"alicloud_rds_db_proxy_public":                config.IdentifierFromProvider,
	"alicloud_rds_instance_cross_backup_policy":   config.IdentifierFromProvider,
	"alicloud_rds_parameter_group":                config.IdentifierFromProvider,
	"alicloud_rds_service_linked_role":            config.IdentifierFromProvider,
	"alicloud_rds_whitelist_template":             config.IdentifierFromProvider,

	// SLB
	"alicloud_slb_acl":           config.IdentifierFromProvider,
	"alicloud_slb_load_balancer": config.IdentifierFromProvider,
	"alicloud_slb_listener":      config.IdentifierFromProvider,

	// SLS - Simple Log Service
	"alicloud_log_project":        config.IdentifierFromProvider,
	"alicloud_log_store":          config.IdentifierFromProvider,
	"alicloud_log_store_index":    config.IdentifierFromProvider,
	"alicloud_log_machine_group":  config.IdentifierFromProvider,
	"alicloud_logtail_config":     config.IdentifierFromProvider,
	"alicloud_logtail_attachment": config.IdentifierFromProvider,

	// Tair
	"alicloud_kvstore_account":          config.IdentifierFromProvider,
	"alicloud_kvstore_audit_log_config": config.IdentifierFromProvider,
	"alicloud_kvstore_connection":       config.IdentifierFromProvider,
	"alicloud_kvstore_instance":         config.IdentifierFromProvider,
	"alicloud_redis_tair_instance":      config.IdentifierFromProvider,

	// VPC
	"alicloud_route_table": config.IdentifierFromProvider,
	"alicloud_vpc":         config.IdentifierFromProvider,
	"alicloud_vswitch":     config.IdentifierFromProvider,
}

// CLIReconciledExternalNameConfigs contains all external name configurations
// belonging to Terraform resources to be reconciled under the CLI-based
// architecture. It is empty: every configured resource is reconciled with the
// Terraform plugin SDK. It is kept so that a resource can be moved back to
// CLI-based reconciliation individually if one turns out to misbehave.
var CLIReconciledExternalNameConfigs = map[string]config.ExternalName{}

// ResourceConfigurator applies all external name configs listed in the tables
// terraformPluginSDKExternalNameConfigs and CLIReconciledExternalNameConfigs.
//
// NOTE: Deliberately does not touch r.Version. The upstream no-fork migration
// guide sets it to v1beta1, but this provider's resources are served at
// v1alpha1 and promoting them is an API change independent of the switch to
// no-fork. Promote the API versions in their own change.
func ResourceConfigurator() config.ResourceOption {
	return func(r *config.Resource) {
		// if configured for both the no-fork and the CLI based architectures,
		// no-fork configuration prevails
		e, configured := terraformPluginSDKExternalNameConfigs[r.Name]
		if !configured {
			e, configured = CLIReconciledExternalNameConfigs[r.Name]
		}
		if !configured {
			return
		}
		r.ExternalName = e
	}
}

// resourceList returns the list of resource names of the given external name
// configuration table. The returned names are regular expressions anchored
// with "$" so that they match the exact resource name.
func resourceList(t map[string]config.ExternalName) []string {
	l := make([]string, len(t))
	i := 0
	for name := range t {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
