# Community Jacobian matrix and local ecological stability

Linearizing a multispecies ecological model around an equilibrium yields the community Jacobian matrix. Its eigenvalues determine whether small perturbations grow or decay. For two species the trace and determinant decide local stability without computing eigenvalues explicitly: negative trace and positive determinant place both eigenvalues in the left half-plane.

## Model assumptions

Let $\mathbf{x}(t)\in\mathbb{R}^n$ be species abundances near an equilibrium $\mathbf{x}^*$ where the vector field $\mathbf{f}(\mathbf{x}^*)=\mathbf{0}$. Write $\mathbf{x}=\mathbf{x}^*+\mathbf{u}$ with $|\mathbf{u}|$ small. The linearization is $\dot{\mathbf{u}}=J\mathbf{u}$ where $J_{ij}=\partial f_i/\partial x_j$ evaluated at $\mathbf{x}^*$. For two species $J=\begin{pmatrix}j_{11}&j_{12}\\j_{21}&j_{22}\end{pmatrix}$ has constant entries if the equilibrium is fixed. Local asymptotic stability means every eigenvalue has strictly negative real part.

## Community Jacobian and linearization

For two species with equations $\dot x_1=f_1(x_1,x_2)$ and $\dot x_2=f_2(x_1,x_2)$ the Jacobian at equilibrium is $J=\begin{pmatrix}\partial f_1/\partial x_1&\partial f_1/\partial x_2\\\partial f_2/\partial x_1&\partial f_2/\partial x_2\end{pmatrix}$. Its trace is $T=j_{11}+j_{22}$ and its determinant is $D=j_{11}j_{22}-j_{12}j_{21}$. The characteristic polynomial is $\lambda^2-T\lambda+D=0$. In a common ecological sign pattern the diagonal entries are negative ($j_{11}=-a$, $j_{22}=-d$ with $a,d>0$) representing self-regulation, while off-diagonal entries can be positive or negative depending on whether the interaction is mutualistic, competitive or predator-prey. The linearization predicts local behavior only sufficiently close to the equilibrium.

## Trace and determinant stability criteria

The eigenvalues of a two-by-two matrix satisfy $\lambda_{1,2}=\frac{T\pm\sqrt{T^2-4D}}{2}$. If $T<0$ and $D>0$ both eigenvalues have negative real part, so the equilibrium is locally asymptotically stable. For our sign pattern $J=\begin{pmatrix}-a&b\\c&-d\end{pmatrix}$ with $a,b,c,d>0$ the trace is $T=-(a+d)<0$ automatically and the determinant is $D=ad-bc$. Therefore stability reduces to $ad>bc$: intraspecific self-limitation must dominate the product of interspecific interaction strengths. If $D<0$ the eigenvalues are real of opposite sign, giving a saddle. If $T>0$ and $D>0$ the equilibrium is unstable. When $T=0$ and $D>0$ eigenvalues are pure imaginary and linearization predicts neutral cycling.

## Derivation

### Eigenvalues and dominant decay rate

When stability holds the eigenvalue with real part closest to zero controls the slowest decay of perturbations. For $J=\begin{pmatrix}-a&b\\c&-d\end{pmatrix}$ the discriminant is $T^2-4D=(a+d)^2-4(ad-bc)=(a-d)^2+4bc>0$ when $b,c>0$, so eigenvalues are real and distinct. The larger eigenvalue is $\lambda_{1}=\frac{-(a+d)+\sqrt{(a-d)^2+4bc}}{2}$ and the smaller is $\lambda_2=\frac{-(a+d)-\sqrt{(a-d)^2+4bc}}{2}$. Because $\lambda_1$ is closer to zero, a generic perturbation decays like $e^{\lambda_1 t}$. If $b$ or $c$ is zero the formulas still apply and eigenvalues become $-a$ and $-d$. A community with weak self-regulation and strong mutualistic coupling can have $bc>ad$, flipping the determinant negative and destabilizing the equilibrium.

## Worked example

Take $J=\begin{pmatrix}-6&2\\3&-8\end{pmatrix}$. The trace is $T=-6-8=-14$ and the determinant is $D=6\cdot 8-2\cdot 3=48-6=42$. Both $T<0$ and $D>0$, so the equilibrium is locally stable. The discriminant is $T^2-4D=196-168=28$, with $\sqrt{28}\approx 5.292$. The eigenvalues are $\lambda_1=(-14+5.292)/2\approx -4.354$ and $\lambda_2=(-14-5.292)/2\approx -9.646$. A perturbation decays asymptotically like $e^{-4.354 t}$ in the slow direction.

## Counterexample and limitations

Trace and determinant criteria are local and linear: they say nothing about stability far from equilibrium or about coexistence of multiple equilibria. If $T=0$ and $D>0$ the linearization is a center, and nonlinear terms determine whether the equilibrium is stable or unstable, as in Lotka-Volterra with no self-limitation. The formula assumes a smooth vector field and a hyperbolic equilibrium; if an eigenvalue has zero real part linearization is inconclusive. Also, entries must be evaluated at the actual equilibrium, not at arbitrary populations.

### Common mistake

Students often check only that diagonal entries are negative and conclude stability, ignoring off-diagonal coupling. A matrix with negative diagonal can still be unstable if $bc>ad$ so that $D<0$ and a saddle appears. Another mistake is to use the trace and determinant criterion for matrices larger than two by two; for three or more species all eigenvalues must be checked even though trace must be negative and determinant signs alternate with stability (Routh-Hurwitz conditions).

## Related concepts

This lesson builds on Lotka-Volterra competition and linear stability. It leads to May's random matrix bound and to spatial Turing instability.
