# Função de Möbius e inversão

**Função de Möbius:** Para \(n\) fatorado como \(p_1^{e_1}\) até \(p_k^{e_k}\), defina \(\mu(n) = 0\) se algum \(e_i\) for maior que 1; caso contrário, \((-1)^k\). Ela vale 1 em \(n = 1\), -1 em cada primo e 0 sempre que um quadrado dividir \(n\).

## Resolvido: valores em 6, 12, 30

Fatore cada entrada e conte os primos distintos:
1. \(6 = 2 \cdot 3\): dois primos distintos e nenhum quadrado o divide, então \(\mu(6) = (-1)^2 = 1\).
2. \(12 = 2^2 \cdot 3\): o quadrado \(2^2\) divide 12, então \(\mu(12) = 0\).
3. \(30 = 2 \cdot 3 \cdot 5\): três primos distintos, então \(\mu(30) = (-1)^3 = -1\).

Assim, um primo elevado ao quadrado força o valor 0 e, caso contrário, o sinal registra se a quantidade de primos é par ou ímpar.

## Resolvido: soma sobre os divisores de 6

A identidade \(\sum_{d \mid n} \mu(d) = 0\) vale para todo \(n\) maior que 1. Verifique \(n = 6\) com os divisores 1, 2, 3, 6:
1. \(\mu(1) = 1\), \(\mu(2) = -1\), \(\mu(3) = -1\), \(\mu(6) = 1\).
2. Some-os: 1 - 1 - 1 + 1 = 0.
3. Os uns positivos e negativos se cancelam exatamente.

Assim, os valores de \(\mu\) sobre a rede de divisores sempre se cancelam até 0 para \(n\) maior que 1.

## Resolvido: invertendo para phi em 6

A inversão de Möbius recupera \(\varphi\) por meio de \(\varphi(n) = n \sum_{d \mid n} \mu(d)/d\). Tome \(n = 6\):
1. Os quatro termos são 1, -1/2, -1/3, 1/6.
2. Soma: 1 - 1/2 - 1/3 + 1/6 = 1/3.
3. Multiplique por 6: o resultado é 2.

Assim, \(\varphi(6) = 2\) (a saber, 1 e 5), extraído apenas de \(\mu\): a inversão transforma os dados dos divisores de volta na função totiente.
