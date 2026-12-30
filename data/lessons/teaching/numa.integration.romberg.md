# Integração de Romberg

**Integração de Romberg:** combine estimativas do trapézio em larguras sucessivamente reduzidas pela metade por meio da extrapolação de Richardson para cancelar os termos de erro dominantes e elevar a ordem.

## Extrapolando a escada do trapézio

O erro do trapézio composto tem uma expansão em potências pares da largura. A extrapolação de Richardson toma duas estimativas em larguras na razão dois e as combina para cancelar o termo dominante, deixando uma estimativa de ordem superior. Aplicada repetidamente, isso constrói uma tabela triangular cuja primeira coluna é a regra do trapézio e cujas colunas seguintes são cada vez mais precisas.

## Resolvido: um passo de extrapolação

Se as estimativas do trapézio em larguras de um meio e de um quarto são combinadas como quatro vezes a mais fina menos a mais grosseira, tudo dividido por três, o termo de erro dominante se cancela. A combinação é exata para a ordem seguinte, o que, para a regra do trapézio, significa que ela se comporta como a regra de Simpson. Mais um nível de extrapolação alcança novamente a ordem de uma regra superior.

## Quando funciona e quando não funciona

A integração de Romberg é mais eficaz quando o integrando é suave, de modo que a expansão do erro é limpa e a extrapolação cancela termos reais. Uma descontinuidade, uma singularidade ou um piso de ruído quebra a expansão e a extrapolação pode piorar as coisas. A tabela é barata uma vez que a coluna do trapézio é calculada, porque as larguras mais finas reutilizam os pontos de amostragem anteriores.
