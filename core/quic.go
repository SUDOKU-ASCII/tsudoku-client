package core

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"time"

	"github.com/sagernet/sing/common/buf"
	N "github.com/sagernet/sing/common/network"
)

// quicHello gathers the ClientHello that a QUIC client's Initial packets
// carry in CRYPTO frames, in any order and over as many packets as it
// takes, for the server name, as TLS's is sniffed. Initial packets are
// encrypted with keys derived from their destination connection ID, which
// anyone can derive (RFC 9001 5.2, and RFC 9369 for version 2).
type quicHello struct {
	frames []frame
	size   int
}

type frame struct {
	off  int
	data []byte
}

// maxHello bounds what is gathered: a ClientHello with a post-quantum key
// share is some 2 KB.
const maxHello = 16 << 10

var (
	saltV1 = []byte{0x38, 0x76, 0x2c, 0xf7, 0xf5, 0x59, 0x34, 0xb3, 0x4d, 0x17, 0x9a, 0xe6, 0xa4, 0xc8, 0x0c, 0xad, 0xcc, 0xbb, 0x7f, 0x0a}
	saltV2 = []byte{0x0d, 0xed, 0xe3, 0xde, 0xf7, 0x00, 0xa6, 0xdb, 0x81, 0x93, 0x81, 0xbe, 0x6e, 0x26, 0x9d, 0xcb, 0xf9, 0xbd, 0x2e, 0xd9}
)

// sniffQUIC reads the first datagrams of conn, for as long as sniffWait
// and as many as a ClientHello takes, for the server name of QUIC's.
// It returns them, to be sent on, and the name or "".
func sniffQUIC(conn N.PacketConn) ([][]byte, string) {
	conn.SetReadDeadline(time.Now().Add(sniffWait))
	defer conn.SetReadDeadline(time.Time{})
	var held [][]byte
	var h quicHello
	for len(held) < 4 {
		b := buf.NewPacket()
		_, err := conn.ReadPacket(b)
		p := bytes.Clone(b.Bytes())
		b.Release()
		if err != nil {
			return held, ""
		}
		if held = append(held, p); !h.add(p) {
			return held, ""
		}
		if name, ok := h.serverName(); ok {
			return held, name
		}
	}
	return held, ""
}

// add reads the Initial packet that starts datagram p, and reports whether
// p was one: if not, it is no QUIC this sniffs.
func (h *quicHello) add(p []byte) bool {
	if len(p) < 7 || p[0]&0x80 == 0 {
		return false
	}
	salt, label, initial := saltV1, "quic ", byte(0)
	switch binary.BigEndian.Uint32(p[1:]) {
	case 1:
	case 0x6b3343cf:
		salt, label, initial = saltV2, "quicv2 ", 1
	default:
		return false
	}
	if p[0]>>4&3 != initial {
		return false
	}
	o := 5
	dcid, o, ok := bytesAt(p, o)
	if !ok || len(dcid) > 20 {
		return false
	}
	if _, o, ok = bytesAt(p, o); !ok { // the source connection ID
		return false
	}
	n, o, ok := varint(p, o) // the token
	if !ok || n > uint64(len(p)-o) {
		return false
	}
	o += int(n)
	n, o, ok = varint(p, o)
	if !ok || n > uint64(len(p)-o) || n < 20 {
		return false
	}
	end := o + int(n)
	key, iv, hp := initialKeys(salt, label, dcid)
	pkt := slices.Clone(p[:end])
	mask := make([]byte, aes.BlockSize)
	hp.Encrypt(mask, pkt[o+4:o+4+16])
	pkt[0] ^= mask[0] & 0x0f
	pnLen := int(pkt[0]&3) + 1
	for i := range pnLen {
		pkt[o+i] ^= mask[1+i]
	}
	nonce := slices.Clone(iv)
	for i := range pnLen {
		nonce[len(nonce)-pnLen+i] ^= pkt[o+i]
	}
	plain, err := key.Open(nil, nonce, pkt[o+pnLen:], pkt[:o+pnLen])
	if err != nil {
		return false
	}
	for i := 0; i < len(plain); {
		switch plain[i] {
		case 0x00, 0x01: // PADDING, PING
			i++
		case 0x06: // CRYPTO
			off, j, ok := varint(plain, i+1)
			l, j, ok2 := varint(plain, j)
			if !ok || !ok2 || l > uint64(len(plain)-j) || off > maxHello || h.size+int(l) > maxHello {
				return true
			}
			h.frames = append(h.frames, frame{int(off), plain[j : j+int(l)]})
			h.size += int(l)
			i = j + int(l)
		default: // ACK and the rest: no more CRYPTO, it is likely
			return true
		}
	}
	return true
}

// serverName is the ClientHello's server name, once all of it is here.
func (h *quicHello) serverName() (string, bool) {
	slices.SortFunc(h.frames, func(a, b frame) int { return a.off - b.off })
	var hello []byte
	for _, f := range h.frames {
		if f.off > len(hello) {
			return "", false
		}
		if end := f.off + len(f.data); end > len(hello) {
			hello = append(hello, f.data[len(hello)-f.off:]...)
		}
	}
	if len(hello) < 4 || len(hello) < 4+int(hello[1])<<16|int(hello[2])<<8|int(hello[3]) {
		return "", false
	}
	n := len(hello)
	rec := append([]byte{22, 3, 1, byte(n >> 8), byte(n)}, hello...)
	return serverName(rec), true
}

func initialKeys(salt []byte, label string, dcid []byte) (cipher.AEAD, []byte, cipher.Block) {
	secret, _ := hkdf.Extract(sha256.New, dcid, salt)
	client := expandLabel(secret, "client in", 32)
	block, _ := aes.NewCipher(expandLabel(client, label+"key", 16))
	aead, _ := cipher.NewGCM(block)
	hp, _ := aes.NewCipher(expandLabel(client, label+"hp", 16))
	return aead, expandLabel(client, label+"iv", 12), hp
}

// expandLabel is TLS 1.3's HKDF-Expand-Label, with no context.
func expandLabel(secret []byte, label string, n int) []byte {
	label = "tls13 " + label
	info := append([]byte{byte(n >> 8), byte(n), byte(len(label))}, label...)
	out, _ := hkdf.Expand(sha256.New, secret, string(append(info, 0)), n)
	return out
}

// bytesAt reads a byte of length and that many bytes at o.
func bytesAt(p []byte, o int) ([]byte, int, bool) {
	if o >= len(p) || int(p[o]) > len(p)-o-1 {
		return nil, o, false
	}
	return p[o+1 : o+1+int(p[o])], o + 1 + int(p[o]), true
}

// varint reads a QUIC variable-length integer at o.
func varint(p []byte, o int) (uint64, int, bool) {
	if o >= len(p) {
		return 0, o, false
	}
	l := 1 << (p[o] >> 6)
	if l > len(p)-o {
		return 0, o, false
	}
	v := uint64(p[o] & 0x3f)
	for _, b := range p[o+1 : o+l] {
		v = v<<8 | uint64(b)
	}
	return v, o + l, true
}
