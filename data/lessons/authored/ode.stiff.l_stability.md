# Estabilidade L

A estabilidade L acrescenta uma função de estabilidade que tende a zero no infinito à estabilidade A. Um modo muito rígido é então aniquilado em um único passo, em vez de ser respondido com uma oscilação numérica que decai lentamente.

## A condição extra

A função de estabilidade deve tender a zero quando a parte real do parâmetro do passo tende a menos infinito. A estabilidade A exige apenas que o módulo permaneça abaixo de um, o que permite um limite igual a menos um.

## Euler implícito

O método de Euler implícito tem uma função de estabilidade que decai a zero no infinito, portanto é L-estável. A regra do trapézio tem limite igual a menos um, logo é A-estável, mas não L-estável.

## Efeito prático

Um método L-estável amortece um transitório rápido sem oscilação. Um método apenas A-estável pode produzir uma alternância decrescente que o estudante interpreta como ruído numérico em uma solução que deveria ser suave.

Para verificar sua compreensão, indique o limite no infinito, escreva sua função de estabilidade e aplique a um modo rígido.

A estabilidade L é a condição que separa um solucionador para problemas rígidos utilizável daquele que oscila no modo mais rápido.
