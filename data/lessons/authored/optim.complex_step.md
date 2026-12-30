# Diferenciação por passo complexo

O passo complexo calcula uma função real em um argumento complexo e lê a derivada a partir da parte imaginária. Não há cancelamento subtrativo, então o passo pode ser extremamente pequeno.

## A fórmula

Para uma função analítica, a parte imaginária do valor em um ponto deslocado por um passo imaginário dividida pelo passo é igual à derivada até segunda ordem. Não aparece nenhuma diferença de dois números reais quase iguais.

## O tamanho do passo

O passo pode ser tão pequeno quanto uma fração da precisão de máquina, porque o cancelamento está ausente. A precisão fica então limitada pelo termo de truncamento de segunda ordem, e não pelo arredondamento.

## O requisito

A função deve ser analítica e o código deve aceitar argumentos complexos. Cortes de ramificação, valores absolutos e comparações quebram a analiticidade, então a técnica se aplica a uma classe restrita, mas útil.

Para verificar seu entendimento, desloque por um passo imaginário, evite o cancelamento e exija analiticidade.

A diferenciação por passo complexo proporciona derivadas com precisão próxima à de máquina ao custo de uma implementação que lida com números complexos.
