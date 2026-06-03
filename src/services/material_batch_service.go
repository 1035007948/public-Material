package services

import (
	"charity-material-service/src/models"
	"charity-material-service/src/repositories"
	"charity-material-service/src/schemas"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type MaterialBatchService struct {
	repo       *repositories.MaterialBatchRepository
	auditRepo  *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewMaterialBatchService(db *sql.DB) *MaterialBatchService {
	return &MaterialBatchService{
		repo:       repositories.NewMaterialBatchRepository(db),
		auditRepo:  repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
	}
}

func (s *MaterialBatchService) Create(req *schemas.MaterialBatchCreateRequest, operator string) (*models.MaterialBatch, error) {
	batch := &models.MaterialBatch{
		BatchCode:         req.BatchCode,
		BatchName:         req.BatchName,
		Status:            models.BatchStatusDraft,
		ResponsiblePerson: req.ResponsiblePerson,
		BatchDate:         req.BatchDate,
		TotalQuantity:     req.TotalQuantity,
		RemainingQuantity: req.RemainingQuantity,
		ExpiryDate:        req.ExpiryDate,
		Source:            req.Source,
		RelatedBatchID:    req.RelatedBatchID,
		Remark:            req.Remark,
	}

	if err := s.repo.Create(batch); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "material_batch", batch.ID, batch.BatchCode, operator, "", fmt.Sprintf("%+v", batch))

	return batch, nil
}

func (s *MaterialBatchService) GetByID(id int64) (*models.MaterialBatch, error) {
	return s.repo.GetByID(id)
}

func (s *MaterialBatchService) List(req *schemas.MaterialBatchListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	batches, total, err := s.repo.List(req.Status, req.Keyword, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    batches,
	}, nil
}

func (s *MaterialBatchService) Update(id int64, req *schemas.MaterialBatchUpdateRequest, operator string) (*models.MaterialBatch, error) {
	batch, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldValue := fmt.Sprintf("%+v", batch)

	if req.BatchName != "" {
		batch.BatchName = req.BatchName
	}
	if req.ResponsiblePerson != "" {
		batch.ResponsiblePerson = req.ResponsiblePerson
	}
	if req.BatchDate != "" {
		batch.BatchDate = req.BatchDate
	}
	batch.TotalQuantity = req.TotalQuantity
	batch.RemainingQuantity = req.RemainingQuantity
	if req.ExpiryDate != "" {
		batch.ExpiryDate = req.ExpiryDate
	}
	if req.Source != "" {
		batch.Source = req.Source
	}
	batch.RelatedBatchID = req.RelatedBatchID
	if req.Remark != "" {
		batch.Remark = req.Remark
	}

	if err := s.repo.Update(batch); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeUpdate, "material_batch", batch.ID, batch.BatchCode, operator, oldValue, fmt.Sprintf("%+v", batch))

	return batch, nil
}

func (s *MaterialBatchService) TransitionStatus(id int64, req *schemas.StatusTransitionRequest) (*models.MaterialBatch, error) {
	batch, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !s.isValidTransition(batch.Status, req.ToStatus) {
		return nil, errors.New("invalid status transition")
	}

	if req.ToStatus == models.BatchStatusRejected && req.Reason == "" {
		return nil, errors.New("rejection reason is required")
	}

	oldStatus := batch.Status
	batch.Status = req.ToStatus

	if err := s.repo.Update(batch); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-BATCH-%d-%d", id, time.Now().Unix()),
		EntityType:     "material_batch",
		EntityID:       id,
		FromStatus:     oldStatus,
		ToStatus:       req.ToStatus,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.Reason,
	}
	s.transitionRepo.Create(transition)

	s.createAuditLog(models.ActionTypeStatus, "material_batch", batch.ID, batch.BatchCode, req.Operator, oldStatus, req.ToStatus)

	return batch, nil
}

func (s *MaterialBatchService) isValidTransition(from, to string) bool {
	validTransitions := map[string][]string{
		models.BatchStatusDraft:     {models.BatchStatusPending, models.BatchStatusConfirmed, models.BatchStatusArchived},
		models.BatchStatusPending:   {models.BatchStatusConfirmed, models.BatchStatusRejected, models.BatchStatusDraft},
		models.BatchStatusConfirmed: {models.BatchStatusArchived},
		models.BatchStatusRejected:  {models.BatchStatusDraft},
	}

	allowed, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == to {
			return true
		}
	}
	return false
}

func (s *MaterialBatchService) Delete(id int64, operator string) error {
	batch, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if batch.Status != models.BatchStatusDraft && batch.Status != models.BatchStatusArchived {
		return errors.New("can only delete draft or archived batches")
	}

	s.createAuditLog(models.ActionTypeDelete, "material_batch", batch.ID, batch.BatchCode, operator, fmt.Sprintf("%+v", batch), "")

	return s.repo.Delete(id)
}

func (s *MaterialBatchService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
	log := &models.AuditLog{
		LogCode:     fmt.Sprintf("LOG-%s-%d-%d", entityType, entityID, time.Now().UnixNano()),
		ActionType:  actionType,
		EntityType:  entityType,
		EntityID:    entityID,
		EntityCode:  entityCode,
		Operator:    operator,
		OperateTime: time.Now().Format("2006-01-02 15:04:05"),
		OldValue:    oldValue,
		NewValue:    newValue,
	}
	s.auditRepo.Create(log)
}

func (s *MaterialBatchService) GetAll() ([]models.MaterialBatch, error) {
	return s.repo.GetAll()
}
