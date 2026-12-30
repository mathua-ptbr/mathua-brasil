# Diferenças Finitas

**Diferença finita:** Uma estimativa de uma derivada a partir de valores da função em pontos próximos. A diferença avançada é $(f(x+h) - f(x))/h$, a diferença atrasada é $(f(x) - f(x-h))/h$ e a diferença central é $(f(x+h) - f(x-h))/(2h)$.

## Aproximar uma derivada com duas avaliações

Cada fórmula aproxima o coeficiente angular de uma reta secante. As versões avançada e atrasada usam um ponto de cada lado do alvo, enquanto a versão central o cerca de forma simétrica. O passo $h$ deve ser indicado porque a estimativa depende dele, e um $h$ diferente fornece uma secante diferente.

## Resolvido: avançada, atrasada e central

Tome $f(x) = x^2$ em $x = 3$ com $h = 0,1$.

1. Avançada: $(9,61 - 9)/0,1 = 6,1$.
2. Atrasada: $(9 - 8,41)/0,1 = 5,9$.
3. Central: $(9,61 - 8,41)/0,2 = 6$, que é a derivada exata $2x = 6$.

As duas estimativas unilaterais cercam o valor verdadeiro e a estimativa central é a média delas.

## Erro e tamanho do passo

A diferença central tem erro de ordem $h^2$, enquanto as diferenças unilaterais têm erro de ordem $h$, de modo que reduzir $h$ pela metade diminui o erro central em cerca de quatro vezes e o erro unilateral em cerca de duas vezes. Um $h$ pequeno demais também é ruim em ponto flutuante, porque subtrair números quase iguais perde dígitos. O melhor passo equilibra o erro de truncamento contra o erro de arredondamento, em vez de simplesmente encolher.
