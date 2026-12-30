# Árvores binárias de busca

Objetivo: manter o invariante de ordenação da árvore binária de busca sob busca, inserção e remoção, e relacionar a altura da árvore ao custo de cada operação. Uma árvore binária de busca é a contraparte com ponteiros da busca binária.

## O invariante da ABB

Para cada nó, todas as chaves em sua subárvore esquerda são menores que sua chave e todas as chaves em sua subárvore direita são maiores. O invariante é global, não local: comparar um nó apenas com seus filhos imediatos não é suficiente, porque um descendente profundo pode violar o intervalo estabelecido por um ancestral. Uma inserção correta percorre a partir da raiz e coloca a nova chave no primeiro filho vazio, o que preserva o invariante por construção.

## Busca e inserção

A busca segue um único caminho a partir da raiz, indo à esquerda ou à direita conforme a comparação. O número de comparações é um mais o número de arestas no caminho, então o custo é proporcional à altura. A inserção faz o mesmo percurso e anexa uma folha. Um percurso em ordem visita as chaves em ordem crescente, o que é uma verificação útil de que o invariante se mantém.

## Remoção e altura

Remover uma folha é imediato. Remover um nó com um filho o substitui por esse filho. Remover um nó com dois filhos substitui sua chave pelo seu sucessor em ordem, a menor chave da subárvore direita, e então remove o sucessor dessa subárvore. O sucessor não tem filho à esquerda, então a segunda remoção é um dos casos fáceis. O invariante de ordenação é preservado, mas a forma não é controlada: inserir chaves em ordem crescente produz uma cadeia de altura \(n-1\), e toda operação se torna \(\Theta(n)\) no pior caso. A altura média sob inserção aleatória é \(\Theta(\log n)\), o que é uma afirmação sobre o caso médio e não uma garantia.

O estudante deve ser capaz de testar o invariante de ordenação global, traçar uma remoção e explicar por que a altura, e não a contagem de nós, determina o custo.

## Definição

Uma árvore binária de busca armazena chaves de modo que toda chave na subárvore esquerda de um nó é menor que a chave do nó e toda chave na subárvore direita é maior. Busca, inserção e remoção seguem um único caminho da raiz até uma folha, então seu custo é proporcional à altura.

## Exemplo resolvido

Insira 50, 30, 70, 20, 40, 60 e 80 nessa ordem. A primeira chave é a raiz. Cada chave seguinte compara com a raiz e vira à esquerda ou à direita: 30 vai à esquerda, 70 à direita, 20 e 40 preenchem a subárvore esquerda de 30, 60 e 80 preenchem a subárvore direita de 70. A altura é 2 e um percurso em ordem fornece 20, 30, 40, 50, 60, 70, 80. Remova 30, que tem dois filhos: seu sucessor em ordem é 40, então 40 substitui 30 e 20 se torna o filho esquerdo de 40. O percurso permanece inalterado, exceto pela chave removida.

## Dedução

O percurso em ordem é crescente por indução. Para um nó com chave \(k\), toda chave na subárvore esquerda é menor que \(k\) pelo invariante e toda chave na subárvore direita é maior; os percursos recursivos são crescentes pela hipótese de indução, então a concatenação esquerda, \(k\), direita é crescente.

O custo de uma busca é a profundidade do alvo mais um. Se as chaves chegam em ordem aleatória, a árvore tem a mesma distribuição de uma árvore binária de busca aleatória, cuja altura esperada é cerca de \(4{,}311 \ln n\), então as operações são \(O(\log n)\) em média. Se as chaves chegam em ordem crescente, toda inserção vira para o mesmo lado e a árvore se torna uma cadeia de altura \(n-1\), então uma busca é \(O(n)\). A remoção de um nó com dois filhos usa o sucessor em ordem, que é a menor chave da subárvore direita, porque essa chave é a única que pode substituir o nó e manter ambas as subárvores ordenadas.

### Erro comum

O limite do caso médio pressupõe ordem de inserção aleatória, não chaves de busca aleatórias. Uma árvore construída a partir de entrada ordenada e depois consultada aleatoriamente ainda é uma cadeia, e são as rotações de balanceamento de uma árvore AVL ou rubro-negra que removem a dependência da ordem de inserção.

## Conceitos relacionados

Esta aula se baseia em Busca binária e invariantes de busca ordenada e em Árvores e árvores geradoras e fornece a base para Árvores de busca balanceadas.
