# Somas de dois quadrados

**Teorema dos dois quadrados:** Um inteiro positivo $n$ é soma de dois quadrados exatamente quando todo primo $q \equiv 3 \pmod 4$ ocorre em sua fatoração com expoente par. O número de representações, contando sinais e ordem, é $r_2(n) = 4(d_1(n) - d_3(n))$, onde $d_1$ e $d_3$ contam os divisores congruentes a 1 e 3 módulo 4.

## Quais números são representáveis

A obstrução são os primos 3 módulo 4. Uma única potência ímpar de tal primo torna o número impossível; por exemplo, 3, 6 e 12 não são somas de dois quadrados, enquanto $9 = 0^2+3^2$ e $18 = 3^2+3^2$ são.

## Resolvido: contando as representações de 25

1. Fatore $25 = 5^2$; o único fator primo é 1 módulo 4, então existem representações.
2. As representações são $0^2 + 5^2$ e $3^2 + 4^2$ a menos de sinais e ordem.
3. A contagem fornece $(\pm5,0)$, $(0,\pm5)$, $(\pm3,\pm4)$ e $(\pm4,\pm3)$: doze pares.

## A fórmula de r2

A fórmula dos divisores fornece $r_2(25) = 4(d_1(25)-d_3(25)) = 4(3-0) = 12$. Ela também explica os zeros: se um primo 3 módulo 4 tem expoente ímpar, as duas contagens de divisores são iguais e a diferença se anula. A fórmula conta todos os pares de inteiros, portanto é maior que o número de representações essencialmente distintas.
