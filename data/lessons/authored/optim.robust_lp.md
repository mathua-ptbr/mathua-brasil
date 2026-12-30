# Programas lineares robustos

Um programa linear robusto protege uma restrição contra todo coeficiente dentro de um conjunto de incerteza. Uma bola de norma transforma essa família infinita em uma única restrição de cone.

## Incerteza como uma bola de norma

O vetor de coeficientes pode variar no máximo por um raio em alguma norma. A restrição deve valer no pior ponto dessa bola, e não no seu centro.

## O pior caso

Para uma bola na norma dual, o pior deslocamento do lado esquerdo é o raio vezes a norma da variável. O pior caso, portanto, depende da variável apenas por meio de sua norma.

## A contraparte robusta

Mover o pior caso para a esquerda do limite dá uma única restrição de cone de segunda ordem. O raio define seu lado direito e a norma define sua cauda.

Para verificar seu entendimento, calcule a norma da variável, subtraia o valor nominal do limite e avalie o pior caso.

A contraparte robusta é conservadora de propósito. Ela vale para todo coeficiente na bola, então pode ser mais restritiva do que o modelo nominal no centro.
