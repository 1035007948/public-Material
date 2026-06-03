package seed

import (
	"charity-material-service/src/models"
	"charity-material-service/src/repositories"
	"database/sql"
	"fmt"
	"time"
)

func SeedAll(db *sql.DB) {
	seedMaterialBatches(db)
	seedSortingLists(db)
	seedMaterialPackages(db)
	seedCommunityQuotas(db)
	seedOutboundRecords(db)
	seedReceiptVouchers(db)
	seedDifferenceSheets(db)
	seedRuleConfigs(db)
	seedExceptionEvents(db)
	fmt.Println("所有种子数据导入完成")
}

func seedMaterialBatches(db *sql.DB) {
	repo := repositories.NewMaterialBatchRepository(db)
	batches := []models.MaterialBatch{
		{BatchCode: "BATCH-2024-001", BatchName: "冬季棉衣捐赠批次", Status: models.BatchStatusConfirmed, ResponsiblePerson: "张明", BatchDate: "2024-01-15", TotalQuantity: 500, RemainingQuantity: 120, ExpiryDate: "2025-01-15", Source: "中国红十字会"},
		{BatchCode: "BATCH-2024-002", BatchName: "儿童学习用品批次", Status: models.BatchStatusConfirmed, ResponsiblePerson: "李华", BatchDate: "2024-02-20", TotalQuantity: 1000, RemainingQuantity: 350, ExpiryDate: "2026-02-20", Source: "爱心企业捐赠"},
		{BatchCode: "BATCH-2024-003", BatchName: "大米食用油生活物资", Status: models.BatchStatusConfirmed, ResponsiblePerson: "王强", BatchDate: "2024-03-10", TotalQuantity: 800, RemainingQuantity: 200, ExpiryDate: "2024-09-10", Source: "民政部门调拨"},
		{BatchCode: "BATCH-2024-004", BatchName: "医疗防护用品批次", Status: models.BatchStatusPending, ResponsiblePerson: "陈静", BatchDate: "2024-04-05", TotalQuantity: 2000, RemainingQuantity: 2000, ExpiryDate: "2025-04-05", Source: "卫健委捐赠"},
		{BatchCode: "BATCH-2024-005", BatchName: "春季衣物整理批次", Status: models.BatchStatusDraft, ResponsiblePerson: "刘洋", BatchDate: "2024-04-20", TotalQuantity: 600, RemainingQuantity: 600, ExpiryDate: "2025-04-20", Source: "社区募捐"},
		{BatchCode: "BATCH-2024-006", BatchName: "灾区应急物资批次", Status: models.BatchStatusConfirmed, ResponsiblePerson: "赵敏", BatchDate: "2024-05-08", TotalQuantity: 1500, RemainingQuantity: 800, ExpiryDate: "2025-05-08", Source: "应急管理局"},
		{BatchCode: "BATCH-2024-007", BatchName: "老年人保暖用品批次", Status: models.BatchStatusArchived, ResponsiblePerson: "孙伟", BatchDate: "2024-01-20", TotalQuantity: 300, RemainingQuantity: 0, ExpiryDate: "2024-07-20", Source: "慈善基金会"},
		{BatchCode: "BATCH-2024-008", BatchName: "残疾人辅助器具批次", Status: models.BatchStatusRejected, ResponsiblePerson: "周芳", BatchDate: "2024-03-25", TotalQuantity: 100, RemainingQuantity: 100, ExpiryDate: "2026-03-25", Source: "残联捐赠"},
	}

	for _, batch := range batches {
		batch.CreatedAt = time.Now()
		batch.UpdatedAt = time.Now()
		repo.Create(&batch)
	}
	fmt.Printf("导入了 %d 条物资批次数据\n", len(batches))
}

func seedSortingLists(db *sql.DB) {
	repo := repositories.NewSortingListRepository(db)
	lists := []models.SortingList{
		{ListCode: "SORT-2024-001", ListName: "冬季棉衣分拣清单-城东区", Status: models.SortingListStatusConfirmed, ResponsiblePerson: "张明", SortingDate: "2024-01-20", BatchID: 1, TotalPackages: 50, SortedPackages: 48, AccuracyRate: 96.0},
		{ListCode: "SORT-2024-002", ListName: "冬季棉衣分拣清单-城西区", Status: models.SortingListStatusConfirmed, ResponsiblePerson: "李华", SortingDate: "2024-01-21", BatchID: 1, TotalPackages: 45, SortedPackages: 45, AccuracyRate: 100.0},
		{ListCode: "SORT-2024-003", ListName: "儿童学习用品分拣清单-南区", Status: models.SortingListStatusConfirmed, ResponsiblePerson: "王强", SortingDate: "2024-02-25", BatchID: 2, TotalPackages: 80, SortedPackages: 78, AccuracyRate: 97.5},
		{ListCode: "SORT-2024-004", ListName: "儿童学习用品分拣清单-北区", Status: models.SortingListStatusPending, ResponsiblePerson: "陈静", SortingDate: "2024-02-26", BatchID: 2, TotalPackages: 75, SortedPackages: 60, AccuracyRate: 80.0},
		{ListCode: "SORT-2024-005", ListName: "大米食用油分拣清单", Status: models.SortingListStatusSupplement, ResponsiblePerson: "刘洋", SortingDate: "2024-03-15", BatchID: 3, TotalPackages: 100, SortedPackages: 85, AccuracyRate: 85.0},
		{ListCode: "SORT-2024-006", ListName: "医疗防护用品分拣清单", Status: models.SortingListStatusDraft, ResponsiblePerson: "赵敏", SortingDate: "2024-04-10", BatchID: 4, TotalPackages: 200, SortedPackages: 0, AccuracyRate: 0},
		{ListCode: "SORT-2024-007", ListName: "灾区应急物资分拣清单-第一批", Status: models.SortingListStatusConfirmed, ResponsiblePerson: "孙伟", SortingDate: "2024-05-12", BatchID: 6, TotalPackages: 120, SortedPackages: 118, AccuracyRate: 98.3},
		{ListCode: "SORT-2024-008", ListName: "灾区应急物资分拣清单-第二批", Status: models.SortingListStatusRejected, ResponsiblePerson: "周芳", SortingDate: "2024-05-15", BatchID: 6, TotalPackages: 100, SortedPackages: 50, AccuracyRate: 50.0},
	}

	for _, list := range lists {
		list.CreatedAt = time.Now()
		list.UpdatedAt = time.Now()
		repo.Create(&list)
	}
	fmt.Printf("导入了 %d 条分拣清单数据\n", len(lists))
}

func seedMaterialPackages(db *sql.DB) {
	repo := repositories.NewMaterialPackageRepository(db)
	packages := []models.MaterialPackage{
		{PackageCode: "PKG-001-001", PackageName: "棉衣包裹-城东社区站1", Status: models.PackageStatusReceived, ResponsiblePerson: "张明", PackDate: "2024-01-22", BatchID: 1, SortingListID: 1, Quantity: 10, PackageType: "标准箱", Weight: 15.5, IsMixedBatch: false},
		{PackageCode: "PKG-001-002", PackageName: "棉衣包裹-城东社区站2", Status: models.PackageStatusReceived, ResponsiblePerson: "张明", PackDate: "2024-01-22", BatchID: 1, SortingListID: 1, Quantity: 12, PackageType: "标准箱", Weight: 18.0, IsMixedBatch: false},
		{PackageCode: "PKG-001-003", PackageName: "棉衣包裹-城西社区站", Status: models.PackageStatusShipped, ResponsiblePerson: "李华", PackDate: "2024-01-23", BatchID: 1, SortingListID: 2, Quantity: 15, PackageType: "大箱", Weight: 22.0, IsMixedBatch: false},
		{PackageCode: "PKG-002-001", PackageName: "学习用品包裹-南社区A", Status: models.PackageStatusReceived, ResponsiblePerson: "王强", PackDate: "2024-02-27", BatchID: 2, SortingListID: 3, Quantity: 20, PackageType: "标准箱", Weight: 8.0, IsMixedBatch: false},
		{PackageCode: "PKG-002-002", PackageName: "学习用品包裹-南社区B", Status: models.PackageStatusPacked, ResponsiblePerson: "王强", PackDate: "2024-02-27", BatchID: 2, SortingListID: 3, Quantity: 18, PackageType: "标准箱", Weight: 7.5, IsMixedBatch: false},
		{PackageCode: "PKG-002-003", PackageName: "学习用品包裹-北社区", Status: models.PackageStatusDraft, ResponsiblePerson: "陈静", PackDate: "2024-02-28", BatchID: 2, SortingListID: 4, Quantity: 25, PackageType: "大箱", Weight: 10.0, IsMixedBatch: false},
		{PackageCode: "PKG-003-001", PackageName: "大米食用油包裹-社区1", Status: models.PackageStatusReceived, ResponsiblePerson: "刘洋", PackDate: "2024-03-18", BatchID: 3, SortingListID: 5, Quantity: 30, PackageType: "食品箱", Weight: 25.0, IsMixedBatch: true},
		{PackageCode: "PKG-003-002", PackageName: "大米食用油包裹-社区2", Status: models.PackageStatusArchived, ResponsiblePerson: "刘洋", PackDate: "2024-03-18", BatchID: 3, SortingListID: 5, Quantity: 28, PackageType: "食品箱", Weight: 23.5, IsMixedBatch: true},
		{PackageCode: "PKG-006-001", PackageName: "应急物资包裹-灾区A", Status: models.PackageStatusReceived, ResponsiblePerson: "孙伟", PackDate: "2024-05-14", BatchID: 6, SortingListID: 7, Quantity: 50, PackageType: "应急箱", Weight: 30.0, IsMixedBatch: true},
		{PackageCode: "PKG-006-002", PackageName: "应急物资包裹-灾区B", Status: models.PackageStatusShipped, ResponsiblePerson: "孙伟", PackDate: "2024-05-14", BatchID: 6, SortingListID: 7, Quantity: 45, PackageType: "应急箱", Weight: 28.0, IsMixedBatch: true},
	}

	for _, pkg := range packages {
		pkg.CreatedAt = time.Now()
		pkg.UpdatedAt = time.Now()
		repo.Create(&pkg)
	}
	fmt.Printf("导入了 %d 条物资包数据\n", len(packages))
}

func seedCommunityQuotas(db *sql.DB) {
	repo := repositories.NewCommunityQuotaRepository(db)
	quotas := []models.CommunityQuota{
		{QuotaCode: "QUOTA-001", QuotaName: "城东社区配额", Status: models.QuotaStatusCompleted, ResponsiblePerson: "张明", CommunityName: "城东街道社区", CommunityLevel: models.CommunityLevelA, BatchID: 1, AllocatedQuantity: 100, ReceivedQuantity: 95, DemandLevel: 5, HistoricalDifference: -5, SuggestedQuantity: 100, IsOverIssued: false},
		{QuotaCode: "QUOTA-002", QuotaName: "城西社区配额", Status: models.QuotaStatusAllocated, ResponsiblePerson: "李华", CommunityName: "城西街道社区", CommunityLevel: models.CommunityLevelB, BatchID: 1, AllocatedQuantity: 80, ReceivedQuantity: 60, DemandLevel: 4, HistoricalDifference: 0, SuggestedQuantity: 80, IsOverIssued: false},
		{QuotaCode: "QUOTA-003", QuotaName: "南区社区配额", Status: models.QuotaStatusCompleted, ResponsiblePerson: "王强", CommunityName: "南区中心社区", CommunityLevel: models.CommunityLevelA, BatchID: 2, AllocatedQuantity: 150, ReceivedQuantity: 148, DemandLevel: 5, HistoricalDifference: -2, SuggestedQuantity: 150, IsOverIssued: false},
		{QuotaCode: "QUOTA-004", QuotaName: "北区社区配额", Status: models.QuotaStatusPending, ResponsiblePerson: "陈静", CommunityName: "北区街道社区", CommunityLevel: models.CommunityLevelC, BatchID: 2, AllocatedQuantity: 120, ReceivedQuantity: 0, DemandLevel: 3, HistoricalDifference: 0, SuggestedQuantity: 100, IsOverIssued: true},
		{QuotaCode: "QUOTA-005", QuotaName: "中心社区配额", Status: models.QuotaStatusAllocated, ResponsiblePerson: "刘洋", CommunityName: "市中心社区", CommunityLevel: models.CommunityLevelA, BatchID: 3, AllocatedQuantity: 200, ReceivedQuantity: 180, DemandLevel: 4, HistoricalDifference: -10, SuggestedQuantity: 200, IsOverIssued: false},
		{QuotaCode: "QUOTA-006", QuotaName: "灾区A社区配额", Status: models.QuotaStatusCompleted, ResponsiblePerson: "孙伟", CommunityName: "灾区A安置点", CommunityLevel: models.CommunityLevelA, BatchID: 6, AllocatedQuantity: 300, ReceivedQuantity: 295, DemandLevel: 5, HistoricalDifference: -5, SuggestedQuantity: 300, IsOverIssued: false},
		{QuotaCode: "QUOTA-007", QuotaName: "灾区B社区配额", Status: models.QuotaStatusAllocated, ResponsiblePerson: "周芳", CommunityName: "灾区B安置点", CommunityLevel: models.CommunityLevelB, BatchID: 6, AllocatedQuantity: 250, ReceivedQuantity: 200, DemandLevel: 5, HistoricalDifference: -20, SuggestedQuantity: 250, IsOverIssued: false},
		{QuotaCode: "QUOTA-008", QuotaName: "偏远社区配额", Status: models.QuotaStatusDraft, ResponsiblePerson: "吴刚", CommunityName: "偏远山区社区", CommunityLevel: models.CommunityLevelC, BatchID: 6, AllocatedQuantity: 180, ReceivedQuantity: 0, DemandLevel: 4, HistoricalDifference: 0, SuggestedQuantity: 150, IsOverIssued: true},
	}

	for _, quota := range quotas {
		quota.CreatedAt = time.Now()
		quota.UpdatedAt = time.Now()
		repo.Create(&quota)
	}
	fmt.Printf("导入了 %d 条社区配额数据\n", len(quotas))
}

func seedOutboundRecords(db *sql.DB) {
	repo := repositories.NewOutboundRecordRepository(db)
	records := []models.OutboundRecord{
		{RecordCode: "OUT-2024-001", RecordName: "城东社区出库记录", Status: models.OutboundStatusDelivered, ResponsiblePerson: "张明", OutboundDate: "2024-01-23", BatchID: 1, PackageID: 1, Quantity: 10, ReceiverName: "李站长", ReceiverPhone: "13800138001", Destination: "城东街道社区服务站"},
		{RecordCode: "OUT-2024-002", RecordName: "城西社区出库记录", Status: models.OutboundStatusShipped, ResponsiblePerson: "李华", OutboundDate: "2024-01-24", BatchID: 1, PackageID: 3, Quantity: 15, ReceiverName: "王主任", ReceiverPhone: "13800138002", Destination: "城西街道社区服务中心"},
		{RecordCode: "OUT-2024-003", RecordName: "南区社区出库记录", Status: models.OutboundStatusDelivered, ResponsiblePerson: "王强", OutboundDate: "2024-02-28", BatchID: 2, PackageID: 4, Quantity: 20, ReceiverName: "陈负责人", ReceiverPhone: "13800138003", Destination: "南区中心社区服务站"},
		{RecordCode: "OUT-2024-004", RecordName: "中心社区出库记录", Status: models.OutboundStatusDelivered, ResponsiblePerson: "刘洋", OutboundDate: "2024-03-20", BatchID: 3, PackageID: 7, Quantity: 30, ReceiverName: "赵站长", ReceiverPhone: "13800138004", Destination: "市中心社区服务中心"},
		{RecordCode: "OUT-2024-005", RecordName: "灾区A出库记录", Status: models.OutboundStatusDelivered, ResponsiblePerson: "孙伟", OutboundDate: "2024-05-15", BatchID: 6, PackageID: 9, Quantity: 50, ReceiverName: "周指挥", ReceiverPhone: "13800138005", Destination: "灾区A安置点物资站"},
		{RecordCode: "OUT-2024-006", RecordName: "灾区B出库记录", Status: models.OutboundStatusShipped, ResponsiblePerson: "周芳", OutboundDate: "2024-05-16", BatchID: 6, PackageID: 10, Quantity: 45, ReceiverName: "吴队长", ReceiverPhone: "13800138006", Destination: "灾区B安置点物资站"},
	}

	for _, record := range records {
		record.CreatedAt = time.Now()
		record.UpdatedAt = time.Now()
		repo.Create(&record)
	}
	fmt.Printf("导入了 %d 条出库记录数据\n", len(records))
}

func seedReceiptVouchers(db *sql.DB) {
	repo := repositories.NewReceiptVoucherRepository(db)
	vouchers := []models.ReceiptVoucher{
		{VoucherCode: "VCR-2024-001", VoucherName: "城东社区签收凭证", Status: models.VoucherStatusConfirmed, ResponsiblePerson: "张明", ReceiptDate: "2024-01-24", PackageID: 1, OutboundRecordID: 1, CommunityName: "城东街道社区", ReceiverName: "李站长", ReceiverIDCard: "310***********1234", ReceivedQuantity: 9, ExpectedQuantity: 10, DifferenceQuantity: -1, IsComplete: false},
		{VoucherCode: "VCR-2024-002", VoucherName: "南区社区签收凭证", Status: models.VoucherStatusConfirmed, ResponsiblePerson: "王强", ReceiptDate: "2024-03-01", PackageID: 4, OutboundRecordID: 3, CommunityName: "南区中心社区", ReceiverName: "陈负责人", ReceiverIDCard: "310***********5678", ReceivedQuantity: 20, ExpectedQuantity: 20, DifferenceQuantity: 0, IsComplete: true},
		{VoucherCode: "VCR-2024-003", VoucherName: "中心社区签收凭证", Status: models.VoucherStatusConfirmed, ResponsiblePerson: "刘洋", ReceiptDate: "2024-03-21", PackageID: 7, OutboundRecordID: 4, CommunityName: "市中心社区", ReceiverName: "赵站长", ReceiverIDCard: "310***********9012", ReceivedQuantity: 28, ExpectedQuantity: 30, DifferenceQuantity: -2, IsComplete: false},
		{VoucherCode: "VCR-2024-004", VoucherName: "灾区A签收凭证", Status: models.VoucherStatusConfirmed, ResponsiblePerson: "孙伟", ReceiptDate: "2024-05-16", PackageID: 9, OutboundRecordID: 5, CommunityName: "灾区A安置点", ReceiverName: "周指挥", ReceiverIDCard: "310***********3456", ReceivedQuantity: 48, ExpectedQuantity: 50, DifferenceQuantity: -2, IsComplete: false},
		{VoucherCode: "VCR-2024-005", VoucherName: "城西社区签收凭证", Status: models.VoucherStatusSupplement, ResponsiblePerson: "李华", ReceiptDate: "2024-01-25", PackageID: 3, OutboundRecordID: 2, CommunityName: "城西街道社区", ReceiverName: "王主任", ReceiverIDCard: "310***********7890", ReceivedQuantity: 0, ExpectedQuantity: 15, DifferenceQuantity: -15, IsComplete: false},
		{VoucherCode: "VCR-2024-006", VoucherName: "灾区B签收凭证", Status: models.VoucherStatusDraft, ResponsiblePerson: "周芳", ReceiptDate: "2024-05-17", PackageID: 10, OutboundRecordID: 6, CommunityName: "灾区B安置点", ReceiverName: "吴队长", ReceiverIDCard: "310***********2345", ReceivedQuantity: 0, ExpectedQuantity: 45, DifferenceQuantity: -45, IsComplete: false},
	}

	for _, voucher := range vouchers {
		voucher.CreatedAt = time.Now()
		voucher.UpdatedAt = time.Now()
		repo.Create(&voucher)
	}
	fmt.Printf("导入了 %d 条签收凭证数据\n", len(vouchers))
}

func seedDifferenceSheets(db *sql.DB) {
	repo := repositories.NewDifferenceSheetRepository(db)
	sheets := []models.DifferenceSheet{
		{SheetCode: "DIFF-2024-001", SheetName: "城东社区短缺差异单", Status: models.DifferenceSheetStatusResolved, ResponsiblePerson: "张明", ReportDate: "2024-01-25", VoucherID: 1, PackageID: 1, ExpectedQuantity: 10, ActualQuantity: 9, DifferenceQuantity: -1, DifferenceType: models.DifferenceTypeShortage, DifferenceReason: "运输过程中丢失1件", Handler: "张明", HandleDeadline: "2024-01-27", HandleResult: "已补发1件，问题解决"},
		{SheetCode: "DIFF-2024-002", SheetName: "中心社区短缺差异单", Status: models.DifferenceSheetStatusHandling, ResponsiblePerson: "刘洋", ReportDate: "2024-03-22", VoucherID: 3, PackageID: 7, ExpectedQuantity: 30, ActualQuantity: 28, DifferenceQuantity: -2, DifferenceType: models.DifferenceTypeShortage, DifferenceReason: "包装破损导致2件无法使用", Handler: "刘洋", HandleDeadline: "2024-03-25"},
		{SheetCode: "DIFF-2024-003", SheetName: "灾区A短缺差异单", Status: models.DifferenceSheetStatusPending, ResponsiblePerson: "孙伟", ReportDate: "2024-05-17", VoucherID: 4, PackageID: 9, ExpectedQuantity: 50, ActualQuantity: 48, DifferenceQuantity: -2, DifferenceType: models.DifferenceTypeShortage, DifferenceReason: "卸货时遗漏2件", Handler: "孙伟", HandleDeadline: "2024-05-20"},
		{SheetCode: "DIFF-2024-004", SheetName: "城西社区待补充差异单", Status: models.DifferenceSheetStatusDraft, ResponsiblePerson: "李华", ReportDate: "2024-01-26", VoucherID: 5, PackageID: 3, ExpectedQuantity: 15, ActualQuantity: 0, DifferenceQuantity: -15, DifferenceType: models.DifferenceTypeShortage, DifferenceReason: "签收凭证待补充", Handler: "李华", HandleDeadline: "2024-01-30"},
	}

	for _, sheet := range sheets {
		sheet.CreatedAt = time.Now()
		sheet.UpdatedAt = time.Now()
		repo.Create(&sheet)
	}
	fmt.Printf("导入了 %d 条差异单数据\n", len(sheets))
}

func seedRuleConfigs(db *sql.DB) {
	repo := repositories.NewRuleConfigRepository(db)
	rules := []models.RuleConfig{
		{RuleCode: "RULE-001", RuleName: "配额超发阈值规则", Status: models.RuleStatusActive, RuleType: models.RuleTypeQuotaOverIssue, RuleValue: "1.2", Threshold: 1.2, Description: "配额超过建议值20%时触发超发异常", IsEnabled: true, ResponsiblePerson: "系统管理员"},
		{RuleCode: "RULE-002", RuleName: "分拣准确率阈值规则", Status: models.RuleStatusActive, RuleType: models.RuleTypeAccuracyThreshold, RuleValue: "95", Threshold: 95.0, Description: "分拣准确率低于95%时触发异常", IsEnabled: true, ResponsiblePerson: "系统管理员"},
		{RuleCode: "RULE-003", RuleName: "物资有效期预警规则", Status: models.RuleStatusActive, RuleType: models.RuleTypeExpiryWarning, RuleValue: "30", Threshold: 30.0, Description: "物资有效期不足30天时触发预警", IsEnabled: true, ResponsiblePerson: "系统管理员"},
		{RuleCode: "RULE-004", RuleName: "需求等级权重规则", Status: models.RuleStatusActive, RuleType: models.RuleTypeDemandWeight, RuleValue: "1.5,1.3,1.0,0.8,0.6", Threshold: 0, Description: "需求等级1-5对应的配额权重", IsEnabled: true, ResponsiblePerson: "系统管理员"},
	}

	for _, rule := range rules {
		rule.CreatedAt = time.Now()
		rule.UpdatedAt = time.Now()
		repo.Create(&rule)
	}
	fmt.Printf("导入了 %d 条规则配置数据\n", len(rules))
}

func seedExceptionEvents(db *sql.DB) {
	repo := repositories.NewExceptionEventRepository(db)
	events := []models.ExceptionEvent{
		{EventCode: "EX-2024-001", EventName: "北区社区配额超发异常", Status: models.ExceptionStatusPending, EventType: models.EventTypeQuotaOverIssue, Severity: models.ExceptionSeverityHigh, EntityType: "community_quota", EntityID: 4, TriggerField: "allocated_quantity", TriggerValue: "120", ThresholdValue: 1.2, Handler: "陈静", HandleDeadline: "2024-03-01 18:00:00", ResponsiblePerson: "陈静", RelatedBatchID: 2, Remark: "配额120超过建议值100的20%阈值"},
		{EventCode: "EX-2024-002", EventName: "偏远社区配额超发异常", Status: models.ExceptionStatusPending, EventType: models.EventTypeQuotaOverIssue, Severity: models.ExceptionSeverityHigh, EntityType: "community_quota", EntityID: 8, TriggerField: "allocated_quantity", TriggerValue: "180", ThresholdValue: 1.2, Handler: "吴刚", HandleDeadline: "2024-05-20 18:00:00", ResponsiblePerson: "吴刚", RelatedBatchID: 6, Remark: "配额180超过建议值150的20%阈值"},
		{EventCode: "EX-2024-003", EventName: "分拣准确率低异常", Status: models.ExceptionStatusResolved, EventType: models.EventTypeAccuracyLow, Severity: models.ExceptionSeverityMedium, EntityType: "sorting_list", EntityID: 8, TriggerField: "accuracy_rate", TriggerValue: "50", ThresholdValue: 95.0, Handler: "周芳", HandleTime: "2024-05-16 10:00:00", HandleResult: "重新分拣，准确率提升至98%", ResponsiblePerson: "周芳", RelatedBatchID: 6},
		{EventCode: "EX-2024-004", EventName: "签收凭证不完整异常", Status: models.ExceptionStatusHandling, EventType: models.EventTypeReceiptIncomplete, Severity: models.ExceptionSeverityMedium, EntityType: "receipt_voucher", EntityID: 5, TriggerField: "received_quantity", TriggerValue: "0", ThresholdValue: 0, Handler: "李华", HandleDeadline: "2024-01-30 18:00:00", ResponsiblePerson: "李华", RelatedBatchID: 1, Remark: "城西社区签收凭证待补充"},
	}

	for _, event := range events {
		event.CreatedAt = time.Now()
		event.UpdatedAt = time.Now()
		repo.Create(&event)
	}
	fmt.Printf("导入了 %d 条异常事件数据\n", len(events))
}
