# Electric potential and conservative electrostatic fields

Every static electric field is conservative: the work done by the field when moving a test charge between two points depends only on the endpoints and never on the path taken. This path independence allows the entire three-component vector field $\mathbf{E}(\mathbf{r})$ to be encoded in a single scalar function, the electric potential $V(\mathbf{r})$. Potential differences directly measure the work per unit charge needed to transport charge across circuits, cavities and vacuum gaps, while taking the negative spatial gradient recovers the electric field vector everywhere. This scalar-potential representation holds strictly in electrostatics where $\partial\mathbf{B}/\partial t = \mathbf{0}$.

## Potential of point charges and superposition

With the zero of potential fixed at infinity ($V(\infty) = 0$), a point charge $q$ creates a scalar potential at distance $r$ equal to
$$V(r) = \frac{1}{4\pi\varepsilon_0}\frac{q}{r} = \frac{k_e q}{r}.$$
Because $V$ is a scalar, the total potential of multiple point charges is an ordinary algebraic sum $V(\mathbf{r}) = \sum_i k_e q_i / |\mathbf{r} - \mathbf{r}_i|$ with no vector components to resolve. Positive charges contribute positive potential and negative charges contribute negative potential.

## Work done moving a charge across a potential difference

Moving a test charge $q$ quasi-statically from point $A$ to point $B$ requires an external agent to do work
$$W_{\text{ext}}(A \to B) = q\bigl(V(B) - V(A)\bigr) = q\,\Delta V,$$
while the electric field itself performs work $W_{\text{elec}} = -q\,\Delta V = q\bigl(V(A) - V(B)\bigr)$. When $q$ moves freely under the electrostatic force alone, energy conservation converts lost potential energy into kinetic energy: $\Delta K = -q\,\Delta V$.

## Recovering the electric field from potential gradients

Because $dV = -\mathbf{E}\cdot d\mathbf{l}$, the electric field equals the negative gradient of the electric potential:
$$\mathbf{E} = -\nabla V = -\left(\frac{\partial V}{\partial x}\hat{\mathbf{x}} + \frac{\partial V}{\partial y}\hat{\mathbf{y}} + \frac{\partial V}{\partial z}\hat{\mathbf{z}}\right).$$
Consequently, $\mathbf{E}$ always points perpendicular to equipotential surfaces in the direction of steepest decrease in $V$. Between large parallel plates separated by $d$ with potential difference $\Delta V$, the uniform field magnitude is $E = |\Delta V|/d$.

## Definition

The electric potential difference between reference point $O$ and point $\mathbf{r}$ is defined by the path-independent line integral
$$V(\mathbf{r}) - V(O) = -\int_O^{\mathbf{r}} \mathbf{E}(\mathbf{r}') \cdot d\mathbf{l}'.$$
Potential $V$ has SI unit volt ($\text{V} = \text{J/C} = \text{kg}\cdot\text{m}^2/(\text{s}^3\cdot\text{A})$) and dimensions $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-1}$. Only differences $\Delta V$ are physically observable; adding any constant $C$ to $V(\mathbf{r})$ leaves $\mathbf{E} = -\nabla V$ unchanged. For bounded charge distributions, the standard reference is $V(\infty) = 0$.

## Derivation

For a single point charge $q$ at the origin, $\mathbf{E} = k_e q \hat{\mathbf{r}}/r^2$ is purely radial. Along any smooth path from $r_A$ to $r_B$, the infinitesimal displacement projects onto $\hat{\mathbf{r}}$ as $\hat{\mathbf{r}} \cdot d\mathbf{l} = dr$, so
$$\int_A^B \mathbf{E}\cdot d\mathbf{l} = \int_{r_A}^{r_B} \frac{k_e q}{r^2}\,dr = k_e q\left(\frac{1}{r_A} - \frac{1}{r_B}\right).$$
Around any closed loop ($r_A = r_B$), $\oint \mathbf{E}\cdot d\mathbf{l} = 0$, which by Stokes' theorem implies $\nabla \times \mathbf{E} = \mathbf{0}$. By linear superposition, every static charge distribution satisfies $\nabla \times \mathbf{E} = \mathbf{0}$, guaranteeing the existence of a scalar potential $V$ with $\mathbf{E} = -\nabla V$. Taking the reference at $r_A \to \infty$ gives $V(r) = k_e q/r$.

## Worked example

In a region of space, the electric potential is $V(x, y) = 5x^2 - 12xy + 3y^2$ (with $V$ in volts and $x, y$ in meters). Find the electric field component $E_x$ at $(x, y) = (2\text{ m}, 1\text{ m})$ and the work done by an external agent moving a charge $q = 4\,\mu\text{C}$ from $(0, 0)$ to $(2\text{ m}, 1\text{ m})$.

1. Compute the partial derivative with respect to $x$:
$$E_x(x, y) = -\frac{\partial V}{\partial x} = -(10x - 12y).$$
At $(2, 1)$: $E_x = -(20 - 12) = -8\text{ V/m}$.
2. Evaluate potential at the endpoints: $V(0, 0) = 0\text{ V}$ and $V(2, 1) = 5(4) - 12(2)(1) + 3(1) = 20 - 24 + 3 = -1\text{ V}$.
3. External work: $W_{\text{ext}} = q\bigl(V(2, 1) - V(0, 0)\bigr) = (4 \times 10^{-6}\text{ C})(-1\text{ V}) = -4.0\,\mu\text{J}$.
Unit check: $\text{V}/\text{m} = \text{N/C}$ for $E_x$, and $\text{C}\cdot\text{V} = \text{J}$ for work.

## Limiting cases and validity

- **Infinite charge distributions:** For an infinite charged line or sheet, the integral from $\infty$ diverges logarithmically or linearly, so one must choose a finite reference point $r_0$ where $V(r_0) = 0$.
- **Time-varying magnetic fields:** When $\partial\mathbf{B}/\partial t \neq \mathbf{0}$, Faraday's law gives $\nabla \times \mathbf{E} = -\partial\mathbf{B}/\partial t \neq \mathbf{0}$; $\mathbf{E}$ is no longer conservative and cannot be written solely as $-\nabla V$.

### Common mistake

Forgetting the minus sign in $\mathbf{E} = -\nabla V$ or confusing $W_{\text{ext}} = +q\,\Delta V$ with the work done by the electric field $W_{\text{elec}} = -q\,\Delta V$. Another frequent error is treating $V = 0$ at a point as implying $\mathbf{E} = \mathbf{0}$ there; midpoint potential between $+q$ and $-q$ is zero even though $\mathbf{E}$ is large.

## Related concepts

This lesson builds on Electric field and field lines, Line integrals and Gradient of a multivariable function. It provides the foundation for Poisson and Laplace equations in electrostatics, Electrostatic potential energy and field energy density, Electrostatic equilibrium in conductors and shielding, Multipole expansion and electric dipoles, Membrane potential, Nernst and Goldman equations and Hydrogen atom energy spectrum and degeneracy.
