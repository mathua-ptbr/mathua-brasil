# Fourier transform of tempered distributions

The Fourier transform is a continuous isomorphism of the Schwartz space and extends by duality to an isomorphism of tempered distributions. Derivatives become multiplication by frequency variables, convolution of deltas becomes addition of locations and multiplication by x becomes differentiation in frequency.

## Definition and basic properties on Schwartz space

For $\varphi\in\mathcal{S}(\mathbb{R}^n)$ the Fourier transform is $\widehat{\varphi}(\xi)=\int_{\mathbb{R}^n}\varphi(x)e^{-ix\cdot\xi}\,dx$ and the inverse is $\varphi(x)=(2\pi)^{-n}\int\widehat{\varphi}(\xi)e^{ix\cdot\xi}\,d\xi$. The Fourier transform maps $\mathcal{S}$ isomorphically onto $\mathcal{S}$, with $\|\widehat{\varphi}\|_{L^2}=(2\pi)^{n/2}\|\varphi\|_{L^2}$ under this normalization. For a tempered distribution $T$ define $\widehat{T}(\varphi)=T(\widehat{\varphi})$ for every Schwartz test function $\varphi$; this is again a tempered distribution because $\varphi\mapsto\widehat{\varphi}$ is a continuous automorphism of $\mathcal{S}$. The Fourier transform on $\mathcal{S}'$ extends the classical Fourier transform on $L^1$ and is an isomorphism with inverse obtained by replacing $i$ by $-i$ and including the factor $(2\pi)^{-n}$. In particular $\widehat{\delta_a}(\xi)=e^{-ia\xi}$ and $\widehat{\delta_a^{(k)}}=(i\xi)^k e^{-ia\xi}$ in one dimension, so the modulus of the Fourier transform of $c\delta^{(k)}$ at frequency $\xi=a$ is $|c|a^k$ for $a>0$. With $c=2$, $k=2$ and $a=3$ the modulus is $2\cdot9=18$; with the parameter choices of the practice family the same product is $c a^k$.

## Theorem

The Fourier transform converts differentiation into multiplication: $\widehat{T'}(\xi)=i\xi\widehat{T}(\xi)$ for a one-dimensional tempered distribution.

## Derivatives, convolution and delta shifts

### Proof sketch

**Proof sketch:** for Schwartz functions integrate by parts, $\langle T',\varphi\rangle=-\langle T,\varphi'\rangle$ and $\widehat{\varphi'}(\xi)=i\xi\widehat{\varphi}(\xi)$, so duality gives the identity. Convolution with a delta distribution shifts a distribution: $T*\delta_a(\varphi)=T(\varphi(\cdot-a))$ and $\delta_a*\delta_b=\delta_{a+b}$, because the Fourier transform multiplies as $e^{-ia\xi}e^{-ib\xi}=e^{-i(a+b)\xi}$.

## Worked example

For $a=-2$ and $b=-8$ the convolution is $\delta_{-10}$, located at $-10$. In general convolution of two tempered distributions is not always defined; for instance the convolution of two constant functions diverges. A sufficient condition is that one of the distributions is compactly supported, which covers all finite combinations of deltas and their derivatives.

## Multiplication by x and frequency differentiation

Multiplication by the coordinate $x$ corresponds under Fourier transform to differentiation in frequency: $\widehat{xT}(\xi)=i\frac{d}{d\xi}\widehat{T}(\xi)$ in one dimension. Starting from $\widehat{\delta''}(\xi)=(i\xi)^2=-\xi^2$, we get $\widehat{x\delta''}(\xi)=i\frac{d}{d\xi}(-\xi^2)=-2i\xi$, whose modulus at $\xi=9$ is 18. Including a scalar $c=2$ multiplies the modulus by 2, giving 36. Directly in distribution space, $x\delta''=-2\delta'$ because $\langle x\delta'',\varphi\rangle=\langle\delta'',x\varphi\rangle=(x\varphi)''(0)=2\varphi'(0)=-2\langle\delta',\varphi\rangle$, which matches the Fourier computation. The pairing of $T$ with $\varphi$ and the frequency differentiation identity hold for every tempered distribution; no smoothness of $T$ as a function is required.

## Counterexample

Let $f=\mathbf{1}_{[-1,1]}$ be the indicator function of the interval $[-1,1]$ on $\mathbb{R}$. Then $f\in L^1(\mathbb{R})\subseteq\mathcal{S}'(\mathbb{R})$ and its Fourier transform is $\widehat f(\xi)=2\sin\xi/\xi$ with the value 2 at 0. The function $\sin\xi/\xi$ is not in $L^1(\mathbb{R})$ because $\int_1^\infty|\sin\xi|/\xi\,d\xi=\infty$. Thus the Fourier transform does not map $L^1$ into $L^1$; it maps the larger space of tempered distributions into itself, and only special integrable functions have integrable Fourier transforms.

### Common mistake

Assuming that every tempered distribution has a pointwise Fourier transform given by an ordinary function, or forgetting the $2\pi$ convention and derivative signs. Also remember that convolution of two arbitrary tempered distributions need not exist; the delta identities are valid because point masses have compact support.

## Related concepts

This lesson builds on Tempered distributions and Fourier analysis on Schwartz space. It prepares Sobolev spaces, Fourier multipliers and the theory of partial differential equations.
