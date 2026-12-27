package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"net/http/httptest"
	"reflect"
	"testing"
)

// fakeSave builds an encrypted autosave with 5 s played: 2 s as Jason, 3 s as Lucia, 99 ms holding hands, 64.5% completion, $7 earned by Jason,
// $8 paid by the fence Randy, 2 missions for Randy and 1 for Moses.
func fakeSave() []byte {
	put := binary.LittleEndian.PutUint32
	js := `{"$0x7a47cb05":{"$0x0635cbd9":{"$0x97232209":{` +
		`"$0x92f37a48":{"$data":[1,1,1,1]},"$0x4d20ff5b":{"$data":[0,0,0,1]},` +
		`"$0x46be9d78":{"$data":[0,1,2,0]},"$0x450ce2f0":{"$data":[5000,2000,3000,99]}},` +
		`"$0x0d49085d":{"$0x92f37a48":{"$data":[2,3,3,4,4]},"$0x4d20ff5b":{"$data":[0,0,2,3,3]},"$0x46be9d78":{"$data":[0,1,3,3,4]},"$0x450ce2f0":{"$data":[64.5,7,8,2,1]}},` +
		`"$0x50983a95":{"$data":[7,4243813399,3545393521,3575152966,747235781]},"$0x592f1d24":{"$data":[0,478511051,764936722,853105846]},` +
		`"$0xe93457ea":{"$data":[1532948478,624234076,3009629061,3340615182,2626466524]}}}}`
	jsav := make([]byte, 36, 36+len(js))
	copy(jsav, "JSAV")
	put(jsav[8:], 1)
	put(jsav[16:], statsSection)
	put(jsav[28:], 36)
	put(jsav[32:], uint32(len(js)))
	jsav = append(jsav, js...)

	// One literal-only LZ4 sequence.
	packed := []byte{0xf0}
	n := len(jsav) - 15
	for ; n >= 255; n -= 255 {
		packed = append(packed, 255)
	}
	packed = append(append(packed, byte(n)), jsav...)

	raw := make([]byte, headerSize)
	copy(raw, "ASAV")
	put(raw[0x0c:], 3)
	put(raw[0x18:], uint32(headerSize+len(packed)))
	put(raw[0x1c:], uint32(headerSize+len(jsav)))
	put(raw[0x20:], 1000)
	for i, c := range "(Autosave) Test" {
		raw[0x28+i*2] = byte(c)
	}
	copy(raw[0x128:], "SARC0015")
	block, _ := aes.NewCipher(saveKey)
	cipher.NewCTR(block, saveCounter).XORKeyStream(packed, packed)
	return append(raw, packed...)
}

func TestParseSave(t *testing.T) {
	raw := fakeSave()
	got, err := parseSave(raw)
	want := Save{Title: "Test", Auto: true, Saved: 1000, Total: 5000, Jason: 2000, Lucia: 3000, Facts: map[string]float64{"hands": 99, "completion": 64.5, "earnedJason": 7, "fenceMissions": 3}, Fences: map[string]float64{"Randy": 8}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
	for n := range raw {
		if _, err := parseSave(raw[:n]); err == nil {
			t.Fatalf("save cut to %d bytes was accepted", n)
		}
	}
}

func TestReadHandler(t *testing.T) {
	// A PS5 autosave is version 1 and padded to 2 MiB.
	ps5 := append(fakeSave(), make([]byte, 2<<20-len(fakeSave()))...)
	ps5[4] = 1
	for name, c := range map[string]struct {
		body []byte
		code int
	}{"xbox": {fakeSave(), 200}, "ps5": {ps5, 200}, "other file": {[]byte("hello"), 400}, "cut off": {fakeSave()[:500], 400}} {
		w := httptest.NewRecorder()
		readHandler(w, httptest.NewRequest("POST", "/read", bytes.NewReader(c.body)))
		if w.Code != c.code {
			t.Errorf("%s: got %d %s", name, w.Code, w.Body)
		}
	}
}
