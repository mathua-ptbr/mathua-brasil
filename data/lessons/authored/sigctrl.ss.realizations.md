# State-space models and matrix exponential response

State-space models describe a linear system by first-order state equations instead of high-order input-output differential equations. The matrix exponential propagates the state between inputs and encodes natural modes such as decay and oscillation. Converting to the Laplace domain gives the transfer function as $C(sI-A)^{-1}B+D$.

## Definition

A continuous-time linear state-space model is $\dot{x}(t)=Ax(t)+Bu(t)$, $y(t)=Cx(t)+Du(t)$ with state $x\in\mathbb{R}^n$, input $u\in\mathbb{R}^m$, output $y\in\mathbb{R}^p$ and constant matrices of compatible dimensions. Its solution from initial state $x(0)$ is $x(t)=e^{At}x(0)+\int_0^t e^{A(t-\tau)}Bu(\tau)\,d\tau$, where $e^{At}=\sum_{k=0}^{\infty}A^kt^k/k!$ is the matrix exponential. A continuous-time realization is asymptotically stable when every eigenvalue of $A$ lies strictly in the open left half-plane, and its transfer function is $G(s)=C(sI-A)^{-1}B+D$. A discrete-time model has the analogous form $x[k+1]=A_dx[k]+B_du[k]$.

## Autonomous decay and scalar matrix exponential

A scalar state equation $\dot{x}=-ax$ with $a>0$ has $e^{At}=e^{-at}$ and solution $x(t)=x(0)e^{-at}$. At time $T$ the state is reduced by the exponential factor $e^{-aT}$. The same formula holds for a diagonal matrix with entries $-a_i$: each state decays independently with its own rate, and the matrix exponential is the diagonal matrix of exponentials.

## Harmonic oscillator matrix exponential

For the undamped oscillator $A=\begin{pmatrix}0&1\\-\omega^2&0\end{pmatrix}$, the matrix exponential is $e^{At}=\begin{pmatrix}\cos(\omega t)&\sin(\omega t)/\omega\\-\omega\sin(\omega t)&\cos(\omega t)\end{pmatrix}$. With initial state $x(0)=[x_0,0]^T$, the position is $x_1(t)=x_0\cos(\omega t)$ and the velocity is $-\omega x_0\sin(\omega t)$. Energy oscillates between position and velocity without decay because eigenvalues are purely imaginary.

## Steady-state DC response

When a stable model is driven by a constant input $u$, the derivative vanishes in steady state: $0=Ax_{ss}+Bu$, so $x_{ss}=-A^{-1}Bu$ and $y_{ss}=Cx_{ss}+Du$. For a scalar model $\dot{x}=-ax+bu$ with output $y=cx$, the state settles to $Bu/a$ and the output to $cbu/a$. This is the same DC gain obtained from the transfer function evaluated at $s=0$.

## Derivation

Differentiate the series definition of $e^{At}$ term by term to verify $d(e^{At})/dt=Ae^{At}$ and $e^{A\cdot0}=I$. Multiplying by $x(0)$ solves the homogeneous equation, and variation of parameters adds the convolution integral for the input. For the oscillator, compute powers of $A$: $A^2=-\omega^2I$, so even powers alternate signs and produce cosines while odd powers produce sine terms divided by $\omega$. Setting $\dot{x}=0$ gives the algebraic steady-state equation and invertibility of stable $A$ ensures a unique constant equilibrium.

## Worked example

For $\dot{x}=-x$ with $x(0)=20$, the state at $T=2$ is $20e^{-2}=20\times0.1353\approx2.71$. For the oscillator with $\omega=2$ and $x(0)=[10,0]^T$, the first component at $T=1$ is $10\cos(2)\approx10(-0.4161)=-4.16$. For the scalar model $\dot{x}=-4x+2u$ with $y=5x$ and constant $u=3$, the steady state is $x_{ss}=6/4=1.5$ and $y_{ss}=5(1.5)=7.50$.

## Counterexample

The matrix exponential is not computed by exponentiating each entry. For the nilpotent matrix $A=\begin{pmatrix}0&1\\0&0\end{pmatrix}$, the true exponential is $I+At=\begin{pmatrix}1&t\\0&1\end{pmatrix}$ because $A^2=0$. Taking the entrywise exponential would treat the zero diagonal entries as one and the upper entry as $e^t$, giving $\begin{pmatrix}1&e^t\\1&1\end{pmatrix}$ at $t=1$ or a different matrix, which does not satisfy the state differential equation.

### Common mistake

Common mistakes are to exponentiate entries individually, to reverse the sign of $A$ in $C(sI-A)^{-1}B$ and to apply continuous-time stability conditions to a discrete model. Also remember that a nonzero feedthrough matrix $D$ contributes directly to DC output; ignoring it makes $y_{ss}$ too small when the input is nonzero.

## Related concepts

This lesson builds on Bilateral Laplace transform and regions of convergence and Matrix exponential solutions of linear systems. It prepares Similarity transforms and controllable canonical forms, Kalman controllability rank test and Gramian and Lyapunov matrix equations for linear control stability.
