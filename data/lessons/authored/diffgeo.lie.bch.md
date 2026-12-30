# Baker-Campbell-Hausdorff formula

The Baker-Campbell-Hausdorff formula expresses the product of two exponentials as the exponential of a Lie series in the algebra. Its vanishing commutators cause the series to truncate in nilpotent algebras and produce the local group law.

## Definition

For elements $X,Y$ of a finite-dimensional real Lie algebra, the Baker-Campbell-Hausdorff formula gives $Z=\log(\exp X\exp Y)$ as a formal Lie series
$$Z=X+Y+\frac12[X,Y]+\frac1{12}[X,[X,Y]]-\frac1{12}[Y,[X,Y]]-\frac1{24}[Y,[X,[X,Y]]]+\cdots.$$
The series converges when $X$ and $Y$ are sufficiently small in norm and defines the local multiplication law of the simply connected Lie group. It is natural under Lie algebra homomorphisms. If the Lie algebra is nilpotent of nilpotency class $k$, then all brackets of length greater than $k$ vanish and the BCH series is a finite polynomial containing homogeneous Lie terms only in degrees $1,\dots,k$. If $[X,Y]$ is central, all brackets of length at least three involving $[X,Y]$ vanish and
$$\log(\exp X\exp Y)=X+Y+\frac12[X,Y].$$

## Theorem and proof

**Theorem.** For a nilpotent Lie algebra of class $k$, the BCH series terminates at degree $k$ and defines a polynomial group law on the underlying vector space. If $[X,Y]=Z$ is central, then
$$\exp(X)\exp(Y)=\exp\left(X+Y+\frac12Z\right)$$
and consequently $\exp(X)\exp(Y)=\exp(Y)\exp(X)$ exactly when $Z=0$. In general the expansion is not a finite polynomial; the coefficients are universal rational numbers determined by the Jacobi identity and the desired associativity of the local group law.

**Proof sketch.** The identity $e^Xe^Y=e^Z$ can be differentiated with respect to a parameter to obtain an ODE for $Z(t)=\log(e^{tX}e^Y)$; expanding the solution in powers of $t$ and using the identity $\operatorname{ad}_X\operatorname{ad}_Y-\operatorname{ad}_Y\operatorname{ad}_X=\operatorname{ad}_{[X,Y]}$ yields the degree-two and degree-three terms with their universal rational coefficients $1/2,1/12,-1/12$. Nilpotency of class $k$ kills all iterated brackets of length greater than $k$, so only finitely many degrees remain. For central $[X,Y]=Z$, every bracket involving $Z$ and any element is zero because $Z$ is central; thus the degree-three and higher terms vanish and the series truncates to $X+Y+\frac12Z$. Associativity of the local law is equivalent to the Jacobi identity, which also ensures the truncated formula defines a Lie group when applied to all $X,Y$ in a nilpotent algebra.

## Worked example

In a Lie algebra with $[X,Y]=Z$ central, the BCH formula gives
$$\log(\exp(sX)\exp(tY))=sX+tY+\frac{st}{2}Z.$$
If $[X,Y]=3Z$ with $Z$ central, and $s=2$, $t=5$, then $[sX,tY]=10[X,Y]=30Z$, so the half-term contributes $15Z$ and the coefficient $c$ in $(c/2)Z$ is $c=30$. For the degree-three BCH terms, if $[X,Z]=7$ and $[Y,Z]=4$ as coefficients of a central vector $W$, then twelve times the degree-three coefficient is $7-4=3$, since the terms are $\frac1{12}[X,Z]-\frac1{12}[Y,Z]$.

## Counterexample

For noncommuting matrices $e^Xe^Y\ne e^{X+Y}$ in general; even the second-order correction does not always suffice because higher brackets such as $[Y,[X,[X,Y]]]$ may be nonzero. In $\mathfrak{sl}(2,\mathbb R)$ with $X=\begin{pmatrix}0&1\\0&0\end{pmatrix}$ and $Y=\begin{pmatrix}0&0\\1&0\end{pmatrix}$, the commutator $[X,Y]=\operatorname{diag}(1,-1)$ is not central, and the third and higher BCH terms contribute. Also, the BCH series can diverge for large $X,Y$ in a nonnilpotent Lie algebra, so the formula is local there.

## Common misconceptions

BCH is not always a finite polynomial; it terminates for nilpotent Lie algebras or when brackets vanish, while generally it is an infinite convergent series near zero. The order of the bracket in $\log(e^Xe^Y)$ matters: replacing $X,Y$ by $Y,X$ changes the sign of the $\frac12[X,Y]$ term, and the convention for the logarithm determines all signs.

## Related concepts

Builds on the Lie group exponential and Lie algebras. It is used in Lie's theorem constructions, nilpotent group geometry and quantum mechanical commutator expansions.
