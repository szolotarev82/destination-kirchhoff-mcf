package main

import (
	"fmt"
	"math"
	"time"
)

// Link represents a directed arc in the Sioux Falls transportation network.
type Link struct {
	From int
	To   int
	Cap  float64 // Capacity (veh/h)
	T0   float64 // Free-flow travel time (min)
	B    float64 // BPR parameter (0.15)
	Pow  float64 // BPR power (4.0 -> integral barrier order p = 5)
}

// BuildSiouxFallsNetwork returns the exact canonical 24-node, 76-link Sioux Falls network.
func BuildSiouxFallsNetwork() (int, []Link) {
	raw := [][5]float64{
		{1, 2, 25900.2, 6, 0.15}, {1, 3, 23403.5, 4, 0.15},
		{2, 1, 25900.2, 6, 0.15}, {2, 6, 4958.2, 5, 0.15},
		{3, 1, 23403.5, 4, 0.15}, {3, 4, 17110.5, 4, 0.15}, {3, 12, 23403.5, 4, 0.15},
		{4, 3, 17110.5, 4, 0.15}, {4, 5, 17782.8, 2, 0.15}, {4, 11, 4908.8, 6, 0.15},
		{5, 4, 17782.8, 2, 0.15}, {5, 6, 4948.0, 4, 0.15}, {5, 9, 10000.0, 5, 0.15},
		{6, 2, 4958.2, 5, 0.15}, {6, 5, 4948.0, 4, 0.15}, {6, 8, 4898.6, 2, 0.15},
		{7, 8, 7841.8, 3, 0.15}, {7, 18, 23403.5, 2, 0.15},
		{8, 6, 4898.6, 2, 0.15}, {8, 7, 7841.8, 3, 0.15}, {8, 9, 5050.2, 10, 0.15}, {8, 16, 5045.8, 5, 0.15},
		{9, 5, 10000.0, 5, 0.15}, {9, 8, 5050.2, 10, 0.15}, {9, 10, 13915.8, 3, 0.15},
		{10, 9, 13915.8, 3, 0.15}, {10, 11, 10000.0, 5, 0.15}, {10, 15, 13512.0, 6, 0.15}, {10, 16, 4854.9, 8, 0.15}, {10, 17, 4993.5, 5, 0.15},
		{11, 4, 4908.8, 6, 0.15}, {11, 10, 10000.0, 5, 0.15}, {11, 12, 4908.8, 6, 0.15}, {11, 14, 4876.5, 4, 0.15},
		{12, 3, 23403.5, 4, 0.15}, {12, 11, 4908.8, 6, 0.15}, {12, 13, 25900.2, 3, 0.15},
		{13, 12, 25900.2, 3, 0.15}, {13, 24, 5091.3, 4, 0.15},
		{14, 11, 4876.5, 4, 0.15}, {14, 15, 5127.5, 5, 0.15}, {14, 23, 4924.8, 4, 0.15},
		{15, 10, 13512.0, 6, 0.15}, {15, 14, 5127.5, 5, 0.15}, {15, 19, 14564.8, 3, 0.15}, {15, 22, 9599.2, 3, 0.15},
		{16, 8, 5045.8, 5, 0.15}, {16, 10, 4854.9, 8, 0.15}, {16, 17, 5229.9, 2, 0.15}, {16, 18, 19679.9, 3, 0.15},
		{17, 10, 4993.5, 5, 0.15}, {17, 16, 5229.9, 2, 0.15}, {17, 19, 4824.0, 2, 0.15},
		{18, 7, 23403.5, 2, 0.15}, {18, 16, 19679.9, 3, 0.15}, {18, 20, 23403.5, 4, 0.15},
		{19, 15, 14564.8, 3, 0.15}, {19, 17, 4824.0, 2, 0.15}, {19, 20, 5002.6, 4, 0.15},
		{20, 18, 23403.5, 4, 0.15}, {20, 19, 5002.6, 4, 0.15}, {20, 21, 5059.9, 6, 0.15}, {20, 22, 5075.7, 5, 0.15},
		{21, 20, 5059.9, 6, 0.15}, {21, 22, 5229.9, 2, 0.15}, {21, 24, 4885.4, 3, 0.15},
		{22, 15, 9599.2, 3, 0.15}, {22, 20, 5075.7, 5, 0.15}, {22, 21, 5229.9, 2, 0.15}, {22, 23, 5000.0, 4, 0.15},
		{23, 14, 4924.8, 4, 0.15}, {23, 22, 5000.0, 4, 0.15}, {23, 24, 5078.5, 2, 0.15},
		{24, 13, 5091.3, 4, 0.15}, {24, 21, 4885.4, 3, 0.15}, {24, 23, 5078.5, 2, 0.15},
	}

	links := make([]Link, len(raw))
	for i, r := range raw {
		links[i] = Link{
			From: int(r[0]) - 1,
			To:   int(r[1]) - 1,
			Cap:  r[2],
			T0:   r[3],
			B:    r[4],
			Pow:  4.0,
		}
	}
	return 24, links
}

// BuildSiouxFallsOD returns the canonical 24x24 Origin-Destination trip matrix (552 OD pairs, ~360,600 trips).
func BuildSiouxFallsOD() [][]float64 {
	return [][]float64{
		{0, 100, 100, 500, 200, 300, 500, 800, 500, 1300, 500, 200, 500, 300, 500, 500, 400, 100, 300, 300, 100, 400, 300, 100},
		{100, 0, 100, 200, 100, 400, 200, 400, 200, 600, 200, 100, 300, 100, 100, 400, 200, 0, 100, 100, 0, 100, 0, 0},
		{100, 100, 0, 200, 100, 300, 100, 200, 100, 300, 300, 200, 100, 100, 100, 200, 100, 0, 0, 0, 0, 100, 100, 0},
		{500, 200, 200, 0, 500, 400, 400, 700, 700, 1200, 1400, 600, 600, 500, 500, 800, 500, 100, 200, 300, 200, 400, 500, 200},
		{200, 100, 100, 500, 0, 200, 200, 500, 800, 1000, 500, 200, 200, 100, 200, 500, 200, 0, 100, 100, 100, 200, 100, 0},
		{300, 400, 300, 400, 200, 0, 400, 800, 400, 800, 400, 200, 200, 100, 200, 900, 500, 100, 200, 300, 100, 200, 100, 100},
		{500, 200, 100, 400, 200, 400, 0, 1000, 600, 1900, 500, 700, 400, 200, 500, 1400, 1000, 200, 400, 500, 200, 500, 200, 100},
		{800, 400, 200, 700, 500, 800, 1000, 0, 800, 1600, 800, 600, 600, 400, 600, 2200, 1400, 300, 700, 900, 400, 500, 300, 200},
		{500, 200, 100, 700, 800, 400, 600, 800, 0, 2800, 1400, 600, 600, 600, 900, 1400, 900, 200, 400, 600, 300, 700, 500, 200},
		{1300, 600, 300, 1200, 1000, 800, 1900, 1600, 2800, 0, 4000, 2000, 1900, 2100, 4000, 4400, 3900, 700, 1800, 2500, 1200, 2600, 1800, 800},
		{500, 200, 300, 1400, 500, 400, 500, 800, 1400, 4000, 0, 1400, 1000, 1600, 1400, 1400, 1000, 100, 400, 600, 400, 1100, 1300, 600},
		{200, 100, 200, 600, 200, 200, 700, 600, 600, 2000, 1400, 0, 1300, 700, 700, 700, 600, 200, 300, 400, 300, 700, 700, 500},
		{500, 300, 100, 600, 200, 200, 400, 600, 600, 1900, 1000, 1300, 0, 600, 700, 600, 500, 100, 300, 600, 600, 1300, 800, 800},
		{300, 100, 100, 500, 100, 100, 200, 400, 600, 2100, 1600, 700, 600, 0, 1300, 700, 700, 100, 300, 500, 400, 1200, 1100, 400},
		{500, 100, 100, 500, 200, 200, 500, 600, 900, 4000, 1400, 700, 700, 1300, 0, 1200, 1500, 200, 800, 1100, 800, 2600, 1000, 400},
		{500, 400, 200, 800, 500, 900, 1400, 2200, 1400, 4400, 1400, 700, 600, 700, 1200, 0, 2800, 500, 1300, 1600, 600, 1200, 500, 300},
		{400, 200, 100, 500, 200, 500, 1000, 1400, 900, 3900, 1000, 600, 500, 700, 1500, 2800, 0, 600, 1700, 1700, 600, 1700, 600, 300},
		{100, 0, 0, 100, 0, 100, 200, 300, 200, 700, 100, 200, 100, 100, 200, 500, 600, 0, 300, 400, 100, 300, 100, 0},
		{300, 100, 0, 200, 100, 200, 400, 700, 400, 1800, 400, 300, 300, 300, 800, 1300, 1700, 300, 0, 1200, 400, 1200, 300, 100},
		{300, 100, 0, 300, 100, 300, 500, 900, 600, 2500, 600, 400, 600, 500, 1100, 1600, 1700, 400, 1200, 0, 1200, 2400, 700, 400},
		{100, 0, 0, 200, 100, 100, 200, 400, 300, 1200, 400, 300, 600, 400, 800, 600, 600, 100, 400, 1200, 0, 1800, 700, 500},
		{400, 100, 100, 400, 200, 200, 500, 500, 700, 2600, 1100, 700, 1300, 1200, 2600, 1200, 1700, 300, 1200, 2400, 1800, 0, 2100, 1100},
		{300, 0, 100, 500, 100, 100, 200, 300, 500, 1800, 1300, 700, 800, 1100, 1000, 500, 600, 100, 300, 700, 700, 2100, 0, 700},
		{100, 0, 0, 200, 0, 100, 100, 200, 200, 800, 600, 500, 800, 400, 400, 300, 300, 0, 100, 400, 500, 1100, 700, 0},
	}
}

func bprCost(l Link, f float64) float64 {
	r := f / l.Cap
	r2 := r * r
	return l.T0 * (1.0 + l.B*r2*r2)
}

func beckmannObjective(links []Link, flows []float64) float64 {
	sum := 0.0
	for i, l := range links {
		f := flows[i]
		r := f / l.Cap
		r2 := r * r
		sum += l.T0 * f * (1.0 + (l.B/5.0)*r2*r2)
	}
	return sum
}

func allOrNothing(n int, links []Link, od [][]float64, costs []float64) []float64 {
	y := make([]float64, len(links))
	type edgeRef struct{ to, idx int }
	adj := make([][]edgeRef, n)
	for i, l := range links {
		adj[l.From] = append(adj[l.From], edgeRef{to: l.To, idx: i})
	}

	for orig := 0; orig < n; orig++ {
		dist := make([]float64, n)
		parentEdge := make([]int, n)
		visited := make([]bool, n)
		for v := 0; v < n; v++ {
			dist[v] = math.Inf(1)
			parentEdge[v] = -1
		}
		dist[orig] = 0.0

		for step := 0; step < n; step++ {
			u := -1
			best := math.Inf(1)
			for v := 0; v < n; v++ {
				if !visited[v] && dist[v] < best {
					best = dist[v]
					u = v
				}
			}
			if u == -1 {
				break
			}
			visited[u] = true
			for _, er := range adj[u] {
				nd := dist[u] + costs[er.idx]
				if nd < dist[er.to] {
					dist[er.to] = nd
					parentEdge[er.to] = er.idx
				}
			}
		}

		for dest := 0; dest < n; dest++ {
			dem := od[orig][dest]
			if orig == dest || dem <= 0 {
				continue
			}
			curr := dest
			for curr != orig {
				eIdx := parentEdge[curr]
				if eIdx == -1 {
					break
				}
				y[eIdx] += dem
				curr = links[eIdx].From
			}
		}
	}
	return y
}

func computeRelGap(links []Link, f, yAON, costs []float64) float64 {
	num := 0.0
	den := 0.0
	for i := range links {
		num += costs[i] * (f[i] - yAON[i])
		den += costs[i] * f[i]
	}
	if den <= 0 {
		return 0.0
	}
	return math.Max(0.0, num/den)
}

func lineSearchBeckmann(links []Link, f, d []float64) float64 {
	lo, hi := 0.0, 1.0
	fTry := make([]float64, len(links))
	for iter := 0; iter < 35; iter++ {
		mid := 0.5 * (lo + hi)
		grad := 0.0
		for i, l := range links {
			fTry[i] = f[i] + mid*(d[i]-f[i])
			grad += bprCost(l, fTry[i]) * (d[i] - f[i])
		}
		if grad < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

func solvePCGLaplacian(
	n int, links []Link, active []bool, cond []float64,
	grounded int, rhsFull []float64, pots []float64,
	diag, r, z, p, Ap []float64,
) {
	for v := 0; v < n; v++ {
		diag[v] = 0.0
		Ap[v] = 0.0
	}
	pots[grounded] = 0.0

	for i, l := range links {
		if !active[i] {
			continue
		}
		gi := cond[i]
		u, v := l.From, l.To
		diag[u] += gi
		diag[v] += gi
		drop := pots[u] - pots[v]
		Ap[u] += gi * drop
		Ap[v] -= gi * drop
	}

	rzOld := 0.0
	for v := 0; v < n; v++ {
		if v == grounded || diag[v] <= 1e-18 {
			r[v] = 0.0
			z[v] = 0.0
			p[v] = 0.0
			continue
		}
		rv := rhsFull[v] - Ap[v]
		r[v] = rv
		zv := rv / diag[v]
		z[v] = zv
		p[v] = zv
		rzOld += rv * zv
	}

	if rzOld <= 1e-22 {
		return
	}

	for k := 0; k < 28; k++ {
		for v := 0; v < n; v++ {
			Ap[v] = 0.0
		}
		for i, l := range links {
			if !active[i] {
				continue
			}
			gi := cond[i]
			u, v := l.From, l.To
			drop := p[u] - p[v]
			Ap[u] += gi * drop
			Ap[v] -= gi * drop
		}
		Ap[grounded] = 0.0

		pAp := 0.0
		for v := 0; v < n; v++ {
			if v != grounded {
				pAp += p[v] * Ap[v]
			}
		}
		if pAp <= 1e-24 {
			break
		}

		alpha := rzOld / pAp
		rzNew := 0.0
		for v := 0; v < n; v++ {
			if v == grounded || diag[v] <= 1e-18 {
				continue
			}
			pots[v] += alpha * p[v]
			rv := r[v] - alpha*Ap[v]
			r[v] = rv
			zv := rv / diag[v]
			z[v] = zv
			rzNew += rv * zv
		}

		if rzNew <= 1e-22 {
			break
		}
		beta := rzNew / rzOld
		for v := 0; v < n; v++ {
			if v != grounded {
				p[v] = z[v] + beta*p[v]
			}
		}
		rzOld = rzNew
	}
}

// RunKirchhoffDestinationDecomposition runs strictly single-threaded with per-iteration gap checks
// to provide a 100% symmetric CPU comparison against FW and CFW.
func RunKirchhoffDestinationDecomposition(n int, links []Link, od [][]float64, targetGaps []float64) {
	m := len(links)
	costs := make([]float64, m)
	for i, l := range links {
		costs[i] = l.T0
	}
	fDest := make([][]float64, n)
	phiDest := make([][]float64, n)
	warmPots := make([][]float64, n)
	for d := 0; d < n; d++ {
		fDest[d] = make([]float64, m)
		phiDest[d] = make([]float64, m)
		warmPots[d] = make([]float64, n)
	}
	type edgeRef struct{ to, idx int }
	adj := make([][]edgeRef, n)
	for i, l := range links {
		adj[l.From] = append(adj[l.From], edgeRef{to: l.To, idx: i})
	}
	for orig := 0; orig < n; orig++ {
		dist := make([]float64, n)
		parent := make([]int, n)
		vis := make([]bool, n)
		for v := 0; v < n; v++ {
			dist[v] = math.Inf(1)
			parent[v] = -1
		}
		dist[orig] = 0
		for step := 0; step < n; step++ {
			u, best := -1, math.Inf(1)
			for v := 0; v < n; v++ {
				if !vis[v] && dist[v] < best {
					best, u = dist[v], v
				}
			}
			if u == -1 {
				break
			}
			vis[u] = true
			for _, er := range adj[u] {
				if dist[u]+costs[er.idx] < dist[er.to] {
					dist[er.to] = dist[u] + costs[er.idx]
					parent[er.to] = er.idx
				}
			}
		}
		for dest := 0; dest < n; dest++ {
			dem := od[orig][dest]
			if orig == dest || dem <= 0 {
				continue
			}
			curr := dest
			for curr != orig {
				eIdx := parent[curr]
				fDest[dest][eIdx] += dem
				curr = links[eIdx].From
			}
		}
	}
	fTotal := make([]float64, m)
	for d := 0; d < n; d++ {
		for i := 0; i < m; i++ {
			fTotal[i] += fDest[d][i]
		}
	}
	destRHS := make([][]float64, n)
	destTotal := make([]float64, n)
	for d := 0; d < n; d++ {
		destRHS[d] = make([]float64, n)
		for orig := 0; orig < n; orig++ {
			if orig != d {
				destRHS[d][orig] = od[orig][d]
				destTotal[d] += od[orig][d]
			}
		}
	}
	fmt.Println("\n[METHOD 1] Single-Thread Sparse Kron-Kirchhoff (24-Dest PCG + Warm Start, gamma_opt = 1/p = 0.2)")
	fmt.Println("------------------------------------------------------------------------------------------")
	fmt.Printf("%-14s | %-10s | %-14s | %-18s\n", "Target Gap", "Iters", "Time (ms)", "Beckmann Obj D(f)")
	fmt.Println("------------------------------------------------------------------------------------------")
	start := time.Now()
	nextIdx := 0
	phiTotal := make([]float64, m)
	invWBase := make([]float64, m)
	cond := make([]float64, m)
	active := make([]bool, m)
	diag := make([]float64, n)
	rVec := make([]float64, n)
	zVec := make([]float64, n)
	pVec := make([]float64, n)
	ApVec := make([]float64, n)
	for iter := 1; iter <= 1500 && nextIdx < len(targetGaps); iter++ {
		for i, l := range links {
			costs[i] = bprCost(l, fTotal[i])
		}
		// Evaluate Relative Gap on every iteration (identical to FW and CFW)
		yAON := allOrNothing(n, links, od, costs)
		gap := computeRelGap(links, fTotal, yAON, costs)
		for nextIdx < len(targetGaps) && gap <= targetGaps[nextIdx] {
			elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
			fmt.Printf("%-14.1e | %-10d | %-14.3f | %-18.4f\n",
				targetGaps[nextIdx], iter, elapsedMs, beckmannObjective(links, fTotal))
			nextIdx++
		}
		if nextIdx >= len(targetGaps) {
			break
		}
		gamma := 0.20 * math.Exp(-float64(iter)/60.0)
		cRef := costs[0]
		for _, c := range costs {
			if c < cRef {
				cRef = c
			}
		}
		for i := 0; i < m; i++ {
			invWBase[i] = 1.0 / (math.Pow(costs[i]/cRef, gamma) * costs[i])
			phiTotal[i] = 0.0
		}
		for d := 0; d < n; d++ {
			Fd := destTotal[d]
			if Fd <= 0 {
				continue
			}
			minFloor := 1e-6 * Fd / float64(m)
			fd := fDest[d]
			for i := 0; i < m; i++ {
				fi := fd[i]
				if fi < minFloor {
					fi = minFloor
				}
				cond[i] = fi * invWBase[i]
				active[i] = (links[i].From != d)
			}
			pots := warmPots[d]
			for pass := 0; pass < 6; pass++ {
				solvePCGLaplacian(n, links, active, cond, d, destRHS[d], pots,
					diag, rVec, zVec, pVec, ApVec)
				changed := false
				for i, l := range links {
					if active[i] && (pots[l.From]-pots[l.To] <= 1e-12) {
						active[i] = false
						changed = true
					}
				}
				if !changed {
					break
				}
			}
			phd := phiDest[d]
			for i, l := range links {
				if active[i] {
					fl := cond[i] * (pots[l.From] - pots[l.To])
					phd[i] = fl
					phiTotal[i] += fl
				} else {
					phd[i] = 0.0
				}
			}
		}
		alpha := lineSearchBeckmann(links, fTotal, phiTotal)
		for d := 0; d < n; d++ {
			fd := fDest[d]
			phd := phiDest[d]
			for i := 0; i < m; i++ {
				fd[i] += alpha * (phd[i] - fd[i])
			}
		}
		for i := 0; i < m; i++ {
			fTotal[i] += alpha * (phiTotal[i] - fTotal[i])
		}
	}
}
func RunFrankWolfe(n int, links []Link, od [][]float64, targetGaps []float64, conjugate bool) {
	m := len(links)
	costs := make([]float64, m)
	for i, l := range links {
		costs[i] = l.T0
	}
	f := allOrNothing(n, links, od, costs)
	dPrev := make([]float64, m)
	copy(dPrev, f)
	title := "[METHOD 2] Single-Thread Classical Frank-Wolfe (FW, 1956)"
	if conjugate {
		title = "[METHOD 3] Single-Thread Conjugate Frank-Wolfe (CFW, Mitradjieva-Lindberg)"
	}
	fmt.Println("\n" + title)
	fmt.Println("------------------------------------------------------------------------------------------")
	fmt.Printf("%-14s | %-10s | %-14s | %-18s\n", "Target Gap", "Iters", "Time (ms)", "Beckmann Obj D(f)")
	fmt.Println("------------------------------------------------------------------------------------------")
	start := time.Now()
	nextIdx := 0
	dir := make([]float64, m)
	for iter := 1; iter <= 12000 && nextIdx < len(targetGaps); iter++ {
		for i, l := range links {
			costs[i] = bprCost(l, f[i])
		}
		yAON := allOrNothing(n, links, od, costs)
		gap := computeRelGap(links, f, yAON, costs)
		for nextIdx < len(targetGaps) && gap <= targetGaps[nextIdx] {
			elapsedMs := float64(time.Since(start).Microseconds()) / 1000.0
			fmt.Printf("%-14.1e | %-10d | %-14.3f | %-18.4f\n",
				targetGaps[nextIdx], iter, elapsedMs, beckmannObjective(links, f))
			nextIdx++
		}
		if nextIdx >= len(targetGaps) {
			break
		}
		if !conjugate || iter == 1 {
			copy(dir, yAON)
		} else {
			num, den := 0.0, 0.0
			for i, l := range links {
				r := f[i] / l.Cap
				hess := l.T0 * l.B * 4.0 * r * r * r / l.Cap
				diffPrev := dPrev[i] - f[i]
				diffAON := yAON[i] - f[i]
				num += hess * diffPrev * diffAON
				den += hess * diffPrev * (diffPrev - diffAON)
			}
			beta := 0.0
			if math.Abs(den) > 1e-14 {
				beta = math.Max(0.0, math.Min(0.85, num/den))
			}
			for i := 0; i < m; i++ {
				dir[i] = beta*dPrev[i] + (1.0-beta)*yAON[i]
			}
		}
		alpha := lineSearchBeckmann(links, f, dir)
		for i := 0; i < m; i++ {
			f[i] += alpha * (dir[i] - f[i])
		}
		copy(dPrev, dir)
	}
}
func main() {
	fmt.Println("==========================================================================================")
	fmt.Println("  SIOUX FALLS SYMMETRIC SINGLE-THREAD BENCHMARK (24 NODES, 76 LINKS, 552 OD PAIRS, p = 5)")
	fmt.Println("==========================================================================================")
	n, links := BuildSiouxFallsNetwork()
	od := BuildSiouxFallsOD()
	targetGaps := []float64{1e-2, 1e-3, 1e-4, 1e-5}
	RunKirchhoffDestinationDecomposition(n, links, od, targetGaps)
	RunFrankWolfe(n, links, od, targetGaps, false)
	RunFrankWolfe(n, links, od, targetGaps, true)
	fmt.Println("==========================================================================================")
}
