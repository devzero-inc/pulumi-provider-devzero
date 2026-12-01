package resources

import (
	"context"
	"testing"

	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLifecycle_WorkloadOptimizationPolicy(t *testing.T) {
	withFakeServer(t)
	ctx := context.Background()
	r := &WorkloadOptimizationPolicy{}

	// --- Create ---
	createResp, err := r.Create(ctx, infer.CreateRequest[WorkloadOptimizationPolicyArgs]{
		Inputs: WorkloadOptimizationPolicyArgs{
			Name:        "test-wop",
			Description: strPtr("test description"),
			ClusterIds:  []string{"cluster-1"},
			ActionTriggers: []string{"schedule"},
			CooldownMinutes: intPtr(120),
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, createResp.ID)
	assert.Equal(t, "test-wop", createResp.Output.Name)
	assert.Equal(t, []string{"cluster-1"}, createResp.Output.ClusterIds)
	assert.Equal(t, intPtr(120), createResp.Output.CooldownMinutes)

	id := createResp.ID

	// --- Read ---
	readResp, err := r.Read(ctx, infer.ReadRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID:     id,
		Inputs: createResp.Output.WorkloadOptimizationPolicyArgs,
		State:  createResp.Output,
	})
	require.NoError(t, err)
	assert.Equal(t, id, readResp.ID)
	assert.Equal(t, "test-wop", readResp.State.Name)

	// --- Update ---
	updateResp, err := r.Update(ctx, infer.UpdateRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID: id,
		Inputs: WorkloadOptimizationPolicyArgs{
			Name:        "test-wop-updated",
			ClusterIds:  []string{"cluster-1", "cluster-2"},
			HpaEnabled:  true,
		},
		State: createResp.Output,
	})
	require.NoError(t, err)
	assert.Equal(t, "test-wop-updated", updateResp.Output.Name)
	assert.Equal(t, []string{"cluster-1", "cluster-2"}, updateResp.Output.ClusterIds)
	assert.True(t, updateResp.Output.HpaEnabled)

	// --- Read after update ---
	readResp2, err := r.Read(ctx, infer.ReadRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID:     id,
		Inputs: updateResp.Output.WorkloadOptimizationPolicyArgs,
		State:  updateResp.Output,
	})
	require.NoError(t, err)
	assert.Equal(t, "test-wop-updated", readResp2.State.Name)

	// --- Delete ---
	err = r.Delete(ctx, infer.DeleteRequest[WorkloadOptimizationPolicyState]{
		ID:    id,
		State: updateResp.Output,
	})
	require.NoError(t, err)

	// --- Read returns empty after delete ---
	readResp3, err := r.Read(ctx, infer.ReadRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID:     id,
		Inputs: WorkloadOptimizationPolicyArgs{},
		State:  WorkloadOptimizationPolicyState{},
	})
	require.NoError(t, err)
	assert.Empty(t, readResp3.ID)

	// --- Delete is idempotent ---
	err = r.Delete(ctx, infer.DeleteRequest[WorkloadOptimizationPolicyState]{
		ID:    id,
		State: WorkloadOptimizationPolicyState{},
	})
	require.NoError(t, err)
}

func TestWorkloadOptimizationPolicy_DryRun(t *testing.T) {
	withFakeServer(t)
	ctx := context.Background()
	r := &WorkloadOptimizationPolicy{}

	inputs := WorkloadOptimizationPolicyArgs{
		Name:       "dry-run-wop",
		ClusterIds: []string{"cluster-x"},
	}

	createResp, err := r.Create(ctx, infer.CreateRequest[WorkloadOptimizationPolicyArgs]{
		DryRun: true,
		Inputs: inputs,
	})
	require.NoError(t, err)
	assert.Empty(t, createResp.ID)
	assert.Equal(t, "dry-run-wop", createResp.Output.Name)

	updateResp, err := r.Update(ctx, infer.UpdateRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		DryRun: true,
		ID:     "some-id",
		Inputs: inputs,
	})
	require.NoError(t, err)
	assert.Equal(t, "dry-run-wop", updateResp.Output.Name)
}

func TestWorkloadOptimizationPolicy_WithSelectors(t *testing.T) {
	withFakeServer(t)
	ctx := context.Background()
	r := &WorkloadOptimizationPolicy{}

	cooldown := 360
	lookback := 604800 // 7 days in seconds
	createResp, err := r.Create(ctx, infer.CreateRequest[WorkloadOptimizationPolicyArgs]{
		Inputs: WorkloadOptimizationPolicyArgs{
			Name: "selector-wop",
			NamespaceSelector: &StringSetSelectorArgs{
				In:    []string{"production", "staging"},
				NotIn: []string{"kube-system"},
			},
			KindSelector: &StringSetSelectorArgs{
				In: []string{"Deployment", "StatefulSet"},
			},
			NamePattern: &NamePatternArgs{
				Pattern: "^my-app-.*",
			},
			CooldownMinutes:       &cooldown,
			LookbackPeriodSeconds: &lookback,
			LiveMigrationEnabled:  true,
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, createResp.ID)
	assert.Equal(t, []string{"production", "staging"}, createResp.Output.NamespaceSelector.In)
	assert.Equal(t, []string{"kube-system"}, createResp.Output.NamespaceSelector.NotIn)
	assert.Equal(t, []string{"Deployment", "StatefulSet"}, createResp.Output.KindSelector.In)
	assert.Equal(t, "^my-app-.*", createResp.Output.NamePattern.Pattern)
	assert.Equal(t, &cooldown, createResp.Output.CooldownMinutes)
	assert.Equal(t, &lookback, createResp.Output.LookbackPeriodSeconds)
	assert.True(t, createResp.Output.LiveMigrationEnabled)
}

func TestWorkloadOptimizationPolicy_ToggleDisabled(t *testing.T) {
	withFakeServer(t)
	ctx := context.Background()
	r := &WorkloadOptimizationPolicy{}

	// Create enabled (default).
	createResp, err := r.Create(ctx, infer.CreateRequest[WorkloadOptimizationPolicyArgs]{
		Inputs: WorkloadOptimizationPolicyArgs{
			Name: "toggle-disabled-wop",
		},
	})
	require.NoError(t, err)
	assert.False(t, createResp.Output.Disabled)

	id := createResp.ID

	// Update: flip disabled true — must converge and reflect server state.
	updateResp, err := r.Update(ctx, infer.UpdateRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID: id,
		Inputs: WorkloadOptimizationPolicyArgs{
			Name:     "toggle-disabled-wop",
			Disabled: true,
		},
		State: createResp.Output,
	})
	require.NoError(t, err)
	assert.True(t, updateResp.Output.Disabled, "policy should be disabled after update")

	// Read back: server state must agree.
	readResp, err := r.Read(ctx, infer.ReadRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID:     id,
		Inputs: updateResp.Output.WorkloadOptimizationPolicyArgs,
		State:  updateResp.Output,
	})
	require.NoError(t, err)
	assert.True(t, readResp.State.Disabled, "read-back state should show disabled=true")

	// Update: flip disabled back to false — must converge.
	updateResp2, err := r.Update(ctx, infer.UpdateRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID: id,
		Inputs: WorkloadOptimizationPolicyArgs{
			Name:     "toggle-disabled-wop",
			Disabled: false,
		},
		State: updateResp.Output,
	})
	require.NoError(t, err)
	assert.False(t, updateResp2.Output.Disabled, "policy should be re-enabled after second update")
}

func intPtr(i int) *int { return &i }
