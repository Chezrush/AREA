// Chiffrement enveloppe AES-256-GCM d'un jeton OAuth2, tel que le serveur Go le ferait.
// Spike uniquement : la KEK vient d'une variable d'environnement (en vrai : secret Docker
// ou KMS), jamais de la base.
//
//	encrypt <plaintext>                 -> affiche "dek_wrapped_hex token_ct_hex"
//	decrypt <dek_wrapped_hex> <ct_hex>  -> affiche le clair
//
// Format d'un chiffré : nonce(12 octets) || ciphertext || tag(16 octets).
// La donnée additionnelle authentifiée (AAD) lie le chiffré à sa ligne : un chiffré copié
// dans une autre ligne ne se déchiffre pas.
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
)

func seal(key, plain, aad []byte) []byte {
	block, err := aes.NewCipher(key)
	must(err)
	gcm, err := cipher.NewGCM(block)
	must(err)
	nonce := make([]byte, gcm.NonceSize())
	_, err = rand.Read(nonce)
	must(err)
	return gcm.Seal(nonce, nonce, plain, aad)
}

func open(key, data, aad []byte) []byte {
	block, err := aes.NewCipher(key)
	must(err)
	gcm, err := cipher.NewGCM(block)
	must(err)
	n := gcm.NonceSize()
	plain, err := gcm.Open(nil, data[:n], data[n:], aad)
	must(err)
	return plain
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erreur:", err)
		os.Exit(1)
	}
}

func main() {
	kek, err := base64.StdEncoding.DecodeString(os.Getenv("AREA_KEK_B64"))
	must(err)
	if len(kek) != 32 {
		must(fmt.Errorf("AREA_KEK_B64 doit contenir 32 octets"))
	}
	aad := []byte(os.Getenv("AREA_AAD")) // ex. "service_connection:1:access_token"

	switch os.Args[1] {
	case "encrypt":
		dek := make([]byte, 32)
		_, err := rand.Read(dek)
		must(err)
		wrapped := seal(kek, dek, []byte("dek"))
		ct := seal(dek, []byte(os.Args[2]), aad)
		fmt.Println(hex.EncodeToString(wrapped), hex.EncodeToString(ct))
	case "decrypt":
		wrapped, err := hex.DecodeString(os.Args[2])
		must(err)
		ct, err := hex.DecodeString(os.Args[3])
		must(err)
		dek := open(kek, wrapped, []byte("dek"))
		fmt.Println(string(open(dek, ct, aad)))
	}
}
