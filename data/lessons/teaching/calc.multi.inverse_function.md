# O Teorema da Função Inversa

**Teorema da função inversa:** uma aplicação com determinante jacobiano não nulo em um ponto é invertível em uma vizinhança desse ponto, e a inversa é diferenciável com jacobiano igual à inversa do jacobiano.

## A condição do determinante

Uma aplicação do plano nele mesmo é localmente invertível perto de um ponto exatamente quando seu determinante jacobiano não é zero nesse ponto. O determinante mede a ampliação local de área da aplicação: se ele é não nulo, a aplicação não colapsa uma direção nem dobra direções distintas uma sobre a outra perto do ponto, de modo que pode ser desfeita. As derivadas parciais escritas como uma matriz são a aproximação linear da aplicação, e o determinante ser não nulo é a condição de que essa aproximação seja invertível.

## A inversa e sua derivada

O teorema afirma não apenas que existe uma inversa local, mas também que ela é diferenciável, com jacobiano igual à matriz inversa do jacobiano original no ponto correspondente. Esta é a versão matricial da regra de uma variável segundo a qual a derivada da inversa é o inverso da derivada. A matriz inversa é calculada pela fórmula usual da adjunta dividida pelo determinante, de modo que a aproximação linear da aplicação inversa é imediata uma vez conhecido o jacobiano original.

## A aplicação polar e companhia

A aplicação das coordenadas polares para as cartesianas tem determinante jacobiano igual ao raio, de modo que é localmente invertível longe da origem, onde o determinante se anula e o ângulo perde significado. O mesmo cálculo fornece o elemento de área de uma integral em coordenadas polares, que é o valor absoluto desse determinante. A aplicação de elevar ao quadrado no plano complexo e as fórmulas de mudança de variáveis para integrais múltiplas são outros exemplos, e em cada um deles é a condição do determinante que faz o trabalho.
