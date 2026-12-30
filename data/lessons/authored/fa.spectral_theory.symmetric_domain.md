# Symmetric operators and domain conditions

An unbounded operator is symmetric when its inner product expression has no boundary term on its domain. Unlike bounded symmetric operators, an unbounded symmetric operator need not be self-adjoint; self-adjointness is controlled by its domain and by deficiency indices.

## Symmetric operators and boundary terms

Let $H$ be a Hilbert space and let $T$ be a linear operator defined on a dense linear subspace $\operatorname{dom}T\subseteq H$. Then $T$ is **symmetric** when $\langle Tx,y\rangle=\langle x,Ty\rangle$ for all $x,y\in\operatorname{dom}T$. Equivalently $T\subseteq T^*$, meaning $\operatorname{dom}T\subseteq\operatorname{dom}T^*$ and $T^*x=Tx$ on $\operatorname{dom}T$. For the derivative operator $T=d/dx$ on $L^2(0,1)$ with a smooth domain, integration by parts gives $\langle Tf,g\rangle-\langle f,Tg\rangle=f(1)\overline{g(1)}-f(0)\overline{g(0)}$. With real boundary values $f(1)=a$, $g(1)=b$, $f(0)=c$ and $g(0)=d$ the boundary term is $ab-cd$; for $a=2$, $b=3$, $c=-1$ and $d=4$ this is $6-(-4)=10$. The operator is symmetric on the subspace of functions vanishing at both endpoints, because then the boundary term vanishes for all $f,g$. A bounded symmetric operator on a Hilbert space is automatically self-adjoint by the Hellinger-Toeplitz theorem; the distinction matters for unbounded operators.

## Deficiency indices and the domain quotient

Let $T$ be a closed symmetric operator with dense domain. Its **deficiency indices** are $m=\dim\ker(T^*-iI)$ and $n=\dim\ker(T^*+iI)$.

## Theorem

The von Neumann decomposition of $\operatorname{dom}T^*$ gives $\dim(\operatorname{dom}T^*/\operatorname{dom}T)=m+n$, and $T$ has a self-adjoint extension if and only if $m=n$. In particular $T$ is self-adjoint exactly when $m=n=0$. With $m=5$ and $n=7$ the quotient $\operatorname{dom}T^*/\operatorname{dom}T$ has dimension 12, and no self-adjoint extension exists because the indices differ. The numbers $m$ and $n$ are stable under taking closures: replacing $T$ by its closure does not change the deficiency indices of a symmetric operator.

### Proof sketch

**Proof sketch:** solve $(T^*\mp iI)x=0$; the dimensions of these solution spaces measure how many boundary conditions are still free relative to the maximal operator $T^*$, and a self-adjoint domain selects an $m$-dimensional Lagrangian subspace when $m=n$.

## Self-adjoint extensions and unitary parameters

When a closed symmetric operator has equal deficiency indices $m=n=p$, its self-adjoint extensions are parametrized by unitary isomorphisms between the deficiency spaces $\ker(T^*-iI)$ and $\ker(T^*+iI)$, so the parameter space is $U(p)$ of real dimension $p^2$.

## Worked example

If the total deficiency index is written as a sum of two boundary pieces $p=m+n$, the extension parameter space has real dimension $(m+n)^2$; with $m=6$ and $n=2$ we get $p=8$ and dimension 64. For the minimal first-order derivative on an interval the deficiency indices are $(1,1)$ and the self-adjoint extensions are the momentum operators with periodic or quasi-periodic boundary conditions, corresponding to $U(1)$ phases on the unit circle. Choosing the domain is therefore as important as choosing the differential expression: the same expression $d/dx$ is symmetric on different domains but self-adjoint on only a specific family.

## Counterexample

The operator $T=-i\,d/dx$ on $L^2(0,1)$ with domain $\operatorname{dom}T=H^1_0(0,1)$ is symmetric because functions in the domain vanish at both endpoints, so the integration-by-parts boundary term is zero. Its adjoint is $-i\,d/dx$ on $H^1(0,1)$ with no boundary conditions, and the deficiency indices are $(1,1)$: functions solving $T^*x=\pm i x$ are exponentials that do not vanish at both endpoints. Thus $T$ is symmetric but not self-adjoint, showing that symmetry and self-adjointness differ once operators are unbounded.

### Common mistake

Treating symmetric and self-adjoint as synonymous for unbounded operators, or ignoring the domain when checking the integration-by-parts boundary term. On a bounded Hilbert space a bounded symmetric operator is self-adjoint, but an unbounded one needs a domain condition such as periodic or Dirichlet boundary conditions that makes the boundary term vanish for all pairs in the domain.

## Related concepts

This lesson builds on Adjoint operators, unbounded operators and integration by parts. It prepares Spectral theorem for bounded self-adjoint operators, Stone's theorem and the theory of self-adjoint extensions.
