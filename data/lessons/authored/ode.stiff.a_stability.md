# A-estabilidade

A A-estabilidade exige que a região de estabilidade de um método contenha todo o semiplano esquerdo. Esse é exatamente o requisito para que um método avance por um modo rígido em decaimento sem ser forçado a reduzir o passo.

## A equação de teste

A equação escalar com taxa complexa é o modelo para todo modo em decaimento. O tamanho do passo e a taxa se combinam em um único número complexo, e o método age sobre ele por meio de uma função de estabilidade.

## Função de estabilidade

A solução numérica após um passo é a função de estabilidade calculada nesse número complexo multiplicada pelo valor anterior. O método é estável sobre o modo quando o módulo da função é no máximo um.

## Estabilidade no semiplano

A condição deve valer para todo número complexo com parte real negativa. O método de Euler implícito e a regra do trapézio a satisfazem, e nenhum método de Runge-Kutta explícito pode satisfazê-la, porque um polinômio não pode permanecer limitado em todo o semiplano.

Para verificar seu entendimento, escreva o problema de teste escalar, aplique um passo e enuncie a condição do semiplano.

A A-estabilidade é a linha divisória entre métodos que podem dar passos longos através de decaimento rígido e métodos que não podem.
