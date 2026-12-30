# Extrapolação de Romberg

A integração de Romberg combina estimativas do trapézio em malhas cada vez mais finas. A extrapolação de Richardson remove o termo de erro dominante em cada etapa, e o resultado é uma tabela triangular de valores cada vez mais precisos.

## Extrapolação de Richardson

Seja \(T(h)\) a estimativa do trapézio com passo \(h\). Para uma função suave, o erro tem uma expansão em potências de \(h^2\). O primeiro valor extrapolado é
\[
R_{1,1}=T(h/2)+\frac{T(h/2)-T(h)}{3}.
\]
O denominador 3 vem da razão entre os dois termos de erro. A combinação cancela o erro de ordem \(h^2\) e deixa um valor preciso até a ordem \(h^4\).

A mesma ideia se aplica em todos os níveis. Cada nova coluna remove mais uma potência de \(h^2\) do erro.

## A segunda coluna

A coluna seguinte usa o denominador \(4^2-1=15\):
\[
R_{k,2}=R_{k,1}+\frac{R_{k,1}-R_{k-1,1}}{15}.
\]
As duas entradas combinadas devem vir de malhas cujos tamanhos de passo diferem por um fator de dois. Misturar entradas de outros níveis quebra o cancelamento.

Em geral, a coluna \(j\) usa o divisor \(4^j-1\). Os denominadores crescem rapidamente, então as colunas posteriores exigem valores de entrada muito precisos.

## A tabela completa

Uma tabela de Romberg é construída linha por linha. Cada linha começa com uma estimativa do trapézio e, em seguida, preenche as colunas da esquerda para a direita. A entrada da diagonal é o valor mais preciso daquela linha.

A ordem importa. Calcule \(R_{1,1}\) a partir dos dois primeiros valores do trapézio, depois \(R_{2,1}\) a partir dos dois seguintes e, em seguida, \(R_{2,2}\) a partir dessas duas extrapolações. Um erro em uma entrada inicial se propaga por todas as entradas à sua direita.
