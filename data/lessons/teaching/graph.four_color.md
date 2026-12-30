# O Teorema das Quatro Cores

## Colorindo um Mapa

Uma coloração própria atribui cores de modo que vértices adjacentes recebam cores diferentes. Grafos planares modelam mapas, com regiões como vértices e fronteiras compartilhadas como arestas. O teorema das quatro cores afirma que todo grafo planar pode ser colorido com no máximo quatro cores.

O teorema é um limite, não um algoritmo que sempre precisa de quatro cores. Muitos grafos planares precisam de menos, e alguns precisam de exatamente quatro. O enunciado é célebre porque foi o primeiro grande teorema provado com auxílio substancial de computador.

## O Limite das Quatro Cores

Para um grafo planar com n vértices, o número garantido de cores é o menor entre n e quatro. Quando n é no máximo três, o grafo completo K_n já precisa de n cores, então o limite não pode ser melhorado. Para n pelo menos quatro, quatro cores sempre bastam.

O limite se aplica a grafos planares simples. Acrescentar arestas múltiplas ou laços não altera o número cromático no modelo usual de coloração de vértices, porque esses elementos não criam novas adjacências entre vértices distintos.

## Ajuste Fino e Exemplos

O grafo completo K_4 é planar e precisa de quatro cores, então o limite é justo. Ciclos ímpares precisam de três cores, enquanto ciclos pares precisam de duas. Grafos completos K_n com n pelo menos cinco não são planares, e é por isso que eles não contradizem o teorema.

Uma maneira rápida de praticar o teorema é comparar o número cromático de uma família com o limite planar. A comparação mostra tanto quando o limite é justo quanto quando um grafo específico está longe de precisar de todas as quatro cores.
