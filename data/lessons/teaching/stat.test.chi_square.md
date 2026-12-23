# O teste de aderência qui-quadrado

**Aderência:** Compare as contagens observadas $O_i$ com as contagens $E_i$ esperadas sob um modelo nulo usando $\chi^2 = \sum (O_i - E_i)^2/E_i$. Valores grandes significam que as contagens observadas se afastam muito do modelo, em relação ao tamanho das contagens esperadas.

## Comparando contagens observadas com esperadas

Cada termo eleva ao quadrado uma discrepância e divide pela contagem esperada, de modo que uma diferença de 2 contagens importa mais quando 10 eram esperadas do que quando 1000 eram. A estatística é não negativa e é zero exatamente quando toda contagem observada é igual à sua contagem esperada.

## Resolvido: três categorias

1. Contagens observadas 12, 9, 9 contra esperadas 10, 10, 10.
2. Os termos são $4/10$, $1/10$ e $1/10$.
3. Somando, obtém-se $\chi^2 = 0,6$, um valor pequeno consistente com a hipótese nula.

## Graus de liberdade

Para $k$ categorias, a estatística tem $k - 1$ graus de liberdade, porque as contagens devem somar o total fixo. Uma estatística maior que o valor crítico para o alfa escolhido rejeita o modelo nulo. O teste diz que o modelo se ajusta mal; ele não diz qual categoria é a responsável, então inspecione os maiores termos.
