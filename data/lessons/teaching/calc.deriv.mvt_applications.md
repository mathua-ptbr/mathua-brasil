# Aplicações do Teorema do Valor Médio

**Teorema do valor médio:** uma função diferenciável em um intervalo atinge sua taxa de variação média em algum instante, de modo que uma afirmação global sobre a variação é testemunhada por uma afirmação local.

## Taxas média e instantânea

O teorema do valor médio compara a taxa média em um intervalo com a taxa instantânea em algum ponto dentro dele. A taxa média de uma viagem é a distância total dividida pelo tempo total, e o teorema diz que o velocímetro marcou exatamente esse valor em algum momento, supondo que a posição seja uma função diferenciável do tempo. Esse é o conteúdo físico do teorema: você não pode ter uma média maior do que a velocidade que atingiu em algum momento, nem uma média menor, de modo que a própria média é atingida. A mesma comparação se aplica a qualquer grandeza cuja taxa esteja definida.

## Por que a igualdade deve ocorrer

Se a taxa instantânea estivesse sempre acima da média, a variação total excederia a média multiplicada pelo comprimento do intervalo, o que contradiz a definição de média. O mesmo argumento descarta que ela esteja sempre abaixo. Assim, a taxa cruza o valor médio e, pela propriedade do valor intermediário das derivadas, iguala-o em algum ponto. O teorema de Rolle é o caso em que a média é zero e os valores nos extremos são iguais, e o teorema geral decorre ao subtrair a reta secante, razão pela qual os dois são demonstrados em conjunto.

## Consequências para estimativas

O teorema limita o quanto uma função pode variar em um intervalo pelo maior valor de sua derivada multiplicado pelo comprimento do intervalo. Essa cota é a base de toda estimativa de erro que usa uma derivada: a aproximação linear, o erro do trapézio e a convergência de métodos numéricos. Ele também mostra que uma função cuja derivada é zero em um intervalo é constante nesse intervalo, pois quaisquer dois valores teriam taxa média zero e, portanto, derivada zero em algum ponto entre eles, o que é o raciocínio por trás de todas as constantes de integração.
