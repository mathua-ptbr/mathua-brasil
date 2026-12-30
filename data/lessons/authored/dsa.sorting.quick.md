# Quicksort: particionamento e tempo esperado

Objetivo: provar o invariante do particionamento, deduzir o pior caso quadrático e o caso esperado \(\Theta(n \log n)\) e explicar por que a randomização altera a garantia. O quicksort é o exemplo padrão de um algoritmo cujo pior caso e caso médio são genuinamente diferentes.

## Particionamento

Escolha um pivô e reorganize o vetor de modo que toda chave na posição do pivô ou antes dela seja no máximo o pivô e toda chave depois dele seja no mínimo o pivô. O esquema de Lomuto percorre da esquerda para a direita com um índice de fronteira \(i\). Quando a chave atual é no máximo o pivô, incremente \(i\) e troque. Ao final, troque o pivô para a posição \(i+1\). O invariante é que a região antes de \(i\) contém chaves no máximo iguais ao pivô e a região entre \(i\) e o ponteiro de varredura contém chaves maiores que o pivô. O particionamento é \(\Theta(n)\) e feito no próprio vetor.

## Pior caso e caso médio

Se toda partição for o mais desbalanceada possível, a recorrência é \(T(n) = T(n-1) + \Theta(n)\), cuja solução é \(\Theta(n^2)\). Uma entrada ordenada com pivô no primeiro ou no último elemento produz exatamente essa forma. Se a posição do pivô for uniformemente distribuída, a recorrência esperada é \(T(n) = \Theta(n) + \frac{1}{n}\sum_{k=0}^{n-1}(T(k)+T(n-1-k))\), que se resolve em \(\Theta(n \log n)\). O limite esperado é sobre as escolhas aleatórias do algoritmo, não sobre uma distribuição de entradas.

## Pivôs aleatorizados

Escolher o pivô uniformemente ao acaso torna o tempo de execução esperado \(\Theta(n \log n)\) para toda entrada fixa. A probabilidade de que um pivô aleatório caia na metade central da ordem ordenada é cerca de um meio para \(n\) grande, de modo que divisões desbalanceadas são raras, mas ainda possíveis. A randomização converte um pior caso adversarial em um evento de baixa probabilidade; ela não elimina o pior caso \(\Theta(n^2)\). Uma escolha determinística de pivô pela mediana das medianas pode garantir \(\Theta(n \log n)\), mas acrescenta custo de implementação.

O estudante deve ser capaz de executar um particionamento à mão, enunciar ambos os limites e explicar a diferença entre "esperado sobre pivôs aleatórios" e "médio sobre as entradas".

## Definição

O quicksort escolhe um pivô, particiona o vetor de modo que elementos menores precedam o pivô e os maiores o sucedam, e então ordena os dois lados recursivamente. O particionamento de Lomuto percorre o vetor com um único índice e mantém uma fronteira de elementos sabidamente menores que o pivô.

## Exemplo resolvido

Particione \([3, 8, 1, 9, 2, 5]\) em torno do último elemento, 5. O índice de varredura começa em 0 e a fronteira em 0. O elemento 3 é menor, então troca consigo mesmo e a fronteira passa a 1. O elemento 8 é maior e é ignorado. O elemento 1 é menor, então troca com o elemento na fronteira, resultando em \([3, 1, 8, 9, 2, 5]\), e a fronteira passa a 2. O elemento 9 é ignorado. O elemento 2 é menor, então troca com o elemento na fronteira, resultando em \([3, 1, 2, 9, 8, 5]\), e a fronteira passa a 3. Por fim, o pivô troca com o elemento na fronteira, resultando em \([3, 1, 2, 5, 8, 9]\). O lado esquerdo contém os três elementos menores e o lado direito os dois maiores.

## Dedução

O particionamento custa \(n-1\) comparações e é o único trabalho fora das chamadas recursivas. Se o pivô divide o vetor em partes de tamanho \(k\) e \(n-1-k\), o custo satisfaz \(T(n) = T(k) + T(n-1-k) + (n-1)\).

Quando a divisão é balanceada, \(T(n) = 2T(n/2) + n\), que é \(\Theta(n \log n)\). Quando o pivô é sempre o menor ou o maior, a recursão é \(T(n) = T(n-1) + n\), que se resolve em \(n(n-1)/2\), de modo que uma entrada ordenada com pivô no primeiro elemento é o pior caso.

Para um pivô aleatório, dois elementos são comparados exatamente quando o primeiro pivô escolhido entre eles é um dos dois, o que ocorre com probabilidade \(2/(j-i+1)\) para as posições \(i < j\). Somando sobre todos os pares, obtém-se um número esperado de comparações de cerca de \(2n \ln n\), logo \(O(n \log n)\) esperado para toda entrada fixa.

### Erro comum

A afirmação sobre o caso médio é sobre a aleatoriedade do próprio algoritmo, não sobre entradas "típicas". Um pivô determinístico sobre dados já ordenados é quadrático mesmo que a entrada pareça fácil, e um pivô aleatório corrige isso sem qualquer suposição sobre os dados.

## Conceitos relacionados

Esta aula se apoia em Merge sort: intercalação, estabilidade e recorrência, Modelos de custo e notação assintótica e Quicksort e os aplica a Quicksort: particionamento e tempo esperado.
