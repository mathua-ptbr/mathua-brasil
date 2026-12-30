# Output feedback and the separation principle

The separation principle states that for a linear controllable and observable plant, a state-feedback controller and a state observer can be designed independently and then combined without changing either set of eigenvalues. Output feedback using the estimated state therefore has closed-loop spectrum equal to the union of controller and observer eigenvalues. This result underpins LQG control and justifies modular control design.

## Definition

Consider a plant $\dot{x}=Ax+Bu$, $y=Cx$ with state-feedback law $u=-K\hat{x}+r$ and full-order observer $\dot{\hat{x}}=A\hat{x}+Bu+L(y-C\hat{x})$. Let $e=x-\hat{x}$ be the estimation error. In coordinates $(x,e)$ the combined closed-loop dynamics are block diagonal with blocks $A-BK$ and $A-LC$: $\dot{x}=(A-BK)x+BKe+Br$ and $\dot{e}=(A-LC)e$. Hence the combined characteristic polynomial is $\det(sI-(A-BK))\det(sI-(A-LC))$ and the combined eigenvalues are the union of the controller eigenvalues and the observer eigenvalues. The separation principle requires the plant to be controllable for arbitrary state-feedback placement and observable for arbitrary observer placement.

## Combined spectrum is a union

Because the $(x,e)$ system matrix is block upper triangular with diagonal blocks $A-BK$ and $A-LC$, its determinant factors as the product of the two block determinants. Therefore controller poles and observer poles add without interaction: placing controller eigenvalues at $-2$ and $-5$ and observer eigenvalues at $-8$ and $-10$ yields four closed-loop eigenvalues at those four locations. The sum of all eigenvalues equals the sum of controller poles plus observer poles.

## Minimum decay margin

The asymptotic settling rate of the combined output-feedback system is limited by the slowest eigenvalue among the union of controller and observer spectra. Its distance from the imaginary axis is the minimum of the decay rates of all poles. To make the observer dynamics negligible relative to the state-feedback response, designers usually place observer poles several times faster than the dominant controller poles, which increases the minimum decay rate but raises noise sensitivity.

## Characteristic polynomial constant term

For a fourth-order combined system with controller poles at $-p_1,-p_2$ and observer poles at $-q_1,-q_2$, the combined characteristic polynomial is $(s+p_1)(s+p_2)(s+q_1)(s+q_2)$. Its constant term is $p_1p_2q_1q_2$, the product of the pole magnitudes, and its coefficients follow from expanding the product. If any pole is zero the constant term vanishes, signalling a closed-loop mode at the origin.

## Derivation

Write the observer in error form: $\dot{\hat{x}}=A\hat{x}-BK\hat{x}+L(Cx-C\hat{x})+Br$. Substituting $x=\hat{x}+e$ and $\dot{x}=Ax-BK\hat{x}+Br$ yields $\dot{x}=(A-BK)x+BKe+Br$, while subtracting gives $\dot{e}=(A-BK-BKe? )$ carefully: $\dot{e}=\dot{x}-\dot{\hat{x}}=Ax-BKx+L C e? $ Using $\dot{\hat{x}}=A\hat{x}+Bu+L(y-C\hat{x})=A\hat{x}-BK\hat{x}+L C e+Br$ and $\dot{x}=Ax-BK\hat{x}+Br$ gives $\dot{e}=A(x-\hat{x})-L C e=(A-LC)e$. In block matrix form the system matrix is $\begin{pmatrix}A-BK&BK\\0&A-LC\end{pmatrix}$, which is block upper triangular, so its characteristic polynomial is the product of the diagonal block characteristic polynomials.

## Worked example

If state feedback places poles at $-2$ and $-5$ and an observer places estimation-error poles at $-8$ and $-10$, the combined closed-loop spectrum is $\{-2,-5,-8,-10\}$. The sum of all four eigenvalues is $-2-5-8-10=-25$. The minimum decay rate is 2 per second, and the constant term of the combined characteristic polynomial is $2\times5\times8\times10=800$.

## Counterexample

The separation principle is often taken to guarantee performance even with nonlinear actuator saturation. If the error starts large, the observer estimate can demand a control action beyond actuator limits; while the estimator dynamics are separated in the linear unsaturated model, saturation couples the controller and observer states and can cause large peaking and windup. The block diagonal derivation relies on the linear equation $u=-K\hat{x}$ being applied without clipping, so the clean separation can fail in the physical saturated system.

### Common mistake

A frequent mistake is to think that observer poles change the state-feedback gain $K$ or that controller design changes observer dynamics $A-LC$; in the linear separation design both are independent. Another error is to forget the controllability and observability prerequisites: if an uncontrollable unstable mode exists, neither $K$ nor $L$ can stabilize it through output feedback. Finally do not confuse the separation of spectra with robustness to model error and unmodeled dynamics.

## Related concepts

This lesson builds on State feedback and Ackermann pole placement and Luenberger state observers and estimation error. It prepares Kalman-Bucy filtering, LQG and H-infinity robustness.
