package plataforma

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// nuevoCodigo crea un secreto de 256 bits. En la base solo se guarda su
// huella, así que quien robe la base no puede usarlo.
func nuevoCodigo() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func huella(codigo string) []byte {
	h := sha256.Sum256([]byte(codigo))
	return h[:]
}

// cifrar protege un valor. El contexto evita que uno cifrado para un uso
// sirva en otro.
func (p *Plataforma) cifrar(valor, contexto []byte) []byte {
	return p.aead().Seal(nil, nil, valor, contexto)
}

func (p *Plataforma) descifrar(cifrado, contexto []byte) ([]byte, error) {
	return p.aead().Open(nil, nil, cifrado, contexto)
}

func (p *Plataforma) aead() cipher.AEAD {
	b, err := aes.NewCipher(p.cfg.ClaveSesiones)
	if err != nil {
		panic(err) // LeerConfig ya comprobó el largo
	}
	a, err := cipher.NewGCMWithRandomNonce(b)
	if err != nil {
		panic(err)
	}
	return a
}
