# devzero:index/workloadRule:WorkloadRule

Manages a DevZero **WorkloadRule** — a per-workload override that pins specific
resource rule fields (CPU, memory, HPA, emergency response, scheduling) for a
single Kubernetes workload identified by cluster, namespace, kind, and name.

A `WorkloadRule` complements a `WorkloadOptimizationPolicy` or `WorkloadPolicy`:
the policy sets defaults for a fleet of workloads; a rule overrides those
defaults for one specific workload. When `autoGenerate` is `true` the engine
derives all fields from the policy and observed metrics; when `false` (or
omitted) the fields you supply here take effect instead.

## Example Usage

### Auto-generated rule (let the engine decide)

```typescript
import { resources } from "@devzero/pulumi-devzero";

const rule = new resources.WorkloadRule("auto-rule", {
    clusterId: "cluster-abc123",
    namespace:  "production",
    kind:       "Deployment",
    name:       "my-api",
    autoGenerate: true,
});
```

### Manual rule — custom CPU + memory + schedule

```typescript
import { resources } from "@devzero/pulumi-devzero";

const rule = new resources.WorkloadRule("manual-rule", {
    clusterId:  "cluster-abc123",
    namespace:  "production",
    kind:       "Deployment",
    name:       "my-api",
    autoGenerate: false,

    actionTriggers:    ["on_schedule"],
    detectionTriggers: ["pod_creation"],
    cronSchedule:      "0 2 * * *",
    cooldownMinutes:   60,
    lookbackPeriodSeconds: 604800,

    liveMigrationEnabled:      true,
    useInPlaceVerticalScaling: true,

    cpuRule: {
        enabled:             true,
        targetPercentile:    0.9,
        maxScaleUpPercent:   50,
        maxScaleDownPercent: 20,
        limitMultiplier:     1.5,
        floorPercent:        20,
        ceilingPercent:      200,
    },
    memoryRule: {
        enabled:             true,
        targetPercentile:    0.95,
        maxScaleDownPercent: 10,
        requestUseRss:       true,
        limitUseRss:         true,
    },

    emergencyResponse: {
        oomEnabled:              true,
        oomMemoryMultiplier:     2.0,
        oomMaxReactions:         3,
        oomCooldownSeconds:      60,
        cpuThrottlingEnabled:    true,
        cpuThrottlingThreshold:  0.8,
        cpuThrottlingMultiplier: 1.5,
    },
});

export const ruleId = rule.id;
```

### Per-container rules

```typescript
import { resources } from "@devzero/pulumi-devzero";

const rule = new resources.WorkloadRule("per-container", {
    clusterId: "cluster-abc123",
    namespace:  "production",
    kind:       "Deployment",
    name:       "multi-container-app",
    autoGenerate: false,

    containers: [
        {
            containerName: "app",
            cpuRule:    { enabled: true, targetPercentile: 0.9 },
            memoryRule: { enabled: true, targetPercentile: 0.95, requestUseRss: true },
        },
        {
            containerName: "sidecar",
            cpuRule: { enabled: true, minRequest: 50, maxRequest: 500 },
        },
    ],
});
```

## Argument Reference

### Identity (all required, force replacement on change)

| Argument | Type | Description |
|---|---|---|
| `clusterId` | string | ID of the cluster this rule targets. Example: `'cluster-abc123'`. |
| `namespace` | string | Kubernetes namespace of the workload. Example: `'production'`. |
| `kind` | string | Kubernetes workload kind. One of: `Deployment`, `StatefulSet`, `DaemonSet`, `CronJob`, `Job`. Example: `'Deployment'`. |
| `name` | string | Name of the Kubernetes workload. Example: `'my-api'`. |

### Top-level (all optional)

| Argument | Type | Description |
|---|---|---|
| `autoGenerate` | bool | When `true` the engine generates all rule fields automatically; manual field overrides are ignored. Example: `false`. |
| `disabled` | bool | When `true` this rule is disabled and no recommendations are applied. |
| `cpuRule` | ResourceRuleConfig | CPU vertical scaling rule. See below. |
| `memoryRule` | ResourceRuleConfig | Memory vertical scaling rule. See below. |
| `emergencyResponse` | EmergencyResponseConfig | Emergency response for OOM and CPU throttle events. See below. |
| `containers` | list(ContainerResourceRuleConfig) | Per-container resource rule overrides. When empty, `cpuRule`/`memoryRule` apply to all containers. |
| `actionTriggers` | list(string) | When to apply recommendations. Valid values: `'on_detection'`, `'on_schedule'`. Example: `["on_schedule"]`. |
| `detectionTriggers` | list(string) | Events that trigger a recommendation. Valid values: `'pod_creation'`, `'pod_update'`, `'pod_reschedule'`. Example: `["pod_creation"]`. |
| `cronSchedule` | string | 5-field UTC cron expression. Required when `actionTriggers` includes `'on_schedule'`. Example: `'0 2 * * *'`. |
| `cooldownMinutes` | int | Minimum minutes between consecutive recommendation applications. Example: `60`. |
| `lookbackPeriodSeconds` | int | Metrics lookback window in seconds. Example: `604800` (7 days). |
| `startupPeriodSeconds` | int | Seconds after workload start to exclude from usage data. Example: `300`. |
| `liveMigrationEnabled` | bool | Allow live pod migration (CRIU) when applying recommendations. Example: `false`. |
| `useInPlaceVerticalScaling` | bool | Use in-place pod vertical scaling instead of pod restarts. Example: `false`. |

### ResourceRuleConfig

Used by `cpuRule`, `memoryRule`, and per-container `cpuRule`/`memoryRule`/`gpuRule`.

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Enable this resource axis rule. Example: `true`. |
| `minRequest` | int | Minimum resource request (millicores for CPU, bytes for memory/GPU). Example: `100`. |
| `maxRequest` | int | Maximum resource request (millicores for CPU, bytes for memory/GPU). Example: `4000`. |
| `initialRequest` | int | Initial resource request set when no history is available. |
| `targetPercentile` | float | Percentile of usage data used as the recommendation target (`0.0`–`1.0`). Example: `0.95`. |
| `maxScaleUpPercent` | float | Maximum percentage increase allowed in a single cycle. Example: `50.0`. |
| `maxScaleDownPercent` | float | Maximum percentage decrease allowed in a single cycle. Example: `20.0`. |
| `floorPercent` | int | Minimum request as a percentage of the current value (floor guard). Example: `20`. |
| `ceilingPercent` | int | Maximum request as a percentage of the current value (ceiling guard). Example: `200`. |
| `limitMultiplier` | float | Multiplier applied to the request to derive the resource limit. Example: `1.5`. |
| `limitsAdjustmentEnabled` | bool | Whether to also adjust resource limits alongside requests. Example: `true`. |
| `limitsRemovalEnabled` | bool | Actively remove limits from workloads. Example: `false`. |
| `initialLimit` | int | Initial resource limit set when no history is available. |
| `limitFloorPercent` | int | Minimum limit as a percentage of the current value. |
| `limitCeilingPercent` | int | Maximum limit as a percentage of the current value. |
| `requestUseRss` | bool | Use RSS (resident set size) instead of working set for memory request recommendations. |
| `limitUseRss` | bool | Use RSS instead of working set for memory limit recommendations. |

### EmergencyResponseConfig

| Field | Type | Description |
|---|---|---|
| `oomEnabled` | bool | React to OOM kills by increasing memory. Example: `true`. |
| `oomMemoryMultiplier` | float | Multiplier applied to memory on OOM. Example: `2.0`. |
| `oomMaxReactions` | int | Maximum number of OOM reactions before giving up. Example: `3`. |
| `oomCooldownSeconds` | int | Seconds to wait between OOM reactions. Example: `60`. |
| `cpuThrottlingEnabled` | bool | React to CPU throttling by increasing CPU request. Example: `true`. |
| `cpuThrottlingThreshold` | float | Throttle ratio threshold that triggers a reaction (`0`–`1`). Example: `0.8`. |
| `cpuThrottlingMultiplier` | float | Multiplier applied to CPU request on throttle reaction. Example: `1.5`. |

### ContainerResourceRuleConfig

| Field | Type | Description |
|---|---|---|
| `containerName` | string | Name of the container this config applies to. Example: `'main'`. |
| `cpuRule` | ResourceRuleConfig | CPU resource rule for this container. |
| `memoryRule` | ResourceRuleConfig | Memory resource rule for this container. |
| `gpuRule` | ResourceRuleConfig | GPU resource rule for this container. |

## Import

```bash
pulumi import devzero:index/workloadRule:WorkloadRule my-rule <rule-id>
```
