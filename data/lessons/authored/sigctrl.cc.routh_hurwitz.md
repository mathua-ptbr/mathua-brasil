# Routh-Hurwitz algebraic stability criterion

The Routh-Hurwitz criterion determines how many roots of a real polynomial lie in the right half-plane without solving for the roots. It builds a triangular array from the polynomial coefficients and counts sign changes in the first column. For low-order systems the criterion reduces to simple inequalities, such as the cubic condition that the product of the two middle coefficients must exceed the constant term.

## Definition

For a real monic polynomial $P(s)=s^n+a_{n-1}s^{n-1}+\cdots+a_0$, form the Routh array. The first two rows contain the coefficients in alternating columns: $[1,a_{n-2},a_{n-4},\dots]$ and $[a_{n-1},a_{n-3},a_{n-5},\dots]$. Each later entry is computed by a determinant ratio from the two rows above it; for example the first entry of the third row is $b_1=(a_{n-1}a_{n-2}-a_{n-3})/a_{n-1}$. Assuming no zero pivots and no entire zero row, the number of sign changes in the first column equals the number of right-half-plane roots. The polynomial is Hurwitz stable, meaning all roots have strictly negative real part, if and only if all first-column entries have the same positive sign.

## Cubic stability condition and critical gain

For the monic cubic $s^3+a_2s^2+a_1s+a_0$ with $a_2,a_1,a_0>0$, the Routh array has first-column entries 1, $a_2$ and $b_1=(a_2a_1-a_0)/a_2$. Stability requires $b_1>0$, equivalently $a_2a_1>a_0$. For the family $s^3+A s^2+B s+K$ with positive constant coefficients $A,B$, the critical gain where $b_1$ vanishes is $K=AB$; at this value a pair of roots lies on the imaginary axis and the system is marginally stable rather than stable.

## First-column Routh array construction

The third-row first entry for a cubic is $b_1=(a_2a_1-a_0)/a_2$. If $a_2>0$, its sign is the sign of $a_2a_1-a_0$; if this difference is negative the first column changes sign once after $a_2$, indicating two right-half-plane roots. For higher order the same pattern repeats: each new first-column entry is a determinant of the two preceding rows divided by the previous pivot. A zero first element in a row requires an epsilon substitution and an entire zero row requires the auxiliary polynomial method.

## Gain margin for a third-order loop

A unity-feedback loop with $G(s)=K/[s(s+a)(s+b)]$ for positive $a,b$ has characteristic polynomial $s^3+(a+b)s^2+ab s+K$. Applying the cubic Routh condition gives $K<a b(a+b)$. At the critical gain $K_{\max}=ab(a+b)$ the loop has a pair of imaginary-axis roots. The gain margin in absolute terms is therefore $K_{\max}$, and replacing $a,b$ by time constants changes the numerical bound accordingly.

## Derivation

The Routh array is constructed by Euclidean elimination on the even and odd coefficient rows. The determinant formula for each new entry performs one step of polynomial division, and the first column of the resulting array has the same inertia, meaning the same count of right-half-plane zeros, as the original polynomial. For a cubic the array is three rows: $[1,a_1]$, $[a_2,a_0]$ and $[b_1,0]$, with $b_1=(a_2a_1-a_0)/a_2$. Positive first column requires $1>0$, $a_2>0$ and $b_1>0$, which gives the stated inequality. Solving $b_1=0$ gives the critical constant term for the gain family.

## Worked example

For $s^3+5s^2+15s+K$, the critical gain is $K=5\times15=75$. For $s^3+4s^2+9s+20$, the first entry of the $s^1$ row is $b_1=(4\times9-20)/4=16/4=4.00$. For the loop with $G(s)=K/[s(s+2)(s+3)]$, the stability bound is $K_{\max}=2\times3\times(2+3)=30$, so gains between zero and thirty stabilize the loop.

## Counterexample

All positive coefficients are necessary for stability of a real polynomial but not sufficient. The cubic $s^3+s^2+s+2$ has positive coefficients 1,1,1,2, yet its Routh entry is $b_1=(1\times1-2)/1=-1$. The first column $1,1,-1$ has one sign change, so the polynomial has one pair of right-half-plane roots and is unstable despite the positive coefficients.

### Common mistake

The most common error is to assume that positive coefficients alone imply stability and to skip the determinant inequality. Another mistake is to treat the boundary $b_1=0$ as stable; at that point the roots are on the imaginary axis and the system oscillates without decay. Also remember to normalize the polynomial so its leading coefficient is positive before reading signs, and to handle zero pivots by the epsilon method rather than dividing by zero.

## Related concepts

This lesson builds on Closed-loop feedback, sensitivity and disturbance rejection and System type and steady-state tracking errors. It prepares Evans root-locus rules and asymptotes and Argument principle and Nyquist stability criterion.
