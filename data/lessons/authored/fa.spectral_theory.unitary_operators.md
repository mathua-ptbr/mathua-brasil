# Unitary operators

A unitary operator is a surjective isometry of a Hilbert space, equivalently a bounded operator satisfying $U^*U=UU^*=I$. Unitaries preserve inner products, have spectrum on the unit circle and form a topological group whose finite-dimensional component has dimension $n^2$.

## Unitary operators preserve inner products

Let $H$ be a complex Hilbert space and $U\in B(H)$. Then $U$ is **unitary** when $U^*U=UU^*=I$, equivalently $U$ is a surjective isometry.

## Theorem

If $U$ is unitary then $U^{-1}=U^*$ and $\langle Ux,Uy\rangle=\langle x,y\rangle$ for all $x,y$; setting $y=x$ gives $\|Ux\|=\|x\|$. Conversely a surjective isometry preserves inner products by the polarization identity and satisfies $U^*U=I$ and $UU^*=I$.

### Proof sketch

For a unitary $U$ we have $\langle Ux,Uy\rangle=\langle x,U^*Uy\rangle=\langle x,y\rangle$; setting $y=x$ gives $\|Ux\|=\|x\|$, and the converse follows from polarization.

## Worked example

For the vector $x=s(p,q)$ with scale $s=10$ and Pythagorean legs $p=9$, $q=40$ of hypotenuse 41, the norm is $10\cdot41=410$ and $\|Ux\|=410$ for every unitary $U$.

The spectrum of a unitary operator lies on the unit circle $\{\lambda\in\mathbb{C}:|\lambda|=1\}$: if $Ux=\lambda x$ with $x\ne0$ then $\|x\|=\|Ux\|=|\lambda|\|x\|$, and the spectral theorem extends the conclusion to the whole spectrum.

## The unitary group and its dimension

The unitary operators on a Hilbert space form a group under composition with identity $I$ and inverse $U^*$. On $\mathbb{C}^n$ the group $U(n)$ is a compact Lie group of real dimension $n^2$: its tangent space at the identity consists of skew-Hermitian $n\times n$ matrices, a real vector space of dimension $n^2$. A direct product of $k$ copies of $U(n)$ has real dimension $kn^2$; with $k=3$ and $n=29$ this is $3\cdot29^2=2523$. The group operation and inversion are continuous in the operator norm, so $U(H)$ is a topological group. In finite dimensions every isometry is surjective, hence unitary; in infinite dimensions an isometry need only satisfy $U^*U=I$, and its range can be a proper closed subspace.

## Fixed spaces and moving subspaces

Let $U$ be unitary on $\mathbb{C}^n$ and suppose the eigenvalue 1 has multiplicity $m$. The fixed subspace $\ker(U-I)$ then has dimension $m$. Because $U-I$ is normal and the space is finite-dimensional, its range is the orthogonal complement of its kernel, so $\operatorname{ran}(U-I)=(\ker(U-I))^\perp$ and $\dim\operatorname{ran}(U-I)=n-m$. With $n=29$ and $m=19$ the dimension of the range of $U-I$ is 10. More generally the spectral projections of a unitary operator are orthogonal, distinct eigenspaces are orthogonal and the sum of all spectral projections on the unit circle is the identity. The Cayley transform $U=(I-iA)^{-1}(I+iA)$ maps self-adjoint operators with no eigenvalue 1 to unitaries and explains why unitaries and self-adjoint operators have parallel spectral theories.

## Counterexample

The unilateral shift $S$ on $\ell^2$ defined by $Se_n=e_{n+1}$ is an isometry: $\|Sx\|=\|x\|$ for every $x$ and $S^*S=I$. However $SS^*$ is the orthogonal projection onto $\{e_1\}^\perp$, not $I$, so $S$ is not surjective and not unitary. This refutes the claim that every isometry of a Hilbert space is unitary; surjectivity or the second identity $SS^*=I$ is essential in infinite dimensions.

### Common mistake

Assuming every unitary matrix has eigenvalues only $\pm1$, or forgetting that on a complex Hilbert space an isometry in infinite dimensions need not be onto. Unitary eigenvalues lie anywhere on the unit circle, and the shift is the standard isometry that is not unitary.

## Related concepts

This lesson builds on Normal operators and the polar decomposition of complex numbers. It prepares Stone's theorem, spectral theorem for normal operators and the spectral theory of groups of symmetries.
