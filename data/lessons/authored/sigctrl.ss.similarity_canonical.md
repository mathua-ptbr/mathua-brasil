# Similarity transforms and controllable canonical forms

A similarity transformation changes state coordinates without changing input-output behavior or the eigenvalues of the system. It can put a realization into canonical forms such as observable or controllable companion form that expose polynomial coefficients directly. Invariants such as trace, determinant and characteristic polynomial identify similarity classes and detect modeling errors.

## Definition

Two state-space realizations are related by the similarity transformation $x=T\tilde{x}$ with invertible matrix $T$ when $\tilde{A}=T^{-1}AT$, $\tilde{B}=T^{-1}B$, $\tilde{C}=CT$ and $\tilde{D}=D$. The characteristic polynomial $\det(sI-A)$ and transfer matrix $C(sI-A)^{-1}B+D$ are unchanged. For a monic polynomial $s^n+a_{n-1}s^{n-1}+\cdots+a_0$, the controllable canonical companion matrix is $A_c=\begin{pmatrix}0&1&\cdots&0\\\vdots&\ddots&\ddots&\vdots\\0&\cdots&0&1\\-a_0&-a_1&\cdots&-a_{n-1}\end{pmatrix}$ with $B_c=[0,\cdots,0,1]^T$. Its trace equals $-a_{n-1}$, its determinant equals $(-1)^n a_0$, and its characteristic polynomial has the original coefficients.

## Similarity invariance of characteristic polynomial

Because $sI-\tilde{A}=T^{-1}(sI-A)T$ and determinants multiply, $\det(sI-\tilde{A})=\det(T^{-1})\det(sI-A)\det(T)=\det(sI-A)$. Consequently trace and determinant are invariant under similarity. For any $2\times2$ matrix with trace $\tau$ and determinant $\delta$, the eigenvalues satisfy $\lambda_1+\lambda_2=\tau$ and $\lambda_1\lambda_2=\delta$, so $\operatorname{tr}(A^2)=\lambda_1^2+\lambda_2^2=\tau^2-2\delta$ is also similarity invariant.

## Trace and determinant invariants from entries

For $A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$, the trace is $a+d$ and the determinant is $ad-bc$. The characteristic polynomial is $s^2-(a+d)s+(ad-bc)$, so the coefficient of $s$ is $-(a+d)$. Computing these invariants from entries requires no eigenvalue solver and immediately reveals instability if all coefficients are not sign compatible with Hurwitz criteria. The coefficient of $s$ cannot change under any invertible coordinate change.

## Controllable canonical companion matrix

In controller canonical form the last row contains the negatives of the polynomial coefficients. For a third-order polynomial $s^3+a_2s^2+a_1s+a_0$, the companion matrix has diagonal entries 0, 0 and $-a_2$ because the $s^2$ coefficient appears in the last diagonal position. Its trace is therefore $-a_2$, its determinant is $-a_0$ and its characteristic polynomial reproduces the coefficients by construction. Changing state coordinates from an arbitrary controllable realization to this form preserves the transfer function.

## Derivation

$\det(sI-T^{-1}AT)=\det(T^{-1}(sI-A)T)=\det(T^{-1})\det(sI-A)\det(T)=\det(sI-A)$. Expanding the determinant of a $2\times2$ matrix gives $s^2-(a+d)s+(ad-bc)$, identifying trace and determinant. For the companion matrix, expand $\det(sI-A_c)$ along the last row or use the standard companion determinant identity to recover $s^n+a_{n-1}s^{n-1}+\cdots+a_0$. The transpose of the companion matrix gives the observable canonical form with the coefficients placed in the last column.

## Worked example

For $A=\begin{pmatrix}2&1\\3&4\end{pmatrix}$, the trace is $2+4=6$, the determinant is $2\times4-1\times3=5$ and $\operatorname{tr}(A^2)=6^2-2\times5=36-10=26$. The coefficient of $s$ in $\det(sI-A)$ is $-6$. For the third-order polynomial $s^3+5s^2-2s+3$, the controllable companion matrix has trace $-5$ and determinant $-3$.

## Counterexample

Similarity transformations preserve eigenvalues, trace and determinant but not every matrix property or individual entry. The matrix $A=\begin{pmatrix}1&1\\0&2\end{pmatrix}$ is similar to the diagonal matrix $\operatorname{diag}(1,2)$ because both have eigenvalues one and two, yet the entries and norms of the two matrices differ. Also a general non-orthogonal similarity does not preserve symmetry or positive definiteness of a state matrix, so those properties must not be assumed invariant.

### Common mistake

A common mistake is to assume that similar matrices share entries or individual row sums rather than invariants such as trace, determinant and characteristic polynomial. Another is to forget the minus signs in the last row of the controllable canonical form and place $+a_0$ instead of $-a_0$. Finally not every matrix is diagonalizable; repeated eigenvalues may require a Jordan form rather than distinct eigenvectors.

## Related concepts

This lesson builds on State-space models and matrix exponential response and Matrix rank. It prepares Kalman controllability rank test and Gramian, Observability rank test and duality and State feedback and Ackermann pole placement.
