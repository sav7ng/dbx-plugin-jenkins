export interface ConnectionStatus {
  baseUrl: string;
  username: string;
  authMode: 'api_token' | 'password' | 'cookie' | 'anonymous' | string;
  jenkinsVersion: string;
  crumbEnabled: boolean;
  quietingDown: boolean;
  connected: boolean;
  connectedAt: string;
  lastError?: string;
}

export interface ControllerInfo {
  mode: string;
  nodeDescription: string;
  quietingDown: boolean;
  useSecurity: boolean;
  numExecutors: number;
  jenkinsVersion: string;
}

export interface ViewSummary {
  name: string;
  url: string;
  _class?: string;
  description?: string;
}

export interface BuildSummary {
  number: number;
  displayName?: string;
  result: string;
  timestamp: number;
  duration: number;
  estimatedDuration?: number;
  building: boolean;
  url?: string;
}

export type JobKind = 'folder' | 'multibranch' | 'pipeline' | 'freestyle' | 'other';

export interface JobSummary {
  name: string;
  fullName: string;
  class: string;
  kind: JobKind;
  color: string;
  status: string;
  url: string;
  description?: string;
  buildable: boolean;
  inQueue: boolean;
  healthScore: number;
  healthDesc?: string;
  lastBuild?: BuildSummary;
}

export interface JobListResult {
  items: JobSummary[];
  total: number;
  folderPath?: string;
  view?: string;
  truncated?: boolean;
}

export interface ParameterDef {
  name: string;
  type: 'string' | 'choice' | 'boolean' | 'text' | 'password' | 'other';
  rawClass?: string;
  description?: string;
  defaultValue?: string | boolean | number;
  choices?: string[];
}

export interface JobDetail {
  name: string;
  fullName: string;
  class: string;
  kind: JobKind;
  color: string;
  status: string;
  url: string;
  description?: string;
  buildable: boolean;
  inQueue: boolean;
  disabled: boolean;
  nextBuildNumber: number;
  healthScore: number;
  healthDesc?: string;
  parameters: ParameterDef[];
  builds: BuildSummary[];
}

export interface BuildCause {
  shortDescription: string;
  userId?: string;
  userName?: string;
}

export interface BuildParamValue {
  name: string;
  value: string;
  masked?: boolean;
}

export interface ChangeSetItem {
  commitId: string;
  author: string;
  msg: string;
  timestamp?: number;
}

export interface BuildArtifact {
  fileName: string;
  relativePath: string;
  downloadUrl?: string;
}

export interface BuildDetail {
  number: number;
  fullName: string;
  displayName: string;
  result: string;
  building: boolean;
  timestamp: number;
  duration: number;
  estimatedDuration?: number;
  url: string;
  builtOn?: string;
  description?: string;
  causes: BuildCause[];
  parameters: BuildParamValue[];
  changeSet: ChangeSetItem[];
  artifacts: BuildArtifact[];
}

export interface PipelineStage {
  id: string;
  name: string;
  status: string;
  startTimeMillis: number;
  durationMillis: number;
}

export interface PipelineRunStages {
  supported: boolean;
  status?: string;
  durationMillis?: number;
  startTimeMillis?: number;
  stages: PipelineStage[];
}

export interface StageViewCommit {
  commitId: string;
  author: string;
  msg: string;
  timestamp?: number;
}

export interface StageViewRun {
  number: number;
  name: string;
  status: string;
  startTimeMillis: number;
  durationMillis: number;
  estimatedDurationMillis?: number;
  commitCount: number;
  commits?: StageViewCommit[];
  stages: PipelineStage[];
}

export interface JobStageView {
  supported: boolean;
  fullName: string;
  stageNames: string[];
  averageStageTimes: Record<string, number>;
  averageFullRunTimeMs: number;
  runs: StageViewRun[];
}

export interface StageLogResult {
  supported: boolean;
  nodeId?: string;
  nodeStatus?: string;
  text: string;
  hasMore: boolean;
  length: number;
}

export interface ProgressiveLogChunk {
  text: string;
  start: number;
  nextStart: number;
  hasMore: boolean;
  truncated?: boolean;
}

export interface QueueItem {
  id: number;
  taskName: string;
  taskFullName: string;
  taskUrl?: string;
  why?: string;
  blocked: boolean;
  buildable: boolean;
  stuck: boolean;
  inQueueSince: number;
  cancelled?: boolean;
  buildNumber?: number;
}

export interface ExecutorSlot {
  number: number;
  idle: boolean;
  progress: number;
  oneOff?: boolean;
  isPart?: boolean;
  buildUrl?: string;
  buildFullName?: string;
  buildNumber?: number;
  buildDisplay?: string;
}

export interface NodeInfo {
  displayName: string;
  nodeName: string;
  description?: string;
  offline: boolean;
  temporarilyOffline: boolean;
  offlineCauseReason?: string;
  idle: boolean;
  numExecutors: number;
  busyExecutors: number;
  freeExecutors: number;
  labels: string[];
  architecture?: string;
  diskSpaceGb?: number;
  freeMemoryMb?: number;
  executors: ExecutorSlot[];
  oneOffExecutors?: ExecutorSlot[];
}

export interface JobStatusCounts {
  total: number;
  success: number;
  failure: number;
  unstable: number;
  aborted: number;
  building: number;
  disabled: number;
  notBuilt: number;
  folders: number;
}

export interface NodeStatusCounts {
  totalNodes: number;
  onlineNodes: number;
  offlineNodes: number;
  tempOffline: number;
  totalExecutors: number;
  busyExecutors: number;
  freeExecutors: number;
}

export interface RunningBuildRef {
  nodeName: string;
  executorNum: number;
  buildFullName: string;
  buildNumber: number;
  buildDisplay: string;
  buildUrl?: string;
  progress: number;
}

export interface DashboardOverview {
  controller: ControllerInfo;
  views: ViewSummary[];
  jobCounts: JobStatusCounts;
  nodeCounts: NodeStatusCounts;
  queueCount: number;
  queueItems: QueueItem[];
  nodes: NodeInfo[];
  runningBuilds: RunningBuildRef[];
  recentFailed: JobSummary[];
  partialErrors?: string[];
}

export interface TriggerResult {
  fullName: string;
  queueId: number;
  queueUrl?: string;
  parameterized: boolean;
  submittedKeys?: string[];
  maskedKeys?: string[];
}
