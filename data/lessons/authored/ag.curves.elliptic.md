# Elliptic curves as group varieties

An elliptic curve is a smooth projective curve of genus one together with a chosen origin point. Its divisor class group of degree zero turns out to be isomorphic to the curve itself, endowing it with an algebraic group law. In Weierstrass coordinates this law becomes the chord-tangent construction, and torsion points have a completely explicit group structure over algebraically closed fields of characteristic zero.

## Definitions and hypotheses

Let $k$ be an algebraically closed field of characteristic not equal to 2 or 3. An elliptic curve over $k$ is a smooth projective curve $E$ of genus one equipped with a rational point $O\in E$ as origin. In Weierstrass form it is the smooth projective closure of
$$y^2=x^3+ax+b,\qquad a,b\in k,\quad \Delta=-16(4a^3+27b^2)\neq0,$$
with $O=[0:1:0]$ the point at infinity.

**Definition.** The group law on $E(k)$ is defined by declaring $P+Q=R$ when the divisor $[P]+[Q]-[R]-[O]$ is principal. Equivalently for three points $P,Q,R$ lying on a line the sum $P+Q+R=O$ in the group, and for a tangent line the point of tangency is counted twice. The inverse of $P$ is the third intersection point of the vertical line through $P$ with $E$, and $O$ is the identity element.

## Theorem and proof

**Theorem.** Let $E$ be an elliptic curve over an algebraically closed field $k$ of characteristic not equal to 2 or 3 (and for torsion statements, characteristic zero or prime to $n$). Then:
1. The map $P\mapsto [P]-[O]$ identifies $E(k)$ bijectively with $\operatorname{Pic}^0(E)$, so the chord-tangent rule makes $E(k)$ an abelian group.
2. For every integer $n\ge1$ the $n$-torsion subgroup satisfies $E[n]\cong(\mathbb{Z}/n\mathbb{Z})^2$, so it has $n^2$ points over $k$.
3. The canonical divisor of $E$ is principal, and a nonzero holomorphic differential $\omega$ on $E$ satisfies $\operatorname{div}(\omega)=0$.
4. The degree of multiplication-by-$n$ map $[n]:E\to E$ is $n^2$.

**Proof sketch.** For a smooth genus-one curve Riemann-Roch gives $l(D)=d$ for every divisor of degree $d>0$, and $l(0)=1$. To identify $E(k)$ with $\operatorname{Pic}^0(E)$, let $D$ be a degree-zero class. Then $\deg(D+[O])=1>0$, so Riemann-Roch gives $l(D+[O])=1$: there is a unique effective divisor $P$ in the class of $D+[O]$, hence $D\sim[P]-[O]$. The divisor $n[P]-n[O]$ is principal precisely when $[P]-[O]$ is $n$-torsion in this group law. In characteristic zero or characteristic prime to $n$, multiplication by $n$ is a finite separable isogeny of degree $n^2$, because its induced map on the one-dimensional tangent space is multiplication by $n$; hence its kernel $E[n]$ has $n^2$ points over an algebraically closed field. This derivation links the group law to divisor classes and explains the $n^2$ torsion count.

The Abel-Jacobi map also shows that a morphism of elliptic curves preserving the origin is a group homomorphism.

## Worked example and failure modes

**Worked example.** Consider the elliptic curve $E:y^2=x^3-x$ over $\mathbb{C}$, with origin $O=[0:1:0]$. The point $P=(0,0)$ lies on $E$. The tangent line at $P$ is computed from the gradient of $F=y^2-x^3+x$: at $(0,0)$ the linear part is $dx$, so the tangent line is $x=0$. Intersecting $x=0$ with $E$ gives $y^2=0$ at $P$ with multiplicity two and the point $O$ at infinity. Thus the line meets $E$ at $P,P,O$, so by the chord-tangent law $2P+O=O$, hence $2P=O$ and $P$ is a point of order two. The three roots of $x^3-x=x(x-1)(x+1)$ give three points of order two: $(0,0),(1,0),(-1,0)$.

**Counterexample.** A singular plane cubic such as the nodal curve $y^2=x^2(x+1)$ is not an elliptic curve. Its normalization is $\mathbb{P}^1$ of genus zero, and the smooth points of the nodal cubic form a group isomorphic to the multiplicative group $\mathbb{G}_m$ rather than a complete abelian variety. The chord-tangent construction fails to produce a group law on the whole singular curve because the node has to be excluded. Smoothness and genus one are both required.

**Common mistake.** Students often think that any cubic plane curve is an elliptic curve or that the group law is an extra structure independent of the choice of origin. A singular cubic is not elliptic, and changing the origin changes the group law by a translation, which is an isomorphism of algebraic groups but not the same identity element. Also over a field of characteristic $p$ the torsion count $n^2$ requires that $p$ not divide $n$; inseparable multiplication maps have fewer distinct prime-to-power torsion points.

## Related concepts

This lesson builds on Riemann-Roch, divisor classes and curves of genus one. It is foundational for elliptic curve cryptography, modular forms and intersection theory on arithmetic surfaces.
