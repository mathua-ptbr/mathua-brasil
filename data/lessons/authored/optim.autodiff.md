# Diferenciação automática

A diferenciação automática calcula derivadas exatas de um programa aplicando a regra da cadeia a cada operação. Não é simbólica nem numérica: ela propaga valores de derivadas pelo mesmo código que calcula a função.

## Modo direto e modo reverso

O modo direto carrega uma derivada junto com cada valor e custa um múltiplo constante por direção de entrada. O modo reverso registra a computação e propaga os adjuntos de volta, custando uma passagem para uma saída escalar, independentemente do número de entradas.

## O grafo

O grafo registrado é uma sequência de operações elementares com derivadas locais conhecidas. A regra da cadeia as compõe, e o resultado é exato a menos de arredondamento em ponto flutuante.

## Memória contra tempo

O modo reverso precisa dos valores intermediários, então a memória cresce com a profundidade da computação. O uso de pontos de verificação (checkpointing) troca recálculo por memória e é o remédio padrão para grafos profundos.

Para verificar seu entendimento, carregue as derivadas para a frente, componha as derivadas locais e armazene os intermediários.

A diferenciação automática fornece derivadas exatas a um custo que depende do número de direções e da memória permitida para o grafo registrado.
