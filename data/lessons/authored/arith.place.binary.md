# Valor posicional binário

O sistema binário escreve um número usando apenas zero e um, com potências de dois como valores posicionais. É o sistema de valor posicional que os computadores usam.

## Potências de dois como posições

As posições em um numeral binário são um, dois, quatro, oito e assim por diante. Cada dígito indica se essa potência está presente. Lendo da direita para a esquerda, os valores posicionais dobram a cada passo: \(2^0 = 1\), \(2^1 = 2\), \(2^2 = 4\), \(2^3 = 8\) e \(2^4 = 16\).

**Exemplo:** Qual é a maior potência de dois que é no máximo 21?
Dobre 1 repetidamente até que a próxima duplicação ultrapasse 21: \(1, 2, 4, 8, 16, 32\). Como \(16 \le 21\) e \(32 > 21\), a maior potência de dois é **16**.

## Convertendo um numeral

Multiplique cada bit pelo seu valor posicional e some os resultados. Lendo da direita para a esquerda, os expoentes aumentam a partir de \(2^0\).

**Exemplo:** Converta \(1011_2\) para decimal.
Leia os bits da direita para a esquerda:
* \(1 \times 2^0 = 1\)
* \(1 \times 2^1 = 2\)
* \(0 \times 2^2 = 0\)
* \(1 \times 2^3 = 8\)

Some os resultados: \(1 + 2 + 0 + 8 = 11\). Logo, \(1011_2 = 11\).

## Contando bits iguais a um

O número de bits iguais a um é o número de potências de dois na expansão. Também é chamado de popcount. Dividir o número repetidamente por dois e somar os restos conta os mesmos bits.

**Exemplo:** Quantos bits iguais a 1 há na expansão binária de 13?
Divida por 2 repetidamente e acompanhe os restos:
* \(13 \div 2 = 6\) resto 1
* \(6 \div 2 = 3\) resto 0
* \(3 \div 2 = 1\) resto 1
* \(1 \div 2 = 0\) resto 1

Lendo os restos de baixo para cima, obtém-se \(1101_2\). Há **3** uns na expansão.

---

A prática deve ser respondida sem calculadora primeiro. Escreva a relação, substitua os valores publicados e indique o resultado inteiro. Em seguida, verifique o resultado em relação à identidade que o define ou a uma segunda representação antes de passar para a próxima questão.
