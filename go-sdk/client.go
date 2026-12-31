// Package shopstream — тонкий клиент публичного API ShopStream.
//
// Все методы возвращают распакованное поле data из конверта ответа; при
// success: false или не-2xx статусе возвращается *APIError.
package shopstream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client — клиент публичного API ShopStream.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Option настраивает Client.
type Option func(*Client)

// WithHTTPClient задаёт свой *http.Client (таймауты, транспорт и т.п.).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// NewClient создаёт клиент.
//
// baseURL — базовый URL вместе с версией API (/api/v1),
// например "https://shop-stream.ru/api/v1".
func NewClient(apiKey, baseURL string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("shopstream: apiKey is required")
	}
	if baseURL == "" {
		return nil, errors.New("shopstream: baseURL is required")
	}
	c := &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// envelope — общий конверт ответа.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
}

// errorBody — тело ответа-ошибки: { error, url, statusCode, statusMessage, message, data? }.
type errorBody struct {
	Message string `json:"message"`
}

// ListServices — GET /services.
func (c *Client) ListServices(ctx context.Context) (*PublicServiceList, error) {
	var out PublicServiceList
	if err := c.do(ctx, http.MethodGet, "/services", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBalance — GET /balance.
func (c *Client) GetBalance(ctx context.Context) (*PublicBalance, error) {
	var out PublicBalance
	if err := c.do(ctx, http.MethodGet, "/balance", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCommentOrder — POST /orders/comments: заказ «Комментарии» (Telegram), пост уже
// вышел (PostURL) или запланирован (ChannelURL + StartAt). Сумму считает сервер.
func (c *Client) CreateCommentOrder(ctx context.Context, in CreateCommentOrderInput) (*PublicOrder, error) {
	var out PublicOrder
	if err := c.do(ctx, http.MethodPost, "/orders/comments", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTgServiceOrder — POST /orders/tg-services: заказ услуги Telegram
// (просмотры, подписчики, реакции, звёзды, нейрокомменты). Сумму считает сервер.
func (c *Client) CreateTgServiceOrder(ctx context.Context, in CreateTgServiceOrderInput) (*PublicOrder, error) {
	var out PublicOrder
	if err := c.do(ctx, http.MethodPost, "/orders/tg-services", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateSlayOrder — POST /orders/slay: заказ «Премия SLAY», выбор номинации,
// участника и количества голосов. Сумму считает сервер.
func (c *Client) CreateSlayOrder(ctx context.Context, in CreateSlayOrderInput) (*PublicOrder, error) {
	var out PublicOrder
	if err := c.do(ctx, http.MethodPost, "/orders/slay", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateChatOrder — POST /orders. Сумму считает сервер.
func (c *Client) CreateChatOrder(ctx context.Context, in CreateChatOrderInput) (*PublicOrder, error) {
	var out PublicOrder
	if err := c.do(ctx, http.MethodPost, "/orders", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetOrder — GET /orders/{id}.
func (c *Client) GetOrder(ctx context.Context, id string) (*PublicOrder, error) {
	var out PublicOrder
	path := "/orders/" + url.PathEscape(id)
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out interface{}) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("shopstream: marshal request: %w", err)
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return &APIError{Status: 0, Message: err.Error()}
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &APIError{Status: 0, Errors: err, Message: fmt.Sprintf("network error calling %s %s", method, path)}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)

	var env envelope
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			return &APIError{Status: resp.StatusCode, Errors: string(raw), Message: "invalid JSON response"}
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !env.Success {
		// Тело ошибки отдаём целиком (произвольный JSON), в сообщение — поле message.
		var body interface{} = string(raw)
		var parsed interface{}
		if json.Unmarshal(raw, &parsed) == nil && parsed != nil {
			body = parsed
		}
		msg := fmt.Sprintf("request failed: %s %s", method, path)
		var eb errorBody
		if json.Unmarshal(raw, &eb) == nil && eb.Message != "" {
			msg += ": " + eb.Message
		}
		return &APIError{Status: resp.StatusCode, Errors: body, Message: msg}
	}

	if out != nil && len(env.Data) > 0 {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return &APIError{Status: resp.StatusCode, Errors: err, Message: "cannot decode data payload"}
		}
	}
	return nil
}
