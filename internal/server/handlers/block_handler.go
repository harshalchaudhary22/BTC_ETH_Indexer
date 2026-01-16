package handlers

import (
	"indexer/internal/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type BlockHandler struct {
	service service.BlockService
}

func NewBlockHandler(service service.BlockService) *BlockHandler {
	return &BlockHandler{service: service}
}

func (h *BlockHandler) GetBlockByHash(c *gin.Context) {
	chain := strings.ToUpper(c.Param("chain"))
	hash := c.Param("hash")

	block, err := h.service.GetBlockByHash(c.Request.Context(), chain, hash)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if block == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "block not found"})
		return
	}

	c.JSON(http.StatusOK, block)
}

func (h *BlockHandler) GetBlockByHeight(c *gin.Context) {
	chain := strings.ToUpper(c.Param("chain"))
	heightStr := c.Param("height")
	height, err := strconv.ParseUint(heightStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid height parameter"})
		return
	}

	block, err := h.service.GetBlockByHeight(c.Request.Context(), chain, height)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if block == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "block not found"})
		return
	}

	c.JSON(http.StatusOK, block)
}

func (h *BlockHandler) ListBlocks(c *gin.Context) {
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

	blocks, err := h.service.GetLatestBlocks(c.Request.Context(), chain, limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, blocks)
}
