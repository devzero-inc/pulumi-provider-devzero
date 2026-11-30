# devzero:index/workloadOptimizationPolicy:WorkloadOptimizationPolicy

Manages a DevZero MPA v2 cluster-level optimization policy. A `WorkloadOptimizationPolicy` controls how the DevZero platform generates vertical-scaling recommendations for Kubernetes workloads — including CPU, memory, GPU, HPA, and JVM heap rules — across one or more clusters.

This is the v2 policy type (maps to `workload_optimization_policies` in the database). For the v1 policy, see `WorkloadPolicy`.

## Example Usage

### Minimal example

```typescript
import * as devzero from "@devzero/pulumi-provider-devzero";

const policy = new devzero.WorkloadOptimizationPolicy("basic-wop", {
    name: "my-optimization-policy",
    clusterIds: ["cluster-abc123"],
});
```

### Full example with selectors and resource rules

```typescript
import * as devzero from "@devzero/pulumi-provider-devzero";

const policy = new devzero.WorkloadOptimizationPolicy("production-wop", {
    name: "production-v2",
    description: "MPA v2 policy for production workloads",
    clusterIds: ["cluster-abc123"],

    // Targeting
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

    // Scheduling
    actionTriggers: ["schedule"],
    cronSchedule: "0 2 * * *",
    cooldownMinutes: 360,
    liveMigrationEnabled: true,
    useInPlaceVerticalScaling: true,

    // Lookback
    lookbackPeriodSeconds: 604800,  // 7 days

    // CPU rule
    cpuRule: {
        enabled: true,
        targetPercentile: 0.9,
        maxScaleUpPercent: 50,
        maxScaleDownPercent: 20,
    },

    // Memory rule
    memoryRule: {
        enabled: true,
        targetPercentile: 0.95,
    },
});
```

## Argument Reference

### Top-level

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | string | yes | Human-friendly name for this policy. |
| `description` | string | no | Optional description. |
| `disabled` | bool | no | When `true`, the policy is disabled and no recommendations are generated. |
| `clusterIds` | list(string) | no | List of cluster IDs this policy applies to. |

### Targeting selectors

| Argument | Type | Description |
|---|---|---|
| `namespaceSelector` | object | Include/exclude selector for namespaces. Fields: `in` (list(string)), `notIn` (list(string)). |
| `kindSelector` | object | Include/exclude selector for workload kinds (e.g. `"Deployment"`, `"StatefulSet"`). |
| `labelSelector` | object | Label selector. Fields: `matchLabels` (map), `matchExpressions` (list of `{key, operator, values}`). |
| `namePattern` | object | Regex pattern for workload names. Fields: `pattern` (string), `flags` (string, optional). |
| `namespacePattern` | object | Regex pattern for namespace names. Same shape as `namePattern`. |

### Scheduling & triggers

| Argument | Type | Description |
|---|---|---|
| `actionTriggers` | list(string) | Events that trigger a recommendation action. Valid: `"schedule"`, `"admission"`. |
| `cronSchedule` | string | Cron expression for scheduled actions (e.g. `"0 2 * * *"`). |
| `cooldownMinutes` | int | Minimum minutes between successive actions. Default: `360`. |
| `detectionTriggers` | list(string) | Events that trigger workload detection. |

### Scheduler settings

| Argument | Type | Description |
|---|---|---|
| `schedulerPlugins` | list(string) | Scheduler plugin names to enable. |
| `defragmentationSchedule` | string | Cron expression for defragmentation runs. |
| `liveMigrationEnabled` | bool | Use CRIU live migration instead of pod eviction. |
| `useInPlaceVerticalScaling` | bool | Use in-place vertical scaling (IPVS) where supported. |
| `allowInPlaceMemoryLimitDecrease` | bool | Allow in-place memory limit decrease (requires `useInPlaceVerticalScaling`). |
| `hpaEnabled` | bool | Enable HPA management for matching workloads. |
| `lookbackPeriodSeconds` | int | Metrics lookback window in seconds. Default: 7 days. |

### Resource rules (all optional)

| Argument | Type | Description |
|---|---|---|
| `cpuRule` | object | CPU vertical scaling configuration. See `ResourceRuleConfig`. |
| `memoryRule` | object | Memory vertical scaling configuration. See `ResourceRuleConfig`. |
| `gpuRule` | object | GPU vertical scaling configuration. See `ResourceRuleConfig`. |
| `hpaRule` | object | HPA configuration. |
| `jvmHeapRule` | object | JVM heap optimization. Fields: `enabled`, `targetPercentile`, `headroomMultiplier`, `minHeapBytes`, `maxHeapBytes`, `preferContainerSupport`. |
| `jvmCpuStartupFloorMillicores` | int | Minimum CPU millicores during JVM startup. |
| `emergencyResponse` | object | Emergency response configuration. |

#### ResourceRuleConfig fields

| Field | Type | Description |
|---|---|---|
| `enabled` | bool | Whether this axis is optimized. |
| `minRequest` | int | Minimum request value (millicores or bytes). |
| `maxRequest` | int | Maximum request value. |
| `targetPercentile` | float | Target percentile (0.0–1.0, e.g. `0.9` = P90). |
| `maxScaleUpPercent` | float | Maximum scale-up per cycle as a percentage. |
| `maxScaleDownPercent` | float | Maximum scale-down per cycle as a percentage. |
| `limitMultiplier` | float | Limit = request × multiplier. |
| `limitsAdjustmentEnabled` | bool | Whether limits are adjusted alongside requests. |

## Import

Existing policies can be imported using their policy ID:

```bash
pulumi import devzero:index/workloadOptimizationPolicy:WorkloadOptimizationPolicy my-policy <policy-id>
```
