# Schemes and affine schemes

A scheme is a locally ringed space covered by open subsets each isomorphic to the spectrum of a commutative ring. This definition generalizes algebraic varieties by allowing arbitrary base rings, nilpotent functions and generic points. Affine schemes form a contravariant category equivalent to commutative rings, while general schemes are glued from affine charts much as manifolds are glued from coordinate patches.

## Definitions and hypotheses

An affine scheme is a locally ringed space isomorphic to $\operatorname{Spec}R$ for some commutative ring $R$. A scheme is a locally ringed space $(X,\mathcal{O}_X)$ such that every point $x\in X$ has an open neighborhood $U\subset X$ for which $(U,\mathcal{O}_X|_U)$ is an affine scheme.

**Definition.** A morphism of schemes is a morphism of locally ringed spaces. The category of schemes has fibre products. For a field $k$, a scheme over $k$ is a scheme $X$ with a morphism $X\to\operatorname{Spec}k$; an affine $k$-scheme has the form $\operatorname{Spec}A$ for a $k$-algebra $A$. A scheme is reduced if all its local rings have no nonzero nilpotents, and of finite type over $k$ if it is covered by finitely many affine opens $\operatorname{Spec}A_i$ with each $A_i$ a finitely generated $k$-algebra. An algebraic variety over $k$ is a reduced separated scheme of finite type over $k$.

## Theorem and proof

**Theorem.** Let $k$ be a field.
1. The functor $R\mapsto\operatorname{Spec}R$ is an anti-equivalence from commutative rings to affine schemes, with inverse $\Gamma(X,\mathcal{O}_X)$.
2. Every scheme is a colimit of its affine open subschemes, and gluing compatible affine schemes along open subschemes produces a scheme.
3. $\mathbb{A}^n_k=\operatorname{Spec}k[x_1,\dots,x_n]$ and its closed points over an algebraically closed field correspond to $k^n$.
4. The projective line $\mathbb{P}^1_k$ is a scheme obtained by gluing two copies of $\mathbb{A}^1_k$ along $D(t)\cong\mathbb{A}^1_k\setminus\{0\}$ via $s=1/t$, and it is not affine.

**Proof sketch.** The equivalence for affine schemes follows from the ringed space theorem for spectra: global sections recover $R$ and morphisms correspond to ring maps because stalk localizations are local. For a general scheme, each point lies in an affine open, and the sheaf axioms glue the local ringed space structures; compatibility on overlaps is the cocycle condition for gluing. Affine $n$-space is the spectrum of the polynomial ring, and closed points over an algebraically closed field are maximal ideals $(x_1-a_1,\dots,x_n-a_n)$. The projective line is covered by the two standard affine charts $U_0,U_1\cong\mathbb{A}^1_k$ with overlap coordinate ring $k[t,t^{-1}]$, glued by the isomorphism $t\mapsto t^{-1}$. It cannot be affine because $\Gamma(\mathbb{P}^1,\mathcal{O})=k$; if it were isomorphic to $\operatorname{Spec}R$, then $R\cong k$ and $\operatorname{Spec}R$ would be a single point, whereas $\mathbb{P}^1$ has infinitely many closed points over an infinite field. This derivation shows how local affine charts assemble into projective schemes.

## Worked example and failure modes

**Worked example.** The affine scheme $\mathbb{A}^2_{\mathbb{F}_q}=\operatorname{Spec}\mathbb{F}_q[x,y]$ has closed points corresponding to maximal ideals $(x-a,y-b)$ with $a,b\in\mathbb{F}_q$, so it has $q^2$ rational points. The projective line $\mathbb{P}^1_{\mathbb{F}_q}$ is glued from the two affine charts $U_0\cong\operatorname{Spec}\mathbb{F}_q[t]$ and $U_1\cong\operatorname{Spec}\mathbb{F}_q[s]$ along $t s=1$. Each chart has $q$ closed points, the overlap has $q-1$ rational points $t\in\mathbb{F}_q^\times$ and the union has $q+q-(q-1)=q+1$ rational points, matching the projective point formula.

**Counterexample.** Not every scheme is affine. The projective line $\mathbb{P}^1_k$ is a scheme covered by two affine lines, but it is not isomorphic to the spectrum of any ring. Its global sections are $\Gamma(\mathbb{P}^1_k,\mathcal{O})=k$, so if $\mathbb{P}^1_k\cong\operatorname{Spec}R$ then $R\cong k$ and $\operatorname{Spec}R$ would be a single point, contradicting the infinitely many closed points of $\mathbb{P}^1_k$ over an infinite field.

**Common mistake.** Students often identify a variety with its set of closed points and forget generic points or scheme structure. The affine scheme $\operatorname{Spec}k[x]$ has a generic point $(0)$ in addition to its closed points $(x-a)$, and a scheme can be nonreduced, as in $\operatorname{Spec}k[\varepsilon]/(\varepsilon^2)$, even though its underlying point set is a single point. Working only with closed points loses tangent and deformation information carried by the structure sheaf.

## Related concepts

This lesson builds on ringed spaces, spectra of rings and gluings. It supports fiber products of schemes, coherent sheaves and sheaf cohomology as well as the scheme-theoretic language for varieties.
