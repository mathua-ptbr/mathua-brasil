# O Limite de uma Função

**Limite de uma função:** o valor do qual uma função se aproxima quando sua entrada se aproxima de um ponto, definido de modo que a saída possa ser mantida a qualquer distância positiva do limite, bastando manter a entrada suficientemente próxima do ponto, mas não igual a ele.

## A definição épsilon-delta

O limite de uma função em um ponto c é o número L tal que, para todo épsilon positivo, existe um delta positivo com a seguinte propriedade: sempre que a entrada estiver a uma distância menor que delta de c e não for igual a c, a saída estará a uma distância menor que épsilon de L. A ordem dos quantificadores é a mesma que para sequências, com épsilon primeiro e delta podendo depender dele. A condição de punctura, de que a entrada não é igual a c, é o que faz o limite ignorar o valor, ou até mesmo a definição, da função no próprio ponto.

## Resolvido: uma função afim

Para a função afim que leva x a m x mais b, com m não nulo, a diferença entre a saída e o valor em dois é m vezes a diferença entre a entrada e dois. Assim, a condição de que a saída esteja a uma distância menor que épsilon do valor em dois se torna a condição de que a entrada esteja a uma distância menor que épsilon sobre m de dois. O maior delta que funciona é, portanto, épsilon dividido pelo coeficiente angular. É por isso que, para retas, delta diminui à medida que épsilon diminui e à medida que a reta fica mais inclinada.

## Unicidade e localidade

Uma função tem no máximo um limite em um ponto, pois dois limites diferentes exigiriam vizinhanças disjuntas da saída enquanto as entradas se aproximam do mesmo ponto. O limite é local: apenas o comportamento da função perto do ponto importa, e alterar a função longe do ponto, ou no próprio ponto, não muda o limite. Os limites laterais restringem a entrada a se aproximar pela esquerda ou pela direita, e o limite bilateral existe exatamente quando ambos os limites laterais existem e coincidem.
