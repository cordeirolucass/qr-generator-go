package main

import (
	"testing"
)

func TestAlphaTermSum(t *testing.T) {
	tests := []struct {
		name     string
		term1    alphaTerm
		term2    alphaTerm
		expected alphaTerm
	}{
		{
			name:     "Normal sum (15 + 8 = 7)",
			term1:    alphaTerm{xExp: 2, alphaExp: 75},
			term2:    alphaTerm{xExp: 2, alphaExp: 3},
			expected: alphaTerm{xExp: 2, alphaExp: 198},
		},
		{
			name:     "Equal terms sum (XOR result = 0)",
			term1:    alphaTerm{xExp: 5, alphaExp: 10},
			term2:    alphaTerm{xExp: 5, alphaExp: 10},
			expected: alphaTerm{xExp: 5, alphaExp: -1}, //coefficient 0
		},
		{
			name:     "0 term sum keeps the other value",
			term1:    alphaTerm{xExp: 3, alphaExp: -1},
			term2:    alphaTerm{xExp: 3, alphaExp: 14},
			expected: alphaTerm{xExp: 3, alphaExp: 14},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.term1.sum(tt.term2)

			if result.xExp != tt.expected.xExp || result.alphaExp != tt.expected.alphaExp {
				t.Errorf("Failed. Received {xExp: %d, alphaExp: %d}. Expected {xExp: %d, alphaExp: %d}",
					result.xExp, result.alphaExp, tt.expected.xExp, tt.expected.alphaExp)
			}
		})
	}
}

func TestAlphaTermMult(t *testing.T) {
	tests := []struct {
		name     string
		term1    alphaTerm
		term2    alphaTerm
		expected alphaTerm
	}{
		{
			name:     "Normal mult",
			term1:    alphaTerm{xExp: 2, alphaExp: 0},
			term2:    alphaTerm{xExp: 3, alphaExp: 1},
			expected: alphaTerm{xExp: 5, alphaExp: 1},
		},
		{
			name:     "by 0 mult",
			term1:    alphaTerm{xExp: 4, alphaExp: -1},
			term2:    alphaTerm{xExp: 2, alphaExp: 50},
			expected: alphaTerm{xExp: 6, alphaExp: -1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.term1.mult(tt.term2)

			if result.xExp != tt.expected.xExp || result.alphaExp != tt.expected.alphaExp {
				t.Errorf("Failed. Got {xExp: %d, alphaExp: %d}. Expected {xExp: %d, alphaExp: %d}",
					result.xExp, result.alphaExp, tt.expected.xExp, tt.expected.alphaExp)
			}
		})
	}
}

func TestSimplfy(t *testing.T) {
	tests := []struct {
		name     string
		input    polynomial
		expected []alphaTerm
	}{
		{
			name: "Combine two terms w/ same xExp",
			input: polynomial{terms: []alphaTerm{
				{xExp: 2, alphaExp: 0},
				{xExp: 1, alphaExp: 1},
				{xExp: 1, alphaExp: 0},
				{xExp: 0, alphaExp: 1},
			}},
			// a^1+a^0 = integers 2 XOR 1 = 3 = a^25
			expected: []alphaTerm{
				{xExp: 2, alphaExp: 0},
				{xExp: 1, alphaExp: 25},
				{xExp: 0, alphaExp: 1},
			},
		},
		{
			name: "Equal terms cancel out",
			input: polynomial{terms: []alphaTerm{
				{xExp: 3, alphaExp: 0},
				{xExp: 1, alphaExp: 5},
				{xExp: 1, alphaExp: 5}, //XOR w/ itself => 0
			}},
			expected: []alphaTerm{
				{xExp: 3, alphaExp: 0},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.input.simplify()
			if len(result.terms) != len(tt.expected) {
				t.Fatalf("Wrong number of terms. Expected: %d. Got: %d", len(result.terms), len(tt.expected))
			}
			for i := range result.terms {
				if result.terms[i].xExp != tt.expected[i].xExp || result.terms[i].alphaExp != tt.expected[i].alphaExp {
					t.Errorf("Term [%d]: Received {xExp: %d, alphaExp: %d}, esperava {xExp: %d, alphaExp: %d}",
						i, result.terms[i].xExp, result.terms[i].alphaExp, tt.expected[i].xExp, tt.expected[i].alphaExp)
				}
			}
		})
	}
}

func TestGeneratorPolynomial(t *testing.T) {
	tests := []struct {
		name      string
		codewords int
		expected  []int
	}{
		{"2 Codewords", 2, []int{1, 3, 2}},
		{"3 Codewords", 3, []int{1, 7, 14, 8}},
		{"10 Codewords", 10, []int{1, 216, 194, 159, 111, 199, 94, 95, 113, 157, 193}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			genPoly := generatorPolynomial(tt.codewords)
			result := genPoly.getCoefficients()
			if len(result) != len(tt.expected) {
				t.Fatalf("Wrong number of terms. Expected: %d. Got: %d", len(tt.expected), len(result))
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("Coefficient [%d]: Got: %d, Expected: %d", i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestCoeffToPoly(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{"Normal coefficients", []int{32, 91, 11, 8}, []int{32, 91, 11, 8}},
		{"Coefficient 1", []int{1, 3, 2}, []int{1, 3, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			poly := coeffToPoly(tt.input)
			result := poly.getCoefficients()
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("[%d]: Got: %d, Expected: %d", i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestPolyDiv(t *testing.T) {
	tests := []struct {
		name     string
		message  []int
		ecCount  int
		expected []int
	}{
		{
			name:     "QR code division, V1-M",
			message:  []int{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17},
			ecCount:  10,
			expected: []int{196, 35, 39, 119, 235, 215, 231, 226, 93, 23},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := polynomialDivision(tt.message, tt.ecCount)
			if len(result) != len(tt.expected) {
				t.Fatalf("Wrong size: Got: %d. Expected: %d", len(result), len(tt.expected))
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("Error at [%d]: Got: %d, Expected: %d", i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestRunMain(t *testing.T) {
	main()
}
