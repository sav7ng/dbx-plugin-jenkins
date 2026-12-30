package service

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

const (
	defaultBuildListLimit = 20
	maxBuildListLimit     = 100
	buildDetailTree       = "number,displayName,result,building,timestamp,duration,estimatedDuration,url,builtOn,description,actions[_class,causes[shortDescription,userId,userName],parameters[_class,name,value]],changeSet[items[commitId,msg,timestamp,author[fullName]]],changeSets[items[commitId,msg,timestamp,author[fullName]]],artifacts[fileName,relativePath]"
)

type rawChangeSetItem struct {
	CommitID  string `json:"commitId"`
	Msg       string `json:"msg"`
	Timestamp int64  `json:"timestamp"`
	Author    struct {
		FullName string `json:"fullName"`
	} `json:"author"`
}

type rawChangeSet struct {
	Items []rawChangeSetItem `json:"items"`
}

type rawBuildAction struct {
	Class      string               `json:"_class"`
	Causes     []jenkins.BuildCause `json:"causes"`
	Parameters []struct {
		Class string `json:"_class"`
		Name  string `json:"name"`
		Value any    `json:"value"`
	} `json:"parameters"`
}

type rawBuildDetail struct {
	Number            int                  `json:"number"`
	DisplayName       string               `json:"displayName"`
	Result            string               `json:"result"`
	Building          bool                 `json:"building"`
	Timestamp         int64                `json:"timestamp"`
	Duration          int64                `json:"duration"`
	EstimatedDuration int64                `json:"estimatedDuration"`
	URL               string               `json:"url"`
	BuiltOn           string               `json:"builtOn"`
	Description       string               `json:"description"`
	Actions           []rawBuildAction     `json:"actions"`
	ChangeSet         rawChangeSet         `json:"changeSet"`
	ChangeSets        []rawChangeSet       `json:"changeSets"`
	Artifacts         []rawArtifact        `json:"artifacts"`
}

type rawArtifact struct {
	FileName     string `json:"fileName"`
	RelativePath string `json:"relativePath"`
}

// ListBuilds fetches recent builds using Jenkins range slicing ({0,limit}).
func (s *Service) ListBuilds(ctx context.Context, fullName string, limit int) ([]jenkins.BuildSummary, *jenkins.APIError) {
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultBuildListLimit
	}
	if limit > maxBuildListLimit {
		limit = maxBuildListLimit
	}
	tree := fmt.Sprintf("builds[number,displayName,result,timestamp,duration,estimatedDuration,building,url]{0,%d}", limit)
	var resp struct {
		Builds []jenkins.BuildSummary `json:"builds"`
	}
	if _, err := s.client.GetJSON(ctx, encoded+"/api/json", map[string]string{"tree": tree}, &resp); err != nil {
		return nil, err
	}
	if resp.Builds == nil {
		return []jenkins.BuildSummary{}, nil
	}
	for i := range resp.Builds {
		if resp.Builds[i].Building {
			resp.Builds[i].Result = "BUILDING"
		} else if resp.Builds[i].Result == "" {
			resp.Builds[i].Result = "UNKNOWN"
		}
	}
	return resp.Builds, nil
}

// GetBuild returns full build metadata, causes, masked parameters, SCM commits, and artifacts.
func (s *Service) GetBuild(ctx context.Context, fullName string, number int) (*jenkins.BuildDetail, *jenkins.APIError) {
	if number <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "构建号必须大于 0")
	}
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	var raw rawBuildDetail
	if _, err := s.client.GetJSON(ctx, fmt.Sprintf("%s/%d/api/json", encoded, number), map[string]string{"tree": buildDetailTree}, &raw); err != nil {
		return nil, err
	}

	causes := make([]jenkins.BuildCause, 0)
	params := make([]jenkins.BuildParamValue, 0)
	for _, act := range raw.Actions {
		causes = append(causes, act.Causes...)
		for _, p := range act.Parameters {
			name := strings.TrimSpace(p.Name)
			if name == "" {
				continue
			}
			isSecret := strings.Contains(strings.ToLower(p.Class), "password")
			valStr := fmt.Sprintf("%v", p.Value)
			if p.Value == nil {
				valStr = ""
			}
			if isSecret {
				valStr = "******"
			}
			params = append(params, jenkins.BuildParamValue{
				Name:   name,
				Value:  valStr,
				Masked: isSecret,
			})
		}
	}

	changes := make([]jenkins.ChangeSetItem, 0)
	appendCS := func(cs rawChangeSet) {
		for _, it := range cs.Items {
			changes = append(changes, jenkins.ChangeSetItem{
				CommitID:  it.CommitID,
				Author:    it.Author.FullName,
				Msg:       strings.TrimSpace(it.Msg),
				Timestamp: it.Timestamp,
			})
		}
	}
	appendCS(raw.ChangeSet)
	for _, cs := range raw.ChangeSets {
		appendCS(cs)
	}

	artifacts := make([]jenkins.BuildArtifact, 0, len(raw.Artifacts))
	baseBuildURL := strings.TrimRight(s.client.BaseURL()+encoded+"/"+strconv.Itoa(number), "/")
	for _, a := range raw.Artifacts {
		artifacts = append(artifacts, jenkins.BuildArtifact{
			FileName:     a.FileName,
			RelativePath: a.RelativePath,
			DownloadURL:  baseBuildURL + "/artifact/" + strings.TrimLeft(a.RelativePath, "/"),
		})
	}

	result := raw.Result
	if raw.Building {
		result = "BUILDING"
	} else if result == "" {
		result = "UNKNOWN"
	}

	return &jenkins.BuildDetail{
		Number:            raw.Number,
		FullName:          strings.Trim(strings.TrimSpace(fullName), "/"),
		DisplayName:       firstNonEmpty(raw.DisplayName, fmt.Sprintf("#%d", raw.Number)),
		Result:            result,
		Building:          raw.Building,
		Timestamp:         raw.Timestamp,
		Duration:          raw.Duration,
		EstimatedDuration: raw.EstimatedDuration,
		URL:               raw.URL,
		BuiltOn:           raw.BuiltOn,
		Description:       raw.Description,
		Causes:            causes,
		Parameters:        params,
		ChangeSet:         changes,
		Artifacts:         artifacts,
	}, nil
}

// GetBuildStages fetches Pipeline stage view data via /wfapi/describe.
// Gracefully returns Supported=false when the job is not a Pipeline or Stage View plugin is absent.
func (s *Service) GetBuildStages(ctx context.Context, fullName string, number int) (*jenkins.PipelineRunStages, *jenkins.APIError) {
	if number <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "构建号必须大于 0")
	}
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Status          string                  `json:"status"`
		DurationMillis  int64                   `json:"durationMillis"`
		StartTimeMillis int64                   `json:"startTimeMillis"`
		Stages          []jenkins.PipelineStage `json:"stages"`
	}
	_, apiErr := s.client.GetJSON(ctx, fmt.Sprintf("%s/%d/wfapi/describe", encoded, number), nil, &resp)
	if apiErr != nil {
		if apiErr.Status == http.StatusNotFound || apiErr.Status == http.StatusMethodNotAllowed || apiErr.Code == jenkins.ErrUpstream && strings.Contains(apiErr.Message, "解析 Jenkins JSON") {
			return &jenkins.PipelineRunStages{Supported: false, Stages: []jenkins.PipelineStage{}}, nil
		}
		return nil, apiErr
	}
	stages := resp.Stages
	if stages == nil {
		stages = []jenkins.PipelineStage{}
	}
	return &jenkins.PipelineRunStages{
		Supported:       true,
		Status:          resp.Status,
		DurationMillis:  resp.DurationMillis,
		StartTimeMillis: resp.StartTimeMillis,
		Stages:          stages,
	}, nil
}

// GetBuildLog retrieves an incremental console log slice via progressiveText.
func (s *Service) GetBuildLog(ctx context.Context, fullName string, number int, start int64, maxBytes int) (*jenkins.ProgressiveLogChunk, *jenkins.APIError) {
	if number <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "构建号必须大于 0")
	}
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	return s.client.GetProgressiveText(ctx, fmt.Sprintf("%s/%d/logText/progressiveText", encoded, number), start, maxBytes)
}

// GetBuildArtifacts returns archived artifact metadata for a build.
func (s *Service) GetBuildArtifacts(ctx context.Context, fullName string, number int) ([]jenkins.BuildArtifact, *jenkins.APIError) {
	detail, err := s.GetBuild(ctx, fullName, number)
	if err != nil {
		return nil, err
	}
	return detail.Artifacts, nil
}

// StopBuild aborts a running build (mode: "stop" | "term" | "kill").
func (s *Service) StopBuild(ctx context.Context, fullName string, number int, mode string) (map[string]any, *jenkins.APIError) {
	if number <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "构建号必须大于 0")
	}
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	action := "stop"
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "term":
		action = "term"
	case "kill":
		action = "kill"
	}
	if _, _, apiErr := s.client.PostEmpty(ctx, fmt.Sprintf("%s/%d/%s", encoded, number, action), nil); apiErr != nil {
		return nil, apiErr
	}
	return map[string]any{
		"success":  true,
		"fullName": strings.Trim(strings.TrimSpace(fullName), "/"),
		"number":   number,
		"mode":     action,
	}, nil
}

// DeleteBuild permanently deletes a build record (MCP full access only).
func (s *Service) DeleteBuild(ctx context.Context, fullName string, number int) (map[string]any, *jenkins.APIError) {
	if number <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "构建号必须大于 0")
	}
	encoded, err := jenkins.EncodeJobPath(fullName)
	if err != nil {
		return nil, err
	}
	if _, _, apiErr := s.client.PostEmpty(ctx, fmt.Sprintf("%s/%d/doDelete", encoded, number), nil); apiErr != nil {
		return nil, apiErr
	}
	return map[string]any{
		"success":  true,
		"fullName": strings.Trim(strings.TrimSpace(fullName), "/"),
		"number":   number,
		"deleted":  true,
	}, nil
}
