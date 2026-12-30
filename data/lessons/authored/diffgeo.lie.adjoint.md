# Adjoint and coadjoint representations

The adjoint representation describes how a Lie group acts on its Lie algebra by conjugation. Its differential is the bracket map, and the dual coadjoint action governs symplectic orbits in representation theory.

## Definition

Let $G$ be a Lie group with Lie algebra $\mathfrak g$. For $g\in G$ the adjoint action is the automorphism
$$\operatorname{Ad}_g:\mathfrak g\to\mathfrak g,\qquad X\mapsto\left.\frac d{dt}\right|_{t=0}g\exp(tX)g^{-1}.$$
The map $\operatorname{Ad}:G\to\mathrm{GL}(\mathfrak g)$ is a Lie group homomorphism, the adjoint representation. Its differential at the identity is
$$\operatorname{ad}_X:\mathfrak g\to\mathfrak g,\qquad Y\mapsto[X,Y].$$
The coadjoint representation acts on $\mathfrak g^*$ by
$$\langle\operatorname{Ad}^*_g\alpha,X\rangle=\langle\alpha,\operatorname{Ad}_{g^{-1}}X\rangle.$$
For a matrix group $\operatorname{Ad}_g(X)=gXg^{-1}$.

## Theorem and proof

**Theorem.** The adjoint map $\operatorname{Ad}:G\to\mathrm{GL}(\mathfrak g)$ is a Lie group homomorphism and satisfies $\operatorname{Ad}_{\exp X}=e^{\operatorname{ad}_X}$. The linear map $\operatorname{ad}$ is a Lie algebra homomorphism,
$$\operatorname{ad}_{[X,Y]}=[\operatorname{ad}_X,\operatorname{ad}_Y],$$
and its kernel is the center of $\mathfrak g$: $\operatorname{ad}_X=0$ if and only if $[X,Z]=0$ for all $Z\in\mathfrak g$. In a Heisenberg Lie algebra of dimension $2k+1$, $\operatorname{ad}_X$ for a nonzero first-direction generator $X$ has rank one and kernel dimension $2k$. On a Lie algebra of dimension $n$, the matrix of $\operatorname{ad}_X$ has $n^2$ entries, and for $\mathrm{SU}(n)$ the adjoint representation has dimension $n^2-1$. Coadjoint orbits carry a natural Kirillov-Kostant-Souriau symplectic form.

**Proof sketch.** Conjugation is a smooth group action by Lie algebra automorphisms; differentiating $g\exp(tX)g^{-1}$ at $t=0$ gives the formula and proves that $\operatorname{Ad}$ is a homomorphism. Differentiating $\operatorname{Ad}_{g}\operatorname{Ad}_{h}=\operatorname{Ad}_{gh}$ at the identity in $h=\exp(sY)$ and separating $s$-linear terms yields $\operatorname{Ad}_{\exp(sY)}X=X+s[Y,X]+\cdots$, so the differential of $\operatorname{Ad}$ at the identity is $\operatorname{ad}$ with sign convention $Y\mapsto[X,Y]$ (the sign depends on left/right convention; both give isomorphic representations). The identity $\operatorname{ad}_{[X,Y]}=[\operatorname{ad}_X,\operatorname{ad}_Y]$ is the Jacobi identity rearranged. The kernel statement is immediate from the definition of the center. In the Heisenberg algebra, $\operatorname{ad}_X$ sends its paired $Y$ to the central $Z$, kills $X$, all other pairs and $Z$, so its image is one-dimensional and rank-nullity gives kernel dimension $(2k+1)-1=2k$. On $\mathfrak g^*$ the dual action preserves the canonical pairing, and the Kirillov-Kostant-Souriau form $\omega_\alpha(\operatorname{ad}_X^*\alpha,\operatorname{ad}_Y^*\alpha)=\langle\alpha,[X,Y]\rangle$ is closed and nondegenerate on the orbit.

## Worked example

In $\mathfrak{sl}(2,\mathbb R)$ take the diagonal element $H=\operatorname{diag}(1,-1)$, $E=\begin{pmatrix}0&1\\0&0\end{pmatrix}$ and $F=\begin{pmatrix}0&0\\1&0\end{pmatrix}$. Then
$$[H,E]=2E,\qquad[H,F]=-2F,\qquad[H,H]=0.$$
So $\operatorname{ad}_H$ has eigenvalues $2,-2,0$ and is represented in the basis $(H,E,F)$ by a $3\times3$ matrix with trace 0 and rank 2. More generally, a matrix for $\operatorname{ad}_X$ on a Lie algebra of dimension 5 has $5^2=25$ entries. The adjoint representation of $\mathrm{SU}(3)$ acts on $\mathfrak{su}(3)$ of dimension $3^2-1=8$.

## Counterexample

For an abelian Lie group such as $T^n$, the adjoint representation is trivial: $\operatorname{Ad}_g=\mathrm{id}$ for every $g$, even though the Lie algebra is nonzero. Thus a representation of a Lie group can have a large kernel, namely the center. Also, a Lie algebra homomorphism $\operatorname{ad}_X$ is not the same object as the group automorphism $\operatorname{Ad}_g$; it is the infinitesimal version and can be nilpotent even when the group action is nontrivial.

## Common misconceptions

The adjoint representation is not always faithful; its kernel for a connected group is the center. Also, $\operatorname{ad}_X$ and $\operatorname{Ad}_g$ live at different levels: one is a linear map on the Lie algebra, the other a group homomorphism into $\mathrm{GL}(\mathfrak g)$. The sign in the coadjoint pairing depends on the choice of left/right action conventions.

## Related concepts

Builds on Lie algebras and representation theory. It leads to the Killing form, root space decompositions and symplectic reduction on coadjoint orbits.
