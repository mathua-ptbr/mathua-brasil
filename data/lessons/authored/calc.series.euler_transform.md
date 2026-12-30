# Transformação de Euler para séries

A transformação de Euler converte uma série alternada em uma nova série construída a partir de diferenças finitas progressivas. A nova série frequentemente converge mais rápido e, para termos geométricos, sua soma pode ser escrita em forma fechada.

## Diferenças finitas progressivas

Para uma sequência \(a_n\), a diferença finita progressiva é \(\Delta a_n=a_n-a_{n+1}\). As diferenças de ordem superior são aplicadas repetidamente. A transformação de Euler é
\[
\sum_{n=0}^{\infty}(-1)^n a_n=\sum_{k=0}^{\infty}\frac{\Delta^k a_0}{2^{k+1}}.
\]
O fator \(2^{k+1}\) é o preço de substituir os sinais alternados por um meio a cada passo.

Para uma sequência geométrica \(a_n=r^n\), a primeira diferença é \((1-r)r^n\). Repetindo a operação, obtém-se \(\Delta^k a_0=(1-r)^k\). O coeficiente transformado é, portanto, \((1-r)^k/2^{k+1}\).

## Termos geométricos

Uma série geométrica alternada tem soma conhecida. A transformação de Euler a reproduz. A série transformada é geométrica de razão \((1-r)/2\), então sua soma é
\[
\frac{1}{1-(1-r)/2}=\frac{1}{1+r}.
\]
A série geométrica alternada original também soma \(1/(1+r)\). A transformação não alterou o valor, apenas a representação.

Para \(r=1/2\), a razão transformada é \(1/4\). Para \(r=3/4\), é \(1/8\). Um \(r\) maior faz a série transformada convergir mais rápido.

## A série harmônica

Para a série harmônica alternada, \(a_n=1/(n+1)\). Suas diferenças finitas progressivas são \(\Delta^k a_0=1/(k+1)\). O coeficiente transformado é
\[
c_k=\frac{1}{(k+1)2^{k+1}}.
\]
Os primeiros coeficientes são \(1/2\), \(1/8\) e \(1/24\). Eles decrescem rapidamente. A série transformada é uma forma prática de calcular a soma, que é \(\ln 2\).
