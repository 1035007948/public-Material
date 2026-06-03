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

type SortingListService struct {
	repo           *repositories.SortingListRepository
	batchRepo      *repositories.MaterialBatchRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewSortingListService(db *sql.DB) *SortingListService {
	return &SortingListService{
		repo:           repositories.NewSortingListRepository(db),
		batchRepo:      repositories.NewMaterialBatchRepository(db),
		auditRepo:      repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
	}
}

func (s *SortingListService) Create(req *schemas.SortingListCreateRequest, operator string) (*models.SortingList, error) {
	batch, err := s.batchRepo.GetByID(req.BatchID)
	if err != nil {
		return nil, errors.New("batch not found")
	}

	list := &models.SortingList{
		ListCode:         req.ListCode,
		ListName:         req.ListName,
		Status:           models.SortingListStatusDraft,
		ResponsiblePerson: req.ResponsiblePerson,
		SortingDate:      req.SortingDate,
		BatchID:          req.BatchID,
		TotalPackages:    req.TotalPackages,
		SortedPackages:   req.SortedPackages,
		RelatedBatchID:   req.RelatedBatchID,
		Remark:           req.Remark,
	}

	if err := s.repo.Create(list); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "sorting_list", list.ID, list.ListCode, operator, "", fmt.Sprintf("%+v", list), batch.BatchCode)

	return list, nil
}

func (s *SortingListService) GetByID(id int64) (*models.SortingList, error) {
	return s.repo.GetByID(id)
}

func (s *SortingListService) List(req *schemas.SortingListListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	lists, total, err := s.repo.List(req.Status, req.BatchID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    lists,
	}, nil
}

func (s *SortingListService) PreCheckImport(req *schemas.SortingListPreCheckRequest) (*schemas.SortingListPreCheckResponse, error) {
	response := &schemas.SortingListPreCheckResponse{
		IsValid:        true,
		Errors:         []string{},
		Warnings:       []string{},
		MissingFields:  []string{},
		CanSaveAsDraft: true,
	}

	batch, err := s.batchRepo.GetByID(req.BatchID)
	if err != nil {
		response.IsValid = false
		response.Errors = append(response.Errors, "关联的物资批次不存在")
		response.CanSaveAsDraft = false
		return response, nil
	}

	if batch.Status != models.BatchStatusConfirmed {
		response.Warnings = append(response.Warnings, "物资批次尚未确认，建议先确认批次状态")
	}

	if req.ListCode == "" {
		response.MissingFields = append(response.MissingFields, "list_code")
		response.IsValid = false
	}

	if req.TotalCount <= 0 {
		response.MissingFields = append(response.MissingFields, "total_count")
		response.Warnings = append(response.Warnings, "总包数未设置或为零")
	}

	if len(response.Errors) > 0 {
		response.IsValid = false
	}

	return response, nil
}

func (s *SortingListService) TransitionStatus(id int64, req *schemas.StatusTransitionRequest) (*models.SortingList, error) {
	list, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !s.isValidTransition(list.Status, req.ToStatus) {
		return nil, errors.New("invalid status transition")
	}

	if req.ToStatus == models.SortingListStatusRejected && req.Reason == "" {
		return nil, errors.New("rejection reason is required")
	}

	oldStatus := list.Status
	list.Status = req.ToStatus

	if err := s.repo.Update(list); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-SORT-%d-%d", id, time.Now().Unix()),
		EntityType:     "sorting_list",
		EntityID:       id,
		FromStatus:     oldStatus,
		ToStatus:       req.ToStatus,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.Reason,
	}
	s.transitionRepo.Create(transition)

	s.createAuditLog(models.ActionTypeStatus, "sorting_list", list.ID, list.ListCode, req.Operator, oldStatus, req.ToStatus)

	return list, nil
}

func (s *SortingListService) isValidTransition(from, to string) bool {
	validTransitions := map[string][]string{
		models.SortingListStatusDraft:      {models.SortingListStatusPending, models.SortingListStatusConfirmed, models.SortingListStatusArchived},
		models.SortingListStatusPending:    {models.SortingListStatusConfirmed, models.SortingListStatusSupplement, models.SortingListStatusRejected, models.SortingListStatusDraft},
		models.SortingListStatusSupplement: {models.SortingListStatusPending, models.SortingListStatusConfirmed},
		models.SortingListStatusConfirmed:  {models.SortingListStatusArchived},
		models.SortingListStatusRejected:   {models.SortingListStatusDraft},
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

func (s *SortingListService) Delete(id int64, operator string) error {
	list, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if list.Status != models.SortingListStatusDraft && list.Status != models.SortingListStatusArchived {
		return errors.New("can only delete draft or archived sorting lists")
	}

	s.createAuditLog(models.ActionTypeDelete, "sorting_list", list.ID, list.ListCode, operator, fmt.Sprintf("%+v", list), "")

	return s.repo.Delete(id)
}

func (s *SortingListService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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

func (s *SortingListService) GetAll() ([]models.SortingList, error) {
	return s.repo.GetAll()
}
