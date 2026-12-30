# Lax-Milgram theorem

The Lax-Milgram theorem solves variational equations $B(u,v)=f(v)$ for every bounded linear functional $f$ when the sesquilinear form $B$ is bounded and coercive. Coercivity, rather than symmetry, is the key condition and yields a stability bound and uniqueness.

## Coercive bilinear forms and the theorem

Let $H$ be a real or complex Hilbert space and let $B:H\times H\to\mathbb{F}$ be a sesquilinear form that is bounded, $|B(u,v)|\le M\|u\|\|v\|$ for all $u,v\in H$, and coercive, meaning there exists $\alpha>0$ with $\operatorname{Re}B(u,u)\ge\alpha\|u\|^2$ for all $u\in H$.

## Theorem

For every bounded linear functional $f\in H^*$ there exists a unique $u\in H$ with $B(u,v)=f(v)$ for all $v\in H$, and $\|u\|\le\|f\|/\alpha$.

### Proof sketch

**Proof sketch:** for each $u$ the functional $v\mapsto B(u,v)$ is bounded, so Riesz representation gives a unique $Au\in H$ with $B(u,v)=\langle Au,v\rangle$. The map $A$ is bounded, injective and has closed range: coercivity gives $\alpha\|u\|^2\le|B(u,u)|\le\|Au\|\|u\|$, so $\|Au\|\ge\alpha\|u\|$. If $w\perp\operatorname{ran}A$, then $B(w,w)=\langle Aw,w\rangle=0$ forces $w=0$, so the range is dense; a closed dense subspace is all of $H$, hence $A$ is invertible and $u=A^{-1}g$ where $g$ represents $f$.

## Worked example

With $\|f\|=a=9$ and coercivity $\alpha=1/d$ with $d=7$, the stability bound is $a d=63$.

## Energy identity and the symmetric variational case

For any solution $u$ of $B(u,v)=f(v)$ for all $v$, taking $v=u$ gives the **energy identity** $B(u,u)=f(u)$. When $B$ is symmetric and real-valued, $u$ is the unique minimizer of the functional $J(v)=\tfrac12 B(v,v)-f(v)$: expanding $J(u+w)$ using symmetry gives $J(u+w)=J(u)+\tfrac12 B(w,w)\ge J(u)$ by coercivity. On $\mathbb{R}$ take $B(u,v)=c u v$ with $c=7>0$ and $f(v)=b v$ with $b=25$. The equation $c u v=b v$ for all $v$ gives $u=b/c=25/7$. The energy is $B(u,u)=c u^2=b^2/c=625/7=89.2857\ldots$, which rounds to 89.29. The energy identity holds even without symmetry, but the minimization interpretation requires symmetry so that $B(u,w)=B(w,u)$ and the cross terms cancel.

## Finite-dimensional diagonal systems

When $H=\mathbb{R}^2$ with the Euclidean inner product and $B(u,v)=u^T A v$ for a symmetric positive definite matrix $A$, the Lax-Milgram solution of $B(u,v)=f(v)$ for all $v$ is simply $u=A^{-1}f$. For the diagonal matrix $A=\operatorname{diag}(a,d)$ with $a=4$ and $d=7$, and right-hand side $f=(r,s)=(12,28)$, the solution is $u=(r/a,s/d)=(3,4)$, whose component sum is 7. Coercivity holds with $\alpha=\min(a,d)=4>0$ and boundedness with $M=\max(a,d)=7$. The matrix form shows why symmetry is convenient but not necessary: a nonsymmetric coercive matrix also gives a unique solution, though the variational functional has a nonsymmetric quadratic part. The stability bound says the map $f\mapsto u$ is a bounded linear inverse of the Riesz operator with norm at most $1/\alpha$.

## Counterexample

On $\mathbb{R}^2$ let $B(u,v)=u_1v_1$, so $B$ is bounded and satisfies $B(u,u)=u_1^2\ge0$. It is not coercive because $\alpha=0$ is the best constant: taking $u=(0,1)$ gives $B(u,u)=0$ while $\|u\|=1$. For the bounded functional $f(v)=v_2$, the equation $B(u,v)=f(v)$ would require $u_1v_1=v_2$ for all $v=(v_1,v_2)$, which is impossible. This shows that boundedness alone does not guarantee existence or uniqueness; the positive coercivity constant $\alpha>0$ is essential.

### Common mistake

Assuming symmetry is required for Lax-Milgram, or forgetting to check coercivity and boundedness on the correct Hilbert space norm. Symmetry is needed only for the variational characterization as a minimizer of an energy functional; existence and uniqueness hold for nonsymmetric coercive forms. Also the estimate $\|u\|\le\|f\|/\alpha$ uses $\operatorname{Re}B(u,u)$, so for complex forms one must keep the real part.

## Related concepts

This lesson builds on Sobolev spaces on domains and the Riesz representation theorem. It prepares weak solutions of elliptic equations, Galerkin methods and the Hille-Yosida theory of semigroups.
