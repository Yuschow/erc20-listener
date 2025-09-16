package handlers

import (
	"erc20-listener/dto"
	"erc20-listener/service"
	"erc20-listener/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserAddressHandler struct {
	svc service.UserAddressService
}

type UserBalanceHandler struct {
	svc service.UserBalanceService
}

type BalanceChangeHandler struct {
	svc service.BalanceChangeService
}

func NewUserAddressHandler(svc service.UserAddressService) *UserAddressHandler {
	return &UserAddressHandler{svc: svc}
}

func NewUserBalanceHandler(svc service.UserBalanceService) *UserBalanceHandler {
	return &UserBalanceHandler{svc: svc}
}

func NewBalanceChangeHandler(svc service.BalanceChangeService) *BalanceChangeHandler {
	return &BalanceChangeHandler{svc: svc}
}

func (h *UserAddressHandler) Register(rg *gin.RouterGroup) {
	rg.GET("/addresses/:user_id", h.List)
	rg.POST("/addresses", h.Create)
}

func (h *UserBalanceHandler) Register(rg *gin.RouterGroup) {
	rg.POST("/balances/:user_id", h.ListPage)
	rg.GET("/balances/:user_id/:token_id", h.Get)
}

func (h *BalanceChangeHandler) Register(rg *gin.RouterGroup) {
	rg.POST("/balance_changes/:user_id", h.ListPage)
}

func (h *UserAddressHandler) List(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid user_id"})
		return
	}
	items, err := h.svc.List(c.Request.Context(), id)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]dto.UserAddressDTO, 0, len(items))
	for _, item := range items {
		out = append(out, dto.FromUserAddressModel(item))
	}
	utils.RespondSuccess(c, out)
}

func (h *UserAddressHandler) Create(c *gin.Context) {
	var req dto.CreateUserAddressRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	m := dto.ToUserAddressModelCreate(req)
	if err := h.svc.Create(c.Request.Context(), &m); err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(c, dto.FromUserAddressModel(m))
}

func (h *UserBalanceHandler) ListPage(c *gin.Context) {
	var req dto.ListPageRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "invalid user_id")
		return
	}
	items, total, err := h.svc.ListPage(c.Request.Context(), id, req.Page, req.Size)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	// 计算总页数（total=0 时为 0）
	totalPages := int((total + int64(req.Size) - 1) / int64(req.Size))
	out := make([]dto.UserBalanceDTO, 0, len(items))
	for _, item := range items {
		out = append(out, dto.FromUserBalanceModel(item))
	}
	utils.RespondSuccess(c, dto.ListPageResponse{
		Items:      out,
		Page:       req.Page,
		Size:       req.Size,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    req.Page < totalPages,
		HasPrev:    req.Page > 1,
	})
}

func (h *UserBalanceHandler) Get(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "invalid user_id")
		return
	}
	tokenIDStr := c.Param("token_id")
	tokenID, err := strconv.ParseUint(tokenIDStr, 10, 64)
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "invalid token_id")
		return
	}
	item, err := h.svc.Get(c.Request.Context(), id, tokenID)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(c, dto.FromUserBalanceModel(*item))
}

func (h *BalanceChangeHandler) ListPage(c *gin.Context) {
	var req dto.ListPageRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	idStr := c.Param("user_id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "invalid user_id")
		return
	}
	items, total, err := h.svc.ListPage(c.Request.Context(), id, req.Page, req.Size)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	// 计算总页数（total=0 时为 0）
	totalPages := int((total + int64(req.Size) - 1) / int64(req.Size))
	out := make([]dto.BalanceChangeDTO, 0, len(items))
	for _, item := range items {
		out = append(out, dto.FromBalanceChangeModel(item))
	}
	utils.RespondSuccess(c, dto.ListPageResponse{
		Items:      out,
		Page:       req.Page,
		Size:       req.Size,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    req.Page < totalPages,
		HasPrev:    req.Page > 1,
	})
}
