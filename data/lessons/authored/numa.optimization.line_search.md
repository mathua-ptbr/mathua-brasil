# Busca linear

Uma busca linear escolhe o comprimento do passo ao longo de uma direção de busca. Uma busca exata minimiza a restrição unidimensional da função objetivo.

## O passo exato para uma função quadrática

Para \(f(x)=(x-c)^2\) e direção \(d\), o passo exato é \(\alpha=(c-x_0)d\). Ele atinge o mínimo em um único passo.

A derivada ao longo da reta é zero no mínimo. Para uma função quadrática, essa condição é linear em \(\alpha\).

Uma direção negativa inverte o sinal do passo.

## Buscas lineares inexatas

Problemas grandes raramente permitem uma busca linear exata. A condição de Armijo exige uma diminuição suficiente da função objetivo.

A condição de curvatura evita um passo curto demais. Juntas, elas formam as condições de Wolfe.

As duas condições delimitam uma faixa útil de comprimentos de passo sem resolver exatamente um problema unidimensional.

## Wolfe forte e custo

As condições de Wolfe forte acrescentam um limite ao módulo da derivada direcional. Elas consistem em duas desigualdades.

Uma busca linear troca avaliações extras da função por um passo melhor. A melhor escolha depende do custo de calcular a função objetivo.

Funções objetivo baratas favorecem buscas mais rigorosas, enquanto simulações caras favorecem buscas mais frouxas.
