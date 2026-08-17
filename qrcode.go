package main

import (
	"fmt"
	"iter"
)

var a [21][21]int
var reserved [21][21]bool

const (
	ecL = 1
	ecM = 0
	ecQ = 3
	ecH = 2
)

var masks = []func(int, int) bool{
	mask0,
	mask1,
	mask2,
	mask3,
	mask4,
	mask5,
	mask6,
	mask7,
}

func abs(distance int) int {
	if distance < 0 {
		return -distance
	}
	return distance
}

func mask0(i, j int) bool { //inverte num padrao de xadrez
	return (i+j)%2 == 0
}

func mask1(i, j int) bool { //inverte linhas pares
	return i%2 == 0
}

func mask2(i, j int) bool { //inverte colunas divisíveis por 3
	return j%3 == 0
}

func mask3(i, j int) bool { //inverte num padrao diagonal
	return (i+j)%3 == 0
}

func mask4(i, j int) bool {
	return (i/2+j/3)%2 == 0
}

func mask5(i, j int) bool {
	return ((i*j)%2)+((i*j)%3) == 0
}

func mask6(i, j int) bool {
	return (((i*j)%2)+((i*j)%3))%2 == 0
}

func mask7(i, j int) bool {
	return (((i+j)%2)+((i*j)%3))%2 == 0
}

func ruleN1() int {
	localScore := 0
	for i := 0; i < 21; i++ {
		currentvalue := a[i][0]
		count := 1
		for j := 1; j < 21; j++ {
			if currentvalue == a[i][j] {
				count++
			} else {
				if count >= 5 {
					localScore += 3 + (count - 5)
				}
				currentvalue = a[i][j]
				count = 1
			}
		}
		if count >= 5 {
			localScore += 3 + (count - 5)
		}
	}
	for j := 0; j < 21; j++ {
		currentvalue := a[0][j]
		count := 1
		for i := 1; i < 21; i++ {
			if currentvalue == a[i][j] {
				count++
			} else {
				if count >= 5 {
					localScore += 3 + (count - 5)
				}
				currentvalue = a[i][j]
				count = 1
			}
		}
		if count >= 5 {
			localScore += 3 + (count - 5)
		}
	}
	return localScore
}

func ruleN2() int {
	localScore := 0
	for i := 0; i < 20; i++ {
		for j := 0; j < 20; j++ {
			val := a[i][j]
			if val == a[i][j+1] && val == a[i+1][j] && val == a[i+1][j+1] {
				localScore += 3
			}
		}
	}
	return localScore
}

func matchesPattern(r, c int, horizontal bool) bool {
	pattern := [7]int{1, 0, 1, 1, 1, 0, 1}
	for k := 0; k < 7; k++ {
		var val int
		if horizontal {
			if c+k > 20 {
				return false
			}
			val = a[r][c+k]
		} else {
			if r+k > 20 {
				return false
			}
			val = a[r+k][c]
		}
		if val != pattern[k] {
			return false
		}
	}
	return true
}

func fourZeros(startRow, startCol int, horizontal bool) bool {
	if startRow < 0 || startCol < 0 {
		return false
	}
	if horizontal {
		if startCol+3 > 20 {
			return false
		}
		for j := 0; j < 4; j++ {
			if a[startRow][startCol+j] != 0 {
				return false
			}
		}
	} else {
		if startRow+3 > 20 {
			return false
		}
		for i := 0; i < 4; i++ {
			if a[startRow+i][startCol] != 0 {
				return false
			}
		}
	}
	return true
}

func ruleN3() int {
	localScore := 0
	for i := 0; i < 21; i++ {
		for j := 0; j < 21; j++ {
			if matchesPattern(i, j, false) {
				if fourZeros(i-4, j, false) {
					localScore += 40
				}
				if fourZeros(i+7, j, false) {
					localScore += 40
				}
			}
			if matchesPattern(i, j, true) {
				if fourZeros(i, j-4, true) {
					localScore += 40
				}
				if fourZeros(i, j+7, true) {
					localScore += 40
				}
			}
		}
	}
	return localScore
}

func ruleN4() int {
	localScore := 0
	count := 0
	for i := 0; i < 21; i++ {
		for j := 0; j < 21; j++ {
			if a[i][j] != 0 {
				count++
			}
		}
	}
	percentage := count * 100 / 441
	lastmultiple := percentage / 5 * 5
	nextmultiple := lastmultiple + 5
	distancel := abs(lastmultiple - 50)
	distancen := abs(nextmultiple - 50)

	if distancel > distancen {
		localScore += 10 * (distancen / 5)
	} else {
		localScore += 10 * (distancel / 5)
	}
	return localScore
}

func toSlice() {

}

func intToBinary(n int, bits int) string {
	binaryNum := ""
	for n > 0 {
		binaryNum = fmt.Sprintf("%d", n%2) + binaryNum
		n /= 2
	}
	for len(binaryNum) < bits {
		binaryNum = "0" + binaryNum
	}
	return binaryNum
}

func encodeHeader(data string) string {
	modeIndicator := "0100"
	characterCount := intToBinary(len(data), 8)
	return modeIndicator + characterCount
}

func encodeData(data string) string {
	var binaryData = ""
	for _, char := range data {
		binaryData += intToBinary(int(char), 8)
	}
	return binaryData
}

func encoder(data string) {
	encodedString := encodeHeader(data) + encodeData(data)

	var i = 0
	var j = 0

	//terminator: now goes to 128 bits (16 bytes)
	for len(encodedString) < 128 {
		if i >= 4 {
			break
		}
		encodedString = encodedString + "0"
		i++
	}

	//byte boundary
	for len(encodedString)%8 != 0 {
		encodedString = encodedString + "0"
	}

	//fill capacity (128 bits)
	for len(encodedString) < 128 {
		pad := []string{"11101100", "00010001"}
		encodedString = encodedString + pad[j%2]
		j++
	}

	//NEW: Reed-Solomon
	//message to []int

	message := make([]int, 16)
	for k := 0; k < 16; k++ {
		byteStr := encodedString[k*8 : (k+1)*8]
		val := 0
		for b := 0; b < 8; b++ {
			val = val*2 + int(byteStr[b]-'0')
		}
		message[k] = val
	}

	ecBytes := polynomialDivision(message, 10)

	for _, ecByte := range ecBytes {
		encodedString += intToBinary(int(ecByte), 8)
	}

	k := 0
	fmt.Println(a)
	for value := range qrZigzag(&a) {
		if k >= len(encodedString) {
			break
		}
		*value = int(encodedString[k] - '0')
		k++
	}
	fmt.Println(a)
}

func qrZigzag(matrix *[21][21]int) iter.Seq[*int] {
	return func(yield func(*int) bool) {
		size := len(matrix)
		col := size - 1
		goingUp := true
		for col >= 0 {
			if col == 6 {
				col--
			}
			if goingUp {
				for row := size - 1; row >= 0; row-- {
					if !reserved[row][col] {
						if !yield(&matrix[row][col]) {
							return
						}
					}
					if !reserved[row][col-1] {
						if !yield(&matrix[row][col-1]) {
							return
						}
					}
				}
			} else {
				for row := 0; row < size; row++ {
					if !reserved[row][col] {
						if !yield(&matrix[row][col]) {
							return
						}
					}
					if !reserved[row][col-1] {
						if !yield(&matrix[row][col-1]) {
							return
						}
					}
				}
			}
			col -= 2
			goingUp = !goingUp
		}
	}
}

func reserveFormatInfo(size int) {
	for j := 0; j <= 8; j++ {
		reserved[8][j] = true
	}
	for i := 0; i < 8; i++ {
		reserved[i][8] = true
	}
	for j := size - 8; j <= size-1; j++ {
		reserved[8][j] = true
	}
	for i := size - 7; i <= size-1; i++ {
		reserved[i][8] = true
	}
}

func formatInfoBCH(data int) int {
	shifted := data << 10
	for shifted >= (1 << 10) {
		highestIndex := 0
		for temp := shifted; temp > 1; temp >>= 1 {
			highestIndex++
		}
		poly := 0b10100110111 << (highestIndex - 10)
		shifted ^= poly
	}
	return (data << 10) | shifted
}

func WriteFormatInfo(ecLevel int, maskIndex int, size int) {
	data := (ecLevel << 3) | maskIndex
	formatBits := formatInfoBCH(data)
	formatBits ^= 0b101010000010010
	for i := 0; i < 15; i++ {
		bit := (formatBits >> i) & 1
		if i < 7 {
			if i == 6 {
				a[7][8] = bit
				a[8][size-i-1] = bit
				continue
			}
			a[i][8] = bit
			a[8][size-i-1] = bit
		} else {
			if i == 7 {
				a[8][8] = bit
				a[8][size-8] = bit
				continue
			}
			if i == 8 {
				a[8][7] = bit
				a[size-15+i][8] = bit
				continue
			}
			a[8][14-i] = bit
			a[size-15+i][8] = bit
		}
	}
}

func finderPattern(r, c int) {
	for i := 0; i < 7; i++ {
		for j := 0; j < 7; j++ {
			if (i == 0 || i == 6 || j == 0 || j == 6) || (i >= 2 && i <= 4 && j >= 2 && j <= 4) {
				a[r+i][c+j] = 1
			} else {
				a[r+i][c+j] = 0
			}
			reserved[r+i][c+j] = true
		}
	}
}

func timingPatterns() {
	for i := 8; i < 13; i++ {
		if i%2 == 0 {
			a[i][6] = 1
		} else {
			a[i][6] = 0
		}
		reserved[i][6] = true
	}
	for j := 8; j < 13; j++ {
		if j%2 == 0 {
			a[6][j] = 1
		} else {
			a[6][j] = 0
		}
		reserved[6][j] = true
	}
}

func darkModule(size int) {
	a[size-8][8] = 1
	reserved[size-8][8] = true
}

func drawSeparators(size int) {
	for i := 0; i < 8; i++ {
		a[i][7] = 0
		reserved[i][7] = true
	}
	for j := 0; j < 8; j++ {
		a[7][j] = 0
		reserved[7][j] = true
	}
	for j := size - 8; j < size; j++ {
		a[7][j] = 0
		reserved[7][j] = true
	}
	for i := 0; i < 8; i++ {
		a[i][size-8] = 0
		reserved[i][size-8] = true
	}
	for j := 0; j < 8; j++ {
		a[size-8][j] = 0
		reserved[size-8][j] = true
	}
	for i := size - 8; i < size; i++ {
		a[i][7] = 0
		reserved[i][7] = true
	}
}

func applyMask(mask func(i, j int) bool) {
	for i := 0; i < 21; i++ {
		for j := 0; j < 21; j++ {
			if mask(i, j) && !reserved[i][j] {
				a[i][j] = 1 - a[i][j]
				//fmt.Printf("mask applied at (%d, %d)\n", i, j)
			}
		}
	}
}

func calculateScore() int {
	s1 := ruleN1()
	s2 := ruleN2()
	s3 := ruleN3()
	s4 := ruleN4()

	fmt.Printf("Scores: N1:%d N2:%d N3:%d N4:%d\n", s1, s2, s3, s4)
	fmt.Printf("Total:%d\n", s1+s2+s3+s4)

	return s1 + s2 + s3 + s4
}

func drawMatrix() {
	fmt.Println()
	for i := -4; i < 25; i++ {
		for j := -4; j < 25; j++ {
			if i < 0 || i >= 21 || j < 0 || j >= 21 {
				// Fundo Branco Sólido (Borda)
				fmt.Print("\033[47m  \033[0m")
			} else if a[i][j] == 1 {
				// Fundo Preto Sólido (Módulo Escuro)
				fmt.Print("\033[40m  \033[0m")
			} else {
				// Fundo Branco Sólido (Módulo Claro)
				fmt.Print("\033[47m  \033[0m")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func main() {

	finderPattern(0, 0)
	finderPattern(0, 14)
	finderPattern(14, 0)
	drawSeparators(21)
	timingPatterns()
	darkModule(21)
	reserveFormatInfo(21)

	encoder("x.com")
	//zigzagPattern(21, encodedData)

	bestMask := 0
	bestScore := 100000000
	for index, maskFunc := range masks {
		//fmt.Printf("Applying mask %d\n", index)
		applyMask(maskFunc)

		score := calculateScore()
		if bestScore > score {
			bestMask = index
			bestScore = score
		}

		applyMask(maskFunc)
	}

	fmt.Printf("Best Mask: %d\nBest Score: %d\n", bestMask, bestScore)
	applyMask(masks[bestMask])

	WriteFormatInfo(ecM, bestMask, 21)

	drawMatrix()
}
