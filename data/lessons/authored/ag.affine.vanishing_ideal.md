# Vanishing ideals and ideal-variety correspondence

The operators V and I form a Galois connection between subsets of affine space and ideals of the polynomial ring. Over an algebraically closed field the connection restricts to an order-reversing bijection between affine algebraic sets and radical ideals. This dictionary is the central structural result of classical affine geometry and it turns questions about subvarieties and unions into questions about prime and radical ideals.

## Definitions and hypotheses

Let $R=k[x_1,\dots,x_n]$ over a field $k$. For a subset $A\subset k^n$ define its vanishing ideal
$$I(A)=\{f\in R:f(P)=0\text{ for every }P\in A\},$$
and for $J\subset R$ define $V(J)=\{P\in k^n:f(P)=0\text{ for all }f\in J\}$.

**Definition.** The operators $V$ and $I$ are inclusion-reversing: $A\subset B$ implies $I(B)\subset I(A)$ and $J\subset K$ implies $V(K)\subset V(J)$. Moreover for every $A$ and every ideal $J$ one has
$$A\subset V(I(A)),\qquad J\subset I(V(J)),$$
with equality $V(I(A))=V(A)$ when $A$ is affine algebraic and $I(V(J))=\sqrt{J}$ when $k$ is algebraically closed.

## Theorem and proof

**Theorem (Ideal-variety correspondence).** Let $k$ be algebraically closed. The maps $V$ and $I$ give mutually inverse, order-reversing bijections
$$\{\text{affine algebraic sets }X\subset k^n\}\longleftrightarrow\{\text{radical ideals }J\subset k[x_1,\dots,x_n]\}.$$
Under this bijection irreducible algebraic sets correspond to prime ideals, points correspond to maximal ideals and finite unions correspond to intersections of ideals.

**Proof sketch.** Start with a radical ideal $J=\sqrt{J}$. The strong Nullstellensatz gives $I(V(J))=\sqrt{J}=J$, so $I\circ V$ is the identity on radical ideals. For an affine algebraic set $X=V(J)$ one has $V(I(X))=V(I(V(J)))=V(J)=X$, so $V\circ I$ is the identity on algebraic sets. Order reversal is immediate from the definitions. A prime ideal $\mathfrak{p}$ gives an irreducible set because $V(\mathfrak{p})=V(\mathfrak{a})\cup V(\mathfrak{b})=V(\mathfrak{a}\cap\mathfrak{b})$ forces $\mathfrak{p}\supset\mathfrak{a}\cap\mathfrak{b}$ and hence $\mathfrak{p}$ contains either $\mathfrak{a}$ or $\mathfrak{b}$. This derivation explains why the correspondence is exact only after taking radicals.

Intersections of ideals correspond to finite unions because $V(J\cap K)=V(JK)=V(J)\cup V(K)$ over any field.

## Worked example and failure modes

**Worked example.** Take two points $X=\{1,2\}\subset\mathbb{A}^1_{\mathbb{C}}$. A polynomial vanishes at both points exactly when it is divisible by $(x-1)(x-2)=x^2-3x+2$, so
$$I(X)=(x^2-3x+2).$$
This ideal is radical and its zero set is indeed $\{1,2\}$. In $\mathbb{C}[x,y]$ the parabola $V(y-x^2)$ has vanishing ideal $(y-x^2)$ because $y-x^2$ is irreducible and hence prime. The correspondence sends the point $(0,0)$ to the maximal ideal $(x,y)$.

**Counterexample.** Over an algebraically closed field the ideals $(x)$ and $(x^2)$ in $k[x]$ have the same zero set $\{0\}$, yet they are distinct and only $(x)$ is radical. Thus the correspondence genuinely needs radical ideals and is not a bijection on all ideals. Over $\mathbb{R}$ the ideal $(x^2+1)$ is radical with empty zero set, showing that algebraic closure is essential even for radical ideals.

**Common mistake.** Students often reverse the operations of ideals and varieties. The correct identities are $V(I+J)=V(I)\cap V(J)$ and $V(I\cap J)=V(I)\cup V(J)$, the latter because $IJ\subset I\cap J\subset I,J$ and $V(IJ)=V(I)\cup V(J)$. Replacing $I\cap J$ by $I+J$ when translating ideal sums into geometric intersections produces inclusion errors that can hide extra components.

## Related concepts

This lesson builds on coordinate rings of affine varieties and affine algebraic sets. It feeds the Nullstellensatz, irreducible components and coordinate ring computations.
