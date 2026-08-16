package main

import (
	"testing"
)

func TestGetSet(t *testing.T) {
	byteArr := []byte{6} //00000110
	tests := []struct {
		name        string
		set         bool
		pos         int
		expectedBit uint8
	}{
		{
			name:        "Get Pos 0",
			set:         false,
			pos:         0,
			expectedBit: 0,
		},
		{
			name:        "Get Pos 5",
			set:         false,
			pos:         5,
			expectedBit: 1,
		},
		{
			name:        "Get Pos 6",
			set:         false,
			pos:         6,
			expectedBit: 1,
		},
		{
			name:        "Get Pos 7",
			set:         false,
			pos:         7,
			expectedBit: 0,
		},
		{
			name:        "Set Pos 7",
			set:         true,
			pos:         7,
			expectedBit: 1,
		},
		{
			name:        "Set Pos 5",
			set:         true,
			pos:         5,
			expectedBit: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bits := NewBitList(1)
			bits.byteList = byteArr
			bits.length = 8

			if tt.set {
				bits.Set(tt.pos, tt.expectedBit == 1)
				//t.Logf("%08b", bits.byteList[0])
			}

			if tt.expectedBit != bits.Get(tt.pos) {
				t.Errorf("Failed. Received %d. Expected %d",
					bits.Get(tt.pos), tt.expectedBit)
			}
		})
	}
}

func TestStrToBitListToStr(t *testing.T) {
	tests := []struct {
		name    string
		byteStr string
		sep     byte
	}{
		{
			name:    "Small code",
			byteStr: "1111",
			sep:     '_',
		},
		{
			name:    "byte code",
			byteStr: "11110000",
			sep:     ' ',
		},
		{
			name:    "long code",
			byteStr: "11110000_1010",
			sep:     '_',
		},
		{
			name:    "long code byte",
			byteStr: "11110000_10100000",
			sep:     '_',
		},
		{
			name:    "long code space",
			byteStr: "11110000 10100000 11000011 01",
			sep:     ' ',
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bits BitList
			err := bits.UnmarshalText([]byte(tt.byteStr))

			if err != nil {
				t.Error(err)
			}

			var bitStr string
			if tt.sep != '_' {
				bitStr = bits.StringWithSep(tt.sep)
			} else {
				bitStr = bits.String()
			}
			if err != nil {
				t.Error(err)
			}

			if bitStr != tt.byteStr {
				t.Errorf("Failed. Received %s. Expected %s",
					bitStr, tt.byteStr)
			}
		})
	}
}
