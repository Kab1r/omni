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

// NewHostedControlPlaneStatus creates new HostedControlPlaneStatus resource.
func NewHostedControlPlaneStatus(ns string, id resource.ID) *HostedControlPlaneStatus {
	return typed.NewResource[HostedControlPlaneStatusSpec, HostedControlPlaneStatusExtension](
		resource.NewMetadata(ns, HostedControlPlaneStatusType, id, resource.VersionUndefined),
		protobuf.NewResourceSpec(&specs.HostedControlPlaneStatusSpec{}),
	)
}

const (
	// HostedControlPlaneStatusType is the type of the HostedControlPlaneStatus resource.
	// tsgen:HostedControlPlaneStatusType
	HostedControlPlaneStatusType = resource.Type("HostedControlPlaneStatuses.omni.sidero.dev")
)

// HostedControlPlaneStatus describes the status of a hosted control plane.
type HostedControlPlaneStatus = typed.Resource[HostedControlPlaneStatusSpec, HostedControlPlaneStatusExtension]

// HostedControlPlaneStatusSpec wraps specs.HostedControlPlaneStatusSpec.
type HostedControlPlaneStatusSpec = protobuf.ResourceSpec[specs.HostedControlPlaneStatusSpec, *specs.HostedControlPlaneStatusSpec]

// HostedControlPlaneStatusExtension provides auxiliary methods for HostedControlPlaneStatus resource.
type HostedControlPlaneStatusExtension struct{}

// ResourceDefinition implements [typed.Extension] interface.
func (HostedControlPlaneStatusExtension) ResourceDefinition() meta.ResourceDefinitionSpec {
	return meta.ResourceDefinitionSpec{
		Type:             HostedControlPlaneStatusType,
		Aliases:          []resource.Type{},
		DefaultNamespace: resources.DefaultNamespace,
		PrintColumns: []meta.PrintColumn{
			{
				Name:     "Phase",
				JSONPath: "{.phase}",
			},
			{
				Name:     "Ready",
				JSONPath: "{.ready}",
			},
			{
				Name:     "Endpoint",
				JSONPath: "{.endpoint}",
			},
			{
				Name:     "Replicas",
				JSONPath: "{.readyreplicas}/{.replicas}",
			},
		},
	}
}
