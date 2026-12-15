package pdf

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rc4"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
)

// Password handling errors. Open and OpenBytes return ErrPasswordRequired when
// a document is encrypted and its empty user password does not unlock it. The
// Open*WithPassword variants return ErrInvalidPassword instead.
var (
	ErrPasswordRequired = errors.New("pdf: password required")
	ErrInvalidPassword  = errors.New("pdf: invalid password")
)

// encryption implements the PDF Standard Security Handler. It supports the
// RC4 and AES handlers used by revisions 2 through 6: 40- and 128-bit RC4,
// AES-128 (AESV2) and AES-256 (AESV3).
type encryption struct {
	revision        int
	version         int
	key             []byte
	keyLen          int
	permissions     int32
	encryptMetadata bool
	id0             []byte
	owner           []byte
	user            []byte
	userKeySalt     []byte
	cryptFilters    map[string]cryptMethod
	streamMethod    cryptMethod
	stringMethod    cryptMethod
}

type cryptMethod int

const (
	cryptIdentity cryptMethod = iota
	cryptRC4
	cryptAES128
	cryptAES256
)

var passwordPadding = []byte{
	0x28, 0xbf, 0x4e, 0x5e, 0x4e, 0x75, 0x8a, 0x41,
	0x64, 0x00, 0x4e, 0x56, 0xff, 0xfa, 0x01, 0x08,
	0x2e, 0x2e, 0x00, 0xb6, 0xd0, 0x68, 0x3e, 0x80,
	0x2f, 0x0c, 0xa9, 0xfe, 0x64, 0x53, 0x69, 0x7a,
}

func (p *parser) setupEncryption(encObj *Object, password string, explicit bool) error {
	encObj = p.resolve(encObj)
	if encObj == nil || encObj.kind != objDict {
		return fmt.Errorf("pdf: malformed encryption dictionary")
	}
	if filter := p.name(encObj.dict["Filter"], ""); filter != "" && filter != "Standard" {
		return fmt.Errorf("pdf: unsupported security handler %q", filter)
	}
	enc := &encryption{
		version:         int(p.number(encObj.dict["V"], 0)),
		revision:        int(p.number(encObj.dict["R"], 0)),
		encryptMetadata: p.boolValue(encObj.dict["EncryptMetadata"], true),
		cryptFilters:    map[string]cryptMethod{},
	}
	if enc.version < 1 || enc.version > 5 || enc.revision < 2 || enc.revision > 6 {
		return fmt.Errorf("pdf: unsupported encryption version %d revision %d", enc.version, enc.revision)
	}
	enc.owner = objectBytes(p.resolve(encObj.dict["O"]))
	enc.user = objectBytes(p.resolve(encObj.dict["U"]))
	enc.permissions = int32(uint32(p.number(encObj.dict["P"], -1)))
	if id := p.resolve(p.trailer.dict["ID"]); id != nil && id.kind == objArray && len(id.array) > 0 {
		enc.id0 = objectBytes(p.resolve(id.array[0]))
	}

	// Crypt filters are declared for V>=4 and referenced by /StmF and /StrF.
	enc.streamMethod, enc.stringMethod = cryptRC4, cryptRC4
	if enc.version >= 4 {
		enc.streamMethod, enc.stringMethod = cryptIdentity, cryptIdentity
		if cf := p.resolve(encObj.dict["CF"]); cf != nil && cf.kind == objDict {
			for name, value := range cf.dict {
				filter := p.resolve(value)
				if filter == nil || filter.kind != objDict {
					continue
				}
				method := cryptIdentity
				switch p.name(filter.dict["CFM"], "None") {
				case "V2":
					method = cryptRC4
				case "AESV2":
					method = cryptAES128
				case "AESV3":
					method = cryptAES256
				}
				enc.cryptFilters[name] = method
			}
		}
		if name := p.name(encObj.dict["StmF"], ""); name != "" {
			enc.streamMethod = enc.methodFor(name)
		}
		if name := p.name(encObj.dict["StrF"], ""); name != "" {
			enc.stringMethod = enc.methodFor(name)
		}
	}

	switch {
	case enc.revision >= 5:
		enc.keyLen = 32
	case enc.version == 2 || enc.revision == 2:
		enc.keyLen = 5
	default:
		bits := int(p.number(encObj.dict["Length"], 40))
		if bits <= 0 {
			bits = 40
		}
		enc.keyLen = bits / 8
		if enc.keyLen < 5 {
			enc.keyLen = 5
		}
		if enc.keyLen > 16 {
			enc.keyLen = 16
		}
	}

	if enc.revision >= 5 {
		if err := enc.authenticateAES256(p, password, p.resolve(encObj.dict["OE"]), p.resolve(encObj.dict["UE"])); err != nil {
			if explicit {
				return ErrInvalidPassword
			}
			return ErrPasswordRequired
		}
	} else {
		if !enc.authenticateLegacy(password) {
			if explicit {
				return ErrInvalidPassword
			}
			return ErrPasswordRequired
		}
	}

	p.enc = enc
	return nil
}

func (p *parser) boolValue(o *Object, fallback bool) bool {
	o = p.resolve(o)
	if o == nil || o.kind != objBool {
		return fallback
	}
	return o.b
}

func objectBytes(o *Object) []byte {
	if o == nil || o.kind != objString {
		return nil
	}
	return o.data
}

func (e *encryption) methodFor(name string) cryptMethod {
	switch name {
	case "Identity":
		return cryptIdentity
	case "StdCF", "":
		// /StdCF is the conventional name. Fall back to the handler method
		// when a producer omitted the filter dictionary.
		if m, ok := e.cryptFilters[name]; ok {
			return m
		}
		return cryptRC4
	default:
		if m, ok := e.cryptFilters[name]; ok {
			return m
		}
		return cryptIdentity
	}
}

func padPassword(password string) []byte {
	out := make([]byte, 32)
	n := copy(out, []byte(password))
	copy(out[n:], passwordPadding)
	return out[:32]
}

func (e *encryption) authenticateLegacy(password string) bool {
	// First treat the supplied password as the user password.
	if key, ok := e.legacyUserKey(password); ok {
		e.key = key
		return true
	}
	// Then decrypt /O with it to recover the user password and try again.
	user, ok := e.legacyOwnerPassword(password)
	if !ok {
		return false
	}
	if key, ok := e.legacyUserKeyBytes(user); ok {
		e.key = key
		return true
	}
	return false
}

func (e *encryption) legacyUserKey(password string) ([]byte, bool) {
	return e.legacyUserKeyBytes(padPassword(password))
}

func (e *encryption) legacyUserKeyBytes(padded []byte) ([]byte, bool) {
	key := e.legacyKey(padded)
	if e.checkUser(key) {
		return key, true
	}
	return nil, false
}

func (e *encryption) legacyKey(padded []byte) []byte {
	h := md5.New()
	h.Write(padded)
	h.Write(e.owner)
	var perm [4]byte
	binary.LittleEndian.PutUint32(perm[:], uint32(e.permissions))
	h.Write(perm[:])
	h.Write(e.id0)
	if e.revision >= 4 && !e.encryptMetadata {
		h.Write([]byte{0xff, 0xff, 0xff, 0xff})
	}
	sum := h.Sum(nil)
	if e.revision >= 3 {
		for i := 0; i < 50; i++ {
			d := md5.Sum(sum[:e.keyLen])
			sum = d[:]
		}
	}
	return append([]byte(nil), sum[:e.keyLen]...)
}

func (e *encryption) checkUser(key []byte) bool {
	expected := e.userPasswordValue(key)
	n := len(expected)
	if e.revision >= 3 {
		// Revisions 3 and 4 validate the first 16 bytes; /U may be 16 or 32
		// bytes depending on the producer.
		n = 16
	}
	if len(e.user) < n || len(expected) < n {
		return false
	}
	return subtle.ConstantTimeCompare(expected[:n], e.user[:n]) == 1
}

func (e *encryption) userPasswordValue(key []byte) []byte {
	if e.revision == 2 {
		out := make([]byte, 32)
		c, _ := rc4.NewCipher(key)
		c.XORKeyStream(out, passwordPadding)
		return out
	}
	h := md5.New()
	h.Write(passwordPadding)
	h.Write(e.id0)
	sum := h.Sum(nil)
	out := make([]byte, 16)
	c, _ := rc4.NewCipher(key)
	c.XORKeyStream(out, sum)
	for i := 1; i <= 19; i++ {
		roundKey := make([]byte, len(key))
		for j := range key {
			roundKey[j] = key[j] ^ byte(i)
		}
		c, _ = rc4.NewCipher(roundKey)
		c.XORKeyStream(out, out)
	}
	full := append(out, make([]byte, 16)...)
	// 32-byte /U values append 16 arbitrary bytes. The validation prefix is
	// the first 16 bytes.
	return full
}

func (e *encryption) legacyOwnerPassword(password string) ([]byte, bool) {
	padded := padPassword(password)
	h := md5.New()
	h.Write(padded)
	sum := h.Sum(nil)
	keyLen := e.keyLen
	if e.revision == 2 {
		keyLen = 5
	}
	if e.revision >= 3 {
		for i := 0; i < 50; i++ {
			d := md5.Sum(sum[:])
			sum = d[:]
		}
	}
	key := append([]byte(nil), sum[:keyLen]...)
	if len(e.owner) < 32 {
		return nil, false
	}
	out := append([]byte(nil), e.owner[:32]...)
	if e.revision == 2 {
		c, _ := rc4.NewCipher(key)
		c.XORKeyStream(out, out)
		return out, true
	}
	for i := 19; i >= 0; i-- {
		roundKey := make([]byte, len(key))
		for j := range key {
			roundKey[j] = key[j] ^ byte(i)
		}
		c, _ := rc4.NewCipher(roundKey)
		c.XORKeyStream(out, out)
	}
	return out, true
}

func (e *encryption) authenticateAES256(p *parser, password string, oeObj, ueObj *Object) error {
	if len(e.user) < 48 || len(e.owner) < 48 {
		return fmt.Errorf("pdf: malformed AES-256 encryption dictionary")
	}
	pw := []byte(password)
	if len(pw) > 127 {
		pw = pw[:127]
	}
	ue := objectBytes(p.resolve(ueObj))
	oe := objectBytes(p.resolve(oeObj))
	userValid := e.hashR6(pw, e.user[32:40], nil)
	if subtle.ConstantTimeCompare(userValid[:32], e.user[:32]) == 1 {
		if len(ue) < 32 {
			return fmt.Errorf("pdf: malformed AES-256 user key")
		}
		intermediate := e.hashR6(pw, e.user[40:48], nil)
		key, err := aesCBCDecryptNoPadding(intermediate[:32], make([]byte, 16), ue[:32])
		if err != nil || len(key) != 32 {
			return fmt.Errorf("pdf: cannot decrypt AES-256 user key")
		}
		e.key = key
		return nil
	}
	ownerValid := e.hashR6(pw, e.owner[32:40], e.user)
	if subtle.ConstantTimeCompare(ownerValid[:32], e.owner[:32]) == 1 {
		if len(oe) < 32 {
			return fmt.Errorf("pdf: malformed AES-256 owner key")
		}
		intermediate := e.hashR6(pw, e.owner[40:48], e.user)
		key, err := aesCBCDecryptNoPadding(intermediate[:32], make([]byte, 16), oe[:32])
		if err != nil || len(key) != 32 {
			return fmt.Errorf("pdf: cannot decrypt AES-256 owner key")
		}
		e.key = key
		return nil
	}
	return ErrInvalidPassword
}

// hashR6 implements ISO 32000-2 Algorithm 2.B (revision 6). For revision 5
// the same value is a plain SHA-256 over the salted password.
func (e *encryption) hashR6(password, salt, udata []byte) []byte {
	if e.revision == 5 {
		h := sha256.New()
		h.Write(password)
		h.Write(salt)
		h.Write(udata)
		return h.Sum(nil)
	}
	h := sha256.New()
	h.Write(password)
	h.Write(salt)
	h.Write(udata)
	k := h.Sum(nil)
	for round := 0; ; round++ {
		var block bytes.Buffer
		block.Grow(64 * (len(password) + len(k) + len(udata)))
		unit := make([]byte, 0, len(password)+len(k)+len(udata))
		unit = append(unit, password...)
		unit = append(unit, k...)
		unit = append(unit, udata...)
		for i := 0; i < 64; i++ {
			block.Write(unit)
		}
		blockBytes := block.Bytes()
		encrypted, err := aesCBCEncryptNoPadding(k[:16], k[16:32], blockBytes)
		if err != nil {
			// The block length is always a multiple of 16, so this is
			// unreachable for well-formed inputs. Returning the current hash
			// keeps a corrupt dictionary from panicking.
			return k
		}
		sum := 0
		for _, b := range encrypted[:16] {
			sum += int(b)
		}
		switch sum % 3 {
		case 0:
			d := sha256.Sum256(encrypted)
			k = d[:]
		case 1:
			d := sha512.Sum384(encrypted)
			k = d[:]
		default:
			d := sha512.Sum512(encrypted)
			k = d[:]
		}
		if round >= 63 && int(encrypted[len(encrypted)-1]) <= round-32 {
			break
		}
	}
	return append([]byte(nil), k[:32]...)
}

// objectKey derives the per-object key for RC4 and AES-128. AES-256 uses the
// file key directly.
func (e *encryption) objectKey(num, gen int, method cryptMethod) []byte {
	if method == cryptAES256 {
		return e.key
	}
	h := md5.New()
	h.Write(e.key)
	var buf [5]byte
	buf[0] = byte(num)
	buf[1] = byte(num >> 8)
	buf[2] = byte(num >> 16)
	buf[3] = byte(gen)
	buf[4] = byte(gen >> 8)
	h.Write(buf[:])
	if method == cryptAES128 {
		h.Write([]byte("sAlT"))
	}
	sum := h.Sum(nil)
	n := len(e.key) + 5
	if n > 16 {
		n = 16
	}
	return sum[:n]
}

func (e *encryption) decrypt(num, gen int, method cryptMethod, data []byte) ([]byte, error) {
	switch method {
	case cryptIdentity:
		return data, nil
	case cryptRC4:
		out := make([]byte, len(data))
		c, err := rc4.NewCipher(e.objectKey(num, gen, method))
		if err != nil {
			return nil, err
		}
		c.XORKeyStream(out, data)
		return out, nil
	case cryptAES128, cryptAES256:
		if len(data) < aes.BlockSize || (len(data)-aes.BlockSize)%aes.BlockSize != 0 {
			return nil, fmt.Errorf("pdf: invalid AES ciphertext length")
		}
		key := e.objectKey(num, gen, method)
		iv := data[:aes.BlockSize]
		out, err := aesCBCDecryptNoPadding(key, iv, data[aes.BlockSize:])
		if err != nil {
			return nil, err
		}
		return stripPKCS7(out)
	}
	return data, nil
}

func aesCBCDecryptNoPadding(key, iv, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("pdf: invalid AES block data")
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, data)
	return out, nil
}

func aesCBCEncryptNoPadding(key, iv, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("pdf: invalid AES block data")
	}
	out := make([]byte, len(data))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, data)
	return out, nil
}

func stripPKCS7(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return data, nil
	}
	pad := int(data[len(data)-1])
	if pad < 1 || pad > aes.BlockSize || pad > len(data) {
		return nil, fmt.Errorf("pdf: invalid AES padding")
	}
	for _, b := range data[len(data)-pad:] {
		if int(b) != pad {
			return nil, fmt.Errorf("pdf: invalid AES padding")
		}
	}
	return data[:len(data)-pad], nil
}
