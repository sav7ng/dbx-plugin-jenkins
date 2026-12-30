package jenkins

// ConnectionStatus reports non-secret connection diagnostics to the UI/MCP.
type ConnectionStatus struct {
	BaseURL        string `json:"baseUrl"`
	Username       string `json:"username"`
	AuthMode       string `json:"authMode"`
	JenkinsVersion string `json:"jenkinsVersion"`
	CrumbEnabled   bool   `json:"crumbEnabled"`
	QuietingDown   bool   `json:"quietingDown"`
	Connected      bool   `json:"connected"`
	ConnectedAt    string `json:"connectedAt"`
	LastError      string `json:"lastError,omitempty"`
}

// ControllerInfo captures top-level controller metadata from /api/json.
type ControllerInfo struct {
	Mode            string `json:"mode"`
	NodeDescription string `json:"nodeDescription"`
	QuietingDown    bool   `json:"quietingDown"`
	UseSecurity     bool   `json:"useSecurity"`
	NumExecutors    int    `json:"numExecutors"`
	JenkinsVersion  string `json:"jenkinsVersion"`
}

// ViewSummary represents a Jenkins view tab.
type ViewSummary struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Class       string `json:"_class,omitempty"`
	Description string `json:"description,omitempty"`
}

// BuildSummary is a compact build record inside job listings or histories.
type BuildSummary struct {
	Number            int    `json:"number"`
	DisplayName       string `json:"displayName,omitempty"`
	Result            string `json:"result"`
	Timestamp         int64  `json:"timestamp"`
	Duration          int64  `json:"duration"`
	EstimatedDuration int64  `json:"estimatedDuration,omitempty"`
	Building          bool   `json:"building"`
	URL               string `json:"url,omitempty"`
}

// JobSummary represents a job, folder, or multibranch pipeline item.
type JobSummary struct {
	Name        string        `json:"name"`
	FullName    string        `json:"fullName"`
	Class       string        `json:"class"`
	Kind        string        `json:"kind"` // folder | multibranch | pipeline | freestyle | other
	Color       string        `json:"color"`
	Status      string        `json:"status"` // SUCCESS | FAILURE | UNSTABLE | ABORTED | BUILDING | DISABLED | NOT_BUILT | FOLDER
	URL         string        `json:"url"`
	Description string        `json:"description,omitempty"`
	Buildable   bool          `json:"buildable"`
	InQueue     bool          `json:"inQueue"`
	HealthScore int           `json:"healthScore"`
	HealthDesc  string        `json:"healthDesc,omitempty"`
	LastBuild   *BuildSummary `json:"lastBuild,omitempty"`
}

// ParameterDef is a normalized Jenkins build parameter definition.
type ParameterDef struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"` // string | choice | boolean | text | password | other
	RawClass     string   `json:"rawClass,omitempty"`
	Description  string   `json:"description,omitempty"`
	DefaultValue any      `json:"defaultValue,omitempty"`
	Choices      []string `json:"choices,omitempty"`
}

// JobDetail represents detailed job metadata, parameters, and recent builds.
type JobDetail struct {
	Name        string         `json:"name"`
	FullName    string         `json:"fullName"`
	Class       string         `json:"class"`
	Kind        string         `json:"kind"`
	Color       string         `json:"color"`
	Status      string         `json:"status"`
	URL         string         `json:"url"`
	Description string         `json:"description,omitempty"`
	Buildable   bool           `json:"buildable"`
	InQueue     bool           `json:"inQueue"`
	Disabled    bool           `json:"disabled"`
	NextBuild   int            `json:"nextBuildNumber"`
	HealthScore int            `json:"healthScore"`
	HealthDesc  string         `json:"healthDesc,omitempty"`
	Parameters  []ParameterDef `json:"parameters"`
	Builds      []BuildSummary `json:"builds"`
}

// BuildCause describes why a build was triggered.
type BuildCause struct {
	ShortDescription string `json:"shortDescription"`
	UserID           string `json:"userId,omitempty"`
	UserName         string `json:"userName,omitempty"`
}

// BuildParamValue is one parameter submitted to a build (passwords masked).
type BuildParamValue struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Masked bool   `json:"masked,omitempty"`
}

// ChangeSetItem represents a single SCM commit in a build.
type ChangeSetItem struct {
	CommitID  string `json:"commitId"`
	Author    string `json:"author"`
	Msg       string `json:"msg"`
	Timestamp int64  `json:"timestamp,omitempty"`
}

// BuildArtifact describes a single archived artifact from a build.
type BuildArtifact struct {
	FileName     string `json:"fileName"`
	RelativePath string `json:"relativePath"`
	DownloadURL  string `json:"downloadUrl,omitempty"`
}

// BuildDetail captures complete metadata for one build execution.
type BuildDetail struct {
	Number            int               `json:"number"`
	FullName          string            `json:"fullName"`
	DisplayName       string            `json:"displayName"`
	Result            string            `json:"result"`
	Building          bool              `json:"building"`
	Timestamp         int64             `json:"timestamp"`
	Duration          int64             `json:"duration"`
	EstimatedDuration int64             `json:"estimatedDuration,omitempty"`
	URL               string            `json:"url"`
	BuiltOn           string            `json:"builtOn,omitempty"`
	Description       string            `json:"description,omitempty"`
	Causes            []BuildCause      `json:"causes"`
	Parameters        []BuildParamValue `json:"parameters"`
	ChangeSet         []ChangeSetItem   `json:"changeSet"`
	Artifacts         []BuildArtifact   `json:"artifacts"`
}

// PipelineStage represents a stage returned by /wfapi/describe.
type PipelineStage struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Status          string `json:"status"`
	StartTimeMillis int64  `json:"startTimeMillis"`
	DurationMillis  int64  `json:"durationMillis"`
}

// PipelineRunStages wraps /wfapi/describe with graceful unsupported fallback.
type PipelineRunStages struct {
	Supported       bool            `json:"supported"`
	Status          string          `json:"status,omitempty"`
	DurationMillis  int64           `json:"durationMillis,omitempty"`
	StartTimeMillis int64           `json:"startTimeMillis,omitempty"`
	Stages          []PipelineStage `json:"stages"`
}

// StageViewCommit is a compact commit entry shown inside a Stage View row badge.
type StageViewCommit struct {
	CommitID  string `json:"commitId"`
	Author    string `json:"author"`
	Msg       string `json:"msg"`
	Timestamp int64  `json:"timestamp,omitempty"`
}

// StageViewRun represents one build row in a Pipeline Stage View matrix.
type StageViewRun struct {
	Number                  int               `json:"number"`
	Name                    string            `json:"name"`
	Status                  string            `json:"status"`
	StartTimeMillis         int64             `json:"startTimeMillis"`
	DurationMillis          int64             `json:"durationMillis"`
	EstimatedDurationMillis int64             `json:"estimatedDurationMillis,omitempty"`
	CommitCount             int               `json:"commitCount"`
	Commits                 []StageViewCommit `json:"commits,omitempty"`
	Stages                  []PipelineStage   `json:"stages"`
}

// JobStageView aggregates multi-build Stage View matrix data from /wfapi/runs.
type JobStageView struct {
	Supported            bool             `json:"supported"`
	FullName             string           `json:"fullName"`
	StageNames           []string         `json:"stageNames"`
	AverageStageTimes    map[string]int64 `json:"averageStageTimes"`
	AverageFullRunTimeMs int64            `json:"averageFullRunTimeMs"`
	Runs                 []StageViewRun   `json:"runs"`
}

// StageLogResult wraps /execution/node/{id}/wfapi/log with graceful fallback.
type StageLogResult struct {
	Supported  bool   `json:"supported"`
	NodeID     string `json:"nodeId,omitempty"`
	NodeStatus string `json:"nodeStatus,omitempty"`
	Text       string `json:"text"`
	HasMore    bool   `json:"hasMore"`
	Length     int64  `json:"length"`
}

// QueueItem represents an entry in /queue/api/json.
type QueueItem struct {
	ID           int64  `json:"id"`
	TaskName     string `json:"taskName"`
	TaskFullName string `json:"taskFullName"`
	TaskURL      string `json:"taskUrl,omitempty"`
	Why          string `json:"why,omitempty"`
	Blocked      bool   `json:"blocked"`
	Buildable    bool   `json:"buildable"`
	Stuck        bool   `json:"stuck"`
	InQueueSince int64  `json:"inQueueSince"`
	Cancelled    bool   `json:"cancelled,omitempty"`
	BuildNumber  int    `json:"buildNumber,omitempty"`
}

// ExecutorSlot represents one busy or idle executor on a node.
type ExecutorSlot struct {
	Number        int    `json:"number"`
	Idle          bool   `json:"idle"`
	Progress      int    `json:"progress"`
	OneOff        bool   `json:"oneOff,omitempty"`
	IsPart        bool   `json:"isPart,omitempty"`
	BuildURL      string `json:"buildUrl,omitempty"`
	BuildFullName string `json:"buildFullName,omitempty"`
	BuildNumber   int    `json:"buildNumber,omitempty"`
	BuildDisplay  string `json:"buildDisplay,omitempty"`
}

// NodeInfo represents one Jenkins build agent (including built-in controller node).
type NodeInfo struct {
	DisplayName        string         `json:"displayName"`
	NodeName           string         `json:"nodeName"`
	Description        string         `json:"description,omitempty"`
	Offline            bool           `json:"offline"`
	TemporarilyOffline bool           `json:"temporarilyOffline"`
	OfflineCauseReason string         `json:"offlineCauseReason,omitempty"`
	Idle               bool           `json:"idle"`
	NumExecutors       int            `json:"numExecutors"`
	BusyExecutors      int            `json:"busyExecutors"`
	FreeExecutors      int            `json:"freeExecutors"`
	Labels             []string       `json:"labels"`
	Architecture       string         `json:"architecture,omitempty"`
	DiskSpaceGB        float64        `json:"diskSpaceGb,omitempty"`
	FreeMemoryMB       int64          `json:"freeMemoryMb,omitempty"`
	Executors          []ExecutorSlot `json:"executors"`
	OneOffExecutors    []ExecutorSlot `json:"oneOffExecutors,omitempty"`
}

// ProgressiveLogChunk represents one incremental slice from progressiveText.
type ProgressiveLogChunk struct {
	Text      string `json:"text"`
	Start     int64  `json:"start"`
	NextStart int64  `json:"nextStart"`
	HasMore   bool   `json:"hasMore"`
	Truncated bool   `json:"truncated,omitempty"`
}

// TriggerResult holds queue tracking info returned after triggering a build.
type TriggerResult struct {
	FullName       string   `json:"fullName"`
	QueueID        int64    `json:"queueId"`
	QueueURL       string   `json:"queueUrl,omitempty"`
	Parameterized  bool     `json:"parameterized"`
	SubmittedKeys  []string `json:"submittedKeys,omitempty"`
	MaskedKeys     []string `json:"maskedKeys,omitempty"`
}
