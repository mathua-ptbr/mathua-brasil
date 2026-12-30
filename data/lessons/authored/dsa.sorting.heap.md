# Heaps, heapsort e filas de prioridade

Objetivo: manter a propriedade de heap sob inserção e remoção, deduzir o limite de tempo linear da construção do heap e usar um heap como fila de prioridade. Um heap é a primeira estrutura de dados nesta sequência cuja correção é enunciada como um invariante sobre um vetor.

## A propriedade de heap

Um max-heap é uma árvore binária completa armazenada em um vetor. Para todo índice \(i\) diferente da raiz, a chave em \(i\) é no máximo a chave de seu pai \(\lfloor i/2 \rfloor\). Os filhos de \(i\) estão em \(2i\) e \(2i+1\). A forma é completa, então a altura é \(\lfloor \log_2 n \rfloor\) e a representação em vetor não desperdiça espaço.

## Sift-down e heapsort

O sift-down repara o heap após a raiz ser substituída. Compare a nova chave com seu filho maior, troque se o filho for maior e continue descendo pela árvore. O invariante é que toda subárvore, exceto possivelmente a que está no caminho até a raiz, já é um heap. O sift-down custa \(O(\log n)\). O heapsort constrói um heap e, em seguida, troca repetidamente a raiz com o último elemento, reduz o heap e aplica o sift-down. Cada uma das \(n-1\) remoções custa \(O(\log n)\), então o heapsort é \(\Theta(n \log n)\) no pior caso e é in-place.

## Construção do heap e filas de prioridade

Construir um heap de baixo para cima aplica o sift-down em todo nó interno, do último pai até a raiz. Embora um sift-down possa custar \(\log n\), a maioria dos nós está próxima da base e tem pouca altura. Somando \(n/2^{h+1}\) nós na altura \(h\), obtém-se um total de \(O(n)\), então a construção do heap é linear. Essa é uma soma no estilo amortizado sobre uma estrutura fixa, não a afirmação de que toda inserção é constante.

Uma fila de prioridade expõe inserção, busca do máximo e extração do máximo. Um heap implementa as três em \(O(\log n)\), exceto a busca do máximo, que é \(O(1)\). A propriedade de heap por si só não mantém o vetor ordenado, e é justamente esse o ponto: um heap paga apenas pela ordem de que precisa.

O estudante deve ser capaz de reparar um heap à mão, distinguir a construção do heap do heapsort e dizer qual operação cada limite descreve.

## Definição

Um max-heap binário é um vetor que satisfaz a propriedade de heap: o valor no índice \(i\) é pelo menos os valores nos índices \(2i+1\) e \(2i+2\). A raiz é, portanto, o máximo, e a forma do vetor é uma árvore binária completa sem lacunas.

## Exemplo resolvido

Construa um heap a partir de \([4, 10, 3, 5, 1]\). O último pai está no índice 1. Seus filhos são 5 e 1, e 10 já supera ambos, então nada se move. No índice 0 o valor é 4, seus filhos são 10 e 3, então 10 sobe e 4 desce: \([10, 4, 3, 5, 1]\). Continue o sift-down no índice 1, onde 4 tem filhos 5 e 1: troque com 5, obtendo \([10, 5, 3, 4, 1]\). O vetor agora é um heap.

O heapsort então troca a raiz com a última entrada, reduz o heap e aplica o sift-down. As trocas produzem \([1,5,3,4,10]\), depois \([5,4,3,1,10]\), depois \([1,4,3,5,10]\), depois \([4,1,3,5,10]\), depois \([3,1,4,5,10]\) e, por fim, \([1,3,4,5,10]\), que está ordenado.

## Dedução

O sift-down em um heap de altura \(h\) custa no máximo \(h\) trocas, e um nó na altura \(h\) está em uma subárvore de no máximo \(2^{h+1}-1\) nós. A construção do heap chama o sift-down em todo nó interno, de baixo para cima, e o número de nós de altura \(h\) é no máximo \(n/2^{h+1}\). O trabalho total é limitado por

\[
\sum_{h \ge 0} \frac{n}{2^{h+1}} \, h = \frac{n}{2} \sum_{h \ge 0} \frac{h}{2^h} = n.
\]

Assim, construir o heap é \(O(n)\), e não \(O(n \log n)\); a soma converge porque o decaimento geométrico supera o fator linear. O heapsort então realiza \(n-1\) extrações, cada uma \(O(\log n)\), totalizando \(O(n \log n)\). O limite é justo no pior caso, e a ordenação é in-place, exceto por uma quantidade constante de estado.

### Erro comum

Construir o heap inserindo as entradas uma a uma custa \(O(n \log n)\), porque cada inserção faz o sift-up a partir da base. Isso produz um heap correto, mas uma construção mais lenta, e a diferença entre os dois procedimentos de construção é exatamente a soma acima.

## Conceitos relacionados

Esta aula se apoia em Vetores, laços e invariantes de laço, Árvores e árvores geradoras e Modelos de custo e notação assintótica e fornece a base para o algoritmo de Dijkstra e caminhos mínimos e as árvores geradoras mínimas de Kruskal e Prim.
