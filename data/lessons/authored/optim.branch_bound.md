# Branch and bound

O branch and bound explora uma árvore de subproblemas. Cada nó tem um limitante de relaxação, e um nó é descartado quando seu limitante não pode superar a melhor solução inteira encontrada até o momento. A ramificação divide uma variável fracionária em dois intervalos disjuntos, de modo que a árvore acaba cobrindo o conjunto viável inteiro.

## Tomando um ramo

Escolha uma variável com valor fracionário na relaxação do nó e crie dois filhos, um com essa variável no máximo o piso e outro com ela no mínimo o teto. Os dois filhos excluem o ponto fracionário e, juntos, cobrem todas as possibilidades inteiras. Resolver novamente a relaxação em cada filho fornece novos limitantes.

## Calculando um limitante

O limitante do nó é o valor de sua relaxação. Para uma minimização, nenhuma solução inteira nessa subárvore pode ser melhor que o limitante. O limitante superior global é a melhor solução inteira encontrada. Um nó cujo limitante não é inferior ao limitante superior global pode ser podado.

## Podando um nó

Um nó é podado quando sua relaxação é inviável, quando seu limitante não pode melhorar a solução incumbente ou quando sua relaxação é inteira e melhora a solução incumbente. A poda por limitante é o passo que torna o método prático, e a qualidade do limitante decide quanto da árvore é visitado.

O branch and bound transforma uma relaxação em um algoritmo exato. Sua correção é a divisão exaustiva, e sua velocidade é a qualidade de seus limitantes e a ordem em que os nós são explorados.
