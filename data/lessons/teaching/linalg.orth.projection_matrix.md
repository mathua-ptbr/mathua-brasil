# Projeção sobre um Subespaço

**Projeção:** A projeção de $v$ sobre um subespaço $U$ é o único vetor $p \in U$ tal que $v - p$ é ortogonal a $U$. É o ponto de $U$ mais próximo de $v$ e, para uma reta gerada por $u$, é dada pela fórmula da projeção escalar $\frac{v \cdot u}{u \cdot u} u$.

## O ponto mais próximo em um subespaço

O resíduo $v - p$ é perpendicular ao subespaço, então Pitágoras fornece $\|v - q\|^2 = \|v - p\|^2 + \|p - q\|^2$ para qualquer outro $q$ em $U$. A projeção, portanto, minimiza a distância, e é por isso que os mínimos quadrados são um problema de projeção.

## Resolvido: projetando sobre uma reta

1. Projete $(3,4)$ sobre a reta gerada por $(1,1)$.
2. O coeficiente é $(3 + 4)/(1 + 1) = 3,5$.
3. Assim, a projeção é $3,5(1,1) = (3,5; 3,5)$, e o resíduo $(3,4) - (3,5;3,5) = (-0,5;0,5)$ é ortogonal a $(1,1)$.

Projetar $(1,3)$ sobre a mesma reta dá $2(1,1) = (2,2)$, porque $(1+3)/2 = 2$.

## Matrizes de projeção

Para um subespaço com uma base ortonormal reunida como as colunas de $Q$, a projeção é $p = Q Q^T v$, e a matriz de projeção é $P = Q Q^T$. De modo mais geral, $P = A(A^T A)^{-1} A^T$ para qualquer matriz de base $A$. Uma matriz de projeção é simétrica e idempotente, $P^2 = P$, o que é a afirmação algébrica de que projetar duas vezes não muda nada.
