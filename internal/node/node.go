package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net"
	"sync"
	"time"

	"blockchain/internal/api"
	"blockchain/internal/blockchain"
	"blockchain/internal/config"
	"blockchain/internal/p2p"
	"blockchain/internal/peerstore"
)

type Node struct {
	cfg        config.Config
	chain      *blockchain.Chain
	peers      *peerstore.Store
	mempool    map[string]blockchain.Tx
	memMu      sync.Mutex
	httpClient *http.Client
	logger     *log.Logger
}

func New(cfg config.Config) (*Node, error) {
	if cfg.NodeID == "" {
		return nil, errors.New("node id required")
	}
	return &Node{
		cfg:        cfg,
		chain:      blockchain.NewChain(),
		peers:      peerstore.New(cfg.Peers),
		mempool:    map[string]blockchain.Tx{},
		httpClient: &http.Client{Timeout: 5 * time.Second},
		logger:     log.Default(),
	}, nil
}

func (n *Node) Start(ctx context.Context) error {
	apiServer := api.NewServer(n.cfg.HTTPAddr, n)
	p2pServer := p2p.NewServer(n.cfg.P2PAddr, n)

	go func() {
		if err := apiServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			n.logger.Printf("api server error: %v", err)
		}
	}()

	go func() {
		if err := p2pServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			n.logger.Printf("p2p server error: %v", err)
		}
	}()

	go n.proposerLoop(ctx)
	go n.bootstrapPeers()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = apiServer.Shutdown(shutdownCtx)
		_ = p2pServer.Shutdown(shutdownCtx)
	}()

	return nil
}

func (n *Node) Config() config.Config {
	return n.cfg
}

func (n *Node) Validators() []string {
	return n.cfg.Validators
}

func (n *Node) Chain() *blockchain.Chain {
	return n.chain
}

func (n *Node) Peers() []string {
	return n.peers.List()
}

func (n *Node) AddPeer(addr string) {
	n.peers.Add(addr)
}

func (n *Node) AddTx(tx blockchain.Tx) bool {
	if tx.ID == "" {
		return false
	}
	n.memMu.Lock()
	defer n.memMu.Unlock()
	if _, ok := n.mempool[tx.ID]; ok {
		return false
	}
	n.mempool[tx.ID] = tx
	return true
}

func (n *Node) Mempool() []blockchain.Tx {
	n.memMu.Lock()
	defer n.memMu.Unlock()
	out := make([]blockchain.Tx, 0, len(n.mempool))
	for _, tx := range n.mempool {
		out = append(out, tx)
	}
	return out
}

func (n *Node) proposerLoop(ctx context.Context) {
	ticker := time.NewTicker(n.cfg.BlockInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n.maybeProduceBlock()
		}
	}
}

func (n *Node) maybeProduceBlock() {
	latest := n.chain.Latest()
	nextHeight := latest.Height + 1
	leader := blockchain.LeaderForHeight(nextHeight, n.cfg.Validators)
	if leader != n.cfg.NodeID {
		return
	}

	txs := n.Mempool()
	block := blockchain.NewBlock(nextHeight, latest.Hash, n.cfg.NodeID, txs)
	if !n.chain.Append(block) {
		return
	}

	if len(txs) > 0 {
		n.memMu.Lock()
		for _, tx := range txs {
			delete(n.mempool, tx.ID)
		}
		n.memMu.Unlock()
	}

	n.broadcastBlock(block)
}

func (n *Node) broadcastTx(tx blockchain.Tx) {
	body, _ := json.Marshal(tx)
	for _, peer := range n.peers.List() {
		url := "http://" + peer + "/p2p/tx"
		_, _ = n.httpClient.Post(url, "application/json", bytes.NewReader(body))
	}
}

func (n *Node) broadcastBlock(block blockchain.Block) {
	body, _ := json.Marshal(block)
	for _, peer := range n.peers.List() {
		url := "http://" + peer + "/p2p/block"
		_, _ = n.httpClient.Post(url, "application/json", bytes.NewReader(body))
	}
}

func (n *Node) bootstrapPeers() {
	payload := map[string]string{
		"node_id": n.cfg.NodeID,
		"p2p_addr": n.advertisedP2PAddr(),
	}
	body, _ := json.Marshal(payload)
	for _, peer := range n.peers.List() {
		url := "http://" + peer + "/p2p/handshake"
		_, _ = n.httpClient.Post(url, "application/json", bytes.NewReader(body))
	}
}

func (n *Node) advertisedP2PAddr() string {
	_, port, err := net.SplitHostPort(n.cfg.P2PAddr)
	if err != nil || port == "" {
		return n.cfg.P2PAddr
	}
	return n.cfg.NodeID + ":" + port
}

func (n *Node) SyncFrom(peer string) bool {
	resp, err := n.httpClient.Get("http://" + peer + "/p2p/chain")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var blocks []blockchain.Block
	if err := json.NewDecoder(resp.Body).Decode(&blocks); err != nil {
		return false
	}
	if len(blocks) == 0 {
		return false
	}
	if !validateChainWithValidators(blocks, n.cfg.Validators) {
		return false
	}
	return n.chain.ReplaceIfLonger(blocks)
}

func validateChainWithValidators(blocks []blockchain.Block, validators []string) bool {
	if len(blocks) == 0 {
		return false
	}
	if blocks[0].Hash != blockchain.GenesisBlock().Hash {
		return false
	}
	for i := 1; i < len(blocks); i++ {
		prev := blocks[i-1]
		cur := blocks[i]
		leader := blockchain.LeaderForHeight(cur.Height, validators)
		if leader != cur.Proposer {
			return false
		}
		if cur.PrevHash != prev.Hash {
			return false
		}
		if blockchain.CalcHash(cur) != cur.Hash {
			return false
		}
	}
	return true
}
