# Convexidade estrita e unicidade

A convexidade estrita reforça a condição do ponto médio para uma desigualdade estrita em pontos distintos. Seu valor prático é a unicidade: uma função estritamente convexa em um conjunto convexo tem no máximo um minimizador. Muitos objetivos são convexos, mas não estritamente convexos, e a diferença aparece como um vale plano ou todo um segmento de minimizadores.

## Testando a convexidade estrita

Para uma função duas vezes diferenciável de uma variável, a convexidade estrita decorre de uma segunda derivada positiva em todos os pontos, e uma segunda derivada nula em pontos isolados é permitida. Para uma função quadrática com matriz, o teste é a definição positiva, e não a semidefinição positiva. Um único par de pontos distintos com igualdade na desigualdade do ponto médio já basta para mostrar que a função não é estritamente convexa.

## Contando minimizadores

Se a função é estritamente convexa e existe um minimizador, há exatamente um. Se ela é apenas convexa, o conjunto de minimizadores é convexo, de modo que pode ser um segmento ou uma face. Uma função constante em um intervalo é o caso extremo, com todos os pontos minimizadores. Contar minimizadores, portanto, começa pela definição da curvatura, e não pela saída do solucionador.

## A desigualdade do ponto médio

A forma do ponto médio diz que o valor na média está abaixo da média dos valores, com igualdade permitida apenas para convexidade e proibida para pontos distintos sob convexidade estrita. Reorganizando-a, obtém-se um teste numérico: calcule a função em dois pontos e em seu ponto médio e, em seguida, compare. O tamanho da diferença mede o quanto a função é curvada nesse intervalo e é a quantidade que uma busca linear explora implicitamente.

A unicidade é o que permite a um solucionador parar com confiança e o que permite a uma demonstração dizer a solução, em vez de uma solução. A convexidade estrita é a hipótese usual por trás dessa palavra.
