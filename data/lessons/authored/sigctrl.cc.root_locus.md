# Evans root-locus rules and asymptotes

The root locus traces closed-loop pole positions as a single gain parameter varies from zero to infinity. Evans rules determine branch start and end points, asymptotes and real-axis segments without repeated root solving. The angle and magnitude conditions allow quantitative checks at selected points and explain how feedback gain moves poles toward or away from instability.

## Definition

For a unity-feedback system with open-loop transfer function $K L(s)$ where $L(s)$ is a rational function of degree $n$ in the denominator and $m$ in the numerator, the root locus is the set of $s$ satisfying $1+K L(s)=0$ for $K\ge0$. This complex equation separates into the angle condition $\angle L(s)=(2k+1)180^\circ$ and the magnitude condition $K=1/|L(s)|$. There are $n$ branches, starting at the $n$ open-loop poles for $K=0$ and ending at the $m$ open-loop zeros or at infinity as $K\to\infty$. The $n-m$ asymptotes have centroid $\sigma_a=(\sum p_i-\sum z_i)/(n-m)$ and angles $(2k+1)180^\circ/(n-m)$ for $k=0,\dots,n-m-1$.

## Centroid of asymptotes

The sum of open-loop poles minus the sum of open-loop zeros divided by the difference in their counts locates the common intersection point of all asymptotes. For poles at 0, $-p$ and $-q$ with one zero at $-z$, the centroid is $\sigma_a=(0-p-q+z)/(3-1)$. Moving the zero farther left reduces the numerator and shifts the centroid left; adding a pole shifts it left by the pole whenever the difference in counts changes accordingly.

## Asymptote angles and branch count

If there are $q=n-m$ more poles than zeros, $q$ branches go to infinity along equally spaced rays at angles $(2k+1)180^\circ/q$. Branch index $k$ runs from zero to $q-1$. For $q=3$ the angles are $60^\circ$, $180^\circ$ and $300^\circ$; for $q=4$ they are $45^\circ$, $135^\circ$, $225^\circ$ and $315^\circ$. More asymptotes reduce the angular spacing between adjacent branches.

## Magnitude condition on the real axis

At any real point $s=-r$ on the locus, the magnitude condition determines the gain $K=1/|L(-r)|$. For $L(s)=1/[(s+p)(s+q)]$ with $r>p,q$, this is $K=|(-r+p)(-r+q)|=(r-p)(r-q)$. A real point lies on the locus only when it also satisfies the angle condition, which requires an odd number of real open-loop poles and zeros to its right along the real axis.

## Derivation

Substitute $L(s)=N(s)/D(s)$ into $1+KL(s)=0$ to get $D(s)+KN(s)=0$. At $K=0$ the roots are the poles $D(s)=0$; as $K\to\infty$ the first $m$ branches terminate at zeros $N(s)=0$ and the remaining $n-m$ roots grow like $(-K)^{1/(n-m)}$ times the leading coefficient ratio. Balancing the highest-degree terms $s^n+K s^m=0$ yields the asymptotic angles $(2k+1)180^\circ/(n-m)$. Dividing the next-order terms determines the centroid. Writing the complex equation in polar form gives the magnitude and angle conditions separately.

## Worked example

For open-loop poles at 0, $-2$ and $-6$ with one zero at $-4$, the centroid is $(0-2-6+4)/(3-1)=(-4)/2=-2.00$. With $n=4$ and $m=1$, there are 3 asymptotes and branch $k=1$ has angle $(2\times1+1)180^\circ/3=180.00^\circ$. For $L(s)=1/[(s+2)(s+5)]$ at the real point $s=-8$, the magnitude condition gives $K=(8-2)(8-5)=6\times3=18$.

## Counterexample

One might assume the asymptotes always radiate from the origin. For open-loop poles at 0, $-2$ and $-4$ with no zeros, the centroid is $(0-2-4)/3=-2.00$, not zero, so the three asymptotes meet at $s=-2$. Similarly, if zeros are present the centroid shifts toward the zeros; ignoring zeros gives the wrong intersection point and misplaces the asymptotic branches.

### Common mistake

Common errors include using the number of zeros as the branch count instead of the number of poles, forgetting the $(n-m)$ denominator in the centroid and mixing degrees with radians in the angle formula. Another frequent trap is to forget that complex branches occur in conjugate pairs for real coefficients, which halves the number of independently drawn upper-plane branches.

## Related concepts

This lesson builds on Routh-Hurwitz algebraic stability criterion and Poles, zeros and geometric frequency response. It prepares Gain margin, phase margin and robustness and Lead and lag frequency-domain compensators.
