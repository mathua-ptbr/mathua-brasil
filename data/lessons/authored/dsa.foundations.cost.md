# Modelos de custo e notação assintótica

Objetivo: medir o trabalho que um algoritmo realiza em função do tamanho da entrada e, em seguida, comparar funções pelo crescimento, e não pelos tempos de uma máquina específica. O conceito vem primeiro porque toda afirmação posterior sobre ordenação, busca ou percurso em grafos é uma afirmação sobre essa função.

Um modelo de custo fixa o que conta como um passo. Contar comparações é a escolha usual para ordenação e busca, contar exames de arestas para algoritmos em grafos e contar escritas em vetor para métodos in-place. O modelo é uma decisão: a comparação de dois inteiros grandes pode custar mais do que a comparação de dois bits, e um modelo que esconde essa diferença ainda é útil quando as entradas crescem.

## Contagem de operações

Para um laço que executa uma vez para cada par \(1 \le i < j \le n\), o número de iterações é \(n(n-1)/2\). Um único laço sobre \(n\) itens realiza \(n\) iterações. Um laço cujo contador dobra começa em 1 e para após \(\lfloor \log_2 n \rfloor + 1\) iterações. Essas contagens são exatas para o modelo declarado, de modo que podem ser conferidas com um traço antes de se usar qualquer notação assintótica.

## Classes assintóticas

Escrevemos \(T(n) = \Theta(f(n))\) quando constantes positivas \(c_1, c_2\) e um limiar \(n_0\) satisfazem \(c_1 f(n) \le T(n) \le c_2 f(n)\) para todo \(n \ge n_0\). O big-O fornece apenas o limite superior, o big-Omega apenas o limite inferior e o Theta fornece ambos. Em uma soma de termos, o termo de crescimento mais rápido decide a classe, porque os termos de ordem inferior são absorvidos pelas constantes quando \(n\) é grande. Um polinômio \(3n^3 + 7n^2 + 2n\) é \(\Theta(n^3)\), e não \(\Theta(n^3 + n^2)\).

## Pior caso, caso médio e amortizado

O tempo no pior caso limita toda entrada de tamanho \(n\). O tempo no caso médio exige uma distribuição sobre as entradas e é uma afirmação sobre essa distribuição, não sobre uma execução típica em uma máquina. O tempo amortizado calcula a média do custo de uma sequência de operações sem supor uma distribuição: um vetor dinâmico que dobra sua capacidade copia \(n-1\) elementos ao longo de \(n\) inserções, de modo que o custo amortizado por inserção é constante, ainda que uma inserção custe tempo linear. As três afirmações respondem a perguntas diferentes e não devem ser substituídas umas pelas outras.

O estudante deve ser capaz de contar um laço exatamente, nomear o termo dominante e dizer qual das três afirmações um limite declarado faz.

## Definição

Um modelo de custo atribui um custo a cada operação primitiva de um algoritmo, e o tempo de execução \(T(n)\) é o custo total para uma entrada de tamanho \(n\). A classe assintótica de \(T\) é o conjunto das funções que crescem à mesma taxa: \(T(n) = \Theta(f(n))\) quando constantes \(c_1, c_2 > 0\) e um limiar \(n_0\) satisfazem \(c_1 f(n) \le T(n) \le c_2 f(n)\) para todo \(n \ge n_0\).

## Exemplo resolvido

Considere um laço triplo que realiza uma comparação para cada par ordenado de índices distintos e uma adição para cada índice, resultando em \(T(n) = 3n^2 + 5n + 2\). Para provar que \(T(n) = \Theta(n^2)\), exibimos as constantes. O limite inferior é imediato: \(3n^2 \le T(n)\) para todo \(n \ge 1\), logo \(c_1 = 3\). Para o limite superior, exigimos \(3n^2 + 5n + 2 \le 4n^2\), o que se rearranja para \(5n + 2 \le n^2\). Em \(n = 6\) o lado esquerdo vale 32 e o lado direito vale 36, e a diferença aumenta depois disso, de modo que \(c_2 = 4\) funciona a partir de \(n_0 = 6\). Portanto, \(3n^2 \le T(n) \le 4n^2\) para \(n \ge 6\).

## Dedução

As constantes vêm da razão \(T(n)/n^2 = 3 + 5/n + 2/n^2\). À medida que \(n\) cresce, os dois últimos termos diminuem, de modo que a razão tende a 3 e acaba presa entre 3 e 4. Isso é exatamente a definição, e também mostra por que os termos de ordem inferior não podem mudar a classe: eles são limitados por um múltiplo constante de \(n\) e são absorvidos quando \(n\) supera as constantes.

O mesmo cálculo justifica descartar a base de um logaritmo apenas quando ela é um fator constante, pois \(\log_b n = \log_2 n / \log_2 b\). Ele não justifica descartar o expoente de um polinômio, porque \(n^2\) e \(n^3\) diferem por um fator que cresce sem limite.

### Erro comum

Citar a classe sem o modelo esconde uma decisão real. Uma ordenação por comparação e uma ordenação por dígitos (radix sort) são ambas "lineares" sob modelos de custo diferentes, uma contando comparações e a outra contando passagens por dígitos, de modo que uma afirmação de que uma é mais rápida deve nomear o modelo que a produziu.

## Conceitos relacionados

Esta aula se apoia em Comparação de taxas de crescimento e Invariantes de laço e fornece a base para Recorrências e análise por divisão e conquista, Vetores, laços e invariantes de laço, Quicksort: particionamento e tempo esperado e Heaps, heapsort e filas de prioridades.
