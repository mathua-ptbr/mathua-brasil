# Pontos de sela

Um ponto de sela é um par em que nenhum jogador pode melhorar movendo-se sozinho. O primeiro bloco é mínimo em sua própria direção e o segundo é máximo na sua, de modo que o ponto é um mínimo em um subespaço e um máximo em outro.

## As desigualdades que o definem

Para toda coordenada admissível do primeiro bloco e toda coordenada admissível do segundo bloco, o valor no par não é maior que o valor após alterar apenas o segundo, e não é menor que o valor após alterar apenas o primeiro. As duas desigualdades valem juntas e nenhuma implica a outra.

## Forma de primeira ordem

Quando os conjuntos são abertos, o gradiente em relação ao primeiro bloco se anula e o gradiente em relação ao segundo também se anula. A matriz hessiana é então indefinida: ela tem curvatura tanto negativa quanto positiva, e é por isso que um ponto de sela é estacionário, mas não é um extremo.

## Existência

Uma função convexa-côncava sobre conjuntos convexos compactos tem um ponto de sela, e o valor minimax é igual ao valor maximin. Remover a compacidade ou a convexidade pode deixar a desigualdade estrita, de modo que o valor existe apenas no limite.

Para verificar sua compreensão, compare ao longo do primeiro bloco, iguale a zero os gradientes de ambos os blocos e exija a estrutura convexa-côncava.

Um ponto de sela é o equilíbrio de um problema de dois blocos, e a matriz hessiana indefinida é sua assinatura, e não um defeito.
