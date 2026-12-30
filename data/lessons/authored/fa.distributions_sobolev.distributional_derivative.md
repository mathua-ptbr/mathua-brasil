# Distributional derivatives

The distributional derivative of a distribution transfers the derivative onto the test function with a sign. It agrees with the classical derivative for smooth functions, produces delta terms at jumps and satisfies the product rule and the usual calculus identities on distributions.

## Definition and the derivative of a step function

For a distribution $T$ on $\Omega$ and a multi-index $\alpha$, the distributional derivative is defined by $(D^\alpha T)(\varphi)=(-1)^{|\alpha|}T(D^\alpha\varphi)$ for all $\varphi\in C_c^\infty(\Omega)$.

## Theorem

The sign ensures integration by parts for smooth functions: if $T=T_f$ then $D^\alpha T_f=T_{D^\alpha f}$.

### Proof sketch

**Proof of agreement:** integrate by parts on a box containing the support of $\varphi$; boundary terms vanish because $\varphi$ is compactly supported.

## Worked example

Let $H$ be the Heaviside function $H(x)=0$ for $x<0$ and $H(x)=1$ for $x>0$. Then $(H'(\varphi))=-\int_0^\infty\varphi'(x)\,dx=\varphi(0)=\delta_0(\varphi)$ for every test function, so $H'=\delta_0$. More generally $(H(x-a))'=\delta_a$. For $a=8$, $b=8$ and $c=-10$, the derivative of $H(x-a)$ evaluated on $\varphi(x)=x^2+bx+c$ gives $\varphi(a)=64+64-10=118$. A distribution has derivatives of every order, so distribution theory removes the regularity obstructions of classical differentiation.

## Piecewise smooth functions and jumps

Suppose $f$ is piecewise $C^1$ on an interval with a jump at $x_0$, meaning the one-sided limits $f(x_0^+)$ and $f(x_0^-)$ exist. Splitting the integral at $x_0$ and integrating by parts on both sides gives the distributional derivative $f'=(f')_{\mathrm{classical}}+[f]\delta_{x_0}$, where the jump is $[f]=f(x_0^+)-f(x_0^-)$ and the classical derivative is taken off $x_0$. The absolute value $|x|$ is continuous at 0, so the first distributional derivative is the sign function $\operatorname{sgn}(x)$ with no delta term; differentiating again produces a jump of 2 in the sign function at 0, so $(|x|)''=2\delta_0$. Evaluating on $\varphi(x)=a x^2+b x+c$ with $a=-2$, $b=-5$ and $c=10$ gives $2\varphi(0)=2\cdot10=20$. The formula quantifies over all test functions and shows that the delta coefficient is exactly the jump size, not an arbitrary boundary correction.

## Product rule and computations with delta

For a smooth function $f$ and a distribution $T$ the product rule $(fT)'=f'T+fT'$ holds, where $(fT)(\varphi)=T(f\varphi)$. In particular $f\delta_0=f(0)\delta_0$, so $(f\delta_0)'=f(0)\delta_0'$. The direct computation agrees: for $f(x)=x+a$ and test function $\varphi(x)=x^2+bx+c$ with $a=3$, $b=-3$ and $c=-2$, we have $f\delta_0=a\delta_0$ because $f(0)=a$. Its derivative $a\delta_0'$ acts by $-a\varphi'(0)=-ab=-3(-3)=9$. The constant $c$ in $\varphi$ drops out because only the derivative of $\varphi$ at 0 is tested by $\delta_0'$. More generally $\delta_0^{(k)}(\varphi)=(-1)^k\varphi^{(k)}(0)$, and $f\delta_0^{(k)}$ expands by Leibniz rule into derivatives of $f$ at 0 times lower-order delta derivatives.

## Counterexample

The classical derivative of the Heaviside function $H$ exists and equals 0 almost everywhere on $\mathbb{R}$, yet its distributional derivative is $\delta_0\ne0$. Thus the distributional derivative is not the same as the pointwise or almost-everywhere derivative for a discontinuous function; it records the jump that the classical derivative ignores. Two functions equal almost everywhere define the same regular distribution and hence the same distributional derivative.

### Common mistake

Applying the classical derivative to a piecewise smooth function and forgetting the jump delta terms, or believing that two functions with the same almost-everywhere derivative have the same distributional derivative. Also be careful with the sign: $T'(\varphi)=-T(\varphi')$, not $+T(\varphi')$.

## Related concepts

This lesson builds on Distributions and integration by parts. It prepares Tempered distributions, Sobolev spaces and weak solutions of partial differential equations.
