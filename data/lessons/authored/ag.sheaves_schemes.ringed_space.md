# Ringed spaces

A ringed space is a topological space equipped with a sheaf of rings, and a morphism of ringed spaces combines a continuous map with a compatible pullback of ring sections. Local rings at stalks and local homomorphisms turn ringed spaces into models for algebraic and analytic geometry. Schemes are precisely the ringed spaces locally isomorphic to spectra of rings, so local rings and local morphisms are the bridge between sheaf theory and commutative algebra.

## Definitions and hypotheses

A ringed space is a pair $(X,\mathcal{O}_X)$ where $X$ is a topological space and $\mathcal{O}_X$ is a sheaf of rings on $X$. For each open $U\subset X$ the ring $\mathcal{O}_X(U)$ is the ring of sections over $U$. A morphism of ringed spaces $(f,f^\#):(X,\mathcal{O}_X)\to(Y,\mathcal{O}_Y)$ consists of a continuous map $f:X\to Y$ and a morphism of sheaves of rings
$$f^\#:f^{-1}\mathcal{O}_Y\to\mathcal{O}_X,$$
equivalently a morphism $\mathcal{O}_Y\to f_*\mathcal{O}_X$ on $Y$.

**Definition.** The ringed space $(X,\mathcal{O}_X)$ is locally ringed if every stalk $\mathcal{O}_{X,x}$ is a local ring. A morphism of locally ringed spaces is a morphism of ringed spaces whose induced map on stalks $\mathcal{O}_{Y,f(x)}\to\mathcal{O}_{X,x}$ is a local homomorphism: the preimage of the maximal ideal of $\mathcal{O}_{X,x}$ is the maximal ideal of $\mathcal{O}_{Y,f(x)}$.

## Theorem and proof

**Theorem.** The category of locally ringed spaces is complete and the spectrum functor $R\mapsto\operatorname{Spec}R$ with its structure sheaf defines an equivalence between the opposite of the category of commutative rings and the category of affine schemes, which is a full subcategory of locally ringed spaces. In particular:
1. For every commutative ring $R$, $\Gamma(\operatorname{Spec}R,\mathcal{O}_{\operatorname{Spec}R})\cong R$.
2. A morphism of affine schemes $\operatorname{Spec}S\to\operatorname{Spec}R$ corresponds bijectively to a ring homomorphism $R\to S$.
3. A ringed space is an affine scheme precisely when it is isomorphic to $\operatorname{Spec}R$ for some commutative ring $R$ and every stalk is a local ring with the induced local morphism condition.

**Proof sketch.** Define $X=\operatorname{Spec}R$ with topology whose closed sets are $V(I)=\{\mathfrak{p}\supset I\}$. For $f\in R$ let $D(f)=\{\mathfrak{p}:f\notin\mathfrak{p}\}$. The localizations $R_f$ form a basis of opens and glue into a sheaf $\mathcal{O}_X$ with stalks $\mathcal{O}_{X,\mathfrak{p}}=R_{\mathfrak{p}}$, which are local rings. The global section formula uses the sheaf property and the equality of restrictions on $D(f)\cap D(g)=D(fg)$ given by localization to $R_{fg}$; the standard cover by $D(f_i)$ with $\sum a_if_i=1$ produces a gluing and reconstruction of 1, yielding $\mathcal{O}_X(X)\cong R$. A ring map $R\to S$ induces $f:\operatorname{Spec}S\to\operatorname{Spec}R$ by contraction of primes and localization maps on stalks, which are local, and conversely global sections recover the map. This derivation explains why local rings at stalks are essential to recover the maximum ideals and hence the points of the spectrum.

## Worked example and failure modes

**Worked example.** Let $X=\{p,q\}$ be a two-point discrete space and let $\mathcal{O}_X$ be the sheaf with $\mathcal{O}_X(\{p\})=A$, $\mathcal{O}_X(\{q\})=B$ and $\mathcal{O}_X(X)=A\times B$ with projections as restrictions. Each stalk is $\mathcal{O}_{X,p}=A$ and $\mathcal{O}_{X,q}=B$. If $A=B=k$ are fields, then every stalk is local and $(X,\mathcal{O}_X)$ is a locally ringed space isomorphic to $\operatorname{Spec}(k\times k)$. Its global sections ring $k\times k$ has two maximal ideals corresponding to the two points.

**Counterexample.** A one-point topological space equipped with the constant sheaf of rings $R=k\times k$ is a ringed space but not a locally ringed space, because its unique stalk $k\times k$ has two maximal ideals and is not a local ring. Its global sections ring is $k\times k$, whose spectrum has two points rather than one, so the space is not isomorphic to an affine scheme.

**Common mistake.** Students often define a morphism of ringed spaces by a ring map on global sections alone and forget that it must be accompanied by a continuous map and compatible sheaf maps. Even for affine schemes a ring homomorphism $R\to S$ always induces a continuous map $\operatorname{Spec}S\to\operatorname{Spec}R$ that is absent if one only inspects global sections. The locality condition on stalks is also indispensable for morphisms between schemes and ensures that maximal ideals correspond correctly.

## Related concepts

This lesson builds on sheaves and stalks. It prepares spectra of rings, schemes, fiber products and coherent sheaves as modules on ringed spaces.
