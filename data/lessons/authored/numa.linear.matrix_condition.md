# O número de condição de uma matriz

O número de condição mede o quanto um sistema linear pode amplificar o erro relativo. Um número de condição grande significa um problema mal condicionado.

## Valores singulares

Para a norma 2, o número de condição é o maior valor singular dividido pelo menor. Ele é no mínimo 1.

Uma matriz singular tem um valor singular nulo, portanto seu número de condição é infinito.

O número de condição é uma propriedade da matriz, não do algoritmo usado para resolver o sistema.

## O caso diagonal

Para uma matriz diagonal, os valores singulares são os valores absolutos das entradas da diagonal. O número de condição é o maior módulo dividido pelo menor.

Escalar uma linha altera a matriz, mas não a dificuldade subjacente de forma simples. O número de condição captura essa dificuldade.

Uma matriz diagonal com entradas de tamanhos muito diferentes é mal condicionada.

## Dígitos de precisão

Um número de condição de \(10^k\) pode custar cerca de \(k\) dígitos decimais de precisão. Esta é uma regra prática, não uma garantia.

O mau condicionamento é uma propriedade do problema. Um algoritmo estável não pode removê-lo, embora possa evitar aumentá-lo.

Um algoritmo com estabilidade reversa resolve exatamente um problema próximo, o que é a melhor garantia disponível em ponto flutuante.
