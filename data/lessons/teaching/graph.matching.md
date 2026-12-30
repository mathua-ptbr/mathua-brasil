# Emparelhamentos

**Emparelhamento:** Um conjunto de arestas no qual duas quaisquer não compartilham um vértice. Um emparelhamento máximo tem o maior tamanho possível, e um emparelhamento maximal é aquele que não pode ser ampliado pela adição de outra aresta. Todo emparelhamento máximo é maximal, mas a recíproca é falsa.

## Arestas disjuntas

Um emparelhamento pareia vértices sem reutilizar nenhum deles. Em um caminho ou em um ciclo, o melhor é tomar arestas alternadas; em uma estrela, todas as arestas compartilham o centro, então apenas uma aresta pode ser escolhida. O número de emparelhamento $\nu(G)$ é o tamanho de um emparelhamento máximo.

## Resolvido: caminhos, ciclos e estrelas

1. $P_4$ tem um emparelhamento de tamanho 2, a saber, a primeira e a terceira arestas.
2. $P_5$ também tem tamanho de emparelhamento máximo 2; um vértice deve ficar sem par.
3. $C_6$ tem tamanho 3, alternando ao longo do ciclo.
4. $K_{1,5}$ tem tamanho 1, porque todas as cinco arestas se encontram no centro.

## Emparelhamentos máximos e perfeitos

Um emparelhamento perfeito é um emparelhamento que cobre todos os vértices, portanto existe apenas quando o número de vértices é par. Caminhos aumentantes caracterizam os emparelhamentos máximos: um emparelhamento é máximo exatamente quando não existe caminho aumentante entre dois vértices sem par. Em grafos bipartidos, o emparelhamento máximo é calculado por caminhos aumentantes ou por redução a fluxo.
