# As equações normais

**Equações normais:** o sistema linear obtido ao igualar a zero as derivadas da soma dos mínimos quadrados, que tem uma equação para cada coeficiente desconhecido.

## Igualando as derivadas a zero

Minimizar uma função suave de várias incógnitas significa igualar a zero todas as derivadas parciais. Para um ajuste linear, essas equações são lineares nos coeficientes, de modo que formam um sistema quadrado chamado de equações normais. Sua solução é o ajuste por mínimos quadrados, e a matriz do sistema é construída a partir dos produtos internos das funções de base.

## Resolvido: o coeficiente linear

Uma vez conhecido o coeficiente angular, o coeficiente linear é aquele que faz a reta passar pelo centro de massa dos dados. Com os pontos um, quatro e quatro sobre os valores de x zero, um e dois, o coeficiente angular é um e meio, a média de y é três e a média de x é um, então o coeficiente linear é três menos um e meio, que é 1,5. A reta sempre passa pelo centróide.

## O alerta sobre o condicionamento

As equações normais elevam ao quadrado o número de condição da matriz de planejamento, de modo que, com colunas quase dependentes, o sistema se torna difícil de resolver com precisão. É por isso que uma decomposição QR costuma ser preferida, ainda que as equações normais sejam mais simples. As equações continuam sendo a maneira correta de descrever o ajuste; são apenas uma forma ruim de calculá-lo.
