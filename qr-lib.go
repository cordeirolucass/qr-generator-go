package main

import (
	"errors"
	"fmt"
)

const BYTE_LENGTH = 8

type BitList struct {
	length   int
	byteList []byte
}

// size in bytes
func NewBitList(byteSize int) BitList {
	return BitList{
		length:   0,
		byteList: make([]byte, byteSize),
	}
}

func (bits *BitList) Set(idx int, val bool) {
	if val {
		bits.byteList[idx/BYTE_LENGTH] |= 128 >> (idx % BYTE_LENGTH)
	} else {
		bits.byteList[idx/BYTE_LENGTH] &^= 128 >> (idx % BYTE_LENGTH)
	}
}

func (bits *BitList) Get(idx int) uint8 {
	return uint8(bits.byteList[idx/BYTE_LENGTH] >> (BYTE_LENGTH - (idx % BYTE_LENGTH) - 1) & 1)
}

func (bits *BitList) Len() int {
	return bits.length
}

func (bits *BitList) AddOne() {
	bits.Append(true)
}

func (bits *BitList) AddZero() {
	idx := bits.length
	if idx/BYTE_LENGTH >= len(bits.byteList) {
		bits.byteList = append(bits.byteList, 0)
	} else {
		bits.Set(idx, false)
	}
	bits.length++
}

func (bits *BitList) Append(val bool) {
	idx := bits.length
	if idx/BYTE_LENGTH >= len(bits.byteList) {
		bits.byteList = append(bits.byteList, 0)
	}
	bits.Set(idx, val)
	bits.length++
}

func (bits *BitList) Pad() {
	for {
		if bits.length%BYTE_LENGTH == 0 {
			break
		}

		bits.length++
	}
}

func (bits *BitList) AddPadBytes(byteCount int) {
	PadBytes := []byte{236, 17}
	parity := byteCount % 2

	for {
		if byteCount <= 0 {
			break
		}

		if parity == byteCount%2 {
			bits.byteList = append(bits.byteList, PadBytes[0])
		} else {
			bits.byteList = append(bits.byteList, PadBytes[1])
		}

		byteCount -= 1

	}
}

func (bits *BitList) Pop() {
	bits.length -= 1
}

func (bits *BitList) MarshalText() ([]byte, error) {
	strLen := bits.length + (bits.length / BYTE_LENGTH)

	if bits.length%8 == 0 {
		strLen -= 1

	}

	result := make([]byte, strLen)

	pos := 0
	idx := 0
	count := 0

	for {
		if pos >= strLen || idx >= bits.length {
			break
		}

		if idx != 0 && count == BYTE_LENGTH {
			result[pos] = '_'
			count = 0
			pos++
			continue
		}

		result[pos] = byte(bits.Get(idx) + '0')
		pos++
		count++
		idx++
	}

	return result, nil
}

// Converts either 11110000_00001111, 11110000 00001111, or no whitespace
// Can also handle binary string of size <=8
func (bits *BitList) UnmarshalText(text []byte) error {

	if len(text) > 8 {
		idx := 8
		for {
			if idx >= len(text) {
				break
			}

			if text[idx] != '_' && text[idx] != ' ' && text[idx] != '\n' && text[idx] != '1' && text[idx] != '0' {
				return errors.New("Text contains invalid seperators or value outside [1,0] at potential points of byte separation")
			}
			idx += 9
		}
	}

	minSize := (len(text) / BYTE_LENGTH) + 1
	dest := NewBitList(minSize)

	for idx := range len(text) {
		if text[idx] == '_' || text[idx] == ' ' || text[idx] == '\n' {
			continue
		}

		if text[idx] != '1' && text[idx] != '0' {
			return fmt.Errorf("String contains value outside of [1,0] at pos %d", idx)
		}

		dest.Append(text[idx] == '1')

	}
	*bits = dest
	return nil
}

func (bits *BitList) AppendText(b []byte) ([]byte, error) {
	textRep, err := bits.MarshalText()

	if err != nil {
		return nil, err
	}

	b = append(b, textRep...)
	return b, nil
}

func (bits *BitList) String() string {
	byteArr, _ := bits.MarshalText()
	return string(byteArr)

}

func (bits *BitList) StringWithSep(sep byte) string {
	byteArr, _ := bits.MarshalText()
	for idx, char := range byteArr {
		if char == '_' {
			byteArr[idx] = sep
		}
	}

	return string(byteArr)
}
