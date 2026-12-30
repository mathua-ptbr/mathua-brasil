# O problema de atribuição quadrática

O problema de atribuição quadrática posiciona instalações em locais de modo que o fluxo entre instalações multiplicado pela distância entre locais seja minimizado. A função objetivo acopla cada par de atribuições.

## O modelo

Uma matriz de permutação atribui instalações a locais. A função objetivo é uma soma dupla sobre pares de instalações e pares de locais, e é quadrática nas entradas da permutação.

## Linearização

Introduzir uma variável para cada par de instalações e par de locais torna a função objetivo linear. A linearização é exata, mas o modelo cresce com a quarta potência do tamanho da instância.

## Por que é difícil

O problema contém o caixeiro-viajante e a partição de grafos como casos particulares. Mesmo instâncias pequenas resistem à solução exata, de modo que heurísticas e relaxações semidefinidas carregam a carga prática.

Para verificar sua compreensão, atribua por uma permutação, crie variáveis de pares e contenha o caixeiro.

A atribuição quadrática é o arquétipo de um modelo compacto com estrutura difícil, e toda abordagem exata paga pela linearização.
