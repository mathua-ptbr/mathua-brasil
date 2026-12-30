# Affine algebraic sets

Affine algebraic geometry studies subsets of affine space cut out by polynomial equations. Passing from a system of equations to its common zero locus gives the variety, while passing back from a set of points to all polynomials vanishing on it gives an ideal. The order reversal between sets and ideals is the engine behind every correspondence in this domain, and the Noetherian hypothesis on polynomial rings makes vanishing sets rise from finitely many equations.

## Definitions and hypotheses

Let $k$ be a field and let $\mathbb{A}^n_k = k^n$ be affine $n$-space with coordinates $x_1,\dots,x_n$. For a subset $S \subset k[x_1,\dots,x_n]$, its common zero set is
$$V(S) = \{P \in k^n : f(P) = 0 \text{ for every } f \in S\}.$$
A subset $X \subset k^n$ is an affine algebraic set when $X = V(S)$ for some set of polynomials $S$. Equivalently, by the Hilbert basis theorem, one may take $S$ finite and form the ideal $I=(S)$ because $V(S)=V(I)$.

**Definition.** The affine algebraic sets of $\mathbb{A}^n_k$ are the sets $V(I)$ where $I \subset k[x_1,\dots,x_n]$ is an ideal. When $k$ is algebraically closed, a nonempty affine algebraic set is an affine variety if $I(X)=\{f : f(P)=0 \text{ for all } P\in X\}$ is a prime ideal.

The basic identities follow directly from evaluation at points. For ideals $I,J$ one has $V(IJ)=V(I\cap J)=V(I)\cup V(J)$ and $V(\sum_\alpha I_\alpha)=\bigcap_\alpha V(I_\alpha)$. Also $V(k[x])=V(1)=\emptyset$ and $V(0)=k^n$. These identities already indicate that arbitrary intersections and finite unions of affine algebraic sets remain affine algebraic sets.

## Theorem and proof

**Theorem.** Affine algebraic sets in $\mathbb{A}^n_k$ are exactly the closed sets of the Zariski topology: the empty set and $k^n$ are closed, finite unions of closed sets are closed and arbitrary intersections of closed sets are closed.

**Proof sketch.** The closure axioms are immediate from $V(I)\cup V(J)=V(I\cap J)$ and $\bigcap_\alpha V(I_\alpha)=V(\sum_\alpha I_\alpha)$. Conversely every closed set is by definition a set of the form $V(I)$ for an ideal $I$. The principal ideal theorem adds the finiteness content: in the polynomial ring $k[x_1,\dots,x_n]$ every ideal is finitely generated, so every affine algebraic set is cut out by finitely many polynomials. This derivation uses only the ring identities and the ascending chain condition on ideals.

For a point $P=(a_1,\dots,a_n)$ the evaluation map $\mathrm{ev}_P : k[x_1,\dots,x_n] \to k$, $f\mapsto f(P)$ is a ring homomorphism with kernel $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)$. Therefore every point is closed because $\{P\}=V(\mathfrak{m}_P)$. Over an algebraically closed field these are all the maximal ideals, a fact used later in the Nullstellensatz.

## Worked example and failure modes

**Worked example.** Take $X=V(xy-1)\subset \mathbb{A}^2_{\mathbb{F}_5}$. In the finite field with five elements, a point satisfies $xy=1$ exactly when $x\in\mathbb{F}_5^\times$ and $y=x^{-1}$. The four units 1,2,3,4 have inverses 1,3,2,4 respectively, so $X$ has 4 points: $(1,1),(2,3),(3,2),(4,4)$. Its ideal is $(xy-1)$ because $xy-1$ is irreducible in $\mathbb{F}_5[x,y]$.

**Counterexample.** Arbitrary unions of affine algebraic sets need not be algebraic. Over $\mathbb{C}$ the union $\bigcup_{n\in\mathbb{Z}}\{(n,0)\}$ is an infinite proper subset of $\mathbb{A}^1$, hence not closed in the cofinite Zariski topology, so it is not an affine algebraic set. Only finite unions preserve algebraicity.

**Common mistake.** A frequent misconception is that $V(I)=V(J)$ forces $I=J$. In $\mathbb{C}[x]$ the ideals $(x^2)$ and $(x)$ both have zero set $\{0\}$ but they are different ideals. The equality $I(V(I))=\sqrt{I}$ requires taking the radical, so equations and ideals encode a variety only after radical closure.

## Related concepts

This lesson builds on polynomial rings and topological spaces. It prepares the Zariski topology on affine space, coordinate rings of affine varieties, affine hypersurfaces and linear varieties and affine subspaces.
