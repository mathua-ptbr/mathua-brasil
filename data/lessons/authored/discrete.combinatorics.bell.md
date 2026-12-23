# Números de Bell

## Partições de um conjunto

O número de Bell \(B(n)\) conta todas as maneiras de dividir \(n\) itens distintos em grupos não vazios, sem um número fixo de grupos e com os grupos não rotulados. Para três itens, as partições são um grupo de três e as três maneiras de formar um par mais um item isolado, o que dá \(B(3) = 5\).

A sequência começa com \(1, 2, 5, 15, 52, 203, 877\) para \(n = 1, 2, \ldots\).

## Somando os números de Stirling

\(B(n)\) é a soma de \(S(n,k)\) para todo \(k\) de 1 a \(n\), porque uma partição tem um certo número de blocos e o número de Stirling conta as partições com exatamente essa quantidade de blocos. Não há forma fechada nem recorrência em um único valor anterior, por isso os números costumam ser tabelados.

## Por que cresce tão rápido

Os números de Bell crescem mais rápido que exponencialmente, mas mais devagar que fatorialmente: para \(n = 8\) já existem 4140 partições de um conjunto de oito itens. Esse crescimento é o que os torna a contagem natural para questões sobre agrupamento, clusterização e relações de equivalência, já que uma partição de um conjunto e uma relação de equivalência sobre ele são o mesmo objeto.
