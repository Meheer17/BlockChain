package p2p

import (
	"encoding/json"
	"net/http"

	"blockchain/internal/blockchain"
)

type Node interface {
	Chain() *blockchain.Chain
	AddTx(blockchain.Tx) bool
	SyncFrom(peer string) bool
	AddPeer(addr string)
	Peers() []string
	Validators() []string
}

type Server struct {
	node Node
}

type handshakeRequest struct {
	NodeID  string `json:"node_id"`
	P2PAddr string `json:"p2p_addr"`
}

func NewServer(addr string, n Node) *http.Server {
	mux := http.NewServeMux()
	s := &Server{node: n}

	mux.HandleFunc("/p2p/handshake", s.handleHandshake)
	mux.HandleFunc("/p2p/tx", s.handleTx)
	mux.HandleFunc("/p2p/block", s.handleBlock)
	mux.HandleFunc("/p2p/chain", s.handleChain)

	return &http.Server{Addr: addr, Handler: mux}
}

func (s *Server) handleHandshake(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req handshakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s.node.AddPeer(req.P2PAddr)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var tx blockchain.Tx
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	s.node.AddTx(tx)
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var block blockchain.Block
	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	latest := s.node.Chain().Latest()
	if block.Height > latest.Height+1 {
		for _, peer := range s.node.Peers() {
			if s.node.SyncFrom(peer) {
				break
			}
		}
		w.WriteHeader(http.StatusAccepted)
		return
	}

	if block.Height == latest.Height+1 {
		if !validateIncomingBlock(block, latest, s.node.Validators()) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if !s.node.Chain().Append(block) {
			w.WriteHeader(http.StatusConflict)
			return
		}
	}

	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleChain(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(s.node.Chain().Blocks())
}

func validateIncomingBlock(block blockchain.Block, prev blockchain.Block, validators []string) bool {
	leader := blockchain.LeaderForHeight(block.Height, validators)
	if leader != block.Proposer {
		return false
	}
	if block.PrevHash != prev.Hash {
		return false
	}
	if blockchain.CalcHash(block) != block.Hash {
		return false
	}
	return true
}
