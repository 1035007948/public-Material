package routers

import (
	"charity-material-service/src/schemas"
	"charity-material-service/src/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

func listPackages(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.MaterialPackageListRequest{}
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

func createPackage(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.MaterialPackageCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		pkg, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(pkg))
	}
}

func getPackage(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		pkg, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "package not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(pkg))
	}
}

func deletePackage(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		if err := service.Delete(id, getOperator(c)); err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(map[string]bool{"deleted": true}))
	}
}

func transitionPackageStatus(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.StatusTransitionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		pkg, err := service.TransitionStatus(id, req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(pkg))
	}
}

func calculatePackages(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.PackageCalculationRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.CalculatePackages(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func archivePackage(service *services.MaterialPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.ArchivePackageRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.ArchivePackage(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func listQuotas(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.CommunityQuotaListRequest{}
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

func createQuota(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.CommunityQuotaCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		quota, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(quota))
	}
}

func getQuota(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		quota, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "quota not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(quota))
	}
}

func deleteQuota(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		if err := service.Delete(id, getOperator(c)); err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(map[string]bool{"deleted": true}))
	}
}

func transitionQuotaStatus(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.StatusTransitionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		quota, err := service.TransitionStatus(id, req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(quota))
	}
}

func suggestQuota(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.QuotaSuggestionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.CalculateSuggestion(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}

func checkOverIssue(service *services.CommunityQuotaService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.QuotaOverIssueCheckRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.CheckOverIssue(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}
