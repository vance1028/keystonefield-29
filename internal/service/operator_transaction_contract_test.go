package service

import (
	"context"
	"errors"
	"testing"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

type operatorTransactionRepository struct {
	repository.Repository
	operators map[string]domain.Operator
	auditErr  error
}

func (r *operatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.Operator, len(r.operators))
	for id, operator := range r.operators {
		pending[id] = operator
	}
	tx := &operatorTransactionRepository{operators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.operators = pending
	return nil
}

func (r *operatorTransactionRepository) CreateOperatorOutsideTransaction(_ context.Context, operator domain.Operator) error {
	r.operators[operator.ID] = operator
	return nil
}

func (r *operatorTransactionRepository) CreateOperator(_ context.Context, operator domain.Operator) error {
	r.operators[operator.ID] = operator
	return nil
}

func (r *operatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestOperatorRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &operatorTransactionRepository{operators: map[string]domain.Operator{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterOperator(t.Context(), RequestMeta{RequestID: "operator-create"}, "Rollback Operator", domain.RoleSupervisor)
	if err == nil {
		t.Fatal("operator registration succeeded despite audit failure")
	}
	if len(repo.operators) != 0 {
		t.Fatalf("persisted operators=%d", len(repo.operators))
	}
}
