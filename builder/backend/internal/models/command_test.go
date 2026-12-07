package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommandRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request *CommandRequest
		wantErr bool
	}{
		{
			name: "valid request with empty JSON object",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`{}`),
			},
		},
		{
			name: "valid request with populated JSON object",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`{"key":"Space"}`),
			},
		},
		{
			name: "empty request type",
			request: &CommandRequest{
				RequestDetails: json.RawMessage(`{}`),
			},
			wantErr: true,
		},
		{
			name: "empty request details",
			request: &CommandRequest{
				RequestType: "keyDown",
			},
			wantErr: true,
		},
		{
			name: "nil request details",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: nil,
			},
			wantErr: true,
		},
		{
			name: "null request details",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`null`),
			},
			wantErr: true,
		},
		{
			name: "invalid JSON",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`{"key":}`),
			},
			wantErr: true,
		},
		{
			name: "whitespace only request details",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage("   \n\t "),
			},
			wantErr: true,
		},
		{
			name: "valid JSON null with surrounding whitespace",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage("  null  "),
			},
			wantErr: true,
		},
		{
			name: "valid JSON array",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`[]`),
			},
		},
		{
			name: "valid JSON string",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`"value"`),
			},
		},
		{
			name: "valid JSON number",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`123`),
			},
		},
		{
			name: "valid JSON boolean",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage(`true`),
			},
		},
		{
			name: "valid JSON object with whitespace",
			request: &CommandRequest{
				RequestType:    "keyDown",
				RequestDetails: json.RawMessage("  {\"key\":\"Space\"}  "),
			},
		},
		{
			name: "valid JSON object with nested values",
			request: &CommandRequest{
				RequestType: "keyDown",
				RequestDetails: json.RawMessage(
					`{"key":"Space","metadata":{"device":"keyboard","pressed":true}}`,
				),
			},
		},
		{
			name: "request type with whitespace",
			request: &CommandRequest{
				RequestType:    "   ",
				RequestDetails: json.RawMessage(`{}`),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
