//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package openfigi_test

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	openfigi "github.com/tdrn-org/go-openfigi"
	"github.com/tdrn-org/go-openfigi/api"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

func TestGetMappingValuesKey(t *testing.T) {
	client := newClient(t)
	response, err := client.GetMappingValuesKey(t.Context(), api.Currency)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode())
}

func newClient(t *testing.T) *openfigi.Client {
	// Enable HTTP recording
	maskedAPIKey := "<masked>"
	maskAuthorizationHeader := func(i *cassette.Interaction) error {
		i.Request.Headers["X-Openfigi-Apikey"] = []string{maskedAPIKey}
		return nil
	}
	normalizedBodyMatcher := func(r *http.Request, i cassette.Request) bool {
		_, _ = io.ReadAll(r.Body)
		i.Body = ""
		return cassette.DefaultMatcher(r, i)
	}
	vcr, err := recorder.New(filepath.Join("testdata", strings.ReplaceAll(t.Name(), "/", "_")), recorder.WithHook(maskAuthorizationHeader, recorder.AfterCaptureHook), recorder.WithMatcher(normalizedBodyMatcher))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vcr.Stop())
	})
	apiKey := maskedAPIKey
	if vcr.IsRecording() {
		apiKey = os.Getenv("OPENFIGI_API_KEY")
	}
	client, err := openfigi.NewClient(openfigi.DefaultAPIURL, apiKey, openfigi.WithHttpClient(vcr.GetDefaultClient()))
	require.NoError(t, err)
	return client
}
