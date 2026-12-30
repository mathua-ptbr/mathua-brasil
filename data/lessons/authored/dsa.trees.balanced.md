# Árvores de busca balanceadas

Objetivo: impor um limite de altura para que busca, inserção e remoção permaneçam logarítmicas no pior caso, e distinguir os invariantes estruturais que diferentes árvores balanceadas utilizam. Este conceito corrige o pior caso que as árvores binárias de busca comuns deixam em aberto.

## Fatores de balanceamento

Uma árvore AVL armazena, para cada nó, a diferença entre as alturas de suas subárvores esquerda e direita. O invariante da AVL é que todo fator de balanceamento é \(-1\), 0 ou 1. Após uma inserção, apenas os nós no caminho até a raiz podem mudar de altura, então o reparo percorre esse caminho e aplica uma rotação na primeira violação. Uma rotação é uma mudança local de ponteiros que preserva a ordem em percurso (in-order) das chaves.

## Limites de altura

Seja \(N(h)\) o número mínimo de nós em uma árvore AVL de altura \(h\). As duas subárvores da raiz devem ser, elas mesmas, árvores AVL, e pelo menos uma tem altura \(h-1\) enquanto a outra tem altura pelo menos \(h-2\). Portanto \(N(h) = N(h-1) + N(h-2) + 1\) com \(N(0)=1\) e \(N(1)=2\). Essa recorrência cresce como \(\varphi^h\), logo \(h = O(\log n)\). Uma árvore rubro-negra segue um caminho diferente: colore os nós de vermelho ou preto, exige a mesma altura de preto em todo caminho da raiz até a folha e proíbe um nó vermelho com filho vermelho. Essas regras implicam que o caminho mais longo tem no máximo o dobro do mais curto, então a altura é no máximo \(2\log_2(n+1)\).

## Rotações e árvores rubro-negras

Uma rotação simples corrige um desequilíbrio externo e uma rotação dupla corrige um desequilíbrio interno. Ambas levam tempo constante e alteram apenas um número constante de ponteiros, então a inserção permanece \(O(\log n)\) no total. As árvores rubro-negras permitem mais desequilíbrio do que as árvores AVL, mas precisam de menos rotações na inserção, e é por isso que muitas bibliotecas padrão as preferem. Ambas as estruturas oferecem operações logarítmicas no pior caso; nenhuma delas oferece \(O(\log n)\) no caso médio como afirmação separada, porque o limite do pior caso já cobre todas as entradas.

O estudante deve ser capaz de calcular um fator de balanceamento, usar a recorrência do número mínimo de nós e explicar por que um invariante estrutural implica um limite de altura.

## Definição

Uma árvore binária de busca balanceada em altura mantém as alturas das duas subárvores de cada nó dentro de uma diferença fixa. Em uma árvore AVL, o fator de balanceamento, a altura da subárvore direita menos a altura da subárvore esquerda, é sempre \(-1\), 0 ou 1, e uma rotação restaura essa condição após uma inserção ou remoção.

## Exemplo resolvido

Insira 1, 2 e 3 em uma árvore AVL vazia. Após 1 e 2, a raiz 1 tem filho direito 2 e fator de balanceamento \(-1\). Inserir 3 faz de 2 o filho direito de 1 com seu próprio filho direito 3, então o fator de balanceamento de 1 passa a ser \(-2\). Uma rotação à esquerda em 1 faz de 2 a raiz, com 1 como filho esquerdo e 3 como filho direito. Agora todo nó tem fator de balanceamento 0 e a altura é 2.

## Dedução

Seja \(N(h)\) o menor número de nós em uma árvore AVL de altura \(h\). Para atingir a altura \(h\) com o menor número possível de nós, uma subárvore tem altura \(h-1\) e a outra tem altura \(h-2\), as menores alturas que ainda diferem em no máximo um. Incluindo a raiz,

\[
N(h) = N(h-1) + N(h-2) + 1, \qquad N(0) = 1, \; N(1) = 2.
\]

A sequência é 1, 2, 4, 7, 12, 20. Ela cresce como os números de Fibonacci: \(N(h) = F_{h+3} - 1\). Como \(F_k\) cresce como \(\varphi^k / \sqrt{5}\), uma árvore com \(n\) nós tem altura no máximo cerca de \(\log_\varphi n\), que é \(1.44 \log_2 n\). Uma busca, portanto, percorre \(O(\log n)\) nós.

Cada inserção realiza no máximo duas rotações para restaurar o balanceamento, e cada rotação é trabalho constante, então inserção e remoção são \(O(\log n)\) uma vez encontrada a altura.

### Erro comum

O balanceamento não torna a árvore ordenada pela ordem de inserção; ele preserva a ordem da árvore de busca e apenas altera a forma. Um percurso em ordem (in-order) da árvore rotacionada continua sendo 1, 2, 3, o que é a verificação de que a rotação não corrompeu a ordenação.

## Conceitos relacionados

Esta aula se baseia em Árvores binárias de busca e em Recorrências e análise por divisão e conquista e os aplica a Árvores de busca balanceadas.
