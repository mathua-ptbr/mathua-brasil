# Bianchi identities

The Bianchi identities are universal constraints satisfied by the curvature tensor of a torsion-free metric connection. The algebraic identity reduces the independent components and the differential identity yields the contracted Einstein tensor identity.

## Definition

For the Levi-Civita connection the first or algebraic Bianchi identity is
$$R(X,Y)Z+R(Y,Z)X+R(Z,X)Y=0.$$
The second or differential Bianchi identity is
$$(\nabla_XR)(Y,Z)W+(\nabla_YR)(Z,X)W+(\nabla_ZR)(X,Y)W=0,$$
where $\nabla R$ is the covariant derivative of the curvature tensor. Contracting the second identity over suitable indices gives
$$\operatorname{div}\operatorname{Ric}=\frac12dS,$$
where $S$ is scalar curvature and the divergence is taken with the Riemannian metric.

## Theorem and proof

**Theorem.** The algebraic Bianchi identity holds for every torsion-free connection and implies that the space of algebraic curvature tensors has dimension $n^2(n^2-1)/12$. The differential Bianchi identity holds for the Levi-Civita connection and implies that the Einstein tensor
$$G=\operatorname{Ric}-\frac12Sg$$
has zero divergence. Both identities are consequences of the Jacobi identity for covariant derivatives and the symmetries of the curvature tensor.

**Proof sketch.** Write the curvature operator as a commutator $R(X,Y)=[\nabla_X,\nabla_Y]-\nabla_{[X,Y]}$. The Jacobi identity for the three derivations $X,Y,Z$ applied to a vector field $W$ produces exactly the cyclic sum in the first Bianchi identity. For the second identity apply the same cyclic commutator identity to the operator $\nabla R$, recalling that the connection is torsion-free and metric compatible; expanding the cyclic sum of third covariant derivatives cancels the lower bracket terms. Contracting the differential identity with $g$ and using pair symmetry gives $\nabla^iR_{ij}=\frac12\nabla_jS$, which is the divergence identity for Ricci. Adding the divergence of $-\frac12Sg$ cancels the scalar derivative term and gives $\operatorname{div}G=0$.

## Worked example

If two cyclic terms of the first Bianchi identity are $2W$ and $5W$ for a fixed nonzero vector $W$, then $2W+5W+C W=0$, so the coefficient of $W$ in the third term is $C=-(2+5)=-7$. For the contracted second identity, if the scalar curvature derivative along a direction is 8, then the corresponding Ricci divergence is $8/2=4$. On a 3-manifold the algebraic count is $3^2(3^2-1)/12=72/12=6$.

## Counterexample

A connection with nonzero torsion fails the algebraic Bianchi identity in the displayed form; the cyclic sum picks up torsion terms. For example an arbitrary coordinate connection $\Gamma^k_{ij}$ not symmetric in $i,j$ gives a torsion tensor and the curvature cyclic sum equals the covariant derivative of torsion. Thus torsion-freeness is a genuine hypothesis.

## Common misconceptions

The Bianchi identities are not extra assumptions imposed on special manifolds; they follow from the definition of curvature for the Levi-Civita connection. The second identity is differential, not algebraic, and does not force the curvature components at one point to satisfy additional pointwise constraints beyond the first identity.

## Related concepts

Builds on the curvature tensor. It is used in Einstein's equations, Chern-Weil theory and the topology of characteristic classes.
