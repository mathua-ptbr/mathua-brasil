# Árvores rotuladas

Uma **árvore rotulada** é uma árvore sobre um conjunto fixo de vértices, de modo que duas árvores contam como diferentes quando usam arestas diferentes, mesmo que tenham a mesma forma. A **fórmula de Cayley** as conta: há \(n^{n-2}\) árvores rotuladas sobre \(n\) vértices dados.

## Contagem de árvores rotuladas

Para três vértices, a fórmula dá \(3^1 = 3\), o que está correto: as três árvores são as três escolhas de qual vértice fica no meio. Para quatro vértices, ela dá \(4^2 = 16\), e a contagem inclui as quatro formas de caminho e as doze disposições em estrela com uma cauda.

O expoente \(n - 2\) é o que torna a fórmula memorável, e a demonstração usual é uma bijeção, e não uma contagem.

## Sequências de Prüfer

Uma **sequência de Prüfer** é uma sequência de \(n - 2\) rótulos escolhidos entre os \(n\) vértices. Ela é construída a partir de uma árvore removendo repetidamente a menor folha e registrando seu vizinho; ela é convertida de volta em uma árvore invertendo-se o registro.

A correspondência é uma bijeção entre árvores rotuladas e sequências de comprimento \(n-2\) sobre um alfabeto de tamanho \(n\), de modo que a contagem é \(n^{n-2}\) por contagem de sequências. A regra da menor folha é o que torna a correspondência canônica: sem uma regra de remoção fixa, a aplicação não estaria bem definida.

## Uso da fórmula

Para cinco vértices, \(5^3 = 125\) árvores rotuladas; para seis, \(6^4 = 1296\). Os números crescem rápido o suficiente para que a enumeração manual seja inviável além de cinco vértices, o que é justamente o propósito de uma fórmula fechada.

A fórmula também resolve questões sobre árvores aleatórias: se uma árvore é escolhida uniformemente, a sequência de Prüfer é uma sequência aleatória uniforme, de modo que o grau de um vértice é um mais o número de vezes que seu rótulo aparece, uma distribuição geométrica com média tendendo a dois para \(n\) grande.
