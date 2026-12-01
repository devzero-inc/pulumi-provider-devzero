package resources

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/pulumi/pulumi-go-provider/infer"

	apiv1 "github.com/devzero-inc/pulumi-provider-devzero/internal/gen/api/v1"
	"github.com/devzero-inc/pulumi-provider-devzero/provider/pkg/clientset"
)

// StringSetSelectorArgs is an include/exclude selector for a set of string values.
type StringSetSelectorArgs struct {
	In    []string `pulumi:"in,optional"`
	NotIn []string `pulumi:"notIn,optional"`
}

// Annotate provides SDK documentation for StringSetSelectorArgs fields.
func (s *StringSetSelectorArgs) Annotate(a infer.Annotator) {
	a.Describe(&s.In, "Values to include. If non-empty, the value must match one entry.")
	a.Describe(&s.NotIn, "Values to exclude. Always excluded regardless of In.")
}

// JVMHeapRuleConfigArgs configures JVM heap sizing for a WorkloadOptimizationPolicy.
type JVMHeapRuleConfigArgs struct {
	Enabled                bool     `pulumi:"enabled,optional"`
	TargetPercentile       *float64 `pulumi:"targetPercentile,optional"`
	HeadroomMultiplier     *float64 `pulumi:"headroomMultiplier,optional"`
	NonHeapOverheadPercent *float64 `pulumi:"nonHeapOverheadPercent,optional"`
	NonHeapOverheadBytes   *int     `pulumi:"nonHeapOverheadBytes,optional"`
	MinHeapBytes           *int     `pulumi:"minHeapBytes,optional"`
	MaxHeapBytes           *int     `pulumi:"maxHeapBytes,optional"`
	PreferContainerSupport bool     `pulumi:"preferContainerSupport,optional"`
}

// Annotate provides SDK documentation for JVMHeapRuleConfigArgs fields.
func (j *JVMHeapRuleConfigArgs) Annotate(a infer.Annotator) {
	a.Describe(&j.Enabled, "Whether JVM heap optimization is enabled.")
	a.Describe(&j.TargetPercentile, "Target percentile for heap sizing (0.0–1.0).")
	a.Describe(&j.HeadroomMultiplier, "Multiplier applied on top of the target percentile for safety headroom.")
	a.Describe(&j.NonHeapOverheadPercent, "Non-heap overhead as a fraction of heap (e.g. 0.1 = 10%).")
	a.Describe(&j.NonHeapOverheadBytes, "Non-heap overhead in bytes (alternative to percent).")
	a.Describe(&j.MinHeapBytes, "Minimum heap size in bytes.")
	a.Describe(&j.MaxHeapBytes, "Maximum heap size in bytes.")
	a.Describe(&j.PreferContainerSupport, "Prefer container-aware GC tuning flags (-XX:+UseContainerSupport).")
}

// WorkloadOptimizationPolicyArgs are the user-configurable inputs for a WorkloadOptimizationPolicy resource.
type WorkloadOptimizationPolicyArgs struct {
	Name        string  `pulumi:"name"`
	Description *string `pulumi:"description,optional"`
	Disabled    bool    `pulumi:"disabled,optional"`
	ClusterIds  []string `pulumi:"clusterIds,optional"`

	// Targeting selectors
	NamespaceSelector *StringSetSelectorArgs `pulumi:"namespaceSelector,optional"`
	KindSelector      *StringSetSelectorArgs `pulumi:"kindSelector,optional"`
	LabelSelector     *LabelSelectorArgs     `pulumi:"labelSelector,optional"`
	NamePattern       *NamePatternArgs       `pulumi:"namePattern,optional"`
	NamespacePattern  *NamePatternArgs       `pulumi:"namespacePattern,optional"`

	// Triggers & scheduling
	ActionTriggers    []string `pulumi:"actionTriggers,optional"`
	CronSchedule      *string  `pulumi:"cronSchedule,optional"`
	CooldownMinutes   *int     `pulumi:"cooldownMinutes,optional"`
	DetectionTriggers []string `pulumi:"detectionTriggers,optional"`

	// Scheduler settings
	LiveMigrationEnabled            bool `pulumi:"liveMigrationEnabled,optional"`
	UseInPlaceVerticalScaling       bool `pulumi:"useInPlaceVerticalScaling,optional"`
	AllowInPlaceMemoryLimitDecrease bool `pulumi:"allowInPlaceMemoryLimitDecrease,optional"`
	HpaEnabled                      bool `pulumi:"hpaEnabled,optional"`

	// Ownership / config mode
	TakeOverOwned    bool   `pulumi:"takeOverOwned,optional"`
	TakeOverExternal bool   `pulumi:"takeOverExternal,optional"`
	ConfigMode       string `pulumi:"configMode,optional"`

	// Metrics lookback
	LookbackPeriodSeconds *int `pulumi:"lookbackPeriodSeconds,optional"`

	// Resource optimization settings
	CpuRule                      *ResourceRuleConfigArgs      `pulumi:"cpuRule,optional"`
	MemoryRule                   *ResourceRuleConfigArgs      `pulumi:"memoryRule,optional"`
	JvmHeapRule                  *JVMHeapRuleConfigArgs       `pulumi:"jvmHeapRule,optional"`
	JvmCpuStartupFloorMillicores *int                         `pulumi:"jvmCpuStartupFloorMillicores,optional"`
	EmergencyResponse            *EmergencyResponseConfigArgs `pulumi:"emergencyResponse,optional"`

	// Generic optimization tuning
	MinChangePercent             *float64 `pulumi:"minChangePercent,optional"`
	EnablePmaxProtection         *bool    `pulumi:"enablePmaxProtection,optional"`
	PmaxRatioThreshold           *float64 `pulumi:"pmaxRatioThreshold,optional"`
	CpuPmaxRatioThreshold        *float64 `pulumi:"cpuPmaxRatioThreshold,optional"`
	CpuStartupBoostEnabled       *bool    `pulumi:"cpuStartupBoostEnabled,optional"`
	CpuStartupSettleSeconds      *int     `pulumi:"cpuStartupSettleSeconds,optional"`
	CpuStartupMaxSeconds         *int     `pulumi:"cpuStartupMaxSeconds,optional"`
	HpaHandling                  string   `pulumi:"hpaHandling,optional"`
	HpaTargetHeadroomPercent     *float64 `pulumi:"hpaTargetHeadroomPercent,optional"`
}

// Annotate provides SDK documentation and defaults for WorkloadOptimizationPolicyArgs fields.
func (a *WorkloadOptimizationPolicyArgs) Annotate(ann infer.Annotator) {
	ann.Describe(&a.Name, "Human-friendly name for this optimization policy.")
	ann.Describe(&a.Description, "Optional description.")
	ann.Describe(&a.Disabled, "When true, the policy is disabled and no recommendations are generated.")
	ann.Describe(&a.ClusterIds, "List of cluster IDs this policy applies to.")
	ann.Describe(&a.NamespaceSelector, "Include/exclude selector for namespaces.")
	ann.Describe(&a.KindSelector, "Include/exclude selector for workload kinds (e.g. 'Deployment', 'StatefulSet').")
	ann.Describe(&a.LabelSelector, "Label selector for workloads.")
	ann.Describe(&a.NamePattern, "Regular expression pattern to match workload names.")
	ann.Describe(&a.NamespacePattern, "Regular expression pattern to match namespace names.")
	ann.Describe(&a.ActionTriggers, "Events that trigger a recommendation action. Valid: 'schedule', 'admission'.")
	ann.Describe(&a.CronSchedule, "Cron expression for scheduled actions (e.g. '0 2 * * *').")
	ann.Describe(&a.CooldownMinutes, "Minimum minutes between successive actions. Default: 360.")
	ann.Describe(&a.DetectionTriggers, "Events that trigger workload detection.")
	ann.Describe(&a.LiveMigrationEnabled, "When true, use CRIU live migration instead of pod eviction.")
	ann.Describe(&a.UseInPlaceVerticalScaling, "When true, use in-place vertical scaling (IPVS) where supported.")
	ann.Describe(&a.AllowInPlaceMemoryLimitDecrease, "Allow in-place memory limit decrease (requires useInPlaceVerticalScaling).")
	ann.Describe(&a.HpaEnabled, "When true, HPA management is enabled for matching workloads.")
	ann.Describe(&a.TakeOverOwned, "When true, claim workloads already owned by another policy.")
	ann.Describe(&a.TakeOverExternal, "When true, claim workloads owned by an external/CRD provider.")
	ann.Describe(&a.ConfigMode, "Rule config mode: 'recommended' or 'custom'. Empty means unspecified (server default).")
	ann.Describe(&a.LookbackPeriodSeconds, "Metrics lookback window in seconds. Default: 7 days.")
	ann.Describe(&a.CpuRule, "CPU vertical scaling configuration.")
	ann.Describe(&a.MemoryRule, "Memory vertical scaling configuration.")
	ann.Describe(&a.JvmHeapRule, "JVM heap optimization configuration.")
	ann.Describe(&a.JvmCpuStartupFloorMillicores, "Minimum CPU millicores during JVM startup.")
	ann.Describe(&a.EmergencyResponse, "Emergency response configuration for resource pressure events.")
	ann.Describe(&a.MinChangePercent, "Minimum percent change required before a new recommendation is applied.")
	ann.Describe(&a.EnablePmaxProtection, "Enable pmax (peak-max) protection to avoid OOM from burst load.")
	ann.Describe(&a.PmaxRatioThreshold, "Memory pmax ratio threshold (0.0–1.0) used for pmax protection.")
	ann.Describe(&a.CpuPmaxRatioThreshold, "CPU pmax ratio threshold (0.0–1.0) used for pmax protection.")
	ann.Describe(&a.CpuStartupBoostEnabled, "Enable CPU startup boost to allow temporary higher CPU on pod start.")
	ann.Describe(&a.CpuStartupSettleSeconds, "Seconds after pod start before startup boost expires.")
	ann.Describe(&a.CpuStartupMaxSeconds, "Maximum seconds startup boost is allowed to run.")
	ann.Describe(&a.HpaHandling, "How to size a workload that has a customer HPA. One of: 'size_normally', 'clamp_to_target', 'skip_scaled_resource', 'skip_workload'.")
	ann.Describe(&a.HpaTargetHeadroomPercent, "Headroom below HPA target when hpaHandling is 'clamp_to_target' (percent, 0–90). Default: 20.")
}

// WorkloadOptimizationPolicyState is the full persisted state.
type WorkloadOptimizationPolicyState struct {
	WorkloadOptimizationPolicyArgs
}

// WorkloadOptimizationPolicy manages a DevZero MPA v2 cluster-level optimization policy.
type WorkloadOptimizationPolicy struct{}

// Create creates a new WorkloadOptimizationPolicy via the API.
func (w *WorkloadOptimizationPolicy) Create(
	ctx context.Context,
	req infer.CreateRequest[WorkloadOptimizationPolicyArgs],
) (infer.CreateResponse[WorkloadOptimizationPolicyState], error) {
	if req.DryRun {
		return infer.CreateResponse[WorkloadOptimizationPolicyState]{
			Output: WorkloadOptimizationPolicyState{req.Inputs},
		}, nil
	}

	cs := clientset.Get()
	if cs == nil {
		return infer.CreateResponse[WorkloadOptimizationPolicyState]{},
			fmt.Errorf("devzero: provider not configured")
	}

	protoReq, err := argsToCreateWOPRequest(cs.TeamID, req.Inputs)
	if err != nil {
		return infer.CreateResponse[WorkloadOptimizationPolicyState]{}, err
	}

	resp, err := cs.RecommendationClient.CreateWorkloadOptimizationPolicy(ctx,
		connect.NewRequest(protoReq))
	if err != nil {
		return infer.CreateResponse[WorkloadOptimizationPolicyState]{},
			fmt.Errorf("CreateWorkloadOptimizationPolicy: %w", err)
	}

	return infer.CreateResponse[WorkloadOptimizationPolicyState]{
		ID:     resp.Msg.Policy.Id,
		Output: wopProtoToState(resp.Msg.Policy),
	}, nil
}

// Read fetches the current state of a WorkloadOptimizationPolicy from the API.
func (w *WorkloadOptimizationPolicy) Read(
	ctx context.Context,
	req infer.ReadRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState],
) (infer.ReadResponse[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState], error) {
	cs := clientset.Get()
	if cs == nil {
		return infer.ReadResponse[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{},
			fmt.Errorf("devzero: provider not configured")
	}

	resp, err := cs.RecommendationClient.GetWorkloadOptimizationPolicy(ctx,
		connect.NewRequest(&apiv1.GetWorkloadOptimizationPolicyRequest{
			TeamId:   cs.TeamID,
			PolicyId: req.ID,
		}))
	if err != nil {
		if isNotFound(err) {
			return infer.ReadResponse[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{}, nil
		}
		return infer.ReadResponse[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{},
			fmt.Errorf("GetWorkloadOptimizationPolicy: %w", err)
	}

	state := wopProtoToState(resp.Msg.Policy)
	return infer.ReadResponse[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState]{
		ID:     req.ID,
		Inputs: state.WorkloadOptimizationPolicyArgs,
		State:  state,
	}, nil
}

// Update applies changes to an existing WorkloadOptimizationPolicy.
func (w *WorkloadOptimizationPolicy) Update(
	ctx context.Context,
	req infer.UpdateRequest[WorkloadOptimizationPolicyArgs, WorkloadOptimizationPolicyState],
) (infer.UpdateResponse[WorkloadOptimizationPolicyState], error) {
	if req.DryRun {
		return infer.UpdateResponse[WorkloadOptimizationPolicyState]{
			Output: WorkloadOptimizationPolicyState{req.Inputs},
		}, nil
	}

	cs := clientset.Get()
	if cs == nil {
		return infer.UpdateResponse[WorkloadOptimizationPolicyState]{},
			fmt.Errorf("devzero: provider not configured")
	}

	protoReq, err := argsToUpdateWOPRequest(cs.TeamID, req.ID, req.Inputs)
	if err != nil {
		return infer.UpdateResponse[WorkloadOptimizationPolicyState]{}, err
	}

	resp, err := cs.RecommendationClient.UpdateWorkloadOptimizationPolicy(ctx,
		connect.NewRequest(protoReq))
	if err != nil {
		return infer.UpdateResponse[WorkloadOptimizationPolicyState]{},
			fmt.Errorf("UpdateWorkloadOptimizationPolicy: %w", err)
	}

	out := wopProtoToState(resp.Msg.Policy)

	// disabled is not part of UpdateWorkloadOptimizationPolicyRequest; use the
	// dedicated toggle RPC when the value changes.
	if req.Inputs.Disabled != out.Disabled {
		tResp, err := cs.RecommendationClient.ToggleWorkloadOptimizationPolicyDisabled(ctx,
			connect.NewRequest(&apiv1.ToggleWorkloadOptimizationPolicyDisabledRequest{
				TeamId:   cs.TeamID,
				PolicyId: req.ID,
				Disabled: req.Inputs.Disabled,
			}))
		if err != nil {
			return infer.UpdateResponse[WorkloadOptimizationPolicyState]{},
				fmt.Errorf("ToggleWorkloadOptimizationPolicyDisabled: %w", err)
		}
		out = wopProtoToState(tResp.Msg.Policy)
	}

	return infer.UpdateResponse[WorkloadOptimizationPolicyState]{Output: out}, nil
}

// Delete removes a WorkloadOptimizationPolicy via the API.
func (w *WorkloadOptimizationPolicy) Delete(
	ctx context.Context,
	req infer.DeleteRequest[WorkloadOptimizationPolicyState],
) error {
	cs := clientset.Get()
	if cs == nil {
		return fmt.Errorf("devzero: provider not configured")
	}

	_, err := cs.RecommendationClient.DeleteWorkloadOptimizationPolicy(ctx,
		connect.NewRequest(&apiv1.DeleteWorkloadOptimizationPolicyRequest{
			TeamId:   cs.TeamID,
			PolicyId: req.ID,
		}))
	if err != nil && !isNotFound(err) {
		return fmt.Errorf("DeleteWorkloadOptimizationPolicy: %w", err)
	}
	return nil
}

// --- Mapper helpers ---

func stringSetSelectorToProto(s *StringSetSelectorArgs) *apiv1.StringSetSelector {
	if s == nil {
		return nil
	}
	return &apiv1.StringSetSelector{
		In:    s.In,
		NotIn: s.NotIn,
	}
}

func stringSetSelectorFromProto(p *apiv1.StringSetSelector) *StringSetSelectorArgs {
	if p == nil {
		return nil
	}
	return &StringSetSelectorArgs{
		In:    p.In,
		NotIn: p.NotIn,
	}
}

func jvmHeapRuleToProto(j *JVMHeapRuleConfigArgs) *apiv1.JVMHeapRuleConfig {
	if j == nil {
		return nil
	}
	cfg := &apiv1.JVMHeapRuleConfig{
		Enabled:                j.Enabled,
		PreferContainerSupport: j.PreferContainerSupport,
	}
	if j.TargetPercentile != nil {
		v := float32(*j.TargetPercentile)
		cfg.TargetPercentile = &v
	}
	if j.HeadroomMultiplier != nil {
		v := float32(*j.HeadroomMultiplier)
		cfg.HeadroomMultiplier = &v
	}
	if j.NonHeapOverheadPercent != nil {
		v := float32(*j.NonHeapOverheadPercent)
		cfg.NonHeapOverheadPercent = &v
	}
	if j.NonHeapOverheadBytes != nil {
		v := int64(*j.NonHeapOverheadBytes)
		cfg.NonHeapOverheadBytes = &v
	}
	if j.MinHeapBytes != nil {
		v := int64(*j.MinHeapBytes)
		cfg.MinHeapBytes = &v
	}
	if j.MaxHeapBytes != nil {
		v := int64(*j.MaxHeapBytes)
		cfg.MaxHeapBytes = &v
	}
	return cfg
}

func jvmHeapRuleFromProto(p *apiv1.JVMHeapRuleConfig) *JVMHeapRuleConfigArgs {
	if p == nil {
		return nil
	}
	j := &JVMHeapRuleConfigArgs{
		Enabled:                p.Enabled,
		PreferContainerSupport: p.PreferContainerSupport,
	}
	if p.TargetPercentile != nil {
		v := float64(*p.TargetPercentile)
		j.TargetPercentile = &v
	}
	if p.HeadroomMultiplier != nil {
		v := float64(*p.HeadroomMultiplier)
		j.HeadroomMultiplier = &v
	}
	if p.NonHeapOverheadPercent != nil {
		v := float64(*p.NonHeapOverheadPercent)
		j.NonHeapOverheadPercent = &v
	}
	if p.NonHeapOverheadBytes != nil {
		v := int(*p.NonHeapOverheadBytes)
		j.NonHeapOverheadBytes = &v
	}
	if p.MinHeapBytes != nil {
		v := int(*p.MinHeapBytes)
		j.MinHeapBytes = &v
	}
	if p.MaxHeapBytes != nil {
		v := int(*p.MaxHeapBytes)
		j.MaxHeapBytes = &v
	}
	return j
}

func argsToWOPSettings(a WorkloadOptimizationPolicyArgs) *apiv1.GenericOptimizationSettings {
	hasSettings := a.CpuRule != nil || a.MemoryRule != nil ||
		a.JvmHeapRule != nil || a.JvmCpuStartupFloorMillicores != nil ||
		a.EmergencyResponse != nil || a.MinChangePercent != nil ||
		a.EnablePmaxProtection != nil || a.PmaxRatioThreshold != nil ||
		a.CpuPmaxRatioThreshold != nil || a.CpuStartupBoostEnabled != nil ||
		a.CpuStartupSettleSeconds != nil || a.CpuStartupMaxSeconds != nil ||
		a.HpaHandling != "" || a.HpaTargetHeadroomPercent != nil
	if !hasSettings {
		return nil
	}
	s := &apiv1.GenericOptimizationSettings{}
	if a.CpuRule != nil {
		s.CpuRule = resourceRuleConfigToProto(a.CpuRule)
	}
	if a.MemoryRule != nil {
		s.MemoryRule = resourceRuleConfigToProto(a.MemoryRule)
	}
	if a.JvmHeapRule != nil {
		s.JvmHeapRule = jvmHeapRuleToProto(a.JvmHeapRule)
	}
	if a.JvmCpuStartupFloorMillicores != nil {
		v := int64(*a.JvmCpuStartupFloorMillicores)
		s.JvmCpuStartupFloorMillicores = &v
	}
	if a.EmergencyResponse != nil {
		s.EmergencyResponse = emergencyResponseToProto(a.EmergencyResponse)
	}
	if a.MinChangePercent != nil {
		v := float32(*a.MinChangePercent)
		s.MinChangePercent = &v
	}
	if a.EnablePmaxProtection != nil {
		v := *a.EnablePmaxProtection
		s.EnablePmaxProtection = &v
	}
	if a.PmaxRatioThreshold != nil {
		v := float32(*a.PmaxRatioThreshold)
		s.PmaxRatioThreshold = &v
	}
	if a.CpuPmaxRatioThreshold != nil {
		v := float32(*a.CpuPmaxRatioThreshold)
		s.CpuPmaxRatioThreshold = &v
	}
	if a.CpuStartupBoostEnabled != nil {
		v := *a.CpuStartupBoostEnabled
		s.CpuStartupBoostEnabled = &v
	}
	if a.CpuStartupSettleSeconds != nil {
		v := int32(*a.CpuStartupSettleSeconds)
		s.CpuStartupSettleSeconds = &v
	}
	if a.CpuStartupMaxSeconds != nil {
		v := int32(*a.CpuStartupMaxSeconds)
		s.CpuStartupMaxSeconds = &v
	}
	if a.HpaHandling != "" {
		v := hpaHandlingToProto(a.HpaHandling)
		s.HpaHandling = &v
	}
	if a.HpaTargetHeadroomPercent != nil {
		v := float32(*a.HpaTargetHeadroomPercent)
		s.HpaTargetHeadroomPercent = &v
	}
	return s
}

func argsToCreateWOPRequest(teamID string, a WorkloadOptimizationPolicyArgs) (*apiv1.CreateWorkloadOptimizationPolicyRequest, error) {
	actionTriggers := actionTriggersToProto(a.ActionTriggers)
	detectionTriggers := detectionTriggersToProto(a.DetectionTriggers)

	req := &apiv1.CreateWorkloadOptimizationPolicyRequest{
		TeamId:                          teamID,
		Name:                            a.Name,
		Description:                     a.Description,
		Disabled:                        a.Disabled,
		ClusterIds:                      a.ClusterIds,
		NamespaceSelector:               stringSetSelectorToProto(a.NamespaceSelector),
		ActionTriggers:                  actionTriggers,
		CronSchedule:                    a.CronSchedule,
		DetectionTriggers:               detectionTriggers,
		LiveMigrationEnabled:            a.LiveMigrationEnabled,
		UseInPlaceVerticalScaling:       a.UseInPlaceVerticalScaling,
		AllowInPlaceMemoryLimitDecrease: a.AllowInPlaceMemoryLimitDecrease,
		HpaEnabled:                      a.HpaEnabled,
		TakeOverOwned:                   a.TakeOverOwned,
		TakeOverExternal:                a.TakeOverExternal,
		ConfigMode:                      workloadConfigModeToProto(a.ConfigMode),
		KindSelector:                    stringSetSelectorToProto(a.KindSelector),
		LabelSelector:                   labelSelectorToProto(a.LabelSelector),
		NamePattern:                     namePatternToProto(a.NamePattern),
		NamespacePattern:                namePatternToProto(a.NamespacePattern),
		Settings:                        argsToWOPSettings(a),
	}
	if a.CooldownMinutes != nil {
		v := int32(*a.CooldownMinutes)
		req.CooldownMinutes = &v
	}
	if a.LookbackPeriodSeconds != nil {
		v := int32(*a.LookbackPeriodSeconds)
		req.LookbackPeriodSeconds = &v
	}
	return req, nil
}

func argsToUpdateWOPRequest(teamID, policyID string, a WorkloadOptimizationPolicyArgs) (*apiv1.UpdateWorkloadOptimizationPolicyRequest, error) {
	actionTriggers := actionTriggersToProto(a.ActionTriggers)
	detectionTriggers := detectionTriggersToProto(a.DetectionTriggers)

	req := &apiv1.UpdateWorkloadOptimizationPolicyRequest{
		TeamId:                          teamID,
		PolicyId:                        policyID,
		Name:                            &a.Name,
		Description:                     a.Description,
		ClusterIds:                      a.ClusterIds,
		NamespaceSelector:               stringSetSelectorToProto(a.NamespaceSelector),
		ActionTriggers:                  actionTriggers,
		CronSchedule:                    a.CronSchedule,
		DetectionTriggers:               detectionTriggers,
		LiveMigrationEnabled:            &a.LiveMigrationEnabled,
		UseInPlaceVerticalScaling:       &a.UseInPlaceVerticalScaling,
		AllowInPlaceMemoryLimitDecrease: &a.AllowInPlaceMemoryLimitDecrease,
		HpaEnabled:                      &a.HpaEnabled,
		TakeOverOwned:                   a.TakeOverOwned,
		TakeOverExternal:                a.TakeOverExternal,
		ConfigMode:                      workloadConfigModeToProto(a.ConfigMode),
		KindSelector:                    stringSetSelectorToProto(a.KindSelector),
		LabelSelector:                   labelSelectorToProto(a.LabelSelector),
		NamePattern:                     namePatternToProto(a.NamePattern),
		NamespacePattern:                namePatternToProto(a.NamespacePattern),
		Settings:                        argsToWOPSettings(a),
	}
	if a.CooldownMinutes != nil {
		v := int32(*a.CooldownMinutes)
		req.CooldownMinutes = &v
	}
	if a.LookbackPeriodSeconds != nil {
		v := int32(*a.LookbackPeriodSeconds)
		req.LookbackPeriodSeconds = &v
	}
	return req, nil
}

func wopProtoToState(p *apiv1.WorkloadOptimizationPolicyProto) WorkloadOptimizationPolicyState {
	args := WorkloadOptimizationPolicyArgs{
		Name:                            p.Name,
		Description:                     p.Description,
		Disabled:                        p.Disabled,
		ClusterIds:                      p.ClusterIds,
		NamespaceSelector:               stringSetSelectorFromProto(p.NamespaceSelector),
		ActionTriggers:                  actionTriggersFromProto(p.ActionTriggers),
		CronSchedule:                    p.CronSchedule,
		DetectionTriggers:               detectionTriggersFromProto(p.DetectionTriggers),
		LiveMigrationEnabled:            p.LiveMigrationEnabled,
		UseInPlaceVerticalScaling:       p.UseInPlaceVerticalScaling,
		AllowInPlaceMemoryLimitDecrease: p.AllowInPlaceMemoryLimitDecrease,
		HpaEnabled:                      p.HpaEnabled,
		TakeOverOwned:                   p.TakeOverOwned,
		TakeOverExternal:                p.TakeOverExternal,
		ConfigMode:                      workloadConfigModeFromProto(p.ConfigMode),
		KindSelector:                    stringSetSelectorFromProto(p.KindSelector),
		LabelSelector:                   labelSelectorFromProto(p.LabelSelector),
		NamePattern:                     namePatternFromProto(p.NamePattern),
		NamespacePattern:                namePatternFromProto(p.NamespacePattern),
		JvmHeapRule:                     jvmHeapRuleFromProto(p.JvmHeapRule),
		EmergencyResponse:               emergencyResponseFromProto(p.EmergencyResponse),
		HpaHandling:                     hpaHandlingFromProto(p.HpaHandling),
	}
	if p.CooldownMinutes != nil {
		v := int(*p.CooldownMinutes)
		args.CooldownMinutes = &v
	}
	if p.LookbackPeriodSeconds != nil {
		v := int(*p.LookbackPeriodSeconds)
		args.LookbackPeriodSeconds = &v
	}
	if p.JvmCpuStartupFloorMillicores != nil {
		v := int(*p.JvmCpuStartupFloorMillicores)
		args.JvmCpuStartupFloorMillicores = &v
	}
	if p.CpuRule != nil {
		args.CpuRule = resourceRuleConfigFromProto(p.CpuRule)
	}
	if p.MemoryRule != nil {
		args.MemoryRule = resourceRuleConfigFromProto(p.MemoryRule)
	}
	if p.MinChangePercent != nil {
		v := float64(*p.MinChangePercent)
		args.MinChangePercent = &v
	}
	if p.EnablePmaxProtection != nil {
		v := *p.EnablePmaxProtection
		args.EnablePmaxProtection = &v
	}
	if p.PmaxRatioThreshold != nil {
		v := float64(*p.PmaxRatioThreshold)
		args.PmaxRatioThreshold = &v
	}
	if p.CpuPmaxRatioThreshold != nil {
		v := float64(*p.CpuPmaxRatioThreshold)
		args.CpuPmaxRatioThreshold = &v
	}
	if p.CpuStartupBoostEnabled != nil {
		v := *p.CpuStartupBoostEnabled
		args.CpuStartupBoostEnabled = &v
	}
	if p.CpuStartupSettleSeconds != nil {
		v := int(*p.CpuStartupSettleSeconds)
		args.CpuStartupSettleSeconds = &v
	}
	if p.CpuStartupMaxSeconds != nil {
		v := int(*p.CpuStartupMaxSeconds)
		args.CpuStartupMaxSeconds = &v
	}
	if p.HpaTargetHeadroomPercent != nil {
		v := float64(*p.HpaTargetHeadroomPercent)
		args.HpaTargetHeadroomPercent = &v
	}
	return WorkloadOptimizationPolicyState{args}
}

func hpaHandlingToProto(s string) apiv1.HPAHandling {
	switch s {
	case "size_normally":
		return apiv1.HPAHandling_HPA_HANDLING_SIZE_NORMALLY
	case "clamp_to_target":
		return apiv1.HPAHandling_HPA_HANDLING_CLAMP_TO_TARGET
	case "skip_scaled_resource":
		return apiv1.HPAHandling_HPA_HANDLING_SKIP_SCALED_RESOURCE
	case "skip_workload":
		return apiv1.HPAHandling_HPA_HANDLING_SKIP_WORKLOAD
	default:
		return apiv1.HPAHandling_HPA_HANDLING_UNSPECIFIED
	}
}

func hpaHandlingFromProto(p *apiv1.HPAHandling) string {
	if p == nil {
		return ""
	}
	switch *p {
	case apiv1.HPAHandling_HPA_HANDLING_SIZE_NORMALLY:
		return "size_normally"
	case apiv1.HPAHandling_HPA_HANDLING_CLAMP_TO_TARGET:
		return "clamp_to_target"
	case apiv1.HPAHandling_HPA_HANDLING_SKIP_SCALED_RESOURCE:
		return "skip_scaled_resource"
	case apiv1.HPAHandling_HPA_HANDLING_SKIP_WORKLOAD:
		return "skip_workload"
	default:
		return ""
	}
}

func workloadConfigModeToProto(s string) apiv1.WorkloadConfigMode {
	switch s {
	case "recommended":
		return apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_RECOMMENDED
	case "custom":
		return apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_CUSTOM
	default:
		return apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_UNSPECIFIED
	}
}

func workloadConfigModeFromProto(m apiv1.WorkloadConfigMode) string {
	switch m {
	case apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_RECOMMENDED:
		return "recommended"
	case apiv1.WorkloadConfigMode_WORKLOAD_CONFIG_MODE_CUSTOM:
		return "custom"
	default:
		return ""
	}
}
