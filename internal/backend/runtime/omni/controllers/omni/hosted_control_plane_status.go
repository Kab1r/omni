// Copyright (c) 2025 Sidero Labs, Inc.
//
// Use of this source code is governed by the Business Source License
// included in the LICENSE file.

package omni

import (
	"context"

	"github.com/cosi-project/runtime/pkg/controller"
	"github.com/cosi-project/runtime/pkg/controller/generic/qtransform"
	"github.com/siderolabs/gen/xerrors"
	"go.uber.org/zap"

	"github.com/siderolabs/omni/client/api/omni/specs"
	"github.com/siderolabs/omni/client/pkg/omni/resources"
	"github.com/siderolabs/omni/client/pkg/omni/resources/omni"
)

// HostedControlPlaneStatusController manages HostedControlPlaneStatus resources.
//
// This controller watches HostedControlPlane resources and creates/updates their status.
// In a full implementation, this would monitor the actual control plane pods/resources
// running in the management cluster and report their health and readiness.
type HostedControlPlaneStatusController = qtransform.QController[*omni.HostedControlPlane, *omni.HostedControlPlaneStatus]

// NewHostedControlPlaneStatusController initializes HostedControlPlaneStatusController.
func NewHostedControlPlaneStatusController() *HostedControlPlaneStatusController {
	return qtransform.NewQController(
		qtransform.Settings[*omni.HostedControlPlane, *omni.HostedControlPlaneStatus]{
			Name: "HostedControlPlaneStatusController",
			MapMetadataFunc: func(hcp *omni.HostedControlPlane) *omni.HostedControlPlaneStatus {
				return omni.NewHostedControlPlaneStatus(resources.DefaultNamespace, hcp.Metadata().ID())
			},
			UnmapMetadataFunc: func(status *omni.HostedControlPlaneStatus) *omni.HostedControlPlane {
				return omni.NewHostedControlPlane(resources.DefaultNamespace, status.Metadata().ID())
			},
			TransformFunc: func(ctx context.Context, r controller.Reader, logger *zap.Logger, hcp *omni.HostedControlPlane, status *omni.HostedControlPlaneStatus) error {
				// Check if the HostedControlPlane is being torn down
				if hcp.Metadata().Phase() == resource.PhaseTearingDown {
					return xerrors.NewTaggedf[qtransform.DestroyOutputTag]("hosted control plane is being torn down")
				}

				// In a full implementation, this would:
				// 1. Query the management cluster for the hosted control plane pods/resources
				// 2. Check their health and readiness
				// 3. Get the API server endpoint
				// 4. Update the status accordingly
				//
				// For now, we'll set a basic status indicating that the implementation
				// needs to be completed with actual Kamaji/hosted control plane integration

				// Set initial/pending status
				status.TypedSpec().Value.Phase = specs.HostedControlPlaneStatusSpec_PHASE_PENDING
				status.TypedSpec().Value.Ready = false
				status.TypedSpec().Value.Replicas = hcp.TypedSpec().Value.Replicas
				status.TypedSpec().Value.ReadyReplicas = 0
				status.TypedSpec().Value.Message = "Hosted control plane support requires Kamaji or similar integration to be configured in the management cluster"

				// TODO: Implement actual status checking logic:
				// - Connect to management cluster
				// - Check if Kamaji TenantControlPlane exists
				// - Monitor pod status
				// - Get API endpoint
				// - Update phase to PHASE_PROVISIONING, PHASE_READY, or PHASE_FAILED as appropriate

				logger.Debug("updated hosted control plane status",
					zap.String("workload_cluster", hcp.TypedSpec().Value.WorkloadClusterId),
					zap.String("management_cluster", hcp.TypedSpec().Value.ManagementClusterId),
					zap.String("phase", status.TypedSpec().Value.Phase.String()),
				)

				return nil
			},
		},
	)
}
