# Fluid circulation and Stokes' theorem

Circulation is the line integral of velocity around a closed curve, $\Gamma = \oint_C \mathbf{u}\cdot d\mathbf{l}$. It measures the net spinning motion of fluid inside the loop and has units of length squared per time. Stokes' theorem equates circulation around a simple closed curve to the flux of vorticity through any surface spanning it, linking a global loop integral to a local field property.

## Circulation around a circular contour

For a purely azimuthal velocity $v_\theta(r)$, integrating around a circle of radius $r$ gives $\Gamma = 2\pi r v_\theta(r)$. For $v_\theta = ar + b/r$ with $a = 0.5\text{ s}^{-1}$, $b = 2\text{ m}^2/\text{s}$ and $r = 2\text{ m}$, $v_\theta = 0.5(2) + 2/2 = 2\text{ m/s}$, so $\Gamma = 2\pi(2)(2) = 8\pi = 25.13\text{ m}^2/\text{s}$. The $ar$ term contributes $2\pi ar^2$ and the $b/r$ term contributes the constant $2\pi b$. A potential vortex has $a = 0$ and the same circulation for every circle centered on its core.

## Stokes' theorem and vorticity flux

Stokes' theorem states $\Gamma = \oint_C \mathbf{u}\cdot d\mathbf{l} = \int_S (\nabla\times\mathbf{u})\cdot d\mathbf{A}$. For an axisymmetric field with $\omega_z = a + br^2$, $a = 2\text{ s}^{-1}$, $b = 0.5\text{ s}^{-1}\text{m}^{-2}$ and a disk of radius $R = 2\text{ m}$, the circulation is $\Gamma = \int_0^R (a + br^2)2\pi r\,dr = \pi a R^2 + (\pi/2)bR^4 = 8\pi + 4\pi = 12\pi = 37.70\text{ m}^2/\text{s}$. The vortex core contributes only the portion of vorticity actually inside the loop.

## Circulation around a rectangular loop

For the linear shear field $u = ay$ and $v = bx$ with $a = 0.5\text{ s}^{-1}$ and $b = 1.5\text{ s}^{-1}$, the vorticity is uniform, $\omega_z = b - a = 1.0\text{ s}^{-1}$. A rectangle of width $W = 2\text{ m}$ and height $H = 3\text{ m}$ therefore has circulation $\Gamma = \omega_z W H = 6\text{ m}^2/\text{s}$. Direct line integration around the four sides gives the same total because the horizontal edge contributions cancel between top and bottom and the vertical edges cancel except for the unequal shear rates.

## Definitions and governing equations

Let $C$ be a piecewise smooth simple closed curve with orientation and $S$ a smooth surface spanning it. Circulation is $\Gamma = \oint_C \mathbf{u}\cdot d\mathbf{l}$. Stokes' theorem gives $\Gamma = \int_S \boldsymbol{\omega}\cdot\mathbf{n}\,dA$ for a differentiable velocity field. The sign convention uses the right-hand rule: counterclockwise in the xy plane corresponds to positive z flux. Circulation is additive over adjacent loops because shared edges cancel. For a single-valued velocity field on a simply connected surface, a zero vorticity field implies zero circulation. On a multiply connected domain, such as outside a vortex core, a nonzero circulation can coexist with zero vorticity away from the hole.

## Derivation

Parameterise a circular contour by $\mathbf{x}(\theta) = (r\cos\theta, r\sin\theta)$, so $d\mathbf{l} = (-r\sin\theta, r\cos\theta)d\theta$ and $d\mathbf{l}$ has magnitude $r\,d\theta$ in the $\hat{\mathbf{e}}_\theta$ direction. Then $\oint \mathbf{u}\cdot d\mathbf{l} = \int_0^{2\pi} v_\theta(r,\theta)r\,d\theta$. For $v_\theta = ar + b/r$, integration gives $2\pi r(ar + b/r) = 2\pi(a r^2 + b)$. For a vorticity field that depends only on radius, polar area element $dA = r\,dr\,d\theta$ gives $\int_0^{2\pi}\int_0^R \omega_z(r)r\,dr\,d\theta$. For the rectangle, integrating along horizontal sides gives $-a\,W H$ and vertical sides give $b\,W H$, whose sum is $(b-a)WH$; this matches the vorticity flux $\omega_z WH$.

## Worked example

A planar swirl has $v_\theta = 0.5r + 2/r$ in m/s. Find its circulation around $r = 2\text{ m}$ and compare with the circulation around a disk of radius $2\text{ m}$ with vorticity $\omega_z = 2 + 0.5r^2\text{ s}^{-1}$.
1. First circulation: $\Gamma = 2\pi(a r^2 + b) = 2\pi(0.5(4) + 2) = 8\pi = 25.13\text{ m}^2/\text{s}$.
2. Vorticity flux: $\Gamma = \pi a R^2 + (\pi/2)bR^4$ with $a = 2\text{ s}^{-1}$, $b = 0.5\text{ s}^{-1}\text{m}^{-2}$ and $R = 2\text{ m}$ gives $8\pi + 4\pi = 12\pi = 37.70\text{ m}^2/\text{s}$.
3. Direct check: the second field has $v_\theta = ar + br^3/2$, a different swirl velocity, so the different circulations reflect different vorticity content inside the loop.

## Counterexample

Consider a shear field $u = \gamma y$ and $v = 0$ with $\gamma > 0$. A student who notices parallel horizontal velocity and concludes the circulation is zero around a rectangle is mistaken. The top edge runs with the flow and the bottom edge runs against it, but the top edge has larger $u$ by $\gamma H$, so the net circulation is $-\gamma W H$, not zero. Straight streamlines do not imply zero circulation.

## Common mistake

Circulation and vorticity are often confused with each other. Circulation is a scalar line integral around a chosen loop and depends on the loop's size and position; vorticity is a local vector field. A second error is dropping the radius factor when converting $v_\theta$ to circulation: $\Gamma = \oint v_\theta r\,d\theta$, not $\oint v_\theta\,d\theta$. Finally, orientation matters, so reversing the loop reverses the sign of $\Gamma$.

## Related concepts

This lesson builds on Vorticity field and irrotational flow and Stokes' theorem for vector fields. It provides the foundation for Kelvin's circulation theorem and for the Kutta-Joukowski lift theorem.
