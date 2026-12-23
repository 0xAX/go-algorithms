package numerical

import "testing"

// TestGcd tests gcd
func TestGcd(t *testing.T) {

	if GCD(100, 200) != 100 {
		t.Error("[Error] GCD(100, 200) is wrong")
	}

	if GCD(4, 2) != 2 {
		t.Error("[Error] GCD(4,2) is wrong")
	}

	if GCD(6, 3) != 3 {
		t.Error("[Error] GCD(6,3) is wrong")
	}

	// compare with the Euclidean algorithm
	for x := uint(0); x <= 100; x++ {
		for y := uint(0); y <= 100; y++ {
			a, b := x, y
			for b != 0 {
				a, b = b, a%b
			}

			if got := GCD(x, y); got != a {
				t.Errorf("[Error] GCD(%d, %d) = %d, want %d", x, y, got, a)
			}
		}
	}
}
