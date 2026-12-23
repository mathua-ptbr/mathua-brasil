# Contagem de arranjos ordenados

Uma permutação conta arranjos de um número escolhido de objetos nos quais a ordem desses objetos faz parte do arranjo.

## A ordem importa

Duas seleções são permutações diferentes quando contêm os mesmos objetos em ordem diferente. Escolher um presidente e um vice-presidente entre 6 candidatos dá 30 pares ordenados, enquanto escolher dois delegados dá 15 pares não ordenados. O fator de 2 entre eles corresponde às duas ordens de um mesmo par.

## O produto decrescente

O número de maneiras de preencher r posições ordenadas a partir de n objetos é \(n(n-1)\cdots(n-r+1)\), um produto de r fatores decrescentes. Cada fator conta as escolhas restantes depois que as posições anteriores são preenchidas. Para 8 corredores e 3 medalhas, o produto é \(8 \times 7 \times 6 = 336\).

## Uma contagem resolvida

Um clube de 12 membros elege um presidente, um secretário e um tesoureiro. O presidente tem 12 escolhas, o secretário 11 e o tesoureiro 10, então há \(12 \times 11 \times 10 = 1320\) resultados. Uma comissão de três sem cargos daria \(1320/6 = 220\), porque cada comissão tem \(3! = 6\) atribuições aos cargos.

Contar arranjos ordenados é, em grande parte, decidir, antes de multiplicar, se dois arranjos que trocam objetos contam uma ou duas vezes. Essa decisão define se a contagem é uma permutação ou uma combinação.
