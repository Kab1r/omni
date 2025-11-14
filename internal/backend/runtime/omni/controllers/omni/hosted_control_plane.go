// Copyright (c) 2025 Sidero Labs, Inc.
//
// Use of this source code is governed by the Business Source License
// included in the LICENSE file.

package omni

import (
	"context"
	"fmt"

	"github.com/cosi-project/runtime/pkg/controller"
	"github.com/cosi-project/runtime/pkg/controller/generic/qtransform"
	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/siderolabs/gen/xerrors"
	"go.uber.org/zap"

	"github.com/siderolabs/omni/client/pkg/omni/resources"
	"github.com/siderolabs/omni/client/pkg/omni/resources/omni"
)

// HostedControlPlaneController manages HostedControlPlane resources for clusters configured with hosted control planes.
//
// This controller watches Cluster resources and creates/manages HostedControlPlane resources
// when a cluster is configured to use a hosted control plane.
type HostedControlPlaneController = qtransform.QController[*omni.Cluster, *omni.HostedControlPlane]

// NewHostedControlPlaneController initializes HostedControlPlaneController.
func NewHostedControlPlaneController() *HostedControlPlaneController {
	return qtransform.NewQController(
		qtransform.Settings[*omni.Cluster, *omni.HostedControlPlane]{
			Name: "HostedControlPlaneController",
			MapMetadataFunc: func(cluster *omni.Cluster) *omni.HostedControlPlane {
				return omni.NewHostedControlPlane(resources.DefaultNamespace, cluster.Metadata().ID())
			},
			UnmapMetadataFunc: func(hcp *omni.HostedControlPlane) *omni.Cluster {
				return omni.NewCluster(resources.DefaultNamespace, hcp.Metadata().ID())
			},
			TransformFunc: func(ctx context.Context, r controller.Reader, logger *zap.Logger, cluster *omni.Cluster, hcp *omni.HostedControlPlane) error {
				// Check if the cluster has hosted control plane feature enabled
				hostedCPConfig := cluster.TypedSpec().Value.GetFeatures().GetHostedControlPlane()
				if hostedCPConfig == nil || hostedCPConfig.ManagementClusterId == "" {
					// No hosted control plane configured, destroy the resource if it exists
					return xerrors.NewTaggedf[qtransform.DestroyOutputTag]("cluster %q does not have hosted control plane configured", cluster.Metadata().ID())
				}

				// Validate that the management cluster exists
				managementCluster, err := safe.ReaderGetByID[*omni.Cluster](ctx, r, hostedCPConfig.ManagementClusterId)
				if err != nil {
					if state.IsNotFoundError(err) {
						return fmt.Errorf("management cluster %q not found", hostedCPConfig.ManagementClusterId)
					}

					return fmt.Errorf("error getting management cluster: %w", err)
				}

				// Validate that the management cluster is ready
				managementClusterStatus, err := safe.ReaderGetByID[*omni.ClusterStatus](ctx, r, hostedCPConfig.ManagementClusterId)
				if err != nil && !state.IsNotFoundError(err) {
					return fmt.Errorf("error getting management cluster status: %w", err)
				}

				if managementClusterStatus == nil || !managementClusterStatus.TypedSpec().Value.Ready {
					return fmt.Errorf("management cluster %q is not ready", hostedCPConfig.ManagementClusterId)
				}

				// Update the HostedControlPlane resource
				hcp.TypedSpec().Value.WorkloadClusterId = cluster.Metadata().ID()
				hcp.TypedSpec().Value.ManagementClusterId = hostedCPConfig.ManagementClusterId
				hcp.TypedSpec().Value.TalosVersion = cluster.TypedSpec().Value.TalosVersion
				hcp.TypedSpec().Value.KubernetesVersion = cluster.TypedSpec().Value.KubernetesVersion

				// Default to 3 replicas if not specified
				if hcp.TypedSpec().Value.Replicas == 0 {
					hcp.TypedSpec().Value.Replicas = 3
				}

				logger.Info("managing hosted control plane",
					zap.String("workload_cluster", cluster.Metadata().ID()),
					zap.String("management_cluster", managementCluster.Metadata().ID()),
					zap.Uint32("replicas", hcp.TypedSpec().Value.Replicas),
				)

				return nil
			},
		},
		qtransform.WithExtraMappedInput(
			// Reconcile when the management cluster status changes
			func(ctx context.Context, logger *zap.Logger, r controller.QRuntime, clusterStatus *omni.ClusterStatus) ([]resource.Pointer, error) {
				// Find all clusters that use this cluster as their management cluster
				clusters, err := safe.ReaderListAll[*omni.Cluster](ctx, r)
				if err != nil {
					return nil, fmt.Errorf("error listing clusters: %w", err)
				}

				var pointers []resource.Pointer

				for iter := range clusters.All() {
					hostedCPConfig := iter.TypedSpec().Value.GetFeatures().GetHostedControlPlane()
					if hostedCPConfig != nil && hostedCPConfig.ManagementClusterId == clusterStatus.Metadata().ID() {
						pointers = append(pointers, omni.NewCluster(resources.DefaultNamespace, iter.Metadata().ID()).Metadata())
					}
				}

				return pointers, nil
			},
		),
	)
}
