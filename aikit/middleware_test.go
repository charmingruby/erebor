package aikit //nolint:testpackage // Exercise the internal middleware's model hook directly.

import (
	"context"
	"errors"
	"testing"

	genai "github.com/firebase/genkit/go/ai"
)

func TestToolPolicy(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		calls     []string
		wantError bool
	}{
		{name: "no request"},
		{name: "allowed", calls: []string{"lookup"}},
		{name: "unavailable", calls: []string{"unknown"}, wantError: true},
		{name: "multiple", calls: []string{"lookup", "lookup"}, wantError: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			hooks, err := toolPolicyMiddleware().New(t.Context())
			if err != nil {
				t.Fatal(err)
			}

			response := &genai.ModelResponse{Message: &genai.Message{}}
			for _, name := range tc.calls {
				response.Message.Content = append(response.Message.Content,
					genai.NewToolRequestPart(&genai.ToolRequest{Name: name}))
			}
			params := &genai.ModelParams{Request: &genai.ModelRequest{
				Tools: []*genai.ToolDefinition{{Name: "lookup"}},
			}}
			got, err := hooks.WrapModel(t.Context(), params,
				func(context.Context, *genai.ModelParams) (*genai.ModelResponse, error) {
					return response, nil
				})

			if tc.wantError {
				if !errors.Is(err, ErrInference) || got != nil {
					t.Fatalf("response = %v, error = %v", got, err)
				}
				return
			}
			if err != nil || got != response {
				t.Fatalf("response = %v, error = %v", got, err)
			}
		})
	}
}
