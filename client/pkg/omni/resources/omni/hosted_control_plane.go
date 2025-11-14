// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package omni

import (
	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/resource/meta"
	"github.com/cosi-project/runtime/pkg/resource/protobuf"
	"github.com/cosi-project/runtime/pkg/resource/typed"

	"github.com/siderolabs/omni/client/api/omni/specs"
	"github.com/siderolabs/omni/client/pkg/omni/resources"
)

// NewHostedControlPlane creates new HostedControlPlane resource.
func NewHostedControlPlane(ns string, id resource.ID) *HostedControlPlane {
	return typed.NewResource[HostedControlPlaneSpec, HostedControlPlaneExtension](
		resource.NewMetadata(ns, HostedControlPlaneType, id, resource.VersionUndefined),
		protobuf.NewResourceSpec(&specs.HostedControlPlaneSpec{}),
	)
}

const (
	// HostedControlPlaneType is the type of the HostedControlPlane resource.
	// tsgen:HostedControlPlaneType
	HostedControlPlaneType = resource.Type("HostedControlPlanes.omni.sidero.dev")
)

// HostedControlPlane describes a control plane running in a management cluster.
type HostedControlPlane = typed.Resource[HostedControlPlaneSpec, HostedControlPlaneExtension]

// HostedControlPlaneSpec wraps specs.HostedControlPlaneSpec.
type HostedControlPlaneSpec = protobuf.ResourceSpec[specs.HostedControlPlaneSpec, *specs.HostedControlPlaneSpec]

// HostedControlPlaneExtension provides auxiliary methods for HostedControlPlane resource.
type HostedControlPlaneExtension struct{}

// ResourceDefinition implements [typed.Extension] interface.
func (HostedControlPlaneExtension) ResourceDefinition() meta.ResourceDefinitionSpec {
	return meta.ResourceDefinitionSpec{
		Type:             HostedControlPlaneType,
		Aliases:          []resource.Type{},
		DefaultNamespace: resources.DefaultNamespace,
		PrintColumns: []meta.PrintColumn{
			{
				Name:     "Management Cluster",
				JSONPath: "{.managementclusterid}",
			},
			{
				Name:     "Workload Cluster",
				JSONPath: "{.workloadclusterid}",
			},
			{
				Name:     "Replicas",
				JSONPath: "{.replicas}",
			},
		},
	}
}
