# Teste da condensação de Cauchy

O teste da condensação de Cauchy substitui uma série de termos positivos por uma série esparsa. A série esparsa é frequentemente geométrica, de modo que uma questão de convergência se torna uma questão de álgebra sobre uma única razão.

## Condensando a série

Seja \(a_n\) não negativo e não crescente. A série original e a série condensada compartilham o mesmo comportamento de convergência:
\[
\sum_{n=1}^{\infty} a_n \quad \text{e} \quad \sum_{n=0}^{\infty} 2^n a_{2^n}.
\]
O termo condensado é \(b_n=2^n a_{2^n}\). Cada bloco de termos entre \(2^n\) e \(2^{n+1}-1\) é limitado superior e inferiormente por um múltiplo de \(b_n\), e é por isso que as duas séries não podem discordar.

Se um problema fornece \(a_n\), o primeiro passo é substituir \(2^n\) no lugar de \(n\) e simplificar. O expoente do termo condensado costuma ser toda a questão.

## A série geométrica condensada

Para a p-série \(a_n=1/n^p\), o termo condensado é
\[
b_n=2^n\cdot\frac{1}{(2^n)^p}=2^{n(1-p)}.
\]
Esta é geométrica de razão \(2^{1-p}\). Quando \(p>1\), a razão é menor que 1 e a série original converge. Quando \(p\le1\), a razão é pelo menos 1 e a série diverge.

O denominador da razão é uma potência de dois. Escrever a razão como \(1/m\) faz \(m=2^{p-1}\), que é um número inteiro para todo inteiro \(p\ge2\).

## Somando a série condensada

Quando a série condensada é geométrica, sua soma decorre do primeiro termo e da razão. O primeiro termo é \(b_0=a_1\). Para \(a_n=1/n^p\), esse termo é 1 e a soma é
\[
S=\frac{1}{1-2^{1-p}}=\frac{2^{p-1}}{2^{p-1}-1}.
\]
Um expoente maior aproxima o denominador do numerador, de modo que a soma se aproxima de 1 por cima. A soma condensada não é a soma da série original. É uma série de comparação, e apenas sua convergência ou divergência é compartilhada.
