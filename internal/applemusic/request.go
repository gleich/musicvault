package applemusic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.mattglei.ch/timber"
)

func Request[T any](client *http.Client, req *http.Request) (T, error) {
	var zeroValue T // to be used as nil
	var body []byte
	retries := 0
	for {
		ctx, cancel := context.WithTimeout(req.Context(), 1*time.Minute)
		defer cancel()
		req = req.WithContext(ctx)

		resp, err := client.Do(req)
		if err != nil {
			return zeroValue, fmt.Errorf("%w sending request to %s failed", err, req.URL.String())
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			timber.Warning(
				resp.StatusCode,
				fmt.Sprintf("(%s)", strings.ToLower(http.StatusText(resp.StatusCode))),
				"to",
				req.URL.String(),
			)
			if retries < 3 {
				timber.Warning("retrying request in 30 seconds...")
				time.Sleep(30 * time.Second)
				retries++
				continue
			}
			return zeroValue, fmt.Errorf("unexpected status code of %d returned", resp.StatusCode)
		}

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return zeroValue, fmt.Errorf("%w reading response body failed", err)
		}

		err = resp.Body.Close()
		if err != nil {
			return zeroValue, fmt.Errorf("%w failed to close response body", err)
		}
		break
	}

	var data T

	err := json.Unmarshal(body, &data)
	if err != nil {
		timber.Debug(string(body))
		return data, fmt.Errorf("%w failed to parse json", err)
	}

	return data, nil
}
