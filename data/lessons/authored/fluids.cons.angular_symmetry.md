# Angular momentum balance and stress symmetry

Angular momentum is the moment of linear momentum about a chosen point. For a continuum, conservation of angular momentum under the absence of body couples forces the Cauchy stress tensor to be symmetric. The antisymmetric part of stress would create a net torque on an infinitesimal material element with vanishing moment of inertia, so it must vanish in classical continuum mechanics. Rotating fluid elements carry angular momentum determined by their mass distribution and angular velocity.

## Angular momentum of a rotating fluid element

For a body rotating about an axis with angular velocity $\omega$, angular momentum is $L = I\omega$, where $I$ is the moment of inertia about the axis. For a uniform solid cylinder of density $\rho$, radius $R$ and height $H$, $I = \frac{1}{2}mR^2 = \frac{1}{2}\rho\pi R^4 H$. With $\rho = 1000\text{ kg/m}^3$, $R = 0.1\text{ m}$, $H = 0.5\text{ m}$ and $\omega = 4\text{ rad/s}$, the angular momentum is
$$L = \frac{1}{2}(1000)\pi(0.1)^4(0.5)(4) = 0.314\text{ kg m}^2/\text{s}.$$
The units are mass times length squared per time, consistent with linear momentum times lever arm.

## Stress symmetry and the symmetric shear part

Angular momentum balance on a small rectangular material element shows that $\sigma_{xy} = \sigma_{yx}$ in the absence of couple stresses. If a measured tensor appears unsymmetric, for example $\sigma_{xx} = 100\text{ MPa}$, $\sigma_{yy} = 80\text{ MPa}$, $\sigma_{xy} = 30\text{ MPa}$ and $\sigma_{yx} = 20\text{ MPa}$, the symmetric shear part is $(\sigma_{xy} + \sigma_{yx})/2 = 25\text{ MPa}$. That value is the shear stress that enters equilibrium; the difference $(\sigma_{xy} - \sigma_{yx})/2 = 5\text{ MPa}$ would act as an unbalanced couple stress and is excluded for a nonpolar continuum.

## Torque required to spin a fluid disk

The rotational analogue of Newton's second law is $T = I\alpha$, where $T$ is the torque about the axis and $\alpha = d\omega/dt$ is angular acceleration. For a uniform fluid disk of density $\rho = 900\text{ kg/m}^3$, radius $R = 0.2\text{ m}$ and thickness $h = 0.02\text{ m}$, the moment of inertia is $I = \frac{1}{2}\rho\pi R^4 h = 0.0452\text{ kg m}^2$. To accelerate it at $\alpha = 2\text{ rad/s}^2$, the required torque is $T = (0.0452)(2) = 0.0904\text{ N m}$. Viscous shear at the container wall supplies this torque through a boundary layer in a real experiment.

## Definitions and governing equations

Let $\mathbf{x}$ be position relative to a fixed origin. Angular momentum of a material volume is $\mathbf{L} = \int_V \mathbf{x}\times(\rho\mathbf{u})\,dV$ and its balance is $d\mathbf{L}/dt = \int_V \mathbf{x}\times\rho\mathbf{b}\,dV + \int_{\partial V}\mathbf{x}\times(\boldsymbol{\sigma}\mathbf{n})\,dA + \int_V \rho\mathbf{c}\,dV$, where $\mathbf{c}$ is a body couple per mass. For a classical nonpolar continuum $\mathbf{c} = \mathbf{0}$. Applying the divergence theorem to the surface torque gives a volume integral whose integrand includes the moment of stress divergence and the term $\epsilon_{ijk}\sigma_{kj}$. In the local limit the moment balance reduces to $\epsilon_{ijk}\sigma_{kj} = 0$, so $\sigma_{ij} = \sigma_{ji}$. For a uniform solid cylinder rotating about its symmetry axis, integration of $r^2$ over the circular cross-section gives $I = \int r^2\,dm = \frac{1}{2}mR^2 = \frac{1}{2}\rho\pi R^4 H$. The rotational equation $T = I\alpha$ follows from differentiating $L = I\omega$ at constant geometry.

## Derivation

Consider an infinitesimal square material element of side $\delta s$ and thickness $\delta z$. The shear traction on the top face is $\sigma_{yx}\delta s\delta z$ and on the right face is $\sigma_{xy}\delta s\delta z$. Each traction acts at lever arm $\delta s/2$ about the element center, so the net torque about z is $(\sigma_{yx} - \sigma_{xy})(\delta s)^2\delta z$. The element's moment of inertia scales as mass times $(\delta s)^2$, hence as $(\delta s)^4\delta z$; its angular acceleration contribution therefore vanishes faster than the torque as $\delta s\to 0$. To avoid infinite angular acceleration the coefficient must vanish, giving $\sigma_{xy} = \sigma_{yx}$. For a rotating cylinder, cylindrical shells at radius $r$ have mass $dm = \rho 2\pi r H\,dr$ and contribute $r^2 dm$; integrating from 0 to $R$ gives $\rho\pi H R^4/2$.

## Worked example

A uniform fluid cylinder has density $1000\text{ kg/m}^3$, radius $0.1\text{ m}$, height $0.5\text{ m}$ and angular speed $4\text{ rad/s}$. Find its angular momentum and the torque needed for a disk of radius $0.2\text{ m}$, thickness $0.02\text{ m}$ and density $900\text{ kg/m}^3$ to reach angular acceleration $2\text{ rad/s}^2$.
1. Cylinder moment of inertia: $I = \frac{1}{2}(1000)\pi(0.1)^4(0.5) = 0.0785\text{ kg m}^2$.
2. Angular momentum: $L = I\omega = 0.0785 \times 4 = 0.314\text{ kg m}^2/\text{s}$.
3. Disk inertia: $I_d = \frac{1}{2}(900)\pi(0.2)^4(0.02) = 0.0452\text{ kg m}^2$.
4. Torque: $T = I_d\alpha = 0.0452 \times 2 = 0.0904\text{ N m}$.
Both results depend on radius to the fourth power, so doubling the radius multiplies inertia by sixteen.

## Counterexample

A student models a spinning fluid element by assigning an antisymmetric stress matrix with nonzero $\sigma_{xy} - \sigma_{yx}$ and no couple stress. That state has an unbalanced torque on every infinitesimal element and cannot satisfy angular momentum balance; the antisymmetric part must either vanish or be balanced by a physically present couple stress field such as in a liquid crystal or micropolar fluid. Also, a point particle has zero moment of inertia so the square-element argument requires a finite-size element; the continuum limit takes the size to zero after taking the torque balance.

## Common mistake

Forgetting the factor of one half in the moment of inertia of a solid cylinder or using $I = mR^2$ from a hoop overestimates angular momentum and torque by a factor of two. Another error is to equate the antisymmetric part of a measured stress tensor with physical shear stress instead of taking the symmetric part. Finally, torque has units N m, not N/m or J, even though N m is dimensionally the same as a joule.

## Related concepts

This lesson builds on Cauchy momentum equation and Torque and angular momentum. It provides the foundation for principal stresses, constitutive objectivity and the symmetry of the stress tensor in viscous and elastic media.
