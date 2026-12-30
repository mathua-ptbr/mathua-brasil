# União e busca de conjuntos disjuntos

Objetivo: manter uma partição de um conjunto sob as operações de união e busca, e então provar o custo amortizado quase constante das duas otimizações padrão. A união e busca de conjuntos disjuntos é a estrutura de dados por trás do algoritmo de Kruskal e das consultas de conectividade.

## Ponteiros para o pai e florestas

Represente cada conjunto como uma árvore enraizada. Cada elemento armazena um ponteiro para o pai, e a raiz é o representante do seu conjunto. A operação `find` segue os ponteiros para o pai até a raiz. A operação `union` liga uma raiz sob a outra. O invariante da partição é que dois elementos estão no mesmo conjunto exatamente quando `find` retorna a mesma raiz. A estrutura é uma floresta, não uma única árvore, e o vetor de pais é suficiente para representá-la.

## União por posto

Se a união sempre anexa a segunda raiz sob a primeira, uma sequência de uniões pode construir uma cadeia de altura \(n-1\), de modo que uma única busca custa \(\Theta(n)\). A união por posto ou por tamanho anexa a árvore mais baixa sob a mais alta. Uma árvore de altura \(h\) então contém pelo menos \(2^h\) nós, de modo que a altura é no máximo \(\lfloor \log_2 n \rfloor\). Esse limite é o pior caso por operação e não precisa de compressão de caminhos.

## Compressão de caminhos e tempo amortizado

A compressão de caminhos faz com que cada nó no caminho de uma busca aponte diretamente para a raiz. Uma cadeia longa é achatada por uma única busca custosa, e as buscas posteriores nesses nós são baratas. Com união por posto e compressão de caminhos, uma sequência de \(m\) operações sobre \(n\) elementos custa \(O(m \alpha(n))\), onde \(\alpha\) é a função inversa de Ackermann e cresce tão lentamente que é no máximo 4 para qualquer entrada que caiba no universo observável. Esse é um limite amortizado sobre a sequência, não um limite de pior caso sobre uma única busca: uma única busca ainda pode percorrer um caminho longo antes de comprimi-lo.

O estudante deve ser capaz de percorrer o vetor de pais, explicar o limite de altura sob união por posto e dizer por que a compressão de caminhos altera a afirmação amortizada, mas não a de pior caso.

## Definição

Uma floresta de conjuntos disjuntos mantém uma partição de \(n\) elementos sob duas operações: `find(x)` retorna um representante do conjunto que contém \(x\), e `union(x, y)` funde os conjuntos que contêm \(x\) e \(y\). Cada conjunto é uma árvore de ponteiros para o pai, e o representante é a raiz.

## Exemplo resolvido

Comece com os elementos de 1 a 8, cada um sendo sua própria raiz. Aplique `union(1,2)`, `union(3,4)`, `union(1,3)`, `union(5,6)`, `union(7,8)`, `union(5,7)` e `union(1,5)` com união por posto. As duas primeiras uniões produzem as raízes 1 e 3, cada uma de posto 1. A terceira tem postos iguais, então 3 é anexado sob 1 e o posto de 1 passa a ser 2. A quinta e a sexta uniões constroem uma segunda árvore enraizada em 5 com posto 2. A última união anexa 5 sob 1 e eleva o posto de 1 para 3. A árvore agora tem 1 na raiz, com 2 e 3 como filhos e 4 sob 3; o outro ramo tem 5 sob 1, com 6 e 7 sob 5 e 8 sob 7. Uma busca `find(4)` segue 4 até 3 e até 1 e então aponta 4 diretamente para 1.

## Dedução

A união por posto limita a altura. Uma raiz de posto \(r\) tem pelo menos \(2^r\) nós: o posto aumenta apenas quando duas árvores de postos iguais se fundem, e fundir duas árvores de posto \(r-1\) dá pelo menos \(2^{r-1} + 2^{r-1} = 2^r\) nós. Como há apenas \(n\) nós, \(2^r \le n\), de modo que \(r \le \log_2 n\) e toda árvore tem altura no máximo \(\log_2 n\). Uma busca `find` sem compressão é, portanto, \(O(\log n)\).

A compressão de caminhos faz com que cada `find` redefina os ponteiros para o pai ao longo do caminho até a raiz. O custo amortizado de uma sequência de \(m\) operações é \(O(m \alpha(n))\), onde \(\alpha\) é a função inversa de Ackermann, que é no máximo 4 para qualquer \(n\) que caiba no universo físico. A prova atribui cada mudança de ponteiro a uma classe de posto e mostra que o posto de um nó aumenta apenas \(O(\log n)\) vezes, de modo que o trabalho total é quase linear.

### Erro comum

A compressão de caminhos sozinha, sem união por posto, não fornece o limite da inversa de Ackermann; uma ordem ruim de uniões pode construir uma cadeia primeiro. As duas otimizações costumam ser enunciadas juntas porque cada uma sozinha deixa um limite pior ou uma constante pior.

## Conceitos relacionados

Esta aula se baseia em Modelos de custo e notação assintótica e em União e busca de conjuntos disjuntos e fornece a base para as árvores geradoras mínimas de Kruskal e de Prim.
