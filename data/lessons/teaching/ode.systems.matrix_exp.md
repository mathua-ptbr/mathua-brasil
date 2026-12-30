# A Exponencial de Matrizes

**Exponencial de matriz:** Para uma matriz quadrada $A$, $e^{At} = \sum_{n=0}^{\infty} (At)^n/n!$. A série converge para toda matriz, e é o análogo matricial da exponencial escalar.

## A definição por série

A definição copia a série escalar, com o produto matricial no lugar da multiplicação. Para uma matriz diagonal as potências agem entrada a entrada, então a exponencial é diagonal com as entradas exponenciadas. Para uma matriz nilpotente a série termina, porque alguma potência da matriz é zero.

## Resolvido: matrizes diagonal e nilpotente

1. Para $A = \operatorname{diag}(2,3)$, $e^A = \operatorname{diag}(e^2,e^3)$.
2. Para $A = [[0,1],[0,0]]$, $A^2 = 0$, então $e^A = I + A = [[1,1],[0,1]]$.
3. Em ambos os casos $e^{At}$ resolve $x' = Ax$ com $x(0) = I$.

## Resolvendo x' = Ax

Derivando a série termo a termo obtém-se $\frac{d}{dt}e^{At} = A e^{At}$, e em $t = 0$ a exponencial é a identidade. Então $x(t) = e^{At}x_0$ resolve o problema de valor inicial. Quando $A$ é diagonalizável, $e^{At} = P e^{Dt} P^{-1}$; a exponencial de matrizes é a maneira limpa de escrever a solução, tenha ou não a base de autovetores completa.
