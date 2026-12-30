# Regras compostas

**Regras compostas:** divida o intervalo em muitos pedaços pequenos, aplique uma regra simples em cada pedaço e some os resultados, de modo que o erro diminui com a largura dos pedaços.

## Muitos pedaços pequenos

Um único trapézio sobre um intervalo largo é impreciso, mas muitos trapézios estreitos juntos acompanham a curva de perto. A regra composta aplica a regra básica em cada subintervalo e soma. Os pontos de amostragem interiores são compartilhados por dois vizinhos, então na regra composta do trapézio os dois valores das extremidades carregam peso um meio, enquanto todo valor interior carrega peso um.

## Resolvido: alguns subintervalos

Para a função quadrado no intervalo de zero a um com dois subintervalos, a largura é um meio e os valores de amostragem são zero, um quarto e um. A soma ponderada é zero mais um quarto mais um meio, vezes a largura, resultando em 0,375. O valor exato é um terço, então o erro caiu em relação ao caso do trapézio único à medida que os pedaços se multiplicaram.

## A taxa de convergência

Como cada pedaço contribui com um erro proporcional ao cubo de sua largura, o erro total sobre um intervalo fixo é proporcional ao quadrado da largura, então reduzir a largura à metade divide o erro por quatro. Para a regra composta de Simpson, o erro total é proporcional à quarta potência da largura, então reduzi-la à metade divide o erro por dezesseis. É por isso que as regras compostas são usadas em toda rotina séria de quadratura.
