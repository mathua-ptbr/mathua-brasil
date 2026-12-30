# Merge sort: intercalação, estabilidade e recorrência

Objetivo: provar que o merge sort ordena, deduzir seu limite de pior caso \(\Theta(n \log n)\) e explicar o que a estabilidade acrescenta. O merge sort é o algoritmo de ordenação por divisão e conquista mais limpo, então ele torna concreta a recorrência do conceito anterior.

## A etapa de intercalação

Dadas duas sequências ordenadas, compare seus elementos da frente repetidamente e acrescente o menor à saída. Quando uma sequência se esgota, acrescente o restante da outra. O invariante da intercalação é que a saída produzida até o momento está ordenada e é uma permutação dos elementos removidos das duas sequências. Cada comparação remove exatamente um elemento, então intercalar sequências de comprimento total \(n\) usa no máximo \(n-1\) comparações e \(\Theta(n)\) escritas.

## A recorrência

O merge sort divide um vetor de tamanho \(n\) em duas metades, ordena cada uma recursivamente e intercala. Com \(T(1) = 0\), a recorrência é \(T(n) = 2T(n/2) + \Theta(n)\). O teorema mestre tem \(a=2\), \(b=2\) e \(d=1\), então \(\log_b a = d\) e \(T(n) = \Theta(n \log n)\). O limite é de pior caso e também de caso médio, porque a divisão é por posição e não por valor. O vetor extra usado pela intercalação dá \(\Theta(n)\) de espaço auxiliar, que é o preço do limite previsível.

## Estabilidade e inversões

Uma ordenação é estável quando chaves iguais mantêm sua ordem relativa original. Durante uma intercalação, retire da sequência da esquerda quando as chaves da frente forem iguais. Essa regra de desempate é o que torna o merge sort estável. A estabilidade importa quando registros são ordenados por um campo depois de já terem sido ordenados por outro, como em uma planilha ordenada por nome dentro de cada departamento.

O merge sort também conta inversões: toda vez que um elemento da sequência da direita é retirado antes de um elemento restante da sequência da esquerda, esse par está fora de ordem. A contagem de tais pares ao longo de toda a recursão é o número de inversões do vetor. Isso é um argumento de correção e uma medição ao mesmo tempo, já que o invariante da intercalação diz exatamente quais pares estão sendo contados.

O estudante deve ser capaz de traçar uma intercalação, escrever e resolver a recorrência e explicar por que a regra de desempate preserva a estabilidade.

## Definição

O merge sort divide o vetor em duas metades, ordena cada metade recursivamente e intercala as duas metades ordenadas em uma só. A intercalação retira repetidamente o menor elemento da frente das duas sequências, o que preserva a ordem e é estável quando os empates são retirados da sequência da esquerda.

## Exemplo resolvido

Ordene \([5, 2, 8, 1]\). Divida em \([5,2]\) e \([8,1]\). Cada par é ordenado com uma comparação: \([2,5]\) e \([1,8]\). A intercalação final compara 2 com 1 e retira 1, depois 2 com 8 e retira 2, depois 5 com 8 e retira 5, e então acrescenta 8. São 3 comparações, então a ordenação inteira usou \(1 + 1 + 3 = 5\) comparações, o que coincide com \(n \log_2 n - n + 1\) em \(n = 4\).

## Dedução

Intercalar duas sequências de comprimento total \(n\) usa no máximo \(n-1\) comparações, porque cada comparação consome um elemento e o último elemento não precisa de comparação. Com metades iguais, a recorrência é

\[
T(n) = 2T(n/2) + (n - 1), \qquad T(1) = 0.
\]

Desenrolando, o nível \(j\) tem \(2^j\) subproblemas de tamanho \(n/2^j\) e custa \(2^j(n/2^j - 1) = n - 2^j\). Somando ao longo dos \(\log_2 n\) níveis, obtém-se \(n \log_2 n - (n - 1)\), que é \(\Theta(n \log n)\).

O algoritmo também é a maneira padrão de contar inversões. Toda vez que a intercalação retira um elemento da sequência da direita antes de um elemento da esquerda, cada elemento restante da sequência da esquerda forma uma inversão com ele, então a contagem pode ser acumulada na mesma passagem sem custo assintótico extra.

### Erro comum

Intercalar no próprio vetor sem um buffer temporário é possível, mas transforma a intercalação em uma etapa de deslocamento quadrática, o que destrói o limite \(n \log n\). A implementação usual aloca um vetor auxiliar e alterna os papéis de origem e destino entre os níveis.

## Conceitos relacionados

Esta aula se apoia em Recorrências e análise por divisão e conquista, Vetores, laços e invariantes de laço e Merge sort e fornece a base para Quicksort: particionamento e tempo esperado.
