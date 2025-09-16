package handlers

import (
	"erc20-listener/dto"
	"erc20-listener/service"
	"erc20-listener/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ContractHandler struct {
	svc service.ContractService
}

func NewContractHandlers(svc service.ContractService) *ContractHandler {
	return &ContractHandler{svc: svc}
}

func (s ContractHandler) Register(rg *gin.RouterGroup) {
	rg.GET("", s.List)
	rg.POST("", s.Create)
}

func (s ContractHandler) List(ctx *gin.Context) {
	items, err := s.svc.List(ctx)
	if err != nil {
		utils.RespondError(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]dto.ContractDTO, 0, len(items))
	for _, item := range items {
		out = append(out, dto.FromContractModel(item))
	}
	utils.RespondSuccess(ctx, out)
}

func (s ContractHandler) Create(ctx *gin.Context) {
	var req dto.CreateContractRequestDTO
	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {
		utils.RespondError(ctx, http.StatusBadRequest, err.Error())
		return
	}
	m := dto.ToContractModelCreate(req)
	if err := s.svc.Create(ctx.Request.Context(), &m); err != nil {
		utils.RespondError(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(ctx, dto.FromContractModel(m))
}
