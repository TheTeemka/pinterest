package clients

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"time"
)

type LocalImageStorageClient struct {
	address string
	client  *http.Client
}

func NewLocalImageStorageClient(address string) (*LocalImageStorageClient, error) {
	store := &LocalImageStorageClient{
		address: address,
		client:  &http.Client{},
	}

	if err := store.Ping(); err != nil {
		return nil, err
	}

	return store, nil

}

func (c *LocalImageStorageClient) UploadImage(ctx context.Context, data []byte, contentType string, fileName string, folder string) (string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", filepath.Base(fileName))
	if err != nil {
		return "", err
	}

	_, err = part.Write(data)
	if err != nil {
		return "", err
	}

	key := fmt.Sprintf("%s/%d_%s", folder, time.Now().UnixNano(), filepath.Base(fileName))
	writer.WriteField("key", key)
	writer.Close()

	url := fmt.Sprintf("%s/upload", c.address)
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	res, err := c.client.Do(req)
	if err != nil {
		return "", err
	} else if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to upload image, status code: %d", res.StatusCode)
	}

	return key, nil
}

func (c *LocalImageStorageClient) DeleteImage(ctx context.Context, key string) error {
	url := fmt.Sprintf("%s/image/%s", c.address, key)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to delete request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete image: %w", err)
	} else if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to delete image, status code: %d", resp.StatusCode)
	}

	return nil
}

func (c *LocalImageStorageClient) ConstructURL(key string) string {
	url := fmt.Sprintf("%s/image/%s", c.address, key)
	return url
}

func (c *LocalImageStorageClient) Ping() error {
	url := fmt.Sprintf("%s/ping", c.address)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to ping request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to ping image: %w", err)
	} else if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to ping image, status code: %d", resp.StatusCode)
	}

	return nil
}
