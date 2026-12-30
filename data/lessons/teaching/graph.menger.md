# Teorema de Menger

**Teorema de Menger:** Para vértices não adjacentes $u$ e $v$ em um grafo, o número máximo de caminhos $u$-$v$ internamente disjuntos em vértices é igual ao número mínimo de vértices cuja remoção separa $u$ de $v$. A versão para arestas substitui caminhos por caminhos disjuntos em arestas e cortes de vértices por cortes de arestas.

## Caminhos disjuntos e cortes

O teorema é uma dualidade de mínimo e máximo. Uma família de caminhos disjuntos é um empacotamento de rotas, e um conjunto separador é uma cobertura de todas as rotas. Nenhum empacotamento pode ser maior que qualquer cobertura, e Menger afirma que os dois ótimos são iguais. Esta é a mesma forma do teorema de König para emparelhamentos e do teorema do fluxo máximo-corte mínimo.

## Exemplo resolvido: uma pequena separação

1. Tome dois triângulos que compartilham um único vértice $x$.
2. Qualquer caminho de um vértice do primeiro triângulo até um vértice do segundo passa por $x$.
3. Logo, o conjunto separador mínimo tem tamanho 1, e existe exatamente um caminho internamente disjunto entre tal par.

A igualdade vale: o empacotamento e o corte têm ambos tamanho 1.

## Empacotamento e cobertura

Menger implica a cadeia de conectividade $\kappa(G) \le \lambda(G) \le \delta(G)$ e caracteriza grafos $k$-conexos como aqueles com $k$ caminhos internamente disjuntos entre cada par de vértices. O teorema é o protótipo combinatório do teorema do fluxo máximo-corte mínimo, que é a sua generalização ponderada e direcionada.
