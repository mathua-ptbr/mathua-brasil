# Programação inteira

Um programa inteiro é um programa linear cujas variáveis só podem assumir valores inteiros. A restrição destrói a geometria que torna a programação linear fácil, porque o conjunto viável se torna um conjunto de pontos da rede e a relaxação linear deixa de ser exata. Modelar um programa inteiro é, em grande parte, a arte de escolher variáveis cujos valores inteiros significam algo.

## Classificando um modelo

Um modelo é um programa inteiro quando pelo menos uma variável está restrita a valores inteiros. Se todas as variáveis são inteiras, ele é puro; se apenas algumas são, ele é misto. As variáveis binárias são o caso especial restrito a zero e um, e codificam decisões de sim ou não. A classificação indica ao solucionador qual família de métodos usar.

## Testando a integralidade

Tome uma solução candidata e verifique cada variável que deveria ser inteira quanto a ter parte fracionária nula. Um erro de arredondamento deve ser distinguido de uma fração genuína, então o teste usa uma tolerância. Uma solução que é inteira só é viável para o problema inteiro se também satisfizer todas as restrições, o que o arredondamento pode violar.

## Escrevendo um objetivo inteiro

Escolha variáveis que contam ou selecionam, escreva o objetivo como uma combinação linear delas e acrescente restrições que expressem as condições lógicas. Uma escolha de sim ou não se torna uma variável binária com uma restrição de ligação. O objetivo não pode conter produtos de variáveis, pois um produto sairia da classe linear.

A programação inteira é onde os modelos lineares encontram as decisões combinatórias. A disciplina de modelagem, e não o solucionador, costuma ser o que decide se uma instância é tratável.
