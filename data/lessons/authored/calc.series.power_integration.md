# Integração de séries de potências

Uma série de potências pode ser integrada termo a termo dentro do seu intervalo de convergência. A série resultante tem o mesmo raio de convergência, e seus coeficientes são os coeficientes antigos divididos pelo novo expoente.

## Integração termo a termo

Se \(f(x)=\sum a_n x^n\) em um intervalo em torno de zero, então
\[
\int_0^x f(t)\,dt=\sum_{n=0}^{\infty}\frac{a_n}{n+1}x^{n+1}.
\]
O coeficiente de \(x^{n+1}\) é \(a_n/(n+1)\). Uma questão de integração, portanto, se reduz a dividir um coeficiente por um número inteiro.

A constante de integração é fixada pelo limite inferior. Começar em zero elimina a constante e mantém a resposta como uma série de potências.

## A série logarítmica

A série geométrica é
\[
\sum_{n=0}^{\infty}x^n=\frac{1}{1-x}.
\]
Integrando a partir de zero, obtém-se
\[
\sum_{n=0}^{\infty}\frac{x^{n+1}}{n+1}=-\ln(1-x).
\]
O coeficiente de \(x^m\) é \(1/m\) para todo \(m\ge1\). Essa identidade é a origem de muitas séries logarítmicas e da soma harmônica alternada em \(x=-1\).

O raio de convergência continua sendo 1. No extremo \(x=1\) a série diverge, enquanto em \(x=-1\) ela converge para \(\ln2\).

## As séries das funções hiperbólicas inversas

Integrar a série geométrica par fornece outra família útil. Partindo de
\[
\sum_{n=0}^{\infty}x^{2n}=\frac{1}{1-x^2},
\]
a integração termo a termo produz
\[
\sum_{n=0}^{\infty}\frac{x^{2n+1}}{2n+1}=\operatorname{artanh}x.
\]
O coeficiente de \(x^{2k+1}\) é \(1/(2k+1)\). Apenas potências ímpares aparecem, e cada coeficiente é o inverso do expoente.
