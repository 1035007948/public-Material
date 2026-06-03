package services

import (
	"charity-material-service/src/models"
	"charity-material-service/src/repositories"
	"charity-material-service/src/schemas"
	"database/sql"
	"fmt"
	"time"
)

type AuditService struct {
	auditRepo     *repositories.AuditLogRepository
	exceptionRepo *repositories.ExceptionEventRepository
	ruleRepo      *repositories.RuleConfigRepository
}

func NewAuditService(db *sql.DB) *AuditService {
	return &AuditService{
		auditRepo:     repositories.NewAuditLogRepository(db),
		exceptionRepo: repositories.NewExceptionEventRepository(db),
		ruleRepo:      repositories.NewRuleConfigRepository(db),
	}
}

func (s *AuditService) ListAuditLogs(req *schemas.AuditLogListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	logs, total, err := s.auditRepo.List(req.ActionType, req.EntityType, req.EntityID, req.Operator, req.StartDate, req.EndDate, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    logs,
	}, nil
}

func (s *AuditService) CreateExceptionEvent(req *schemas.ExceptionEventCreateRequest) (*models.ExceptionEvent, error) {
	event := &models.ExceptionEvent{
		EventCode:         req.EventCode,
		EventName:         req.EventName,
		Status:            models.ExceptionStatusPending,
		EventType:         req.EventType,
		Severity:          req.Severity,
		EntityType:        req.EntityType,
		EntityID:          req.EntityID,
		TriggerField:      req.TriggerField,
		TriggerValue:      req.TriggerValue,
		ThresholdValue:    req.ThresholdValue,
		Handler:           req.Handler,
		HandleDeadline:    req.HandleDeadline,
		ResponsiblePerson: req.ResponsiblePerson,
		RelatedBatchID:    req.RelatedBatchID,
		Remark:            req.Remark,
	}

	if err := s.exceptionRepo.Create(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *AuditService) ListExceptionEvents(req *schemas.ExceptionEventListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	events, total, err := s.exceptionRepo.List(req.Status, req.EventType, req.Severity, req.BatchID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    events,
	}, nil
}

func (s *AuditService) HandleExceptionEvent(id int64, req *schemas.ExceptionEventHandleRequest) (*models.ExceptionEvent, error) {
	event, err := s.exceptionRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	event.Status = models.ExceptionStatusResolved
	event.Handler = req.Handler
	event.HandleTime = time.Now().Format("2006-01-02 15:04:05")
	event.HandleResult = req.HandleResult

	if err := s.exceptionRepo.Update(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *AuditService) GetAllAuditLogs() ([]models.AuditLog, error) {
	return s.auditRepo.GetAll()
}

func (s *AuditService) GetAllExceptionEvents() ([]models.ExceptionEvent, error) {
	return s.exceptionRepo.GetAll()
}

type RuleConfigService struct {
	ruleRepo  *repositories.RuleConfigRepository
	auditRepo *repositories.AuditLogRepository
}

func NewRuleConfigService(db *sql.DB) *RuleConfigService {
	return &RuleConfigService{
		ruleRepo:  repositories.NewRuleConfigRepository(db),
		auditRepo: repositories.NewAuditLogRepository(db),
	}
}

func (s *RuleConfigService) Create(req *schemas.RuleConfigCreateRequest, operator string) (*models.RuleConfig, error) {
	rule := &models.RuleConfig{
		RuleCode:         req.RuleCode,
		RuleName:         req.RuleName,
		Status:           models.RuleStatusActive,
		RuleType:         req.RuleType,
		RuleValue:        req.RuleValue,
		Threshold:        req.Threshold,
		Description:      req.Description,
		IsEnabled:        req.IsEnabled,
		ResponsiblePerson: req.ResponsiblePerson,
		Remark:           req.Remark,
	}

	if err := s.ruleRepo.Create(rule); err != nil {
		return nil, err
	}

	return rule, nil
}

func (s *RuleConfigService) GetByID(id int64) (*models.RuleConfig, error) {
	return s.ruleRepo.GetByID(id)
}

func (s *RuleConfigService) List(req *schemas.RuleConfigListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	rules, total, err := s.ruleRepo.List(req.RuleType, req.IsEnabled, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    rules,
	}, nil
}

func (s *RuleConfigService) Update(id int64, req *schemas.RuleConfigUpdateRequest, operator string) (*models.RuleConfig, error) {
	rule, err := s.ruleRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.RuleName != "" {
		rule.RuleName = req.RuleName
	}
	if req.RuleValue != "" {
		rule.RuleValue = req.RuleValue
	}
	rule.Threshold = req.Threshold
	if req.Description != "" {
		rule.Description = req.Description
	}
	rule.IsEnabled = req.IsEnabled
	if req.ResponsiblePerson != "" {
		rule.ResponsiblePerson = req.ResponsiblePerson
	}
	if req.Remark != "" {
		rule.Remark = req.Remark
	}

	if err := s.ruleRepo.Update(rule); err != nil {
		return nil, err
	}

	return rule, nil
}

func (s *RuleConfigService) Delete(id int64) error {
	return s.ruleRepo.Delete(id)
}

func (s *RuleConfigService) GetAll() ([]models.RuleConfig, error) {
	return s.ruleRepo.GetAll()
}
