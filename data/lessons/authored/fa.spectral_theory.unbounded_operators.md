# Unbounded operators

Unbounded operators arise as differential operators, multiplication by growing functions and generators of semigroups. They are defined only on a dense domain, and the central issues are closedness, graph norms, adjoints and self-adjoint extensions.

## Closed operators and graph norms

Let $H,K$ be Hilbert spaces and let $T:\operatorname{dom}T\subseteq H\to K$ be a linear operator with dense domain. The graph of $T$ is $\Gamma(T)=\{(x,Tx):x\in\operatorname{dom}T\}\subseteq H\oplus K$ with norm $\|(x,y)\|=(\|x\|^2+\|y\|^2)^{1/2}$. Then $T$ is **closed** when $\Gamma(T)$ is a closed subspace of $H\oplus K$; equivalently whenever $x_n\in\operatorname{dom}T$ satisfies $x_n\to x$ and $Tx_n\to y$, one has $x\in\operatorname{dom}T$ and $Tx=y$. The graph norm on $\operatorname{dom}T$ is $\|x\|_G=(\|x\|^2+\|Tx\|^2)^{1/2}$; it makes $\operatorname{dom}T$ a Hilbert space exactly when $T$ is closed. If $\|x\|=sp$ and $\|Tx\|=sq$ where $s=5$ and $(p,q)=(12,35)$ is a Pythagorean pair with hypotenuse 37, the graph norm is $5\cdot37=185$. The graph norm is strictly stronger than the original norm whenever $T$ is unbounded, and a bounded operator on all of $H$ is automatically closed because its graph is the continuous image of $H$.

## Multiplication operators and unboundedness

Let $(\Omega,\mu)$ be a measure space and let $f:\Omega\to\mathbb{C}$ be measurable.

## Theorem

The multiplication operator $M_f$ on $L^2(\Omega,\mu)$ has domain $\operatorname{dom}M_f=\{g\in L^2:fg\in L^2\}$, which is always dense.

### Proof sketch

The sets where $|f|\le N$ increase to $\Omega$, so the truncated functions $g\mathbf{1}_{|f|\le N}$ are in the domain and converge to $g$ in $L^2$.

The operator $M_f$ is closed, is bounded iff $f\in L^\infty$, and then $\|M_f\|=\|f\|_\infty$. It is self-adjoint iff $f$ is real-valued almost everywhere.

## Worked example

For the multiplication operator by $f(t)=a t$ on $L^2(0,b)$ with $a=4$ and $b=9$ the essential supremum of $|f|$ is $a b=36$, so the norm of the bounded multiplication operator is 36; on $L^2(\mathbb{R})$ multiplication by $t$ is unbounded because its essential supremum is infinite. Its spectrum is the essential range of $f$, and $M_f$ has an eigenvalue $\lambda$ only when the level set $\{f=\lambda\}$ has positive measure.

## Adjoints, deficiency indices and extensions

For a densely defined operator $T$ its adjoint has domain $\operatorname{dom}T^*=\{y\in K:\exists z\in H\text{ with }\langle Tx,y\rangle=\langle x,z\rangle\ \forall x\in\operatorname{dom}T\}$ and $T^*y=z$. Then $T\subseteq T^*$ iff $T$ is symmetric. A closed symmetric operator has deficiency indices $m=\dim\ker(T^*-iI)$ and $n=\dim\ker(T^*+iI)$ and admits a self-adjoint extension iff $m=n$; it is self-adjoint iff $m=n=0$. The minimal operator $d^n/dx^n$ on an interval with domain $C_c^\infty$ has deficiency indices $(n,n)$, so its deficiency sum is $2n$. A direct sum of $k=10$ copies with $n=4$ has deficiency sum $2\cdot10\cdot4=80$. Choosing a self-adjoint domain amounts to choosing boundary conditions; the differential expression alone does not determine a self-adjoint operator.

## Counterexample

Let $H=\ell^2$ with domain $D$ equal to the finite linear combinations of the standard basis vectors, which is dense in $\ell^2$. Define $T(\sum_{k=1}^N a_k e_k)=(\sum_{k=1}^N a_k)e_1$. Then $T$ is unbounded: the unit vector $x_N=N^{-1/2}\sum_{k=1}^N e_k$ has $\|Tx_N\|=\sqrt N\to\infty$. Moreover $T$ is not closable: the vectors $y_N=N^{-1}\sum_{k=1}^N e_k$ satisfy $\|y_N\|^2=1/N\to0$ and $\|Ty_N-e_1\|=0$, so the closure of the graph would contain both $(0,0)$ and $(0,e_1)$. Hence not every densely defined operator has a closure or a dense adjoint domain.

### Common mistake

Treating an unbounded operator as if it were defined and bounded on the whole Hilbert space, or forgetting the domain when writing adjoints and products. An unbounded operator is a pair $(T,\operatorname{dom}T)$; changing the domain can change symmetry, closedness and self-adjointness.

## Related concepts

This lesson builds on Adjoint operators, Symmetric operators and domain conditions and Hilbert-space geometry. It prepares Stone's theorem, spectral theorem for unbounded self-adjoint operators and strongly continuous semigroups.
