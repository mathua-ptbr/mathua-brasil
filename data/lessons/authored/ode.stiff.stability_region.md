# Regiões de estabilidade

A região de estabilidade é o conjunto de parâmetros de passo para os quais um método amortece o modo de teste. Sua forma explica por que alguns métodos são adequados ao decaimento rígido e outros a problemas oscilatórios.

## Definição

A região é o conjunto dos números complexos em que a função de estabilidade tem módulo no máximo um. Ela é desenhada no plano complexo e contém a origem para todo método consistente.

## Métodos explícitos

Um método explícito tem função de estabilidade polinomial, portanto sua região é limitada. A região do Runge-Kutta de quarta ordem alcança cerca de menos dois inteiros e oito décimos ao longo do eixo real negativo e não cobre o eixo imaginário além de um pequeno intervalo.

## Leitura da fronteira

O ponto em que a fronteira cruza o eixo imaginário determina a estabilidade de um oscilador não amortecido. Um método cuja região inclui um segmento desse eixo pode integrar um sistema conservativo sem amortecimento artificial.

Para verificar sua compreensão, escreva a condição de módulo, identifique o polinômio e encontre o cruzamento com o eixo imaginário.

A região é um retrato da competência de um método, e os dois eixos respondem a perguntas diferentes: o eixo real negativo para o decaimento, o eixo imaginário para a oscilação.
