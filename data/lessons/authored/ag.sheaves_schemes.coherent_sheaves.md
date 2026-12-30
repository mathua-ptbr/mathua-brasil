# Coherent sheaves

Coherent sheaves are the sheaves of modules that behave like finite-rank vector bundles locally and admit finite presentations by free modules. On an affine scheme the category of quasi-coherent sheaves is equivalent to modules over the coordinate ring, and coherence corresponds to finite presentation. Coherent sheaves include line bundles, ideal sheaves of closed subschemes and torsion sheaves, so they are the natural coefficients for algebraic geometry.

## Definitions and hypotheses

Let $(X,\mathcal{O}_X)$ be a scheme. A sheaf of $\mathcal{O}_X$-modules $\mathcal{F}$ is quasi-coherent if every point has an affine open neighborhood $U=\operatorname{Spec}A$ such that $\mathcal{F}|_U$ is isomorphic to the sheaf $\widetilde{M}$ associated with an $A$-module $M$. It is coherent if every point has such a neighborhood with $M$ a finitely presented $A$-module, and in addition the kernel of any map between coherent sheaves is coherent. When $A$ is Noetherian, an $A$-module is coherent precisely when it is finitely generated.

**Definition.** On an affine scheme $\operatorname{Spec}A$, the global sections functor $\mathcal{F}\mapsto\Gamma(X,\mathcal{F})$ gives an equivalence between quasi-coherent sheaves and $A$-modules, with inverse $M\mapsto\widetilde{M}$. A line bundle or invertible sheaf is a locally free sheaf of rank one, corresponding locally to free modules $A$ with transition functions, and $\mathcal{O}_X(D)$ is the line bundle associated with a Cartier divisor. The ideal sheaf $\mathcal{I}_Y\subset\mathcal{O}_X$ of a closed subscheme $Y\subset X$ is a coherent sheaf when the quotient structure sheaf is coherent.

## Theorem and proof

**Theorem.** Let $X$ be a scheme.
1. For an affine scheme $X=\operatorname{Spec}A$, the functor $\mathcal{F}\mapsto\Gamma(X,\mathcal{F})$ is an equivalence from quasi-coherent sheaves to $A$-modules, preserving kernels, cokernels and direct sums; under this equivalence coherent sheaves correspond to finitely presented $A$-modules when $A$ is Noetherian.
2. On a projective scheme $X$ over a field, coherent sheaves have finite-dimensional cohomology groups $H^i(X,\mathcal{F})$, and the Euler characteristic is additive in short exact sequences.
3. On $\mathbb{P}^1_k$, a coherent sheaf that is a direct sum of line bundles $\mathcal{O}(a)\oplus\mathcal{O}(b)$ has global sections of dimension $(a+1)_+ +(b+1)_+$ where $(n+1)_+=\max(n+1,0)$.
4. An ideal sheaf $\mathcal{I}_Y$ fits in the exact sequence $0\to\mathcal{I}_Y\to\mathcal{O}_X\to\mathcal{O}_Y\to0$.

**Proof sketch.** For affine $X$, the stalk of $\widetilde M$ at $\mathfrak{p}$ is $M_{\mathfrak{p}}$, and the sheaf properties follow by localizing modules over principal opens; the equivalence follows because morphisms of quasi-coherent sheaves are determined on global sections, with localization recovering local data. Finite presentation is local and detects exactness of module sequences. On projective space, cohomology of twisted line bundles is computed on standard affine charts via a finite Čech complex with homogeneous polynomials, giving $H^0(\mathbb{P}^1,\mathcal{O}(n))$ of dimension $n+1$ for $n\ge0$ and zero for $n<0$. Direct sums split cohomology additively. The ideal sequence is the sheaf version of the quotient map from the coordinate ring to the coordinate ring of the closed subscheme. This derivation explains why coherent sheaves on affine schemes are linear algebra and on projective schemes reduce to finite computations.

## Worked example and failure modes

**Worked example.** On the projective line $\mathbb{P}^1_k$ take the coherent sheaf $\mathcal{F}=\mathcal{O}(2)\oplus\mathcal{O}(-1)$. Its global sections come only from the first summand because $\mathcal{O}(-1)$ has no nonzero global sections. Since $h^0(\mathbb{P}^1,\mathcal{O}(2))=2+1=3$ and $h^0(\mathcal{O}(-1))=0$, we get $h^0(\mathbb{P}^1,\mathcal{F})=3+0=3$. In the generator family the two twists $a,b\ge0$ give dimension $a+b+2$, and the negative twist case vanishes for the negative summand.

**Counterexample.** The class of coherent sheaves is larger than the class of locally free sheaves. On $\mathbb{A}^1_k$ the skyscraper sheaf $k_0=i_{0*}k$ supported at the origin fits in the exact sequence
$$0\to\mathcal{O}_{\mathbb{A}^1}(-0)\to\mathcal{O}_{\mathbb{A}^1}\to i_{0*}k\to0,$$
and is coherent because it is a finite module $k[x]/(x)$ on the affine line. It is not locally free at the origin because its stalk $k[x]_{(x)}/(x)$ is killed by $x$ and is not a free module over the local ring. Thus coherence permits torsion sheaves and ideal sheaves, not only vector bundles.

**Common mistake.** A student may treat every coherent sheaf as a vector bundle and expect all localizations to be free. Coherent sheaves include torsion sheaves supported on closed subschemes and ideal sheaves of closed subvarieties, whose stalks have nonzero annihilator. Conversely an infinite direct sum of line bundles or a sheaf with infinitely generated sections fails coherence, so one must check finite generation or finite presentation locally.

## Related concepts

This lesson builds on schemes, sheaves and modules. It leads to sheaf cohomology, Serre duality, divisor line bundles and intersection theory with sheaf-theoretic coefficients.
