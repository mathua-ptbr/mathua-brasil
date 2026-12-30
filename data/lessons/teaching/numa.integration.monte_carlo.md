# Integração de Monte Carlo

## Amostras Aleatórias

A integração de Monte Carlo estima um valor médio amostrando pontos aleatoriamente. A integral é aproximada pela média amostral multiplicada pelo volume da região.

O método não exige uma grade nem um integrando suave. Ele só precisa da capacidade de calcular a função em pontos arbitrários e de sortear amostras uniformes.

A estimativa é não viesada, de modo que seu valor esperado é igual à integral verdadeira para qualquer número de amostras. O erro é medido pelo desvio padrão do estimador.

## Variância e Erro

O erro padrão da estimativa é o desvio padrão do integrando dividido pela raiz quadrada do número de amostras. Quadruplicar as amostras reduz o erro pela metade.

Essa taxa é mais lenta do que a convergência de ordem elevada da quadratura gaussiana em uma dimensão. Em dimensões altas, porém, o custo de uma grade cresce exponencialmente, enquanto o de Monte Carlo permanece polinomial.

A estimativa do erro é ela própria aleatória. Um intervalo de confiança é formado a partir da variância amostral, o que oferece uma maneira prática de relatar a precisão do resultado.

## Redução de Variância

A amostragem por importância sorteia pontos de uma distribuição que se concentra onde o integrando é grande. As amostras são reponderadas para que a estimativa permaneça não viesada.

A amostragem antitética emparelha cada sorteio com sua imagem espelhada. Se o integrando é monótono, a média do par elimina parte da flutuação.

As variáveis de controle subtraem uma função com integral conhecida e adicionam de volta seu valor exato. Um controle bem escolhido pode reduzir a variância por um fator grande a um custo adicional quase nulo.
