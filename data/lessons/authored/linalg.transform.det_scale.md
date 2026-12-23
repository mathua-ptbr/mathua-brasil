# Matrizes de rotação e escala

## Rotação e escala

Uma matriz da forma com entradas diagonais iguais e entradas fora da diagonal opostas é uma rotação combinada com uma escala: ela gira todo vetor pelo mesmo ângulo e multiplica seu comprimento pelo mesmo fator.

Essa única forma cobre as duas operações ao mesmo tempo, e é por isso que ela é o exemplo padrão de uma transformação que não é uma rotação pura nem uma escala pura.

## O determinante como escala ao quadrado

Seu determinante é a soma dos quadrados das duas entradas, que é o quadrado do fator de escala. Um determinante dado por uma soma de quadrados nunca pode ser negativo, e essa é uma propriedade das rotações: elas nunca invertem a orientação, então a área com sinal que elas escalam não pode mudar de sinal.

Uma rotação pura tem determinante igual a um, que é o caso em que o fator de escala é um.

## Quando o determinante é zero

Como o determinante é uma soma de quadrados, ele é zero apenas quando ambas as entradas são zero, e nesse caso a matriz envia tudo para a origem. Assim, uma matriz dessa forma ou é invertível ou é a matriz nula, sem nada entre esses dois casos.

Isso é algo útil de se observar: para as formas que representam uma operação geométrica, a álgebra do determinante diz algo diretamente sobre a geometria.
