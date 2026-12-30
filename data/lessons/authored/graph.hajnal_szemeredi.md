# O teorema de Hajnal-Szemerédi

O teorema de Hajnal-Szemerédi garante uma coloração equitativa com uma cor a mais que o grau máximo.

## Coloração equitativa

Uma \(k\)-coloração equitativa particiona os vértices em \(k\) classes independentes cujos tamanhos diferem em no máximo uma unidade. O teorema afirma que todo grafo com grau máximo \(\Delta\) tem uma \((\Delta+1)\)-coloração equitativa.

## Tamanhos das classes

Com \(n\) vértices e \(\Delta+1\) classes, a maior classe tem \(\lceil n/(\Delta+1)\rceil\) vértices e a menor tem \(\lfloor n/(\Delta+1)\rfloor\). O grafo completo \(K_n\) força exatamente essa distribuição.

## Ajuste do limitante

O grafo completo \(K_{\Delta+1}\) precisa de \(\Delta+1\) cores, e uma união disjunta de cliques de ordem \(\Delta+1\) mostra que menos cores não podem ser equitativas em geral. O limitante é justo.

Para verificar sua compreensão, enuncie a condição sobre o tamanho das classes, divida a ordem pelo número de cores e construa um exemplo que atinge o limitante.

Uma cor além do grau máximo é sempre suficiente, e os tamanhos das classes sempre podem ser equilibrados.
