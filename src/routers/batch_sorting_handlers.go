package routers

import (
	"charity-material-service/src/schemas"
	"charity-material-service/src/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

func listBatches(service *services.MaterialBatchService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.MaterialBatchListRequest{}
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

func createBatch(service *services.MaterialBatchService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.MaterialBatchCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		batch, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(batch))
	}
}

func getBatch(service *services.MaterialBatchService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		batch, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "batch not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(batch))
	}
}

func updateBatch(service *services.MaterialBatchService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.MaterialBatchUpdateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		batch, err := service.Update(id, req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(batch))
	}
}

func deleteBatch(service *services.MaterialBatchService) echo.HandlerFunc {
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

func transitionBatchStatus(service *services.MaterialBatchService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.StatusTransitionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		batch, err := service.TransitionStatus(id, req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(batch))
	}
}

func listSortingLists(service *services.SortingListService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.SortingListListRequest{}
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

func createSortingList(service *services.SortingListService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.SortingListCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		list, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(list))
	}
}

func getSortingList(service *services.SortingListService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		list, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "sorting list not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(list))
	}
}

func deleteSortingList(service *services.SortingListService) echo.HandlerFunc {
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

func transitionSortingListStatus(service *services.SortingListService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.StatusTransitionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		list, err := service.TransitionStatus(id, req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(list))
	}
}

func precheckSortingList(service *services.SortingListService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.SortingListPreCheckRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		result, err := service.PreCheckImport(req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(result))
	}
}
