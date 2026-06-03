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

type OutboundRecordService struct {
	repo           *repositories.OutboundRecordRepository
	batchRepo      *repositories.MaterialBatchRepository
	packageRepo    *repositories.MaterialPackageRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewOutboundRecordService(db *sql.DB) *OutboundRecordService {
	return &OutboundRecordService{
		repo:           repositories.NewOutboundRecordRepository(db),
		batchRepo:      repositories.NewMaterialBatchRepository(db),
		packageRepo:    repositories.NewMaterialPackageRepository(db),
		auditRepo:      repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
	}
}

func (s *OutboundRecordService) Create(req *schemas.OutboundRecordCreateRequest, operator string) (*models.OutboundRecord, error) {
	record := &models.OutboundRecord{
		RecordCode:        req.RecordCode,
		RecordName:        req.RecordName,
		Status:            models.OutboundStatusDraft,
		ResponsiblePerson: req.ResponsiblePerson,
		OutboundDate:      req.OutboundDate,
		BatchID:           req.BatchID,
		PackageID:         req.PackageID,
		CommunityID:       req.CommunityID,
		Quantity:          req.Quantity,
		ReceiverName:      req.ReceiverName,
		ReceiverPhone:     req.ReceiverPhone,
		Destination:       req.Destination,
		RelatedBatchID:    req.RelatedBatchID,
		Remark:            req.Remark,
	}

	if err := s.repo.Create(record); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "outbound_record", record.ID, record.RecordCode, operator, "", fmt.Sprintf("%+v", record))

	return record, nil
}

func (s *OutboundRecordService) GetByID(id int64) (*models.OutboundRecord, error) {
	return s.repo.GetByID(id)
}

func (s *OutboundRecordService) List(req *schemas.OutboundRecordListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	records, total, err := s.repo.List(req.Status, req.BatchID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    records,
	}, nil
}

func (s *OutboundRecordService) TransitionStatus(id int64, req *schemas.StatusTransitionRequest) (*models.OutboundRecord, error) {
	record, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldStatus := record.Status
	record.Status = req.ToStatus

	if err := s.repo.Update(record); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-OUT-%d-%d", id, time.Now().Unix()),
		EntityType:     "outbound_record",
		EntityID:       id,
		FromStatus:     oldStatus,
		ToStatus:       req.ToStatus,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.Reason,
	}
	s.transitionRepo.Create(transition)

	s.createAuditLog(models.ActionTypeStatus, "outbound_record", record.ID, record.RecordCode, req.Operator, oldStatus, req.ToStatus)

	return record, nil
}

func (s *OutboundRecordService) Delete(id int64, operator string) error {
	record, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditLog(models.ActionTypeDelete, "outbound_record", record.ID, record.RecordCode, operator, fmt.Sprintf("%+v", record), "")

	return s.repo.Delete(id)
}

func (s *OutboundRecordService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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

func (s *OutboundRecordService) GetAll() ([]models.OutboundRecord, error) {
	return s.repo.GetAll()
}

type ReceiptVoucherService struct {
	repo           *repositories.ReceiptVoucherRepository
	packageRepo    *repositories.MaterialPackageRepository
	outboundRepo   *repositories.OutboundRecordRepository
	differenceRepo *repositories.DifferenceSheetRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewReceiptVoucherService(db *sql.DB) *ReceiptVoucherService {
	return &ReceiptVoucherService{
		repo:           repositories.NewReceiptVoucherRepository(db),
		packageRepo:    repositories.NewMaterialPackageRepository(db),
		outboundRepo:   repositories.NewOutboundRecordRepository(db),
		differenceRepo: repositories.NewDifferenceSheetRepository(db),
		auditRepo:      repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
	}
}

func (s *ReceiptVoucherService) Create(req *schemas.ReceiptVoucherCreateRequest, operator string) (*models.ReceiptVoucher, error) {
	voucher := &models.ReceiptVoucher{
		VoucherCode:       req.VoucherCode,
		VoucherName:       req.VoucherName,
		Status:            models.VoucherStatusDraft,
		ResponsiblePerson: req.ResponsiblePerson,
		ReceiptDate:       req.ReceiptDate,
		PackageID:         req.PackageID,
		OutboundRecordID:  req.OutboundRecordID,
		CommunityName:     req.CommunityName,
		ReceiverName:      req.ReceiverName,
		ReceiverIDCard:    req.ReceiverIDCard,
		ReceivedQuantity:  req.ReceivedQuantity,
		ExpectedQuantity:  req.ExpectedQuantity,
		DifferenceQuantity: req.ReceivedQuantity - req.ExpectedQuantity,
		SignatureImage:    req.SignatureImage,
		IsComplete:        req.ReceivedQuantity == req.ExpectedQuantity,
		RelatedBatchID:    req.RelatedBatchID,
		Remark:            req.Remark,
	}

	if err := s.repo.Create(voucher); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "receipt_voucher", voucher.ID, voucher.VoucherCode, operator, "", fmt.Sprintf("%+v", voucher))

	return voucher, nil
}

func (s *ReceiptVoucherService) GetByID(id int64) (*models.ReceiptVoucher, error) {
	return s.repo.GetByID(id)
}

func (s *ReceiptVoucherService) List(req *schemas.ReceiptVoucherListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	vouchers, total, err := s.repo.List(req.Status, req.CommunityName, req.PackageID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    vouchers,
	}, nil
}

func (s *ReceiptVoucherService) TransitionStatus(id int64, req *schemas.StatusTransitionRequest) (*models.ReceiptVoucher, error) {
	voucher, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.ToStatus == models.VoucherStatusRejected && req.Reason == "" {
		return nil, errors.New("rejection reason is required")
	}

	oldStatus := voucher.Status
	voucher.Status = req.ToStatus

	if err := s.repo.Update(voucher); err != nil {
		return nil, err
	}

	transition := &models.StatusTransition{
		TransitionCode: fmt.Sprintf("TR-VCR-%d-%d", id, time.Now().Unix()),
		EntityType:     "receipt_voucher",
		EntityID:       id,
		FromStatus:     oldStatus,
		ToStatus:       req.ToStatus,
		Operator:       req.Operator,
		OperateTime:    time.Now().Format("2006-01-02 15:04:05"),
		Reason:         req.Reason,
	}
	s.transitionRepo.Create(transition)

	s.createAuditLog(models.ActionTypeStatus, "receipt_voucher", voucher.ID, voucher.VoucherCode, req.Operator, oldStatus, req.ToStatus)

	return voucher, nil
}

func (s *ReceiptVoucherService) Delete(id int64, operator string) error {
	voucher, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditLog(models.ActionTypeDelete, "receipt_voucher", voucher.ID, voucher.VoucherCode, operator, fmt.Sprintf("%+v", voucher), "")

	return s.repo.Delete(id)
}

func (s *ReceiptVoucherService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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

func (s *ReceiptVoucherService) GetAll() ([]models.ReceiptVoucher, error) {
	return s.repo.GetAll()
}

type DifferenceSheetService struct {
	repo           *repositories.DifferenceSheetRepository
	voucherRepo    *repositories.ReceiptVoucherRepository
	auditRepo      *repositories.AuditLogRepository
	transitionRepo *repositories.StatusTransitionRepository
}

func NewDifferenceSheetService(db *sql.DB) *DifferenceSheetService {
	return &DifferenceSheetService{
		repo:           repositories.NewDifferenceSheetRepository(db),
		voucherRepo:    repositories.NewReceiptVoucherRepository(db),
		auditRepo:      repositories.NewAuditLogRepository(db),
		transitionRepo: repositories.NewStatusTransitionRepository(db),
	}
}

func (s *DifferenceSheetService) Create(req *schemas.DifferenceSheetCreateRequest, operator string) (*models.DifferenceSheet, error) {
	sheet := &models.DifferenceSheet{
		SheetCode:          req.SheetCode,
		SheetName:          req.SheetName,
		Status:             models.DifferenceSheetStatusDraft,
		ResponsiblePerson:  req.ResponsiblePerson,
		ReportDate:         req.ReportDate,
		VoucherID:          req.VoucherID,
		PackageID:          req.PackageID,
		ExpectedQuantity:   req.ExpectedQuantity,
		ActualQuantity:     req.ActualQuantity,
		DifferenceQuantity: req.ActualQuantity - req.ExpectedQuantity,
		DifferenceType:     req.DifferenceType,
		DifferenceReason:   req.DifferenceReason,
		Handler:            req.Handler,
		HandleDeadline:     req.HandleDeadline,
		RelatedBatchID:     req.RelatedBatchID,
		Remark:             req.Remark,
	}

	if err := s.repo.Create(sheet); err != nil {
		return nil, err
	}

	s.createAuditLog(models.ActionTypeCreate, "difference_sheet", sheet.ID, sheet.SheetCode, operator, "", fmt.Sprintf("%+v", sheet))

	return sheet, nil
}

func (s *DifferenceSheetService) GetByID(id int64) (*models.DifferenceSheet, error) {
	return s.repo.GetByID(id)
}

func (s *DifferenceSheetService) List(req *schemas.DifferenceSheetListRequest) (*schemas.PaginationResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	sheets, total, err := s.repo.List(req.Status, req.DifferenceType, req.VoucherID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	return &schemas.PaginationResponse{
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
		Items:    sheets,
	}, nil
}

func (s *DifferenceSheetService) Handle(id int64, req *schemas.DifferenceSheetHandleRequest) (*models.DifferenceSheet, error) {
	sheet, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	sheet.Status = models.DifferenceSheetStatusResolved
	sheet.HandleResult = req.HandleResult
	sheet.Handler = req.Handler

	if err := s.repo.Update(sheet); err != nil {
		return nil, err
	}

	return sheet, nil
}

func (s *DifferenceSheetService) Delete(id int64, operator string) error {
	sheet, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditLog(models.ActionTypeDelete, "difference_sheet", sheet.ID, sheet.SheetCode, operator, fmt.Sprintf("%+v", sheet), "")

	return s.repo.Delete(id)
}

func (s *DifferenceSheetService) createAuditLog(actionType, entityType string, entityID int64, entityCode, operator, oldValue, newValue string) {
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

func (s *DifferenceSheetService) GetAll() ([]models.DifferenceSheet, error) {
	return s.repo.GetAll()
}
