# O problema de corte de estoque

O problema de corte de estoque corta rolos de comprimento fixo em peças encomendadas, usando a menor quantidade possível de rolos. Cada padrão de corte é uma coluna, e o conjunto de padrões é grande demais para ser listado.

## O modelo de padrões

Uma variável conta quantos rolos são cortados com um determinado padrão. As restrições de demanda exigem peças suficientes de cada comprimento, e a função objetivo conta os rolos.

## Geração de colunas

A relaxação linear é resolvida sobre um pequeno subconjunto de padrões. O custo reduzido de um padrão ausente é um problema da mochila, e um custo reduzido negativo significa que o padrão deve ser adicionado.

## A etapa inteira

A solução linear costuma ser fracionária, e uma etapa de branch-and-price restaura a integralidade. Arredondar primeiro as contagens dos padrões é uma heurística rápida, mas pode se afastar bastante do ótimo.

Para verificar seu entendimento, conte os rolos por padrão, resolva um problema mestre restrito e observe as contagens fracionárias.

O corte de estoque é o problema clássico de geração de colunas: o problema mestre é fácil, o problema de precificação é uma mochila, e a integralidade é o trabalho restante.
