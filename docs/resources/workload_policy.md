# devzero:index/workloadPolicy:WorkloadPolicy (MPA v1)

Manages a DevZero **MPA v1** workload recommendation policy. A workload policy defines how the DevZero platform optimizes resource requests and replica counts for Kubernetes workloads — including vertical scaling (CPU, memory, GPU, VRAM) and horizontal scaling (HPA).

> **MPA v1 vs MPA v2** — For new policies, use `WorkloadOptimizationPolicy` (MPA v2). It is a single self-contained resource: cluster IDs and workload selectors are on the policy itself — no separate `WorkloadPolicyTarget` needed. It also adds JVM heap optimization, in-place vertical scaling, and richer namespace/label selectors. `WorkloadPolicy` (v1) remains supported for existing deployments.
>
> Key differences at a glance:
>
> | | MPA v1 (`WorkloadPolicy`) | MPA v2 (`WorkloadOptimizationPolicy`) |
> |---|---|---|
> | Cluster attachment | Separate `WorkloadPolicyTarget` resource | `clusterIds` on the policy itself |
> | Workload targeting | On `WorkloadPolicyTarget` (kind filter, namespace pattern) | Built-in `namespaceSelector`, `kindSelector`, `namePattern`, `labelSelector` |
> | Resource rule fields | `cpuVerticalScaling` / `VerticalScalingArgs` | `cpuRule` / `ResourceRuleConfig` |
> | Percentile format | 0–100 integer (e.g. `95`) | 0.0–1.0 float (e.g. `0.95`) |
> | Action trigger values | `"on_schedule"`, `"on_detection"` | `"schedule"`, `"admission"` |
> | JVM heap optimization | No | Yes (`jvmHeapRule`) |
> | In-place scaling | No | Yes (`useInPlaceVerticalScaling`) |

## Example Usage

### Minimal — policy with defaults

```typescript
import { resources } from "@devzero/pulumi-devzero";

const policy = new resources.WorkloadPolicy("basic-policy", {
    name: "default-optimization",
});
```

### Full vertical and horizontal scaling

```typescript
import { resources } from "@devzero/pulumi-devzero";

const policy = new resources.WorkloadPolicy("full-policy", {
    name: "production-optimization",
    description: "Optimizes CPU and memory with scheduled application",

    // Note: v1 uses "on_schedule" / "on_detection" — NOT "schedule" / "admission" (those are v2)
    actionTriggers: ["on_schedule"],
    cronSchedule: "0 2 * * *",   // apply at 2 AM daily
    detectionTriggers: ["pod_creation", "pod_update"],

    loopbackPeriodSeconds: 604800, // 7 days
    startupPeriodSeconds: 300,
    liveMigrationEnabled: true,
    cooldownMinutes: 60,

    // Note: targetPercentile is an integer 0–100 in v1 (v2 uses a float 0.0–1.0)
    cpuVerticalScaling: {
        enabled: true,
        targetPercentile: 95,
        maxScaleUpPercent: 50,
        maxScaleDownPercent: 20,
        limitsAdjustmentEnabled: true,
        limitMultiplier: 1.5,
        minDataPoints: 10,
    },
    memoryVerticalScaling: {
        enabled: true,
        targetPercentile: 90,
        maxScaleUpPercent: 30,
        maxScaleDownPercent: 10,
        limitsAdjustmentEnabled: true,
    },
    horizontalScaling: {
        enabled: true,
        minReplicas: 2,
        maxReplicas: 20,
        targetUtilization: 70,
        primaryMetric: "cpu",
    },
});

export const policyId = policy.id;
```

```python
from pulumi_devzero.resources import WorkloadPolicy, WorkloadPolicyArgs
from pulumi_devzero.resources.types import VerticalScalingArgs, HorizontalScalingArgs

policy = WorkloadPolicy("full-policy",
    args=WorkloadPolicyArgs(
        name="production-optimization",
        description="Optimizes CPU and memory with scheduled application",

        # Note: v1 uses "on_schedule" / "on_detection" — NOT "schedule" / "admission" (v2)
        action_triggers=["on_schedule"],
        cron_schedule="0 2 * * *",
        detection_triggers=["pod_creation", "pod_update"],

        loopback_period_seconds=604800,
        startup_period_seconds=300,
        live_migration_enabled=True,
        cooldown_minutes=60,

        # Note: target_percentile is an integer 0–100 in v1 (v2 uses a float 0.0–1.0)
        cpu_vertical_scaling=VerticalScalingArgs(
            enabled=True,
            target_percentile=95,
            max_scale_up_percent=50,
            max_scale_down_percent=20,
            limits_adjustment_enabled=True,
            limit_multiplier=1.5,
            min_data_points=10,
        ),
        memory_vertical_scaling=VerticalScalingArgs(
            enabled=True,
            target_percentile=90,
            max_scale_up_percent=30,
            max_scale_down_percent=10,
            limits_adjustment_enabled=True,
        ),
        horizontal_scaling=HorizontalScalingArgs(
            enabled=True,
            min_replicas=2,
            max_replicas=20,
            target_utilization=70,
            primary_metric="cpu",
        ),
    ),
)
```

```go
package main

import (
    "github.com/devzero-inc/pulumi-provider-devzero/sdk/go/devzero/resources"
    "github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
    pulumi.Run(func(ctx *pulumi.Context) error {
        policy, err := resources.NewWorkloadPolicy(ctx, "full-policy", &resources.WorkloadPolicyArgs{
            Name:        pulumi.String("production-optimization"),
            Description: pulumi.StringPtr("Optimizes CPU and memory with scheduled application"),

            // Note: v1 uses "on_schedule" / "on_detection" — NOT "schedule" / "admission" (v2)
            ActionTriggers:    pulumi.StringArray{pulumi.String("on_schedule")},
            CronSchedule:      pulumi.StringPtr("0 2 * * *"),
            DetectionTriggers: pulumi.StringArray{pulumi.String("pod_creation"), pulumi.String("pod_update")},

            LoopbackPeriodSeconds: pulumi.IntPtr(604800),
            StartupPeriodSeconds:  pulumi.IntPtr(300),
            LiveMigrationEnabled:  pulumi.BoolPtr(true),
            CooldownMinutes:       pulumi.IntPtr(60),

            // Note: TargetPercentile is an integer 0–100 in v1 (v2 uses a float 0.0–1.0)
            CpuVerticalScaling: resources.VerticalScalingArgsArgs{
                Enabled:                 pulumi.BoolPtr(true),
                TargetPercentile:        pulumi.Float64Ptr(95),
                MaxScaleUpPercent:       pulumi.Float64Ptr(50),
                MaxScaleDownPercent:     pulumi.Float64Ptr(20),
                LimitsAdjustmentEnabled: pulumi.BoolPtr(true),
                LimitMultiplier:         pulumi.Float64Ptr(1.5),
                MinDataPoints:           pulumi.IntPtr(10),
            }.ToVerticalScalingArgsPtrOutput(),
            MemoryVerticalScaling: resources.VerticalScalingArgsArgs{
                Enabled:                 pulumi.BoolPtr(true),
                TargetPercentile:        pulumi.Float64Ptr(90),
                MaxScaleUpPercent:       pulumi.Float64Ptr(30),
                MaxScaleDownPercent:     pulumi.Float64Ptr(10),
                LimitsAdjustmentEnabled: pulumi.BoolPtr(true),
            }.ToVerticalScalingArgsPtrOutput(),
            HorizontalScaling: resources.HorizontalScalingArgsArgs{
                Enabled:           pulumi.BoolPtr(true),
                MinReplicas:       pulumi.IntPtr(2),
                MaxReplicas:       pulumi.IntPtr(20),
                TargetUtilization: pulumi.Float64Ptr(70),
                PrimaryMetric:     pulumi.StringPtr("cpu"),
            }.ToHorizontalScalingArgsPtrOutput(),
        })
        if err != nil {
            return err
        }

        ctx.Export("policyId", policy.ID())
        return nil
    })
}
```

## Argument Reference

### Top-level

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | string | yes | Human-friendly name for the policy. |
| `description` | string | no | Free-form description. |

### Triggers

| Argument | Type | Description |
|---|---|---|
| `actionTriggers` | list(string) | When recommendations are applied. Values: `"on_schedule"`, `"on_detection"`. (**Note:** v2 uses `"schedule"` / `"admission"` — not valid here.) |
| `cronSchedule` | string | 5-field UTC cron expression. Required when `actionTriggers` includes `"on_schedule"`. |
| `detectionTriggers` | list(string) | Events that trigger detection: `"pod_creation"`, `"pod_update"`, `"pod_reschedule"`. |

Python: `action_triggers`, `cron_schedule`, `detection_triggers`. Go: PascalCase equivalents.

### Timing

| Argument | Type | Description |
|---|---|---|
| `loopbackPeriodSeconds` | int | Seconds to look back for resource usage data. Default: `86400`. |
| `startupPeriodSeconds` | int | Seconds to ignore usage data after workload starts (avoids cold-start spikes). |
| `cooldownMinutes` | int | Minutes to wait between applying successive recommendations. Default: `300`. |

Python: `loopback_period_seconds`, `startup_period_seconds`, `cooldown_minutes`. Go: PascalCase equivalents.

### Scaling behaviour

| Argument | Type | Description |
|---|---|---|
| `liveMigrationEnabled` | bool | Allow live migration when applying recommendations. |
| `schedulerPlugins` | list(string) | Kubernetes scheduler plugins to activate. |
| `defragmentationSchedule` | string | Cron expression for background defragmentation. |
| `minChangePercent` | float | Global minimum relative change before applying a recommendation. Default: `0.2` (20%). |
| `minDataPoints` | int | Global minimum data points required before a recommendation is generated. Default: `15`. |
| `stabilityCvMax` | float | Max coefficient of variation for a workload to be considered stable. |
| `hysteresisVsTarget` | float | Hysteresis threshold vs target for HPA coordination. |
| `driftDeltaPercent` | float | Percentage drift from baseline that triggers a VPA refresh. |
| `minVpaWindowDataPoints` | int | Minimum data points in the VPA analysis window. |

Python: `live_migration_enabled`, `scheduler_plugins`, `defragmentation_schedule`, `min_change_percent`, `min_data_points`, `stability_cv_max`, `hysteresis_vs_target`, `drift_delta_percent`, `min_vpa_window_data_points`. Go: PascalCase equivalents.

### VerticalScalingArgs

Used by `cpuVerticalScaling`, `memoryVerticalScaling`, `gpuVerticalScaling`, and `gpuVramVerticalScaling`.

> **`targetPercentile` is an integer 0–100 in MPA v1** (e.g. `95` = P95). MPA v2 uses a float 0.0–1.0.

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Enable this scaler. |
| `targetPercentile` | int | Usage percentile to target (0–100, e.g. `95` = P95). |
| `minRequest` | int | Minimum resource request (millicores for CPU, bytes for memory). |
| `maxRequest` | int | Maximum resource request. |
| `overheadMultiplier` | float | Safety margin multiplier applied to recommendations. |
| `maxScaleUpPercent` | float | Maximum % to scale up per recommendation. Default: `1000`. |
| `maxScaleDownPercent` | float | Maximum % to scale down per recommendation. Default: `25`. |
| `limitsAdjustmentEnabled` | bool | Also adjust resource limits alongside requests. |
| `limitMultiplier` | float | Limits = request × multiplier. |
| `minDataPoints` | int | Minimum data points for this scaler. Default: `20`. |
| `adjustReqEvenIfNotSet` | bool | Set requests even when the workload has none defined. Default: `false`. |
| `limitsRemovalEnabled` | bool | Actively remove limits (CPU only). Takes precedence over `limitsAdjustmentEnabled`. Default: `false`. |

Python: `target_percentile`, `min_request`, `max_request`, `overhead_multiplier`, `max_scale_up_percent`, `max_scale_down_percent`, `limits_adjustment_enabled`, `limit_multiplier`, `min_data_points`, `adjust_req_even_if_not_set`, `limits_removal_enabled`. Go: PascalCase equivalents.

### HorizontalScalingArgs

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Enable horizontal (replica) scaling. |
| `minReplicas` | int | Minimum replica count. |
| `maxReplicas` | int | Maximum replica count. |
| `targetUtilization` | float | Target utilization (0–100). |
| `primaryMetric` | string | HPA primary metric: `"cpu"`, `"memory"`, `"gpu"`, `"network_ingress"`, `"network_egress"`. |
| `minDataPoints` | int | Minimum data points before a recommendation is generated. |
| `maxReplicaChangePercent` | float | Maximum % replica change per recommendation. |

Python: `min_replicas`, `max_replicas`, `target_utilization`, `primary_metric`, `min_data_points`, `max_replica_change_percent`. Go: PascalCase equivalents.

## Import

```shell
pulumi import devzero:index/workloadPolicy:WorkloadPolicy my-policy <policy-id>
```
