# A condição de Armijo

A condição de Armijo aceita um passo somente quando o objetivo diminui em pelo menos uma fração fixa do que o modelo de primeira ordem prevê. Ela impede que uma busca linear aceite um passo que é tecnicamente descendente, mas apenas ligeiramente, e é a metade de diminuição suficiente das condições de Wolfe.

## Testando a diminuição suficiente

Calcule a diminuição prevista como o tamanho do passo vezes o produto interno do gradiente com a direção. A condição compara a diminuição real com uma fração, geralmente pequena, dessa previsão. Se a diminuição real for pelo menos a fração, o passo é aceito. O teste precisa de duas avaliações por tentativa: o ponto atual e o ponto de teste.

## Escolhendo um passo de retrocesso

Comece com um tamanho de teste e reduza-o por um fator fixo até que a condição seja satisfeita. Cada redução custa uma avaliação. O número de reduções geralmente é pequeno perto de uma boa direção e maior quando a direção é ruim. O tamanho final aceito é o que o método usa para a atualização.

## Comparando dois passos de teste

Dois tamanhos de teste podem ser comparados por suas diminuições previstas e reais. O tamanho maior que ainda satisfaz a condição é geralmente preferido, porque faz mais progresso. Um tamanho que falha na condição é rejeitado, independentemente de quão grande tenha sido sua diminuição prevista.

A diminuição suficiente é a salvaguarda mais barata contra um passo inútil. É uma única inequação, não precisa da segunda derivada e é a parte de uma busca linear que garante que a sequência de objetivos diminua.
