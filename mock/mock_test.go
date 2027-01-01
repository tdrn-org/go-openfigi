//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package mock_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	openfigi "github.com/tdrn-org/go-openfigi"
	"github.com/tdrn-org/go-openfigi/api"
	"github.com/tdrn-org/go-openfigi/mock"
)

var testCurrencies []string = []string{"USD", "EUR"}

func TestGetMappingValuesKey(t *testing.T) {
	mock := mock.StartMockServer(&mockHandler{})
	defer mock.Stop(t.Context())
	client, err := openfigi.NewClient(mock.APIURL(), "")
	require.NoError(t, err)

	response, err := client.GetMappingValuesKey(t.Context(), api.Currency)
	require.NoError(t, err)
	require.NotNil(t, response)
	require.Equal(t, http.StatusOK, response.StatusCode())
	require.NotNil(t, response.JSON200)
	require.NotNil(t, response.JSON200.Values)
	require.Equal(t, testCurrencies, *response.JSON200.Values)
}

type mockHandler struct{}

func (h *mockHandler) GetMappingValuesKey(ctx context.Context, request api.GetMappingValuesKeyRequestObject) (api.GetMappingValuesKeyResponseObject, error) {
	return &api.GetMappingValuesKey200JSONResponse{Values: &testCurrencies}, nil
}
