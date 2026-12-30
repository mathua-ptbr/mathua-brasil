# Branch and cut

Branch and cut combina branch and bound com planos de corte. Os cortes apertam a relaxação em cada nó, e o ramificação divide a região restante quando a relaxação ainda é fracionária.

## O laço em um nó

A relaxação do nó é resolvida, então desigualdades válidas que a solução fracionária viola são adicionadas e a relaxação é resolvida novamente. O laço para quando nenhum corte violado é encontrado.

## O limitante

O valor relaxado é um limitante para todo ponto inteiro na região do nó. A poda acontece quando esse limitante é pior que a melhor solução inteira conhecida, então cortes mais apertados podam mais cedo.

## Separação

Um corte só é útil se puder ser encontrado sem enumerar os pontos inteiros. As rotinas de separação são heurísticas para encontrar uma desigualdade violada, e sua força determina a velocidade prática do solver.

Para verificar seu entendimento, resolva a relaxação, limite a região do nó e encontre uma desigualdade violada.

Branch and cut é branch and bound com uma relaxação que continua melhorando em cada nó, e a separação é o motor que torna essa melhoria barata.
