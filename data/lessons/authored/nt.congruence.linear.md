# Congruências lineares

## Coeficientes invertíveis

Uma congruência cujo coeficiente é coprimo com o módulo pode ser resolvida multiplicando ambos os lados pelo inverso do coeficiente. Esse inverso existe por causa da coprimalidade, e ele transforma a congruência em uma cujo coeficiente é um.

Encontrar o inverso é o algoritmo de Euclides estendido, e é o único trabalho real do problema.

## Quando o coeficiente não é uma unidade

Um coeficiente que compartilha um fator com o módulo ainda pode ser solúvel, mas as soluções não são únicas: elas formam um conjunto espaçado pelo módulo dividido pelo fator comum. A congruência tem soluções exatamente quando o fator comum também divide o lado direito.

Reconhecer esse caso é importante, porque não há inverso pelo qual multiplicar e a resposta é uma família, e não um resíduo.

## Soluções não negativas mínimas

As soluções são resíduos, então a resposta costuma ser dada como o menor deles que não é negativo. Dois resíduos que diferem pelo módulo são a mesma solução, e citar o menor mantém a resposta canônica.

A verificação é uma substituição: colocar a resposta de volta na congruência deve tornar os dois lados congruentes, e essa verificação é uma multiplicação.
