package node

import "blockchain/internal/blockchain"

func (n *Node) BroadcastTx(tx blockchain.Tx) {
	n.broadcastTx(tx)
}
