# Invertible group of a Banach algebra

The set of invertible elements of a unital Banach algebra forms a topological group under multiplication. It is open and contains the unit ball around the identity, so local invertibility is controlled by the Neumann series while global structure reflects the topology of the algebra.

## Open unit ball around the identity

Let $\mathbb{A}$ be a unital Banach algebra with $\|1\|=1$. The **units group** is $G(\mathbb{A})=\{u\in\mathbb{A}: u\text{ has a two-sided inverse}\}$. If $\|1-u\|<1$ then $u=1-(1-u)$ is invertible by the Neumann series, with $u^{-1}=\sum_{n=0}^{\infty}(1-u)^n$ and $\|u^{-1}\|\le1/(1-\|1-u\|)$. For $\|1-u\|=a/b=108/126=6/7$ the bound is $b/(b-a)=126/18=7$. The estimate is strict when the norm of the series is not attained; it is an upper bound, not an equality formula. More generally, if $u$ is invertible and $\|h\|<1/\|u^{-1}\|$, then $u+h=u(1+u^{-1}h)$ is invertible because $\|u^{-1}h\|<1$. Hence $G(\mathbb{A})$ is open in $\mathbb{A}$ and inversion is continuous.

## Group operation and triangular inverses

$G(\mathbb{A})$ is a group with identity 1, multiplication inherited from $\mathbb{A}$ and inverse $u\mapsto u^{-1}$.

## Theorem

Inversion reverses products: $(uv)^{-1}=v^{-1}u^{-1}$ for all $u,v\in G(\mathbb{A})$, and the map $u\mapsto u^{-1}$ is continuous.

### Proof sketch

For small $h$ the resolvent identity $(u+h)^{-1}-u^{-1}=-(u+h)^{-1}hu^{-1}$ shows that inversion is continuous at $u$.

## Worked example

In the algebra of $2\times2$ upper triangular matrices, $A=\begin{pmatrix}a&b\\0&d\end{pmatrix}$ is invertible exactly when $a\ne0$ and $d\ne0$, and then $A^{-1}=\begin{pmatrix}1/a&-b/(ad)\\0&1/d\end{pmatrix}$. With $a=7$, $b=168$ and $d=3$ the $(1,2)$ entry is $-168/(7\cdot3)=-8$. One verifies the formula by multiplying $A$ with the displayed inverse and checking that the off-diagonal entry is $a(-b/(ad))+bd^{-1}=0$.

## Components and finite-dimensional dimensions

The units group is an open subset of the ambient algebra. For the full matrix algebra $M_n(\mathbb{R})$ the group $GL_n(\mathbb{R})$ has real dimension $n^2$, and a direct product of $k$ copies has dimension $kn^2$. With $k=3$ and $n=29$ this is $3\cdot29^2=2523$. Over $\mathbb{R}$ the group $GL_n(\mathbb{R})$ has two path components distinguished by the sign of the determinant; over $\mathbb{C}$ the group $GL_n(\mathbb{C})$ is connected and its real dimension is $2n^2$. The determinant sign shows that connectedness depends on the field and not only on the dimension. In general $G(\mathbb{A})$ need not be connected or closed: for $A=\begin{pmatrix}1/n&0\\0&1\end{pmatrix}$ each $A_n$ is invertible, yet $A_n$ converges in norm to a singular matrix as $n\to\infty$.

## Counterexample

The group $G(\mathbb{R})=\mathbb{R}\setminus\{0\}$ in $M_1(\mathbb{R})=\mathbb{R}$ is disconnected: 1 cannot be joined to $-1$ by a continuous path avoiding 0. This shows $G(\mathbb{A})$ need not be connected. For non-invertibility, the sequence $A_n=\begin{pmatrix}1/n&0\\0&1\end{pmatrix}$ in $G(M_2(\mathbb{R}))$ converges to $\begin{pmatrix}0&0\\0&1\end{pmatrix}\notin G(M_2(\mathbb{R}))$, so $G(\mathbb{A})$ is open but not closed.

### Common mistake

Assuming that every nonzero element of a unital Banach algebra is invertible, or that the Neumann bound is exact. In $M_n$ singular matrices form a closed nowhere dense set, whereas in an infinite-dimensional Banach algebra the units group can still fail to be closed as the sequence above shows. Always check surjectivity of $u$ or a determinant criterion.

## Related concepts

This lesson builds on Banach algebras and is used in Spectrum of an element and Resolvent set and resolvent. It also connects to the exponential map and topological groups.
