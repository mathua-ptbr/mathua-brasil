# Veronese embeddings

The Veronese embedding sends projective space into a larger projective space using all monomials of a fixed degree. It is a closed embedding that makes every hyperplane section correspond to a degree d hypersurface in the original space. The construction turns arbitrary degree d equations into linear equations in the new coordinates and is therefore a standard tool for reducing nonlinear projective problems to linear algebra on symmetric powers.

## Definitions and hypotheses

Let $k$ be a field and fix an integer $d\ge1$. Let $M_d$ be the set of monomials of degree $d$ in the variables $x_0,\dots,x_n$; its cardinality is
$$N_d=\binom{n+d}{d}.$$
The degree $d$ Veronese map is
$$\nu_d:\mathbb{P}^n_k\longrightarrow\mathbb{P}^{N_d-1}_k,\qquad [x_0:\dots:x_n]\longmapsto [m(x) : m\in M_d],$$
where each monomial of degree $d$ is evaluated at $x$ and the resulting list is taken in a fixed order.

**Definition.** All monomials of degree $d$ scale by $\lambda^d$ under $x\mapsto\lambda x$, so $\nu_d$ is well defined. The image is the degree $d$ Veronese variety. For $n=1$ the image is the rational normal curve of degree $d$ in $\mathbb{P}^d_k$.

## Theorem and proof

**Theorem.** The Veronese map $\nu_d:\mathbb{P}^n_k\to\mathbb{P}^{N_d-1}_k$ is a closed embedding. Its image has dimension $n$ and degree $d^n$. Every closed subvariety of $\mathbb{P}^n_k$ cut out by degree $d$ equations becomes a linear section of the Veronese variety, so $\nu_d$ identifies degree $d$ hypersurfaces in $\mathbb{P}^n_k$ with hyperplane sections of $\nu_d(\mathbb{P}^n_k)$.

**Proof sketch.** Choose the monomial $x_i^d$ to exhibit the inverse on the chart where $x_i\neq0$. If $x_i=1$, the coordinate $x_i^{d-1}x_j$ equals $x_j$, so the original projective coordinates are recovered rationally as ratios of Veronese coordinates. Thus $\nu_d$ is injective and its inverse is regular on each chart, which proves it is a closed embedding. A degree $d$ homogeneous polynomial is a linear combination of degree $d$ monomials, hence becomes a linear form in the target coordinates, which proves the linear-section statement. The degree computation uses the leading coefficient of the Hilbert polynomial of the image or the intersection number of $n$ general hyperplanes, each pulling back to a degree $d$ divisor; the product is $d^n$. This derivation shows how the Veronese map linearizes homogeneous equations of degree $d$.

## Worked example and failure modes

**Worked example.** For $n=1$ and $d=2$ the map is
$$\nu_2:\mathbb{P}^1_k\to\mathbb{P}^2_k,\qquad [s:t]\longmapsto [s^2:st:t^2].$$
Writing target coordinates $[x:y:z]$, the image satisfies $xz-y^2=0$, because $s^2t^2-(st)^2=0$. The conic is smooth and the map is an isomorphism from $\mathbb{P}^1$ onto it. Over $\mathbb{F}_2$ the source has three points $[1:0],[0:1],[1:1]$, mapping to $[1:0:0]$, $[0:0:1]$ and $[1:1:1]$, which are three points on the conic $xz=y^2$.

**Counterexample.** A map that uses only a proper subset of degree $d$ monomials need not be an embedding. For example over a field of characteristic not two the map $\mathbb{P}^1\to\mathbb{P}^1$ given by $[s:t]\mapsto[s^2:t^2]$ is well defined, has degree 2 and is not injective: $[1:1]$ and $[1:-1]$ map to the same point $[1:1]$. The full degree 2 Veronese map includes the monomial $st$, which separates these points. Thus taking all monomials of degree $d$ is essential for the embedding property.

**Common mistake.** Students frequently misstate the target dimension as the number of degree $d$ monomials rather than one less. The projective target has $\binom{n+d}{d}-1$ dimensions because the monomial list is homogeneous coordinates on a projective space. For $n=1$ and $d=2$ there are three monomials, so the target is $\mathbb{P}^2$ dimension two, not dimension three.

## Related concepts

This lesson builds on projective space, homogeneous coordinate rings and quadric geometry. It feeds symmetric powers, rational normal curves and linear systems on projective space.
