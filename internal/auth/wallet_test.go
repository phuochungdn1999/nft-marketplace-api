package auth

import (
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestVerifyEIP191_AcceptsValidSignature(t *testing.T) {
	priv, err := crypto.GenerateKey()
	require.NoError(t, err)
	addr := crypto.PubkeyToAddress(priv.PublicKey).Hex()

	msg := "Sign in to NFT Marketplace: nonce-abc"
	prefixed := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(msg), msg)
	hash := crypto.Keccak256Hash([]byte(prefixed))
	sig, err := crypto.Sign(hash.Bytes(), priv)
	require.NoError(t, err)
	sig[64] += 27

	require.NoError(t, VerifyEIP191(msg, hexutil.Encode(sig), addr))
}

func TestVerifyEIP191_RejectsWrongWallet(t *testing.T) {
	priv, _ := crypto.GenerateKey()
	other, _ := crypto.GenerateKey()
	otherAddr := crypto.PubkeyToAddress(other.PublicKey).Hex()

	msg := "hello"
	prefixed := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(msg), msg)
	hash := crypto.Keccak256Hash([]byte(prefixed))
	sig, _ := crypto.Sign(hash.Bytes(), priv)
	sig[64] += 27

	require.Error(t, VerifyEIP191(msg, hexutil.Encode(sig), otherAddr))
}
