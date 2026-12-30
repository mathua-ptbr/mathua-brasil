# Kalman-Bucy filtering, LQG and H-infinity robustness

Kalman-Bucy filtering gives the optimal linear state estimator for a continuous-time linear system driven by Gaussian white noise. Combining it with LQR through the separation principle yields LQG control, which minimizes expected quadratic cost for the nominal model. H-infinity control instead minimizes worst-case gain from disturbances to performance outputs and provides a direct robustness bound against model uncertainty.

## Definition

A continuous-time linear Gaussian system is $\dot{x}=Ax+Bw$, $y=Cx+v$ with process noise $w$ and measurement noise $v$ independent, zero-mean white with intensities $Q$ and $R>0$. The Kalman-Bucy filter has the form $\dot{\hat{x}}=A\hat{x}+Bu+K_f(y-C\hat{x})$ with Kalman gain $K_f=PC^TR^{-1}$, where the error covariance $P=P^T\ge0$ solves the Riccati equation $AP+PA^T-PC^TR^{-1}CP+Q=0$. For the scalar stable plant $A=-a$, $C=c$, this becomes $-2aP-(c^2/r)P^2+q=0$ with positive solution $P=\frac{r}{c^2}(-a+\sqrt{a^2+c^2q/r})$. The continuous LQR Riccati equation is $A^TP+PA-PBR^{-1}B^TP+Q=0$ with control law $u=-R^{-1}B^TPx$ (or scaled gain), giving scalar solution $P=\frac{r}{b^2}(-a+\sqrt{a^2+b^2q/r})$. LQG combines LQR state feedback with a Kalman-Bucy observer via the separation principle. The H-infinity norm of a stable transfer matrix $T$ is $\|T\|_\infty=\sup_{\omega}\sigma_{\max}(T(j\omega))$; the small-gain theorem guarantees robust stability when the uncertainty norm satisfies $\|\Delta\|_\infty<1/\|T\|_\infty$, and for sensitivity peak $M_s$ the allowable multiplicative uncertainty bound is $1/M_s$.

## Scalar LQR and Riccati solution

For $A=-a$, input $B=b$, state weight $q>0$ and control weight $r>0$, the scalar algebraic Riccati equation is $-2aP-(b^2/r)P^2+q=0$. Its positive stabilizing solution is $P=\frac{r}{b^2}(-a+\sqrt{a^2+b^2q/r})$. Increasing state weight $q$ raises $P$ and makes the optimal feedback more aggressive, while increasing control weight $r$ lowers $P$ and reduces control effort.

## Kalman-Bucy steady-state variance

For the scalar Kalman-Bucy filter with plant decay $a>0$, measurement gain $c$, process intensity $q$ and measurement intensity $r$, the steady-state variance solves $-2aP-(c^2/r)P^2+q=0$. The positive solution is $P=\frac{r}{c^2}(-a+\sqrt{a^2+c^2q/r})$, and the Kalman gain is $K_f=Pc/r$. The equation is dual to the LQR equation with $b$ replaced by $c$. Lower measurement noise intensity $r$ increases gain and reduces variance, while higher process noise $q$ increases variance.

## H-infinity norm and small-gain robustness

The H-infinity norm measures the largest steady-state sinusoidal gain of a stable transfer function over all frequencies. For a closed-loop sensitivity transfer matrix $S$ with peak magnitude $M_s=\max_\omega\sigma_{\max}(S(j\omega))$, the small-gain theorem implies that any stable multiplicative model uncertainty $\Delta$ satisfying $\|\Delta\|_\infty<1/M_s$ preserves closed-loop stability. H-infinity synthesis minimizes such worst-case gains, whereas LQG minimizes expected quadratic cost for a nominal stochastic model; neither criterion dominates the other for every design.

## Derivation

The scalar LQR Riccati is a quadratic in $P$: $(b^2/r)P^2+2aP-q=0$. Its roots are $P=(-2a\pm\sqrt{4a^2+4(b^2/r)q})/(2b^2/r)$, and the stabilizing root takes the plus sign to keep $P>0$. The Kalman-Bucy covariance equation is derived by differentiating the error covariance along the filter dynamics and setting the derivative to zero; for scalar $A=-a$ it has the identical quadratic form with $b$ replaced by $c$. The small-gain bound follows from the triangular inequality on the closed-loop transfer $(I-T\Delta)^{-1}T$: stability is guaranteed if $\|T\Delta\|_\infty<1$, which holds when $\|\Delta\|_\infty<1/\|T\|_\infty$.

## Worked example

For a scalar LQR with $a=2$, $b=1$, $q=5$ and $r=1$, the positive Riccati solution is $P=\frac{1}{1}(-2+\sqrt{2^2+1^2\times5/1})=-2+\sqrt9=1.00$. For a scalar Kalman-Bucy filter with $a=2$, $c=2$, $q=3$ and $r=1$, the variance is $P=\frac{1}{4}(-2+\sqrt{4+4\times3})=\frac{1}{4}(-2+4)=0.50$. If a sensitivity peak is $M_s=1.6$, the allowable multiplicative uncertainty bound is $1/1.6=0.625$, which rounds to 0.63.

## Counterexample

When solving the scalar Riccati equation one must select the positive stabilizing root. For $a=2$, $b=1$, $q=5$ and $r=1$ the quadratic roots are $P=1$ and $P=-5$. Choosing the negative root gives a negative cost-to-go weight for LQR or a negative variance for a Kalman filter, which is physically impossible and does not define a stable feedback gain or valid covariance. This shows that the algebraic equation alone is not enough; the positive semidefinite stabilizing solution must be selected.

### Common mistake

Frequent mistakes include using $B$ instead of $C$ in the Kalman-Bucy Riccati equation, swapping the roles of process noise $Q$ and measurement noise $R$ and dropping the minus sign in front of the quadratic term. Another error is to treat LQG optimality as automatic H-infinity robustness; LQG can have poor guaranteed margins under model uncertainty or delay, which is why H-infinity methods are used when worst-case robustness matters. Also remember H-infinity minimizes a worst-case gain, not an expected quadratic cost.

## Related concepts

This lesson builds on Output feedback and the separation principle, Optimal Wiener filtering for noisy signals, Autocorrelation and Wiener-Khinchin power spectral density and Lyapunov matrix equations for linear control stability. It prepares robust and optimal control synthesis in later courses.
