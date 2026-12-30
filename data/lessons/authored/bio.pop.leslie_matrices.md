# Age-structured Leslie matrix dynamics

Age structure matters because individuals of different ages survive and reproduce differently. A Leslie matrix projects a vector of age-class counts forward one time step by combining age-specific fecundities in the first row with age-specific survival probabilities on the subdiagonal. The dominant eigenvalue gives the long-run growth factor and its eigenvector gives the stable age distribution.

## Model assumptions

For a population with $k$ discrete age classes let $\mathbf{n}_t=(n_{1,t},\dots,n_{k,t})^T$ where $n_{i,t}$ counts females in age class $i$. The Leslie matrix $L$ has first row $(f_1,\dots,f_k)$ of age-specific fecundities, subdiagonal entries $s_i\in[0,1]$ giving survival from age $i$ to age $i+1$ and zeros elsewhere. The projection is $\mathbf{n}_{t+1}=L\mathbf{n}_t$. Only females are modeled, time steps match the age-class width and survival and fecundity are constant. A two-stage matrix is $L=\begin{pmatrix}f_1&f_2\\s_1&0\end{pmatrix}$.

## Leslie matrix construction

For two age classes the projection is $n_{1,t+1}=f_1 n_{1,t}+f_2 n_{2,t}$ and $n_{2,t+1}=s_1 n_{1,t}$. Written in matrix form this is $\begin{pmatrix}n_{1,t+1}\\n_{2,t+1}\end{pmatrix}=\begin{pmatrix}f_1&f_2\\s_1&0\end{pmatrix}\begin{pmatrix}n_{1,t}\\n_{2,t}\end{pmatrix}$. The total next population is $n_{1,t+1}+n_{2,t+1}=f_1 n_{1,t}+f_2 n_{2,t}+s_1 n_{1,t}$. A survival probability must satisfy $0\le s_1\le 1$ and fecundities must be nonnegative. If a class has no reproduction and no survival from the preceding class it becomes transiently empty under repeated projection.

## Eigenvalues and asymptotic growth

Seek solutions of the form $\mathbf{n}_t=\lambda^t\mathbf{v}$. Substitution into $\mathbf{n}_{t+1}=L\mathbf{n}_t$ gives $L\mathbf{v}=\lambda\mathbf{v}$, so $\lambda$ is an eigenvalue. For the two-stage matrix the characteristic equation is $\det(L-\lambda I)=(f_1-\lambda)(-\lambda)-f_2 s_1=0$, which expands to $\lambda^2-f_1\lambda-f_2 s_1=0$. The roots are $\lambda_{\pm}=\frac{f_1\pm\sqrt{f_1^2+4f_2 s_1}}{2}$. With nonnegative fecundities and survival the dominant eigenvalue $\lambda_+$ is real, nonnegative and larger in magnitude than any other eigenvalue by Perron-Frobenius. Long-run growth is approximately $\lambda_+^t$ times the dominant eigenvector.

## Derivation

### Stable age distribution

The eigenvector $\mathbf{v}$ corresponding to $\lambda_+$ gives the stable age distribution. For the two-stage matrix, the second row of $L\mathbf{v}=\lambda\mathbf{v}$ gives $s_1 v_1=\lambda v_2$, so $v_2/v_1=s_1/\lambda_+$. Normalizing $v_1+v_2=1$ gives the fraction in stage 2 as $\frac{v_2}{v_1+v_2}=\frac{s_1}{\lambda_+ + s_1}$ and the fraction in stage 1 as $\frac{\lambda_+}{\lambda_+ + s_1}$. As time proceeds, the age proportions converge to this vector if the matrix is primitive. Perron-Frobenius also guarantees that a nonnegative eigenvector exists for $\lambda_+$, which makes the stable distribution biologically meaningful.

## Worked example

Let $f_1=0$, $f_2=12$ and $s_1=0.5$, a semelparous organism breeding only in its second year. The characteristic equation is $\lambda^2-0\cdot\lambda-12\cdot 0.5=0$, so $\lambda^2=6$ and $\lambda_+=\sqrt{6}\approx 2.449$. The stable stage-2 fraction is $s_1/(\lambda_+ + s_1)=0.5/(2.449+0.5)\approx 0.1695$, which is 16.95 percent. If the current vector is $(40,60)^T$, the next vector is $(12\cdot 60, 0.5\cdot 40)^T=(720,20)^T$ with total 740. Repeating drives the ratio toward $v_2/v_1=0.5/2.449\approx 0.204$.

## Counterexample and limitations

A Leslie matrix can have negative eigenvalues, for example when $f_1=0$ and $f_2 s_1>0$ the two roots are $\pm\sqrt{f_2 s_1}$. The negative root has the same magnitude as the positive root, so the population can show period-two oscillations before the positive mode dominates if the initial vector has a component along the negative eigenvector. For a primitive matrix with positive loop structure the dominant eigenvalue is strictly greater in magnitude. Another limitation is that the matrix assumes constant environment and no density dependence; adding density dependence turns the linear projection into a nonlinear map whose dynamics can differ radically.

### Common mistake

Students often use the sum of the first row as the population growth rate, but that sum is the total fecundity if all classes were equally abundant, not the eigenvalue. They also forget to include survival of stage 1 in the total next population, computing only births. Finally, they may call the eigenvector a population count when it is only a proportionality vector; its scale is arbitrary and must be normalized to compare fractions.

## Related concepts

This lesson builds on matrices, eigenvalues and exponential growth. It leads to Perron-Frobenius theory for age-structured populations, generation time and the Euler-Lotka equation.
