# Sheaf cohomology

Sheaf cohomology measures the failure of local lifting of global sections and provides the correct derived functors of the global sections functor. On affine schemes higher cohomology of quasi-coherent sheaves vanishes, while on projective space line bundles have explicitly computable cohomology dimensions governed by degree. For curves, sheaf cohomology reproduces Riemann-Roch and Serre duality in geometric language.

## Definitions and hypotheses

Let $X$ be a topological space and let $\mathcal{F}$ be a sheaf of abelian groups on $X$. Choose an injective resolution
$$0\to\mathcal{F}\to\mathcal{I}^0\to\mathcal{I}^1\to\mathcal{I}^2\to\dots$$
in the category of sheaves of abelian groups, and define
$$H^i(X,\mathcal{F})=\ker(d^i:\Gamma(X,\mathcal{I}^i)\to\Gamma(X,\mathcal{I}^{i+1}))/\operatorname{im}(d^{i-1})$$
for $i\ge0$, with $H^0(X,\mathcal{F})=\Gamma(X,\mathcal{F})$.

**Definition.** A sheaf $\mathcal{F}$ is acyclic for $\Gamma$ when $H^i(X,\mathcal{F})=0$ for all $i>0$; flasque sheaves and quasi-coherent sheaves on affine schemes are acyclic. For a short exact sequence of sheaves of abelian groups
$$0\to\mathcal{F}'\to\mathcal{F}\to\mathcal{F}''\to0,$$
there is a long exact sequence in cohomology:
$$0\to H^0(X,\mathcal{F}')\to H^0(X,\mathcal{F})\to H^0(X,\mathcal{F}'')\to H^1(X,\mathcal{F}')\to H^1(X,\mathcal{F})\to\dots$$
On a smooth projective curve, $H^1(C,\mathcal{O}_C(D))=H^0(C,\Omega^1_C\otimes\mathcal{O}_C(-D))^\vee$ by Serre duality.

## Theorem and proof

**Theorem.** Let $k$ be a field.
1. For an affine scheme $X=\operatorname{Spec}A$ and a quasi-coherent sheaf $\widetilde M$, $H^i(X,\widetilde M)=0$ for all $i>0$.
2. For a projective scheme $X$ over $k$ and a coherent sheaf $\mathcal{F}$, each $H^i(X,\mathcal{F})$ is a finite-dimensional $k$-vector space.
3. On $\mathbb{P}^1_k$ for a line bundle $\mathcal{O}(n)$:
$$h^0(\mathbb{P}^1,\mathcal{O}(n))=\begin{cases} n+1 & n\ge0,\\ 0 & n<0,\end{cases}$$
$$h^1(\mathbb{P}^1,\mathcal{O}(n))=\begin{cases} 0 & n\ge-1,\\ -n-1 & n\le-2,\end{cases}$$
and the Euler characteristic is $\chi(\mathcal{O}(n))=h^0-h^1=n+1$.
4. For a direct sum $\mathcal{O}(a)\oplus\mathcal{O}(b)$ cohomology splits additively and $h^0=a+b+2$ when $a,b\ge0$.

**Proof sketch.** Serre's theorem on affines shows that a quasi-coherent sheaf on an affine scheme admits a resolution by direct sums of sheaves associated with free modules, and the sections functor on such free sheaves is exact in the relevant sense, implying vanishing of higher cohomology. On $\mathbb{P}^1$, cover by the two standard affine charts $U_0,U_1$; their intersection is the principal open $D(t)\cong\mathbb{A}^1\setminus\{0\}$. The Čech complex is
$$0\to L(n)_{U_0}\oplus L(n)_{U_1}\to L(n)_{U_0\cap U_1}\to0,$$
whose kernel and cokernel compute $H^0$ and $H^1$. The section spaces are homogeneous Laurent polynomial pieces of degree $n$ in variables $x_0,x_1$; their dimensions give $h^0=n+1$ for $n\ge0$ and $h^1=-n-1$ for $n\le-2$. Serre duality identifies $H^1(\mathcal{O}(n))$ with the dual of $H^0(\mathcal{O}(-n-2))$, which gives the same negative range. This derivation reduces sheaf cohomology on the projective line to a two-term linear algebra calculation.

## Worked example and failure modes

**Worked example.** On $\mathbb{P}^1_k$ consider $\mathcal{O}(3)$. The section space of degree three homogeneous polynomials in two variables has basis $x_0^3,x_0^2x_1,x_0x_1^2,x_1^3$, so $h^0(\mathcal{O}(3))=4$. The first cohomology vanishes because $3\ge-1$, so $h^1(\mathcal{O}(3))=0$ and $\chi(\mathcal{O}(3))=4-0=4$, matching $n+1=3+1$. For the negative twist $\mathcal{O}(-2)$, we have $h^0=0$ and $h^1=2-1=1$, so $\chi(\mathcal{O}(-2))=0-1=-1$, again matching $n+1=-1$.

**Counterexample.** A nonzero coherent sheaf need not have any global sections. The line bundle $\mathcal{O}_{\mathbb{P}^1}(-1)$ has degree $-1$, and every global section would be a homogeneous polynomial of degree $-1$, of which there are none. Thus $H^0(\mathbb{P}^1,\mathcal{O}(-1))=0$ even though the line bundle is locally free of rank one and nonzero at every point. Its first cohomology also vanishes because $-1\ge-1$, so it is acyclic despite being nontrivial.

**Common mistake.** A student may assume sheaf cohomology vanishes on every affine open or for every sheaf. Serre's vanishing theorem says higher cohomology vanishes on affine schemes for quasi-coherent sheaves; arbitrary sheaves of abelian groups can still have nonzero cohomology on an affine space with the Zariski topology. On the projective line one must also respect the degree cutoff: $h^0(\mathcal{O}(n))=n+1$ only for $n\ge0$, while for $n\le-2$ the first cohomology is the nonzero group of dimension $-n-1$.

## Related concepts

This lesson builds on sheaves, cohomology of abelian groups and line bundles. It unifies Riemann-Roch, Serre duality and the computation of spaces of sections on projective varieties.
