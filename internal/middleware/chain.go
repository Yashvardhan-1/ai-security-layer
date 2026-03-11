package middleware

import (
	"ai-security-layer/internal/model"
)

// Chain combines multiple middleware into a single middleware
func Chain(middlewares ...model.Middleware) model.Middleware {
	return func(executor model.ToolExecutor) model.ToolExecutor {
		// Apply middlewares in reverse order so the first middleware
		// in the list is the outermost (runs first on request, last on response)
		for i := len(middlewares) - 1; i >= 0; i-- {
			executor = middlewares[i](executor)
		}
		return executor
	}
}