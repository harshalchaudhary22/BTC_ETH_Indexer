package server

import (
	"indexer/internal/server/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(blockHandler *handlers.BlockHandler, txHandler *handlers.TransactionHandler) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		// Block Routes
		api.GET("/blocks", blockHandler.ListBlocks)
		api.GET("/blocks/:chain/hash/:hash", blockHandler.GetBlockByHash)
		api.GET("/blocks/:chain/height/:height", blockHandler.GetBlockByHeight)

		// Transaction Routes
		api.GET("/transactions", txHandler.ListTransactions)
		api.GET("/transactions/:chain/:hash", txHandler.GetTransactionByHash)
		api.GET("/transactions/:chain/block/:blockHash", txHandler.ListTransactionsByBlock)
	}

	return r
}
