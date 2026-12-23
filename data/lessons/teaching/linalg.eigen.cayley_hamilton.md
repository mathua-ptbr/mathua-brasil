# O Teorema de Cayley-Hamilton

**Teorema de Cayley-Hamilton:** Toda matriz quadrada satisfaz seu próprio polinômio característico. Se $p(\lambda) = \det(A - \lambda I)$, então $p(A) = 0$, em que o termo constante é multiplicado pela matriz identidade.

## Toda matriz satisfaz seu polinômio característico

O teorema vale mesmo quando a matriz não é diagonalizável, e é isso que o torna um resultado estrutural, e não uma consequência de haver autovetores suficientes. Para uma matriz 2x2 com polinômio característico $\lambda^2 - \operatorname{tr}(A)\lambda + \det(A)$, ele fornece $A^2 - \operatorname{tr}(A)A + \det(A)I = 0$.

## Resolvido: um exemplo 2x2

1. Tome $A = [[2,1],[1,2]]$.
2. O polinômio característico é $\lambda^2 - 4\lambda + 3$, então Cayley-Hamilton fornece $A^2 - 4A + 3I = 0$.
3. Verificação: $A^2 = [[5,4],[4,5]]$, $-4A = [[-8,-4],[-4,-8]]$ e $+3I = [[3,0],[0,3]]$; a soma é a matriz nula.

## Potências e o polinômio minimal

A relação reescreve $A^2$ como $4A - 3I$, e multiplicar por $A$ reescreve toda potência superior como uma combinação de $I$ e $A$. O polinômio minimal é o polinômio mônico de menor grau que anula $A$; ele divide o polinômio característico, e a igualdade vale quando os autovalores são distintos. Cayley-Hamilton é, portanto, a razão pela qual as potências de uma matriz vivem em um espaço de dimensão finita gerado por suas potências menores.
