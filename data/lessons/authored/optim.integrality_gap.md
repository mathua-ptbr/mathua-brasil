# A lacuna de integralidade

A lacuna de integralidade é a razão ou a diferença entre o ótimo inteiro e o ótimo da relaxação linear (PL) para uma família de problemas. Ela mede quanto a relaxação linear perde ao ignorar a integralidade. Uma lacuna pequena justifica uma heurística de arredondamento, e uma lacuna grande alerta que o ramo-e-limite (branch and bound) será caro.

## Calculando uma lacuna

Resolva a relaxação e o problema inteiro, ou limite o valor inteiro, e então compare. Para um problema de minimização, a lacuna é o valor inteiro menos o valor da relaxação, e sua razão é frequentemente reportada. Ambas as formas são úteis, e o relatório deve indicar qual delas utiliza.

## Comparando duas formulações

Duas formulações do mesmo problema inteiro podem ter valores de relaxação diferentes. Aquela com o maior valor de relaxação, para um problema de minimização, é mais justa (tighter) e geralmente melhor para o ramo-e-limite. Compará-las exige o mesmo sentido de objetivo e o mesmo conjunto viável de soluções inteiras.

## Testando um limite de arredondamento

Se arredondar uma solução relaxada aumenta o objetivo em no máximo uma quantidade conhecida, essa quantidade limita a lacuna para toda instância da família. Um argumento de arredondamento com fator constante fornece uma lacuna multiplicativa. O limite é uma afirmação sobre o algoritmo, não sobre uma única instância.

A lacuna conecta uma relaxação contínua a uma resposta discreta. É o número que decide se o arredondamento é suficientemente bom ou se o ramo-e-limite é inevitável.
