# Uniqueness theorems for electrostatic potentials

Solving Poisson's or Laplace's equation analytically is often difficult, yet guessing or constructing a solution through symmetry, separation of variables or image charges works reliably only if we know the answer is unique. The electrostatic uniqueness theorems guarantee that once the volume charge density $\rho$ inside a region $\Omega$ and the appropriate boundary data on $\partial\Omega$ are specified, at most one potential or electric field satisfies the governing equations. Consequently, any solution found by any method that obeys the PDE and boundary conditions is guaranteed to be the exact physical solution.

## Mean-value property of harmonic potentials

When $\rho = 0$ inside a region $\Omega$, every solution to Laplace's equation obeys the spherical mean-value theorem: the potential at the center of any sphere completely contained in $\Omega$ equals the average of $V$ over the spherical surface. In two dimensions, the same property holds over circles; on a uniform grid it implies each interior harmonic value equals the mean of its symmetric neighbors. No strict maximum or minimum can appear in the interior.

## Dirichlet potential inside a conducting cavity with fixed boundary

The first uniqueness theorem states that specifying $V$ everywhere on the boundary $\partial\Omega$ (Dirichlet data) fixes $V(\mathbf{r})$ uniquely throughout $\Omega$. Between concentric conducting spheres at $r = a$ ($V = V_a$) and $r = b$ ($V = V_b$) with no interior charge, the unique radial harmonic solution $V(r) = A + B/r$ is completely fixed by the two boundary values:
$$V(r) = \frac{b V_b - a V_a}{b - a} + \frac{ab(V_a - V_b)}{(b - a)\,r}.$$
If an empty cavity is enclosed by a single conductor at uniform potential $V_0$, then $V(\mathbf{r}) \equiv V_0$ is the unique interior solution.

## Neumann flux consistency and scaling with total conductor charge

The second uniqueness theorem states that in a volume $\Omega$ surrounded by conductors and containing specified charge density $\rho$, specifying the total charge $Q_k$ on each conductor (or equivalently the normal derivative $\partial V/\partial n = -\mathbf{E}\cdot\hat{\mathbf{n}}$ on $\partial\Omega$, Neumann data) uniquely determines the electric field $\mathbf{E}$ everywhere in $\Omega$ and fixes $V$ up to an additive constant. Global flux consistency requires $\oint_{\partial\Omega} (\partial V/\partial n)\,dA = -Q_{\text{enc}}/\varepsilon_0$.

## Definition

Let $\Omega \subset \mathbb{R}^3$ be a connected bounded domain with boundary $\partial\Omega$ and outward unit normal $\hat{\mathbf{n}}$. A **Dirichlet boundary condition** prescribes $V|_{\partial\Omega} = f$, while a **Neumann boundary condition** prescribes $\partial V/\partial n|_{\partial\Omega} = \nabla V \cdot \hat{\mathbf{n}} = g$. Potential $V$ has SI unit $\text{V}$, normal derivative $\partial V/\partial n$ has unit $\text{V/m}$ and total boundary flux $\oint_{\partial\Omega} \mathbf{E}\cdot d\mathbf{A}$ has unit $\text{V}\cdot\text{m}$.

## Derivation

Suppose two potentials $V_1$ and $V_2$ both satisfy Poisson's equation $\nabla^2 V_1 = \nabla^2 V_2 = -\rho/\varepsilon_0$ in $\Omega$. Define their difference $W = V_1 - V_2$ and difference field $\mathbf{E}_W = -\nabla W$; then $\nabla^2 W = 0$ in $\Omega$. Apply the divergence theorem to the vector field $W\nabla W$:
$$\int_\Omega \nabla\cdot(W\nabla W)\,d\tau = \oint_{\partial\Omega} W (\nabla W \cdot \hat{\mathbf{n}})\,dA.$$
Expanding $\nabla\cdot(W\nabla W) = |\nabla W|^2 + W\nabla^2 W$ and using $\nabla^2 W = 0$ leaves Green's first identity:
$$\int_\Omega |\nabla W|^2\,d\tau = \oint_{\partial\Omega} W \frac{\partial W}{\partial n}\,dA.$$
- Under Dirichlet data ($V_1 = V_2$ on $\partial\Omega$), $W = 0$ on $\partial\Omega$, so $\int_\Omega |\nabla W|^2\,d\tau = 0 \implies \nabla W = \mathbf{0}$ everywhere, hence $W \equiv 0$ and $V_1 \equiv V_2$.
- Under conductor-charge data (each conductor $k$ is an equipotential so $W = c_k$ on $S_k$, and $\oint_{S_k} \frac{\partial W}{\partial n}\,dA = -\Delta Q_k/\varepsilon_0 = 0$), the surface integral vanishes again, forcing $\nabla W = \mathbf{0}$ and $\mathbf{E}_1 \equiv \mathbf{E}_2$.

## Worked example

Two concentric spherical conducting shells of radii $a = 0.10\text{ m}$ and $b = 0.30\text{ m}$ enclose a charge-free vacuum gap and are held at $V_a = 120\text{ V}$ and $V_b = 40\text{ V}$. Find the unique potential at $r = 0.15\text{ m}$.

1. Try the spherically symmetric harmonic form $V(r) = A + B/r$, which satisfies $\nabla^2 V = 0$ for $a < r < b$.
2. Fit the Dirichlet boundary conditions:
$$A + \frac{B}{0.10} = 120, \qquad A + \frac{B}{0.30} = 40.$$
Subtracting gives $B(10 - 10/3) = 80 \implies \frac{20}{3}B = 80 \implies B = 12\text{ V}\cdot\text{m}$ and $A = 40 - 12/0.30 = 0\text{ V}$.
3. By the first uniqueness theorem, $V(r) = 12/r$ is the sole physical solution. At $r = 0.15\text{ m}$:
$$V(0.15) = \frac{12\text{ V}\cdot\text{m}}{0.15\text{ m}} = 80\text{ V}.$$
Unit check: $(\text{V}\cdot\text{m})/\text{m} = \text{V}$.

## Limiting cases and validity

- **Unbounded domains ($r \to \infty$):** Uniqueness on $\mathbb{R}^3$ requires a decay condition at infinity ($V(\mathbf{r}) \to 0$ as $r \to \infty$); otherwise adding a uniform field $-E_0 z$ still solves $\nabla^2 V = 0$.
- **Overdetermined Cauchy data:** Specifying both $V$ and $\partial V/\partial n$ arbitrarily on the same closed boundary generally has no solution because Dirichlet data alone already fixes $\partial V/\partial n$.

### Common mistake

Assuming uniqueness allows one to prescribe both the potential and the normal electric field independently on a closed conductor boundary, or forgetting that Neumann data leaves an arbitrary global voltage offset $V \to V + C$ undetermined.

## Related concepts

This lesson builds on Poisson and Laplace equations in electrostatics and Electrostatic equilibrium in conductors and shielding. It provides the foundation for Method of images in electrostatics.
