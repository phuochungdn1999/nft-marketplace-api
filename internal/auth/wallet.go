package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// VerifyEIP191 verifies an EIP-191 personal_sign signature for `message`
// and returns the recovered address. Used for "Sign-in with Ethereum"-style
// auth: the server hands out a nonce, the client signs it, the server
// recovers the signer and confirms it equals the claimed wallet.
func VerifyEIP191(message string, signatureHex string, expectedAddr string) error {
	sig, err := hexutil.Decode(signatureHex)
	if err != nil {
		return fmt.Errorf("decode sig: %w", err)
	}
	if len(sig) != 65 {
		return errors.New("signature must be 65 bytes")
	}
	// Ethereum signers emit V as 27/28; secp256k1 expects 0/1.
	if sig[64] >= 27 {
		sig[64] -= 27
	}

	prefixed := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(message), message)
	hash := crypto.Keccak256Hash([]byte(prefixed))

	pub, err := crypto.SigToPub(hash.Bytes(), sig)
	if err != nil {
		return fmt.Errorf("recover: %w", err)
	}
	recovered := crypto.PubkeyToAddress(*pub)
	if !strings.EqualFold(recovered.Hex(), common.HexToAddress(expectedAddr).Hex()) {
		return errors.New("signature does not match wallet")
	}
	return nil
}
