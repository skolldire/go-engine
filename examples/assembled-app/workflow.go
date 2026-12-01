package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/aws/stepfunctions"
	"github.com/skolldire/go-engine/config"
	"github.com/skolldire/go-engine/engine"
	"github.com/skolldire/go-engine/presets/httpapi"
	"github.com/skolldire/go-engine/validation"
)

func openWorkflow(settings *config.Snapshot, session *core.Session, name string) (*stepfunctions.Client, error) {
	cfg := stepfunctions.DefaultConfig()
	if err := engine.DecodeInstance(settings, "aws.stepfunctions", name, &cfg); err != nil {
		return nil, err
	}
	return stepfunctions.New(session, cfg, stepfunctions.Dependencies{})
}

const approvalsPath = "/orders/approvals"

type approvalResult struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
	Approved bool   `json:"approved"`
}

type approvalStatus struct {
	Status stepfunctions.Status `json:"status"`
	Result *approvalResult      `json:"result,omitempty"`
}

type approvalPolicy struct {
	RequireApproval *bool `json:"require_approval"`
}

func validateApprovalPolicy(policy approvalPolicy) error {
	if policy.RequireApproval == nil {
		return errors.New("require_approval is required")
	}
	return nil
}

type approvalHandler struct {
	current  func() (approvalPolicy, error)
	workflow stepfunctions.Workflow
	validate validation.Validator
}

func approvalRoutes(workflow stepfunctions.Workflow, validator validation.Validator, current func() (approvalPolicy, error)) []httpapi.Route {
	handler := approvalHandler{workflow: workflow, validate: validator, current: current}
	return []httpapi.Route{
		{Method: http.MethodPost, Pattern: approvalsPath, Handler: http.HandlerFunc(handler.start)},
		{Method: http.MethodGet, Pattern: approvalsPath + "/{execution}", Handler: http.HandlerFunc(handler.describe)},
	}
}

func (h approvalHandler) start(w http.ResponseWriter, r *http.Request) {
	order, err := decodeOrder(w, r, h.validate)
	if err != nil {
		http.Error(w, "invalid order", http.StatusBadRequest)
		return
	}
	policy, err := h.current()
	if err != nil {
		http.Error(w, "approval policy is unavailable", http.StatusServiceUnavailable)
		return
	}
	if !*policy.RequireApproval {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(approvalResult{SKU: order.SKU, Quantity: order.Quantity, Approved: true})
		return
	}
	id, err := h.workflow.Start(r.Context(), "", order)
	if err != nil {
		http.Error(w, "could not start order approval", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", approvalsPath+"/"+url.PathEscape(string(id)))
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(struct {
		ExecutionID stepfunctions.ExecutionID `json:"execution_id"`
	}{id})
}

func (h approvalHandler) describe(w http.ResponseWriter, r *http.Request) {
	id := stepfunctions.ExecutionID(r.PathValue("execution"))
	execution, err := h.workflow.Describe(r.Context(), id)
	switch {
	case errors.Is(err, core.ErrInvalidInput):
		http.Error(w, "invalid execution ID", http.StatusBadRequest)
		return
	case errors.Is(err, core.ErrNotFound):
		http.NotFound(w, r)
		return
	case err != nil:
		http.Error(w, "could not query order approval", http.StatusBadGateway)
		return
	}
	response := approvalStatus{Status: execution.Status}
	if execution.Status == stepfunctions.Succeeded {
		result, err := stepfunctions.Result[approvalResult](execution)
		if err != nil {
			http.Error(w, "invalid order approval result", http.StatusBadGateway)
			return
		}
		response.Result = &result
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
