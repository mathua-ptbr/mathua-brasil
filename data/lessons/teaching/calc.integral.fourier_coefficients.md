# Coeficientes de Fourier

**Coeficientes de Fourier:** os números que ponderam os termos em seno e cosseno na série de uma função periódica, calculados como integrais da função contra cada função da base.

## Os coeficientes como projeções

Uma função periódica é escrita como uma soma de senos e cossenos, e o coeficiente de cada função da base é a integral da função contra essa função da base ao longo de um período completo, dividida pela integral da função da base ao quadrado. A divisão faz com que os coeficientes sejam as coordenadas da função em uma base ortogonal, exatamente como as coordenadas de um vetor são seus produtos escalares com os vetores da base. Os senos e cossenos são ortogonais ao longo do período, de modo que cada coeficiente é calculado independentemente dos demais.

## Funções pares e ímpares

Se a função é ímpar, os coeficientes dos cossenos se anulam, porque o produto de uma função ímpar por uma função par é ímpar e integra a zero ao longo de um período simétrico, restando apenas os termos em seno. Se a função é par, os coeficientes dos senos se anulam. A função igual ao seu próprio argumento em um intervalo simétrico é ímpar, então sua série tem apenas termos em seno, e seu n-ésimo coeficiente do seno é um múltiplo alternado simples do inverso do índice. Esse atalho de paridade elimina metade das integrais antes de qualquer trabalho ser feito.

## Convergência e a série

Sob condições brandas, a série de Fourier converge para a função nos pontos de continuidade e para a média dos limites laterais em um salto. Os coeficientes tendem a zero, porque uma função limitada multiplicada por uma função da base oscilante e limitada integra a algo pequeno. Elevar os coeficientes ao quadrado e somar recupera o valor médio quadrático da função, pela identidade de Parseval, que é o enunciado de energia da série. A série é a maneira padrão de resolver problemas de calor e de onda com dados periódicos.
