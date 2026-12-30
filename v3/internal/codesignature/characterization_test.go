package codesignature

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func der(t *testing.T, value any) []byte {
	t.Helper()
	data, err := asn1.Marshal(value)
	require.NoError(t, err)
	return data
}

func explicit0(t *testing.T, value any) asn1.RawValue {
	return explicitContent(der(t, value))
}

// pfxWith wraps safe contents in a PFX with a correct password MAC.
func pfxWith(t *testing.T, contents []byte, alter func(*pfxDocument)) []byte {
	t.Helper()
	salt := []byte("salt")
	password := pfxPassword("pw")
	mac := hmac.New(sha256.New, derivePFX(sha256.New, 3, password, salt, 2, 32))
	mac.Write(contents)
	document := pfxDocument{
		Version: 3,
		Safe:    contentInfo{oidData, explicit0(t, contents)},
		MAC:     pfxMAC{digestInfo{algorithm(oidSHA256), mac.Sum(nil)}, salt, 2},
	}
	if alter != nil {
		alter(&document)
	}
	return der(t, document)
}

func dataSafe(t *testing.T, bags ...safeBag) []byte {
	if bags == nil {
		bags = []safeBag{}
	}
	return der(t, []contentInfo{{oidData, explicit0(t, der(t, bags))}})
}

func bag(t *testing.T, id asn1.ObjectIdentifier, value any) safeBag {
	return safeBag{ID: id, Value: asn1.RawValue{FullBytes: der(t, explicit0(t, value))}}
}

func certBag(t *testing.T, id asn1.ObjectIdentifier, data []byte) safeBag {
	return bag(t, oidCertBag, struct {
		ID   asn1.ObjectIdentifier
		Data []byte `asn1:"explicit,tag:0"`
	}{id, data})
}

func TestPFXStructureSnapshot(t *testing.T) {
	id := fixtureIdentity(t)
	key, err := x509.MarshalPKCS8PrivateKey(id.Signer)
	require.NoError(t, err)
	keyBag := safeBag{ID: oidKeyBag, Value: asn1.RawValue{FullBytes: der(t, explicitContent(key))}}
	cert := certBag(t, oidX509Cert, id.Certificate.Raw)

	decoded, err := DecodePFX(pfxWith(t, dataSafe(t, keyBag, cert), nil), "pw")
	require.NoError(t, err)
	assert.Equal(t, id.Certificate.Raw, decoded.Certificate.Raw)

	encryptedSafe := func(version int, inner asn1.ObjectIdentifier, algorithm asn1.ObjectIdentifier) []byte {
		value := struct {
			Version int
			Info    struct {
				Type      asn1.ObjectIdentifier
				Algorithm pkix.AlgorithmIdentifier
				Data      []byte `asn1:"tag:0"`
			}
		}{Version: version}
		value.Info.Type, value.Info.Algorithm.Algorithm, value.Info.Data = inner, algorithm, []byte{1}
		return der(t, []contentInfo{{oidEncryptedData, explicit0(t, value)}})
	}
	many := make([]contentInfo, 65)
	for i := range many {
		many[i] = contentInfo{oidData, explicit0(t, der(t, []safeBag{}))}
	}
	manyBags := make([]safeBag, 65)
	for i := range manyBags {
		manyBags[i] = cert
	}
	var out strings.Builder
	record := func(name string, data []byte, password string) {
		_, err := DecodePFX(data, password)
		require.Error(t, err, name)
		fmt.Fprintf(&out, "%s: %v\n", name, err)
	}
	record("empty input", nil, "pw")
	record("long password", []byte{1}, strings.Repeat("p", 4097))
	record("wrong password", pfxWith(t, dataSafe(t, keyBag, cert), nil), "no")
	record("version", pfxWith(t, dataSafe(t), func(d *pfxDocument) { d.Version = 2 }), "pw")
	record("trailing", append(pfxWith(t, dataSafe(t), nil), 0), "pw")
	record("safe not octets", pfxWith(t, dataSafe(t), func(d *pfxDocument) { d.Safe.Content = explicit0(t, 1) }), "pw")
	record("mac parameters", pfxWith(t, dataSafe(t), func(d *pfxDocument) { d.MAC.Digest.Algorithm.Parameters = asn1.RawValue{FullBytes: []byte{2, 1, 1}} }), "pw")
	record("mac iterations", pfxWith(t, dataSafe(t), func(d *pfxDocument) { d.MAC.Iterations = 1_000_001 }), "pw")
	record("mac salt", pfxWith(t, dataSafe(t), func(d *pfxDocument) { d.MAC.Salt = []byte{} }), "pw")
	record("mac digest", pfxWith(t, dataSafe(t), func(d *pfxDocument) { d.MAC.Digest.Algorithm.Algorithm = asn1.ObjectIdentifier{1, 2} }), "pw")
	record("contents not a sequence", pfxWith(t, []byte{2, 1, 1}, nil), "pw")
	record("too many safes", pfxWith(t, der(t, many), nil), "pw")
	record("content type", pfxWith(t, der(t, []contentInfo{{asn1.ObjectIdentifier{1, 2}, explicit0(t, 1)}}), nil), "pw")
	record("data safe not octets", pfxWith(t, der(t, []contentInfo{{oidData, explicit0(t, 1)}}), nil), "pw")
	record("encrypted malformed", pfxWith(t, der(t, []contentInfo{{oidEncryptedData, explicit0(t, 1)}}), nil), "pw")
	record("encrypted version", pfxWith(t, encryptedSafe(1, oidData, oidPBES2), nil), "pw")
	record("encrypted inner type", pfxWith(t, encryptedSafe(0, oidSHA1, oidPBES2), nil), "pw")
	record("encrypted algorithm", pfxWith(t, encryptedSafe(0, oidData, asn1.ObjectIdentifier{1, 2}), nil), "pw")
	record("bags not a sequence", pfxWith(t, der(t, []contentInfo{{oidData, explicit0(t, []byte{2, 1, 1})}}), nil), "pw")
	record("too many bags", pfxWith(t, dataSafe(t, manyBags...), nil), "pw")
	record("unknown bag", pfxWith(t, dataSafe(t, bag(t, asn1.ObjectIdentifier{1, 2}, 1)), nil), "pw")
	record("cert bag malformed", pfxWith(t, dataSafe(t, bag(t, oidCertBag, 1)), nil), "pw")
	record("cert not X509", pfxWith(t, dataSafe(t, certBag(t, oidData, []byte{1})), nil), "pw")
	record("cert garbage", pfxWith(t, dataSafe(t, certBag(t, oidX509Cert, []byte{1})), nil), "pw")
	record("key garbage", pfxWith(t, dataSafe(t, bag(t, oidKeyBag, 1)), nil), "pw")
	record("two keys", pfxWith(t, dataSafe(t, keyBag, keyBag), nil), "pw")
	record("shrouded malformed", pfxWith(t, dataSafe(t, bag(t, oidShroudedKeyBag, 1)), nil), "pw")
	record("shrouded algorithm", pfxWith(t, dataSafe(t, bag(t, oidShroudedKeyBag, encryptedValue{algorithm(asn1.ObjectIdentifier{1, 2}), []byte{1}})), nil), "pw")
	record("no key", pfxWith(t, dataSafe(t, cert), nil), "pw")
	record("no certificate", pfxWith(t, dataSafe(t, keyBag), nil), "pw")
	record("duplicate certificate", pfxWith(t, dataSafe(t, keyBag, cert, cert), nil), "pw")
	assertGolden(t, "pfx-errors.txt", out.String())
}

func TestPFXEncryptionParameterSnapshot(t *testing.T) {
	type pbkdf struct {
		Salt       []byte
		Iterations int
		KeyLength  int                      `asn1:"optional"`
		PRF        pkix.AlgorithmIdentifier `asn1:"optional"`
	}
	aes128 := asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 2}
	sha256PRF := algorithm(asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 9})
	pbes := func(kdfID, cipherID asn1.ObjectIdentifier, kdf any, iv any) encryptedValue {
		params := struct{ KDF, Encryption pkix.AlgorithmIdentifier }{
			pkix.AlgorithmIdentifier{Algorithm: kdfID, Parameters: asn1.RawValue{FullBytes: der(t, kdf)}},
			pkix.AlgorithmIdentifier{Algorithm: cipherID, Parameters: asn1.RawValue{FullBytes: der(t, iv)}},
		}
		return encryptedValue{pkix.AlgorithmIdentifier{Algorithm: oidPBES2, Parameters: asn1.RawValue{FullBytes: der(t, params)}}, make([]byte, 16)}
	}
	good := pbkdf{Salt: []byte("s"), Iterations: 1, PRF: sha256PRF}
	iv := make([]byte, 16)
	tripleDES := func(salt []byte, iterations int) encryptedValue {
		params := struct {
			Salt       []byte
			Iterations int
		}{salt, iterations}
		return encryptedValue{pkix.AlgorithmIdentifier{Algorithm: oidTripleDES, Parameters: asn1.RawValue{FullBytes: der(t, params)}}, make([]byte, 7)}
	}
	short := pbes(oidPBKDF2, aes128, good, iv)
	short.Data = make([]byte, 7)
	prf := func(oid ...int) pbkdf {
		k := good
		k.PRF = algorithm(append(asn1.ObjectIdentifier{1, 2, 840, 113549, 2}, oid...))
		return k
	}
	badPRF := good
	badPRF.PRF.Parameters = asn1.RawValue{FullBytes: []byte{2, 1, 1}}
	var out strings.Builder
	for _, tc := range []struct {
		name  string
		value encryptedValue
	}{
		{"pbes2 params", encryptedValue{Algorithm: algorithm(oidPBES2)}},
		{"kdf", pbes(oidSHA1, aes128, good, iv)},
		{"kdf params", pbes(oidPBKDF2, aes128, 1, iv)},
		{"iterations", pbes(oidPBKDF2, aes128, pbkdf{Salt: []byte("s")}, iv)},
		{"salt", pbes(oidPBKDF2, aes128, pbkdf{Iterations: 1}, iv)},
		{"cipher", pbes(oidPBKDF2, oidSHA1, good, iv)},
		{"key length", pbes(oidPBKDF2, aes128, pbkdf{Salt: []byte("s"), Iterations: 1, KeyLength: 32}, iv)},
		{"prf", pbes(oidPBKDF2, aes128, prf(99), iv)},
		{"prf params", pbes(oidPBKDF2, aes128, badPRF, iv)},
		{"iv type", pbes(oidPBKDF2, aes128, good, 1)},
		{"iv size", pbes(oidPBKDF2, aes128, good, []byte{1})},
		{"ciphertext size", short},
		{"3des params", encryptedValue{Algorithm: algorithm(oidTripleDES)}},
		{"3des iterations", tripleDES([]byte("s"), 0)},
		{"3des ciphertext", tripleDES([]byte("s"), 1)},
	} {
		decoder := pfxDecoder{password: "pw", budget: 2_000_000}
		_, err := decoder.decrypt(tc.value)
		require.Error(t, err, tc.name)
		fmt.Fprintf(&out, "%s: %v\n", tc.name, err)
	}
	// Every PRF and AES size derives a key; random ciphertext then fails padding
	// (or, rarely, yields a plaintext), but never a parameter error.
	for _, cipherArc := range []int{2, 22, 42} {
		for _, prfArc := range []int{7, 9, 10, 11} {
			decoder := pfxDecoder{password: "pw", budget: 2_000_000}
			_, err := decoder.decrypt(pbes(oidPBKDF2, asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, cipherArc}, prf(prfArc), iv))
			if err != nil {
				assert.EqualError(t, err, "invalid PFX encryption padding")
			}
		}
	}
	assertGolden(t, "pfx-encryption-errors.txt", out.String())
}

func TestDigestAndSignatureAlgorithmTables(t *testing.T) {
	sha := func(n int) asn1.ObjectIdentifier { return asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, n} }
	var out strings.Builder
	signatures := []asn1.ObjectIdentifier{oidRSA, {1, 2, 3}}
	for _, arc := range []int{11, 12, 13} {
		signatures = append(signatures, asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, arc})
	}
	for _, arc := range []int{2, 3, 4} {
		signatures = append(signatures, asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, arc})
	}
	for _, digest := range []asn1.ObjectIdentifier{sha(1), sha(2), sha(3), oidSHA1} {
		for _, signature := range signatures {
			got, err := cmsSignatureAlgorithm(signature, digest)
			fmt.Fprintf(&out, "%s %s => %v %v\n", digest, signature, got, err)
		}
	}
	assertGolden(t, "signature-algorithms.txt", out.String())
	for oid, size := range map[string]int{oidSHA1.String(): 20, sha(1).String(): 32, sha(2).String(): 48, sha(3).String(): 64} {
		var parsed asn1.ObjectIdentifier
		for _, candidate := range []asn1.ObjectIdentifier{oidSHA1, sha(1), sha(2), sha(3)} {
			if candidate.String() == oid {
				parsed = candidate
			}
		}
		newHash, err := digestHash(parsed)
		require.NoError(t, err)
		assert.Equal(t, size, newHash().Size())
	}
}

func TestIdentityValidationSnapshot(t *testing.T) {
	id := fixtureIdentity(t)
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	with := func(alter func(*x509.Certificate)) Identity {
		certificate := *id.Certificate
		alter(&certificate)
		return Identity{Signer: id.Signer, Certificate: &certificate}
	}
	var out strings.Builder
	for _, tc := range []struct {
		name     string
		identity Identity
	}{
		{"empty", Identity{}},
		{"ecdsa", Identity{Signer: ec, Certificate: id.Certificate}},
		{"other key", Identity{Signer: other, Certificate: id.Certificate}},
		{"expired", with(func(c *x509.Certificate) { c.NotAfter = time.Now().Add(-time.Hour) })},
		{"not yet valid", with(func(c *x509.Certificate) { c.NotBefore = time.Now().Add(time.Hour) })},
		{"key usage", with(func(c *x509.Certificate) { c.KeyUsage = x509.KeyUsageCertSign })},
		{"extended usage", with(func(c *x509.Certificate) { c.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth} })},
		{"any usage", with(func(c *x509.Certificate) { c.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageAny} })},
		{"serial", with(func(c *x509.Certificate) { c.SerialNumber = big.NewInt(-1) })},
	} {
		fmt.Fprintf(&out, "%s: %v\n", tc.name, validateIdentity(tc.identity))
	}
	_, err = identityFromParts(other, []*x509.Certificate{id.Certificate})
	fmt.Fprintf(&out, "mismatch: %v\n", err)
	assertGolden(t, "identity.txt", out.String())
}

func TestTimestampAttributeRejectionSnapshot(t *testing.T) {
	id, roots := timestampIdentity(t)
	digest := sha256.Sum256([]byte("signature"))
	nonce := big.NewInt(42)
	now := time.Now()
	value := func(v any) []asn1.RawValue { return []asn1.RawValue{{FullBytes: der(t, v)}} }
	certDigest := sha256.Sum256(id.Certificate.Raw)
	type ids struct{ Certificates []asn1.RawValue }
	type certID struct {
		Hash   []byte
		Issuer asn1.RawValue `asn1:"optional"`
	}
	ess := func(hash []byte, issuer any) []asn1.RawValue {
		entry := certID{Hash: hash}
		if issuer != nil {
			entry.Issuer = asn1.RawValue{FullBytes: der(t, issuer)}
		}
		return value(ids{[]asn1.RawValue{{FullBytes: der(t, entry)}}})
	}
	type issuer struct {
		Names  []asn1.RawValue
		Serial *big.Int
	}
	name := []asn1.RawValue{{Class: 2, Tag: 4, IsCompound: true, Bytes: id.Certificate.RawIssuer}}
	replace := func(i int, values []asn1.RawValue) func(*signedData) {
		return func(d *signedData) { d.Signers[0].Signed[i].Values = values }
	}
	legacy := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 16, 2, 12}
	var out strings.Builder
	for _, tc := range []struct {
		name  string
		alter func(*signedData)
	}{
		{"content signers", func(d *signedData) { d.Signers = append(d.Signers, d.Signers[0]) }},
		{"signer version", func(d *signedData) { d.Signers[0].Version = 3 }},
		{"missing certificate", func(d *signedData) { d.Signers[0].Signer.Serial = big.NewInt(9) }},
		{"duplicate attribute", func(d *signedData) { d.Signers[0].Signed = append(d.Signers[0].Signed, d.Signers[0].Signed[0]) }},
		{"content type", replace(0, value(oidData))},
		{"message digest", replace(1, value([]byte("x")))},
		{"ess shape", replace(2, value(1))},
		{"ess empty", replace(2, value(ids{[]asn1.RawValue{}}))},
		{"ess v2 entry", replace(2, value(ids{[]asn1.RawValue{{FullBytes: der(t, 1)}}}))},
		{"ess hash", replace(2, ess(digest[:], nil))},
		{"ess issuer shape", replace(2, ess(certDigest[:], 1))},
		{"ess serial", replace(2, ess(certDigest[:], issuer{name, big.NewInt(9)}))},
		{"ess issuer name", replace(2, ess(certDigest[:], issuer{[]asn1.RawValue{}, id.Certificate.SerialNumber}))},
		{"legacy ess entry", func(d *signedData) {
			d.Signers[0].Signed[2] = Attribute{legacy, value(ids{[]asn1.RawValue{{FullBytes: der(t, 1)}}})}
		}},
		{"signature algorithm", func(d *signedData) { d.Signers[0].Algorithm = algorithm(oidData) }},
		{"missing content type", func(d *signedData) { d.Signers[0].Signed = d.Signers[0].Signed[1:] }},
	} {
		token := timestampToken(t, id, digest[:], nonce, now, tc.alter)
		err := verifyTimestamp(token, digest[:], nonce, roots, now)
		require.Error(t, err, tc.name)
		fmt.Fprintf(&out, "%s: %v\n", tc.name, err)
	}
	assertGolden(t, "timestamp-rejections.txt", out.String())
	notSigned := der(t, contentInfo{oidData, explicit0(t, 1)})
	assert.EqualError(t, verifyTimestamp(notSigned, digest[:], nonce, roots, now), "timestamp token is not CMS SignedData")
	_, err := cmsCertificates([]byte{0x30, 0x05})
	assert.Error(t, err)
	_, err = cmsCertificates([]byte{0x30, 0})
	assert.Error(t, err)
	var many []byte
	for range 65 {
		many = append(many, id.Certificate.Raw...)
	}
	_, err = cmsCertificates(many)
	assert.EqualError(t, err, "too many CMS certificates")
}

func TestTimestampRequestFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/500":
			w.WriteHeader(500)
		case "/garbage":
			_, _ = w.Write([]byte("x"))
		case "/rejected":
			_, _ = w.Write([]byte{0x30, 5, 0x30, 3, 2, 1, 2})
		case "/huge":
			_, _ = w.Write(make([]byte, 4<<20+1))
		case "/short":
			w.Header().Set("Content-Length", "10")
			_, _ = w.Write([]byte("x"))
		}
	}))
	defer server.Close()
	for _, url := range []string{"", "ftp://h/", "http://user@h/", "http://h/#f", "http://[::1", "/relative"} {
		_, err := requestTimestamp(context.Background(), nil, Options{TimestampURL: url})
		assert.EqualError(t, err, "invalid timestamp server URL", url)
	}
	for path, message := range map[string]string{
		"/500":      "timestamp server returned HTTP 500",
		"/garbage":  "invalid timestamp response: ",
		"/rejected": "timestamp authority rejected request (status 2)",
		"/huge":     "timestamp response exceeds 4 MiB",
		"/short":    "unexpected EOF",
	} {
		_, err := requestTimestamp(context.Background(), []byte("s"), Options{TimestampURL: server.URL + path})
		assert.ErrorContains(t, err, message, path)
	}
	_, err := requestTimestamp(context.Background(), []byte("s"), Options{TimestampURL: "http://127.0.0.1:1"})
	assert.ErrorContains(t, err, "timestamp request: ")
}
