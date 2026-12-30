# Eliminação de Gauss

**Eliminação de Gauss:** resolver um sistema linear usando cada equação para eliminar uma incógnita das equações abaixo dela e, em seguida, fazer a substituição regressiva.

## Zerando abaixo do pivô

A eliminação toma a primeira incógnita e usa a primeira equação como pivô para removê-la de todas as equações abaixo. O mesmo é feito então para a segunda incógnita com a segunda equação, e assim por diante, até que o sistema fique na forma triangular superior. Cada passo subtrai um múltiplo da linha do pivô, escolhido de modo que a entrada alvo se torne zero.

## Resolvido: um sistema dois por dois

Para o sistema com coeficientes dois e um na primeira linha e um e três na segunda, o pivô é dois. Subtraindo metade da primeira linha da segunda, remove-se a primeira incógnita e resta uma única equação para a segunda, dando a ela o valor três. A substituição regressiva então dá à primeira incógnita o valor um.

## Custo e a substituição regressiva

A eliminação em n equações custa cerca de um terço de n ao cubo operações, e a substituição regressiva custa cerca de metade de n ao quadrado, de modo que a eliminação domina para sistemas grandes. O método é direto: termina em um número fixo de passos em vez de iterar. Sua precisão depende do tamanho dos pivôs, e é por isso que o pivoteamento é importante.
