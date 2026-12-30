# Stable age distribution and net reproductive rate

A primitive nonnegative Leslie matrix has a unique positive dominant eigenvalue and a positive eigenvector. The dominant eigenvalue gives the asymptotic per-generation multiplier while the net reproductive rate $R_0$ measures the expected number of daughters produced by a newborn over her lifetime. Generation time converts $R_0$ into the intrinsic rate of increase, connecting cohort life-table reasoning to matrix population models.

## Model assumptions

For a Leslie matrix $L$ with nonnegative entries and a positive survival path from young to older classes plus some reproduction, Perron-Frobenius applies: there is a unique positive eigenvalue $\lambda_+$ strictly larger in magnitude than all other eigenvalues and a positive eigenvector. The net reproductive rate for a two-age life table is $R_0=f_1+s_1 f_2$, where $f_i$ is expected daughters in age class $i$ and $s_1$ is survival from age 1 to age 2. Generation time $T$ is the age-weighted mean maternity divided by $R_0$. The intrinsic rate satisfies $\lambda_+=e^r$ with $r=\ln\lambda_+$.

## Perron-Frobenius theorem for Leslie matrices

For a nonnegative matrix $L$ that is primitive, meaning some power $L^m$ has all positive entries, Perron-Frobenius guarantees a unique positive real eigenvalue $\lambda_+$ with $\lambda_+>|\lambda_i|$ for every other eigenvalue, a positive right eigenvector $\mathbf{v}$ and a positive left eigenvector $\mathbf{w}$. Biologically the right eigenvector is the stable age distribution and the left eigenvector gives reproductive values. The condition holds for a Leslie matrix when there is positive survival and reproduction connecting all classes so that the graph of the matrix is strongly connected and aperiodic. The long-run growth factor of total population is $\lambda_+$, even though early transients may depend on the initial age vector.

## Net reproductive rate R0

For a two-age life table the net reproductive rate is the sum over ages of survival to age $x$ times fecundity at age $x$: $R_0=\sum_x l_x m_x$. With $l_1=1$ and $l_2=s_1$, this gives $R_0=f_1+s_1 f_2$. $R_0$ counts daughters per newborn female over her lifetime ignoring timing. If $R_0>1$ each cohort replaces and exceeds itself; if $R_0<1$ the cohort shrinks; if $R_0=1$ the population is stationary in the long run under constant conditions. In the two-stage matrix, $\det(L)= -f_2 s_1$ and the positive eigenvalue satisfies $\lambda_+^2=f_1\lambda_++f_2 s_1$, which is not equal to $R_0$ in general because $R_0$ ignores the timing of reproduction.

## Generation time and intrinsic rate of increase

The cohort generation time is $T=\frac{\sum_x x l_x m_x}{\sum_x l_x m_x}$. For two ages this is $T=\frac{f_1+2s_1 f_2}{f_1+s_1 f_2}$. If reproduction occurs only at age 1 then $T=1$; if only at age 2 then $T=2$. The intrinsic rate of increase in continuous time is $r=\ln\lambda_+$, where $\lambda_+=\frac{f_1+\sqrt{f_1^2+4f_2 s_1}}{2}$. The Euler-Lotka relation for continuous age is $\sum_x l_x m_x e^{-rx}=1$. A common approximation is $r\approx \ln R_0/T$, which is exact only when all reproduction happens at the same age. In the two-age matrix, $r$ is the exponential growth rate corresponding to the discrete eigenvalue.

## Worked example

Consider $f_1=2$, $f_2=10$ and $s_1=0.5$. Then $R_0=f_1+s_1 f_2=2+0.5\cdot 10=7$ daughters per newborn. Generation time is $T=(2+2\cdot 0.5\cdot 10)/7=(2+10)/7=12/7\approx 1.714$ generations. The dominant eigenvalue solves $\lambda^2-2\lambda-10\cdot 0.5=0$, so $\lambda=(2+\sqrt{4+20})/2=(2+\sqrt{24})/2\approx 3.449$. The intrinsic rate is $r=\ln 3.449\approx 1.238$ per generation. The approximation $\ln R_0/T=\ln 7/1.714\approx 1.135$ is close but not equal because reproduction is spread across two ages.

## Counterexample and limitations

Perron-Frobenius does not apply when the matrix is reducible, for example when survival from one class to the next is zero and no reproduction links the classes. In that case different classes can grow at different rates and no single positive stable distribution exists on the whole space. Another failure is to equate $R_0$ with $\lambda_+$ when ages are explicit; for a life table with delayed reproduction $R_0$ can exceed one while early growth is slow. Finally, $r\approx \ln R_0/T$ is an approximation and can be off substantially when generation times are spread.

### Common mistake

Students often compute $R_0$ as the sum of the first row of the Leslie matrix and omit survival weighting. They also write $\lambda=R_0$ or $r=R_0-1$ without checking timing. When asked for the stable age distribution they sometimes report the eigenvector entries as absolute counts rather than fractions, though the eigenvector scale is arbitrary.

## Related concepts

This lesson builds on Leslie matrices and eigenvalues. It prepares for next-generation matrices in epidemiology and for life-history theory.
