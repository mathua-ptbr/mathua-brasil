# Teste exato de Fisher

O teste exato de Fisher avalia a associação em uma tabela dois por dois calculando a probabilidade da tabela observada e de toda tabela pelo menos tão extrema, condicionada às margens.

## Margens fixas

O teste condiciona aos totais de linha e de coluna, de modo que apenas uma célula pode variar livremente. Com 10 sujeitos tratados e 10 de controle e 12 sucessos no total, a célula superior esquerda determina o restante: se ela contém 7, as outras três células ficam determinadas. O condicionamento às margens faz com que a distribuição nula seja uma distribuição hipergeométrica.

## O intervalo de uma célula

A célula livre não pode assumir todos os valores de 0 até o total de sua linha, pois as margens a limitam. Seu limite inferior é o maior entre zero e o total da linha mais o total da coluna menos o total geral. Para um total de linha de 10, um total de coluna de 12 e um total geral de 20, a célula varia de 2 a 10.

## Por que é exato

O valor-p é uma soma de probabilidades hipergeométricas, e não uma aproximação, portanto é válido para qualquer tamanho de amostra, inclusive 20 sujeitos. A probabilidade de uma tabela com célula superior esquerda a é \(\binom{10}{a}\binom{10}{12-a}/\binom{20}{12}\). Para a igual a 9, isso é \(10 \times 120/125970\), aproximadamente 0,0095.

O teste é exato porque enumera em vez de aproximar; é também por isso que ele é prático apenas enquanto as margens permanecem pequenas.
