# A matriz de distâncias

A matriz de distâncias registra as distâncias de caminho mínimo, e seu espectro carrega informação global sobre o grafo.

## A matriz

A matriz de distâncias \(D\) tem entrada \(d(i,j)\), o comprimento de um caminho mínimo. Ela é simétrica com diagonal nula e tem tamanho \(n\times n\).

## Somas de caminhos

Para um caminho com \(n\) vértices, a soma de todas as distâncias é \(n(n^2-1)/6\). A distância média é essa soma dividida por \(\binom{n}{2}\), que cresce linearmente com \(n\).

## Diâmetro e raio

A maior entrada é o diâmetro e o menor máximo positivo de linha é o raio. A matriz de distâncias determina ambos, enquanto a matriz de adjacência não determina a matriz de distâncias em geral.

Para verificar seu entendimento, indexe as linhas pelos vértices, some as distâncias em um caminho e tome a maior entrada.

As distâncias resumem o grafo inteiro, e suas somas e extremos são os primeiros invariantes a serem lidos.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
