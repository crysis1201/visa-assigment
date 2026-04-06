package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/eazhilamuthan/visa-assesment/internal/store"
)

type Handler struct {
	store *store.Store
}

func New(s *store.Store) *Handler {
	return &Handler{store: s}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/accounts", h.CreateAccount)
	r.GET("/accounts/:accountId", h.GetAccount)
	r.POST("/transactions", h.CreateTransaction)
}

type createAccountRequest struct {
	DocumentNumber string `json:"document_number" binding:"required"`
}

func (h *Handler) CreateAccount(c *gin.Context) {
	var req createAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "document_number is required"})
		return
	}

	account, err := h.store.CreateAccount(req.DocumentNumber)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "account already exists or invalid data"})
		return
	}

	c.JSON(http.StatusCreated, account)
}

func (h *Handler) GetAccount(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("accountId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid account id"})
		return
	}

	account, err := h.store.GetAccount(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, account)
}

type createTransactionRequest struct {
	AccountID       int64   `json:"account_id" binding:"required"`
	OperationTypeID int     `json:"operation_type_id" binding:"required"`
	Amount          float64 `json:"amount" binding:"required"`
}

func (h *Handler) CreateTransaction(c *gin.Context) {
	var req createTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "account_id, operation_type_id, and amount are required"})
		return
	}

	tx, err := h.store.CreateTransaction(req.AccountID, req.OperationTypeID, req.Amount)
	if err != nil {
		if errors.Is(err, store.ErrAccountNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
			return
		}
		if errors.Is(err, store.ErrInvalidOpType) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid operation type"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusCreated, tx)
}
