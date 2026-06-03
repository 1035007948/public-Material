package routers

import (
	"charity-material-service/src/schemas"
	"charity-material-service/src/services"
	"net/http"

	"github.com/labstack/echo/v4"
)

func listOutbounds(service *services.OutboundRecordService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.OutboundRecordListRequest{}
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

func createOutbound(service *services.OutboundRecordService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.OutboundRecordCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		record, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(record))
	}
}

func getOutbound(service *services.OutboundRecordService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		record, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "outbound record not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(record))
	}
}

func deleteOutbound(service *services.OutboundRecordService) echo.HandlerFunc {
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

func transitionOutboundStatus(service *services.OutboundRecordService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.StatusTransitionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		record, err := service.TransitionStatus(id, req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(record))
	}
}

func listVouchers(service *services.ReceiptVoucherService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.ReceiptVoucherListRequest{}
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

func createVoucher(service *services.ReceiptVoucherService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.ReceiptVoucherCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		voucher, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(voucher))
	}
}

func getVoucher(service *services.ReceiptVoucherService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		voucher, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "voucher not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(voucher))
	}
}

func deleteVoucher(service *services.ReceiptVoucherService) echo.HandlerFunc {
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

func transitionVoucherStatus(service *services.ReceiptVoucherService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.StatusTransitionRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		voucher, err := service.TransitionStatus(id, req)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(voucher))
	}
}

func listDifferences(service *services.DifferenceSheetService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.DifferenceSheetListRequest{}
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

func createDifference(service *services.DifferenceSheetService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := &schemas.DifferenceSheetCreateRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		sheet, err := service.Create(req, getOperator(c))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusCreated, schemas.SuccessResponse(sheet))
	}
}

func getDifference(service *services.DifferenceSheetService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		sheet, err := service.GetByID(id)
		if err != nil {
			return c.JSON(http.StatusNotFound, schemas.ErrorResponse(404, "difference sheet not found"))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(sheet))
	}
}

func deleteDifference(service *services.DifferenceSheetService) echo.HandlerFunc {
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

func handleDifference(service *services.DifferenceSheetService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id, err := parseID(c)
		if err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, "invalid id"))
		}

		req := &schemas.DifferenceSheetHandleRequest{}
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, schemas.ErrorResponse(400, err.Error()))
		}

		sheet, err := service.Handle(id, req)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, schemas.ErrorResponse(500, err.Error()))
		}

		return c.JSON(http.StatusOK, schemas.SuccessResponse(sheet))
	}
}
