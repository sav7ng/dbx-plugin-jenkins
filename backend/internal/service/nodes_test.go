package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sav7ng/dbx-plugin-jenkins/backend/internal/jenkins"
)

func TestListNodesWithOneOffExecutorsAndPlaceholderPart(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/computer/api/json" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"computer":[
				{
					"displayName":"Built-In Node",
					"offline":false,
					"idle":true,
					"numExecutors":1,
					"executors":[{"number":0,"idle":true,"progress":-1}],
					"oneOffExecutors":[
						{
							"number":0,
							"idle":false,
							"progress":28,
							"currentExecutable":{
								"_class":"org.jenkinsci.plugins.workflow.job.WorkflowRun",
								"number":227,
								"fullDisplayName":"envfstest-deploy-backend #227",
								"url":"http://jenkins.example.com/job/envfstest-deploy-backend/227/"
							}
						}
					]
				},
				{
					"displayName":"hhc-jdk17-233",
					"offline":false,
					"idle":false,
					"numExecutors":2,
					"executors":[
						{
							"number":0,
							"idle":false,
							"progress":42,
							"currentExecutable":{
								"_class":"org.jenkinsci.plugins.workflow.support.steps.ExecutorStepExecution$PlaceholderTask$PlaceholderExecutable",
								"number":0,
								"fullDisplayName":"envfstest-deploy-backend #227",
								"url":"http://jenkins.example.com/job/prod/job/envfstest-deploy-backend/227/execution/node/12/"
							}
						},
						{"number":1,"idle":true,"progress":-1}
					]
				}
			]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	client, err := jenkins.NewClient(jenkins.EndpointConfig{
		BaseURL: srv.URL,
		Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	nodes, apiErr := New(client).ListNodes(context.Background())
	if apiErr != nil {
		t.Fatalf("ListNodes error: %v", apiErr)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}

	builtIn := nodes[0]
	if builtIn.BusyExecutors != 0 || builtIn.NumExecutors != 1 {
		t.Fatalf("expected Built-In Node 0/1 busy executors, got %d/%d", builtIn.BusyExecutors, builtIn.NumExecutors)
	}
	if len(builtIn.OneOffExecutors) != 1 || !builtIn.OneOffExecutors[0].OneOff || builtIn.OneOffExecutors[0].BuildNumber != 227 {
		t.Fatalf("unexpected oneOffExecutors: %+v", builtIn.OneOffExecutors)
	}

	agent := nodes[1]
	if agent.BusyExecutors != 1 || agent.NumExecutors != 2 {
		t.Fatalf("expected agent 1/2 busy executors, got %d/%d", agent.BusyExecutors, agent.NumExecutors)
	}
	ex := agent.Executors[0]
	if !ex.IsPart || ex.BuildFullName != "prod/envfstest-deploy-backend" || ex.BuildNumber != 227 {
		t.Fatalf("unexpected placeholder executor parsing: %+v", ex)
	}
}
