# Percorrendo um intervalo

## Quantos passos cabem

Um método numérico percorre um intervalo em incrementos fixos, de modo que o número de passos é a largura do intervalo dividida pelo tamanho do passo. A contagem é aritmética e não exige conhecimento da equação.

O tamanho do passo costuma ser escolhido de modo a dividir o intervalo, o que torna a contagem inteira e faz o último passo cair exatamente na extremidade final.

## Por que o tamanho do passo divide o intervalo

Um tamanho de passo que não divide o intervalo deixa um passo parcial, e o método então ou ultrapassa ou para antes do fim. Escolher o passo de modo a se ajustar ao intervalo evita a questão por completo.

É por isso que o trabalho numérico começa fixando o intervalo e, em seguida, escolhendo um tamanho de passo a partir de uma lista de divisores.

## O custo de um passo menor

Reduzir o tamanho do passo à metade dobra o número de passos, e cada passo custa uma avaliação da equação. Assim, a precisão da estimativa é comprada a um custo que cresce em proporção ao número de passos, e o erro do método diminui em proporção ao passo no método de Euler.

Essa troca é o motivo pelo qual um método com erro menor por passo vale a aritmética extra, e pelo qual a contagem importa antes da estimativa.
