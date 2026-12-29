package aikit

import (
	"context"
	"fmt"

	genai "github.com/firebase/genkit/go/ai"

	"github.com/charmingruby/erebor/o11y/logging"
)

func toolPolicyMiddleware() genai.Middleware {
	return genai.MiddlewareFunc(func(context.Context) (*genai.Hooks, error) {
		return &genai.Hooks{
			WrapModel: func(
				ctx context.Context,
				params *genai.ModelParams,
				next genai.ModelNext,
			) (*genai.ModelResponse, error) {
				response, err := next(ctx, params)
				if err != nil {
					return nil, err
				}

				requests := response.ToolRequests()
				if len(requests) == 0 {
					return response, nil
				}
				if len(requests) > 1 {
					return nil, fmt.Errorf("%w: only one tool call per turn is allowed", ErrInference)
				}

				name := requests[0].ToolRequest.Name
				for _, tool := range params.Request.Tools {
					if tool.Name == name {
						return response, nil
					}
				}

				return nil, fmt.Errorf("%w: unavailable tool %q", ErrInference, name)
			},
		}, nil
	})
}

func agentObserverMiddleware(name string) genai.Middleware {
	return genai.MiddlewareFunc(func(context.Context) (*genai.Hooks, error) {
		return &genai.Hooks{
			WrapTool: func(
				ctx context.Context,
				params *genai.ToolParams,
				next genai.ToolNext,
			) (*genai.MultipartToolResponse, error) {
				result, err := next(ctx, params)

				logging.LoggerFromContext(ctx).InfoContext(ctx, "agent tool finished",
					"agent", name,
					"tool", params.Request.Name,
					"success", err == nil,
				)

				return result, err
			},
		}, nil
	})
}
