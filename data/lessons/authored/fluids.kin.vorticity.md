# Vorticity field and irrotational flow

Vorticity is the curl of the velocity field, $\boldsymbol{\omega} = \nabla\times\mathbf{u}$. It measures twice the local angular velocity of a fluid element and is nonzero only where the velocity field has circulation around infinitesimal loops. A flow with $\boldsymbol{\omega} = \mathbf{0}$ is irrotational and admits a velocity potential when the domain is simply connected. Vorticity is transported by advection, stretched by velocity gradients and diffused by viscosity.

## Vorticity of a planar velocity field

In the xy plane, vorticity has only a z component $\omega_z = \partial v/\partial x - \partial u/\partial y$. For the linear field $u = 2x + 0.5y$ and $v = -0.3x + y$, $\partial u/\partial y = 0.5$ and $\partial v/\partial x = -0.3$, so $\omega_z = -0.3 - 0.5 = -0.8\text{ s}^{-1}$. The negative sign means clockwise rotation of fluid elements. Vorticity is a vector field; in three dimensions all three components of the curl are needed to characterise rotation.

## Vorticity in polar coordinates

For axisymmetric swirl $\mathbf{u} = v_\theta(r)\hat{\mathbf{e}}_\theta$, the only vorticity component is
$$\omega_z = \frac{1}{r}\frac{d(r v_\theta)}{dr}.$$
For $v_\theta = 0.5r^2 + 0.2r$ with $r$ in m and $v_\theta$ in m/s, $r v_\theta = 0.5r^3 + 0.2r^2$, so $\omega_z = 3(0.5)r + 2(0.2) = 1.5r + 0.4$. At $r = 2\text{ m}$, $\omega_z = 3.40\text{ s}^{-1}$. A free vortex $v_\theta = \Gamma/(2\pi r)$ has $r v_\theta$ constant and therefore zero vorticity everywhere except at the singular origin.

## Vorticity of a three-dimensional field

In three dimensions $\boldsymbol{\omega} = (\partial w/\partial y - \partial v/\partial z,\, \partial u/\partial z - \partial w/\partial x,\, \partial v/\partial x - \partial u/\partial y)$. For $\mathbf{u} = (ay, bz, cx)$ with $a = 1$, $b = 2$ and $c = 3$, the curl is $(-b, -c, -a) = (-2, -3, -1)\text{ s}^{-1}$, with magnitude $\sqrt{4+9+1} = 3.742\text{ s}^{-1}$. All three components appear even though each velocity component depends on only one perpendicular coordinate.

## Definitions and governing equations

Let $\mathbf{u}(\mathbf{x},t)$ be a differentiable velocity field. Vorticity is $\boldsymbol{\omega} = \nabla\times\mathbf{u}$. In Cartesian components $\omega_x = \partial_y u_z - \partial_z u_y$, $\omega_y = \partial_z u_x - \partial_x u_z$ and $\omega_z = \partial_x u_y - \partial_y u_x$. It equals twice the axial vector of the spin tensor: $\boldsymbol{\omega} = 2\boldsymbol{\omega}_{\mathrm{spin}}$. Irrotational flow means $\nabla\times\mathbf{u} = \mathbf{0}$; on a simply connected domain this is equivalent to the existence of a single-valued velocity potential $\phi$ with $\mathbf{u} = \nabla\phi$, because a gradient field is curl-free and conversely a curl-free field on a simply connected region has path-independent line integrals. In polar coordinates the axial vorticity of an azimuthal velocity field reduces to $\omega_z = (1/r)\,d(r v_\theta)/dr$.

## Derivation

In Cartesian coordinates the curl is the determinant of the formal matrix
$$\nabla\times\mathbf{u} = \begin{vmatrix}\hat{\mathbf{e}}_x & \hat{\mathbf{e}}_y & \hat{\mathbf{e}}_z\\ \partial_x & \partial_y & \partial_z\\ u_x & u_y & u_z\end{vmatrix}.$$
Expanding along the first row yields the three components listed above. In polar coordinates the radial and tangential velocity components are $v_r = (1/r)\partial\psi/\partial\theta$ and $v_\theta = -\partial\psi/\partial r$ for a stream function; for pure swirl only $v_\theta$ survives and the curl reduces to $(1/r)d(r v_\theta)/dr$. For $v_\theta = c/r$, $r v_\theta = c$ is constant so the curl vanishes for $r > 0$, which is the potential vortex. Integrating $r v_\theta$ around a loop enclosing the origin gives $\Gamma = 2\pi c$, so the circulation lives at the singular point while the surrounding field is irrotational.

## Worked example

A planar flow has velocity components $u = 2x + 0.5y$ and $v = -0.3x + y$ in m/s. Compute its vorticity and check whether it is irrotational. Then evaluate the axial vorticity of $v_\theta = 0.5r^2 + 0.2r$ at $r = 2\text{ m}$.
1. Partial derivatives: $\partial u/\partial y = 0.5\text{ s}^{-1}$ and $\partial v/\partial x = -0.3\text{ s}^{-1}$.
2. Vorticity: $\omega_z = -0.3 - 0.5 = -0.8\text{ s}^{-1}$; the flow is rotational and elements spin clockwise.
3. Polar swirl: $\omega_z = 1.5r + 0.4 = 3.0 + 0.4 = 3.4\text{ s}^{-1}$ at $r = 2\text{ m}$.
A nonzero curl in the first field shows directly why it cannot be written as $\nabla\phi$ with a single-valued potential.

## Counterexample

The free vortex $u_x = -\Gamma y/(2\pi r^2)$, $u_y = \Gamma x/(2\pi r^2)$ has zero curl at every point with $r > 0$, yet its circulation around a circle enclosing the origin is $\Gamma \ne 0$. This appears to contradict the statement that zero curl implies a potential and zero circulation. The resolution is that the domain excludes the origin and is not simply connected; the circulation is carried by the singular vortex core. Ignoring the domain topology when invoking the potential flow theorem is the counterexample.

## Common mistake

Confusing vorticity with angular velocity is common. Solid-body rotation $\mathbf{u} = (-\Omega y, \Omega x)$ has vorticity $2\Omega$, twice the angular velocity, because vorticity is curl rather than spin. Another error is to infer irrotationality from straight streamlines or parallel flow with a shear gradient: simple shear $u = \gamma y$ has straight streamlines but constant nonzero vorticity $-\gamma$.

## Related concepts

This lesson builds on Velocity gradient, rate of strain and spin tensor and Curl of a vector field. It provides the foundation for circulation and Stokes' theorem and for Kelvin's circulation theorem.
