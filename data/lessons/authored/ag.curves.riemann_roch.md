# Riemann-Roch theorem

Riemann-Roch is the central dimension formula for linear systems on a smooth projective curve. It relates the dimension of the space of functions with prescribed poles to the degree of the divisor, the genus of the curve and a correction term from the canonical divisor. On familiar curves such as the projective line and elliptic curves it evaluates explicitly and predicts the dimension of spaces of polynomial and elliptic functions.

## Definitions and hypotheses

Let $C$ be a smooth projective curve over an algebraically closed field $k$ of genus $g$, and let $D$ be a divisor on $C$ of degree $d$. Recall
$$L(D)=\{f\in k(C)^\times:\operatorname{div}(f)+D\ge0\}\cup\{0\},\qquad l(D)=\dim_k L(D).$$
Let $K_C$ be a canonical divisor of $C$, whose degree is $2g-2$.

**Definition.** The Riemann-Roch space $L(D)$ consists of rational functions whose zeros and poles satisfy the bound imposed by $D$: every pole of $f$ must be cancelled by the coefficient of $D$. The index of speciality of $D$ is $i(D)=l(K_C-D)$.

## Theorem and proof

**Theorem (Riemann-Roch).** Let $C$ be a smooth projective curve of genus $g$ over an algebraically closed field and let $D$ be a divisor of degree $d$ on $C$. Then
$$l(D)-l(K_C-D)=d-g+1.$$
In particular:
1. If $d>2g-2$ then $l(K_C-D)=0$ and $l(D)=d-g+1$.
2. For genus zero, $l(D)=d+1$ for every effective divisor $D\ge0$.
3. For genus one and $d>0$, $l(D)=d$; the canonical divisor has degree zero and is linearly equivalent to zero.
4. For $D=K_C$, $l(K_C)=g$ and $l(0)=1$, and Riemann-Roch reads $g-1=\deg K_C-g+1=2g-2-g+1=g-1$.

**Proof sketch.** The proof uses sheaf cohomology of the line bundle $\mathcal{O}_C(D)$. The short exact sequence of skyscraper sheaves at the support of $D$ relates $H^0(\mathcal{O}_C(D))$ to $L(D)$ and gives the Euler characteristic formula $\chi(\mathcal{O}_C(D))=\deg D+\chi(\mathcal{O}_C)=\deg D+1-g$. Serre duality states $H^1(C,\mathcal{O}_C(D))\cong H^0(C,\mathcal{O}_C(K_C-D))^\vee$, so $h^1(\mathcal{O}(D))=l(K_C-D)$. Substituting into $\chi=h^0-h^1$ yields $l(D)-l(K_C-D)=d-g+1$. When $d>2g-2$, the divisor $K_C-D$ has negative degree, so it has no nonzero sections because a nonzero section would give an effective divisor of negative degree. This derivation separates the linear-algebra Euler characteristic from the Serre duality correction.

## Worked example and failure modes

**Worked example.** On the projective line $C=\mathbb{P}^1_k$ the genus is $g=0$ and a canonical divisor has degree $-2$. Take a point $P=\infty$ and the divisor $D=d[\infty]$ of degree $d\ge0$. Then $K_C-D$ has degree $-2-d<0$, so $l(K_C-D)=0$ and Riemann-Roch gives
$$l(D)=d-0+1=d+1.$$
For $d=3$ this says $l(3[\infty])=4$, with basis $1,t,t^2,t^3$ where $t$ is the affine coordinate. The complete linear system $|3[\infty]|$ is therefore $\mathbb{P}^3_k$.

**Counterexample.** For small degree the $l(K_C-D)$ term cannot be dropped. On a smooth curve of genus $g=2$ take $D=0$, with $d=0$. Then $d-g+1=-1$, while $l(0)=1$ and $l(K_C)=g=2$, so $1-2=-1$ holds. If one tried to set $l(D)=d-g+1$ directly, one would obtain the impossible value $-1$ for the dimension of a vector space. The correction term $l(K_C-D)$ is essential in the range $d\le2g-2$.

**Common mistake.** Students sometimes apply $l(D)=d-g+1$ to all divisors and all genera. The equality holds only when $D$ has degree at least $2g-1$, or when one already knows that $l(K-D)=0$. For small divisors, canonical sections contribute via Serre duality, and on genus zero every divisor with negative degree has $l=0$ while the formula would give a wrong positive value.

## Related concepts

This lesson builds on divisors, line bundles and genus. It is the main tool for constructing maps to projective space, classifying curves and proving Serre duality in sheaf cohomology.
