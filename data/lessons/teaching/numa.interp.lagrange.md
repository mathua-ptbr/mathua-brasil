# Interpolação de Lagrange

**Interpolação de Lagrange:** o polinômio único de grau no máximo n que passa por n mais um pontos, escrito como uma soma ponderada de polinômios de base que valem um em seu próprio nó e zero nos demais.

## Construindo a base

Cada polinômio de base de Lagrange é construído para valer um em seu próprio nó e zero em todos os outros, de modo que pode ser montado a partir dos produtos das distâncias aos outros nós. Ponderar cada valor de nó pelo seu polinômio de base e somar fornece um polinômio que passa por todos os pontos. A construção é única para um dado conjunto de nós.

## Exemplo resolvido: três pontos

Pelos pontos em zero, um e dois, o interpolador é a função quadrática que coincide com os três valores. Cada polinômio de base é um produto de dois fatores lineares dividido pela constante correspondente, e o valor interpolado em qualquer ponto de consulta é a soma ponderada. Para nós igualmente espaçados, os pesos seguem um padrão simples.

## Vantagens e custos

A interpolação de Lagrange é elegante e não exige o cálculo preliminar de diferenças, o que a torna fácil de usar para uma única avaliação. Sua desvantagem é que acrescentar um novo nó obriga a reconstruir todos os polinômios de base do zero. Esse custo é o motivo pelo qual a forma de Newton é preferida quando os nós são adicionados um a um.
