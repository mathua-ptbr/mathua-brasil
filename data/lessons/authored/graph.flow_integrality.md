# O teorema do fluxo integral

Quando toda capacidade é um número inteiro, um fluxo máximo pode ser escolhido inteiro. O teorema é o que torna os algoritmos de fluxo combinatórios em vez de contínuos.

## Ótimos inteiros

Se todas as capacidades são números inteiros, o valor do fluxo máximo é um número inteiro e algum fluxo máximo atribui um número inteiro a cada aresta. O resultado decorre do aumento ao longo de caminhos com capacidade residual inteira.

## O valor do corte

O teorema do fluxo máximo-corte mínimo identifica o valor do fluxo máximo com a capacidade mínima do corte. Uma capacidade de corte inteira, portanto, força um ótimo inteiro, e um corte é uma soma finita de números inteiros.

## Total unimodularidade

A matriz de incidência de um grafo direcionado é totalmente unimodular. Lados direitos inteiros, portanto, fornecem vértices inteiros do politopo de fluxo, o que é a explicação em programação linear do teorema.

Para verificar sua compreensão, aumente ao longo de um caminho, some as capacidades do corte e escreva a matriz de incidência.

Capacidades inteiras garantem um ótimo inteiro, então nenhuma etapa de arredondamento é necessária.
