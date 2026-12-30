# Dielectric polarization and bound charges

Insulators lack free conduction electrons, yet their molecules still respond to electric fields: electron clouds shift relative to nuclei (electronic polarization) and permanent molecular dipoles twist toward the field (orientational polarization). Macroscopically, this collective response is described by the polarization vector $\mathbf{P}(\mathbf{r})$, the electric dipole moment per unit volume. Remarkably, the macroscopic electric field created by a polarized dielectric is mathematically identical to the vacuum field of two effective charge distributions: a bound surface charge density $\sigma_b$ where dipole chains terminate at boundaries and a bound volume charge density $\rho_b$ where polarization varies spatially inside the material.

## Surface bound charge density from polarization

At the boundary of a polarized dielectric with outward unit normal $\hat{\mathbf{n}}$, uncompensated tips of microscopic dipoles create a bound surface charge density
$$\sigma_b = \mathbf{P} \cdot \hat{\mathbf{n}}.$$
Where $\mathbf{P}$ points out of the dielectric, positive dipole ends accumulate ($\sigma_b > 0$); where $\mathbf{P}$ enters the dielectric, negative ends appear ($\sigma_b < 0$).

## Volume bound charge density from polarization divergence

Whenever the polarization vector $\mathbf{P}(\mathbf{r})$ is spatially nonuniform, adjacent molecular dipoles fail to cancel one another inside the bulk, leaving a net bound volume charge density
$$\rho_b = -\nabla \cdot \mathbf{P}.$$
In Cartesian coordinates, $\rho_b = -(\partial P_x/\partial x + \partial P_y/\partial y + \partial P_z/\partial z)$. Inside a uniformly polarized slab ($\mathbf{P} = \text{const}$), $\rho_b = 0$ identically and all bound charge resides on the outer faces.

## Total dipole moment and bound-charge neutrality

For an electrically neutral dielectric of volume $\mathcal{V}$, polarization merely shifts bound charges over atomic distances without creating or destroying net charge. Consequently, the total bound charge always sums to zero:
$$Q_{b,\text{tot}} = \oint_{\partial\mathcal{V}} \sigma_b\,dA + \int_{\mathcal{V}} \rho_b\,d\tau = \oint_{\partial\mathcal{V}} \mathbf{P}\cdot d\mathbf{A} - \int_{\mathcal{V}} (\nabla\cdot\mathbf{P})\,d\tau = 0.$$
Meanwhile, the total dipole moment of the body is $\mathbf{p}_{\text{tot}} = \int_{\mathcal{V}} \mathbf{P}\,d\tau$, which reduces to $p_{\text{tot}} = P\mathcal{V}$ for uniform polarization.

## Definition

Polarization $\mathbf{P}(\mathbf{r}) = d\mathbf{p}/d\tau$ is the electric dipole moment per unit volume, with SI unit coulomb per square meter ($\text{C/m}^2$, dimension $\text{I}\cdot\text{T}\cdot\text{L}^{-2}$). Notice $\mathbf{P}$ carries the exact same units as surface charge density $\sigma_b$. Bound volume charge density $\rho_b$ has SI unit $\text{C/m}^3$. The outward unit normal $\hat{\mathbf{n}}$ always points from the dielectric interior into the exterior region, fixing the signs of $\sigma_b = \mathbf{P}\cdot\hat{\mathbf{n}}$ and $\rho_b = -\nabla\cdot\mathbf{P}$.

## Derivation

Each volume element $d\tau'$ inside a polarized body $\mathcal{V}$ acts as a dipole $d\mathbf{p} = \mathbf{P}(\mathbf{r}')\,d\tau'$ producing electrostatic potential at field point $\mathbf{r}$:
$$V(\mathbf{r}) = \frac{1}{4\pi\varepsilon_0}\int_{\mathcal{V}} \frac{\mathbf{P}(\mathbf{r}')\cdot\hat{\boldsymbol{\mathcal{R}}}}{\mathcal{R}^2}\,d\tau' = \frac{1}{4\pi\varepsilon_0}\int_{\mathcal{V}} \mathbf{P}(\mathbf{r}')\cdot \nabla'\left(\frac{1}{\mathcal{R}}\right)d\tau',$$
where $\boldsymbol{\mathcal{R}} = \mathbf{r} - \mathbf{r}'$. Integrating by parts with the vector identity $\nabla'\cdot(\mathbf{P}/\mathcal{R}) = (\nabla'\cdot\mathbf{P})/\mathcal{R} + \mathbf{P}\cdot\nabla'(1/\mathcal{R})$ and applying the divergence theorem yields
$$V(\mathbf{r}) = \frac{1}{4\pi\varepsilon_0}\oint_{\partial\mathcal{V}} \frac{\mathbf{P}(\mathbf{r}')\cdot\hat{\mathbf{n}}'}{\mathcal{R}}\,dA' + \frac{1}{4\pi\varepsilon_0}\int_{\mathcal{V}} \frac{-\nabla'\cdot\mathbf{P}(\mathbf{r}')}{\mathcal{R}}\,d\tau'.$$
Comparing with the vacuum potential of surface and volume charge densities directly identifies $\sigma_b = \mathbf{P}\cdot\hat{\mathbf{n}}$ and $\rho_b = -\nabla\cdot\mathbf{P}$.

## Worked example

A dielectric sphere of radius $R = 0.20\text{ m}$ carries a radially directed polarization $\mathbf{P}(\mathbf{r}) = k\mathbf{r}$ with $k = 5.0\text{ mC/m}^3 = 5.0 \times 10^{-3}\text{ C/m}^3$. Compute $\rho_b$, $\sigma_b$ at $r = R$ and verify that total bound charge vanishes.

1. Compute the divergence in Cartesian coordinates ($\mathbf{r} = x\hat{\mathbf{x}} + y\hat{\mathbf{y}} + z\hat{\mathbf{z}}$ gives $\nabla\cdot\mathbf{r} = 3$):
$$\rho_b = -\nabla\cdot(k\mathbf{r}) = -3k = -15.0\text{ mC/m}^3.$$
2. Evaluate surface bound charge density on $r = R$ with outward normal $\hat{\mathbf{n}} = \hat{\mathbf{r}}$:
$$\sigma_b = \mathbf{P}(R)\cdot\hat{\mathbf{r}} = k R = (5.0\text{ mC/m}^3)(0.20\text{ m}) = +1.00\text{ mC/m}^2.$$
3. Check neutrality: $Q_{b,\text{vol}} = \rho_b(\frac{4}{3}\pi R^3) = -4\pi k R^3$; $Q_{b,\text{surf}} = \sigma_b(4\pi R^2) = +4\pi k R^3$, so $Q_{b,\text{vol}} + Q_{b,\text{surf}} = 0$.
Unit check: $(\text{C/m}^3)\cdot\text{m} = \text{C/m}^2$.

## Limiting cases and validity

- **Uniform polarization limit ($\mathbf{P} = P_0\hat{\mathbf{z}}$):** $\nabla\cdot\mathbf{P} = 0$, so $\rho_b = 0$ everywhere inside; only $\sigma_b = P_0\cos\theta$ appears on the surface (producing a uniform depolarization field $-P_0/(3\varepsilon_0)\hat{\mathbf{z}}$ inside a uniformly polarized sphere).
- **Continuum averaging scale:** Treating $\mathbf{P}$ as a smooth vector field is valid only over macroscopic volumes containing many molecules (length scales $\gg 10^{-9}\text{ m}$); at atomic distances discrete molecular fields dominate.

### Common mistake

Dropping the minus sign in $\rho_b = -\nabla\cdot\mathbf{P}$ or forgetting that $\nabla\cdot(r\hat{\mathbf{r}}) = 3$ in three dimensions (not 1), which breaks the exact cancellation between volume and surface bound charges.

## Related concepts

This lesson builds on Multipole expansion and electric dipoles and Divergence. It provides the foundation for Electric displacement D and linear dielectrics.
