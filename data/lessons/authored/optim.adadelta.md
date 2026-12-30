# O método Adadelta

O Adadelta elimina a necessidade de uma taxa de aprendizado global. Ele divide o passo pela raiz da média dos quadrados dos gradientes passados e multiplica pela raiz da média dos quadrados dos passos passados.

## Médias móveis

Duas médias com decaimento são mantidas, uma para os gradientes ao quadrado e outra para as atualizações ao quadrado. O decaimento controla a memória, com um valor próximo de um significando uma memória longa.

## O passo

O passo é a razão entre a média dos passos e a média dos gradientes, ambas sob uma raiz quadrada e com uma pequena constante para estabilidade. A razão tem unidades de variação do parâmetro, então o resultado não precisa de uma taxa de aprendizado separada.

## Comportamento

No início do treinamento, ambas as médias são pequenas e o passo é cauteloso. Uma vez que a média dos gradientes se estabiliza, a razão reflete a curvatura observada até então, o que adapta o passo por coordenada.

Para verificar seu entendimento, acompanhe os gradientes ao quadrado, tome a razão das raízes e comece com cautela.

O Adadelta é o ponto final natural da ideia de que a própria atualização pode fornecer a escala que uma taxa de aprendizado definiria de outra forma.
