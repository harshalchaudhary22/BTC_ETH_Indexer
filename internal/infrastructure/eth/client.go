package eth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"indexer/internal/config"
	"indexer/internal/model"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ETHClient struct {
	client  *http.Client
	url     string
	timeout time.Duration
}

func NewETHClient(cfg *config.ETHConfig) *ETHClient {
	return &ETHClient{
		client:  &http.Client{Timeout: 30 * time.Second},
		url:     cfg.RPCURL,
		timeout: 30 * time.Second,
	}
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
	ID     int             `json:"id"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type RPCBlock struct {
	Number       string           `json:"number"`
	Hash         string           `json:"hash"`
	ParentHash   string           `json:"parentHash"`
	Timestamp    string           `json:"timestamp"`
	Transactions []RPCTransaction `json:"transactions"`
}

type RPCTransaction struct {
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	BlockNumber string `json:"blockNumber"`
	BlockHash   string `json:"blockHash"`
}

func (c *ETHClient) doRPC(ctx context.Context, method string, params []interface{}, result interface{}) error {
	reqBody := rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var rpcResp rpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return err
	}

	if rpcResp.Error != nil {
		return fmt.Errorf("rpc error: %d %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	if result != nil {
		return json.Unmarshal(rpcResp.Result, result)
	}
	return nil
}

func (c *ETHClient) GetBlockNumber(ctx context.Context) (uint64, error) {
	var result string
	err := c.doRPC(ctx, "eth_blockNumber", nil, &result)
	if err != nil {
		return 0, err
	}
	return parseHexUint64(result)
}

func (c *ETHClient) GetBlockByNumber(ctx context.Context, height uint64) (*model.Block, []*model.Transaction, error) {
	hexHeight := fmt.Sprintf("0x%x", height)
	var rpcBlock RPCBlock

	// true for full transaction objects
	err := c.doRPC(ctx, "eth_getBlockByNumber", []interface{}{hexHeight, true}, &rpcBlock)
	if err != nil {
		return nil, nil, err
	}
	if rpcBlock.Hash == "" {
		return nil, nil, fmt.Errorf("block not found")
	}

	blockNum, _ := parseHexUint64(rpcBlock.Number)
	timestamp, _ := parseHexUint64(rpcBlock.Timestamp)

	block := &model.Block{
		Chain:      model.ChainETH,
		Height:     blockNum,
		Hash:       rpcBlock.Hash,
		ParentHash: rpcBlock.ParentHash,
		Timestamp:  time.Unix(int64(timestamp), 0),
	}

	var txs []*model.Transaction
	for _, t := range rpcBlock.Transactions {
		valBig, _ := new(big.Int).SetString(strings.TrimPrefix(t.Value, "0x"), 16)

		tx := &model.Transaction{
			Chain:     model.ChainETH,
			Hash:      t.Hash,
			BlockHash: rpcBlock.Hash,
			Height:    blockNum,
			From:      t.From,
			To:        t.To,
			Value:     valBig.String(),
			Status:    "success", // In reality need to check receipt status, assuming success for simple indexer
			Timestamp: block.Timestamp,
		}
		txs = append(txs, tx)
	}

	return block, txs, nil
}

func parseHexUint64(hexStr string) (uint64, error) {
	clean := strings.TrimPrefix(hexStr, "0x")
	return strconv.ParseUint(clean, 16, 64)
}
