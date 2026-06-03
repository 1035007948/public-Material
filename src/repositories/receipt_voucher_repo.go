package repositories

import (
	"charity-material-service/src/models"
	"database/sql"
	"time"
)

type ReceiptVoucherRepository struct {
	db *sql.DB
}

func NewReceiptVoucherRepository(db *sql.DB) *ReceiptVoucherRepository {
	return &ReceiptVoucherRepository{db: db}
}

func (r *ReceiptVoucherRepository) Create(voucher *models.ReceiptVoucher) error {
	now := time.Now()
	voucher.CreatedAt = now
	voucher.UpdatedAt = now

	result, err := r.db.Exec(`
		INSERT INTO receipt_vouchers (
			voucher_code, voucher_name, status, responsible_person, receipt_date,
			package_id, outbound_record_id, community_name, receiver_name, receiver_id_card,
			received_quantity, expected_quantity, difference_quantity, signature_image,
			is_complete, related_batch_id, remark, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, voucher.VoucherCode, voucher.VoucherName, voucher.Status, voucher.ResponsiblePerson,
		voucher.ReceiptDate, voucher.PackageID, voucher.OutboundRecordID,
		voucher.CommunityName, voucher.ReceiverName, voucher.ReceiverIDCard,
		voucher.ReceivedQuantity, voucher.ExpectedQuantity, voucher.DifferenceQuantity,
		voucher.SignatureImage, voucher.IsComplete, voucher.RelatedBatchID,
		voucher.Remark, voucher.CreatedAt, voucher.UpdatedAt)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	voucher.ID = id
	return nil
}

func (r *ReceiptVoucherRepository) GetByID(id int64) (*models.ReceiptVoucher, error) {
	voucher := &models.ReceiptVoucher{}
	err := r.db.QueryRow(`
		SELECT id, voucher_code, voucher_name, status, responsible_person, receipt_date,
			package_id, outbound_record_id, community_name, receiver_name, receiver_id_card,
			received_quantity, expected_quantity, difference_quantity, signature_image,
			is_complete, related_batch_id, remark, created_at, updated_at
		FROM receipt_vouchers WHERE id = ?
	`, id).Scan(&voucher.ID, &voucher.VoucherCode, &voucher.VoucherName, &voucher.Status,
		&voucher.ResponsiblePerson, &voucher.ReceiptDate, &voucher.PackageID,
		&voucher.OutboundRecordID, &voucher.CommunityName, &voucher.ReceiverName,
		&voucher.ReceiverIDCard, &voucher.ReceivedQuantity, &voucher.ExpectedQuantity,
		&voucher.DifferenceQuantity, &voucher.SignatureImage, &voucher.IsComplete,
		&voucher.RelatedBatchID, &voucher.Remark, &voucher.CreatedAt, &voucher.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return voucher, nil
}

func (r *ReceiptVoucherRepository) List(status, communityName string, packageID int64, page, pageSize int) ([]models.ReceiptVoucher, int64, error) {
	var vouchers []models.ReceiptVoucher
	var total int64

	countQuery := "SELECT COUNT(*) FROM receipt_vouchers WHERE 1=1"
	args := []interface{}{}

	if status != "" {
		countQuery += " AND status = ?"
		args = append(args, status)
	}
	if packageID > 0 {
		countQuery += " AND package_id = ?"
		args = append(args, packageID)
	}
	if communityName != "" {
		countQuery += " AND community_name LIKE ?"
		args = append(args, "%"+communityName+"%")
	}

	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT id, voucher_code, voucher_name, status, responsible_person, receipt_date,
		package_id, outbound_record_id, community_name, receiver_name, receiver_id_card,
		received_quantity, expected_quantity, difference_quantity, signature_image,
		is_complete, related_batch_id, remark, created_at, updated_at
		FROM receipt_vouchers WHERE 1=1`

	if status != "" {
		query += " AND status = ?"
	}
	if packageID > 0 {
		query += " AND package_id = ?"
	}
	if communityName != "" {
		query += " AND community_name LIKE ?"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		voucher := models.ReceiptVoucher{}
		err := rows.Scan(&voucher.ID, &voucher.VoucherCode, &voucher.VoucherName, &voucher.Status,
			&voucher.ResponsiblePerson, &voucher.ReceiptDate, &voucher.PackageID,
			&voucher.OutboundRecordID, &voucher.CommunityName, &voucher.ReceiverName,
			&voucher.ReceiverIDCard, &voucher.ReceivedQuantity, &voucher.ExpectedQuantity,
			&voucher.DifferenceQuantity, &voucher.SignatureImage, &voucher.IsComplete,
			&voucher.RelatedBatchID, &voucher.Remark, &voucher.CreatedAt, &voucher.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		vouchers = append(vouchers, voucher)
	}

	return vouchers, total, nil
}

func (r *ReceiptVoucherRepository) Update(voucher *models.ReceiptVoucher) error {
	voucher.UpdatedAt = time.Now()
	_, err := r.db.Exec(`
		UPDATE receipt_vouchers SET
			voucher_name = ?, status = ?, responsible_person = ?, receipt_date = ?,
			package_id = ?, outbound_record_id = ?, community_name = ?, receiver_name = ?,
			receiver_id_card = ?, received_quantity = ?, expected_quantity = ?,
			difference_quantity = ?, signature_image = ?, is_complete = ?,
			related_batch_id = ?, remark = ?, updated_at = ?
		WHERE id = ?
	`, voucher.VoucherName, voucher.Status, voucher.ResponsiblePerson, voucher.ReceiptDate,
		voucher.PackageID, voucher.OutboundRecordID, voucher.CommunityName, voucher.ReceiverName,
		voucher.ReceiverIDCard, voucher.ReceivedQuantity, voucher.ExpectedQuantity,
		voucher.DifferenceQuantity, voucher.SignatureImage, voucher.IsComplete,
		voucher.RelatedBatchID, voucher.Remark, voucher.UpdatedAt, voucher.ID)

	return err
}

func (r *ReceiptVoucherRepository) UpdateStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE receipt_vouchers SET status = ?, updated_at = ? WHERE id = ?", status, time.Now(), id)
	return err
}

func (r *ReceiptVoucherRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM receipt_vouchers WHERE id = ?", id)
	return err
}

func (r *ReceiptVoucherRepository) GetAll() ([]models.ReceiptVoucher, error) {
	rows, err := r.db.Query(`
		SELECT id, voucher_code, voucher_name, status, responsible_person, receipt_date,
			package_id, outbound_record_id, community_name, receiver_name, receiver_id_card,
			received_quantity, expected_quantity, difference_quantity, signature_image,
			is_complete, related_batch_id, remark, created_at, updated_at
		FROM receipt_vouchers ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vouchers []models.ReceiptVoucher
	for rows.Next() {
		voucher := models.ReceiptVoucher{}
		err := rows.Scan(&voucher.ID, &voucher.VoucherCode, &voucher.VoucherName, &voucher.Status,
			&voucher.ResponsiblePerson, &voucher.ReceiptDate, &voucher.PackageID,
			&voucher.OutboundRecordID, &voucher.CommunityName, &voucher.ReceiverName,
			&voucher.ReceiverIDCard, &voucher.ReceivedQuantity, &voucher.ExpectedQuantity,
			&voucher.DifferenceQuantity, &voucher.SignatureImage, &voucher.IsComplete,
			&voucher.RelatedBatchID, &voucher.Remark, &voucher.CreatedAt, &voucher.UpdatedAt)
		if err != nil {
			return nil, err
		}
		vouchers = append(vouchers, voucher)
	}
	return vouchers, nil
}
