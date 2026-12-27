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
	pair     = 0xa305bf01 // things done by the two as a team
)

// statID names one stat: what is counted, in which detail (0 = all), and for whom.
type statID struct{ name, detail, who int64 }

var (
	played      = statID{0xfcf37417, 0, everyone}
	playedJason = statID{0xfcf37417, 0, jason}
	playedLucia = statID{0xfcf37417, 0, lucia}
)

// factStats are the stats behind the fun facts: times in milliseconds, distances in meters, money in dollars.
var factStats = map[string]statID{
	"completion":       {0xd3526971, 0, everyone},
	"story":            {0xd3526971, 0xae6e9c22, everyone},
	"together":         {0xfcf37417, 0, together},
	"hands":            {0xfcf37417, 0x1c857fcb, everyone},
	"jointRobberies":   {0x3cc7fbb1, 0xdbe4bf79, pair},
	"jointGangs":       {0x5ed90554, 0x336165a1, pair},
	"jointMeditations": {0x75e82aea, 0, pair},
	"wantedTime":       {0x4771a1ee, 0xdf3407b5, everyone},
	"wantedTimes":      {0xf0be0038, 0xd52465d7, everyone},
	"longestWanted":    {0xa34c03a5, 0xdf3407b5, everyone},
	"stars1":           {0x4771a1ee, 0xd52465d7, everyone}, // time at 1 or more stars
	"stars2":           {0x4771a1ee, 0x0655c839, everyone}, // time at 2 or more stars
	"stars3":           {0x4771a1ee, 0xb87eac8c, everyone}, // time at 3 or more stars
	"stars4":           {0x4771a1ee, 0x7e12b7b1, everyone}, // time at 4 or more stars
	"stars5":           {0x4771a1ee, 0x66a188cf, everyone}, // time at 5 or more stars
	"stars6":           {0x4771a1ee, 0xe067fc5a, everyone}, // time at 6 or more stars
	"crimes":           {0x87217f52, 0xc06bbbd7, everyone},
	"deaths":           {0xc17af4b3, 0, everyone},
	"arrests":          {0x91f9a755, 0, everyone},
	"shots":            {0x0213173c, 0x125b4637, everyone},
	"masks":            {0x17ae107f, 0x7505ef42, everyone},
	"vehicleTime":      {0x0f678e23, 0x579ffac8, everyone},
	"walkTime":         {0x0f678e23, 0x36efdb93, everyone},
	"vehicleMeters":    {0xd27ac355, 0x579ffac8, everyone},
	"walkMeters":       {0xd27ac355, 0x36efdb93, everyone},
	"runMeters":        {0xd27ac355, 0x68ab84b5, everyone},
	"cars":             {0x2ca26a52, 0x69697274, everyone},
	"motorcycles":      {0x2ca26a52, 0xe77840dc, everyone},
	"boats":            {0x2ca26a52, 0x6910f770, everyone},
	"helicopters":      {0x2ca26a52, 0xd3f50e77, everyone},
	"planes":           {0x2ca26a52, 0x198530f1, everyone},
	"earned":           {0xd5188146, 0, everyone},
	"fenced":           {0xd5188146, 0x2d980212, everyone},
	"fencedDrugs":      {0xd5188146, 0x986f9d9b, everyone},
	"fencedJewelry":    {0xd5188146, 0x830d57d1, everyone},
	"fencedCash":       {0xd5188146, 0xf2100f6e, everyone},
	"fencedVehicles":   {0xd5188146, 0x45d2d4c4, everyone},
	"vehiclesFenced":   {0x3a9437fc, 0xdd245b9c, everyone}, // how many, while fencedVehicles is the money
	"packagesFenced":   {0x3a9437fc, 0x15f2f1f8, everyone},
	"mods":             {0xf5f071e8, 0x09235861, everyone},
	"tattoos":          {0xf5f071e8, 0xcbaaacff, everyone},
	"food":             {0xf5f071e8, 0xa34b1939, everyone},
	"registers":        {0x294bde17, 0, everyone},
	"safes":            {0x555be214, 0, everyone},
	"vaults":           {0xa3fcc411, 0, everyone},

	"kills":        {0x9752184e, 0, everyone},
	"killsCops":    {0x9752184e, 0xa49e591c, everyone},
	"killsNoose":   {0x9752184e, 0x98787966, everyone},
	"killsCivil":   {0x9752184e, 0x8059c6ef, everyone},
	"killsDriveBy": {0x9752184e, 0x0c4f83fa, everyone},
	"killsRunOver": {0x9752184e, 0x21fe96e9, everyone},
	"killsAnimals": {0x9752184e, 0x3a0eb4fd, everyone},
	"stealth":      {0x993c7b64, 0xe13e7922, everyone},

	"escapesLand": {0xcc1794f6, 0x8b00064c, everyone},
	"escapesFoot": {0xcc1794f6, 0xf5a638b9, everyone},
	"escapesBoat": {0xcc1794f6, 0x001db47a, everyone},
	"escapesAir":  {0xcc1794f6, 0x4538c3b2, everyone},

	"garages":    {0xc11dbddf, 0, everyone},
	"registered": {0x348d8fa4, 0xeef65fe1, everyone},
	"refuels":    {0x348d8fa4, 0xf29e8ad2, everyone},
	"resprays":   {0x5ebb4b3c, 0, everyone},
	"impounded":  {0x58418031, 0, everyone},
	"hotwired":   {0x2a038a8b, 0xdd245b9c, everyone},

	"garageMoney": {0xf5f071e8, 0xe6657b17, everyone},
	"clothes":     {0xf5f071e8, 0xd244e9cb, everyone},
	"lostArrest":  {0x1ac5ed92, 0x91f9a755, everyone},
	"lostDeath":   {0x1ac5ed92, 0x37a41bb6, everyone},

	"gym":    {0x0a5c48b6, 0, everyone},
	"zombix": {0x0213173c, 0x12e74b83, everyone},
	"fish":   {0x85715126, 0x612920b7, everyone},

	// Parts of 100% completion, in percent.
	"doneBank":       {0xd3526971, 0xff8e60ab, everyone},
	"doneSmash":      {0xd3526971, 0x03db1ca3, everyone},
	"doneStickUps":   {0xd3526971, 0x9fd5c77f, everyone},
	"doneLoans":      {0xd3526971, 0x394a10cc, everyone},
	"doneVaults":     {0xd3526971, 0x7aee1fa5, everyone},
	"doneGangs":      {0xd3526971, 0x336165a1, everyone},
	"doneVehicles":   {0xd3526971, 0x7fdaf325, everyone},
	"doneWeapons":    {0xd3526971, 0x7f85cc27, everyone},
	"doneChallenges": {0xd3526971, 0xa1a4b648, everyone},
	"doneStunts":     {0xd3526971, 0x0a1a8fe7, everyone},
	"doneRaces":      {0xd3526971, 0xd70bb3fc, everyone},
	"doneHoops":      {0xd3526971, 0x57682bab, everyone},
	"doneMeditation": {0xd3526971, 0xe07dddc2, everyone},
	"doneMagazines":  {0xd3526971, 0xa224761e, everyone},
	"doneArcade":     {0xd3526971, 0xe92206e3, everyone},
	"doneUnderwater": {0xd3526971, 0x3c1ff692, everyone},
	"doneDrugs":      {0xd3526971, 0x986f9d9b, everyone},
	"doneJewelry":    {0xd3526971, 0x830d57d1, everyone},
	"doneCash":       {0xd3526971, 0xf2100f6e, everyone},
	"doneFencedCars": {0xd3526971, 0x45d2d4c4, everyone},

	"challenges":    {0xa1a4b648, 0, everyone},
	"optionalTasks": {0x2494118a, 0, everyone},
	"stuntJumps":    {0x44c9b543, 0x3cd8dd9f, everyone},

	// Favorites are ids, which names.js turns into names.
	"topCar":      {0x875b5e28, 0x8b00064c, everyone},
	"topWeapon":   {0x875b5e28, 0xe68a4a98, everyone},
	"topBoat":     {0x875b5e28, 0x001db47a, everyone},
	"topAircraft": {0x875b5e28, 0x4538c3b2, everyone},
	"topBar":      {0x875b5e28, 0x80409109, everyone},
	"topDrink":    {0x875b5e28, 0x003bdf3c, everyone},
	"topFood":     {0x875b5e28, 0xa34b1939, everyone},
	"topModShop":  {0x875b5e28, 0x5c8bc9a8, everyone},
	"topClothes":  {0x875b5e28, 0x3ce8b04e, everyone},
}

var (
	saveKey, _     = hex.DecodeString("76a15074d1daeea87a1d19efac61e8bab3cce5a19658c5f5cb998d2261919eb2")
	saveCounter, _ = hex.DecodeString("6370edc3c58aa56eaac4550b68556e06")
	errDamaged     = errors.New("damaged save data")
	errNotStory    = errors.New("not a story save")
)

// bothStats are read once for each character, as the name with Jason or Lucia behind it.
var bothStats = map[string]struct{ name, detail int64 }{
	"combat":      {0x42cf676b, 0},
	"accuracy":    {0xaca35019, 0},
	"killsLaw":    {0x9752184e, 0x11ca4541},
	"killsCivil":  {0x9752184e, 0x8059c6ef},
	"stealth":     {0x993c7b64, 0xe13e7922},
	"deaths":      {0xc17af4b3, 0},
	"stolen":      {0x18a68431, 0xdd245b9c},
	"robberies":   {0x3cc7fbb1, 0xdbe4bf79},
	"clean":       {0x3cc7fbb1, 0x61cf93d6},
	"crimes":      {0x87217f52, 0xc06bbbd7},
	"longest":     {0xa34c03a5, 0xdf3407b5},
	"earned":      {0xd5188146, 0},
	"fenced":      {0xd5188146, 0x2d980212},
	"clothes":     {0xf5f071e8, 0xd244e9cb},
	"tattoos":     {0xf5f071e8, 0xcbaaacff},
	"weapons":     {0xf5f071e8, 0x803e392c},
	"landMeters":  {0xd27ac355, 0x8b00064c},
	"airMeters":   {0xd27ac355, 0x4538c3b2},
	"boatMeters":  {0xd27ac355, 0x001db47a},
	"gym":         {0x0a5c48b6, 0},
	"strength":    {0x6a2101ee, 0xba36579a},
	"drinks":      {0x358351b9, 0x003bdf3c},
	"zombix":      {0x0213173c, 0x12e74b83},
	"topCar":      {0x875b5e28, 0x8b00064c},
	"topBoat":     {0x875b5e28, 0x001db47a},
	"topAircraft": {0x875b5e28, 0x4538c3b2},
	"topDrink":    {0x875b5e28, 0x003bdf3c},
}

// fences are the people who buy stolen goods.
var fences = map[string]int64{
	"Brian":      0x2913c629,
	"Donnie":     0x715d2c95,
	"Dunk":       0x7031448e,
	"Moses":      0x9c8cb2dc,
	"Pilot Pete": 0xc13b3e9b,
	"Randy":      0xc71dbe0e,
	"Raul":       0x8576521b,
	"Tyrone":     0x909572cc,
	"Yasmani":    0x0907ba2d,
}

// Save is one save slot; times are in milliseconds, Saved in Unix seconds.
type Save struct {
	Title string `json:"title"`
	Auto  bool   `json:"auto"`
	Saved int64  `json:"saved"`
	Total int64  `json:"total"`
	Jason int64  `json:"jason"`
	Lucia int64  `json:"lucia"`

	Facts  map[string]float64 `json:"facts"`  // keyed as factStats and bothStats, without the stats this save does not have
	Fences map[string]float64 `json:"fences"` // dollars each fence has paid, without those who paid nothing
}

type intArray struct {
	Data []int64 `json:"$data"`
}

// Rows are (stat, detail, character, value); the first three index into the name lists.
type statRows struct {
	Stat   intArray `json:"$0x92f37a48"`
	Detail intArray `json:"$0x4d20ff5b"`
	Who    intArray `json:"$0x46be9d78"`
	Value  struct {
		Data []float64 `json:"$data"`
	} `json:"$0x450ce2f0"`
}

type statsJSON struct {
	Root struct {
		Stats struct {
			Int64   statRows `json:"$0x97232209"`
			Int32   statRows `json:"$0x085ee24c"`
			Counts  statRows `json:"$0x40ee3695"`
			Floats  statRows `json:"$0x0d49085d"`
			Stunts  statRows `json:"$0xa17a2c2b"`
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
	values := map[statID]float64{}
	for _, rows := range []statRows{st.Int64, st.Int32, st.Counts, st.Floats, st.Stunts} {
		for i, name := range rows.Stat.Data {
			id := statID{st.Names.Data[name], st.Details.Data[rows.Detail.Data[i]], st.Who.Data[rows.Who.Data[i]]}
			values[id] = rows.Value.Data[i]
		}
	}
	total, ok := values[played]
	if !ok {
		return s, errors.New("no playtime in this save")
	}

	facts := map[string]float64{}
	for name, id := range factStats {
		if v, ok := values[id]; ok {
			facts[name] = v
		}
	}
	for name, id := range bothStats {
		for who, owner := range map[string]int64{"Jason": jason, "Lucia": lucia} {
			if v, ok := values[statID{id.name, id.detail, owner}]; ok {
				facts[name+who] = v
			}
		}
	}
	paid := map[string]float64{}
	for name, id := range fences {
		if v := values[statID{0xd5188146, 0x2d980212, id}]; v > 0 {
			paid[name] = v
		}
		if v := values[statID{0x2c89e9c5, 0x32d95cb6, id}]; v > 0 {
			facts["fenceMissions"] += v
		}
	}
	if car := int64(facts["topCar"]); car != 0 {
		facts["topCarTime"] = values[statID{0x89ed7597, car, everyone}]
		facts["topCarMeters"] = values[statID{0xd27ac355, car, everyone}]
		facts["topCarSpeed"] = values[statID{0xea5d9ff6, car, everyone}] // km/h
	}

	var title []uint16
	for p := 0x28; p < 0x128 && (raw[p] != 0 || raw[p+1] != 0); p += 2 {
		title = append(title, binary.LittleEndian.Uint16(raw[p:]))
	}
	return Save{
		Title: strings.TrimPrefix(string(utf16.Decode(title)), "(Autosave) "),
		Auto:  string(raw[0x128:0x130]) == "SARC0015",
		Saved: int64(u32(raw[0x20:])),
		Total: int64(total), Jason: int64(values[playedJason]), Lucia: int64(values[playedLucia]),
		Facts: facts, Fences: paid,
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
