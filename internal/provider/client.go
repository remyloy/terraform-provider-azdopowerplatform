package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type adoClient struct {
	orgURL string
	pat    string
	http   *http.Client
}

func newADOClient(orgURL, pat string) *adoClient {
	return &adoClient{
		orgURL: strings.TrimRight(orgURL, "/"),
		pat:    pat,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *adoClient) do(ctx context.Context, method, path string, body any) ([]byte, int, error) {
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		tflog.Info(ctx, "REST method", map[string]any{"method": method, "path": c.orgURL + path, "body": string(b)})
		buf = bytes.NewReader(b)
	} else {
		tflog.Info(ctx, "REST method", map[string]any{"method": method, "path": c.orgURL + path})
	}

	req, err := http.NewRequestWithContext(ctx, method, c.orgURL+path, buf)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Azure DevOps PAT via Basic auth: base64(":PAT")
	basic := base64.StdEncoding.EncodeToString([]byte(":" + c.pat))
	req.Header.Set("Authorization", "Basic "+basic)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	rb, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	tflog.Info(ctx, "REST method", map[string]any{"method": method, "path": c.orgURL + path, "status": resp.StatusCode, "body": string(rb)})

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Include server body for debugging.
		return rb, resp.StatusCode, fmt.Errorf("ado api error: %s (status %d): %s", method+" "+path, resp.StatusCode, string(rb))
	}
	return rb, resp.StatusCode, nil
}
