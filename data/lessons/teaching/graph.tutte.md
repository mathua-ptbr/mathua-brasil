# Teorema de Tutte

**Teorema de Tutte:** Um grafo $G$ tem um emparelhamento perfeito exatamente quando, para todo conjunto de vértices $S$, o grafo $G - S$ tem no máximo $|S|$ componentes ímpares. A condição é necessária e suficiente, e se aplica a todo grafo, não apenas aos bipartidos.

## A condição das componentes ímpares

Remover $S$ deixa componentes. Cada componente ímpar deve enviar ao menos uma aresta emparelhada para $S$, já que um número ímpar de vértices não pode ser pareado internamente. Com no máximo $|S|$ componentes ímpares e apenas $|S|$ vértices em $S$ para absorvê-las, a contagem se equilibra exatamente.

## Exemplo resolvido: uma quantidade ímpar de vértices

1. Tome um grafo com um número ímpar de vértices e seja $S$ vazio.
2. O grafo inteiro é uma única componente, e ela é ímpar.
3. A condição exige no máximo 0 componentes ímpares, o que falha.

Portanto, nenhum grafo com um número ímpar de vértices tem um emparelhamento perfeito, como esperado.

## Generalizando Hall

Para grafos bipartidos, a condição de Tutte se reduz ao teorema do casamento de Hall. O poder extra aparece em grafos não bipartidos, nos quais ciclos ímpares podem ser emparelhados internamente e a condição trata genuinamente de componentes ímpares. Uma ponte em um grafo com um emparelhamento perfeito deve ela própria estar no emparelhamento, o que força cada lado da ponte a conter um número ímpar de vértices.
