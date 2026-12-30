# Diferenciando séries de potências

Uma série de potências pode ser diferenciada termo a termo dentro do seu intervalo de convergência. A diferenciação multiplica cada coeficiente pelo seu expoente e diminui o expoente em uma unidade.

## Diferenciação termo a termo

Se \(f(x)=\sum a_n x^n\), então
\[
f'(x)=\sum_{n=1}^{\infty}n a_n x^{n-1}.
\]
O coeficiente de \(x^{n-1}\) é \(n a_n\). O raio de convergência não muda, embora o comportamento nos extremos possa mudar.

Uma questão de diferenciação geralmente pede um coeficiente. Leia o expoente, multiplique pelo coeficiente correspondente e pare.

## A série geométrica

Diferenciar a série geométrica dá
\[
\frac{1}{(1-x)^2}=\sum_{n=1}^{\infty}n x^{n-1}.
\]
O coeficiente de \(x^k\) é \(k+1\). Os coeficientes crescem linearmente, e é por isso que o raio de convergência continua sendo 1 e que a série diverge em ambos os extremos.

Uma segunda diferenciação produz os coeficientes \(n(n-1)\) e a série para \(2/(1-x)^3\). Cada diferenciação aumenta o grau do polinômio do coeficiente.

## A série par

A série geométrica par é
\[
\sum_{n=0}^{\infty}x^{2n}=\frac{1}{1-x^2}.
\]
Diferenciando, obtém-se
\[
\sum_{n=1}^{\infty}2n x^{2n-1}=\frac{2x}{(1-x^2)^2}.
\]
Aparecem apenas potências ímpares. O coeficiente de \(x^{2k-1}\) é \(2k\), então os coeficientes são os números pares positivos em ordem.

As potências pares ausentes não são um acidente. A série original tinha apenas potências pares, e a diferenciação diminui cada expoente em uma unidade.
