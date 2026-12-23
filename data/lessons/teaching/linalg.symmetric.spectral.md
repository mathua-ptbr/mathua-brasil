# O Teorema Espectral

**Teorema espectral:** Toda matriz simétrica real é ortogonalmente diagonalizável. Existem uma matriz ortogonal $Q$ e uma matriz diagonal $\Lambda$ com entradas reais tais que $A = Q\Lambda Q^T$, de modo que as colunas de $Q$ formam uma base ortonormal de autovetores.

## Matrizes simétricas têm autovalores reais

Se $Ax = \lambda x$ com $x$ não nulo, então $\lambda\|x\|^2 = x^T A x$. Para uma matriz $A$ simétrica real, o escalar $x^T A x$ é real, logo $\lambda$ é real. Autovetores associados a autovalores distintos são ortogonais: a simetria transforma $x^T A y$ tanto em $\mu x^T y$ quanto em $\lambda x^T y$, forçando $(\lambda - \mu)x^T y = 0$.

## Resolvido: diagonalização ortogonal de uma matriz simétrica

1. Tome $A = [[2, 1], [1, 2]]$.
2. O polinômio característico é $(2-\lambda)^2 - 1 = \lambda^2 - 4\lambda + 3$, então os autovalores são 3 e 1.
3. Os autovetores são $(1,1)$ para 3 e $(1,-1)$ para 1; eles são ortogonais, e normalizando obtemos $Q = \frac{1}{\sqrt2}[[1,1],[1,-1]]$.

## Por que a ortogonalidade importa

Uma base ortonormal de autovetores significa que $Q^{-1} = Q^T$, então nenhuma matriz inversa é necessária. A decomposição expõe uma forma quadrática como uma soma ponderada de quadrados, o que é a base para testes de definição de sinal e para a análise de componentes principais. Ela também torna as potências fáceis: $A^k = Q\Lambda^k Q^T$, porque os fatores internos $Q^TQ$ se reduzem à identidade.
