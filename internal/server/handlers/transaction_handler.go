package handlers

import (
	"indexer/internal/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	service service.TransactionService
}

func NewTransactionHandler(service service.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

func (h *TransactionHandler) GetTransactionByHash(c *gin.Context) {
	chain := strings.ToUpper(c.Param("chain"))
	hash := c.Param("hash")

	tx, err := h.service.GetTransactionByHash(c.Request.Context(), chain, hash)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if tx == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
		return
	}

	c.JSON(http.StatusOK, tx)
}

func (h *TransactionHandler) ListTransactionsByBlock(c *gin.Context) {
	chain := strings.ToUpper(c.Param("chain"))
	blockHash := c.Param("blockHash")

	txs, err := h.service.ListTransactionsByBlock(c.Request.Context(), chain, blockHash)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Return empty list instead of null if empty
	if txs == nil {
		c.JSON(http.StatusOK, []string{})
		return
	}

	c.JSON(http.StatusOK, txs)
}

func (h *TransactionHandler) ListTransactions(c *gin.Context) {
	chain := strings.ToUpper(c.Query("chain"))
	limitStr := c.DefaultQuery("limit", "10")
	limit, echoErr := strconv.Atoi(limitStr)
	if echoErr != nil || (limit <= 0 && limit != -1) {
		limit = 10
	}

	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page parameter"})
		return
	}

	offset := (page - 1) * limit

	txs, err := h.service.GetLatestTransactions(c.Request.Context(), chain, limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if txs == nil {
		c.JSON(http.StatusOK, []string{})
		return
	}

	c.JSON(http.StatusOK, txs)
}
