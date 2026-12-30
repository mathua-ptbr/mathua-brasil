# Hilbert Nullstellensatz

The Nullstellensatz connects geometry with commutative algebra over an algebraically closed field. Its weak form says that an ideal with empty common zero locus is the unit ideal, and its strong form identifies the vanishing ideal of a zero set with the radical of the original ideal. Both statements fail once the field is not algebraically closed, which is why the algebraically closed hypothesis is stated explicitly in every version.

## Definitions and hypotheses

Let $k$ be an algebraically closed field and let $R=k[x_1,\dots,x_n]$. For an ideal $I\subset R$ recall $V(I)=\{P\in k^n:f(P)=0\text{ for all } f\in I\}$ and
$$I(V(I))=\{g\in R: g(P)=0 \text{ for all } P\in V(I)\}.$$
The radical of $I$ is $\sqrt{I}=\{g\in R: g^m\in I\text{ for some }m\ge1\}$.

**Definition.** An ideal $\mathfrak{m}\subset R$ is maximal when the quotient $R/\mathfrak{m}$ is a field. For a point $P=(a_1,\dots,a_n)$ the ideal $\mathfrak{m}_P=(x_1-a_1,\dots,x_n-a_n)$ is maximal with residue field $k$. The Nullstellensatz asserts that these are all maximal ideals when $k$ is algebraically closed.

## Theorem and proof

**Theorem (Weak Nullstellensatz).** Over an algebraically closed field $k$, an ideal $I\subset k[x_1,\dots,x_n]$ satisfies $V(I)=\emptyset$ if and only if $1\in I$. Equivalently every maximal ideal of $k[x_1,\dots,x_n]$ has the form $(x_1-a_1,\dots,x_n-a_n)$ for some $a_i\in k$.

**Theorem (Strong Nullstellensatz).** Over an algebraically closed field $k$, every ideal $I\subset k[x_1,\dots,x_n]$ satisfies
$$I(V(I))=\sqrt{I}.$$

**Proof sketch.** The inclusion $\sqrt{I}\subset I(V(I))$ is immediate: if $g^m\in I$, then $g^m(P)=0$ at every $P\in V(I)$, and since $k$ is a field this forces $g(P)=0$. For the reverse inclusion let $g\in I(V(I))$. Apply the Rabinowitsch trick in the ring $k[x_1,\dots,x_n,t]$ with the ideal $J=I+(tg-1)$. If a point $(P,s)$ satisfied $J$, then $P\in V(I)$ and $s g(P)=1$, contradicting $g(P)=0$. Hence $V(J)=\emptyset$, so the weak Nullstellensatz gives $1\in J$. Writing
$$1=\sum_i h_i f_i + h(tg-1)$$
with $f_i\in I$ and clearing denominators yields $g^m\in I$ for some $m\ge1$. This derivation couples the weak form to the strong form through the extra variable $t$.

## Worked example and failure modes

**Worked example.** In $k[x,y]$ with $k$ algebraically closed take $I=(x^2-y,y)$. Then $V(I)$ consists of points with $y=0$ and $x^2=0$, hence only $(0,0)$. The vanishing ideal of that point is $(x,y)$. The ideal $I$ is not radical because $x\notin I$ while $x^2=y\in I$. The strong Nullstellensatz predicts $\sqrt{I}=(x,y)$, which matches $I(V(I))$ exactly. A numerical check over $\mathbb{F}_5$ is not valid here because $\mathbb{F}_5$ is not algebraically closed, but over $\mathbb{C}$ the conclusion is exact.

**Counterexample.** Over $\mathbb{R}$ the ideal $I=(x^2+1)\subset\mathbb{R}[x]$ has $V(I)=\emptyset$ because no real number squares to $-1$, yet $1\notin I$. Thus the weak Nullstellensatz fails without algebraic closure. Similarly the ideal $(x^2+1)$ is maximal in $\mathbb{R}[x]$ but is not of the form $(x-a)$ with $a\in\mathbb{R}$.

**Common mistake.** It is tempting to write $I(V(I))=I$ for every ideal. The equality is false for nonradical ideals such as $(x^2)$ in $k[x]$, whose zero set is $\{0\}$ and whose vanishing ideal is $(x)$. Always replace $I$ by its radical before expecting equality, and never omit the algebraically closed hypothesis.

## Related concepts

This lesson builds on coordinate rings of affine varieties. It underpins the ideal-variety correspondence, irreducible varieties and the proof of the affine Hilbert function through Groebner methods.
