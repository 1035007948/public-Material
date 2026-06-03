package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"charity-material-service/src/database"
	"charity-material-service/src/routers"

	"github.com/labstack/echo/v4"
)

func setupTestServer() (*echo.Echo, *httptest.ResponseRecorder) {
	e := echo.New()
	db := database.InitDB(":memory:")
	database.RunMigrations(db)
	routers.SetupRoutes(e, db)
	return e, httptest.NewRecorder()
}

func TestHealthEndpoint(t *testing.T) {
	e, rec := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestCreateMaterialBatch(t *testing.T) {
	e, rec := setupTestServer()

	batchData := map[string]interface{}{
		"batch_code":         "BATCH-TEST-001",
		"batch_name":         "测试物资批次",
		"responsible_person": "测试负责人",
		"batch_date":         "2024-06-01",
		"total_quantity":     100,
		"remaining_quantity": 100,
	}

	jsonData, _ := json.Marshal(batchData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/batches", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rec.Code)
	}
}

func TestListMaterialBatches(t *testing.T) {
	e, rec := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/batches?page=1&page_size=10", nil)
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestCreateSortingList(t *testing.T) {
	e, rec := setupTestServer()

	batchData := map[string]interface{}{
		"batch_code":         "BATCH-TEST-002",
		"batch_name":         "测试批次",
		"responsible_person": "测试人",
		"batch_date":         "2024-06-01",
		"total_quantity":     100,
	}
	jsonData, _ := json.Marshal(batchData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/batches", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	e.ServeHTTP(httptest.NewRecorder(), req)

	sortingData := map[string]interface{}{
		"list_code":          "SORT-TEST-001",
		"list_name":          "测试分拣清单",
		"responsible_person": "测试负责人",
		"sorting_date":       "2024-06-02",
		"batch_id":           1,
		"total_packages":     10,
	}
	jsonData, _ = json.Marshal(sortingData)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/sorting-lists", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rec.Code)
	}
}

func TestPrecheckSortingList(t *testing.T) {
	e, rec := setupTestServer()

	precheckData := map[string]interface{}{
		"list_code":   "SORT-PRECHECK-001",
		"batch_id":    1,
		"total_count": 50,
	}
	jsonData, _ := json.Marshal(precheckData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sorting-lists/precheck", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestCreateCommunityQuota(t *testing.T) {
	e, rec := setupTestServer()

	batchData := map[string]interface{}{
		"batch_code":         "BATCH-QUOTA-001",
		"batch_name":         "配额测试批次",
		"responsible_person": "测试人",
		"batch_date":         "2024-06-01",
		"total_quantity":     200,
	}
	jsonData, _ := json.Marshal(batchData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/batches", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	e.ServeHTTP(httptest.NewRecorder(), req)

	quotaData := map[string]interface{}{
		"quota_code":          "QUOTA-TEST-001",
		"quota_name":          "测试社区配额",
		"responsible_person":  "测试负责人",
		"community_name":      "测试社区",
		"community_level":     "A",
		"batch_id":            1,
		"allocated_quantity":  100,
		"demand_level":        5,
	}
	jsonData, _ = json.Marshal(quotaData)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/quotas", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rec.Code)
	}
}

func TestQuotaSuggestion(t *testing.T) {
	e, rec := setupTestServer()

	suggestData := map[string]interface{}{
		"community_id":          1,
		"batch_id":              1,
		"demand_level":          5,
		"available_stock":       500,
		"historical_difference": -10.0,
		"expiry_days":           60,
	}
	jsonData, _ := json.Marshal(suggestData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/quotas/suggest", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestOverIssueCheck(t *testing.T) {
	e, rec := setupTestServer()

	checkData := map[string]interface{}{
		"quota_id":           1,
		"requested_quantity": 150,
	}
	jsonData, _ := json.Marshal(checkData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/quotas/check-overissue", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestStatisticsEndpoints(t *testing.T) {
	e, _ := setupTestServer()

	endpoints := []string{
		"/api/v1/statistics/accuracy?start_date=2024-01-01&end_date=2024-12-31&dimension=daily&metric_type=accuracy_rate",
		"/api/v1/statistics/completion?start_date=2024-01-01&end_date=2024-12-31&dimension=batch&metric_type=completion_rate",
		"/api/v1/statistics/satisfaction?start_date=2024-01-01&end_date=2024-12-31&dimension=daily&metric_type=satisfaction_rate",
	}

	for _, endpoint := range endpoints {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Endpoint %s: Expected status 200, got %d", endpoint, rec.Code)
		}
	}
}

func TestAuditLogEndpoints(t *testing.T) {
	e, _ := setupTestServer()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit/logs?page=1&page_size=10", nil)
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/audit/exceptions?page=1&page_size=10", nil)
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestRuleConfigCRUD(t *testing.T) {
	e, rec := setupTestServer()

	ruleData := map[string]interface{}{
		"rule_code":   "RULE-TEST-001",
		"rule_name":   "测试规则",
		"rule_type":   "quota_over_issue",
		"rule_value":  "1.5",
		"threshold":   1.5,
		"is_enabled":  true,
	}
	jsonData, _ := json.Marshal(ruleData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rules", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rec.Code)
	}
}

func TestStatusTransition(t *testing.T) {
	e, rec := setupTestServer()

	batchData := map[string]interface{}{
		"batch_code":         "BATCH-STATUS-001",
		"batch_name":         "状态测试批次",
		"responsible_person": "测试人",
		"batch_date":         "2024-06-01",
		"total_quantity":     100,
	}
	jsonData, _ := json.Marshal(batchData)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/batches", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	e.ServeHTTP(httptest.NewRecorder(), req)

	statusData := map[string]interface{}{
		"to_status": "pending_review",
		"operator":  "测试操作员",
	}
	jsonData, _ = json.Marshal(statusData)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/batches/1/status", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}
