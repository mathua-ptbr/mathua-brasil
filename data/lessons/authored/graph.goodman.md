# Fórmula de Goodman

A fórmula de Goodman conta os triângulos monocromáticos em uma bicoloração das arestas apenas a partir da sequência de graus.

## A fórmula

Para um grafo com graus \(d_i\), o número de triângulos monocromáticos na bicoloração em que uma cor é o grafo e a outra é o seu complemento é \(\binom{n}{3}-\frac12\sum_i d_i(n-1-d_i)\).

## A divisão em duas cores

Em um vértice \(i\), as \(d_i\) arestas do grafo e as \(n-1-d_i\) arestas do complemento formam \(d_i(n-1-d_i)\) pares mistos. Cada triângulo não monocromático é contado duas vezes dessa forma.

## A cota inferior

Toda bicoloração de \(K_6\) contém um triângulo monocromático, e a fórmula de Goodman fornece a contagem exata uma vez conhecidos os graus. Um grafo regular minimiza os pares mistos e, portanto, maximiza os monocromáticos.

Para verificar sua compreensão, conte todos os triângulos, divida as arestas em um vértice e calcule a fórmula a partir de uma lista de graus.

Contar os pares mistos em cada vértice e subtrair do total de triângulos fornece exatamente a contagem dos monocromáticos.
