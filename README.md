# Destination-Decomposed Kirchhoff–Kron Solver for Multi-Commodity Network Flow

A self-contained, zero-dependency Go implementation of **Destination-Decomposed Quadratic Kirchhoff–Kron Optimization** for solving multi-commodity Wardrop/Beckmann network equilibria on general graphs with cycles, benchmarked under strictly symmetric single-thread CPU conditions against **Classical Frank–Wolfe (FW)** and **Conjugate Frank–Wolfe (CFW)** on the canonical **24-node, 76-link, 552-OD-pair Sioux Falls network**.

---

## 1. Breaking the Single-Commodity & DAG Barriers

Classical electrical analogies for network flows face two structural bottlenecks:

1. **Commodity mixing:** A single scalar nodal potential $`U`$ cannot route multiple Origin–Destination (OD) pairs simultaneously without mixing commodities across different destinations.
2. **Directed cycles:** Real transportation and backbone networks contain two-way links and directed cycles, where global acyclic potential orderings do not exist.

We resolve both bottlenecks simultaneously without storing or enumerating paths ( $`\mathcal{O}(|\mathcal{V}||\mathcal{E}|)`$ memory):

* **Destination-Based Kirchhoff Decomposition ( $`U^{(d)}`$ ):** All OD pairs sharing destination $`d \in \mathcal{V}`$ are grouped into a single grounded Kirchhoff circuit ( $`U_d^{(d)} = 0`$ ), reducing $`552`$ OD commodities to $`24`$ independent sparse nodal Laplacians coupled solely through total link flows $`f_i = \sum_{d} f_i^{(d)}`$.
* **Implicit Bush Extraction via Diode Filtering:** On each destination circuit $`d`$, enforcing the diode KKT condition ( $`U_u^{(d)} - U_v^{(d)} > 0`$ ) automatically prunes opposing arcs and extracts a directed acyclic bush toward $`d`$ on every linear solve—without maintaining dynamic path trees.

---

## 2. Physics-Informed Curvature Preconditioning ( $`\gamma_{\mathrm{opt}} = 1/p`$ )

Under standard Bureau of Public Roads (BPR) link latency functions $`t_i(f_i) = t_{0,i}\big(1 + 0.15(f_i/C_i)^4\big)`$ (integral Beckmann objective $`D(f) = \sum_{i=1}^{m} \int_0^{f_i} t_i(x)\,dx`$ of barrier order $`p = 5`$), first-order methods suffer from severe zigzagging near congestion walls.

Let $`F^{(d)} = \sum_{o \neq d} \mathrm{OD}_{o,d}`$ denote the total trip demand destined for node $`d`$, and let $`t_{\mathrm{ref}} = \min_j t_j(f_j)`$ be the minimum current link latency across the network. Using the adaptive quadratic multiplicative conductance law ( $`k = 2`$ ) with dimensionless arc multipliers $`\lambda_i^{(d)}`$:

$$G_i^{(d)} = \frac{F^{(d)}}{\lambda_i^{(d)} t_i(f_i)}, \qquad \lambda_i^{(d)} = \frac{F^{(d)}}{f_i^{(d)}} \left(\frac{t_i(f_i)}{t_{\mathrm{ref}}}\right)^{\gamma}$$

Setting the curvature-matching exponent to $`\gamma_{\mathrm{opt}} = \frac{1}{p} = \frac{1}{5} = 0.2`$ tunes the effective arc resistance $`R_i \propto t_i(f_i)^{1 + 1/p} \sim D^{(2)}(f_i) f_i`$ to match the second-order curvature of the BPR barrier. **This turns the linear Kirchhoff Laplacian into a built-in diagonal Newton-like preconditioner without computing Hessian matrices**, while decaying $`\gamma \to 0`$ drives $`\lambda_i^{(d)} \to F^{(d)} / f_i^{(d)}`$, making regularization vanish smoothly into the exact unregularized Wardrop equilibrium.

---

## 3. Sioux Falls Symmetric Single-Thread Benchmark (24 Nodes, 76 Links, 552 OD Pairs)

All three algorithms are implemented in pure standard Go without external libraries and evaluated under **strictly symmetric single-thread CPU conditions** (identical initialization, identical exact line search, and per-iteration relative gap checks) on the full Sioux Falls network with BPR delay functions ($`p = 5`$, ~360,600 total trips):

### Method 1: Single-Thread Sparse Kron–Kirchhoff (24-Dest PCG + Warm Start, $`\gamma_{\mathrm{opt}} = 1/p = 0.2`$)

| Target Relative Gap | Iterations | Single-Thread Time (ms) | Beckmann Objective $`D(f)`$ |
| :--- | :---: | :---: | :---: |
| **`1.0e-02`** | **21** | `6.027` | `4316866.1039` |
| **`1.0e-03`** | **109** | `30.700` | `4287883.1249` |
| **`1.0e-04`** | **347** | `96.300` | `4287292.2786` |
| **`1.0e-05`** | **871** | **`234.413`** | **`4287094.1514`** |

### Method 2: Single-Thread Classical Frank–Wolfe (FW, 1956)

| Target Relative Gap | Iterations | Single-Thread Time (ms) | Beckmann Objective $`D(f)`$ |
| :--- | :---: | :---: | :---: |
| **`1.0e-02`** | 29 | `1.152` | `4324394.2455` |
| **`1.0e-03`** | 138 | `4.054` | `4291430.9406` |
| **`1.0e-04`** | 1062 | `29.236` | `4287574.1400` |
| **`1.0e-05`** | 10047 | `266.291` | `4287144.2156` |

### Method 3: Single-Thread Conjugate Frank–Wolfe (CFW, Mitradjieva–Lindberg)

| Target Relative Gap | Iterations | Single-Thread Time (ms) | Beckmann Objective $`D(f)`$ |
| :--- | :---: | :---: | :---: |
| **`1.0e-02`** | 29 | `1.140` | `4324394.2455` |
| **`1.0e-03`** | 137 | `4.336` | `4291532.1198` |
| **`1.0e-04`** | 1074 | `30.151` | `4287572.5981` |
| **`1.0e-05`** | 9917 | `263.019` | `4287144.5129` |

### Key Takeaways

1. **11.5× Iteration Reduction & Faster Single-Thread Runtime at High Accuracy (`1.0e-05`):** Whereas first-order FW and CFW stall in sublinear zigzagging (`10,047` and `9,917` iterations, `263–266 ms`), curvature preconditioning ( $`\gamma_{\mathrm{opt}} = 1/p = 0.2`$ ) reaches `1.0e-05` in **871 iterations (`234.413 ms`)** even on a single CPU thread.
2. **Strictly Deeper Objective Minimization:** Across every gap threshold, destination-decomposed Kirchhoff solves attain a strictly lower Beckmann objective (`4,287,094.15` vs. `4,287,144.22`).
3. **Zero Path Storage & Natural Parallelism:** Requires only $`\mathcal{O}(|\mathcal{V}||\mathcal{E}|)`$ memory with no dynamic path trees, and the 24 destination Laplacians are embarrassingly parallel across CPU cores.

---

## 4. Quick Start

```bash
git clone https://github.com/szolotarev82/destination-kirchhoff-mcf.git
cd destination-kirchhoff-mcf
go run main.go
```
