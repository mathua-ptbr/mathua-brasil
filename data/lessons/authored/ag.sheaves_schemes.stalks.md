# Stalks and germs

The stalk of a sheaf at a point collects all local sections defined on neighborhoods of that point modulo the equivalence of agreeing on a smaller neighborhood. Its elements are germs, which forget the size of the neighborhood and remember only the arbitrarily local behavior. Stalks turn local questions about sheaves into ordinary algebra at a single point, and for the structure sheaf of a variety they recover the local ring.

## Definitions and hypotheses

Let $\mathcal{F}$ be a sheaf on a topological space $X$ and let $x\in X$. The stalk of $\mathcal{F}$ at $x$ is the filtered colimit
$$\mathcal{F}_x=\varinjlim_{x\in U}\mathcal{F}(U),$$
where the transition maps are restrictions along open neighborhoods of $x$. Concretely, elements of $\mathcal{F}_x$ are equivalence classes of pairs $(U,s)$ with $x\in U$ open and $s\in\mathcal{F}(U)$, modulo $(U,s)\sim(V,t)$ when there exists $W\subset U\cap V$ with $x\in W$ and $s|_W=t|_W$.

**Definition.** An element of $\mathcal{F}_x$ is called a germ at $x$. For a sheaf of rings the stalk $\mathcal{F}_x$ is a ring with multiplication and addition defined on representatives on a common neighborhood. The natural map $\mathcal{F}(U)\to\mathcal{F}_x$ sends a section to its germ at $x$. For the structure sheaf $\mathcal{O}_X$ of a variety at a point $P$, the stalk is the local ring $\mathcal{O}_{X,P}$.

## Theorem and proof

**Theorem.** Let $\varphi:\mathcal{F}\to\mathcal{G}$ be a morphism of sheaves on a topological space $X$. Then:
1. $\mathcal{F}=0$ as a sheaf if and only if every stalk $\mathcal{F}_x=0$.
2. A sequence $0\to\mathcal{F}'\to\mathcal{F}\to\mathcal{F}''$ of sheaves of abelian groups is exact on the left if and only if it is exact on all stalks.
3. For any point $x\in X$ and any neighborhood $U$ of $x$, the stalk $\mathcal{F}_x$ is a filtered colimit, and a section $s\in\mathcal{F}(U)$ determines the germ $s_x\in\mathcal{F}_x$.
4. For a variety $X$ over an algebraically closed field the stalk of $\mathcal{O}_X$ at a closed point $P$ is $k[X]_{\mathfrak{m}_P}$, a local ring of dimension equal to the dimension of $X$.

**Proof sketch.** The stalk of a zero sheaf is zero. Conversely if all stalks vanish and $s\in\mathcal{F}(U)$, then for each $x\in U$ the germ $s_x=0$ means there is a neighborhood $V_x\subset U$ with $s|_{V_x}=0$. These neighborhoods cover $U$, so locality of the sheaf gives $s=0$. Exactness at stalks follows because filtered colimits are exact in the category of abelian groups: a germ represented by a section mapping to zero becomes zero on some smaller neighborhood, and similarly lifts locally. For the structure sheaf, sections on an affine open neighborhood of $P$ are regular functions and localization at the prime ideal corresponds exactly to allowing denominators nonzero at $P$. This derivation explains why stalkwise algebra detects sheaf properties.

On a smooth curve a germ of a regular function at $P$ can be expanded using the local uniformizer $t$, and its order $v_P(f)$ is well defined on the germ.

## Worked example and failure modes

**Worked example.** On the affine line $\mathbb{A}^1_k$ at the origin $P=0$, the stalk of the structure sheaf is
$$\mathcal{O}_{\mathbb{A}^1,0}=k[x]_{(x)}=\left\{\frac{f(x)}{g(x)}:g(0)\neq0\right\}.$$
The rational function $x^2/(1-x)$ is a regular germ at 0 because $1-x$ is a unit there. It is not equal as a germ to $x^2$: the difference $x^2/(1-x)-x^2=x^3/(1-x)$ has order three at 0 and is therefore not zero in the local ring. The elements 1 and $1/(1-x)$ are also distinct germs, and $1/(1-x)$ is a unit with inverse $1-x$.

**Counterexample.** The local ring $k[x]_{(x)}$ is not a field: the element $x$ is nonzero but has no inverse in the local ring, because $1/x$ has a pole at the origin and is not regular there. Its maximal ideal $(x)$ consists exactly of germs vanishing at 0. Over a field this shows that a stalk of the structure sheaf remembers the point and is not the full rational function field $k(x)$.

**Common mistake.** A student may think that a germ is an actual function defined on a fixed neighborhood or that equality of germs requires equality on the whole given open set. In the definition one may shrink the neighborhood, so two sections that agree only near $x$ define the same germ even if they differ farther away. For example $x$ and $x+x^2$ define different germs because their difference has order two, while a section and its restriction to a smaller neighborhood define the same germ. The important point is that a germ has no fixed domain of definition.

## Related concepts

This lesson builds on sheaves and local rings. It supports sheafification, ringed spaces, coherent sheaves and the local study of schemes at points.
