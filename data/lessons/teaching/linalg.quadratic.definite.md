# Formas quadráticas e definição de sinal

**Forma quadrática:** Para uma matriz simétrica $A$, a forma quadrática é $q(x) = x^T A x = \sum_i a_{ii} x_i^2 + 2\sum_{i<j} a_{ij} x_i x_j$. A definição de sinal descreve o seu sinal: definida positiva se $q(x) > 0$ para todo $x$ não nulo, definida negativa se $q(x) < 0$, indefinida se assume ambos os sinais, e semidefinida se pode ser zero fora da origem.

## De uma matriz simétrica para uma forma quadrática

A parte simétrica de uma matriz determina a forma quadrática, porque a parte antissimétrica se cancela em $x^T A x$. Em uma base ortonormal de autovetores, a forma se torna $\lambda_1 y_1^2 + \dots + \lambda_n y_n^2$, de modo que os sinais dos autovalores decidem a definição de sinal.

## Resolvido: classificando formas 2x2

1. $q(x,y) = x^2 + y^2$ é definida positiva: é uma soma de quadrados e se anula apenas na origem.
2. $q(x,y) = x^2 - y^2$ é indefinida: positiva em $(1,0)$ e negativa em $(0,1)$.
3. A forma com matriz $[[2,1],[1,2]]$ tem autovalores 3 e 1, ambos positivos, logo é definida positiva.

## Critério de Sylvester

Uma matriz simétrica é definida positiva exatamente quando todos os seus menores principais líderes são positivos. Para $[[a,b],[b,c]]$ isso significa $a > 0$ e $ac - b^2 > 0$. O teste do determinante é o caso 2x2 da mesma regra, e é por isso que um determinante positivo sozinho não basta: a entrada líder também deve ser positiva.
