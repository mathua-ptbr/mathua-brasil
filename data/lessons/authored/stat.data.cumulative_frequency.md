# Tabelas de frequência acumulada

Uma tabela de frequência acumulada soma as contagens de uma tabela de frequência à medida que avança, de modo que cada entrada fornece o número de observações iguais ou inferiores àquele limite de classe.

## Totais acumulados

Uma frequência acumulada é um total acumulado, não uma contagem separada. Considere classes com frequências 4, 7, 9 e 5. As entradas acumuladas são 4, 11, 20 e 25. Cada entrada repete a anterior mais a próxima frequência, de modo que a última entrada é igual ao número de observações.

## Encontrando um total

A entrada acumulada final é o tamanho da amostra, o que faz da tabela uma verificação de cada etapa anterior. Se uma tabela de 25 observações termina em 23, duas observações foram omitidas ou lidas incorretamente. O total também localiza a mediana: para 25 observações, a mediana é o valor na posição 13, que cai na terceira classe com entrada acumulada 20.

## Recuperando uma classe

Subtraia entradas acumuladas consecutivas para recuperar uma frequência que foi perdida. Se as entradas no segundo e no terceiro limites são 11 e 20, a terceira classe contém \(20 - 11 = 9\) observações. A mesma subtração recupera todas as classes, exceto a primeira, cuja frequência é a sua própria entrada acumulada. Uma diferença de zero é uma classe vazia legítima.

As contagens acumuladas são baratas de construir e baratas de auditar, e é por isso que aparecem sempre que uma distribuição precisa ser lida rapidamente.
