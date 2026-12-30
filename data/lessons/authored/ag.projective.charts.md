# Affine charts of projective space

Affine charts decompose projective space into patches that look like ordinary affine space. On overlaps the patches are glued by rational transition functions, and these transition functions encode all global information about the projective space. The chart decomposition is the basic tool for turning a homogeneous problem into affine equations that can be analyzed one coordinate at a time.

## Definitions and hypotheses

On $\mathbb{P}^n_k$ the standard chart $U_i=\{ [x_0:\dots:x_n] : x_i\neq 0\}$ is identified with $\mathbb{A}^n_k$ by the coordinates
$$t_j^{(i)}=\frac{x_j}{x_i}\quad(j\neq i).$$
**Definition.** On the overlap $U_i\cap U_j$ one has $t_j^{(i)}=x_j/x_i\neq0$ and the transition from chart $i$ to chart $j$ is
$$t_k^{(j)}=\frac{x_k}{x_j}=\frac{x_k/x_i}{x_j/x_i}=\frac{t_k^{(i)}}{t_j^{(i)}},\qquad t_i^{(j)}=\frac{1}{t_j^{(i)}}.$$
This is a rational map regular on the principal open set $t_j^{(i)}\neq0$, and the transition functions satisfy the cocycle identity on triple overlaps. Geometrically each projective variety is analyzed by intersecting it with these charts and passing to the affine defining equations obtained by setting $x_i=1$.

## Theorem and proof

**Theorem.** The standard charts $U_0,\dots,U_n$ form an affine open cover of $\mathbb{P}^n_k$, and for each $i$ the map $\varphi_i:U_i\to\mathbb{A}^n_k$ above is an isomorphism of algebraic varieties. On the overlap $U_i\cap U_j$ the transition map is an isomorphism between principal open subsets of $\mathbb{A}^n_k$.

**Proof sketch.** A point $[x]$ has at least one nonzero coordinate, so it belongs to at least one $U_i$, which gives the covering. The inverse of $\varphi_i$ sends $(t_j)_{j\neq i}$ to $[t_0:\dots:1:\dots:t_n]$ with 1 inserted in position $i$; composing in either order returns the original coordinates because rescaling by $x_i$ normalizes that position to 1. For the overlap, fixing $x_i\neq0$ and $x_j\neq0$ corresponds under $\varphi_i$ to $t_j^{(i)}\neq0$, so the transition formula is a quotient of regular functions with nonzero denominator on that principal open set. This derivation shows that projective space is locally affine and that denominators record the points at infinity.

## Worked example and failure modes

**Worked example.** Take $\mathbb{P}^1_{\mathbb{F}_5}$ with homogeneous coordinates $[x_0:x_1]$. The chart $U_0$ has coordinate $t=x_1/x_0$ and five points $t\in\mathbb{F}_5$. The chart $U_1$ has coordinate $s=x_0/x_1$ and five points $s\in\mathbb{F}_5$. Their overlap is $U_0\cap U_1$ where $t\neq0$ and $s=1/t$, which has the four points $t\in\mathbb{F}_5^\times$. The union has $5+5-4=6$ points, matching $|\mathbb{P}^1(\mathbb{F}_5)|=5+1=6$. The missing point from $U_0$ is the point at infinity $[0:1]$, where $t$ has a pole in the transition to $s$.

**Counterexample.** A single affine chart never covers all of projective space. On $\mathbb{P}^1$ the point $[0:1]$ lies in $U_1$ but not in $U_0$. Any polynomial in the coordinate $t=x_1/x_0$ is not a globally regular function on $\mathbb{P}^1$ unless it is constant, because it cannot extend regularly across the pole at $[0:1]$. This shows that $\mathbb{P}^1$ is not affine.

**Common mistake.** Students often substitute $x_i=1$ in a homogeneous equation and forget that points with $x_i=0$ are omitted from that chart. For example the equation $x_0x_1=0$ in $\mathbb{P}^1$ cuts out two points $[1:0]$ and $[0:1]$, whereas setting $x_0=1$ gives $x_1=0$ and sees only the first point. One must examine all charts to recover the full projective intersection.

## Related concepts

This lesson builds on projective space. It prepares projective varieties, homogenization and intersection counts such as Bezout's theorem that require checking points at infinity.
