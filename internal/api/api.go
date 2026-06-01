package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"blockchain/internal/blockchain"
)

type Node interface {
	Chain() *blockchain.Chain
	Mempool() []blockchain.Tx
	Peers() []string
	AddTx(blockchain.Tx) bool
	BroadcastTx(blockchain.Tx)
}

type Server struct {
	node Node
}

type txRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}

type txResponse struct {
	ID string `json:"id"`
}

func NewServer(addr string, n Node) *http.Server {
	mux := http.NewServeMux()
	s := &Server{node: n}

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/chain", s.handleChain)
	mux.HandleFunc("/block/", s.handleBlock)
	mux.HandleFunc("/tx", s.handleTx)
	mux.HandleFunc("/mempool", s.handleMempool)
	mux.HandleFunc("/peers", s.handlePeers)

	return &http.Server{Addr: addr, Handler: mux}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleChain(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.node.Chain().Blocks())
}

func (s *Server) handleBlock(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/block/")
	if trimmed == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "height required"})
		return
	}
	height, err := strconv.Atoi(trimmed)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid height"})
		return
	}
	block, ok := s.node.Chain().Block(height)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	writeJSON(w, http.StatusOK, block)
}

func (s *Server) handleTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req txRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	tx := blockchain.Tx{
		From:      req.From,
		To:        req.To,
		Amount:    req.Amount,
		Timestamp: time.Now().Unix(),
	}
	tx.ID = blockchain.NewTxID(req.From + ":" + req.To)

	if !s.node.AddTx(tx) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "duplicate tx"})
		return
	}

	s.node.BroadcastTx(tx)
	writeJSON(w, http.StatusAccepted, txResponse{ID: tx.ID})
}

func (s *Server) handleMempool(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.node.Mempool())
}

func (s *Server) handlePeers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.node.Peers())
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
