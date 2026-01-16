package btc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"indexer/internal/config"
	"indexer/internal/model"
	"net/http"
	"time"
)

type BTCClient struct {
	client  *http.Client
	url     string
	user    string
	pass    string
	timeout time.Duration
}

func NewBTCClient(cfg *config.BTCConfig) *BTCClient {
	return &BTCClient{
		client:  &http.Client{Timeout: 30 * time.Second},
		url:     cfg.RPCURL,
		user:    cfg.RPCUser,
		pass:    cfg.RPCPass,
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

// BTC Block structure from RPC
type RPCBlock struct {
	Hash              string           `json:"hash"`
	Height            uint64           `json:"height"`
	PreviousBlockHash string           `json:"previousblockhash"`
	Time              int64            `json:"time"`
	Tx                []RPCTransaction `json:"tx"`
}

type RPCTransaction struct {
	TxID string `json:"txid"`
	Vin  []struct {
		TxID     string `json:"txid,omitempty"`
		Vout     int    `json:"vout,omitempty"`
		Coinbase string `json:"coinbase,omitempty"`
	} `json:"vin"`
	Vout []struct {
		Value        float64 `json:"value"`
		N            int     `json:"n"`
		ScriptPubKey struct {
			Address   string   `json:"address,omitempty"`
			Addresses []string `json:"addresses,omitempty"`
		} `json:"scriptPubKey"`
	} `json:"vout"`
}

func (c *BTCClient) doRPC(ctx context.Context, method string, params []interface{}, result interface{}) error {
	reqBody := rpcRequest{
		JSONRPC: "1.0",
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
	req.SetBasicAuth(c.user, c.pass)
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

func (c *BTCClient) GetBlockCount(ctx context.Context) (uint64, error) {
	var count uint64
	err := c.doRPC(ctx, "getblockcount", nil, &count)
	return count, err
}

func (c *BTCClient) GetBlockHash(ctx context.Context, height uint64) (string, error) {
	var hash string
	err := c.doRPC(ctx, "getblockhash", []interface{}{height}, &hash)
	return hash, err
}

func (c *BTCClient) GetBlock(ctx context.Context, hash string) (*model.Block, []*model.Transaction, error) {
	// verbosity 2 to get full tx details
	var rpcBlock RPCBlock
	err := c.doRPC(ctx, "getblock", []interface{}{hash, 2}, &rpcBlock)
	if err != nil {
		return nil, nil, err
	}

	block := &model.Block{
		Chain:      model.ChainBTC,
		Height:     rpcBlock.Height,
		Hash:       rpcBlock.Hash,
		ParentHash: rpcBlock.PreviousBlockHash,
		Timestamp:  time.Unix(rpcBlock.Time, 0),
	}

	var txs []*model.Transaction
	for _, rawTx := range rpcBlock.Tx {
		// Simplified value calculation: sum of outputs
		var totalValue float64
		var toAddress string
		var fromAddress string

		// Determine From Address (Coinbase check)
		if len(rawTx.Vin) > 0 {
			if rawTx.Vin[0].Coinbase != "" {
				fromAddress = "Coinbase"
			} else {
				// For regular inputs, without looking up prevTx, we can't know the address easily.
				// We leave it empty or set a placeholder if desired. User wants "hash instead of unknown".
				// But we don't have the hash.
				// We'll leave it empty to avoid misleading "Unknown" string if the frontend treats empty distinctively
				// OR we can set it to "Input" to signify it's standard input.
				// Let's stick to empty -> Frontend decides display, or "Inputs"
				fromAddress = "Inputs"
			}
		}

		// Naive approach: take the first output address as "To"
		for _, vout := range rawTx.Vout {
			totalValue += vout.Value
			if toAddress == "" {
				if vout.ScriptPubKey.Address != "" {
					toAddress = vout.ScriptPubKey.Address
				} else if len(vout.ScriptPubKey.Addresses) > 0 {
					toAddress = vout.ScriptPubKey.Addresses[0]
				}
			}
		}

		tx := &model.Transaction{
			Chain:     model.ChainBTC,
			Hash:      rawTx.TxID,
			BlockHash: rpcBlock.Hash,
			Height:    rpcBlock.Height,
			From:      fromAddress,
			To:        toAddress,
			Value:     fmt.Sprintf("%.8f", totalValue),
			Status:    "success", // BTC txs in main chain are successful
			Timestamp: block.Timestamp,
		}
		txs = append(txs, tx)
	}

	return block, txs, nil
}
