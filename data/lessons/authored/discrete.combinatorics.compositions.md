# Composições de um número inteiro

## Somas ordenadas

Uma composição de \(n\) é uma maneira de escrever \(n\) como uma soma de números inteiros positivos em que a ordem importa, então \(1+2\) e \(2+1\) são composições diferentes de 3.

Fixar o número de partes dá um coeficiente binomial: o número de composições de \(n\) em exatamente \(k\) partes positivas é

\[\binom{n-1}{k-1}.\]

Para \(n = 5\) e \(k = 2\), isso é \(\binom{4}{1} = 4\), as quatro divisões \(1+4\), \(2+3\), \(3+2\) e \(4+1\).

## Estrelas e barras com um detalhe

A fórmula é a contagem de estrelas e barras com as barras colocadas entre os itens, e não no meio deles. Escrever \(n\) uns em uma linha deixa \(n-1\) espaços, e escolher \(k-1\) espaços para cortar dá diretamente as partes ordenadas.

Permitir partes nulas é o caso comum de estrelas e barras: as soluções não negativas de \(x_1 + \cdots + x_k = n\) são em número de \(\binom{n+k-1}{k-1}\), e exigir que cada parte seja pelo menos um é o que remove a liberdade extra.

## Contando todas elas

Somando em \(k\), obtém-se \(2^{n-1}\) composições de \(n\) no total, já que cada um dos \(n-1\) espaços é cortado ou não. Essa é a verificação mais rápida da fórmula: em \(n = 4\), os quatro valores de \(k\) dão \(1 + 3 + 3 + 1 = 8 = 2^3\).
