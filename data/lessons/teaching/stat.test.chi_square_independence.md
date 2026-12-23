# O teste de qui-quadrado de independência

O teste de qui-quadrado de independência pergunta se duas variáveis categóricas estão associadas em uma população.

## Duas variáveis categóricas

Organize as contagens em uma tabela de contingência. As linhas são uma variável e as colunas são a outra. Cada célula contém o número de casos naquela combinação de linha e coluna.

As hipóteses são:

- $H_0$: as duas variáveis são independentes.
- $H_a$: as duas variáveis estão associadas.

O teste compara as contagens observadas com as contagens que esperaríamos se as variáveis fossem independentes.

## Contagens esperadas e graus de liberdade

Para uma célula na linha $i$ e na coluna $j$,

$$E_{ij} = \frac{(\text{total da linha}_i)(\text{total da coluna}_j)}{\text{total geral}}.$$

Uma tabela com $r$ linhas e $c$ colunas tem

$$df = (r-1)(c-1)$$

graus de liberdade. Uma tabela $3 \times 2$ tem, portanto, $(3-1)(2-1)=2$ graus de liberdade.

## Contribuições das células

A estatística de teste é

$$\chi^2 = \sum \frac{(O-E)^2}{E}.$$

Cada célula contribui com o quadrado de sua diferença em relação ao valor esperado, dividido pela contagem esperada. Contribuições grandes são evidência contra a independência.

O teste exige contagens esperadas que não sejam muito pequenas. Uma regra comum é que toda contagem esperada seja de pelo menos 5. Quando isso não ocorre, combine categorias ou use um teste exato.
