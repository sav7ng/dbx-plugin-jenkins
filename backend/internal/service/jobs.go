package service

import (
	"context"
	"net/url"
	"sort"
	"strings"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

const (
	defaultRecursiveDepth = 3
	maxRecursiveDepth     = 5
	jobListTree           = "jobs[name,fullName,_class,color,url,description,buildable,inQueue,lastBuild[number,result,timestamp,duration,building],healthReport[description,score]]"
	jobDetailTree         = "name,fullName,_class,color,url,description,buildable,inQueue,disabled,nextBuildNumber,healthReport[description,score],property[_class,parameterDefinitions[name,type,_class,description,choices,defaultParameterValue[value]]],actions[_class,parameterDefinitions[name,type,_class,description,choices,defaultParameterValue[value]]],builds[number,displayName,result,timestamp,duration,estimatedDuration,building,url]{0,20}"
	jobParamsTree         = "fullName,property[_class,parameterDefinitions[name,type,_class,description,choices,defaultParameterValue[value]]],actions[_class,parameterDefinitions[name,type,_class,description,choices,defaultParameterValue[value]]]"
)

type JobFilter struct {
	View       string `json:"view"`
	FolderPath string `json:"folderPath"`
	Keyword    string `json:"keyword"`
	Status     string `json:"status"`
	Kind       string `json:"kind"`
	Recursive  bool   `json:"recursive"`
	MaxDepth   int    `json:"maxDepth"`
}

type JobListResult struct {
	Items      []jenkins.JobSummary `json:"items"`
	Total      int                  `json:"total"`
	FolderPath string               `json:"folderPath,omitempty"`
	View       string               `json:"view,omitempty"`
	Truncated  bool                 `json:"truncated,omitempty"`
}

type rawHealth struct {
	Description string `json:"description"`
	Score       int    `json:"score"`
}

type rawJob struct {
	Name         string                `json:"name"`
	FullName     string                `json:"fullName"`
	Class        string                `json:"_class"`
	Color        string                `json:"color"`
	URL          string                `json:"url"`
	Description  string                `json:"description"`
	Buildable    bool                  `json:"buildable"`
	InQueue      bool                  `json:"inQueue"`
	LastBuild    *jenkins.BuildSummary `json:"lastBuild"`
	HealthReport []rawHealth           `json:"healthReport"`
}

type rawJobListResponse struct {
	Jobs []rawJob `json:"jobs"`
}

type rawDefaultValue struct {
	Value any `json:"value"`
}

type rawParamDef struct {
	Name                  string           `json:"name"`
	Type                  string           `json:"type"`
	Class                 string           `json:"_class"`
	Description           string           `json:"description"`
	Choices               []string         `json:"choices"`
	DefaultParameterValue *rawDefaultValue `json:"defaultParameterValue"`
}

type rawParamContainer struct {
	Class                string        `json:"_class"`
	ParameterDefinitions []rawParamDef `json:"parameterDefinitions"`
}

type rawJobDetail struct {
	Name         string                 `json:"name"`
	FullName     string                 `json:"fullName"`
	Class        string                 `json:"_class"`
	Color        string                 `json:"color"`
	URL          string                 `json:"url"`
	Description  string                 `json:"description"`
	Buildable    bool                   `json:"buildable"`
	InQueue      bool                   `json:"inQueue"`
	Disabled     bool                   `json:"disabled"`
	NextBuild    int                    `json:"nextBuildNumber"`
	HealthReport []rawHealth            `json:"healthReport"`
	Property     []rawParamContainer    `json:"property"`
	Actions      []rawParamContainer    `json:"actions"`
	Builds       []jenkins.BuildSummary `json:"builds"`
}

// ListViews lists top-level Jenkins views.
func (s *Service) ListViews(ctx context.Context) ([]jenkins.ViewSummary, *jenkins.APIError) {
	var resp struct {
		Views []jenkins.ViewSummary `json:"views"`
	}
	_, err := s.client.GetJSON(ctx, "/api/json", map[string]string{
		"tree": "views[name,url,_class,description]",
	}, &resp)
	if err != nil {
		return nil, err
	}
	if resp.Views == nil {
		return []jenkins.ViewSummary{}, nil
	}
	return resp.Views, nil
}

// ListJobs fetches jobs by view or folder path, optionally recursing into nested folders
// up to maxDepth (default 3, clamped to 5).
func (s *Service) ListJobs(ctx context.Context, filter JobFilter) (*JobListResult, *jenkins.APIError) {
	maxDepth := filter.MaxDepth
	if maxDepth <= 0 {
		maxDepth = defaultRecursiveDepth
	}
	if maxDepth > maxRecursiveDepth {
		maxDepth = maxRecursiveDepth
	}

	rootFolder := strings.Trim(strings.TrimSpace(filter.FolderPath), "/")
	viewName := strings.TrimSpace(filter.View)

	basePath := "/api/json"
	if rootFolder != "" {
		encoded, err := jenkins.EncodeJobPath(rootFolder)
		if err != nil {
			return nil, err
		}
		basePath = encoded + "/api/json"
	} else if viewName != "" && !strings.EqualFold(viewName, "all") {
		basePath = "/view/" + url.PathEscape(viewName) + "/api/json"
	}

	var collected []jenkins.JobSummary
	truncated := false
	const maxItems = 500

	var fetchLevel func(apiPath string, parentFull string, depth int) *jenkins.APIError
	fetchLevel = func(apiPath string, parentFull string, depth int) *jenkins.APIError {
		var resp rawJobListResponse
		if _, err := s.client.GetJSON(ctx, apiPath, map[string]string{"tree": jobListTree}, &resp); err != nil {
			return err
		}
		for _, rj := range resp.Jobs {
			if len(collected) >= maxItems {
				truncated = true
				return nil
			}
			item := normalizeJobSummary(rj, parentFull)
			collected = append(collected, item)
			if filter.Recursive && (item.Kind == "folder" || item.Kind == "multibranch") && depth < maxDepth {
				subPath, encErr := jenkins.EncodeJobPath(item.FullName)
				if encErr != nil {
					continue
				}
				if err := fetchLevel(subPath+"/api/json", item.FullName, depth+1); err != nil {
					// Skip inaccessible sub-folders gracefully during recursive scans.
					continue
				}
			}
		}
		return nil
	}

	if err := fetchLevel(basePath, rootFolder, 1); err != nil {
		return nil, err
	}

	kw := strings.ToLower(strings.TrimSpace(filter.Keyword))
	statusFilter := strings.ToUpper(strings.TrimSpace(filter.Status))
	kindFilter := strings.ToLower(strings.TrimSpace(filter.Kind))

	filtered := make([]jenkins.JobSummary, 0, len(collected))
	for _, item := range collected {
		if kw != "" {
			if !strings.Contains(strings.ToLower(item.FullName), kw) &&
				!strings.Contains(strings.ToLower(item.Name), kw) &&
				!strings.Contains(strings.ToLower(item.Description), kw) {
				continue
			}
		}
		if statusFilter != "" && !strings.EqualFold(statusFilter, "ALL") && item.Status != statusFilter {
			continue
		}
		if kindFilter != "" && !strings.EqualFold(kindFilter, "ALL") && item.Kind != kindFilter {
			continue
		}
		filtered = append(filtered, item)
	}

	// Folders first, then alphabetical fullName.
	sort.Slice(filtered, func(i, j int) bool {
		iDir := filtered[i].Kind == "folder" || filtered[i].Kind == "multibranch"
		jDir := filtered[j].Kind == "folder" || filtered[j].Kind == "multibranch"
		if iDir != jDir {
			return iDir
		}
		return strings.ToLower(filtered[i].FullName) < strings.ToLower(filtered[j].FullName)
	})

	return &JobListResult{
		Items:      filtered,
		Total:      len(filtered),
		FolderPath: rootFolder,
		View:       viewName,
		Truncated:  truncated,
	}, nil
}

// GetJob returns detailed job metadata, normalized parameter definitions, and last 20 builds.
func (s *Service) GetJob(ctx context.Context, fullName string) (*jenkins.JobDetail, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	var raw rawJobDetail
	if _, err := s.client.GetJSON(ctx, encoded+"/api/json", map[string]string{"tree": jobDetailTree}, &raw); err != nil {
		return nil, err
	}
	resolvedFull := strings.TrimSpace(raw.FullName)
	if resolvedFull == "" {
		resolvedFull = strings.Trim(strings.TrimSpace(fullName), "/")
	}
	kind := classifyJobKind(raw.Class)
	score, hDesc := extractHealth(raw.HealthReport)
	params := extractParameters(raw.Property, raw.Actions)
	builds := raw.Builds
	if builds == nil {
		builds = []jenkins.BuildSummary{}
	}
	for i := range builds {
		if builds[i].Building {
			builds[i].Result = "BUILDING"
		} else if builds[i].Result == "" {
			builds[i].Result = "UNKNOWN"
		}
	}
	return &jenkins.JobDetail{
		Name:        raw.Name,
		FullName:    resolvedFull,
		Class:       raw.Class,
		Kind:        kind,
		Color:       raw.Color,
		Status:      deriveJobStatus(raw.Color, kind, raw.Disabled),
		URL:         raw.URL,
		Description: raw.Description,
		Buildable:   raw.Buildable,
		InQueue:     raw.InQueue,
		Disabled:    raw.Disabled || strings.HasPrefix(strings.ToLower(raw.Color), "disabled"),
		NextBuild:   raw.NextBuild,
		HealthScore: score,
		HealthDesc:  hDesc,
		Parameters:  params,
		Builds:      builds,
	}, nil
}

// GetJobParameters fetches normalized parameter definitions for one job.
func (s *Service) GetJobParameters(ctx context.Context, fullName string) ([]jenkins.ParameterDef, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	var raw rawJobDetail
	if _, err := s.client.GetJSON(ctx, encoded+"/api/json", map[string]string{"tree": jobParamsTree}, &raw); err != nil {
		return nil, err
	}
	return extractParameters(raw.Property, raw.Actions), nil
}

// TriggerBuild triggers a job via /buildWithParameters (when parameterized or params supplied)
// or /build (when parameter-less). Password parameters are masked in metadata and redacted in errors.
func (s *Service) TriggerBuild(ctx context.Context, fullName string, params map[string]string) (*jenkins.TriggerResult, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}

	defs, _ := s.GetJobParameters(ctx, fullName)
	isParameterized := len(defs) > 0 || len(params) > 0
	passwordKeys := map[string]bool{}
	for _, d := range defs {
		if d.Type == "password" {
			passwordKeys[d.Name] = true
		}
	}

	submittedKeys := make([]string, 0, len(params))
	maskedKeys := make([]string, 0)
	sensitiveVals := make([]string, 0)
	form := url.Values{}
	for k, v := range params {
		name := strings.TrimSpace(k)
		if name == "" {
			continue
		}
		form.Set(name, v)
		submittedKeys = append(submittedKeys, name)
		if passwordKeys[name] {
			maskedKeys = append(maskedKeys, name)
			if v != "" {
				sensitiveVals = append(sensitiveVals, v)
			}
		}
	}
	sort.Strings(submittedKeys)
	sort.Strings(maskedKeys)

	action := "/build"
	if isParameterized {
		action = "/buildWithParameters"
	}
	queueID, queueURL, apiErr := s.client.PostBuild(ctx, encoded+action, form)
	if apiErr != nil {
		secrets := append(s.client.AllSecrets(), sensitiveVals...)
		return nil, jenkins.NewStatusError(apiErr.Code, apiErr.Status, jenkins.Redact(apiErr.Message, secrets...), jenkins.RedactAndTruncate(apiErr.Detail, 200, secrets...))
	}

	return &jenkins.TriggerResult{
		FullName:      strings.Trim(strings.TrimSpace(fullName), "/"),
		QueueID:       queueID,
		QueueURL:      queueURL,
		Parameterized: isParameterized,
		SubmittedKeys: submittedKeys,
		MaskedKeys:    maskedKeys,
	}, nil
}

// EnableJob enables a disabled Jenkins job.
func (s *Service) EnableJob(ctx context.Context, fullName string) (map[string]any, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	if _, _, apiErr := s.client.PostEmpty(ctx, encoded+"/enable", nil); apiErr != nil {
		return nil, apiErr
	}
	return map[string]any{"success": true, "fullName": strings.Trim(strings.TrimSpace(fullName), "/"), "disabled": false}, nil
}

// DisableJob disables a Jenkins job.
func (s *Service) DisableJob(ctx context.Context, fullName string) (map[string]any, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	if _, _, apiErr := s.client.PostEmpty(ctx, encoded+"/disable", nil); apiErr != nil {
		return nil, apiErr
	}
	return map[string]any{"success": true, "fullName": strings.Trim(strings.TrimSpace(fullName), "/"), "disabled": true}, nil
}

// DeleteJob permanently deletes a Jenkins job (MCP full access only).
func (s *Service) DeleteJob(ctx context.Context, fullName string) (map[string]any, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	if _, _, apiErr := s.client.PostEmpty(ctx, encoded+"/doDelete", nil); apiErr != nil {
		return nil, apiErr
	}
	return map[string]any{"success": true, "fullName": strings.Trim(strings.TrimSpace(fullName), "/"), "deleted": true}, nil
}

func normalizeJobSummary(rj rawJob, parentFull string) jenkins.JobSummary {
	fullName := strings.TrimSpace(rj.FullName)
	if fullName == "" {
		if parentFull != "" {
			fullName = parentFull + "/" + rj.Name
		} else {
			fullName = rj.Name
		}
	}
	kind := classifyJobKind(rj.Class)
	score, hDesc := extractHealth(rj.HealthReport)
	var lb *jenkins.BuildSummary
	if rj.LastBuild != nil {
		cp := *rj.LastBuild
		if cp.Building {
			cp.Result = "BUILDING"
		} else if cp.Result == "" {
			cp.Result = "UNKNOWN"
		}
		lb = &cp
	}
	return jenkins.JobSummary{
		Name:        rj.Name,
		FullName:    fullName,
		Class:       rj.Class,
		Kind:        kind,
		Color:       rj.Color,
		Status:      deriveJobStatus(rj.Color, kind, false),
		URL:         rj.URL,
		Description: rj.Description,
		Buildable:   rj.Buildable,
		InQueue:     rj.InQueue,
		HealthScore: score,
		HealthDesc:  hDesc,
		LastBuild:   lb,
	}
}

func classifyJobKind(class string) string {
	lower := strings.ToLower(class)
	switch {
	case strings.Contains(lower, "workflowmultibranchproject") || strings.Contains(lower, "multibranch"):
		return "multibranch"
	case strings.Contains(lower, "folder") || strings.Contains(lower, "organizationfolder"):
		return "folder"
	case strings.Contains(lower, "workflowjob") || strings.Contains(lower, "pipeline"):
		return "pipeline"
	case strings.Contains(lower, "freestyleproject") || strings.Contains(lower, "mavenmoduleset") || strings.Contains(lower, "matrixproject"):
		return "freestyle"
	default:
		return "other"
	}
}

func deriveJobStatus(color, kind string, disabled bool) string {
	if kind == "folder" || kind == "multibranch" {
		return "FOLDER"
	}
	if disabled {
		return "DISABLED"
	}
	c := strings.ToLower(strings.TrimSpace(color))
	if strings.HasSuffix(c, "_anime") {
		return "BUILDING"
	}
	switch c {
	case "blue":
		return "SUCCESS"
	case "red":
		return "FAILURE"
	case "yellow":
		return "UNSTABLE"
	case "aborted":
		return "ABORTED"
	case "disabled":
		return "DISABLED"
	case "notbuilt", "grey", "gray", "":
		return "NOT_BUILT"
	default:
		return "NOT_BUILT"
	}
}

func extractHealth(reports []rawHealth) (int, string) {
	if len(reports) == 0 {
		return 0, ""
	}
	return reports[0].Score, reports[0].Description
}

func extractParameters(groups ...[]rawParamContainer) []jenkins.ParameterDef {
	out := make([]jenkins.ParameterDef, 0)
	seen := map[string]bool{}
	for _, group := range groups {
		for _, c := range group {
			if len(c.ParameterDefinitions) == 0 {
				continue
			}
			for _, pd := range c.ParameterDefinitions {
				name := strings.TrimSpace(pd.Name)
				if name == "" || seen[name] {
					continue
				}
				seen[name] = true
				var defVal any
				if pd.DefaultParameterValue != nil {
					defVal = pd.DefaultParameterValue.Value
				}
				pType := normalizeParamType(pd.Type, pd.Class)
				if pType == "password" {
					defVal = ""
				}
				out = append(out, jenkins.ParameterDef{
					Name:         name,
					Type:         pType,
					RawClass:     firstNonEmpty(pd.Class, pd.Type),
					Description:  pd.Description,
					DefaultValue: defVal,
					Choices:      pd.Choices,
				})
			}
		}
	}
	return out
}

func normalizeParamType(rawType, rawClass string) string {
	combined := strings.ToLower(rawType + " " + rawClass)
	switch {
	case strings.Contains(combined, "password"):
		return "password"
	case strings.Contains(combined, "boolean"):
		return "boolean"
	case strings.Contains(combined, "choice"):
		return "choice"
	case strings.Contains(combined, "text"):
		return "text"
	case strings.Contains(combined, "string"):
		return "string"
	default:
		return "other"
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
