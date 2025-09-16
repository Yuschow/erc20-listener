package chain

import "github.com/ethereum/go-ethereum/crypto"

const (
	ERC20TransferSig = "Transfer(address,address,uint256)"
	ERC20BurnSig     = "Burn(address,uint256)"
	ZeroAddressHex   = "0x0000000000000000000000000000000000000000"
)

var (
	ERC20TransferTopic = crypto.Keccak256Hash([]byte(ERC20TransferSig))
	ERC20BurnTopic     = crypto.Keccak256Hash([]byte(ERC20BurnSig))
)

func TopicOf(sig string) [32]byte {
	return crypto.Keccak256Hash([]byte(sig))
}
