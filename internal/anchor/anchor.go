package anchor

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// 合约函数签名 anchor(bytes32) 的前 4 字节选择器
var anchorSelector = crypto.Keccak256([]byte("anchor(bytes32)"))[:4]

// ————————————————————————————————————————
// Anchor
// ————————————————————————————————————————

// Anchor 负责将证据哈希提交到 Base L2。
type Anchor struct {
	client   *ethclient.Client
	key      *ecdsa.PrivateKey
	contract common.Address
	chainID  *big.Int
}

// New 创建锚定客户端。
func New(rpcURL, privateKey, contractAddr string, chainID int64) (*Anchor, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("connect to rpc: %w", err)
	}

	key, err := crypto.HexToECDSA(privateKey)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	return &Anchor{
		client:   client,
		key:      key,
		contract: common.HexToAddress(contractAddr),
		chainID:  big.NewInt(chainID),
	}, nil
}

// ————————————————————————————————————————
// Submit
// ————————————————————————————————————————

// Submit 将哈希写入链上，返回交易哈希。
// 一旦上链，Forge 自己也改不了。
func (a *Anchor) Submit(ctx context.Context, hash [32]byte) (string, error) {
	from := crypto.PubkeyToAddress(a.key.PublicKey)

	nonce, err := a.client.PendingNonceAt(ctx, from)
	if err != nil {
		return "", fmt.Errorf("get nonce: %w", err)
	}

	gasPrice, err := a.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("get gas price: %w", err)
	}

	// 编码调用数据：4 字节选择器 + 32 字节哈希
	data := make([]byte, 0, 36)
	data = append(data, anchorSelector...)
	data = append(data, hash[:]...)

	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &a.contract,
		GasPrice: gasPrice,
		Gas:      60000,
		Data:     data,
	})

	signed, err := types.SignTx(tx, types.NewEIP155Signer(a.chainID), a.key)
	if err != nil {
		return "", fmt.Errorf("sign tx: %w", err)
	}

	if err := a.client.SendTransaction(ctx, signed); err != nil {
		return "", fmt.Errorf("send tx: %w", err)
	}

	return signed.Hash().Hex(), nil
}

// ————————————————————————————————————————
// Close
// ————————————————————————————————————————

// Close 关闭 RPC 连接。
func (a *Anchor) Close() {
	a.client.Close()
}
