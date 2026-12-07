// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/pkg/controller"

	autoscalingconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/autoscalingconfig"
	edgekubernetes "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/edgekubernetes"
	kubernetes "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/kubernetes"
	kubernetesaddon "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/kubernetesaddon"
	kubernetesnodepool "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/kubernetesnodepool"
	kubernetespermissions "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/kubernetespermissions"
	managedkubernetes "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/managedkubernetes"
	serverlesskubernetes "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ack/serverlesskubernetes"
	cluster "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ackone/cluster"
	membershipattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ackone/membershipattachment"
	acl "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/acl"
	aclentryattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/aclentryattachment"
	ascript "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/ascript"
	healthchecktemplate "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/healthchecktemplate"
	listener "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/listener"
	listeneraclattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/listeneraclattachment"
	listeneradditionalcertificateattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/listeneradditionalcertificateattachment"
	loadbalancer "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/loadbalancer"
	loadbalancersecuritygroupattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/loadbalancersecuritygroupattachment"
	loadbalancerzoneshiftedattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/loadbalancerzoneshiftedattachment"
	rule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/rule"
	securitypolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/securitypolicy"
	servergroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alb/servergroup"
	addresspool "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/addresspool"
	customline "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/customline"
	domain "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/domain"
	domainattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/domainattachment"
	domaingroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/domaingroup"
	gtminstance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/gtminstance"
	instance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/instance"
	monitorconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/monitorconfig"
	record "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alidns/record"
	consumergroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/consumergroup"
	instancealikafka "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/instance"
	instanceallowedipattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/instanceallowedipattachment"
	saslacl "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/saslacl"
	sasluser "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/sasluser"
	scheduledscalingrule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/scheduledscalingrule"
	topic "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/alikafka/topic"
	domaincdn "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cdn/domain"
	domainconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cdn/domainconfig"
	fctrigger "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cdn/fctrigger"
	alarmcontactgroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cloudmonitorservice/alarmcontactgroup"
	chain "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/chain"
	chartnamespace "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/chartnamespace"
	chartrepository "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/chartrepository"
	eeinstance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/eeinstance"
	eenamespace "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/eenamespace"
	eerepo "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/eerepo"
	eesyncrule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/eesyncrule"
	endpointaclpolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/endpointaclpolicy"
	registrynamespace "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/registrynamespace"
	repo "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/repo"
	scanrule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/scanrule"
	storagedomainroutingrule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/storagedomainroutingrule"
	vpcendpointlinkedvpc "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/cr/vpcendpointlinkedvpc"
	activation "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/activation"
	autoprovisioninggroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/autoprovisioninggroup"
	autosnapshotpolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/autosnapshotpolicy"
	autosnapshotpolicyattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/autosnapshotpolicyattachment"
	capacityreservation "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/capacityreservation"
	command "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/command"
	dedicatedhost "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/dedicatedhost"
	dedicatedhostcluster "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/dedicatedhostcluster"
	deploymentset "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/deploymentset"
	disk "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/disk"
	diskattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/diskattachment"
	elasticityassurance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/elasticityassurance"
	hpccluster "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/hpccluster"
	image "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/image"
	imagecomponent "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imagecomponent"
	imagecopy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imagecopy"
	imageexport "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imageexport"
	imageimport "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imageimport"
	imagepipeline "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imagepipeline"
	imagepipelineexecution "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imagepipelineexecution"
	imagesharepermission "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/imagesharepermission"
	instanceecs "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/instance"
	instanceset "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/instanceset"
	invocation "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/invocation"
	keypair "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/keypair"
	keypairattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/keypairattachment"
	launchtemplate "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/launchtemplate"
	networkinterface "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/networkinterface"
	networkinterfaceattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/networkinterfaceattachment"
	networkinterfacepermission "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/networkinterfacepermission"
	prefixlist "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/prefixlist"
	reservedinstance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/reservedinstance"
	securitygroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/securitygroup"
	securitygrouprule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/securitygrouprule"
	sessionmanagerstatus "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/sessionmanagerstatus"
	snapshot "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/snapshot"
	snapshotgroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/snapshotgroup"
	storagecapacityunit "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ecs/storagecapacityunit"
	alias "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/alias"
	asyncinvokeconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/asyncinvokeconfig"
	concurrencyconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/concurrencyconfig"
	customdomain "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/customdomain"
	function "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/function"
	functionversion "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/functionversion"
	layerversion "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/layerversion"
	provisionconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/provisionconfig"
	trigger "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/trigger"
	vpcbinding "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/fcv3/vpcbinding"
	aliaskms "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/kms/alias"
	instancekms "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/kms/instance"
	key "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/kms/key"
	secret "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/kms/secret"
	endpoint "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/messageservice/endpoint"
	endpointacl "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/messageservice/endpointacl"
	queue "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/messageservice/queue"
	subscription "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/messageservice/subscription"
	topicmessageservice "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/messageservice/topic"
	accessgroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/accessgroup"
	accessrule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/accessrule"
	filesystem "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/filesystem"
	mounttarget "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/mounttarget"
	loadbalancernlb "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nlb/loadbalancer"
	application "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/application"
	applicationgroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/applicationgroup"
	defaultpatchbaseline "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/defaultpatchbaseline"
	execution "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/execution"
	parameter "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/parameter"
	patchbaseline "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/patchbaseline"
	secretparameter "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/secretparameter"
	servicesetting "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/servicesetting"
	stateconfiguration "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/stateconfiguration"
	template "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oos/template"
	accesspoint "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/accesspoint"
	accountpublicaccessblock "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/accountpublicaccessblock"
	bucket "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucket"
	bucketaccessmonitor "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketaccessmonitor"
	bucketacl "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketacl"
	bucketcname "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketcname"
	bucketcnametoken "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketcnametoken"
	bucketcors "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketcors"
	bucketdataredundancytransition "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketdataredundancytransition"
	buckethttpsconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/buckethttpsconfig"
	bucketlogging "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketlogging"
	bucketmetaquery "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketmetaquery"
	bucketobject "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketobject"
	bucketpolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketpolicy"
	bucketpublicaccessblock "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketpublicaccessblock"
	bucketreferer "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketreferer"
	bucketreplication "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketreplication"
	bucketrequestpayment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketrequestpayment"
	bucketserversideencryption "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketserversideencryption"
	bucketstyle "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketstyle"
	buckettransferacceleration "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/buckettransferacceleration"
	bucketuserdefinedlogfields "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketuserdefinedlogfields"
	bucketversioning "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketversioning"
	bucketwebsite "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketwebsite"
	bucketworm "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/oss/bucketworm"
	account "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/account"
	accountprivilege "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/accountprivilege"
	backuppolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/backuppolicy"
	clusterpolardb "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/cluster"
	clusterendpoint "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/clusterendpoint"
	database "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/database"
	endpointpolardb "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/endpoint"
	endpointaddress "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/endpointaddress"
	globaldatabasenetwork "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/globaldatabasenetwork"
	parametergroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/parametergroup"
	primaryendpoint "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/polardb/primaryendpoint"
	vpcendpoint "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatelink/vpcendpoint"
	vpcendpointconnection "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatelink/vpcendpointconnection"
	vpcendpointservice "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatelink/vpcendpointservice"
	vpcendpointserviceresource "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatelink/vpcendpointserviceresource"
	vpcendpointserviceuser "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatelink/vpcendpointserviceuser"
	vpcendpointzone "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatelink/vpcendpointzone"
	endpointprivatezone "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/endpoint"
	ruleprivatezone "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/rule"
	ruleattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/ruleattachment"
	uservpcauthorization "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/uservpcauthorization"
	zone "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/zone"
	zoneattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/zoneattachment"
	zonerecord "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/privatezone/zonerecord"
	providerconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/providerconfig"
	quotaalarm "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/quotas/quotaalarm"
	quotaapplication "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/quotas/quotaapplication"
	templateapplications "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/quotas/templateapplications"
	templatequota "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/quotas/templatequota"
	templateservice "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/quotas/templateservice"
	accesskey "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/accesskey"
	accountalias "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/accountalias"
	accountpasswordpolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/accountpasswordpolicy"
	group "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/group"
	groupmembership "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/groupmembership"
	grouppolicyattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/grouppolicyattachment"
	loginprofile "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/loginprofile"
	passwordpolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/passwordpolicy"
	policy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/policy"
	role "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/role"
	rolepolicyattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/rolepolicyattachment"
	samlprovider "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/samlprovider"
	securitypreference "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/securitypreference"
	user "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/user"
	usergroupattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/usergroupattachment"
	userpolicyattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/ram/userpolicyattachment"
	accountrds "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/account"
	accountprivilegerds "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/accountprivilege"
	backup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/backup"
	backuppolicyrds "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/backuppolicy"
	connection "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/connection"
	databaserds "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/database"
	dbinstanceendpoint "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/dbinstanceendpoint"
	dbinstanceendpointaddress "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/dbinstanceendpointaddress"
	dbnode "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/dbnode"
	dbproxy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/dbproxy"
	dbproxypublic "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/dbproxypublic"
	instancerds "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/instance"
	instancecrossbackuppolicy "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/instancecrossbackuppolicy"
	parametergrouprds "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/parametergroup"
	readonlyinstance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/readonlyinstance"
	readwritesplittingconnection "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/readwritesplittingconnection"
	servicelinkedrole "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/servicelinkedrole"
	whitelisttemplate "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/rds/whitelisttemplate"
	aclslb "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/slb/acl"
	listenerslb "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/slb/listener"
	loadbalancerslb "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/slb/loadbalancer"
	logtailattachment "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sls/logtailattachment"
	logtailconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sls/logtailconfig"
	machinegroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sls/machinegroup"
	project "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sls/project"
	store "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sls/store"
	storeindex "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sls/storeindex"
	certificate "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/sslcertificatesservice/certificate"
	accounttair "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/tair/account"
	auditlogconfig "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/tair/auditlogconfig"
	connectiontair "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/tair/connection"
	instancetair "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/tair/instance"
	tairinstance "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/tair/tairinstance"
	routetable "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/vpc/routetable"
	vpc "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/vpc/vpc"
	vswitch "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/vpc/vswitch"
)

// Setup_monolith creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_monolith(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		autoscalingconfig.Setup,
		edgekubernetes.Setup,
		kubernetes.Setup,
		kubernetesaddon.Setup,
		kubernetesnodepool.Setup,
		kubernetespermissions.Setup,
		managedkubernetes.Setup,
		serverlesskubernetes.Setup,
		cluster.Setup,
		membershipattachment.Setup,
		acl.Setup,
		aclentryattachment.Setup,
		ascript.Setup,
		healthchecktemplate.Setup,
		listener.Setup,
		listeneraclattachment.Setup,
		listeneradditionalcertificateattachment.Setup,
		loadbalancer.Setup,
		loadbalancersecuritygroupattachment.Setup,
		loadbalancerzoneshiftedattachment.Setup,
		rule.Setup,
		securitypolicy.Setup,
		servergroup.Setup,
		addresspool.Setup,
		customline.Setup,
		domain.Setup,
		domainattachment.Setup,
		domaingroup.Setup,
		gtminstance.Setup,
		instance.Setup,
		monitorconfig.Setup,
		record.Setup,
		consumergroup.Setup,
		instancealikafka.Setup,
		instanceallowedipattachment.Setup,
		saslacl.Setup,
		sasluser.Setup,
		scheduledscalingrule.Setup,
		topic.Setup,
		domaincdn.Setup,
		domainconfig.Setup,
		fctrigger.Setup,
		alarmcontactgroup.Setup,
		chain.Setup,
		chartnamespace.Setup,
		chartrepository.Setup,
		eeinstance.Setup,
		eenamespace.Setup,
		eerepo.Setup,
		eesyncrule.Setup,
		endpointaclpolicy.Setup,
		registrynamespace.Setup,
		repo.Setup,
		scanrule.Setup,
		storagedomainroutingrule.Setup,
		vpcendpointlinkedvpc.Setup,
		activation.Setup,
		autoprovisioninggroup.Setup,
		autosnapshotpolicy.Setup,
		autosnapshotpolicyattachment.Setup,
		capacityreservation.Setup,
		command.Setup,
		dedicatedhost.Setup,
		dedicatedhostcluster.Setup,
		deploymentset.Setup,
		disk.Setup,
		diskattachment.Setup,
		elasticityassurance.Setup,
		hpccluster.Setup,
		image.Setup,
		imagecomponent.Setup,
		imagecopy.Setup,
		imageexport.Setup,
		imageimport.Setup,
		imagepipeline.Setup,
		imagepipelineexecution.Setup,
		imagesharepermission.Setup,
		instanceecs.Setup,
		instanceset.Setup,
		invocation.Setup,
		keypair.Setup,
		keypairattachment.Setup,
		launchtemplate.Setup,
		networkinterface.Setup,
		networkinterfaceattachment.Setup,
		networkinterfacepermission.Setup,
		prefixlist.Setup,
		reservedinstance.Setup,
		securitygroup.Setup,
		securitygrouprule.Setup,
		sessionmanagerstatus.Setup,
		snapshot.Setup,
		snapshotgroup.Setup,
		storagecapacityunit.Setup,
		alias.Setup,
		asyncinvokeconfig.Setup,
		concurrencyconfig.Setup,
		customdomain.Setup,
		function.Setup,
		functionversion.Setup,
		layerversion.Setup,
		provisionconfig.Setup,
		trigger.Setup,
		vpcbinding.Setup,
		aliaskms.Setup,
		instancekms.Setup,
		key.Setup,
		secret.Setup,
		endpoint.Setup,
		endpointacl.Setup,
		queue.Setup,
		subscription.Setup,
		topicmessageservice.Setup,
		accessgroup.Setup,
		accessrule.Setup,
		filesystem.Setup,
		mounttarget.Setup,
		loadbalancernlb.Setup,
		application.Setup,
		applicationgroup.Setup,
		defaultpatchbaseline.Setup,
		execution.Setup,
		parameter.Setup,
		patchbaseline.Setup,
		secretparameter.Setup,
		servicesetting.Setup,
		stateconfiguration.Setup,
		template.Setup,
		accesspoint.Setup,
		accountpublicaccessblock.Setup,
		bucket.Setup,
		bucketaccessmonitor.Setup,
		bucketacl.Setup,
		bucketcname.Setup,
		bucketcnametoken.Setup,
		bucketcors.Setup,
		bucketdataredundancytransition.Setup,
		buckethttpsconfig.Setup,
		bucketlogging.Setup,
		bucketmetaquery.Setup,
		bucketobject.Setup,
		bucketpolicy.Setup,
		bucketpublicaccessblock.Setup,
		bucketreferer.Setup,
		bucketreplication.Setup,
		bucketrequestpayment.Setup,
		bucketserversideencryption.Setup,
		bucketstyle.Setup,
		buckettransferacceleration.Setup,
		bucketuserdefinedlogfields.Setup,
		bucketversioning.Setup,
		bucketwebsite.Setup,
		bucketworm.Setup,
		account.Setup,
		accountprivilege.Setup,
		backuppolicy.Setup,
		clusterpolardb.Setup,
		clusterendpoint.Setup,
		database.Setup,
		endpointpolardb.Setup,
		endpointaddress.Setup,
		globaldatabasenetwork.Setup,
		parametergroup.Setup,
		primaryendpoint.Setup,
		vpcendpoint.Setup,
		vpcendpointconnection.Setup,
		vpcendpointservice.Setup,
		vpcendpointserviceresource.Setup,
		vpcendpointserviceuser.Setup,
		vpcendpointzone.Setup,
		endpointprivatezone.Setup,
		ruleprivatezone.Setup,
		ruleattachment.Setup,
		uservpcauthorization.Setup,
		zone.Setup,
		zoneattachment.Setup,
		zonerecord.Setup,
		providerconfig.Setup,
		quotaalarm.Setup,
		quotaapplication.Setup,
		templateapplications.Setup,
		templatequota.Setup,
		templateservice.Setup,
		accesskey.Setup,
		accountalias.Setup,
		accountpasswordpolicy.Setup,
		group.Setup,
		groupmembership.Setup,
		grouppolicyattachment.Setup,
		loginprofile.Setup,
		passwordpolicy.Setup,
		policy.Setup,
		role.Setup,
		rolepolicyattachment.Setup,
		samlprovider.Setup,
		securitypreference.Setup,
		user.Setup,
		usergroupattachment.Setup,
		userpolicyattachment.Setup,
		accountrds.Setup,
		accountprivilegerds.Setup,
		backup.Setup,
		backuppolicyrds.Setup,
		connection.Setup,
		databaserds.Setup,
		dbinstanceendpoint.Setup,
		dbinstanceendpointaddress.Setup,
		dbnode.Setup,
		dbproxy.Setup,
		dbproxypublic.Setup,
		instancerds.Setup,
		instancecrossbackuppolicy.Setup,
		parametergrouprds.Setup,
		readonlyinstance.Setup,
		readwritesplittingconnection.Setup,
		servicelinkedrole.Setup,
		whitelisttemplate.Setup,
		aclslb.Setup,
		listenerslb.Setup,
		loadbalancerslb.Setup,
		logtailattachment.Setup,
		logtailconfig.Setup,
		machinegroup.Setup,
		project.Setup,
		store.Setup,
		storeindex.Setup,
		certificate.Setup,
		accounttair.Setup,
		auditlogconfig.Setup,
		connectiontair.Setup,
		instancetair.Setup,
		tairinstance.Setup,
		routetable.Setup,
		vpc.Setup,
		vswitch.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
