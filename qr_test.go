package main

import (
	"testing"
)

func TestGetCoefficients(t *testing.T) {
	tests := []struct {
		name     string
		polyN    polynomial
		expected []int
	}{
		{"Base Binomial", polynomial{terms: []alphaTerm{{alphaExp: 0, xExp: 1}, {alphaExp: 1, xExp: 0}}}, []int{1, 2}},
		{"Generator poly 2", polynomial{terms: []alphaTerm{{alphaExp: 0, xExp: 2}, {alphaExp: 25, xExp: 1}, {alphaExp: 1, xExp: 0}}}, []int{1, 3, 2}},
		{"Generator poly 10", polynomial{terms: []alphaTerm{{alphaExp: 0, xExp: 10}, {alphaExp: 251, xExp: 9}, {alphaExp: 67, xExp: 8}, {alphaExp: 46, xExp: 7}, {alphaExp: 61, xExp: 6}, {alphaExp: 118, xExp: 5}, {alphaExp: 70, xExp: 4}, {alphaExp: 64, xExp: 3}, {alphaExp: 94, xExp: 2}, {alphaExp: 32, xExp: 1}, {alphaExp: 45, xExp: 0}}},
			[]int{1, 216, 194, 159, 111, 199, 94, 95, 113, 157, 193}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.polyN.getCoefficients()
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("%s getCoeffs(); [%d]  %d != %d", tt.name, i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestGenPolynomial(t *testing.T) {
	tests := []struct {
		name      string
		codewords int
		expected  []int
	}{
		{"2 Codeword Gen Poly", 2, []int{1, 3, 2}},
		{"3 Codeword Gen Poly", 3, []int{1, 7, 14, 8}},
		{"10 Codeword Gen Poly", 10, []int{1, 216, 194, 159, 111, 199, 94, 95, 113, 157, 193}},
		{"17 Codeword Gen Poly", 17, []int{1, 119, 66, 83, 120, 119, 22, 197, 83, 249, 41, 143, 134, 85, 53, 125, 99, 79}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			genPoly := generatePolynomial(tt.codewords)
			result := genPoly.getCoefficients()
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("%s GeneratorPoly(); term [%d]  %d != %d", tt.name, i+1, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestCoeffsToPoly(t *testing.T) {
	tests := []struct {
		name         string
		coefficients []int
		expected     polynomial
	}{
		{"2nd degree Poly", []int{1, 3, 2}, polynomial{terms: []alphaTerm{{alphaExp: 0, xExp: 2}, {alphaExp: 25, xExp: 1}, {alphaExp: 1, xExp: 0}}}},
		{"10th degree Poly", []int{1, 216, 194, 159, 111, 199, 94, 95, 113, 157, 193}, polynomial{terms: []alphaTerm{{alphaExp: 0, xExp: 10}, {alphaExp: 251, xExp: 9}, {alphaExp: 67, xExp: 8}, {alphaExp: 46, xExp: 7}, {alphaExp: 61, xExp: 6}, {alphaExp: 118, xExp: 5}, {alphaExp: 70, xExp: 4}, {alphaExp: 64, xExp: 3}, {alphaExp: 94, xExp: 2}, {alphaExp: 32, xExp: 1}, {alphaExp: 45, xExp: 0}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testPoly := NewPolyFromCoeffList(tt.coefficients)
			for i, value := range tt.expected.terms {
				if testPoly.terms[i].alphaExp != value.alphaExp || testPoly.terms[i].xExp != value.xExp {
					t.Errorf("%s NewPolyFromCoeffs(); term [%d]  %d != %d", tt.name, i+1, testPoly.terms[i], tt.expected.terms[i])
				}
			}
		})
	}
}

func TestGetErrorCodeCoeffs(t *testing.T) {
	tests := []struct {
		name          string
		codewords     int
		messageCoeffs []int
		expected      []int
	}{
		{"Hello World Error codes", 10, []int{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236, 17, 236, 17}, []int{196, 35, 39, 119, 235, 215, 231, 226, 93, 23}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			genPoly := generatePolynomial(tt.codewords)
			messagePoly := NewPolyFromCoeffList(tt.messageCoeffs)

			errorCodes := getErrorCodeCoefficients(tt.codewords, &messagePoly, &genPoly)
			t.Log(errorCodes)
			for i := range errorCodes {
				if errorCodes[i] != tt.expected[i] {
					t.Errorf("%s TestGetErrorCodes(); term [%d]  %d != %d", tt.name, i+1, errorCodes[i], tt.expected[i])
				}
			}
		})
	}
}
