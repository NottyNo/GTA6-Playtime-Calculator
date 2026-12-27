package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

// Save format (ASAV header, AES-256-CTR, LZ4 block, JSAV sections) and key as published in
// github.com/alfizari/GTA-6-Save-decrypt and github.com/appdoze/gta6-save-cli;
// stat ids from github.com/Twiggy4K/gta-vi-save-tools.
const (
	headerSize   = 0x170
	statsSection = 0x0635cbd9

	everyone = 0x5b5eeffe
	jason    = 0x25350e5c
	lucia    = 0xb3634b85
	together = 0x99b6b6dc
)

// statID names one stat: what is counted, in which detail (0 = all), and for whom.
type statID struct{ name, detail, who int64 }

var (
	played        = statID{0xfcf37417, 0, everyone}
	playedJason   = statID{0xfcf37417, 0, jason}
	playedLucia   = statID{0xfcf37417, 0, lucia}
	playedBoth    = statID{0xfcf37417, 0, together}
	holdingHands  = statID{0xfcf37417, 0x1c857fcb, everyone}
	timeInVehicle = statID{0x0f678e23, 0x579ffac8, everyone}
	timeWanted    = statID{0x4771a1ee, 0xdf3407b5, everyone}
	moneyEarned   = statID{0xd5188146, 0, everyone}
)

var (
	saveKey, _     = hex.DecodeString("76a15074d1daeea87a1d19efac61e8bab3cce5a19658c5f5cb998d2261919eb2")
	saveCounter, _ = hex.DecodeString("6370edc3c58aa56eaac4550b68556e06")
	errDamaged     = errors.New("damaged save data")
	errNotStory    = errors.New("not a story save")
)

// Save is one save slot; times are in milliseconds, Saved in Unix seconds, Earned in dollars.
// The fields after Lucia are 0 when the save does not have them.
type Save struct {
	Title string `json:"title"`
	Auto  bool   `json:"auto"`
	Saved int64  `json:"saved"`
	Total int64  `json:"total"`
	Jason int64  `json:"jason"`
	Lucia int64  `json:"lucia"`

	Together int64 `json:"together"`
	Vehicle  int64 `json:"vehicle"`
	Wanted   int64 `json:"wanted"`
	Hands    int64 `json:"hands"`
	Earned   int64 `json:"earned"`
}

type intArray struct {
	Data []int64 `json:"$data"`
}

// 64-bit stats are rows of (stat, detail, character, value); the first three index into name lists.
type statsJSON struct {
	Root struct {
		Stats struct {
			Rows struct {
				Stat   intArray `json:"$0x92f37a48"`
				Detail intArray `json:"$0x4d20ff5b"`
				Who    intArray `json:"$0x46be9d78"`
				Value  intArray `json:"$0x450ce2f0"`
			} `json:"$0x97232209"`
			Names   intArray `json:"$0x50983a95"`
			Details intArray `json:"$0x592f1d24"`
			Who     intArray `json:"$0xe93457ea"`
		} `json:"$0x0635cbd9"`
	} `json:"$0x7a47cb05"`
}

func parseSave(raw []byte) (s Save, err error) {
	// Every offset below comes from the file, so a damaged one can point outside it.
	defer func() {
		if recover() != nil {
			err = errDamaged
		}
	}()
	u32 := binary.LittleEndian.Uint32
	if len(raw) < headerSize || string(raw[:4]) != "ASAV" || u32(raw[0x0c:]) != 3 {
		return s, errNotStory
	}
	end := int(u32(raw[0x18:]))
	if end > len(raw) {
		return s, errors.New("file is cut off")
	}
	size := int(u32(raw[0x1c:])) - headerSize
	if size <= 0 || size > 64<<20 {
		return s, errDamaged
	}
	block, err := aes.NewCipher(saveKey)
	if err != nil {
		return s, err
	}
	packed := bytes.Clone(raw[headerSize:end])
	cipher.NewCTR(block, saveCounter).XORKeyStream(packed, packed)
	jsav, err := unlz4(packed, size)
	if err != nil {
		return s, err
	}
	if string(jsav[:4]) != "JSAV" {
		return s, errors.New("unknown save format")
	}

	var stats statsJSON
	for i := range int(u32(jsav[8:])) {
		entry := jsav[16+i*20:]
		if u32(entry) != statsSection {
			continue
		}
		at, n := u32(entry[12:]), u32(entry[16:])
		if err := json.Unmarshal(bytes.TrimRight(jsav[at:at+n], "\x00"), &stats); err != nil {
			return s, fmt.Errorf("reading stats: %w", err)
		}
		break
	}
	st := stats.Root.Stats
	values := map[statID]int64{}
	for i, name := range st.Rows.Stat.Data {
		id := statID{st.Names.Data[name], st.Details.Data[st.Rows.Detail.Data[i]], st.Who.Data[st.Rows.Who.Data[i]]}
		values[id] = st.Rows.Value.Data[i]
	}
	total, ok := values[played]
	if !ok {
		return s, errors.New("no playtime in this save")
	}

	var title []uint16
	for p := 0x28; p < 0x128 && (raw[p] != 0 || raw[p+1] != 0); p += 2 {
		title = append(title, binary.LittleEndian.Uint16(raw[p:]))
	}
	return Save{
		Title: strings.TrimPrefix(string(utf16.Decode(title)), "(Autosave) "),
		Auto:  string(raw[0x128:0x130]) == "SARC0015",
		Saved: int64(u32(raw[0x20:])),
		Total: total, Jason: values[playedJason], Lucia: values[playedLucia],
		Together: values[playedBoth], Vehicle: values[timeInVehicle], Wanted: values[timeWanted],
		Hands: values[holdingHands], Earned: values[moneyEarned],
	}, nil
}

func unlz4(src []byte, size int) ([]byte, error) {
	out := make([]byte, 0, size)
	p := 0
	length := func(n int) int {
		if n == 15 {
			for {
				b := src[p]
				p++
				n += int(b)
				if b != 255 {
					break
				}
			}
		}
		return n
	}
	for p < len(src) {
		token := src[p]
		p++
		n := length(int(token >> 4))
		if len(out)+n > size {
			return nil, errDamaged
		}
		out = append(out, src[p:p+n]...)
		p += n
		if p >= len(src) {
			break
		}
		back := int(binary.LittleEndian.Uint16(src[p:]))
		p += 2
		n = length(int(token&15)) + 4
		if back == 0 || back > len(out) || len(out)+n > size {
			return nil, errDamaged
		}
		for ; n > 0; n-- {
			out = append(out, out[len(out)-back])
		}
	}
	if len(out) != size {
		return nil, errDamaged
	}
	return out, nil
}
