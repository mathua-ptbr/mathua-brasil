# Teste de Raabe

O teste de Raabe mede o quão distante a razão entre termos consecutivos está de 1. Ele é mais preciso que o teste da razão quando a razão tende a 1, que é exatamente o caso em que o teste da razão não consegue decidir.

## O limite de Raabe

Para uma série de termos positivos, defina
\[
L=\lim_{n\to\infty} n\left(1-\frac{a_{n+1}}{a_n}\right).
\]
Se \(L>1\) a série converge. Se \(L<1\) ela diverge. Se \(L=1\) o teste não fornece informação.

A expressão dentro do limite compara a razão com 1 na escala \(1/n\). Uma razão que se comporta como \(1-c/n\) produz o limite \(c\). A convenção de sinal importa: um limite positivo maior que 1 significa que os termos diminuem um pouco mais rápido que os termos harmônicos.

## Termos de lei de potência

Para \(a_n=1/n^p\),
\[
\frac{a_{n+1}}{a_n}=\left(\frac{n}{n+1}\right)^p=\left(1+\frac1n\right)^{-p}.
\]
A expansão binomial fornece \(1-p/n+O(1/n^2)\). Multiplicar a diferença em relação a 1 por \(n\) deixa \(p\), então \(L=p\) e o teste recupera a regra da série-p.

O mesmo cálculo funciona quando o numerador é um múltiplo constante. Um fator constante se cancela na razão e não altera \(L\).

## Termos de potência deslocados

Um deslocamento no denominador altera o limite pelo tamanho do deslocamento. Para \(a_n=1/(n^p(n+1))\),
\[
\frac{a_{n+1}}{a_n}=\left(1+\frac1n\right)^p\frac{n+1}{n+2}.
\]
O primeiro fator contribui com \(p/n\) para a expansão e o segundo contribui com \(1/n\). Portanto \(L=p+1\).

Para um numerador que cresce como \((n+1)^q\), o numerador contribui com \(q/n\) com o sinal oposto, então \(L=p-q\). O teste, portanto, lê a diferença entre as taxas de crescimento do numerador e do denominador.
