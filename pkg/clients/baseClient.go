package clients

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/url"

	"github.com/spf13/viper"
)

type Client struct {
	serviceName       string
	token             string
	baseUrl           string
	header            http.Header
	additionalHeaders http.Header
	HttpClient        *http.Client
	ctx               context.Context
}

func NewBaseClient(serviceName string) *Client {
	token := viper.GetString("services." + serviceName + ".bearer")
	baseUrl := viper.GetString("services." + serviceName + ".url")

	cfg := loadConfig(serviceName)

	transport := &http.Transport{
		MaxIdleConns:    cfg.MaxIdleConns,
		IdleConnTimeout: cfg.IdleConnTimeout,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.TLSSkipVerify,
		},
	}

	if cfg.Proxy != "" {
		transport.Proxy = func(_ *http.Request) (*url.URL, error) {
			return url.Parse(cfg.Proxy)
		}
	}
	return &Client{
		serviceName: serviceName,
		token:       token,
		baseUrl:     baseUrl,
		HttpClient: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
	}
}

func (c *Client) getRequest(method string, url string, body io.Reader) (*http.Request, error) {
	var req *http.Request
	var err error

	switch c.ctx {
	case nil:
		req, err = http.NewRequest(method, c.baseUrl+url, body)
	default:
		req, err = http.NewRequestWithContext(c.ctx, method, c.baseUrl+url, body)
	}

	return req, err
}

func (c *Client) WithHeaders(req http.Header) *Client {
	c.header = req
	return c
}

func (c *Client) DoRequest(url, method string, payload, result interface{}) error {
	data, err := c.DoRequestWithoutUnmarshal(url, method, payload)
	if err != nil {
		return fmt.Errorf("Error in do request: %w", err)
	}

	if result != nil {
		if err := json.Unmarshal(data, &result); err != nil {
			return fmt.Errorf("error in unamrshal: %s", err)
		}
	}

	return nil

}

func (c *Client) DoRequestWithoutUnmarshal(url, method string, payload interface{}) ([]byte, error) {
	var body io.Reader
	var data []byte
	var err error

	if payload != nil {
		data, err = json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("Error in do marshal json: %s", err)
		}

		body = bytes.NewBuffer(data)
	}

	req, err := c.getRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("Error in get request: %s", err)
	}

	if c.header != nil {
		maps.Copy(req.Header, c.header)
	} else {
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")
	}

	for key, value := range c.additionalHeaders {
		req.Header[key] = value
	}

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Error in do request: %s", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("Error status code not 2xx : %d, resp.body:%s", resp.StatusCode, string(data))
	}

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return respData, nil
}

// removed

func (c *Client) WithContext(ctx context.Context) *Client {
	c.ctx = ctx
	return c
}

func (c *Client) WithAdditionalHeaders(header http.Header) *Client {
	c.additionalHeaders = header
	return c
}

func (s *Client) SetBaseHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
}

func (c *Client) DoRequestWithFileHeader(
	url string,
	method string,
	file *multipart.FileHeader,
	result interface{},
) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer src.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", file.Filename)
	if err != nil {
		return fmt.Errorf("create form file: %w", err)
	}

	if _, err = io.Copy(part, src); err != nil {
		return fmt.Errorf("copy file: %w", err)
	}

	if err = writer.Close(); err != nil {
		return fmt.Errorf("close writer: %w", err)
	}

	req, err := c.getRequest(method, url, &body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request failed: %s", string(b))
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}
