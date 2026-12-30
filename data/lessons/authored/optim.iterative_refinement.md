# Refinamento iterativo

Uma resolução direta em ponto flutuante deixa um resíduo por causa do arredondamento. O refinamento iterativo calcula esse resíduo em precisão mais alta e resolve um sistema de correção com a fatoração já existente.

## O passo de correção

O resíduo da solução calculada é avaliado, e então a mesma fatoração resolve uma correção. Somar a correção reduz o erro quando a fatoração não está excessivamente mal-condicionada.

## Precisão mista

O resíduo é frequentemente calculado em um formato mais amplo do que a fatoração. Essa combinação recupera boa parte da exatidão de uma resolução totalmente em precisão ampla a uma fração do custo.

## Quando falha

Se o número de condição excede o inverso da precisão de trabalho, a correção não converge. O remédio é um pré-condicionador melhor ou uma fatoração mais ampla, não mais rodadas de refinamento.

Para verificar seu entendimento, calcule o resíduo, amplie o resíduo e compare o condicionamento com a precisão.

O refinamento iterativo é uma forma barata de recuperar exatidão a partir de uma fatoração já calculada, e seu limite é o número de condição.
