package nostr

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
)

// Relays take only signed events: Schnorr signatures on the curve secp256k1
// (BIP-340), which Go's standard library doesn't have. This is a plain one. It
// takes some milliseconds and doesn't hide how long it takes, which is fine for
// what it signs here: every match and every guest has a new key, and the key
// proves nothing to anybody. What matters is encrypted before it gets here.

func num(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("nostr: " + s)
	}
	return n
}

var (
	field = num("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F")
	order = num("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141")
	baseX = num("79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798")
	baseY = num("483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8")
)

// spot is a point (X/Z², Y/Z³). The point at infinity has Z = 0.
type spot struct{ x, y, z *big.Int }

func mul(a, b *big.Int) *big.Int { c := new(big.Int).Mul(a, b); return c.Mod(c, field) }
func sub(a, b *big.Int) *big.Int { c := new(big.Int).Sub(a, b); return c.Mod(c, field) }
func times(a *big.Int, n int64) *big.Int {
	return mul(a, big.NewInt(n))
}

func (p spot) double() spot {
	if p.z.Sign() == 0 {
		return p
	}
	yy := mul(p.y, p.y)
	s := times(mul(p.x, yy), 4)
	m := times(mul(p.x, p.x), 3)
	x := sub(mul(m, m), times(s, 2))
	return spot{x, sub(mul(m, sub(s, x)), times(mul(yy, yy), 8)), times(mul(p.y, p.z), 2)}
}

func (p spot) add(q spot) spot {
	switch {
	case p.z.Sign() == 0:
		return q
	case q.z.Sign() == 0:
		return p
	}
	pz, qz := mul(p.z, p.z), mul(q.z, q.z)
	u1, u2 := mul(p.x, qz), mul(q.x, pz)
	s1, s2 := mul(p.y, mul(qz, q.z)), mul(q.y, mul(pz, p.z))
	h, r := sub(u2, u1), sub(s2, s1)
	if h.Sign() == 0 {
		if r.Sign() == 0 {
			return p.double()
		}
		return spot{big.NewInt(1), big.NewInt(1), new(big.Int)}
	}
	hh := mul(h, h)
	hhh, v := mul(hh, h), mul(u1, hh)
	x := sub(sub(mul(r, r), hhh), times(v, 2))
	return spot{x, sub(mul(r, sub(v, x)), mul(s1, hhh)), mul(mul(p.z, q.z), h)}
}

// timesBase is k times the curve's base point, as plain coordinates. k is
// between 1 and order-1.
func timesBase(k *big.Int) (x, y *big.Int) {
	p, g := spot{big.NewInt(1), big.NewInt(1), new(big.Int)}, spot{baseX, baseY, big.NewInt(1)}
	for i := k.BitLen() - 1; i >= 0; i-- {
		if p = p.double(); k.Bit(i) == 1 {
			p = p.add(g)
		}
	}
	inv := new(big.Int).ModInverse(p.z, field)
	i2 := mul(inv, inv)
	return mul(p.x, i2), mul(p.y, mul(i2, inv))
}

func bytes32(n *big.Int) []byte { return n.FillBytes(make([]byte, 32)) }

func tagged(tag string, parts ...[]byte) []byte {
	t := sha256.Sum256([]byte(tag))
	h := sha256.New()
	h.Write(t[:])
	h.Write(t[:])
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}

// signer signs events.
type signer struct {
	d    *big.Int // the secret, turned so that the public point's y is even
	pub  []byte
	name string // pub in hex, as events have it
}

func newSigner() *signer {
	for {
		b := make([]byte, 32)
		rand.Read(b)
		if s := signerOf(b); s != nil {
			return s
		}
	}
}

func signerOf(secret []byte) *signer {
	d := new(big.Int).SetBytes(secret)
	if d.Sign() == 0 || d.Cmp(order) >= 0 {
		return nil
	}
	x, y := timesBase(d)
	if y.Bit(0) == 1 {
		d.Sub(order, d)
	}
	pub := bytes32(x)
	return &signer{d: d, pub: pub, name: hex.EncodeToString(pub)}
}

// sign is the signature of msg. aux is 32 random bytes.
func (s *signer) sign(msg, aux []byte) []byte {
	t := bytes32(s.d)
	for i, b := range tagged("BIP0340/aux", aux) {
		t[i] ^= b
	}
	k := new(big.Int).SetBytes(tagged("BIP0340/nonce", t, s.pub, msg))
	k.Mod(k, order) // 0 only once in 2^256 times
	rx, ry := timesBase(k)
	if ry.Bit(0) == 1 {
		k.Sub(order, k)
	}
	r := bytes32(rx)
	e := new(big.Int).SetBytes(tagged("BIP0340/challenge", r, s.pub, msg))
	e.Mul(e, s.d).Add(e, k).Mod(e, order)
	return append(r, bytes32(e)...)
}
