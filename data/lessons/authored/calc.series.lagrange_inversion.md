# Inversão de Lagrange

A inversão de Lagrange extrai os coeficientes de uma função inversa sem resolver explicitamente para a função. É a ferramenta padrão para problemas de contagem enunciados por uma equação implícita.

## A fórmula de inversão

Suponha que \(w=z\phi(w)\) e \(\phi(0)\ne0\). O coeficiente de \(z^n\) na solução \(w(z)\) é
\[
[z^n]w(z)=\frac1n[t^{n-1}]\phi(t)^n.
\]
É necessário apenas um coeficiente de uma potência de \(\phi\). Para \(n\) pequeno, o teorema binomial conclui o cálculo.

A fórmula é válida para \(n\ge1\). O termo constante é zero porque \(w(0)=0\). Cada aplicação, portanto, começa expandindo \(\phi(t)^n\) e lendo o termo um grau abaixo de \(n\).

## O caso exponencial

Tome \(w=z e^w\), de modo que \(\phi(t)=e^t\). Então \(\phi(t)^n=e^{nt}\), e o coeficiente de \(t^{n-1}\) é \(n^{n-1}/(n-1)!\). Dividindo por \(n\), obtém-se
\[
[z^n]w=\frac{n^{n-1}}{n!}.
\]
Esses são os coeficientes da função árvore. Para \(n=1\), o coeficiente é 1 e, para \(n=2\), é 1. Para \(n=3\), é \(3/2\).

## Coeficientes de Catalan

Tome \(w=z/(1-w)\), que é equivalente a \(w=z(1+w+\cdots)\). A solução é a função geradora dos números de Catalan. A fórmula de inversão com \(\phi(t)=1/(1-t)\) fornece
\[
[z^n]w=\frac{1}{n+1}\binom{2n}{n}.
\]
Os primeiros valores são 1, 1, 2, 5, 14 e 42. Eles contam árvores binárias, parênteses balanceados e muitas outras estruturas. O coeficiente é sempre um número inteiro, embora a fórmula contenha uma divisão.
