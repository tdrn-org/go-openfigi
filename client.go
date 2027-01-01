//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package openfigi

import (
	"context"
	"net/http"
	"net/url"
)

// DefaultAPIURL defines the default base URL for the OpenFIGI API.
var DefaultAPIURL *url.URL = func() *url.URL {
	defaultBaseURL, err := url.Parse("https://api.openfigi.com/v3")
	if err != nil {
		panic(err)
	}
	return defaultBaseURL
}()

// NewClient creates a new Client instance using the given
// endpoint URL as well as Client options.
func NewClient(apiURL *url.URL, apiKey string, options ...ClientOption) (*Client, error) {
	prepareReq := func(ctx context.Context, req *http.Request) error {
		if apiKey != "" {
			req.Header.Set("X-Openfigi-Apikey", apiKey)
		}
		return nil
	}
	return newClient(apiURL, append(options, WithRequestEditors(prepareReq))...)
}
