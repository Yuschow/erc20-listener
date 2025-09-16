package handlers

import (
	"net/http"

	"erc20-listener/dto"
	"erc20-listener/service"
	"erc20-listener/utils"

	"github.com/gin-gonic/gin"
)

type ChainHandler struct {
	svc service.ChainService
}

func NewChainHandler(svc service.ChainService) *ChainHandler {
	return &ChainHandler{svc: svc}
}

func (h *ChainHandler) Register(g *gin.RouterGroup) {
	g.GET("", h.List)
	g.POST("", h.Create)
}

func (h *ChainHandler) List(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]dto.ChainDTO, 0, len(items))
	for _, m := range items {
		out = append(out, dto.FromChainModel(m))
	}
	utils.RespondSuccess(c, out)
}

func (h *ChainHandler) Create(c *gin.Context) {
	var req dto.CreateChainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	m := dto.ToChainModelCreate(req)
	if err := h.svc.CreateAndVerify(c.Request.Context(), &m); err != nil {
		utils.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.RespondSuccess(c, dto.FromChainModel(m))
}
