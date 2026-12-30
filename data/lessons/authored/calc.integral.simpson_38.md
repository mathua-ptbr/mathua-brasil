# Regra dos três oitavos de Simpson

## Os pesos dos três oitavos

A regra dos três oitavos ajusta um polinômio cúbico por quatro pontos igualmente espaçados. Em um painel de largura \(3h\), os pesos são 1, 3, 3 e 1, resultando em \((3h/8)(f_0 + 3f_1 + 3f_2 + f_3)\). Os pesos somam 8, o que faz com que uma função constante seja integrada exatamente.

## A regra composta

A regra composta repete esse painel. Com \(n\) múltiplo de três e \(h = (b-a)/n\), os nós internos em múltiplos de três têm peso 2 e todos os outros nós internos têm peso 3, enquanto as duas extremidades têm peso 1. Cada bloco de três subintervalos é um painel da regra básica.

## Um painel à mão

Um painel à mão: \(\int_0^3 x^3 dx\) com \(h = 1\) usa os valores 0, 1, 8 e 27. A regra fornece \((3/8)(0 + 3 + 24 + 27) = (3/8)(54) = 20,25\). O valor exato é \(81/4 = 20,25\), então a regra é exata para um polinômio cúbico, como prevê o termo de erro.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de prosseguir.
