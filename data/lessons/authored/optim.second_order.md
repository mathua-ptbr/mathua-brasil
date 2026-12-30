# Otimalidade de segunda ordem e pontos de sela

A segunda derivada decide o que é um ponto estacionário. Em uma variável, um valor positivo significa um mínimo, um valor negativo significa um máximo e um valor zero deixa a questão em aberto. Em várias variáveis, a matriz hessiana substitui o escalar, e a definição de sinal substitui o sinal. Um ponto de sela é estacionário com direções de curvatura tanto positiva quanto negativa.

## Testando uma matriz hessiana

Uma matriz hessiana simétrica em um ponto estacionário é positiva definida quando todos os autovalores são positivos, negativa definida quando todos os autovalores são negativos e indefinida quando os autovalores têm ambos os sinais. Em duas variáveis, o determinante e a primeira entrada decidem os casos comuns rapidamente. Um autovalor nulo é o caso degenerado, em que os termos de ordem superior decidem.

## Classificando um ponto estacionário

Estacionário mais positiva definida é um mínimo local estrito. Estacionário mais negativa definida é um máximo local estrito. Estacionário mais indefinida é uma sela. Estacionário mais semidefinida é inconclusivo, e a classificação precisa ou de uma expansão de ordem superior ou de uma comparação direta dos valores próximos. A ordem dessas verificações importa, porque a definição de sinal só faz sentido quando o gradiente é nulo.

## Encontrando uma direção de sela

Um autovetor com autovalor negativo é uma direção de curvatura negativa, e mover uma pequena distância ao longo dele diminui o objetivo a partir de um ponto estacionário. Um autovalor positivo dá uma direção de curvatura positiva, ao longo da qual o ponto se comporta como um mínimo. Em uma sela, ambas existem, e a negativa é o que um método de minimização pode explorar para escapar.

As condições de primeira ordem não conseguem separar mínimos de selas, e os pontos de sela são comuns em objetivos modernos. A matriz hessiana fornece a informação que falta, ao custo de montar e fatorar uma matriz.
