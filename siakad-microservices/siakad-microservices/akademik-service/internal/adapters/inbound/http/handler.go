package http

import (
	"net/http"

	"akademik-service/internal/core/domain"
	"akademik-service/internal/core/ports/input"

	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase input.AkademikUseCase
}

func NewHTTPHandler(uc input.AkademikUseCase) *HTTPHandler {
	return &HTTPHandler{useCase: uc}
}

func (h *HTTPHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "UP",
		"service": "akademik-service",
	})
}

func (h *HTTPHandler) TambahMahasiswa(c *gin.Context) {
	var req domain.Mahasiswa
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, "payload request tidak valid")
		return
	}

	res, err := h.useCase.TambahMahasiswa(c.Request.Context(), req)
	if err != nil {
		switch err {
		case domain.ErrNIMTidakValid:
			SendError(c, http.StatusBadRequest, err.Error())
		case domain.ErrMahasiswaSudahAda:
			SendError(c, http.StatusConflict, err.Error())
		default:
			SendError(c, http.StatusInternalServerError, "terjadi kesalahan internal")
		}
		return
	}

	SendSuccess(c, http.StatusCreated, res)
}

func (h *HTTPHandler) TambahNilai(c *gin.Context) {
	nim := c.Param("nim")
	var req domain.Nilai
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, "payload request tidak valid")
		return
	}

	err := h.useCase.TambahNilai(c.Request.Context(), nim, req)
	if err != nil {
		switch err {
		case domain.ErrMahasiswaTidakAda:
			SendError(c, http.StatusNotFound, err.Error())
		case domain.ErrSKSTidakValid, domain.ErrNilaiTidakValid:
			SendError(c, http.StatusBadRequest, err.Error())
		default:
			SendError(c, http.StatusInternalServerError, "terjadi kesalahan internal")
		}
		return
	}

	SendSuccess(c, http.StatusCreated, gin.H{"pesan": "nilai berhasil ditambahkan"})
}

func (h *HTTPHandler) GetTranskrip(c *gin.Context) {
	nim := c.Param("nim")
	res, err := h.useCase.GetTranskrip(c.Request.Context(), nim)
	if err != nil {
		if err == domain.ErrMahasiswaTidakAda {
			SendError(c, http.StatusNotFound, err.Error())
			return
		}
		SendError(c, http.StatusInternalServerError, "terjadi kesalahan internal")
		return
	}

	SendSuccess(c, http.StatusOK, res)
}

func (h *HTTPHandler) GetRingkasan(c *gin.Context) {
	nim := c.Param("nim")
	res, err := h.useCase.GetRingkasan(c.Request.Context(), nim)
	if err != nil {
		if err == domain.ErrMahasiswaTidakAda {
			SendError(c, http.StatusNotFound, err.Error())
			return
		}
		SendError(c, http.StatusInternalServerError, "terjadi kesalahan internal")
		return
	}

	SendSuccess(c, http.StatusOK, res)
}

func (h *HTTPHandler) ListMahasiswa(c *gin.Context) {
	res, err := h.useCase.ListMahasiswa(c.Request.Context())
	if err != nil {
		SendError(c, http.StatusInternalServerError, "terjadi kesalahan internal")
		return
	}

	SendSuccess(c, http.StatusOK, res)
}