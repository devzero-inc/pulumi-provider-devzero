package resources

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"connectrpc.com/connect"
	prov "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"

	apiv1 "github.com/devzero-inc/pulumi-provider-devzero/internal/gen/api/v1"
	"github.com/devzero-inc/pulumi-provider-devzero/provider/pkg/clientset"
)

// ResourceRuleConfigArgs configures vertical scaling for a single resource axis on a WorkloadRule.
type ResourceRuleConfigArgs struct {
	Enabled                 bool     `pulumi:"enabled,optional"`
	MinRequest              *int     `pulumi:"minRequest,optional"`
	MaxRequest              *int     `pulumi:"maxRequest,optional"`
	LimitMultiplier         *float64 `pulumi:"limitMultiplier,optional"`
	LimitsAdjustmentEnabled bool     `pulumi:"limitsAdjustmentEnabled,optional"`
	TargetPercentile        *float64 `pulumi:"targetPercentile,optional"`
	MaxScaleUpPercent       *float64 `pulumi:"maxScaleUpPercent,optional"`
	MaxScaleDownPercent     *float64 `pulumi:"maxScaleDownPercent,optional"`
	LimitsRemovalEnabled    bool     `pulumi:"limitsRemovalEnabled,optional"`
	InitialRequest          *int     `pulumi:"initialRequest,optional"`
	FloorPercent            *int     `pulumi:"floorPercent,optional"`
	CeilingPercent          *int     `pulumi:"ceilingPercent,optional"`
	InitialLimit            *int     `pulumi:"initialLimit,optional"`
	LimitFloorPercent       *int     `pulumi:"limitFloorPercent,optional"`
	LimitCeilingPercent     *int     `pulumi:"limitCeilingPercent,optional"`
	RequestUseRss           *bool    `pulumi:"requestUseRss,optional"`
	LimitUseRss             *bool    `pulumi:"limitUseRss,optional"`
}

// Annotate provides SDK documentation for ResourceRuleConfigArgs fields.
func (r *ResourceRuleConfigArgs) Annotate(a infer.Annotator) {
	a.Describe(&r.Enabled, "Enable this resource axis rule. Example: true.")
	a.Describe(&r.MinRequest, "Minimum resource request (millicores for CPU, bytes for memory/GPU). Example: 100.")
	a.Describe(&r.MaxRequest, "Maximum resource request (millicores for CPU, bytes for memory/GPU). Example: 4000.")
	a.Describe(&r.LimitMultiplier, "Multiplier applied to the request to derive the resource limit. Example: 1.5.")
	a.Describe(&r.LimitsAdjustmentEnabled, "Whether to also adjust resource limits alongside requests. Example: true.")
	a.Describe(&r.TargetPercentile, "Percentile of usage data used as the recommendation target (0-1). Example: 0.95.")
	a.Describe(&r.MaxScaleUpPercent, "Removed: no longer accepted by the API. Setting this field returns an error.")
	a.Describe(&r.MaxScaleDownPercent, "Removed: no longer accepted by the API. Setting this field returns an error.")
	a.Describe(&r.LimitsRemovalEnabled, "Actively remove limits from workloads. Example: false.")
	a.Describe(&r.InitialRequest, "Removed: no longer accepted by the API. Setting this field returns an error.")
	a.Describe(&r.InitialLimit, "Removed: no longer accepted by the API. Setting this field returns an error.")
}

// HPAMetricTriggerArgs configures a single metric source for the HPA.
// Use this for Prometheus or custom metrics; CPU/Memory/Network triggers
// can be built-in (CPU/Memory/Network*) or external (prometheus, kafka, ...)
// and should not be redeclared here.
type HPAMetricTriggerArgs struct {
	Type              string            `pulumi:"type"`
	TargetUtilization *string           `pulumi:"targetUtilization,optional"`
	TargetValue       *string           `pulumi:"targetValue,optional"`
	Weight            *string           `pulumi:"weight,optional"`
	Metadata          map[string]string `pulumi:"metadata,optional"`
	ServerAddress     *string           `pulumi:"serverAddress,optional"`
	Query             *string           `pulumi:"query,optional"`
	ConnectorId       *string           `pulumi:"connectorId,optional"`
}

// Annotate provides SDK documentation for HPAMetricTriggerArgs fields.
func (m *HPAMetricTriggerArgs) Annotate(a infer.Annotator) {
	a.Describe(&m.Type, "Metric source type. Built-in: 'CPU', 'Memory', 'NetworkIngress', 'NetworkEgress'. External: 'prometheus'. Example: 'prometheus'.")
	a.Describe(&m.TargetUtilization, "Target utilization as a decimal string (resource metrics). Example: '0.70'.")
	a.Describe(&m.TargetValue, "Absolute target value as a string (external/object metrics, e.g. bytes/sec). Example: '50000000'.")
	a.Describe(&m.Weight, "Weight for composite formula scaling (0-1 decimal string). Example: '0.5'.")
	a.Describe(&m.Metadata, "Free-form key-value pairs for external scalers. For Prometheus use serverAddress and query instead.")
	a.Describe(&m.ServerAddress, "Prometheus server URL. Shorthand — packed into metadata by the service layer. Example: 'http://prometheus:9090'.")
	a.Describe(&m.Query, "PromQL query string. Shorthand — packed into metadata by the service layer. Example: 'sum(rate(http_requests_total[2m]))'.")
}

// HPAFallbackArgs configures replica fallback when HPA metrics are unavailable.
type HPAFallbackArgs struct {
	Replicas         int    `pulumi:"replicas"`
	Behavior         string `pulumi:"behavior,optional"`
	FailureThreshold int    `pulumi:"failureThreshold,optional"`
}

// Annotate provides SDK documentation for HPAFallbackArgs fields.
func (f *HPAFallbackArgs) Annotate(a infer.Annotator) {
	a.Describe(&f.Replicas, "Number of replicas to fall back to when metrics are unavailable. Example: 2.")
	a.Describe(&f.Behavior, "Fallback strategy. One of: 'static', 'currentReplicas', 'currentReplicasIfHigher', 'currentReplicasIfLower'. Example: 'currentReplicasIfHigher'.")
	a.Describe(&f.FailureThreshold, "Number of consecutive metric failures before activating fallback. Example: 3.")
}

// HPAScalingPolicyArgs defines a single scaling step policy.
type HPAScalingPolicyArgs struct {
	Type          string `pulumi:"type"`
	Value         int    `pulumi:"value"`
	PeriodSeconds int    `pulumi:"periodSeconds"`
}

// Annotate provides SDK documentation for HPAScalingPolicyArgs fields.
func (p *HPAScalingPolicyArgs) Annotate(a infer.Annotator) {
	a.Describe(&p.Type, "Policy type. One of: 'Pods', 'Percent'. Example: 'Percent'.")
	a.Describe(&p.Value, "Policy value (pods count or percent). Example: 100.")
	a.Describe(&p.PeriodSeconds, "Period over which the policy applies in seconds. Example: 60.")
}

// HPAScalingRulesArgs configures scale-up or scale-down behavior rules.
type HPAScalingRulesArgs struct {
	StabilizationWindowSeconds int                    `pulumi:"stabilizationWindowSeconds,optional"`
	SelectPolicy               string                 `pulumi:"selectPolicy,optional"`
	Policies                   []HPAScalingPolicyArgs `pulumi:"policies,optional"`
}

// Annotate provides SDK documentation for HPAScalingRulesArgs fields.
func (r *HPAScalingRulesArgs) Annotate(a infer.Annotator) {
	a.Describe(&r.StabilizationWindowSeconds, "Seconds to wait before acting on a scaling signal to avoid flapping. Example: 300.")
	a.Describe(&r.SelectPolicy, "Which policy wins when multiple match. One of: 'Max', 'Min', 'Disabled'. Example: 'Max'.")
	a.Describe(&r.Policies, "List of scaling step policies applied during this direction.")
}

// HPABehaviorArgs configures independent scale-up and scale-down behavior.
type HPABehaviorArgs struct {
	ScaleUp   *HPAScalingRulesArgs `pulumi:"scaleUp,optional"`
	ScaleDown *HPAScalingRulesArgs `pulumi:"scaleDown,optional"`
}

// Annotate provides SDK documentation for HPABehaviorArgs fields.
func (b *HPABehaviorArgs) Annotate(a infer.Annotator) {
	a.Describe(&b.ScaleUp, "Scale-up behavior rules.")
	a.Describe(&b.ScaleDown, "Scale-down behavior rules.")
}

// HPARuleConfigArgs configures horizontal (replica) scaling on a WorkloadRule.
type HPARuleConfigArgs struct {
	Enabled                  bool                   `pulumi:"enabled,optional"`
	MinReplicas              *int                   `pulumi:"minReplicas,optional"`
	MaxReplicas              *int                   `pulumi:"maxReplicas,optional"`
	MaxReplicaChangePercent  *float64               `pulumi:"maxReplicaChangePercent,optional"`
	ScaleDownCooldownSeconds *int                   `pulumi:"scaleDownCooldownSeconds,optional"`
	Metrics                  []HPAMetricTriggerArgs `pulumi:"metrics,optional"`
	CompositeFormula         *string                `pulumi:"compositeFormula,optional"`
	Behavior                 *HPABehaviorArgs       `pulumi:"behavior,optional"`
	Fallback                 *HPAFallbackArgs       `pulumi:"fallback,optional"`
}

// Annotate provides SDK documentation for HPARuleConfigArgs fields.
func (h *HPARuleConfigArgs) Annotate(a infer.Annotator) {
	a.Describe(&h.Enabled, "Enable horizontal (replica) scaling. Example: true.")
	a.Describe(&h.MinReplicas, "Minimum number of replicas. Example: 2.")
	a.Describe(&h.MaxReplicas, "Maximum number of replicas. Example: 10.")
	a.Describe(&h.MaxReplicaChangePercent, "Maximum percentage change in replica count per cycle. Example: 50.0.")
	a.Describe(&h.ScaleDownCooldownSeconds, "Seconds to wait between scale-down events. Example: 300.")
	a.Describe(&h.Metrics, "HPA metric triggers (CPU, Memory, Network*, or external such as prometheus/kafka). Replaces the removed targetUtilization/primaryMetric fields.")
	a.Describe(&h.CompositeFormula, "Formula combining multiple metric weights into a single scaling signal. Example: '0.6*cpu + 0.4*memory'.")
	a.Describe(&h.Behavior, "Fine-grained scale-up and scale-down behavior policies.")
	a.Describe(&h.Fallback, "Replica fallback configuration when metrics are unavailable.")
}

// EmergencyResponseConfigArgs configures OOM and CPU-throttle emergency reactions.
type EmergencyResponseConfigArgs struct {
	OomEnabled              bool    `pulumi:"oomEnabled,optional"`
	OomMemoryMultiplier     float64 `pulumi:"oomMemoryMultiplier,optional"`
	OomMaxReactions         int     `pulumi:"oomMaxReactions,optional"`
	OomCooldownSeconds      int     `pulumi:"oomCooldownSeconds,optional"`
	CpuThrottlingEnabled    bool    `pulumi:"cpuThrottlingEnabled,optional"`
	CpuThrottlingThreshold  float64 `pulumi:"cpuThrottlingThreshold,optional"`
	CpuThrottlingMultiplier float64 `pulumi:"cpuThrottlingMultiplier,optional"`
}

// Annotate provides SDK documentation for EmergencyResponseConfigArgs fields.
func (e *EmergencyResponseConfigArgs) Annotate(a infer.Annotator) {
	a.Describe(&e.OomEnabled, "React to OOM kills by increasing memory. Example: true.")
	a.Describe(&e.OomMemoryMultiplier, "Multiplier applied to memory on OOM. Example: 2.0.")
	a.Describe(&e.OomMaxReactions, "Maximum number of OOM reactions before giving up. Example: 3.")
	a.Describe(&e.OomCooldownSeconds, "Seconds to wait between OOM reactions. Example: 60.")
	a.Describe(&e.CpuThrottlingEnabled, "React to CPU throttling by increasing CPU request. Example: true.")
	a.Describe(&e.CpuThrottlingThreshold, "Throttle ratio threshold that triggers a reaction (0-1). Example: 0.8.")
	a.Describe(&e.CpuThrottlingMultiplier, "Multiplier applied to CPU request on throttle reaction. Example: 1.5.")
}

// ContainerResourceRuleConfigArgs holds per-container resource rules.
type ContainerResourceRuleConfigArgs struct {
	ContainerName string                  `pulumi:"containerName"`
	CpuRule       *ResourceRuleConfigArgs `pulumi:"cpuRule,optional"`
	MemoryRule    *ResourceRuleConfigArgs `pulumi:"memoryRule,optional"`
	GpuRule       *ResourceRuleConfigArgs `pulumi:"gpuRule,optional"`
}

// Annotate provides SDK documentation for ContainerResourceRuleConfigArgs fields.
func (c *ContainerResourceRuleConfigArgs) Annotate(a infer.Annotator) {
	a.Describe(&c.ContainerName, "Name of the container this config applies to. Example: 'main'.")
	a.Describe(&c.CpuRule, "CPU resource rule for this container.")
	a.Describe(&c.MemoryRule, "Memory resource rule for this container.")
	a.Describe(&c.GpuRule, "GPU resource rule for this container.")
}

// WorkloadRuleArgs are the user-configurable inputs for a WorkloadRule resource.
type WorkloadRuleArgs struct {
	ClusterID                 string                            `pulumi:"clusterId"`
	Namespace                 string                            `pulumi:"namespace"`
	Kind                      string                            `pulumi:"kind"`
	Name                      string                            `pulumi:"name"`
	AutoGenerate              *bool                             `pulumi:"autoGenerate,optional"`
	CpuRule                   *ResourceRuleConfigArgs           `pulumi:"cpuRule,optional"`
	MemoryRule                *ResourceRuleConfigArgs           `pulumi:"memoryRule,optional"`
	EmergencyResponse         *EmergencyResponseConfigArgs      `pulumi:"emergencyResponse,optional"`
	ActionTriggers            []string                          `pulumi:"actionTriggers,optional"`
	StartupPeriodSeconds      *int                              `pulumi:"startupPeriodSeconds,optional"`
	CronSchedule              *string                           `pulumi:"cronSchedule,optional"`
	CooldownMinutes           *int                              `pulumi:"cooldownMinutes,optional"`
	DetectionTriggers         []string                          `pulumi:"detectionTriggers,optional"`
	LiveMigrationEnabled      bool                              `pulumi:"liveMigrationEnabled,optional"`
	UseInPlaceVerticalScaling bool                              `pulumi:"useInPlaceVerticalScaling,optional"`
	Containers                []ContainerResourceRuleConfigArgs `pulumi:"containers,optional"`
	Disabled                  *bool                             `pulumi:"disabled,optional"`
	LookbackPeriodSeconds     *int                              `pulumi:"lookbackPeriodSeconds,optional"`
}

// Annotate provides SDK documentation for WorkloadRuleArgs fields.
func (a *WorkloadRuleArgs) Annotate(ann infer.Annotator) {
	ann.Describe(&a.ClusterID, "ID of the cluster this rule targets. Example: 'cluster-abc123'.")
	ann.Describe(&a.Namespace, "Kubernetes namespace of the workload. Example: 'production'.")
	ann.Describe(&a.Kind, "Kubernetes workload kind. One of: 'Deployment', 'StatefulSet', 'DaemonSet', 'CronJob', 'Job'. Example: 'Deployment'.")
	ann.Describe(&a.Name, "Name of the Kubernetes workload. Example: 'my-api'.")
	ann.Describe(&a.AutoGenerate, "When true the engine generates all rule fields automatically; manual field overrides are ignored. Example: false.")
	ann.Describe(&a.CpuRule, "CPU vertical scaling rule configuration.")
	ann.Describe(&a.MemoryRule, "Memory vertical scaling rule configuration.")
	ann.Describe(&a.EmergencyResponse, "Emergency response configuration for OOM and CPU throttle events.")
	ann.Describe(&a.ActionTriggers, "When to apply recommendations. Valid values: 'on_detection', 'on_schedule'. Example: [\"on_detection\"].")
	ann.Describe(&a.StartupPeriodSeconds, "Removed: no longer accepted by the API. Setting this field returns an error.")
	ann.Describe(&a.CronSchedule, "Cron expression for scheduled application (5-field UTC). Example: '0 2 * * *'.")
	ann.Describe(&a.CooldownMinutes, "Minimum minutes between consecutive recommendation applications. Example: 60.")
	ann.Describe(&a.DetectionTriggers, "Events that trigger a recommendation. Valid values: 'pod_creation', 'pod_update', 'pod_reschedule'. Example: [\"pod_creation\"].")
	ann.Describe(&a.LiveMigrationEnabled, "Allow live pod migration when applying recommendations. Example: false.")
	ann.Describe(&a.UseInPlaceVerticalScaling, "Use in-place pod vertical scaling instead of pod restarts. Example: false.")
	ann.Describe(&a.Containers, "Per-container resource rule configurations. When empty, workload-level rules apply to all containers.")
}

// WorkloadRuleState is the full persisted state.
type WorkloadRuleState struct {
	WorkloadRuleArgs
}

// WorkloadRule is the resource implementation.
type WorkloadRule struct{}

// ---------- CRUD ----------

func (w *WorkloadRule) Create(ctx context.Context, req infer.CreateRequest[WorkloadRuleArgs]) (infer.CreateResponse[WorkloadRuleState], error) {
	if err := validateWorkloadRuleArgs(req.Inputs); err != nil {
		return infer.CreateResponse[WorkloadRuleState]{}, err
	}

	if err := validateContainerRules(req.Inputs.Containers); err != nil {
		return infer.CreateResponse[WorkloadRuleState]{}, err
	}
	if req.DryRun {
		return infer.CreateResponse[WorkloadRuleState]{Output: WorkloadRuleState{WorkloadRuleArgs: req.Inputs}}, nil
	}

	cs := clientset.Get()
	if cs == nil {
		return infer.CreateResponse[WorkloadRuleState]{}, fmt.Errorf("devzero: provider not configured (ClientSet is nil)")
	}

	resp, err := cs.RecommendationClient.UpsertManualWorkloadRule(ctx, connect.NewRequest(ruleArgsToUpsertRequest(cs.TeamID, req.Inputs, true)))
	if err != nil {
		return infer.CreateResponse[WorkloadRuleState]{}, fmt.Errorf("UpsertManualWorkloadRule: %w", err)
	}
	if resp.Msg.Rule == nil {
		return infer.CreateResponse[WorkloadRuleState]{}, fmt.Errorf("UpsertManualWorkloadRule: empty response from server")
	}

	out := ruleProtoToArgs(resp.Msg.Rule)
	out.AutoGenerate = req.Inputs.AutoGenerate
	return infer.CreateResponse[WorkloadRuleState]{
		ID:     resp.Msg.Rule.RuleId,
		Output: WorkloadRuleState{WorkloadRuleArgs: out},
	}, nil
}

func (w *WorkloadRule) Read(ctx context.Context, req infer.ReadRequest[WorkloadRuleArgs, WorkloadRuleState]) (infer.ReadResponse[WorkloadRuleArgs, WorkloadRuleState], error) {
	cs := clientset.Get()
	if cs == nil {
		return infer.ReadResponse[WorkloadRuleArgs, WorkloadRuleState]{ID: req.ID, Inputs: req.Inputs, State: req.State},
			fmt.Errorf("devzero: provider not configured (ClientSet is nil)")
	}

	resp, err := cs.RecommendationClient.GetWorkloadRuleByID(ctx, connect.NewRequest(&apiv1.GetWorkloadRuleByIDRequest{
		TeamId: cs.TeamID,
		RuleId: req.ID,
	}))
	if err != nil {
		if isNotFound(err) {
			// Deleted out of band — drop from state.
			return infer.ReadResponse[WorkloadRuleArgs, WorkloadRuleState]{}, nil
		}
		return infer.ReadResponse[WorkloadRuleArgs, WorkloadRuleState]{ID: req.ID, Inputs: req.Inputs, State: req.State},
			fmt.Errorf("GetWorkloadRuleByID: %w", err)
	}
	if resp.Msg.Rule == nil {
		return infer.ReadResponse[WorkloadRuleArgs, WorkloadRuleState]{}, nil
	}

	updatedArgs := ruleProtoToArgs(resp.Msg.Rule)
	return infer.ReadResponse[WorkloadRuleArgs, WorkloadRuleState]{
		ID:     req.ID,
		Inputs: updatedArgs,
		State:  WorkloadRuleState{WorkloadRuleArgs: updatedArgs},
	}, nil
}

func (w *WorkloadRule) Update(ctx context.Context, req infer.UpdateRequest[WorkloadRuleArgs, WorkloadRuleState]) (infer.UpdateResponse[WorkloadRuleState], error) {
	if err := validateWorkloadRuleArgs(req.Inputs); err != nil {
		return infer.UpdateResponse[WorkloadRuleState]{}, err
	}

	if err := validateContainerRules(req.Inputs.Containers); err != nil {
		return infer.UpdateResponse[WorkloadRuleState]{}, err
	}
	if req.DryRun {
		return infer.UpdateResponse[WorkloadRuleState]{Output: WorkloadRuleState{WorkloadRuleArgs: req.Inputs}}, nil
	}

	cs := clientset.Get()
	if cs == nil {
		return infer.UpdateResponse[WorkloadRuleState]{}, fmt.Errorf("devzero: provider not configured (ClientSet is nil)")
	}

	resp, err := cs.RecommendationClient.UpsertManualWorkloadRule(ctx, connect.NewRequest(ruleArgsToUpsertRequest(cs.TeamID, req.Inputs, false)))
	if err != nil {
		return infer.UpdateResponse[WorkloadRuleState]{}, fmt.Errorf("UpsertManualWorkloadRule: %w", err)
	}
	if resp.Msg.Rule == nil {
		return infer.UpdateResponse[WorkloadRuleState]{}, fmt.Errorf("UpsertManualWorkloadRule: empty response from server")
	}

	// disabled cannot be sent through the upsert on update; use the toggle RPC.
	wantDisabled := req.Inputs.Disabled != nil && *req.Inputs.Disabled
	haveDisabled := req.State.Disabled != nil && *req.State.Disabled
	if wantDisabled != haveDisabled {
		toggleResp, err := cs.RecommendationClient.ToggleWorkloadRuleDisabled(ctx, connect.NewRequest(&apiv1.ToggleWorkloadRuleDisabledRequest{
			TeamId:   cs.TeamID,
			RuleId:   resp.Msg.Rule.RuleId,
			Disabled: wantDisabled,
		}))
		if err != nil {
			return infer.UpdateResponse[WorkloadRuleState]{}, fmt.Errorf("ToggleWorkloadRuleDisabled: %w", err)
		}
		if toggleResp.Msg.Rule != nil {
			resp.Msg.Rule.Disabled = toggleResp.Msg.Rule.Disabled
		} else {
			resp.Msg.Rule.Disabled = wantDisabled
		}
	}

	out := ruleProtoToArgs(resp.Msg.Rule)
	out.AutoGenerate = req.Inputs.AutoGenerate
	return infer.UpdateResponse[WorkloadRuleState]{
		Output: WorkloadRuleState{WorkloadRuleArgs: out},
	}, nil
}

// Diff implements infer.CustomDiff. The upsert API keys workload rules on
// (clusterId, namespace, kind, name): changing any of them through Update
// would create a second rule server-side while the Pulumi ID kept pointing at
// the old one. Mark those fields as requiring a replacement instead.
func (w *WorkloadRule) Diff(_ context.Context, req infer.DiffRequest[WorkloadRuleArgs, WorkloadRuleState]) (infer.DiffResponse, error) {
	replaceOn := map[string]bool{
		"clusterId": true,
		"namespace": true,
		"kind":      true,
		"name":      true,
	}

	diff := map[string]prov.PropertyDiff{}
	oldArgs := reflect.ValueOf(req.State.WorkloadRuleArgs)
	newArgs := reflect.ValueOf(req.Inputs)
	t := oldArgs.Type()
	for i := 0; i < t.NumField(); i++ {
		tag, ok := t.Field(i).Tag.Lookup("pulumi")
		if !ok {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if reflect.DeepEqual(oldArgs.Field(i).Interface(), newArgs.Field(i).Interface()) {
			continue
		}
		kind := prov.Update
		if replaceOn[name] {
			kind = prov.UpdateReplace
		}
		diff[name] = prov.PropertyDiff{Kind: kind, InputDiff: true}
	}

	return infer.DiffResponse{
		HasChanges:   len(diff) > 0,
		DetailedDiff: diff,
	}, nil
}

func (w *WorkloadRule) Delete(ctx context.Context, req infer.DeleteRequest[WorkloadRuleState]) (infer.DeleteResponse, error) {
	cs := clientset.Get()
	if cs == nil {
		return infer.DeleteResponse{}, fmt.Errorf("devzero: provider not configured (ClientSet is nil)")
	}

	_, err := cs.RecommendationClient.DeleteWorkloadRule(ctx, connect.NewRequest(&apiv1.DeleteWorkloadRuleRequest{
		TeamId: cs.TeamID,
		RuleId: req.ID,
	}))
	if err != nil && !isNotFound(err) {
		return infer.DeleteResponse{}, fmt.Errorf("DeleteWorkloadRule: %w", err)
	}
	return infer.DeleteResponse{}, nil
}

// ---------- proto conversion helpers ----------

// ruleArgsToUpsertRequest builds the upsert request. includeDisabled must be
// true only on Create: the server rejects fields.disabled when updating an
// existing rule (ToggleWorkloadRuleDisabled is the update path).
func ruleArgsToUpsertRequest(teamID string, a WorkloadRuleArgs, includeDisabled bool) *apiv1.UpsertManualWorkloadRuleRequest {
	// Always attribute this write to the IaC provider. Only MANUAL and IAC
	// may be sent; an IaC-managed rule rejects writes from any other manager.
	req := &apiv1.UpsertManualWorkloadRuleRequest{
		TeamId:    teamID,
		ClusterId: a.ClusterID,
		Namespace: a.Namespace,
		Kind:      a.Kind,
		Name:      a.Name,
		ManagedBy: apiv1.WorkloadRuleManager_WORKLOAD_RULE_MANAGER_IAC,
	}
	// AutoGenerate=true maps to RECOMMENDED mode: the server stamps its own
	// defaults and ignores Fields. AutoGenerate=false/nil maps to CUSTOM mode:
	// the user's field values are saved as given.
	if a.AutoGenerate != nil && *a.AutoGenerate {
		req.ConfigMode = apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_RECOMMENDED
		return req
	}
	req.ConfigMode = apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_CUSTOM
	req.Fields = &apiv1.ManualRuleFields{
		CpuRule:                   resourceRuleConfigToProto(a.CpuRule),
		MemoryRule:                resourceRuleConfigToProto(a.MemoryRule),
		EmergencyResponse:         emergencyResponseToProto(a.EmergencyResponse),
		ActionTriggers:            actionTriggersToProto(a.ActionTriggers),
		DetectionTriggers:         detectionTriggersToProto(a.DetectionTriggers),
		LiveMigrationEnabled:      a.LiveMigrationEnabled,
		UseInPlaceVerticalScaling: a.UseInPlaceVerticalScaling,
		Containers:                containerRuleConfigsToProto(a.Containers),
	}
	if a.CronSchedule != nil {
		req.Fields.CronSchedule = a.CronSchedule
	}
	if a.CooldownMinutes != nil {
		v := int32(*a.CooldownMinutes)
		req.Fields.CooldownMinutes = &v
	}
	if a.LookbackPeriodSeconds != nil {
		v := int32(*a.LookbackPeriodSeconds)
		req.Fields.LookbackPeriodSeconds = &v
	}
	if includeDisabled && a.Disabled != nil {
		req.Fields.Disabled = a.Disabled
	}
	return req
}

func ruleProtoToArgs(r *apiv1.WorkloadRule) WorkloadRuleArgs {
	// CPU/memory rules are now nested under DefaultContainer on the read path.
	// DefaultContainer.CpuRule/MemoryRule are *ContainerResourceConfig, so use
	// the container-scoped converter (not resourceRuleConfigFromProto).
	var cpuRule, memoryRule *ResourceRuleConfigArgs
	if r.DefaultContainer != nil {
		cpuRule = containerResourceConfigFromProto(r.DefaultContainer.CpuRule)
		memoryRule = containerResourceConfigFromProto(r.DefaultContainer.MemoryRule)
	}
	a := WorkloadRuleArgs{
		ClusterID:                 r.ClusterId,
		Namespace:                 r.Namespace,
		Kind:                      r.Kind,
		Name:                      r.Name,
		CpuRule:                   cpuRule,
		MemoryRule:                memoryRule,
		EmergencyResponse:         emergencyResponseFromProto(r.EmergencyResponse),
		ActionTriggers:            actionTriggersFromProto(r.ActionTriggers),
		DetectionTriggers:         detectionTriggersFromProto(r.DetectionTriggers),
		LiveMigrationEnabled:      r.LiveMigrationEnabled,
		UseInPlaceVerticalScaling: r.UseInPlaceVerticalScaling,
		Containers:                containerRuleConfigsFromProto(r.Containers),
	}
	if r.Disabled {
		a.Disabled = truePtr()
	}
	if r.LookbackPeriodSeconds != nil {
		v := int(*r.LookbackPeriodSeconds)
		a.LookbackPeriodSeconds = &v
	}
	if r.CronSchedule != nil {
		a.CronSchedule = r.CronSchedule
	}
	if r.CooldownMinutes != nil {
		v := int(*r.CooldownMinutes)
		a.CooldownMinutes = &v
	}
	// Round-trip AutoGenerate via ConfigMode. RECOMMENDED = server-generated
	// defaults (old AutoGenerate=true); CUSTOM = user-specified values (old
	// AutoGenerate=false). Unspecified leaves AutoGenerate nil so Pulumi does
	// not flag a spurious diff on rules created before this field existed.
	switch r.ConfigMode {
	case apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_RECOMMENDED:
		autoGen := true
		a.AutoGenerate = &autoGen
	case apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_CUSTOM:
		autoGen := false
		a.AutoGenerate = &autoGen
	}
	return a
}

// rejectRemovedRuleFields returns an error if any resource rule field that is
// no longer accepted by the API is set. These fields were removed from
// ResourceRuleConfig in the proto; setting them is silently dropped and causes
// permanent drift in pulumi preview. We reject them explicitly so the user
// gets a clear error rather than a confusing no-op.
func rejectRemovedRuleFields(r *ResourceRuleConfigArgs) error {
	if r != nil && (r.MaxScaleUpPercent != nil || r.MaxScaleDownPercent != nil || r.InitialRequest != nil || r.InitialLimit != nil) {
		return fmt.Errorf("devzero: maxScaleUpPercent, maxScaleDownPercent, initialRequest, and initialLimit are no longer supported by the API; remove them from your configuration")
	}
	return nil
}

func validateContainerRules(cs []ContainerResourceRuleConfigArgs) error {
	for _, c := range cs {
		for _, r := range []*ResourceRuleConfigArgs{c.CpuRule, c.MemoryRule, c.GpuRule} {
			if err := rejectRemovedRuleFields(r); err != nil {
				return fmt.Errorf("container %q: %w", c.ContainerName, err)
			}
		}
	}
	return nil
}

func resourceRuleConfigToProto(r *ResourceRuleConfigArgs) *apiv1.ResourceRuleConfig {
	if r == nil {
		return nil
	}
	p := &apiv1.ResourceRuleConfig{
		Enabled:                 r.Enabled,
		LimitsAdjustmentEnabled: r.LimitsAdjustmentEnabled,
		LimitsRemovalEnabled:    r.LimitsRemovalEnabled,
	}
	if r.MinRequest != nil {
		v := int64(*r.MinRequest)
		p.MinRequest = &v
	}
	if r.MaxRequest != nil {
		v := int64(*r.MaxRequest)
		p.MaxRequest = &v
	}
	if r.LimitMultiplier != nil {
		v := float32(*r.LimitMultiplier)
		p.LimitMultiplier = &v
	}
	if r.TargetPercentile != nil {
		v := float32(*r.TargetPercentile)
		p.TargetPercentile = &v
	}
	// MaxScaleUpPercent, MaxScaleDownPercent, InitialRequest, and InitialLimit
	// were removed from ResourceRuleConfig in the proto. The provider still holds
	// these fields for backward state compatibility but no longer writes them here.
	p.FloorPercent = intPtrToInt64Ptr(r.FloorPercent)
	p.CeilingPercent = intPtrToInt64Ptr(r.CeilingPercent)
	p.LimitFloorPercent = intPtrToInt64Ptr(r.LimitFloorPercent)
	p.LimitCeilingPercent = intPtrToInt64Ptr(r.LimitCeilingPercent)
	p.RequestUseRss = r.RequestUseRss
	p.LimitUseRss = r.LimitUseRss
	return p
}

func resourceRuleConfigFromProto(p *apiv1.ResourceRuleConfig) *ResourceRuleConfigArgs {
	if p == nil {
		return nil
	}
	r := &ResourceRuleConfigArgs{
		Enabled:                 p.Enabled,
		LimitsAdjustmentEnabled: p.LimitsAdjustmentEnabled,
		LimitsRemovalEnabled:    p.LimitsRemovalEnabled,
	}
	if p.MinRequest != nil {
		v := int(*p.MinRequest)
		r.MinRequest = &v
	}
	if p.MaxRequest != nil {
		v := int(*p.MaxRequest)
		r.MaxRequest = &v
	}
	if p.LimitMultiplier != nil {
		v := f32to64(*p.LimitMultiplier)
		r.LimitMultiplier = &v
	}
	if p.TargetPercentile != nil {
		v := f32to64(*p.TargetPercentile)
		r.TargetPercentile = &v
	}
	// MaxScaleUpPercent, MaxScaleDownPercent, InitialRequest, and InitialLimit
	// are no longer on ResourceRuleConfig in the proto. The provider fields
	// remain for backward state compatibility but are not populated here.
	r.FloorPercent = int64PtrToIntPtr(p.FloorPercent)
	r.CeilingPercent = int64PtrToIntPtr(p.CeilingPercent)
	r.LimitFloorPercent = int64PtrToIntPtr(p.LimitFloorPercent)
	r.LimitCeilingPercent = int64PtrToIntPtr(p.LimitCeilingPercent)
	r.RequestUseRss = p.RequestUseRss
	r.LimitUseRss = p.LimitUseRss
	return r
}


func hpaBehaviorToProto(b *HPABehaviorArgs) *apiv1.HPABehavior {
	if b == nil {
		return nil
	}
	return &apiv1.HPABehavior{
		ScaleUp:   hpaScalingRulesToProto(b.ScaleUp),
		ScaleDown: hpaScalingRulesToProto(b.ScaleDown),
	}
}

func hpaBehaviorFromProto(p *apiv1.HPABehavior) *HPABehaviorArgs {
	if p == nil {
		return nil
	}
	return &HPABehaviorArgs{
		ScaleUp:   hpaScalingRulesFromProto(p.ScaleUp),
		ScaleDown: hpaScalingRulesFromProto(p.ScaleDown),
	}
}

func hpaScalingRulesToProto(r *HPAScalingRulesArgs) *apiv1.HPAScalingRules {
	if r == nil {
		return nil
	}
	p := &apiv1.HPAScalingRules{
		StabilizationWindowSeconds: int32(r.StabilizationWindowSeconds),
		SelectPolicy:               r.SelectPolicy,
	}
	for _, pol := range r.Policies {
		p.Policies = append(p.Policies, &apiv1.HPAScalingPolicy{
			Type:          pol.Type,
			Value:         int32(pol.Value),
			PeriodSeconds: int32(pol.PeriodSeconds),
		})
	}
	return p
}

func hpaScalingRulesFromProto(p *apiv1.HPAScalingRules) *HPAScalingRulesArgs {
	if p == nil {
		return nil
	}
	r := &HPAScalingRulesArgs{
		StabilizationWindowSeconds: int(p.StabilizationWindowSeconds),
		SelectPolicy:               p.SelectPolicy,
	}
	for _, pol := range p.Policies {
		if pol == nil {
			continue
		}
		r.Policies = append(r.Policies, HPAScalingPolicyArgs{
			Type:          pol.Type,
			Value:         int(pol.Value),
			PeriodSeconds: int(pol.PeriodSeconds),
		})
	}
	return r
}

func emergencyResponseToProto(e *EmergencyResponseConfigArgs) *apiv1.EmergencyResponseConfig {
	if e == nil {
		return nil
	}
	return &apiv1.EmergencyResponseConfig{
		OomEnabled:              e.OomEnabled,
		OomMemoryMultiplier:     float32(e.OomMemoryMultiplier),
		OomMaxReactions:         int32(e.OomMaxReactions),
		OomCooldownSeconds:      int32(e.OomCooldownSeconds),
		CpuThrottlingEnabled:    e.CpuThrottlingEnabled,
		CpuThrottlingThreshold:  float32(e.CpuThrottlingThreshold),
		CpuThrottlingMultiplier: float32(e.CpuThrottlingMultiplier),
	}
}

func emergencyResponseFromProto(p *apiv1.EmergencyResponseConfig) *EmergencyResponseConfigArgs {
	if p == nil {
		return nil
	}
	return &EmergencyResponseConfigArgs{
		OomEnabled:              p.OomEnabled,
		OomMemoryMultiplier:     f32to64(p.OomMemoryMultiplier),
		OomMaxReactions:         int(p.OomMaxReactions),
		OomCooldownSeconds:      int(p.OomCooldownSeconds),
		CpuThrottlingEnabled:    p.CpuThrottlingEnabled,
		CpuThrottlingThreshold:  f32to64(p.CpuThrottlingThreshold),
		CpuThrottlingMultiplier: f32to64(p.CpuThrottlingMultiplier),
	}
}

func containerRuleConfigsToProto(cs []ContainerResourceRuleConfigArgs) []*apiv1.ContainerResourceRuleConfig {
	if len(cs) == 0 {
		return nil
	}
	result := make([]*apiv1.ContainerResourceRuleConfig, len(cs))
	for i, c := range cs {
		result[i] = &apiv1.ContainerResourceRuleConfig{
			ContainerName: c.ContainerName,
			CpuRule:       containerResourceConfigToProto(c.CpuRule),
			MemoryRule:    containerResourceConfigToProto(c.MemoryRule),
			GpuRule:       containerResourceConfigToProto(c.GpuRule),
		}
	}
	return result
}

func containerRuleConfigsFromProto(ps []*apiv1.ContainerResourceRuleConfig) []ContainerResourceRuleConfigArgs {
	if len(ps) == 0 {
		return nil
	}
	result := make([]ContainerResourceRuleConfigArgs, len(ps))
	for i, p := range ps {
		result[i] = ContainerResourceRuleConfigArgs{
			ContainerName: p.ContainerName,
			CpuRule:       containerResourceConfigFromProto(p.CpuRule),
			MemoryRule:    containerResourceConfigFromProto(p.MemoryRule),
			GpuRule:       containerResourceConfigFromProto(p.GpuRule),
		}
	}
	return result
}

// containerResourceConfigToProto maps ResourceRuleConfigArgs to the proto ContainerResourceConfig
// (a subset type used inside ContainerResourceRuleConfig).
func containerResourceConfigToProto(r *ResourceRuleConfigArgs) *apiv1.ContainerResourceConfig {
	if r == nil {
		return nil
	}
	p := &apiv1.ContainerResourceConfig{
		Enabled:                 r.Enabled,
		LimitsAdjustmentEnabled: r.LimitsAdjustmentEnabled,
		LimitsRemovalEnabled:    r.LimitsRemovalEnabled,
	}
	if r.MinRequest != nil {
		v := int64(*r.MinRequest)
		p.MinRequest = &v
	}
	if r.MaxRequest != nil {
		v := int64(*r.MaxRequest)
		p.MaxRequest = &v
	}
	if r.LimitMultiplier != nil {
		v := float32(*r.LimitMultiplier)
		p.LimitMultiplier = &v
	}
	if r.TargetPercentile != nil {
		v := float32(*r.TargetPercentile)
		p.TargetPercentile = &v
	}
	p.FloorPercent = intPtrToInt64Ptr(r.FloorPercent)
	p.CeilingPercent = intPtrToInt64Ptr(r.CeilingPercent)
	p.LimitFloorPercent = intPtrToInt64Ptr(r.LimitFloorPercent)
	p.LimitCeilingPercent = intPtrToInt64Ptr(r.LimitCeilingPercent)
	p.RequestUseRss = r.RequestUseRss
	p.LimitUseRss = r.LimitUseRss
	return p
}

func containerResourceConfigFromProto(p *apiv1.ContainerResourceConfig) *ResourceRuleConfigArgs {
	if p == nil {
		return nil
	}
	r := &ResourceRuleConfigArgs{
		Enabled:                 p.Enabled,
		LimitsAdjustmentEnabled: p.LimitsAdjustmentEnabled,
		LimitsRemovalEnabled:    p.LimitsRemovalEnabled,
	}
	if p.MinRequest != nil {
		v := int(*p.MinRequest)
		r.MinRequest = &v
	}
	if p.MaxRequest != nil {
		v := int(*p.MaxRequest)
		r.MaxRequest = &v
	}
	if p.LimitMultiplier != nil {
		v := f32to64(*p.LimitMultiplier)
		r.LimitMultiplier = &v
	}
	if p.TargetPercentile != nil {
		v := f32to64(*p.TargetPercentile)
		r.TargetPercentile = &v
	}
	r.FloorPercent = int64PtrToIntPtr(p.FloorPercent)
	r.CeilingPercent = int64PtrToIntPtr(p.CeilingPercent)
	r.LimitFloorPercent = int64PtrToIntPtr(p.LimitFloorPercent)
	r.LimitCeilingPercent = int64PtrToIntPtr(p.LimitCeilingPercent)
	r.RequestUseRss = p.RequestUseRss
	r.LimitUseRss = p.LimitUseRss
	return r
}
