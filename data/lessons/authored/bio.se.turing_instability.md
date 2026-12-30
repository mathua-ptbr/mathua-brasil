# Two-species reaction-diffusion and Turing patterns

Alan Turing showed that two reacting and diffusing chemicals can spontaneously form spatial patterns from an almost uniform initial state. The uniform steady state is stable without diffusion, yet diffusion can destabilize certain spatial modes when the inhibitor diffuses faster than the activator. Linear stability analysis around the homogeneous equilibrium gives conditions on the reaction Jacobian and diffusivity ratio.

## Model assumptions

Let $u(x,t)$ and $v(x,t)$ be two chemical concentrations on a one-dimensional or periodic domain. They satisfy $\partial_t u=f(u,v)+D_u\partial_{xx}u$ and $\partial_t v=g(u,v)+D_v\partial_{xx}v$ with pseudo-constant diffusivities $D_u,D_v>0$. The homogeneous steady state $(u^*,v^*)$ solves $f(u^*,v^*)=g(u^*,v^*)=0$. Let $J=\begin{pmatrix}a&-b\\c&-d\end{pmatrix}$ be the reaction Jacobian at $(u^*,v^*)$ with $a,b,c,d>0$ in the activator-inhibitor regime, where $a=f_u>0$ is activator self-amplification and $-d=g_v<0$ is inhibitor self-damping. Linear perturbation analysis assumes small amplitudes, constant coefficients and no boundaries breaking translation symmetry.

## Derivation

### Two-species reaction-diffusion linearization

Write $u=u^*+\tilde u$ and $v=v^*+\tilde v$ with small perturbations. The reaction terms linearize to $J(\tilde u,\tilde v)^T$, and diffusion adds $\partial_{xx}$ terms. Look for Fourier modes $(\tilde u,\tilde v)^T=e^{\sigma t+ikx}(U,V)$ with wavenumber $k$ and growth rate $\sigma(k)$. Since $\partial_{xx}$ brings a factor $-k^2$, the mode matrix is $J-k^2D=\begin{pmatrix}a-D_u k^2&-b\\c&-d-D_v k^2\end{pmatrix}$. The growth rate $\sigma$ satisfies $\sigma^2-\operatorname{tr}(J-k^2D)\sigma+\det(J-k^2D)=0$. Without diffusion $k=0$, the uniform steady state is stable if the reaction trace $\operatorname{tr}J=a-d<0$ and reaction determinant $\Delta=\det J=-ad+bc=bc-ad>0$. Thus the static stability conditions require $a<d$ and $bc>ad$.

## Turing instability conditions

With diffusion the trace of the mode matrix is $\operatorname{tr}J-(D_u+D_v)k^2<0$ whenever the reaction trace is negative, because adding diffusion makes the trace more negative. A spatial mode can therefore grow only if its determinant becomes negative: $\det(J-k^2D)=(a-D_u k^2)(-d-D_vk^2)+bc<0$. Expanding in $y=k^2\ge 0$ gives $\det(J-k^2D)=D_uD_v y^2+(dD_u-aD_v)y+\Delta$. This quadratic in $y$ must dip below zero for some $y>0$. Its minimum occurs at $y^*=\frac{aD_v-dD_u}{2D_uD_v}$, which is positive only when $aD_v>dD_u$. The minimum value is $\Delta-\frac{(aD_v-dD_u)^2}{4D_uD_v}$. Therefore Turing instability requires $aD_v-dD_u>2\sqrt{D_uD_v\Delta}$, or equivalently $aD_v-dD_u-2\sqrt{D_uD_v\Delta}>0$. The expression $aD_v-dD_u-2\sqrt{D_uD_v\Delta}$ is called the Turing instability margin; positive margin means at least one wavenumber grows.

## Critical diffusivity ratio and patterns

Set $r=D_v/D_u$ and require $a r-d>2\sqrt{r\Delta}$ for instability. Write $s=\sqrt{r}>0$, giving $as^2-2\sqrt{\Delta}s-d>0$. The positive root of the equality is $s_c=\frac{\sqrt{\Delta}+\sqrt{\Delta+ad}}{a}$, so the critical diffusivity ratio is $r_c=s_c^2$. For $r>r_c$ the uniform state can be destabilized by diffusion; for $r<r_c$ it remains stable. In the unstable range a band of wavenumbers around $k^2=y^*$ grows fastest, producing a pattern with wavelength of order $1/k$. Which pattern is selected depends on boundary conditions, nonlinear terms and initial noise. The requirement $D_v>D_u$ typically means the inhibitor must diffuse faster than the activator so local activation is not immediately quenched by local inhibition.

## Worked example

Take $a=2$, $d=3$, $b=4$, $c=2$, $D_u=1$ and $D_v=10$. Then $\Delta=bc-ad=4\cdot 2-2\cdot 3=8-6=2>0$, and $a-d=2-3=-1<0$, so the reaction steady state is stable without diffusion. The Turing margin is $aD_v-dD_u-2\sqrt{D_uD_v\Delta}=2\cdot 10-3\cdot 1-2\sqrt{1\cdot 10\cdot 2}=20-3-2\sqrt{20}\approx 17-8.944=8.056>0$, so diffusion destabilizes at least one mode. The critical ratio is $s_c=(\sqrt{2}+\sqrt{2+2\cdot 3})/2=(\sqrt{2}+\sqrt{8})/2=(1.414+2.828)/2=2.121$, giving $r_c=s_c^2\approx 4.50$. The chosen ratio $D_v/D_u=10$ exceeds 4.50 and lies in the unstable regime.

## Counterexample and limitations

Turing instability is a linear prediction of pattern onset; it does not guarantee a stable spatially patterned steady state, because nonlinear terms can saturate into stripes, spots, mixed modes or spatiotemporal chaos. It requires at least two diffusing species with unequal diffusivities; a single-species scalar reaction-diffusion equation cannot produce a stable nonuniform pattern under these conditions. The sign convention of the Jacobian matters: if the off-diagonal signs are changed to cooperative rather than activator-inhibitor, the formula $bc-ad$ must be recomputed from the actual determinant. On bounded domains only discrete wavenumbers compatible with boundary conditions can grow, so the continuum band must overlap an allowed mode. Finally, the condition $bc>ad$ assumes the reaction equilibrium is stable without diffusion; applying Turing formulas to an already unstable reaction Jacobian is invalid.

### Common mistake

Students often think Turing patterns require an oscillatory reaction with complex eigenvalues. The mechanism here is stationary diffusion-driven instability with real negative reaction trace and positive determinant; oscillations are a different mechanism. Another mistake is to reverse the diffusivity inequality and claim the activator must diffuse faster; usually $D_v>D_u$ with $v$ the inhibitor. Finally, they may compute $\Delta=ad-bc$ with the wrong sign for $J=\begin{pmatrix}a&-b\\c&-d\end{pmatrix}$; the determinant is $-ad+bc=bc-ad$.

## Related concepts

This lesson builds on Fisher-KPP diffusion and community Jacobian stability. It connects to morphogenesis, spatial ecology and nonlinear pattern formation.
