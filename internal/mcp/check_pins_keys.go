package mcp

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"runtime"
)

type toolKeys struct {
	verify ed25519.PublicKey
	sign   ed25519.PrivateKey
}

func validateKeyOptions(o CheckOptions) error {
	if (o.VerifyKeyFile != "" || o.SigningKeyFile != "" || o.SignUnsigned) && !o.Live {
		return fmt.Errorf("key options require --live")
	}
	if o.VerifyKeyFile != "" && o.SigningKeyFile != "" {
		return fmt.Errorf("use either --verify-key or --signing-key")
	}
	if o.VerifyKeyFile != "" && o.AcceptRevision != "" {
		return fmt.Errorf("--accept-tools requires --signing-key instead of --verify-key")
	}
	if o.SigningKeyFile != "" && o.AcceptRevision == "" {
		return fmt.Errorf("--signing-key requires --accept-tools")
	}
	if o.SignUnsigned && o.VerifyKeyFile == "" && o.SigningKeyFile == "" {
		return fmt.Errorf("--sign-unsigned requires a key")
	}
	return nil
}

func loadToolKeys(o CheckOptions) (toolKeys, error) {
	var keys toolKeys
	path, flag, kind := o.VerifyKeyFile, "--verify-key", "PUBLIC KEY"
	if o.SigningKeyFile != "" {
		path, flag, kind = o.SigningKeyFile, "--signing-key", "PRIVATE KEY"
	}
	if path == "" {
		return keys, nil
	}
	data, exists, mode, err := safeRead(path)
	if err != nil || !exists {
		return keys, fmt.Errorf("%s must name a readable regular key file", flag)
	}
	if kind == "PRIVATE KEY" && runtime.GOOS != "windows" && mode.Perm()&0077 != 0 {
		return keys, fmt.Errorf("%s must be private to its owner", flag)
	}
	block, rest := pem.Decode(data)
	if block == nil || block.Type != kind || len(block.Headers) != 0 || len(rest) != 0 || !bytes.HasPrefix(data, []byte("-----BEGIN "+kind+"-----")) {
		return keys, fmt.Errorf("%s must contain one Ed25519 %s", flag, kind)
	}
	if kind == "PUBLIC KEY" {
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return keys, fmt.Errorf("invalid --verify-key")
		}
		var ok bool
		keys.verify, ok = key.(ed25519.PublicKey)
		if !ok {
			return toolKeys{}, fmt.Errorf("--verify-key must be Ed25519")
		}
	} else {
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return keys, fmt.Errorf("invalid --signing-key")
		}
		var ok bool
		keys.sign, ok = key.(ed25519.PrivateKey)
		if !ok {
			return toolKeys{}, fmt.Errorf("--signing-key must be Ed25519")
		}
		keys.verify = keys.sign.Public().(ed25519.PublicKey)
	}
	return keys, nil
}
