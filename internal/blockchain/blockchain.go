package blockchain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Tx struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int64  `json:"amount"`
	Timestamp int64  `json:"timestamp"`
}

type Block struct {
	Height    int   `json:"height"`
	PrevHash  string `json:"prev_hash"`
	Timestamp int64  `json:"timestamp"`
	Proposer  string `json:"proposer"`
	Txs       []Tx   `json:"txs"`
	Hash      string `json:"hash"`
}

type Chain struct {
	mu     sync.RWMutex
	blocks []Block
}

func NewChain() *Chain {
	return &Chain{blocks: []Block{GenesisBlock()}}
}

func GenesisBlock() Block {
	b := Block{
		Height:    0,
		PrevHash:  "",
		Timestamp: 0,
		Proposer:  "genesis",
		Txs:       nil,
	}
	b.Hash = CalcHash(b)
	return b
}

func (c *Chain) Height() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.blocks) - 1
}

func (c *Chain) Latest() Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.blocks[len(c.blocks)-1]
}

func (c *Chain) Blocks() []Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	copyBlocks := make([]Block, len(c.blocks))
	copy(copyBlocks, c.blocks)
	return copyBlocks
}

func (c *Chain) Block(height int) (Block, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if height < 0 || height >= len(c.blocks) {
		return Block{}, false
	}
	return c.blocks[height], true
}

func (c *Chain) Append(block Block) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	latest := c.blocks[len(c.blocks)-1]
	if block.Height != latest.Height+1 {
		return false
	}
	if block.PrevHash != latest.Hash {
		return false
	}
	if CalcHash(block) != block.Hash {
		return false
	}
	c.blocks = append(c.blocks, block)
	return true
}

func (c *Chain) ReplaceIfLonger(newBlocks []Block) bool {
	if len(newBlocks) == 0 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(newBlocks) <= len(c.blocks) {
		return false
	}
	for i := 1; i < len(newBlocks); i++ {
		prev := newBlocks[i-1]
		cur := newBlocks[i]
		if cur.Height != prev.Height+1 {
			return false
		}
		if cur.PrevHash != prev.Hash {
			return false
		}
		if CalcHash(cur) != cur.Hash {
			return false
		}
	}
	c.blocks = append([]Block(nil), newBlocks...)
	return true
}

func NewBlock(height int, prevHash, proposer string, txs []Tx) Block {
	b := Block{
		Height:    height,
		PrevHash:  prevHash,
		Timestamp: time.Now().Unix(),
		Proposer:  proposer,
		Txs:       txs,
	}
	b.Hash = CalcHash(b)
	return b
}

func CalcHash(b Block) string {
	h := sha256.New()
	payload := fmt.Sprintf("%d|%s|%d|%s|%s", b.Height, b.PrevHash, b.Timestamp, b.Proposer, txsDigest(b.Txs))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

func NewTxID(seed string) string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	h := sha256.New()
	h.Write([]byte(seed))
	h.Write(buf)
	return hex.EncodeToString(h.Sum(nil))
}

func txsDigest(txs []Tx) string {
	parts := make([]string, 0, len(txs))
	for _, tx := range txs {
		parts = append(parts, fmt.Sprintf("%s:%s:%s:%d:%d", tx.ID, tx.From, tx.To, tx.Amount, tx.Timestamp))
	}
	return strings.Join(parts, ",")
}

func LeaderForHeight(height int, validators []string) string {
	if len(validators) == 0 {
		return ""
	}
	idx := height % len(validators)
	return validators[idx]
}
