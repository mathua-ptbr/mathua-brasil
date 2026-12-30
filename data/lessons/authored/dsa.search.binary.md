# Busca binária e invariantes de busca ordenada

Objetivo: usar o invariante de ordem crescente para reduzir um intervalo de busca pela metade, provar a correção do laço e estender o método à primeira ocorrência de uma chave duplicada. A busca binária é o menor exemplo de um algoritmo cuja correção é um invariante, e não um laço óbvio.

## O argumento da divisão pela metade

Compare o alvo com o elemento do meio. Se o alvo for menor, ele só pode estar na metade esquerda. Se for maior, apenas na metade direita. Se for igual, a busca tem sucesso. Cada comparação descarta aproximadamente metade dos candidatos restantes, de modo que, após \(k\) comparações, restam no máximo \(\lceil n/2^k \rceil\) candidatos. O laço executa no máximo \(\lfloor \log_2 n \rfloor + 1\) vezes, o que é \(\Theta(\log n)\) e é ótimo para busca por comparação pelo mesmo argumento de árvore de decisão usado na ordenação.

## O invariante dos limites

Enuncie o invariante com precisão: se o alvo ocorre no vetor, ele ocorre em um índice do intervalo fechado \([lo, hi]\). Inicialmente \(lo=0\) e \(hi=n-1\). Cada iteração ou encontra o alvo, ou move um dos limites para além do meio, preservando o invariante. O laço termina quando \(lo > hi\), e o invariante então implica que o alvo está ausente. Erros de um a mais ou a menos costumam quebrar o invariante na fronteira, e não a divisão pela metade em si.

## Limite inferior e duplicatas

Para encontrar a primeira ocorrência de uma chave, não pare ao encontrar uma correspondência. Registre a correspondência e continue buscando na metade esquerda. O invariante passa a ser "a primeira ocorrência está em um índice de \([lo, hi]\)" e a resposta é a última correspondência registrada. O mesmo esquema encontra um ponto de inserção quando a chave está ausente. As duplicatas transformam o problema em uma busca de fronteira, e não em um teste de pertinência, e o invariante deve nomear qual fronteira é procurada.

O estudante deve ser capaz de enunciar o invariante do intervalo, traçar os limites em um vetor pequeno e adaptar o laço à primeira ocorrência sem alterar o argumento da divisão pela metade.

## Definição

A busca binária encontra um alvo em um vetor ordenado comparando-o com o elemento do meio e descartando a metade que não pode contê-lo. Ela mantém um intervalo \([lo, hi]\) que se sabe conter o alvo, caso o alvo esteja presente.

## Exemplo resolvido

Busque 23 no vetor ordenado de 16 elementos \(2, 5, 7, 11, 14, 18, 23, 29, 31, 35, 40, 44, 50, 55, 61, 70\). Com índices de 1 a 16, o primeiro ponto médio é 8, que contém 29. Como \(29 > 23\), o intervalo passa a ser de 1 a 7. O ponto médio é 4, que contém 11, menor que 23, então o intervalo passa a ser de 5 a 7. O ponto médio é 6, que contém 18, então o intervalo passa a ser de 7 a 7. O ponto médio é 7, que contém 23, e a busca tem sucesso após quatro comparações.

## Dedução

Cada comparação ou encontra o alvo, ou deixa um intervalo de no máximo metade do tamanho anterior, pois o ponto médio é descartado junto com um dos lados. Após \(k\) comparações, o intervalo tem no máximo \(n/2^k\) elementos. A busca deve parar quando essa quantidade cai abaixo de 1, ou seja, \(k > \log_2 n\), o que dá no máximo \(\lfloor \log_2 n \rfloor + 1\) comparações. Para \(n = 16\), isso é 5, e o traçado usou 4.

A mesma contagem é um limite inferior para qualquer busca por comparação em um vetor ordenado. Uma árvore de decisão com \(n+1\) resultados, um por posição mais "ausente", tem altura no mínimo \(\lceil \log_2(n+1) \rceil\), de modo que a busca binária é ótima a menos de uma comparação.

### Erro comum

Escrever o ponto médio como \((lo + hi)/2\) em um inteiro de largura fixa causa overflow quando ambos os limites são grandes. A forma segura é \(lo + (hi - lo)/2\). Outro deslize comum é uma condição de laço que nunca reduz o intervalo, por exemplo manter \(lo\) quando o ponto médio já é igual a ele.

## Conceitos relacionados

Esta aula se apoia em Vetores, laços e invariantes de laço, Busca binária e Modelos de custo e notação assintótica e fornece a base para Árvores binárias de busca.
