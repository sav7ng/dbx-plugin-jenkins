package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

type rawQueueItem struct {
	ID           int64  `json:"id"`
	Why          string `json:"why"`
	Blocked      bool   `json:"blocked"`
	Buildable    bool   `json:"buildable"`
	Stuck        bool   `json:"stuck"`
	InQueueSince int64  `json:"inQueueSince"`
	Cancelled    bool   `json:"cancelled"`
	Task         struct {
		Name     string `json:"name"`
		FullName string `json:"fullName"`
		URL      string `json:"url"`
	} `json:"task"`
	Executable *struct {
		Number int `json:"number"`
	} `json:"executable"`
}

func normalizeQueueItem(r rawQueueItem) jenkins.QueueItem {
	buildNum := 0
	if r.Executable != nil {
		buildNum = r.Executable.Number
	}
	return jenkins.QueueItem{
		ID:           r.ID,
		TaskName:     r.Task.Name,
		TaskFullName: firstNonEmpty(r.Task.FullName, r.Task.Name),
		TaskURL:      r.Task.URL,
		Why:          r.Why,
		Blocked:      r.Blocked,
		Buildable:    r.Buildable,
		Stuck:        r.Stuck,
		InQueueSince: r.InQueueSince,
		Cancelled:    r.Cancelled,
		BuildNumber:  buildNum,
	}
}

// ListQueue returns all items currently waiting in Jenkins build queue.
func (s *Service) ListQueue(ctx context.Context) ([]jenkins.QueueItem, *jenkins.APIError) {
	var resp struct {
		Items []rawQueueItem `json:"items"`
	}
	_, err := s.client.GetJSON(ctx, "/queue/api/json", map[string]string{
		"tree": "items[id,why,blocked,buildable,stuck,inQueueSince,task[name,fullName,url]]",
	}, &resp)
	if err != nil {
		return nil, err
	}
	out := make([]jenkins.QueueItem, 0, len(resp.Items))
	for _, r := range resp.Items {
		out = append(out, normalizeQueueItem(r))
	}
	return out, nil
}

// GetQueueItem returns one queue item (including cancelled flag and assigned executable.number).
func (s *Service) GetQueueItem(ctx context.Context, id int64) (*jenkins.QueueItem, *jenkins.APIError) {
	if id <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "队列项 ID 必须大于 0")
	}
	var raw rawQueueItem
	if _, err := s.client.GetJSON(ctx, fmt.Sprintf("/queue/item/%d/api/json", id), nil, &raw); err != nil {
		return nil, err
	}
	item := normalizeQueueItem(raw)
	return &item, nil
}

// CancelQueueItem cancels a queued build item.
func (s *Service) CancelQueueItem(ctx context.Context, id int64) (map[string]any, *jenkins.APIError) {
	if id <= 0 {
		return nil, jenkins.NewError(jenkins.ErrInvalidParams, "队列项 ID 必须大于 0")
	}
	_, _, err := s.client.PostEmpty(ctx, "/queue/cancelItem", map[string]string{
		"id": strconv.FormatInt(id, 10),
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"success": true, "id": id, "cancelled": true}, nil
}
