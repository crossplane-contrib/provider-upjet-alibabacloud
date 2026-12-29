// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/pkg/controller"

	accessgroup "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/accessgroup"
	accessrule "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/accessrule"
	filesystem "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/filesystem"
	mounttarget "github.com/crossplane-contrib/provider-alibabacloud/internal/controller/nas/mounttarget"
)

// Setup_nas creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup_nas(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		accessgroup.Setup,
		accessrule.Setup,
		filesystem.Setup,
		mounttarget.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
