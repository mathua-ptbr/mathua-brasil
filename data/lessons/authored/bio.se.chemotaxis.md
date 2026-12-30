# Keller-Segel chemotaxis and cellular aggregation

Cells such as bacteria and slime molds move toward chemical attractants they themselves secrete. On one hand diffusion spreads the cell density; on the other chemotaxis concentrates cells toward higher attractant. The Keller-Segel model captures this competition and predicts a critical mass below which cells disperse and above which density can concentrate without bound in two dimensions.

## Model assumptions

Let $\rho(x,t)\ge 0$ be cell density and $c(x,t)\ge 0$ the chemoattractant concentration in $\mathbb{R}^2$. The Keller-Segel equations are $\partial_t\rho=D\Delta\rho-\chi\nabla\cdot(\rho\nabla c)$ and $\partial_t c=D_c\Delta c+k\rho-\mu c$, or in the parabolic-elliptic simplification $0=D_c\Delta c+k\rho-\mu c$. Parameters are cell diffusivity $D>0$, chemotactic sensitivity $\chi>0$, attractant diffusivity $D_c>0$, production $k>0$ and decay $\mu\ge 0$. The model assumes continuum densities, isotropic diffusion and a linear chemotactic flux $J=-\chi\rho\nabla c$ and neglects cell growth and death over the aggregation timescale.

## Keller-Segel chemotaxis model

The cell equation is $\partial_t\rho=D\Delta\rho-\chi\nabla\cdot(\rho\nabla c)$. The first term is Fickian diffusion down the cell density gradient. The second is chemotaxis: cells move up the attractant gradient with flux $-\chi\rho\nabla c$, and the negative divergence makes them accumulate where $-\nabla\cdot J_{\text{chemo}}=\chi\nabla\cdot(\rho\nabla c)$ is positive. The attractant equation balances diffusion $D_c\Delta c$, production $k\rho$ by cells and linear degradation $-\mu c$. At an isolated peak of attractant the gradient points inward, so chemotactic flux enters the peak and can sharpen cell density. Diffusion opposes localization by smoothing the cell peak. Spatial gradients must exist for chemotaxis to act; uniform attractant produces zero directed flux because $\nabla c=0$.

## Derivation

### Critical mass in two dimensions

Consider the parabolic-elliptic version with $D_c\Delta c=\mu c-k\rho$ away from point sources. Taking the divergence of the flux balance and rescaling identifies radial stationary profiles with a singular kernel. In two dimensions the fundamental solution of the Laplacian is logarithmic and the competition between diffusion and chemotaxis defines a critical mass $M_c=\frac{8\pi D}{\chi}$ in the whole-plane classical Keller-Segel model. If the total cell mass $M=\int\rho\,dx$ is below $M_c$, solutions remain global and spread or settle for suitable data; if $M>M_c$, attractive chemotaxis can overwhelm diffusion and blow up in finite time in the ideal model. Increasing $D$ raises $M_c$ because diffusion disperses more strongly; increasing $\chi$ lowers $M_c$ because chemotactic attraction is stronger. The factor $8\pi$ comes from the two-dimensional logarithmic kernel and is specific to the classical model variant.

## Chemotactic Peclet number

To compare directed chemotactic transport with diffusive transport across a length scale $L$, form the dimensionless ratio $Pe=\frac{\chi\rho L}{D}$ using a characteristic cell density $\rho$, length $L$ and sensitivity $\chi$. In a scaling where chemotactic drift speed is $\chi|\nabla c|$ with gradient scale $\Delta c/L$, the ratio of advective-like chemotactic flux $\chi\rho|\nabla c|$ to diffusive flux $D\rho/L$ reduces to a chemotactic Peclet number when expressed with an appropriate gradient factor. In this lesson we use the operational definition $Pe=\chi\rho L/D$ for a gradient of magnitude $L^{-1}$ in scaled units. Values $Pe\ll 1$ mean diffusion dominates and cells remain dispersed; values $Pe\gg 1$ mean directed chemotaxis dominates over the chosen length. At $Pe=1$ the two transport mechanisms are comparable.

## Worked example

Take $D=4$, $\chi=2$, $\rho=10$ and a gradient magnitude $g=3$ in compatible units. The chemotactic flux magnitude is $|J|=\chi\rho g=2\cdot 10\cdot 3=60$. The critical mass in two dimensions is $M_c=\frac{8\pi D}{\chi}=\frac{8\cdot 3.1416\cdot 4}{2}\approx 50.27$. If a colony of mass $M=30$ is below this threshold, diffusion dominates globally in the ideal model; if $M=80$ exceeds it, the ideal model predicts possible aggregation and finite-time concentration of mass. With length $L=5$, the Peclet number is $Pe=\chi\rho L/D=2\cdot 10\cdot 5/4=25\gg 1$, indicating directed chemotaxis dominates over that length scale.

## Counterexample and limitations

The critical mass $M_c=8\pi D/\chi$ depends on the dimension, the precise model form and the definition of the attractant kernel. In three dimensions the Laplacian kernel is different and the threshold behavior changes. In a bounded domain with no-flux boundary conditions, the parabolic-elliptic system has a critical mass tied to the domain geometry and steady states exist even when total mass is large because boundary constraints prevent blowup. The linear flux law $J=-\chi\rho\nabla c$ fails at receptor saturation or very steep gradients. Finally, finite-time blowup is a mathematical feature of the continuum model, not literal infinite density in tissue, where excluded volume, cell death and nonlinear saturation regularize it.

### Common mistake

Students often think chemotaxis moves cells down the gradient or along the gradient of cell density. Cells move up the attractant gradient; the flux is proportional to $-\rho\nabla c$. Another mistake is to use $M_c=8\pi\chi/D$, inverting the dependence on diffusion and sensitivity; stronger diffusion should make aggregation harder and raise $M_c$. Finally, they may treat $Pe$ as a fixed parameter independent of scale; it changes with the chosen density and length.

## Related concepts

This lesson builds on Fisher-KPP diffusion and divergence. It leads to pattern formation, developmental morphogenesis and mathematical models of cell sorting.
