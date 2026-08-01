package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"rekap-service/internal/core/domain"
	"rekap-service/internal/core/ports/output"
)

type httpAkademikClient struct {
	baseURL string
	client  *http.Client
}

type standardEnvelope struct {
	Sukses bool            `json:"sukses"`
	Data   json.RawMessage `json:"data"`
	Error  string          `json:"error"`
}

func NewHTTPAkademikClient(baseURL string, timeout time.Duration) output.AkademikClient {
	return &httpAkademikClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *httpAkademikClient) DaftarMahasiswa(ctx context.Context) ([]domain.Ringkasan, error) {
	url := fmt.Sprintf("%s/api/v1/mahasiswa", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	injectRequestID(ctx, req)

	resp, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, domain.ErrAkademikTimeout
		}
		return nil, domain.ErrAkademikTidakTersedia
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, domain.ErrAkademikTidakTersedia
	}

	var env standardEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return nil, fmt.Errorf("kesalahan format json: %w", err)
	}

	var list []domain.Ringkasan
	if err := json.Unmarshal(env.Data, &list); err != nil {
		return nil, fmt.Errorf("kesalahan unmarshal data: %w", err)
	}

	return list, nil
}

func (c *httpAkademikClient) Ringkasan(ctx context.Context, nim string) (domain.Ringkasan, error) {
	url := fmt.Sprintf("%s/api/v1/mahasiswa/%s/ringkasan", c.baseURL, nim)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.Ringkasan{}, err
	}

	injectRequestID(ctx, req)

	resp, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return domain.Ringkasan{}, domain.ErrAkademikTimeout
		}
		return domain.Ringkasan{}, domain.ErrAkademikTidakTersedia
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return domain.Ringkasan{}, domain.ErrMahasiswaTidakAda
	}
	if resp.StatusCode >= 500 {
		return domain.Ringkasan{}, domain.ErrAkademikTidakTersedia
	}

	var env standardEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return domain.Ringkasan{}, fmt.Errorf("kesalahan format json: %w", err)
	}

	var data domain.Ringkasan
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return domain.Ringkasan{}, fmt.Errorf("kesalahan unmarshal data: %w", err)
	}

	return data, nil
}

func injectRequestID(ctx context.Context, req *http.Request) {
	if reqID, ok := ctx.Value("X-Request-ID").(string); ok && reqID != "" {
		req.Header.Set("X-Request-ID", reqID)
	}
}