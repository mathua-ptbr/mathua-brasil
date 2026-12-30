# Fluxo máximo e corte mínimo

**Teorema do fluxo máximo e corte mínimo:** Em uma rede direcionada com capacidades inteiras, o valor máximo de um fluxo de uma fonte a um sumidouro é igual à capacidade total mínima de um conjunto de arestas cuja remoção separa a fonte do sumidouro.

## Fluxos e cortes

Um fluxo atribui um valor a cada aresta direcionada, nunca excedendo sua capacidade, e conserva a quantidade em cada vértice, exceto na fonte e no sumidouro. Um corte é uma partição dos vértices em um lado da fonte e um lado do sumidouro, e sua capacidade é a soma das capacidades das arestas que cruzam do lado da fonte para o lado do sumidouro. Todo fluxo é no máximo igual a todo corte, pois o fluxo precisa atravessar o corte. O teorema afirma que o melhor fluxo e o menor corte se encontram.

## Resolvido: uma pequena rede

Tome a fonte 0, o sumidouro 3 e as arestas $0 \to 1$ com capacidade 3, $0 \to 2$ com capacidade 3, $1 \to 3$ com capacidade 2 e $2 \to 3$ com capacidade 3. Envie 2 unidades ao longo de $0 \to 1 \to 3$ e 3 unidades ao longo de $0 \to 2 \to 3$, totalizando 5. O corte que separa a fonte do sumidouro nas duas arestas que entram em 3 tem capacidade $2 + 3 = 5$, então nenhum fluxo pode exceder 5. O fluxo e o corte coincidem em 5.

## Grafos residuais e integralidade

Um caminho aumentante é um caminho da fonte ao sumidouro no grafo residual, que registra a capacidade não utilizada para frente e o fluxo que pode ser cancelado para trás. O método de Ford-Fulkerson aumenta ao longo de tais caminhos até que nenhum reste, momento em que os vértices alcançáveis formam um corte mínimo e o teorema é provado construtivamente. Se as capacidades são inteiras, cada aumento adiciona um inteiro, então existe um fluxo máximo inteiro.
