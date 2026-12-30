# O limite inferior da ordenação por comparação

Objetivo: provar que qualquer ordenação por comparação precisa de \(\Omega(n \log n)\) comparações no pior caso e identificar as hipóteses que tornam a prova válida. Este conceito vem depois da análise de recorrências porque explica por que os algoritmos \(n \log n\) que vêm a seguir não podem ser melhorados dentro do modelo de comparação.

Uma ordenação por comparação só obtém informação sobre a entrada fazendo perguntas da forma "a chave \(x\) é menor que a chave \(y\)?" Cada resposta tem dois resultados possíveis, então uma sequência de comparações é uma árvore de decisão binária.

## Árvores de decisão e folhas

Cada permutação da entrada deve terminar em uma folha distinta, porque duas permutações diferentes que chegassem à mesma folha receberiam a mesma saída e uma delas seria ordenada incorretamente. Há \(n!\) permutações de entrada de \(n\) chaves distintas, então a árvore de decisão tem pelo menos \(n!\) folhas. Uma árvore binária de altura \(h\) tem no máximo \(2^h\) folhas, logo \(2^h \ge n!\) e \(h \ge \lceil \log_2(n!) \rceil\). A fórmula de Stirling dá \(\log_2(n!) = \Theta(n \log n)\).

## O limite de altura

Para \(n=4\), \(n! = 24\) e \(2^4 = 16 < 24 \le 32 = 2^5\), então são necessárias pelo menos cinco comparações no pior caso, mesmo que algumas entradas terminem em quatro. O limite é uma afirmação sobre o pior caso: um algoritmo pode ordenar uma entrada específica com menos comparações, e uma afirmação sobre o caso médio precisa de uma distribuição sobre as entradas.

## O que o limite inferior pressupõe

O argumento pressupõe que o único acesso às chaves é a comparação par a par e que as \(n\) chaves são distintas. Se as chaves forem inteiros pequenos, uma ordenação por contagem pode superar o limite usando os valores como índices de vetor. Se muitas chaves forem iguais, o número de permutações distintas diminui e o número de folhas também. O modelo importa: o limite inferior é um teorema sobre ordenações por comparação, não sobre todos os algoritmos possíveis.

Um item de hipóteses estruturadas pede ao estudante que separe as hipóteses de que o limite precisa das hipóteses que são mais fortes do que o necessário ou irrelevantes, como estabilidade ou o requisito de ser in-place. Essas propriedades são úteis, mas nenhuma delas é usada no argumento da árvore de decisão.

O estudante deve ser capaz de contar folhas, deduzir o limite de altura e dizer com precisão quais hipóteses o teorema exige.

## Definição

No modelo de comparação, um algoritmo só pode inspecionar chaves comparando duas delas e ramificando conforme o resultado. Um limite inferior é uma afirmação de que todo algoritmo do modelo precisa de pelo menos um número declarado de comparações em alguma entrada de tamanho \(n\).

## Exemplo resolvido

Ordene três chaves distintas \(a, b, c\). Há \(3! = 6\) ordens possíveis. Uma árvore de decisão que as ordene precisa de pelo menos \(\lceil \log_2 6 \rceil = 3\) comparações, porque uma árvore de altura 2 tem no máximo 4 folhas e não consegue distinguir 6 resultados. Existe uma árvore de altura 3: compare \(a\) com \(b\), depois posicione \(c\) comparando-a com a maior e, se necessário, com a menor. Assim, o pior caso é exatamente 3 comparações. Duas das seis ordens terminam em duas comparações e as outras quatro precisam de três, então a média é \(8/3\).

## Dedução

Cada comparação tem dois resultados, então uma árvore de decisão de altura \(h\) tem no máximo \(2^h\) folhas. Um algoritmo de ordenação correto deve chegar a uma folha distinta para cada uma das \(n!\) ordens de entrada, logo \(2^h \ge n!\), o que dá \(h \ge \log_2(n!)\).

A aproximação de Stirling transforma isso em uma forma familiar. Como \(\log_2(n!) = \sum_{k=1}^{n} \log_2 k\) e a soma é pelo menos a integral de \(\log_2 x\) de 1 a \(n\),

\[
\log_2(n!) \ge n \log_2 n - \frac{n}{\ln 2} + O(\log n).
\]

O termo dominante é \(n \log_2 n\), então nenhuma ordenação por comparação pode superar \(\Theta(n \log n)\) no pior caso. O mergesort atinge o limite a menos de uma constante, e é por isso que os dois resultados costumam ser citados juntos.

O modelo importa. A ordenação por contagem e a ordenação radix rodam em tempo linear porque inspecionam os valores das chaves em vez de apenas compará-las, então o limite inferior não se aplica a elas.

### Erro comum

O limite é sobre comparações, não sobre o tempo de execução em todos os modelos. Uma ordenação radix que roda em \(O(n)\) sob um modelo de dígitos não contradiz o teorema, e o teorema não diz que ordenar em tempo linear é impossível.

## Conceitos relacionados

Esta aula se apoia em Recorrências e análise de divisão e conquista e em As regras do produto e da soma para contagem e as aplica a O limite inferior da ordenação por comparação.
