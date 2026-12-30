# Constitutive modeling and frame indifference

Constitutive equations close the conservation laws by relating stress to deformation or deformation rate. Material response must not depend on the observer's rigid motion, which is the principle of material frame indifference. For a Newtonian fluid, stress depends linearly on the rate-of-strain tensor, which is objective, and never on the spin tensor, which depends on rotation. For viscoelastic fluids, objective time derivatives such as the upper-convected derivative are required so that a rigidly rotating fluid carries a constant stress tensor in the material frame.

## Newtonian stress from the rate-of-strain tensor

An isotropic Newtonian fluid has stress $\sigma_{ij} = -p\delta_{ij} + 2\mu D_{ij}$ with $D_{ij} = \frac{1}{2}(\partial u_i/\partial x_j + \partial u_j/\partial x_i)$. In shear with $\partial u/\partial y = 20\text{ s}^{-1}$ and $\partial v/\partial x = 10\text{ s}^{-1}$, the shear component is $\tau_{xy} = \mu(20+10)$. With viscosity $500\text{ mPa s}$, $\tau_{xy} = 0.5(30) = 15.0\text{ Pa}$. The symmetric form guarantees objectivity: replacing the velocity field by one with added rigid rotation changes the spin but leaves D unchanged.

## Isotropic invariants and frame indifference

A frame-indifferent scalar constitutive response must be built from objective invariants of the tensor argument. For a symmetric rate-of-strain tensor $\mathbf{D}$, the norm $\sqrt{\mathbf{D}:\mathbf{D}}$ is unchanged by an orthogonal rotation $\mathbf{Q}$ because $\mathbf{Q}\mathbf{D}\mathbf{Q}^T : \mathbf{Q}\mathbf{D}\mathbf{Q}^T = \mathbf{D}:\mathbf{D}$. For $\mathbf{D} = [[0.4, 0.2],[0.2, 0.3]]\text{ s}^{-1}$, $\mathbf{D}:\mathbf{D} = 0.16 + 0.09 + 2(0.04) = 0.33$, so the norm is $0.574\text{ s}^{-1}$. A constitutive law may depend on principal invariants such as trace, second invariant and determinant of D without referencing coordinate axes.

## Objective derivatives and normal stress

For a viscoelastic fluid, a naive time derivative of stress is not objective because a rotating observer adds a spin term. The upper-convected derivative $\overset{\nabla}{\boldsymbol{\tau}} = D\boldsymbol{\tau}/Dt - (\nabla\mathbf{u})\boldsymbol{\tau} - \boldsymbol{\tau}(\nabla\mathbf{u})^T$ removes this dependence. The Oldroyd-B model with viscosity $\mu$ and relaxation time $\lambda$ predicts a first normal stress difference in steady shear,
$$N_1 = \sigma_{xx} - \sigma_{yy} = 2\mu\lambda\dot\gamma^2.$$
For $\mu = 100\text{ mPa s}$, $\lambda = 0.5\text{ s}$ and $\dot\gamma = 2\text{ s}^{-1}$, $N_1 = 2(0.1)(0.5)(4) = 0.40\text{ Pa}$. A Newtonian fluid with $\lambda = 0$ has $N_1 = 0$ and produces no normal stress difference in simple shear.

## Definitions and governing equations

Constitutive relations close the balance laws by specifying how stress responds to kinematic variables. The principle of material frame indifference requires that for any time-dependent rigid rotation $\mathbf{x}^*(\mathbf{x},t) = \mathbf{Q}(t)\mathbf{x} + \mathbf{c}(t)$ with $\mathbf{Q}\mathbf{Q}^T = \mathbf{I}$, the constitutive law has the same form in both frames. A scalar constitutive function $f$ must satisfy objectivity; a second-order stress must transform as $\boldsymbol{\sigma}^* = \mathbf{Q}\boldsymbol{\sigma}\mathbf{Q}^T$. The rate-of-strain tensor $\mathbf{D}$ transforms as $\mathbf{Q}\mathbf{D}\mathbf{Q}^T$, while the spin tensor $\mathbf{\Omega}$ transforms with an extra spin term $\dot{\mathbf{Q}}\mathbf{Q}^T$, so a constitutive law for stress may depend on D but not on $\mathbf{\Omega}$ unless it depends on spin only through objective combinations. For an isotropic Newtonian fluid, isotropy plus linearity in D forces $\boldsymbol{\sigma} = -p\mathbf{I} + \lambda(\operatorname{tr}\mathbf{D})\mathbf{I} + 2\mu\mathbf{D}$ with shear viscosity $\mu$ and bulk viscosity; for incompressible flow $\operatorname{tr}\mathbf{D} = 0$ and only $2\mu\mathbf{D}$ remains. Higher-order and viscoelastic models replace the material derivative with objective convected derivatives such as the upper-convected derivative defined above, which leads to normal stress differences in shear.

## Derivation

A constitutive relation must be built from kinematic tensors that transform homogeneously under frame changes. The velocity gradient $\mathbf{L} = \mathbf{D} + \mathbf{\Omega}$ contains the spin $\mathbf{\Omega}$, which is not objective: under a time-dependent rotation it acquires an extra term $\dot{\mathbf{Q}}\mathbf{Q}^T$. Combining L and L^T cancels that term, leaving symmetric $\mathbf{D}$ objective. For an isotropic tensor function that is linear in D, representation theorems give $\sigma_{ij} = -p\delta_{ij} + c_1 D_{ij} + c_2 D_{kk}\delta_{ij}$; the coefficient $2\mu$ of the deviatoric part is the shear viscosity. In simple shear $u = \dot\gamma y$, $D_{xy} = \dot\gamma/2$, so $\tau_{xy} = 2\mu D_{xy} = \mu\dot\gamma$. Applying the naive derivative $D\tau/Dt$ to a stress tensor that is constant in the material frame gives zero in that frame, but an observer rotating with the fluid would compute a nonzero derivative from the changing components; subtracting the spin terms $\boldsymbol{\Omega}\boldsymbol{\tau} - \boldsymbol{\tau}\boldsymbol{\Omega}$ restores objectivity. Solving the resulting Oldroyd-B constitutive equation in steady shear gives $\tau_{xx} - \tau_{yy} = 2\mu\lambda\dot\gamma^2$.

## Worked example

A Newtonian fluid has $\mu = 500\text{ mPa s}$ and velocity gradients $\partial u/\partial y = 20\text{ s}^{-1}$ and $\partial v/\partial x = 10\text{ s}^{-1}$. Find its shear stress and the Frobenius norm invariant for $\mathbf{D} = [[0.4,0.2],[0.2,0.3]]\text{ s}^{-1}$. Then find $N_1$ for Oldroyd-B with $\mu = 100\text{ mPa s}$, $\lambda = 0.5\text{ s}$ and $\dot\gamma = 2\text{ s}^{-1}$.
1. Shear stress: $\tau_{xy} = \mu(\partial_y u + \partial_x v) = 0.5(20+10) = 15.0\text{ Pa}$.
2. Norm: $\mathbf{D}:\mathbf{D} = 0.4^2 + 0.3^2 + 2(0.2)^2 = 0.33$, so $\sqrt{\mathbf{D}:\mathbf{D}} = 0.574\text{ s}^{-1}$.
3. Normal stress difference: $N_1 = 2\mu\lambda\dot\gamma^2 = 2(0.1)(0.5)(2^2) = 0.40\text{ Pa}$.
The Newtonian result depends only on the symmetric velocity gradient, while the Oldroyd-B normal stress requires relaxation time and shear rate squared.

## Counterexample

A student rotates a sheared fluid rigidly and expects the shear stress to rotate with it. For a Newtonian fluid, adding rigid-body rotation contributes only to the spin part of the velocity gradient, while D remains unchanged in the rotating frame; if the observer rotates with the fluid, the stress components in that rotating coordinate frame remain constant because the material is isotropic and stress is objective. A constitutive law that depended directly on the antisymmetric velocity gradient would predict spurious stress changes under rotation, contradicting frame indifference. This counterexample shows why a naive relation such as $\tau \propto \partial u/\partial y - \partial v/\partial x$ cannot describe a simple fluid.

## Common mistake

Confusing the velocity gradient with the rate-of-strain tensor is the main source of nonobjective constitutive models. Another error is to assume Newtonian fluids have zero normal stress difference under shear; in simple shear with no normal stress boundary condition, the normal components may include isotropic pressure, but the deviatoric normal stress differences vanish for a Newtonian fluid. Finally, forgetting the factor of two when converting $D_{xy}$ to engineering shear rate produces a factor-of-two error in viscosity and stress.

## Related concepts

This lesson builds on Angular momentum balance and stress symmetry and Velocity gradient, rate of strain and spin tensor. It provides the foundation for the Navier-Stokes equations, non-Newtonian fluid models and the constitutive laws of linear elasticity.
