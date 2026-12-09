package mcp

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"runtime"
	"strings"
)

type toolKeys struct {
	verify ed25519.PublicKey
	sign   ed25519.PrivateKey
}

func validateKeyOptions(o CheckOptions) error {
	if (o.VerifyKeyFile != "" || o.SigningKeyFile != "" || o.SignUnsigned) && !o.Live {
		return fmt.Errorf("--verify-key, --signing-key and --sign-unsigned need --live")
	}
	if o.VerifyKeyFile != "" && o.SigningKeyFile != "" {
		return fmt.Errorf("use --verify-key or --signing-key, not both")
	}
	if o.VerifyKeyFile != "" && o.AcceptRevision != "" {
		return fmt.Errorf("--accept-tools takes --signing-key, not --verify-key")
	}
	if o.SigningKeyFile != "" && o.AcceptRevision == "" {
		return fmt.Errorf("--signing-key requires --accept-tools")
	}
	if o.SignUnsigned && o.VerifyKeyFile == "" && o.SigningKeyFile == "" {
		return fmt.Errorf("--sign-unsigned needs --verify-key or --signing-key")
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
		return keys, fmt.Errorf("the %s file must be readable only by its owner (chmod 600)", flag)
	}
	// Each refusal names its cause and never shows the file's bytes.
	wrong := fmt.Errorf("%s is not an Ed25519 %s", flag, strings.ToLower(kind))
	block, rest := pem.Decode(data)
	switch {
	case block == nil:
		return keys, fmt.Errorf("%s has no PEM block", flag)
	case block.Type != kind:
		return keys, fmt.Errorf("%s holds a PEM block that is not a %s", flag, strings.ToLower(kind))
	case len(block.Headers) != 0:
		return keys, fmt.Errorf("%s has PEM headers; remove them", flag)
	case !bytes.HasPrefix(data, []byte("-----BEGIN "+kind+"-----")):
		return keys, fmt.Errorf("%s has text before the PEM block; remove it", flag)
	case len(rest) != 0:
		return keys, fmt.Errorf("%s has data after the PEM block, such as a blank line; remove it", flag)
	}
	if kind == "PUBLIC KEY" {
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return keys, wrong
		}
		var ok bool
		keys.verify, ok = key.(ed25519.PublicKey)
		if !ok {
			return toolKeys{}, wrong
		}
	} else {
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return keys, wrong
		}
		var ok bool
		keys.sign, ok = key.(ed25519.PrivateKey)
		if !ok {
			return toolKeys{}, wrong
		}
		keys.verify = keys.sign.Public().(ed25519.PublicKey)
	}
	return keys, nil
}
