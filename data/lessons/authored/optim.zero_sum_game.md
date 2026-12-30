# Jogos de soma zero

Em um jogo de soma zero, o ganho de um jogador é a perda do outro. Uma estratégia mista é um vetor de probabilidades, o pagamento é bilinear nas duas estratégias e o equilíbrio é um ponto de sela dessa forma bilinear.

## A matriz de pagamento

O jogador das linhas escolhe uma distribuição sobre as linhas e o jogador das colunas uma distribuição sobre as colunas. O pagamento esperado é o produto bilinear das duas distribuições com a matriz de pagamento. Uma estratégia pura é o caso especial em que uma coordenada é igual a um.

## O problema de programação linear

Calcular um equilíbrio é um problema de programação linear: maximizar um valor escalar sujeito a que o pagamento contra cada coluna pura seja pelo menos esse valor. O problema dual é o problema do jogador das colunas, e a dualidade forte faz com que os dois valores sejam iguais.

## A randomização como garantia

Uma estratégia mista limita o pagamento do oponente independentemente do que o oponente faça. Essa garantia é a razão pela qual a randomização aparece em segurança e em jogos repetidos, nos quais uma escolha pura previsível é explorável.

Para verificar sua compreensão, escreva a esperança bilinear, maximize o valor mínimo e limite o pagamento do oponente.

Um jogo de soma zero é um problema de programação linear disfarçado, e o valor de equilíbrio é uma garantia contra qualquer estratégia adversária.
