# Recorrências e análise de divisão e conquista

Objetivo: transformar um algoritmo recursivo em uma recorrência, resolver a recorrência e ler a solução como uma afirmação de complexidade. Este conceito vem depois do modelo de custo, porque uma recorrência só faz sentido quando o custo de um subproblema e de uma etapa de combinação está fixado.

Um algoritmo de divisão e conquista divide um problema de tamanho \(n\) em \(a\) subproblemas de tamanho \(n/b\), resolve-os recursivamente e gasta \(f(n)\) de trabalho combinando os resultados. A recorrência é \(T(n) = aT(n/b) + f(n)\) com um caso base declarado.

## Desenrolando uma recorrência

Para \(T(n) = T(n-1) + d\) com \(T(1) = c\), a substituição dá \(T(n) = c + d(n-1)\), que é \(\Theta(n)\). Para \(T(n) = T(n-1) + n\) com \(T(1) = 1\), a soma é \(1 + 2 + \cdots + n = n(n+1)/2\), que é \(\Theta(n^2)\). Desenrolar é o primeiro método adequado quando o tamanho do subproblema diminui por uma constante, porque o número de níveis é então linear.

## O teorema mestre

Quando \(f(n) = \Theta(n^d)\), compare \(d\) com \(\log_b a\). Se \(\log_b a < d\), a etapa de combinação domina e \(T(n) = \Theta(n^d)\). Se os dois forem iguais, o trabalho se distribui uniformemente entre os níveis e \(T(n) = \Theta(n^d \log n)\). Se \(\log_b a > d\), as folhas dominam e \(T(n) = \Theta(n^{\log_b a})\). O teorema é um atalho para uma árvore de recursão, não um substituto para o caso base: o caso base fixa a constante que a classe assintótica esconde.

## Árvores de recursão e contagem de folhas

Desenhe um nó por subproblema e escreva seu custo de combinação ao lado. O trabalho total é a soma ao longo dos níveis. Para \(T(n) = 2T(n/2) + n\) com \(n = 2^k\), cada nível custa \(n\) e há \(k+1\) níveis incluindo as folhas, então \(T(n) = n(k+1) = \Theta(n \log n)\). O número de folhas é \(a^k\), e é por isso que o termo das folhas decide a classe quando \(a\) é grande. Uma recorrência cujas chamadas recursivas têm tamanhos desiguais precisa de um argumento diferente, como o método da substituição ou uma cota cuidadosa da árvore.

O estudante deve ser capaz de escrever a recorrência a partir do algoritmo, resolvê-la por um dos três métodos e afirmar se a cota é de pior caso ou esperada.

## Definição

Uma recorrência de divisão e conquista expressa o custo em \(n\) itens por meio do custo em entradas menores, por exemplo \(T(n) = aT(n/b) + f(n)\) com \(T(1) = 1\). O teorema mestre compara \(f(n)\) com \(n^{\log_b a}\): se \(f\) cresce mais lentamente, as folhas dominam; se os dois coincidem, cada nível contribui igualmente; e se \(f\) cresce mais rapidamente, a raiz domina, sujeito a uma condição de regularidade no terceiro caso.

## Exemplo resolvido

Resolva \(T(n) = 4T(n/2) + n\) com \(T(1) = 1\) para \(n = 2^k\). Desenrolar dá custo \(n\) no nível 0, custo \(4(n/2) = 2n\) no nível 1, custo \(16(n/4) = 4n\) no nível 2 e, em geral, custo \(2^j n\) no nível \(j\). Há \(k = \log_2 n\) níveis acima das folhas, e as folhas são \(4^k = n^2\) com custo 1 cada. O total é

\[
T(n) = n(1 + 2 + 4 + \cdots + 2^{k-1}) + n^2 = n(2^k - 1) + n^2 = 2n^2 - n.
\]

Logo \(T(n) = \Theta(n^2)\). Verificando com \(n = 4\): a fórmula dá 28, e a recorrência dá \(4T(2) + 4 = 4 \cdot 6 + 4 = 28\).

## Dedução

O desenrolar é uma série geométrica, e sua razão decide a resposta. Aqui a razão é 2, então o nível mais baixo é o maior e o total é dominado pelas \(n^2\) folhas. Em \(T(n) = 2T(n/2) + n\) a razão é 1, cada nível custa \(n\) e o total é \(n\log_2 n + n\). Em \(T(n) = T(n/2) + n\) a razão é \(1/2\), o nível superior custa \(n\) e a soma é limitada por \(2n\).

O teorema mestre é um atalho para exatamente essa comparação. O expoente crítico é \(\log_b a\): aqui \(\log_2 4 = 2\), \(f(n) = n\) cresce mais lentamente que \(n^2\), então as folhas dominam e a classe é \(\Theta(n^2)\). Quando a recorrência não tem a forma exigida, por exemplo quando os subproblemas têm tamanhos desiguais, desenrolar ou uma árvore de recursão ainda é válido e o teorema não se aplica.

### Erro comum

Somar os custos dos níveis e esquecer as folhas dá \(n(2^k - 1)\), que aqui é \(\Theta(n^2)\), mas é \(\Theta(n)\) quando o termo das folhas é menor. As folhas não são um erro de arredondamento; no caso em que elas dominam, elas são a resposta.

## Conceitos relacionados

Esta lição se apoia em Modelos de custo e notação assintótica, O teorema mestre e Relações de recorrência e fornece a base para A cota inferior da ordenação por comparação, Merge sort: intercalação, estabilidade e recorrência e Árvores de busca balanceadas.
