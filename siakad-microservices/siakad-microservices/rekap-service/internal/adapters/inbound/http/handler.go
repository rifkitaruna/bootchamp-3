package http

import (
	"net/http"
	"strconv"

	"rekap-service/internal/core/domain"
	"rekap-service/internal/core/ports/input"

	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase input.RekapUseCase
}

func NewHTTPHandler(uc input.RekapUseCase) *HTTPHandler {
	return &HTTPHandler{useCase: uc}
}

func (h *HTTPHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "UP",
		"service": "rekap-service",
	})
}

func (h *HTTPHandler) PerJurusan(c *gin.Context) {
	res, err := h.useCase.PerJurusan(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}
	SendSuccess(c, http.StatusOK, res)
}

func (h *HTTPHandler) TopIPK(c *gin.Context) {
	nStr := c.DefaultQuery("n", "3")
	n, err := strconv.Atoi(nStr)
	if err != nil || n <= 0 {
		SendError(c, http.StatusBadRequest, "parameter n harus berupa angka positif")
		return
	}

	res, err := h.useCase.TopIPK(c.Request.Context(), n)
	if err != nil {
		h.handleError(c, err)
		return
	}
	SendSuccess(c, http.StatusOK, res)
}

func (h *HTTPHandler) RingkasanMahasiswa(c *gin.Context) {
	nim := c.Param("nim")
	res, err := h.useCase.RingkasanMahasiswa(c.Request.Context(), nim)
	if err != nil {
		h.handleError(c, err)
		return
	}
	SendSuccess(c, http.StatusOK, res)
}

func (h *HTTPHandler) handleError(c *gin.Context, err error) {
	switch err {
	case domain.ErrAkademikTidakTersedia:
		SendError(c, http.StatusServiceUnavailable, err.Error())
	case domain.ErrAkademikTimeout:
		SendError(c, http.StatusGatewayTimeout, err.Error())
	case domain.ErrMahasiswaTidakAda:
		SendError(c, http.StatusNotFound, err.Error())
	default:
		SendError(c, http.StatusInternalServerError, "terjadi kesalahan internal")
	}
}