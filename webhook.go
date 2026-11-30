package afdian

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json/v2"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
)

type WebHook struct {
	Type  string `json:"type"` // e.g. "order"
	Order Order  `json:"order"`
	Sign  string `json:"sign"`
}

type WebHookHandler func(r *http.Request, hook WebHook, err error) error

var publicKey = func() *rsa.PublicKey {
	block, _ := pem.Decode([]byte(`-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAwwdaCg1Bt+UKZKs0R54y
lYnuANma49IpgoOwNmk3a0rhg/PQuhUJ0EOZSowIC44l0K3+fqGns3Ygi4AfmEfS
4EKbdk1ahSxu7Zkp2rHMt+R9GarQFQkwSS/5x1dYiHNVMiR8oIXDgjmvxuNes2Cr
8fw9dEF0xNBKdkKgG2qAawcN1nZrdyaKWtPVT9m2Hl0ddOO9thZmVLFOb9NVzgYf
jEgI+KWX6aY19Ka/ghv/L4t1IXmz9pctablN5S0CRWpJW3Cn0k6zSXgjVdKm4uN7
jRlgSRaf/Ind46vMCm3N2sgwxu/g3bnooW+db0iLo13zzuvyn727Q3UDQ0MmZcEW
MQIDAQAB
-----END PUBLIC KEY-----`))

	key, err := x509.ParsePKIXPublicKey(block.Bytes)

	pub, ok := key.(*rsa.PublicKey)
	if err != nil || !ok {
		panic("afdian: invalid embedded webhook public key")
	}

	return pub
}()

func (h WebHookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Data WebHook `json:"data"`
	}

	reply := func(err error, status, ec int, em string) {
		if h(r, body.Data, err) != nil && err == nil {
			status, ec, em = http.StatusInternalServerError, http.StatusInternalServerError, "Internal server error"
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.MarshalWrite(w, APIError{EC: ec, EM: em})
	}

	if r.Method != http.MethodPost {
		reply(fmt.Errorf("invalid method: %s", r.Method), http.StatusMethodNotAllowed, http.StatusMethodNotAllowed, "Method not allowed")

		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err == nil {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		err = json.Unmarshal(raw, &body)
	}

	if err != nil {
		reply(err, http.StatusBadRequest, http.StatusBadRequest, "Bad request")

		return
	}

	sig, err := base64.StdEncoding.DecodeString(body.Data.Sign)
	if err == nil {
		o := body.Data.Order
		sum := sha256.Sum256([]byte(o.OutTradeNo + o.UserID + o.PlanID + o.TotalAmount))
		err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, sum[:], sig)
	}

	if err != nil {
		reply(err, http.StatusOK, http.StatusBadRequest, "signature verification failed")

		return
	}

	reply(nil, http.StatusOK, http.StatusOK, "OK")
}
