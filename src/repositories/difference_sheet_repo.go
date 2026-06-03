package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type DifferenceSheetRepository struct {
	db *sql.DB
}

func NewDifferenceSheetRepository(db *sql.DB) *DifferenceSheetRepository {
	return &DifferenceSheetRepository{db: db}
}

func (r *DifferenceSheetRepository) Create(sheet *models.DifferenceSheet) error {
	now := time.Now()
	sheet.CreatedAt = now
	sheet.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO difference_sheets (
			sheet_code, sheet_name, status, responsible_person, report_date,
			voucher_id, package_id, expected_quantity, actual_quantity, difference_quantity,
			difference_type, difference_reason, handler, handle_deadline, handle_result,
			related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, sheet.SheetCode, sheet.SheetName, sheet.Status, sheet.ResponsiblePerson,
		sheet.ReportDate, sheet.VoucherID, sheet.PackageID, sheet.ExpectedQuantity,
		sheet.ActualQuantity, sheet.DifferenceQuantity, sheet.DifferenceType,
		sheet.DifferenceReason, sheet.Handler, sheet.HandleDeadline, sheet.HandleResult,
		sheet.RelatedBatchID, sheet.Remark, sheet.CreatedAt, sheet.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	sheet.ID = id
	return nil
}

func (r *DifferenceSheetRepository) GetByID(id int64) (*models.DifferenceSheet, error) {
	sheet := &models.DifferenceSheet{}
	err := r.db.QueryRow(`
		SELECT id, sheet_code, sheet_name, status, responsible_person, report_date,
			voucher_id, package_id, expected_quantity, actual_quantity, difference_quantity,
			difference_type, difference_reason, handler, handle_deadline, handle_result,
			related_batch_id, remark, created_at, updated_at
		FROM difference_sheets WHERE id = ?
	`, id).Scan(&sheet.ID, &sheet.SheetCode, &sheet.SheetName, &sheet.Status,
		&sheet.ResponsiblePerson, &sheet.ReportDate, &sheet.VoucherID, &sheet.PackageID,
		&sheet.ExpectedQuantity, &sheet.ActualQuantity, &sheet.DifferenceQuantity,
		&sheet.DifferenceType, &sheet.DifferenceReason, &sheet.Handler,
		&sheet.HandleDeadline, &sheet.HandleResult, &sheet.RelatedBatchID,
		&sheet.Remark, &sheet.CreatedAt, &sheet.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return sheet, nil
}

func (r *DifferenceSheetRepository) List(status, differenceType string, voucherID int64, page, pageSize int) ([]models.DifferenceSheet, int64, error) {
	var sheets []models.DifferenceSheet
	var total int64

	countQuery := "SELECT COUNT(*) FROM difference_sheets WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if voucherID > 0 {
		countQuery += " AND voucher_id = ?"
		args = append(args, voucherID)
	}
	if differenceType != "" {
		countQuery += " AND difference_type = ?"
		args = append(args, differenceType)
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, sheet_code, sheet_name, status, responsible_person, report_date,
		voucher_id, package_id, expected_quantity, actual_quantity, difference_quantity,
		difference_type, difference_reason, handler, handle_deadline, handle_result,
		related_batch_id, remark, created_at, updated_at
		FROM difference_sheets WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if voucherID > 0 {
		query += " AND voucher_id = ?"
	}
	if differenceType != "" {
		query += " AND difference_type = ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		sheet := models.DifferenceSheet{}
		err := rows.Scan(&sheet.ID, &sheet.SheetCode, &sheet.SheetName, &sheet.Status,
			&sheet.ResponsiblePerson, &sheet.ReportDate, &sheet.VoucherID, &sheet.PackageID,
			&sheet.ExpectedQuantity, &sheet.ActualQuantity, &sheet.DifferenceQuantity,
			&sheet.DifferenceType, &sheet.DifferenceReason, &sheet.Handler,
			&sheet.HandleDeadline, &sheet.HandleResult, &sheet.RelatedBatchID,
			&sheet.Remark, &sheet.CreatedAt, &sheet.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		sheets = append(sheets, sheet)
	}

	return sheets, total, nil
}

func (r *DifferenceSheetRepository) Update(sheet *models.DifferenceSheet) error {
	sheet.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE difference_sheets SET
			sheet_name = ?, status = ?, responsible_person = ?, report_date = ?,
			voucher_id = ?, package_id = ?, expected_quantity = ?, actual_quantity = ?,
			difference_quantity = ?, difference_type = ?, difference_reason = ?,
			handler = ?, handle_deadline = ?, handle_result = ?,
			related_batch_id = ?, remark = ?, updated_at = ?
		WHERE id = ?
	`, sheet.SheetName, sheet.Status, sheet.ResponsiblePerson, sheet.ReportDate,
		sheet.VoucherID, sheet.PackageID, sheet.ExpectedQuantity, sheet.ActualQuantity,
		sheet.DifferenceQuantity, sheet.DifferenceType, sheet.DifferenceReason,
		sheet.Handler, sheet.HandleDeadline, sheet.HandleResult,
		sheet.RelatedBatchID, sheet.Remark, sheet.UpdatedAt, sheet.ID)

	return err
}

func (r *DifferenceSheetRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE difference_sheets SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *DifferenceSheetRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM difference_sheets WHERE id = ?", id)
	return err
}

func (r *DifferenceSheetRepository) GetAll() ([]models.DifferenceSheet, error) {
	rows, err := r.db.Query(`
		SELECT id, sheet_code, sheet_name, status, responsible_person, report_date,
			voucher_id, package_id, expected_quantity, actual_quantity, difference_quantity,
			difference_type, difference_reason, handler, handle_deadline, handle_result,
			related_batch_id, remark, created_at, updated_at
		FROM difference_sheets ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sheets []models.DifferenceSheet
	for rows.Next() {
		sheet := models.DifferenceSheet{}
		err := rows.Scan(&sheet.ID, &sheet.SheetCode, &sheet.SheetName, &sheet.Status,
			&sheet.ResponsiblePerson, &sheet.ReportDate, &sheet.VoucherID, &sheet.PackageID,
			&sheet.ExpectedQuantity, &sheet.ActualQuantity, &sheet.DifferenceQuantity,
			&sheet.DifferenceType, &sheet.DifferenceReason, &sheet.Handler,
			&sheet.HandleDeadline, &sheet.HandleResult, &sheet.RelatedBatchID,
			&sheet.Remark, &sheet.CreatedAt, &sheet.UpdatedAt)
		if err != nil {
			return nil, err
		}
		sheets = append(sheets, sheet)
	}
	return sheets, nil
}
