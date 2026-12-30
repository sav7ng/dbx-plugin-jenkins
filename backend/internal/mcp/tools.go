package mcp

// ToolDescriptor matches the DBX mcp/tools response schema.
type ToolDescriptor struct {
	Name        string         `json:"name"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

func readAnnotations() map[string]any {
	return map[string]any{"readOnlyHint": true, "destructiveHint": false}
}

func writeAnnotations() map[string]any {
	return map[string]any{"readOnlyHint": false, "destructiveHint": false}
}

func destructiveAnnotations() map[string]any {
	return map[string]any{"readOnlyHint": false, "destructiveHint": true}
}

func objSchema(props map[string]any, required ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	schema := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func intProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func boolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func paramsArrayProp(desc string) map[string]any {
	return map[string]any{
		"type":        "array",
		"description": desc,
		"items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":  map[string]any{"type": "string", "description": "Parameter name."},
				"value": map[string]any{"type": "string", "description": "Parameter value encoded as string."},
			},
			"required": []string{"name", "value"},
		},
	}
}

// Tools returns the canonical 24 MCP tools across 6 toolsets.
// Must remain strictly in sync with manifest.json contributions[mcp].tools.
func Tools() []ToolDescriptor {
	return []ToolDescriptor{
		// dashboard (2)
		{
			Name:        "get_jenkins_overview",
			Title:       "Get Jenkins Overview",
			Description: "Fetch Jenkins controller metadata (version, quietingDown), job status counts, node/executor utilization, running builds, and build queue snapshot.",
			InputSchema: objSchema(nil),
			Annotations: readAnnotations(),
		},
		{
			Name:        "list_views",
			Title:       "List Jenkins Views",
			Description: "List top-level Jenkins views available on the controller.",
			InputSchema: objSchema(nil),
			Annotations: readAnnotations(),
		},

		// jobs (7)
		{
			Name:        "list_jobs",
			Title:       "List Jobs & Folders",
			Description: "List Jenkins jobs, folders, or multibranch pipelines by view or folderPath with optional bounded recursive search (maxDepth 1-5).",
			InputSchema: objSchema(map[string]any{
				"view":       strProp("Optional top-level Jenkins view name (e.g. 'All'). Ignored when folderPath is set."),
				"folderPath": strProp("Optional nested folder full name (e.g. 'prod/backend')."),
				"keyword":    strProp("Case-insensitive substring filter against name, fullName, or description."),
				"status":     strProp("Optional status filter: SUCCESS, FAILURE, UNSTABLE, ABORTED, BUILDING, DISABLED, NOT_BUILT, FOLDER."),
				"kind":       strProp("Optional kind filter: folder, multibranch, pipeline, freestyle, other."),
				"recursive":  boolProp("If true, recursively traverse child folders/multibranch projects up to maxDepth."),
				"maxDepth":   intProp("Maximum recursion depth when recursive=true (default 3, max 5)."),
			}),
			Annotations: readAnnotations(),
		},
		{
			Name:        "get_job",
			Title:       "Get Job Details",
			Description: "Fetch detailed metadata for a Jenkins job (including nested folder fullName), normalized parameter definitions, health score, and last 20 builds.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name (e.g. 'order-api' or 'prod/backend/order-api')."),
			}, "fullName"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "get_job_parameters",
			Title:       "Get Job Parameters",
			Description: "Fetch normalized build parameter definitions (string, choice, boolean, text, password) for a job before triggering a build.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name (e.g. 'prod/backend/order-api')."),
			}, "fullName"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "trigger_build",
			Title:       "Trigger Build",
			Description: "Trigger a parameter-less or parameterized Jenkins build and return the assigned queueId for tracking.",
			InputSchema: objSchema(map[string]any{
				"fullName":   strProp("Job full name (e.g. 'prod/backend/order-api')."),
				"parameters": paramsArrayProp("Optional list of {name, value} build parameters."),
			}, "fullName"),
			Annotations: writeAnnotations(),
		},
		{
			Name:        "enable_job",
			Title:       "Enable Job",
			Description: "Enable a disabled Jenkins job so it can be triggered again.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
			}, "fullName"),
			Annotations: writeAnnotations(),
		},
		{
			Name:        "disable_job",
			Title:       "Disable Job",
			Description: "Disable a Jenkins job to prevent new builds from starting.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
			}, "fullName"),
			Annotations: writeAnnotations(),
		},
		{
			Name:        "delete_job",
			Title:       "Delete Job",
			Description: "Permanently delete a Jenkins job or folder. Destructive operation requiring full access.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name to permanently delete."),
			}, "fullName"),
			Annotations: destructiveAnnotations(),
		},

		// builds (7)
		{
			Name:        "list_builds",
			Title:       "List Job Builds",
			Description: "List recent builds for a job using Jenkins tree range slicing.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"limit":    intProp("Maximum number of builds to return (default 20, max 100)."),
			}, "fullName"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "get_build",
			Title:       "Get Build Detail",
			Description: "Fetch detailed metadata for one build including status, duration, causes, masked parameters, SCM changeSet commits, and artifacts.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"number":   intProp("Build number (positive integer)."),
			}, "fullName", "number"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "get_build_stages",
			Title:       "Get Pipeline Build Stages",
			Description: "Fetch Pipeline stage execution status from /wfapi/describe (gracefully returns supported=false if Stage View is unavailable).",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"number":   intProp("Build number."),
			}, "fullName", "number"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "get_build_log",
			Title:       "Get Progressive Console Log",
			Description: "Fetch an incremental chunk of console output from progressiveText starting at byte offset start. Redacts secrets automatically.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"number":   intProp("Build number."),
				"start":    intProp("Byte offset to start reading from (default 0)."),
				"maxBytes": intProp("Maximum bytes to return per call (default 262144, max 524288)."),
			}, "fullName", "number"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "get_build_artifacts",
			Title:       "Get Build Artifacts",
			Description: "List archived artifact filenames, relative paths, and download URLs for one build.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"number":   intProp("Build number."),
			}, "fullName", "number"),
			Annotations: readAnnotations(),
		},
		{
			Name:        "stop_build",
			Title:       "Stop Running Build",
			Description: "Stop, terminate, or force-kill an in-progress Jenkins build.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"number":   intProp("Build number."),
				"mode":     strProp("Abort mode: stop (default), term, or kill."),
			}, "fullName", "number"),
			Annotations: writeAnnotations(),
		},
		{
			Name:        "delete_build",
			Title:       "Delete Build Record",
			Description: "Permanently delete a single build record and its logs/artifacts. Destructive operation requiring full access.",
			InputSchema: objSchema(map[string]any{
				"fullName": strProp("Job full name."),
				"number":   intProp("Build number to delete."),
			}, "fullName", "number"),
			Annotations: destructiveAnnotations(),
		},

		// queue (2)
		{
			Name:        "list_queue",
			Title:       "List Build Queue",
			Description: "List items currently waiting in the Jenkins build queue along with wait reasons, blocked, and stuck flags.",
			InputSchema: objSchema(nil),
			Annotations: readAnnotations(),
		},
		{
			Name:        "cancel_queue_item",
			Title:       "Cancel Queue Item",
			Description: "Cancel a build item waiting in the Jenkins build queue by its queue ID.",
			InputSchema: objSchema(map[string]any{
				"id": intProp("Queue item ID."),
			}, "id"),
			Annotations: writeAnnotations(),
		},

		// nodes (3)
		{
			Name:        "list_nodes",
			Title:       "List Nodes & Executors",
			Description: "List Jenkins build agents including online/offline status, executor counts, running builds, labels, and monitor metrics.",
			InputSchema: objSchema(nil),
			Annotations: readAnnotations(),
		},
		{
			Name:        "check_node_health",
			Title:       "Check Node Health Gate",
			Description: "Release gate primitive checking whether matching nodes (by label or nodeNames) meet minOnlineNodes and minFreeExecutors thresholds.",
			InputSchema: objSchema(map[string]any{
				"label":            strProp("Optional agent label filter."),
				"nodeNames":        map[string]any{"type": "array", "description": "Optional list of node names to restrict the check.", "items": map[string]any{"type": "string"}},
				"minOnlineNodes":   intProp("Minimum required online nodes (default 1)."),
				"minFreeExecutors": intProp("Minimum required free executors (default 0)."),
			}),
			Annotations: readAnnotations(),
		},
		{
			Name:        "toggle_node_offline",
			Title:       "Toggle Node Offline",
			Description: "Mark a Jenkins build agent temporarily offline (with optional reason) or bring it back online.",
			InputSchema: objSchema(map[string]any{
				"nodeName":       strProp("Node display name or '(built-in)'."),
				"offline":        boolProp("True to take node temporarily offline; false to bring it back online."),
				"offlineMessage": strProp("Optional maintenance reason displayed when marking offline."),
			}, "nodeName", "offline"),
			Annotations: writeAnnotations(),
		},

		// release (3)
		{
			Name:        "get_release_readiness",
			Title:       "Get Release Readiness Gate",
			Description: "Atomic pre-release gate verifying controller is not quietingDown, every target job exists and is buildable, and node/executor health meets thresholds.",
			InputSchema: objSchema(map[string]any{
				"jobs":             map[string]any{"type": "array", "description": "List of job fullNames scheduled for release.", "items": map[string]any{"type": "string"}},
				"requiredLabel":    strProp("Optional agent label required by release jobs."),
				"minOnlineNodes":   intProp("Minimum required online nodes."),
				"minFreeExecutors": intProp("Minimum required free executors."),
			}),
			Annotations: readAnnotations(),
		},
		{
			Name:        "trigger_build_and_wait",
			Title:       "Trigger Build And Wait",
			Description: "Trigger a Jenkins build, wait through queue assignment and execution until completion (max 600s), and return result, stages, artifacts, and redacted log tail.",
			InputSchema: objSchema(map[string]any{
				"fullName":       strProp("Job full name."),
				"parameters":     paramsArrayProp("Optional list of {name, value} build parameters."),
				"timeoutSecs":    intProp("Wait timeout in seconds (default 300, max 600)."),
				"pollIntervalMs": intProp("Polling interval in milliseconds (default 2500, min 200)."),
				"tailLines":      intProp("Number of trailing log lines to include (default 60, max 300)."),
			}, "fullName"),
			Annotations: writeAnnotations(),
		},
		{
			Name:        "batch_trigger_builds",
			Title:       "Batch Trigger Builds",
			Description: "Orchestrate multiple Jenkins builds as a release wave, either in parallel (max concurrency 5) or sequentially (with optional failFast).",
			InputSchema: objSchema(map[string]any{
				"items": map[string]any{
					"type":        "array",
					"description": "Ordered list of builds to trigger.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"fullName":   strProp("Job full name."),
							"parameters": paramsArrayProp("Optional list of {name, value} build parameters."),
						},
						"required": []string{"fullName"},
					},
				},
				"parallel":          boolProp("If true, trigger items concurrently up to 5 workers (default false)."),
				"waitForCompletion": boolProp("If true, wait for each build to reach a terminal state."),
				"failFast":          boolProp("In sequential mode with waitForCompletion=true, abort remaining items on first failure."),
				"timeoutSecs":       intProp("Per-build wait timeout in seconds (default 300, max 600)."),
				"pollIntervalMs":    intProp("Polling interval in milliseconds (default 2500, min 200)."),
				"tailLines":         intProp("Trailing console lines per build (default 60, max 300)."),
			}, "items"),
			Annotations: writeAnnotations(),
		},
	}
}

// ListResponse returns the JSON-RPC mcp/tools response wrapper.
func ListResponse() map[string]any {
	return map[string]any{
		"tools": Tools(),
	}
}
