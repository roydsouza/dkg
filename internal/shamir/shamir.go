package shamir

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// P is the prime for the field GF(P).
// We use the SECP256R1 prime: 2^256 - 2^224 + 2^192 + 2^96 - 1
var P *big.Int

func init() {
	P, _ = new(big.Int).SetString("115792089210356248762697446949407573530086143415290314195533631308867097853951", 10)
}

// Point represents a point (x, y) on the polynomial.
type Point struct {
	X *big.Int
	Y *big.Int
}

// Share splits a secret into n shares with a threshold of k.
// Returns n points (x, y) where x lies in [1, n].
func Share(secret *big.Int, k, n int64) ([]Point, error) {
	if k < 1 {
		return nil, fmt.Errorf("threshold k must be at least 1")
	}
	if k > n {
		return nil, fmt.Errorf("threshold k (%d) cannot be greater than total shares n (%d)", k, n)
	}
	if secret.Cmp(P) >= 0 {
		return nil, fmt.Errorf("secret is too large for the field")
	}

	// Coefficients of the polynomial f(x) = a0 + a1*x + ... + a(k-1)*x^(k-1)
	// a0 is the secret.
	coeffs := make([]*big.Int, k)
	coeffs[0] = new(big.Int).Set(secret)

	// Randomly choose remaining coefficients a1...a(k-1) from [0, P-1]
	for i := 1; i < int(k); i++ {
		r, err := rand.Int(rand.Reader, P)
		if err != nil {
			return nil, err
		}
		coeffs[i] = r
	}

	shares := make([]Point, n)
	for i := int64(0); i < n; i++ {
		// x coordinates are 1, 2, ..., n
		x := big.NewInt(i + 1)
		y := evaluatePolynomial(coeffs, x)
		shares[i] = Point{X: x, Y: y}
	}

	return shares, nil
}

// evaluatePolynomial calculates f(x) mod P for the polynomial defined by coeffs.
func evaluatePolynomial(coeffs []*big.Int, x *big.Int) *big.Int {
	// horner's method could be used, but straightforward sum is fine for small k
	// f(x) = sum(ai * x^i)
	sum := new(big.Int).SetInt64(0)

	for i, a := range coeffs {
		// term = a * x^i
		term := new(big.Int).Exp(x, big.NewInt(int64(i)), P)
		term.Mul(term, a)
		term.Mod(term, P)

		sum.Add(sum, term)
		sum.Mod(sum, P)
	}
	return sum
}

// Recover reconstructs the secret (f(0)) from the given shares using Lagrange Interpolation.
func Recover(shares []Point) (*big.Int, error) {
	// We need at least 1 point, mathematically k points.
	// The function trusts the caller to provide enough points.
	// f(0) = sum(yi * Li(0))
	// Li(0) = product( (0 - xj) / (xi - xj) ) for j != i
	//       = product( -xj / (xi - xj) )
	//       = product( xj / (xj - xi) )

	if len(shares) == 0 {
		return nil, fmt.Errorf("no shares provided")
	}

	secret := new(big.Int).SetInt64(0)

	for i, p_i := range shares {
		numerator := new(big.Int).SetInt64(1)
		denominator := new(big.Int).SetInt64(1)

		for j, p_j := range shares {
			if i == j {
				continue
			}

			// numerator *= xj
			numerator.Mul(numerator, p_j.X)
			numerator.Mod(numerator, P)

			// denominator *= (xj - xi)
			diff := new(big.Int).Sub(p_j.X, p_i.X)
			diff.Mod(diff, P) // Handle negative result correctly in modular arithmetic
			// In Go, big.Int Mod result sign matches operand.
			// We want positive representative in [0, P-1].
			if diff.Sign() < 0 {
				diff.Add(diff, P)
			}

			denominator.Mul(denominator, diff)
			denominator.Mod(denominator, P)
		}

		// lagrange_coeff = numerator * (denominator^-1)
		invDenom := new(big.Int).ModInverse(denominator, P)
		if invDenom == nil {
			return nil, fmt.Errorf("inverse of denominator failed (duplicate shares?)")
		}

		term := new(big.Int).Set(p_i.Y)
		term.Mul(term, numerator)
		term.Mod(term, P)
		term.Mul(term, invDenom)
		term.Mod(term, P)

		secret.Add(secret, term)
		secret.Mod(secret, P)
	}

	return secret, nil
}
