package routers

import (
	"charity-material-service/src/schemas"
	"charity-material-service/src/services"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, db *sql.DB) {
	api := e.Group("/api/v1")

	batchService := services.NewMaterialBatchService(db)
	sortingService := services.NewSortingListService(db)
	packageService := services.NewMaterialPackageService(db)
	quotaService := services.NewCommunityQuotaService(db)
	outboundService := services.NewOutboundRecordService(db)
	receiptService := services.NewReceiptVoucherService(db)
	differenceService := services.NewDifferenceSheetService(db)
	statisticsService := services.NewStatisticsService(db)
	auditService := services.NewAuditService(db)
	ruleService := services.NewRuleConfigService(db)
	businessService := services.NewBusinessService(db)

	batches := api.Group("/batches")
	batches.GET("", listBatches(batchService))
	batches.POST("", createBatch(batchService))
	batches.GET("/:id", getBatch(batchService))
	batches.PUT("/:id", updateBatch(batchService))
	batches.DELETE("/:id", deleteBatch(batchService))
	batches.POST("/:id/status", transitionBatchStatus(batchService))

	sortingLists := api.Group("/sorting-lists")
	sortingLists.GET("", listSortingLists(sortingService))
	sortingLists.POST("", createSortingList(sortingService))
	sortingLists.GET("/:id", getSortingList(sortingService))
	sortingLists.DELETE("/:id", deleteSortingList(sortingService))
	sortingLists.POST("/:id/status", transitionSortingListStatus(sortingService))
	sortingLists.POST("/precheck", precheckSortingList(sortingService))

	packages := api.Group("/packages")
	packages.GET("", listPackages(packageService))
	packages.POST("", createPackage(packageService))
	packages.GET("/:id", getPackage(packageService))
	packages.DELETE("/:id", deletePackage(packageService))
	packages.POST("/:id/status", transitionPackageStatus(packageService))
	packages.POST("/calculate", calculatePackages(packageService))
	packages.POST("/archive", archivePackage(packageService))

	quotas := api.Group("/quotas")
	quotas.GET("", listQuotas(quotaService))
	quotas.POST("", createQuota(quotaService))
	quotas.GET("/:id", getQuota(quotaService))
	quotas.DELETE("/:id", deleteQuota(quotaService))
	quotas.POST("/:id/status", transitionQuotaStatus(quotaService))
	quotas.POST("/suggest", suggestQuota(quotaService))
	quotas.POST("/check-overissue", checkOverIssue(quotaService))

	outbounds := api.Group("/outbounds")
	outbounds.GET("", listOutbounds(outboundService))
	outbounds.POST("", createOutbound(outboundService))
	outbounds.GET("/:id", getOutbound(outboundService))
	outbounds.DELETE("/:id", deleteOutbound(outboundService))
	outbounds.POST("/:id/status", transitionOutboundStatus(outboundService))

	vouchers := api.Group("/vouchers")
	vouchers.GET("", listVouchers(receiptService))
	vouchers.POST("", createVoucher(receiptService))
	vouchers.GET("/:id", getVoucher(receiptService))
	vouchers.DELETE("/:id", deleteVoucher(receiptService))
	vouchers.POST("/:id/status", transitionVoucherStatus(receiptService))

	differences := api.Group("/differences")
	differences.GET("", listDifferences(differenceService))
	differences.POST("", createDifference(differenceService))
	differences.GET("/:id", getDifference(differenceService))
	differences.DELETE("/:id", deleteDifference(differenceService))
	differences.POST("/:id/handle", handleDifference(differenceService))

	statistics := api.Group("/statistics")
	statistics.GET("/accuracy", getAccuracyStatistics(statisticsService))
	statistics.GET("/completion", getCompletionStatistics(statisticsService))
	statistics.GET("/satisfaction", getSatisfactionStatistics(statisticsService))

	audit := api.Group("/audit")
	audit.GET("/logs", listAuditLogs(auditService))
	audit.GET("/exceptions", listExceptions(auditService))
	audit.POST("/exceptions", createException(auditService))
	audit.POST("/exceptions/:id/handle", handleException(auditService))

	rules := api.Group("/rules")
	rules.GET("", listRules(ruleService))
	rules.POST("", createRule(ruleService))
	rules.GET("/:id", getRule(ruleService))
	rules.PUT("/:id", updateRule(ruleService))
	rules.DELETE("/:id", deleteRule(ruleService))

	business := api.Group("/business")
	business.POST("/generate-quotas", generateQuotas(businessService))
	business.POST("/validate-consistency", validateConsistency(businessService))
	business.POST("/batch-import", batchImport(businessService))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, schemas.SuccessResponse(map[string]string{"status": "healthy"}))
	})
}

func getOperator(c echo.Context) string {
	return c.QueryParam("operator")
}

func parseID(c echo.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}
