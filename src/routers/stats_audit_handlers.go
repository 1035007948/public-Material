package routers

import (
	"charity-material-service/src/schemas"
	"charity-material-service/src/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

func getAccuracyStatistics(service *services.StatisticsService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.StatisticsQueryRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.GetAccuracyStatistics(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func getCompletionStatistics(service *services.StatisticsService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.StatisticsQueryRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.GetCompletionStatistics(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func getSatisfactionStatistics(service *services.StatisticsService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.StatisticsQueryRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.GetSatisfactionStatistics(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func listAuditLogs(service *services.AuditService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.AuditLogListRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.ListAuditLogs(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func listExceptions(service *services.AuditService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.ExceptionEventListRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.ListExceptionEvents(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func createException(service *services.AuditService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.ExceptionEventCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		event, err := service.CreateExceptionEvent(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(event))
	}
}

func handleException(service *services.AuditService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.ExceptionEventHandleRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		event, err := service.HandleExceptionEvent(id, req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(event))
	}
}

func listRules(service *services.RuleConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.RuleConfigListRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.List(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func createRule(service *services.RuleConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.RuleConfigCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		rule, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(rule))
	}
}

func getRule(service *services.RuleConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		rule, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "rule not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(rule))
	}
}

func updateRule(service *services.RuleConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.RuleConfigUpdateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		rule, err := service.Update(id, req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(rule))
	}
}

func deleteRule(service *services.RuleConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		if err := service.Delete(id); err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(map[string]bool{"deleted": true}))
	}
}

func generateQuotas(service *services.BusinessService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.GenerateQuotaRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.GenerateQuotas(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func validateConsistency(service *services.BusinessService) echo.HandlerFunc {
	return func(c echo.Context) error {
		type Request struct {
			BatchID int64 `json:"batch_id"`
		}
		req := &Request{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		isValid, errors, warnings := service.ValidateConsistency(req.BatchID)
		return c.JSON(http.StatusOK, schemas.SuccessResponse(map[string]interface{}{
			"is_valid": isValid,
			"errors":   errors,
			"warnings": warnings,
		}))
	}
}

func batchImport(service *services.BusinessService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.BatchImportRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.BatchImport(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}
