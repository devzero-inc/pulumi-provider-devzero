# devzero:index/workloadOptimizationPolicy:WorkloadOptimizationPolicy (MPA v2)

Manages a DevZero **MPA v2** cluster-level optimization policy.

A `WorkloadOptimizationPolicy` (v2) is a single self-contained resource: cluster IDs and workload selectors live directly on the policy, so no separate "target" attachment resource is needed. It controls how the DevZero platform generates vertical-scaling recommendations for Kubernetes workloads — CPU, memory, GPU, HPA, and JVM heap — across one or more clusters.

> **MPA v1 vs MPA v2 — key differences**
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
> | Database table | `workload_policies` | `workload_optimization_policies` |

## Example Usage

### Minimal — apply to a cluster with defaults

```typescript
import { resources } from "@devzero/pulumi-devzero";

const policy = new resources.WorkloadOptimizationPolicy("basic-wop", {
    name: "my-optimization-policy-v2",
    clusterIds: ["cluster-abc123"],
});
```

### Production — selectors, schedule, CPU + memory rules

```typescript
import { resources } from "@devzero/pulumi-devzero";

const policy = new resources.WorkloadOptimizationPolicy("production-wop", {
    name: "production-v2",
    description: "MPA v2 policy for production workloads",
    clusterIds: ["cluster-abc123"],

    // Targeting — all conditions are ANDed together
    namespaceSelector: {
        in: ["production", "staging"],
        notIn: ["kube-system"],
    },
    kindSelector: {
        in: ["Deployment", "StatefulSet"],
    },
    namePattern: {
        pattern: "^my-app-.*",
    },

    // Schedule: apply at 02:00 UTC every night; 6 h cooldown between actions
    actionTriggers: ["schedule"],
    cronSchedule: "0 2 * * *",
    cooldownMinutes: 360,

    // Use in-place vertical scaling where the cluster supports it
    liveMigrationEnabled: true,
    useInPlaceVerticalScaling: true,

    // 7-day metrics lookback window
    lookbackPeriodSeconds: 604800,

    // CPU: target P90; allow up to 50 % scale-up and 20 % scale-down per cycle
    cpuRule: {
        enabled: true,
        targetPercentile: 0.9,   // 0.0–1.0 float (v2); v1 used an integer 0–100
        maxScaleUpPercent: 50,
        maxScaleDownPercent: 20,
    },

    // Memory: target P95
    memoryRule: {
        enabled: true,
        targetPercentile: 0.95,
    },
});

export const policyId = policy.id;
```

## Argument Reference

### Top-level

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | string | yes | Human-friendly name for this policy. |
| `description` | string | no | Optional description. |
| `disabled` | bool | no | When `true`, the policy is disabled and no recommendations are generated. |
| `clusterIds` | list(string) | no | Cluster IDs this policy applies to. |

### Targeting selectors

All selectors are optional and ANDed together.

| Argument | Type | Description |
|---|---|---|
| `namespaceSelector` | object | Include/exclude namespaces by name. Fields: `in` (list of names to include), `notIn` (list of names to exclude). |
| `kindSelector` | object | Include/exclude workload kinds. Same shape: `in`, `notIn`. Supported kinds: `Deployment`, `StatefulSet`, `DaemonSet`, `Job`, `CronJob`, `ReplicaSet`. |
| `labelSelector` | object | Select workloads by labels. Fields: `matchLabels` (map), `matchExpressions` (list of `{key, operator, values}`). |
| `namePattern` | object | Regex filter on workload name. Fields: `pattern` (string), `flags` (string, optional — `"i"` for case-insensitive). |
| `namespacePattern` | object | Regex filter on namespace name. Same shape as `namePattern`. |

### Scheduling & triggers

| Argument | Type | Description |
|---|---|---|
| `actionTriggers` | list(string) | Events that apply a recommendation. Valid: `"schedule"`, `"admission"`. (**Note:** v1 uses `"on_schedule"` / `"on_detection"` — these values are **not** valid here.) |
| `cronSchedule` | string | 5-field UTC cron expression. Required when `actionTriggers` includes `"schedule"`. Example: `"0 2 * * *"`. |
| `cooldownMinutes` | int | Minimum minutes between successive actions. Default: `360`. |
| `detectionTriggers` | list(string) | Events that trigger workload detection. |

### Scheduler settings

| Argument | Type | Description |
|---|---|---|
| `lookbackPeriodSeconds` | int | Metrics lookback window in seconds. Default: `604800` (7 days). |
| `liveMigrationEnabled` | bool | Use CRIU live migration instead of pod eviction when applying changes. |
| `useInPlaceVerticalScaling` | bool | Use in-place vertical scaling (IPVS) on nodes that support it, avoiding pod restarts. |
| `allowInPlaceMemoryLimitDecrease` | bool | Allow in-place decrease of memory limits. Requires `useInPlaceVerticalScaling: true`. |
| `hpaEnabled` | bool | Enable HPA management for matching workloads. |
| `schedulerPlugins` | list(string) | Scheduler plugin names to enable (e.g. `["binpacking"]`). |
| `defragmentationSchedule` | string | Cron expression for defragmentation runs. |

### Resource rules (all optional)

| Argument | Type | Description |
|---|---|---|
| `cpuRule` | ResourceRuleConfig | CPU vertical scaling. See below. |
| `memoryRule` | ResourceRuleConfig | Memory vertical scaling. See below. |
| `gpuRule` | ResourceRuleConfig | GPU vertical scaling. See below. |
| `hpaRule` | object | HPA configuration. |
| `jvmHeapRule` | JVMHeapRuleConfig | JVM heap optimization. See below. |
| `jvmCpuStartupFloorMillicores` | int | Minimum CPU millicores reserved during JVM startup. |
| `emergencyResponse` | object | OOM and CPU-throttle emergency reactions. |

#### ResourceRuleConfig

Used by `cpuRule`, `memoryRule`, and `gpuRule`.

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Whether this axis is optimized. |
| `minRequest` | int | Minimum request value (millicores for CPU, bytes for memory/GPU). |
| `maxRequest` | int | Maximum request value. |
| `targetPercentile` | float | Target percentile as a decimal **0.0–1.0** (e.g. `0.9` = P90). v1 used an integer 0–100. |
| `maxScaleUpPercent` | float | Maximum scale-up per cycle as a percentage (e.g. `50` = 50 %). |
| `maxScaleDownPercent` | float | Maximum scale-down per cycle as a percentage. |
| `limitMultiplier` | float | Limit = request × multiplier. |
| `limitsAdjustmentEnabled` | bool | Whether limits are adjusted alongside requests. |

#### JVMHeapRuleConfig

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Enable JVM heap optimization. |
| `targetPercentile` | float | Target heap usage percentile (0.0–1.0). |
| `headroomMultiplier` | float | Headroom multiplier applied on top of the target percentile. |
| `minHeapBytes` | int | Minimum heap size in bytes. |
| `maxHeapBytes` | int | Maximum heap size in bytes. |
| `preferContainerSupport` | bool | Prefer container-native heap sizing over `-Xmx` injection. |

## Import

```bash
pulumi import devzero:index/workloadOptimizationPolicy:WorkloadOptimizationPolicy my-policy <policy-id>
```
