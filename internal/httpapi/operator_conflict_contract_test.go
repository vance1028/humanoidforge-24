package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"personal-robot-control/internal/domain"
	"personal-robot-control/internal/repository"
	"personal-robot-control/internal/service"
)

type operatorConflictRepository struct{ repository.Repository }

func (r *operatorConflictRepository) InTx(ctx context.Context, run func(repository.Repository) error) error {
	return run(r)
}

func (r *operatorConflictRepository) CreateStaffMember(context.Context, domain.StaffMember) error {
	return domain.ErrConflict
}

func (r *operatorConflictRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return nil
}

func TestStaffMemberConflictKeepsItsHTTPClassification(t *testing.T) {
	handler := New(service.New(&operatorConflictRepository{}), nil).Handler()
	request := httptest.NewRequest(http.MethodPost, "/v1/operators", strings.NewReader("{\"name\":\"Duplicate\",\"role\":\"robot_operator\"}"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "\"code\":\"conflict\"") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
