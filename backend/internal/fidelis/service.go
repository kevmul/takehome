package fidelis

import (
	"context"

	"github.com/gin-gonic/gin"
)

type Service interface {
	ListPlans(ctx context.Context) *gin.Context
}

type svc struct{}
