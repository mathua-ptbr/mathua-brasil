# O teorema do posto e da nulidade

## Posto e nulidade

O posto de uma matriz é a dimensão do seu espaço coluna, que é o número de colunas independentes. A nulidade é a dimensão do seu espaço nulo, que é o conjunto de vetores que a matriz leva a zero.

Uma matriz que colapsa uma dimensão tem espaço nulo de dimensão pelo menos um, então os dois números se compensam.

## O teorema

Posto mais nulidade é igual ao número de colunas:

\[
\operatorname{rank}(A) + \operatorname{nullity}(A) = n.
\]

O número de linhas não aparece, e é essa a parte que vale a pena notar. Uma matriz com cinco colunas e posto dois tem espaço nulo de dimensão três, qualquer que seja o seu número de linhas.

## O que ele diz sobre as soluções

O teorema é a contagem por trás do formato de um conjunto solução. Um sistema escrito como \(Ax = b\) tem solução apenas quando \(b\) está no espaço coluna e, quando isso acontece, as soluções formam uma cópia do espaço nulo deslocada por uma solução particular.

Assim, a nulidade é o quanto de liberdade as soluções têm, e o posto é o quanto do espaço a matriz consegue alcançar.
