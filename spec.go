// Package aifvalidate is a static, offline validator for AIgentFlow workflow YAML.
//
// It reproduces the *static* verdicts of the AIgentFlow Go reference validator
// (Validator.ValidateFlowWithDetails + FlowParser.ValidateFlow) and is the Go
// counterpart of github.com/itsatony/aigentflow-flow-validator-js. Error Code
// strings are the cross-implementation parity contract; Message wording may
// differ between the two. See PARITY.md.
//
// Scope: static checks only. Credentials, the model-compliance catalogue, and
// runtime template field-resolution require a live server and are out of scope.
//
// The library performs no network or filesystem access and builds for
// GOOS=js GOARCH=wasm, so it can run in a server, a CLI, and a browser.
package aifvalidate

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
)

// specJSON is the vendored enum surface mirrored from the AIgentFlow Go
// reference implementation. It is embedded VERBATIM — byte-identical to
// aigentflow-flow-validator-js's src/spec/aigentflow-spec.json — so the two
// implementations share one source of truth for protocol names and cannot drift
// on an enum bump. Never transcribe these values into Go literals: an upstream
// enum change must stay a one-file diff that the conformance suite re-verifies.
//
//go:embed spec/aigentflow-spec.json
var specJSON []byte

// rawSpec is the decoded shape of the vendored spec document. Field names track
// the JSON keys exactly.
type rawSpec struct {
	SpecVersion            string   `json:"specVersion"`
	InputSchemaVersion     int      `json:"inputSchemaVersion"`
	ExecutorSchemes        []string `json:"executorSchemes"`
	DataTypes              []string `json:"dataTypes"`
	ErrorStrategyActions   []string `json:"errorStrategyActions"`
	RetryOnCategories      []string `json:"retryOnCategories"`
	NextMarkers            []string `json:"nextMarkers"`
	ReachabilityMarkers    []string `json:"reachabilityTerminalMarkers"`
	ParallelResolutions    []string `json:"parallelResolutions"`
	ForEachResolutions     []string `json:"forEachResolutions"`
	LoopMaxIterationsLimit int      `json:"loopMaxIterationsLimit"`
	CredentialRefPrefix    string   `json:"credentialReferencePrefix"`
	ExecutorURLPattern     string   `json:"executorUrlPattern"`
	TemplateActionOpen     string   `json:"templateActionOpen"`
	KnownKeys              struct {
		Root  string                       `json:"root"`
		Types map[string]map[string]string `json:"types"`
	} `json:"knownKeys"`
	// KeyAliases feeds the unknown_yaml_key "did you mean" (AIgentFlow #322):
	// a guessed key, lower-cased, to the grammar keys it may have meant, in order.
	KeyAliases   map[string][]string `json:"keyAliases"`
	EvalJudgeURL string              `json:"evalJudgeUrl"`
	QualityGate  struct {
		OnFailActions  []string `json:"onFailActions"`
		OnFailRejected []string `json:"onFailRejected"`
		ThresholdMin   float64  `json:"thresholdMin"`
		ThresholdMax   float64  `json:"thresholdMax"`
	} `json:"qualityGate"`
	InputSchema struct {
		Types                []string `json:"types"`
		StringTypes          []string `json:"stringTypes"`
		ParametricTypes      []string `json:"parametricTypes"`
		FieldNamePattern     string   `json:"fieldNamePattern"`
		DatePattern          string   `json:"datePattern"`
		MaxPatternLength     int      `json:"maxPatternLength"`
		MaxConstraintValue   float64  `json:"maxConstraintValue"`
		MaxInputKeyCount     int      `json:"maxInputKeyCount"`
		MaxStringInputLength int      `json:"maxStringInputLength"`
	} `json:"inputSchema"`
	ExpressionFunctions struct {
		NamePrefix string   `json:"namePrefix"`
		Catalog    []string `json:"catalog"`
	} `json:"expressionFunctions"`
	ProcessingOperations struct {
		GuardKey         string              `json:"guardKey"`
		StandardTypes    []string            `json:"standardTypes"`
		LoopSubStepTypes []string            `json:"loopSubStepTypes"`
		OpenKeyTypes     []string            `json:"openKeyTypes"`
		ClosedConfigKeys map[string][]string `json:"closedConfigKeys"`
	} `json:"processingOperations"`
	TemplateFunctions []string `json:"templateFunctions"`
	// RemovedAgentSurfaces feeds executor_removed and agentic_param_removed
	// (AIgentFlow v2.833.0).
	RemovedAgentSurfaces struct {
		RemovedSchemes       []string `json:"removedSchemes"`
		ParamScheme          string   `json:"paramScheme"`
		AIParams             []string `json:"aiParams"`
		FlowKeys             []string `json:"flowKeys"`
		SchemeMessageFormat  string   `json:"schemeMessageFormat"`
		ParamsMessageFormat  string   `json:"paramsMessageFormat"`
		FlowKeyMessageFormat string   `json:"flowKeyMessageFormat"`
		Suggestion           string   `json:"suggestion"`
	} `json:"removedAgentSurfaces"`
	// ParallelBranchParks feeds parallel_branch_parks (AIgentFlow v2.971.0): the
	// executors that park by construction may not be a parallel branch.
	ParallelBranchParks struct {
		Code                       string   `json:"code"`
		MessageFormat              string   `json:"messageFormat"`
		Suggestion                 string   `json:"suggestion"`
		HumanPrefix                string   `json:"humanPrefix"`
		HumanNonParkingModes       []string `json:"humanNonParkingModes"`
		ParkingSchemes             []string `json:"parkingSchemes"`
		AsyncScheme                string   `json:"asyncScheme"`
		AsyncParkingProviders      []string `json:"asyncParkingProviders"`
		MessengerScheme            string   `json:"messengerScheme"`
		MessengerParkingOperations []string `json:"messengerParkingOperations"`
	} `json:"parallelBranchParks"`
	// ExcludedExecutors feeds executor_excluded (AIgentFlow v2.967.0): the
	// schemes a legal ruling excludes, each with its replacement advice.
	ExcludedExecutors struct {
		Code          string            `json:"code"`
		MessageFormat string            `json:"messageFormat"`
		Schemes       map[string]string `json:"schemes"`
	} `json:"excludedExecutors"`
	// RemovedSignalSurfaces feeds signal_removed, flow_modification_removed and
	// removed_key_ignored (AIgentFlow v2.834.0).
	RemovedSignalSurfaces struct {
		SignalRemovedCode                 string   `json:"signalRemovedCode"`
		FlowModificationRemovedCode       string   `json:"flowModificationRemovedCode"`
		RemovedKeyIgnoredCode             string   `json:"removedKeyIgnoredCode"`
		StepKey                           string   `json:"stepKey"`
		StepKeyScheme                     string   `json:"stepKeyScheme"`
		FlowModificationStepKey           string   `json:"flowModificationStepKey"`
		StepSkipSchemes                   []string `json:"stepSkipSchemes"`
		StepKeyMessageFormat              string   `json:"stepKeyMessageFormat"`
		FlowModificationStepMessageFormat string   `json:"flowModificationStepMessageFormat"`
		IgnoredKeyMessageFormat           string   `json:"ignoredKeyMessageFormat"`
		IgnoredKeySuggestion              string   `json:"ignoredKeySuggestion"`
		Suggestion                        string   `json:"suggestion"`
	} `json:"removedSignalSurfaces"`
	// RemovedCampaignSurfaces feeds campaign_removed (AIgentFlow v2.836.0).
	RemovedCampaignSurfaces struct {
		Code         string `json:"code"`
		FlowKey      string `json:"flowKey"`
		BlockMessage string `json:"blockMessage"`
		Suggestion   string `json:"suggestion"`
	} `json:"removedCampaignSurfaces"`
	// RemovedOrchestratorSurfaces feeds orchestrator_removed (AIgentFlow
	// v2.838.0).
	RemovedOrchestratorSurfaces struct {
		Code                 string   `json:"code"`
		BlockKey             string   `json:"blockKey"`
		DiscoveryKeys        []string `json:"discoveryKeys"`
		NextMarker           string   `json:"nextMarker"`
		BlockMessage         string   `json:"blockMessage"`
		FlowKeyMessageFormat string   `json:"flowKeyMessageFormat"`
		NextMessageFormat    string   `json:"nextMessageFormat"`
		Suggestion           string   `json:"suggestion"`
	} `json:"removedOrchestratorSurfaces"`
	// ForEachItemsShape feeds for_each_items_unresolvable (AIgentFlow v2.841.0).
	ForEachItemsShape struct {
		Code           string `json:"code"`
		TemplateMarker string `json:"templateMarker"`
		MaxRunes       int    `json:"maxRunes"`
		Ellipsis       string `json:"ellipsis"`
		MessageFormat  string `json:"messageFormat"`
		Suggestion     string `json:"suggestion"`
	} `json:"forEachItemsShape"`
	// StoredBytesTolerated feeds Options.StoredBytes: the codes AIgentFlow
	// refuses at save and tolerates when loading a stored flow.
	StoredBytesTolerated struct {
		Codes []string `json:"codes"`
	} `json:"storedBytesTolerated"`
	// ExecutorConfigEnvScopes feeds executor_config_env_scope (v2.597.0).
	ExecutorConfigEnvScopes struct {
		ReferencePrefix string              `json:"referencePrefix"`
		ReferenceSuffix string              `json:"referenceSuffix"`
		Fields          []string            `json:"fields"`
		ExtraKey        string              `json:"extraKey"`
		Scopes          map[string][]string `json:"scopes"`
	} `json:"executorConfigEnvScopes"`
	// ServerOwnedQueryKeys feeds server_owned_query_key (AIgentFlow CFX-05).
	ServerOwnedQueryKeys struct {
		Keys                []string `json:"keys"`
		StepFieldFormat     string   `json:"stepFieldFormat"`
		LoopStepFieldFormat string   `json:"loopStepFieldFormat"`
	} `json:"serverOwnedQueryKeys"`
	// FlowDataReservedKeys feeds flow_data_key_reserved (AIgentFlow v2.828.0).
	FlowDataReservedKeys struct {
		Code     string            `json:"code"`
		Exact    map[string]string `json:"exact"`
		Prefixes []struct {
			Prefix string `json:"prefix"`
			Reason string `json:"reason"`
		} `json:"prefixes"`
		FieldFormat   string `json:"fieldFormat"`
		MessageFormat string `json:"messageFormat"`
		Suggestion    string `json:"suggestion"`
	} `json:"flowDataReservedKeys"`
	// ReservedStepIDFlowData feeds reserved_step_id_flow_data (AIgentFlow v2.940.0):
	// a step id that names engine state, reserved as FlowDataReservedKeys reserves
	// a data: key.
	ReservedStepIDFlowData struct {
		Code          string `json:"code"`
		MessageFormat string `json:"messageFormat"`
		Suggestion    string `json:"suggestion"`
	} `json:"reservedStepIdFlowData"`
	// FunctionOperations feeds unknown_function_operation (AIgentFlow v2.831.0).
	FunctionOperations struct {
		Code             string   `json:"code"`
		Scheme           string   `json:"scheme"`
		Operations       []string `json:"operations"`
		MessageFormat    string   `json:"messageFormat"`
		SuggestionFormat string   `json:"suggestionFormat"`
	} `json:"functionOperations"`
	// TemplateDefaultPiped feeds template_default_piped (AIgentFlow v2.827.0).
	TemplateDefaultPiped struct {
		Code          string `json:"code"`
		Function      string `json:"function"`
		MessageFormat string `json:"messageFormat"`
		Suggestion    string `json:"suggestion"`
	} `json:"templateDefaultPiped"`
	// TemplateDefaultReversed feeds template_default_reversed (AIgentFlow v2.964.0):
	// `default "literal" .x` passes the literal as the value, so it always renders.
	TemplateDefaultReversed struct {
		Code          string `json:"code"`
		Function      string `json:"function"`
		MessageFormat string `json:"messageFormat"`
		Suggestion    string `json:"suggestion"`
	} `json:"templateDefaultReversed"`
	// AIStepParams feeds ai_step_param_unread (AIgentFlow v2.964.0): the query keys
	// an ai:// step's operation reads, derived by the reference from its executor
	// schema; anything else never reaches the model.
	AIStepParams struct {
		Code                  string                       `json:"code"`
		Scheme                string                       `json:"scheme"`
		OpenOperations        []string                     `json:"openOperations"`
		KnownParams           []string                     `json:"knownParams"`
		MessageLevelParams    map[string]string            `json:"messageLevelParams"`
		ReadSuffixes          []string                     `json:"readSuffixes"`
		EnginePrefix          string                       `json:"enginePrefix"`
		Aliases               map[string]string            `json:"aliases"`
		OperationAliases      map[string]map[string]string `json:"operationAliases"`
		MessageFormat         string                       `json:"messageFormat"`
		AliasSuggestionFormat string                       `json:"aliasSuggestionFormat"`
		GenericSuggestion     string                       `json:"genericSuggestion"`
	} `json:"aiStepParams"`
	// MCPStepParams feeds mcp_step_param_unread (AIgentFlow v2.1054.0): the query
	// keys an mcp:// step reads, derived by the reference from its executor schema.
	// A tool's own inputs belong under `arguments`.
	MCPStepParams struct {
		Code          string   `json:"code"`
		Scheme        string   `json:"scheme"`
		KnownParams   []string `json:"knownParams"`
		EnginePrefix  string   `json:"enginePrefix"`
		MessageFormat string   `json:"messageFormat"`
		Suggestion    string   `json:"suggestion"`
	} `json:"mcpStepParams"`
	// NexusStepParams feeds nexus_step_param_unread (AIgentFlow v2.1055.0): the
	// query keys a nexus://agent/run step reads, derived by the reference from its
	// executor schema.
	NexusStepParams struct {
		Code          string            `json:"code"`
		KnownParams   []string          `json:"knownParams"`
		GateParams    []string          `json:"gateParams"`
		ReadSuffixes  []string          `json:"readSuffixes"`
		Hints         map[string]string `json:"hints"`
		EnginePrefix  string            `json:"enginePrefix"`
		MessageFormat string            `json:"messageFormat"`
		Suggestion    string            `json:"suggestion"`
	} `json:"nexusStepParams"`
	// HumanAnswerField feeds human_answer_field (AIgentFlow v2.878.0): the key set
	// every human answer door commits, what makes a top-level step a human answer
	// step, and the finding texts (%q is strconv.Quote, as in the reference).
	HumanAnswerField struct {
		Code              string   `json:"code"`
		ExecutorPrefix    string   `json:"executorPrefix"`
		NonParkingModes   []string `json:"nonParkingModes"`
		AnswerKeys        []string `json:"answerKeys"`
		DataMessageFormat string   `json:"dataMessageFormat"`
		StepMessageFormat string   `json:"stepMessageFormat"`
		SuggestionFormat  string   `json:"suggestionFormat"`
		// MessengerAnswer extends human answer steps to messenger prompt / confirm /
		// choice steps (AIgentFlow v2.966.0): their answer replaces the parked output.
		MessengerAnswer struct {
			Scheme           string   `json:"scheme"`
			Operations       []string `json:"operations"`
			AnswerKeys       []string `json:"answerKeys"`
			SuggestionFormat string   `json:"suggestionFormat"`
		} `json:"messengerAnswer"`
	} `json:"humanAnswerField"`
	// CatalogFlow feeds the catalogue sub-flow and partial rules (v0.26.0, AIgentFlow 2.912.0).
	CatalogFlow catalogFlowSpec `json:"catalogFlow"`
	// AssetGrammar feeds the asset rules (v0.27.0, AIgentFlow 2.913.0; the inline size and count rules v0.28.0, AIgentFlow 2.914.0).
	AssetGrammar assetGrammarSpec `json:"assetGrammar"`
	// AtlasExecutor feeds the nexus:// (alias atlas://) rules (providers, resources and the seven
	// finding texts).
	AtlasExecutor atlasSpec `json:"atlasExecutor"`
	// ReservedInputNames feeds reserved_input_name.
	ReservedInputNames reservedInputSpec `json:"reservedInputNames"`
	// CredentialEndpointPairing feeds credential_endpoint_unpaired (AIgentFlow
	// DC-FORGE-231 and DC-FORGE-233).
	CredentialEndpointPairing credentialEndpointSpec `json:"credentialEndpointPairing"`
	// Examples feeds the examples: block rules (v0.7.0): limits, vocabularies,
	// the credential-shaped-literal patterns and each code's severity.
	Examples examplesSpec `json:"examples"`
	// ResidencyEnforcement feeds compliance_residency_unenforced (AIgentFlow
	// v2.821.0, #217): the EU code set, the region-lane provider set and the
	// names of the keys that pin a call.
	ResidencyEnforcement residencyEnforcementSpec `json:"complianceResidency"`
}

// residencyEnforcementSpec is the data of compliance_residency_unenforced.
// RegionLaneProviders is a hand copy of go-vaibstract's RuntimeRegionProviders
// (this library imports no catalogue); see PARITY.md.
type residencyEnforcementSpec struct {
	EUCodes                    []string `json:"euResidencyCodes"`
	RegionLaneProviders        []string `json:"regionLaneProviders"`
	AIProtocol                 string   `json:"aiProtocol"`
	ProtocolSeparator          string   `json:"protocolSeparator"`
	RegionParam                string   `json:"regionParam"`
	EnforceRegionParam         string   `json:"enforceRegionParam"`
	EnforceRegionTruthyStrings []string `json:"enforceRegionTrueStrings"`
	BaseURLParamSuffix         string   `json:"baseUrlParamSuffix"`
	StepFieldFormat            string   `json:"stepFieldFormat"`
	LoopStepFieldFormat        string   `json:"loopStepFieldFormat"`
	SiteStepFormat             string   `json:"siteStepFormat"`
	SiteLoopStepFormat         string   `json:"siteLoopStepFormat"`
	MessageFormat              string   `json:"messageFormat"`
	Suggestion                 string   `json:"suggestion"`
}

// examplesSpec is the data of the examples: block rules. Every limit, pattern,
// vocabulary and severity the walker uses is read from here, never typed into Go.
type examplesSpec struct {
	Limits struct {
		MaxPerFlow              int     `json:"maxPerFlow"`
		MaxBlockBytes           int     `json:"maxBlockBytes"`
		MaxInlineInputBytes     int     `json:"maxInlineInputBytes"`
		MaxReferenceTextBytes   int     `json:"maxReferenceTextBytes"`
		MaxVariants             int     `json:"maxVariants"`
		MaxTags                 int     `json:"maxTags"`
		MaxMustNot              int     `json:"maxMustNot"`
		MaxMustNotContain       int     `json:"maxMustNotContain"`
		MaxRubricRunes          int     `json:"maxRubricRunes"`
		MaxGuidanceRunes        int     `json:"maxGuidanceRunes"`
		MaxNotesRunes           int     `json:"maxNotesRunes"`
		TitleMaxRunes           int     `json:"titleMaxRunes"`
		MaxMustNotRunes         int     `json:"maxMustNotRunes"`
		MaxMustNotContainLength int     `json:"maxMustNotContainLength"`
		MaxProvenanceRunes      int     `json:"maxProvenanceRunes"`
		MaxNoteRunes            int     `json:"maxNoteRunes"`
		MaxURLBytes             int     `json:"maxUrlBytes"`
		MaxPatternLength        int     `json:"maxPatternLength"`
		WeightMax               float64 `json:"weightMax"`
		MinScoreMin             float64 `json:"minScoreMin"`
		MinScoreMax             float64 `json:"minScoreMax"`
	} `json:"limits"`
	IDPattern                string   `json:"idPattern"`
	TagPattern               string   `json:"tagPattern"`
	SHA256Pattern            string   `json:"sha256Pattern"`
	MediaTypePattern         string   `json:"mediaTypePattern"`
	SignedURLQueryKeyPattern string   `json:"signedUrlQueryKeyPattern"`
	Origins                  []string `json:"origins"`
	SideEffects              []string `json:"sideEffects"`
	Statuses                 []string `json:"statuses"`
	ReservedRefSchemes       []string `json:"reservedRefSchemes"`
	SecretPatterns           []struct {
		Name  string `json:"name"`
		Expr  string `json:"expr"`
		Flags string `json:"flags"`
	} `json:"secretPatterns"`
	// Codes maps every code the walker raises to its severity.
	Codes map[string]string `json:"codes"`
}

// credentialEndpointSpec is the data of credential_endpoint_unpaired: the ai://
// provider rule's names and the per-protocol family table. A new family, a new
// server variable or a new default endpoint is a change to this data only.
type credentialEndpointSpec struct {
	StepFieldFormat                  string            `json:"stepFieldFormat"`
	LoopStepFieldFormat              string            `json:"loopStepFieldFormat"`
	ExecutorConfigBaseURLFieldFormat string            `json:"executorConfigBaseUrlFieldFormat"`
	ExecutorConfigKeyFieldFormat     string            `json:"executorConfigKeyFieldFormat"`
	ExecutorConfigExtraFieldFormat   string            `json:"executorConfigExtraFieldFormat"`
	ExecutorConfigAPIKeyField        string            `json:"executorConfigApiKeyField"`
	ExecutorConfigBaseURLField       string            `json:"executorConfigBaseUrlField"`
	ProtocolSeparator                string            `json:"protocolSeparator"`
	DefaultPorts                     map[string]string `json:"defaultPorts"`
	AI                               struct {
		Protocol                   string   `json:"protocol"`
		GenericKeyParam            string   `json:"genericKeyParam"`
		ProviderKeyParamSuffix     string   `json:"providerKeyParamSuffix"`
		ProviderBaseURLParamSuffix string   `json:"providerBaseUrlParamSuffix"`
		KeylessProviders           []string `json:"keylessProviders"`
		ExecutorConfigProviders    []string `json:"executorConfigProviders"`
	} `json:"ai"`
	FamilyKeySeparator string                              `json:"familyKeySeparator"`
	Families           map[string]credentialEndpointFamily `json:"families"`
}

// credentialEndpointFamily is one row of the reference's per-protocol table
// (credentialEndpointFamilies), with its server-variable set evaluated.
type credentialEndpointFamily struct {
	Protocol                   string   `json:"protocol"`
	ConfigKeys                 []string `json:"configKeys"`
	SecretParams               []string `json:"secretParams"`
	EndpointParams             []string `json:"endpointParams"`
	DefaultEndpoints           []string `json:"defaultEndpoints"`
	ConfigAPIKeyParam          string   `json:"configApiKeyParam"`
	ConfigBaseURLParam         string   `json:"configBaseUrlParam"`
	ImplicitServerCredential   bool     `json:"implicitServerCredential"`
	ExpandsServerEnvReferences bool     `json:"expandsServerEnvReferences"`
	ServerEnv                  []string `json:"serverEnv"`
}

// The decoded enum surface, built once at init. These are package-level because
// they are immutable protocol data; every validator reads them and none writes.
var (
	spec rawSpec

	executorSchemes      set
	dataTypes            set
	errorStrategyActions set
	retryOnCategories    set
	nextMarkers          set
	reachabilityMarkers  set
	forEachResolutions   set
	qualityGateOnFail    set
	qualityGateRejected  set
	inputSchemaTypes     set
	inputStringTypes     set
	inputParametricTypes set

	// expressionFunctionCatalog is the fixed `expression_functions:` catalog
	// compiled into the AIgentFlow binary (v2.642.0). Nothing is loaded at run
	// time, so a name outside it is an error, not a lag-prone warning.
	expressionFunctionCatalog set

	// The processing-operation dispatch sets. They are a PARTITION, never a
	// union: loop.set / loop.break are dispatchable only on a loop sub-step.
	processingStandardTypes    set
	processingLoopSubStepTypes set
	processingOpenKeyTypes     set

	// serverOwnedQueryKeys are the executor parameters only the server's
	// credential resolver may set; a step query naming one is refused.
	serverOwnedQueryKeys set
	// aiStepKnownParams / aiStepOpenOperations feed ai_step_param_unread.
	aiStepKnownParams    set
	aiStepOpenOperations set
	// mcpStepKnownParams feeds mcp_step_param_unread.
	mcpStepKnownParams set
	// nexusStepKnownParams / nexusRefusedAgentKeys feed nexus_step_param_unread;
	// a refused key is named by atlas_param_refused, not twice.
	nexusStepKnownParams  set
	nexusRefusedAgentKeys set

	// removedSchemes / removedAIParams are the executor schemes and ai:// query
	// keys AIgentFlow no longer runs.
	removedSchemes  set
	removedAIParams set

	// removedStepSkipSchemes are the schemes whose query is never judged for
	// the removed signal / DFM step keys.
	removedStepSkipSchemes set

	// atlasSchemes are the canonical executor scheme of the agent runtime
	// (nexus) and its aliases (atlas): one set of rules for every spelling.
	atlasSchemes set

	// functionOperations are the function:// built-ins the reference registers.
	functionOperations set

	// atlasCapabilityRefRe is the shape of an atlas://capability/<ref> reference.
	atlasCapabilityRefRe *regexp.Regexp
	// catalogSegmentRe / catalogVersionRe: one segment of a catalogue ref and a
	// flow_version (v0.26.0).
	catalogSegmentRe *regexp.Regexp
	catalogVersionRe *regexp.Regexp
	// assetNameRe / assetSHA256Re: an asset's name and a remote asset's pin (v0.27.0).
	assetNameRe   *regexp.Regexp
	assetSHA256Re *regexp.Regexp

	fieldNameRe *regexp.Regexp
	// executorURLRe is the ONE executor-URL shape, mirrored verbatim from the
	// reference's URL_PATTERN_REGEX.
	executorURLRe *regexp.Regexp
)

// Enum surfaces the vendored spec carries that NO static rule consumes yet —
// `parallelResolutions`, `inputSchema.datePattern`, `inputSchema.maxInputKeyCount`,
// `inputSchema.maxStringInputLength`, and `evalJudgeUrl`. They are unused in the JS
// implementation too (the reference validates them at runtime, not statically), and
// they stay in the embedded document so it remains byte-identical upstream. Do not
// "clean them up" out of spec/aigentflow-spec.json: that would break the
// byte-equality parity check.

// set is a string membership set. A named type (not a bare map) so a validator
// reads `executorSchemes.has(x)` rather than a two-value map index.
type set map[string]struct{}

func newSet(values []string) set {
	s := make(set, len(values))
	for _, v := range values {
		s[v] = struct{}{}
	}
	return s
}

func (s set) has(v string) bool {
	_, ok := s[v]
	return ok
}

// init decodes the embedded spec. A malformed embed is a build-time authoring
// error, not a runtime condition a caller could handle, so it panics — the
// alternative is every validator silently passing everything.
func init() {
	if err := json.Unmarshal(specJSON, &spec); err != nil {
		panic(fmt.Sprintf("aifvalidate: embedded aigentflow-spec.json is not decodable: %v", err))
	}
	executorSchemes = newSet(spec.ExecutorSchemes)
	removedSchemes = newSet(spec.RemovedAgentSurfaces.RemovedSchemes)
	removedAIParams = newSet(spec.RemovedAgentSurfaces.AIParams)
	removedStepSkipSchemes = newSet(spec.RemovedSignalSurfaces.StepSkipSchemes)
	atlasSchemes = newSet(append([]string{spec.AtlasExecutor.Scheme}, spec.AtlasExecutor.Aliases...))
	dataTypes = newSet(spec.DataTypes)
	errorStrategyActions = newSet(spec.ErrorStrategyActions)
	retryOnCategories = newSet(spec.RetryOnCategories)
	nextMarkers = newSet(spec.NextMarkers)
	reachabilityMarkers = newSet(spec.ReachabilityMarkers)
	forEachResolutions = newSet(spec.ForEachResolutions)
	qualityGateOnFail = newSet(spec.QualityGate.OnFailActions)
	qualityGateRejected = newSet(spec.QualityGate.OnFailRejected)
	inputSchemaTypes = newSet(spec.InputSchema.Types)
	inputStringTypes = newSet(spec.InputSchema.StringTypes)
	inputParametricTypes = newSet(spec.InputSchema.ParametricTypes)
	fieldNameRe = regexp.MustCompile(spec.InputSchema.FieldNamePattern)
	executorURLRe = regexp.MustCompile(spec.ExecutorURLPattern)
	expressionFunctionCatalog = newSet(spec.ExpressionFunctions.Catalog)
	processingStandardTypes = newSet(spec.ProcessingOperations.StandardTypes)
	processingLoopSubStepTypes = newSet(spec.ProcessingOperations.LoopSubStepTypes)
	processingOpenKeyTypes = newSet(spec.ProcessingOperations.OpenKeyTypes)
	serverOwnedQueryKeys = newSet(spec.ServerOwnedQueryKeys.Keys)
	aiStepKnownParams = newSet(spec.AIStepParams.KnownParams)
	aiStepOpenOperations = newSet(spec.AIStepParams.OpenOperations)
	mcpStepKnownParams = newSet(spec.MCPStepParams.KnownParams)
	nexusStepKnownParams = newSet(append(append([]string{}, spec.NexusStepParams.KnownParams...), spec.NexusStepParams.GateParams...))
	nexusRefusedAgentKeys = newSet(spec.AtlasExecutor.ParamRefused.AgentKeys)
	functionOperations = newSet(spec.FunctionOperations.Operations)
	atlasCapabilityRefRe = regexp.MustCompile(spec.AtlasExecutor.CapabilityRefPattern)
	catalogSegmentRe = regexp.MustCompile(spec.CatalogFlow.SegmentPattern)
	catalogVersionRe = regexp.MustCompile(spec.CatalogFlow.VersionPattern)
	assetNameRe = regexp.MustCompile(spec.AssetGrammar.NamePattern)
	assetSHA256Re = regexp.MustCompile(spec.AssetGrammar.SHA256Pattern)
	initExamples()
}

// ExpressionFunctionCatalog returns the fixed expression-function catalog
// (sorted). A flow opts into entries with `expression_functions: [{function: …}]`.
func ExpressionFunctionCatalog() []string {
	return sortedSet(expressionFunctionCatalog)
}

// KeyAliases returns the alias table behind the unknown_yaml_key "did you mean"
// (spec keyAliases, the AIgentFlow reference's KEYHINT_ALIASES): a key authors
// commonly guess, lower-cased, mapped in order to the grammar keys it may have
// meant. A target is offered only where the unknown key's parent declares it.
// The result is a deep copy; changing it does not change this package's table.
func KeyAliases() map[string][]string {
	out := make(map[string][]string, len(spec.KeyAliases))
	for alias, targets := range spec.KeyAliases {
		out[alias] = append([]string(nil), targets...)
	}
	return out
}

// SpecVersion is the AIgentFlow flow-schema version whose static rules this
// validator tracks. Report it alongside any verdict: a consumer that BLOCKS on
// an error needs to tell an author which schema version judged their document,
// because a newer valid flow can legitimately fail an older pinned validator.
func SpecVersion() string { return spec.SpecVersion }

// InputSchemaVersion is the only supported `input_schema.version` value.
func InputSchemaVersion() int { return spec.InputSchemaVersion }

// TemplateFunctionNames returns the recognised Go-template function names (Go
// builtins plus the AIgentFlow registry). Exported because a consumer may want
// to offer them as editor completions.
func TemplateFunctionNames() []string {
	out := make([]string, 0, len(spec.TemplateFunctions))
	out = append(out, spec.TemplateFunctions...)
	return out
}

// ExecutorSchemes returns the known executor URI schemes. Unknown schemes are
// WARNED, never rejected — the vendored list can lag the live registry.
func ExecutorSchemes() []string {
	out := make([]string, 0, len(spec.ExecutorSchemes))
	out = append(out, spec.ExecutorSchemes...)
	return out
}

// atlasRule is the code, message format (first %s: the quoted step id) and
// suggestion of one atlas:// finding.
type atlasRule struct {
	Code          string `json:"code"`
	MessageFormat string `json:"messageFormat"`
	Suggestion    string `json:"suggestion"`
}

// catalogFlowSpec is the spec's catalogFlow block: flow://aiv/<org>/<name>,
// include://aiv/<org>/<name> and the flow_version step key.
type catalogFlowSpec struct {
	RefPrefixes      []string  `json:"refPrefixes"`
	SegmentPattern   string    `json:"segmentPattern"`
	VersionPattern   string    `json:"versionPattern"`
	RefInvalid       atlasRule `json:"refInvalid"`
	VersionInvalid   atlasRule `json:"versionInvalid"`
	VersionPlacement atlasRule `json:"versionPlacement"`
}

// assetGrammarSpec is the spec's assetGrammar block: the flow-level assets: key and
// asset://<name> step values.
type assetGrammarSpec struct {
	ReferencePrefix    string   `json:"referencePrefix"`
	NamePattern        string   `json:"namePattern"`
	SHA256Pattern      string   `json:"sha256Pattern"`
	MaxCount           int      `json:"maxCount"`
	MaxBytes           int      `json:"maxBytes"`
	Sites              []string `json:"sites"`
	DeclarationInvalid struct {
		Code          string `json:"code"`
		MessageFormat string `json:"messageFormat"`
		Suggestion    string `json:"suggestion"`
		TooManyFormat string `json:"tooManyFormat"`
		Problems      struct {
			Name           string `json:"name"`
			NoSource       string `json:"noSource"`
			ManySources    string `json:"manySources"`
			InlinePin      string `json:"inlinePin"`
			InlineTooLarge string `json:"inlineTooLarge"`
			SHA256         string `json:"sha256"`
			TroveVersion   string `json:"troveVersion"`
			AivVersion     string `json:"aivVersion"`
			AivRef         string `json:"aivRef"`
		} `json:"problems"`
	} `json:"declarationInvalid"`
	PlacementOutside atlasRule `json:"placementOutside"`
	ReferenceUnknown atlasRule `json:"referenceUnknown"`
}

// atlasSpec is the spec's atlasExecutor block.
type atlasSpec struct {
	Scheme                 string    `json:"scheme"`
	Aliases                []string  `json:"aliases"`
	ProviderAgent          string    `json:"providerAgent"`
	ProviderCapability     string    `json:"providerCapability"`
	AgentResource          string    `json:"agentResource"`
	CapabilityRefPattern   string    `json:"capabilityRefPattern"`
	OperationUnknown       atlasRule `json:"operationUnknown"`
	AgentMissing           atlasRule `json:"agentMissing"`
	AgentNotLiteral        atlasRule `json:"agentNotLiteral"`
	CapabilitiesNotLiteral atlasRule `json:"capabilitiesNotLiteral"`
	PromptMissing          atlasRule `json:"promptMissing"`
	PromptBoth             atlasRule `json:"promptBoth"`
	CapabilityRefInvalid   atlasRule `json:"capabilityRefInvalid"`
	ModelNotLiteral        atlasRule `json:"modelNotLiteral"`
	SkillsNotLiteral       atlasRule `json:"skillsNotLiteral"`
	ParamRefused           struct {
		atlasRule
		AgentKeys      []string `json:"agentKeys"`
		CapabilityKeys []string `json:"capabilityKeys"`
	} `json:"paramRefused"`
}

// reservedInputSpec is the spec's reservedInputNames block.
type reservedInputSpec struct {
	Prefix            string `json:"prefix"`
	Code              string `json:"code"`
	MessageFormat     string `json:"messageFormat"`
	Suggestion        string `json:"suggestion"`
	QueryFieldFormat  string `json:"queryFieldFormat"`
	SchemaFieldFormat string `json:"schemaFieldFormat"`
}
