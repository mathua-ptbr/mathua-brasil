# Programas de dois níveis

Um programa de dois níveis tem um objetivo externo e uma otimização interna cuja solução depende das variáveis externas. A decisão externa é avaliada no ótimo interno, e não em qualquer outro ponto viável.

## A estrutura aninhada

Para cada escolha externa, o problema interno é resolvido até a otimalidade e a variável interna resultante é substituída no objetivo externo. O conjunto viável externo pode, ele mesmo, depender da solução interna.

## Reformulações

Quando o problema interno é convexo, suas condições de otimalidade podem substituí-lo. Isso produz um problema de um único nível com restrições de complementaridade, que é não convexo ainda que o problema interno seja convexo.

## Por que são difíceis

A função valor do problema interno é, em geral, não suave, e o conjunto viável do problema de dois níveis não é convexo. Métodos de gradiente precisam de uma derivada da solução interna, e é aí que entra a diferenciação implícita.

Para verificar sua compreensão, resolva o problema interno, substitua o problema interno por suas condições e enfrente uma função valor não suave.

Um programa de dois níveis é uma decisão aninhada, e a reformulação de um único nível troca um solucionador interno por restrições de complementaridade.
