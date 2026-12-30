package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
)

type equation struct {
	coeffs map[string]*big.Rat
	rx     *big.Rat
	ry     *big.Rat
}

func cloneRat(r *big.Rat) *big.Rat {
	return new(big.Rat).Set(r)
}

func addScaled(dst, src map[string]*big.Rat, scale *big.Rat) {
	for k, v := range src {
		cur, ok := dst[k]
		if !ok {
			cur = new(big.Rat)
			dst[k] = cur
		}
		cur.Add(cur, new(big.Rat).Mul(v, scale))
		if cur.Sign() == 0 {
			delete(dst, k)
		}
	}
}

func parsePair(s string) (*big.Rat, *big.Rat, error) {
	parts := strings.Split(s, ",")
	x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, nil, err
	}
	y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, nil, err
	}
	return big.NewRat(int64(x), 1), big.NewRat(int64(y), 1), nil
}

func parseEquations(input string) ([]equation, error) {
	var eqs []equation
	for _, raw := range strings.Split(input, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		switch {
		case len(f) == 4 && f[1] == "is" && f[2] == "at":
			x, y, err := parsePair(f[3])
			if err != nil {
				return nil, err
			}
			eqs = append(eqs, equation{
				coeffs: map[string]*big.Rat{f[0]: big.NewRat(1, 1)},
				rx:     x,
				ry:     y,
			})
		case len(f) == 5 && f[1] == "is" && f[3] == "from":
			dx, dy, err := parsePair(f[2])
			if err != nil {
				return nil, err
			}
			eqs = append(eqs, equation{
				coeffs: map[string]*big.Rat{
					f[0]: big.NewRat(1, 1),
					f[4]: big.NewRat(-1, 1),
				},
				rx: dx,
				ry: dy,
			})
		case len(f) == 6 && f[1] == "is" && f[2] == "between" && f[4] == "and":
			eqs = append(eqs, equation{
				coeffs: map[string]*big.Rat{
					f[0]: big.NewRat(2, 1),
					f[3]: big.NewRat(-1, 1),
					f[5]: big.NewRat(-1, 1),
				},
				rx: big.NewRat(0, 1),
				ry: big.NewRat(0, 1),
			})
		default:
			return nil, fmt.Errorf("unrecognized rule: %q", line)
		}
	}
	return eqs, nil
}

func solveTarget(eqs []equation, target string) (*big.Rat, *big.Rat, bool) {
	pivots := make(map[string]equation)

	for _, eq := range eqs {
		cur := equation{
			coeffs: make(map[string]*big.Rat, len(eq.coeffs)),
			rx:     cloneRat(eq.rx),
			ry:     cloneRat(eq.ry),
		}
		for k, v := range eq.coeffs {
			if v.Sign() != 0 {
				cur.coeffs[k] = cloneRat(v)
			}
		}

		// Eliminate known pivot variables from the incoming equation.
		for pivVar, pivEq := range pivots {
			coeff, ok := cur.coeffs[pivVar]
			if !ok || coeff.Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Neg(coeff)
			addScaled(cur.coeffs, pivEq.coeffs, factor)
			cur.rx.Add(cur.rx, new(big.Rat).Mul(factor, pivEq.rx))
			cur.ry.Add(cur.ry, new(big.Rat).Mul(factor, pivEq.ry))
		}

		if len(cur.coeffs) == 0 {
			continue
		}

		// Prefer pivoting on non-target variables first so target is isolated if determined.
		pivVar := ""
		for k := range cur.coeffs {
			if k != target {
				pivVar = k
				break
			}
		}
		if pivVar == "" {
			pivVar = target
		}

		inv := new(big.Rat).Inv(cur.coeffs[pivVar])
		for _, v := range cur.coeffs {
			v.Mul(v, inv)
		}
		cur.rx.Mul(cur.rx, inv)
		cur.ry.Mul(cur.ry, inv)

		// Back-substitute this pivot out of existing rows (Gauss-Jordan).
		for k, existing := range pivots {
			coeff, ok := existing.coeffs[pivVar]
			if !ok || coeff.Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Neg(coeff)
			addScaled(existing.coeffs, cur.coeffs, factor)
			existing.rx.Add(existing.rx, new(big.Rat).Mul(factor, cur.rx))
			existing.ry.Add(existing.ry, new(big.Rat).Mul(factor, cur.ry))
			pivots[k] = existing
		}

		pivots[pivVar] = cur
	}

	row, ok := pivots[target]
	if !ok || len(row.coeffs) != 1 {
		return nil, nil, false
	}
	return row.rx, row.ry, true
}

func main() {
	data, err := os.ReadFile("day_7_input.txt")
	if err != nil {
		panic(err)
	}
	eqs, err := parseEquations(string(data))
	if err != nil {
		panic(err)
	}
	x, y, ok := solveTarget(eqs, "X")
	if !ok {
		fmt.Println("X is not uniquely determined")
		return
	}
	fmt.Printf("%s,%s\n", x.RatString(), y.RatString())
}
