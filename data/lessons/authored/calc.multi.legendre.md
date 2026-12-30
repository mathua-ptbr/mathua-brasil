# Polinômios de Legendre e sua função geradora

Os polinômios de Legendre são os polinômios ortogonais no intervalo de -1 a 1 com peso unitário.

## A função geradora

A função geradora é \((1-2xt+t^{2})^{-1/2}\), cuja expansão em potências de \(t\) tem os polinômios como coeficientes.

O coeficiente de \(t^{n}\) é o polinômio de grau \(n\). Os três primeiros são 1, \(x\) e \((3x^{2}-1)/2\).

Para \(t\) pequeno, a raiz quadrada se expande como uma série de potências. Cada coeficiente é um polinômio em \(x\). Em \(x=0,5\) o terceiro é \((0,75-1)/2\), que é -0,125.

## A relação de recorrência

A recorrência é \((n+1)P_{n+1}=(2n+1)xP_{n}-nP_{n-1}\).

Ela precisa apenas dos dois valores anteriores em cada passo, que é como os polinômios são calculados na prática. Em \(n=1\) ela fornece \(2P_{2}=3x^{2}-1\).

Em \(x=2\) o lado direito é 11, então \(P_{2}=5,5\). A recorrência é estável, ao contrário de uma expansão direta em grau elevado.

## Ortogonalidade

A relação é \(\int_{-1}^{1}P_{m}P_{n}\,dx=\frac{2}{2n+1}\) quando os índices coincidem. Caso contrário, é zero.

Para \(P_{1}\) e \(P_{2}\) a integral se anula por simetria, já que um dos fatores é ímpar. Para \(P_{2}\) sozinho, ela é \(2/5\).

Integrando \((9x^{4}-6x^{2}+1)/4\) obtém-se \((1/4)(18/5-4+2)\), que é 0,4.

O fator \(2/(2n+1)\) faz dos polinômios uma base para o espaço com peso. A ortogonalidade é o que torna uma série deles utilizável para aproximação.
