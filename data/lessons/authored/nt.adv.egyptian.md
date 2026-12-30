# Frações egípcias

Uma fração egípcia escreve um número racional como uma soma de frações unitárias distintas. O algoritmo guloso escolhe a maior fração unitária que não excede o resto.

## O algoritmo guloso

Para uma fração a sobre b, o primeiro denominador é o teto de b sobre a. Esse é o menor d tal que 1 sobre d é no máximo a sobre b. Subtraia a fração unitária e repita sobre o resto.

## O próximo denominador

Depois de subtrair 1 sobre d, reduza o resto e tome o teto do seu inverso. Esse é o próximo denominador. Os numeradores permanecem positivos e o processo termina para racionais positivos.

## A identidade da fração unitária

A identidade 1 sobre n é igual a 1 sobre n mais 1 mais 1 sobre n vezes n mais 1 divide uma fração unitária em duas. O denominador maior é n vezes n mais 1. Essa identidade é um atalho útil em exercícios de frações egípcias.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
