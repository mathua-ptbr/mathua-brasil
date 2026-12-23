# Fórmulas de redução e ângulos de referência


## Uso de ângulos de referência para reescrever ângulos

Dado um ângulo \( \theta \) na posição padrão no círculo trigonométrico, o ângulo agudo formado entre seu lado terminal e o eixo horizontal é chamado de ângulo de referência de \( \theta \), e é geralmente denotado por \( \alpha \). O ângulo de referência fornece uma ligação direta entre as funções trigonométricas de um ângulo genérico e as de um ângulo agudo no primeiro quadrante, onde todos os valores são positivos e calculáveis a partir de considerações geométricas elementares.

![Ângulos de referência no círculo trigonométrico](svg/reference-angles.svg)

As identidades que realizam essa ligação são conhecidas como fórmulas de redução. Cada uma delas expressa uma função trigonométrica de \( \theta \) em termos da mesma função, ou de sua cofunção, calculada em \( \alpha \), com um sinal fixado pelo quadrante em que \( \theta \) se encontra. As formas de ângulo que aparecem com mais frequência são as seguintes:

\[
\frac{\pi}{2}\pm\alpha,\quad \pi\pm\alpha,\quad \frac{3\pi}{2}\pm\alpha,\quad 2\pi-\alpha
\]

Todos os outros casos se reduzem a um destes adicionando ou subtraindo um múltiplo inteiro de \( 2\pi \).


Para cada uma dessas formas, duas informações determinam completamente a fórmula de redução correspondente: o quadrante do ângulo, que fixa os sinais das quatro funções trigonométricas, e o eixo usado como referência, que determina se a redução preserva cada função ou a troca por sua cofunção.

Ângulos escritos como desvios de \( \pi/2\) ou \(3\pi/2\) são medidos a partir de um eixo vertical, e sua redução envolve a troca de seno por cosseno e de tangente por cotangente. Ângulos escritos como desvios de \( \pi \) ou \( 2\pi \) são medidos a partir de um eixo horizontal, e sua redução mantém cada função inalterada. A tabela abaixo reúne essas informações para todas as formas consideradas nesta página, listando o quadrante, o sinal de cada função trigonométrica e se ocorre troca por cofunção.


| Forma | Quadrante | \( \sin \) | \( \cos \) | \( \tan \) | \( \cot \) | Troca por cofunção |
| --- | --- | --- | --- | --- | --- | --- |
| \( \pi/2-\alpha \) | 1° | \( + \) | \( + \) | \( + \) | \( + \) | sim |
| \( \pi/2+\alpha \) | 2° | \( + \) | \( - \) | \( - \) | \( - \) | sim |
| \( \pi-\alpha \) | 2° | \( + \) | \( - \) | \( - \) | \( - \) | não |
| \( \pi+\alpha \) | 3° | \( - \) | \( - \) | \( + \) | \( + \) | não |
| \( 3\pi/2-\alpha \) | 3° | \( - \) | \( - \) | \( + \) | \( + \) | sim |
| \( 3\pi/2+\alpha \) | 4° | \( - \) | \( + \) | \( - \) | \( - \) | sim |
| \( 2\pi-\alpha \) | 4° | \( - \) | \( + \) | \( - \) | \( - \) | não |

> As seções que seguem deduzem cada identidade geometricamente, partindo da posição do lado terminal no círculo trigonométrico e lendo o sinal das coordenadas diretamente da figura.

## Fórmulas de redução para \( \pi/2 + \alpha \)

Considere um ângulo da forma \(\pi/2+\alpha\) em que \( \alpha \) denota um ângulo agudo medido a partir do semieixo positivo \( x \). Partindo de \( \frac{\pi}{2} \), que corresponde à direção vertical, a adição de \( \alpha \) gira o lado terminal ligeiramente para a esquerda do eixo vertical, como mostra a figura abaixo. O ângulo resultante está estritamente entre \( \frac{\pi}{2} \) e \( \pi \), e portanto seu lado terminal cai no segundo quadrante do plano cartesiano.

Uma análise geométrica direta do triângulo retângulo determinado pelo lado terminal fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin\left(\frac{\pi}{2}+\alpha\right) &= \cos\alpha \\\\[6pt]
\cos\left(\frac{\pi}{2}+\alpha\right) &= -\sin\alpha
\end{align}
\]
O significado geométrico dessas identidades é transparente. O seno de \( \alpha \), que mede o segmento vertical associado ao ângulo agudo no primeiro quadrante, coincide em comprimento com o cosseno de \( \frac{\pi}{2}+\alpha \), que mede o segmento horizontal associado ao ângulo correspondente no segundo quadrante. A única diferença é o sinal, pois este último segmento se estende à esquerda do eixo vertical e portanto carrega um valor negativo. As identidades para tangente e cotangente decorrem imediatamente das definições:

\[
\begin{align}
\tan\alpha &= \frac{\sin\alpha}{\cos\alpha} \\\\[6pt]
\cot\alpha &= \frac{\cos\alpha}{\sin\alpha}
\end{align}
\]

Substituindo as expressões obtidas acima nessas definições, obtém-se:

\[
\begin{align}
\tan\left(\frac{\pi}{2}+\alpha\right) &= \frac{\cos\alpha}{-\sin\alpha} = -\cot\alpha \\\\[6pt]
\cot\left(\frac{\pi}{2}+\alpha\right) &= \frac{-\sin\alpha}{\cos\alpha} = -\tan\alpha
\end{align}
\]

A tangente e a cotangente de \( \pi/2+\alpha \) diferem, portanto, da cotangente e da tangente de \( \alpha \) apenas por uma mudança de sinal, de forma consistente com o fato de que ambas as funções são negativas no segundo quadrante.

## Fórmulas de redução para \( \pi/2 - \alpha \)

Considere agora um ângulo da forma \(\frac{\pi}{2}-\alpha\) em que \( \alpha \) denota um ângulo agudo no primeiro quadrante. Esse ângulo é obtido girando no sentido anti-horário a partir do semieixo positivo \( x \) até \( \frac{\pi}{2} \), e em seguida retornando por \( \alpha \). O giro de retorno traz o lado terminal para a direita do eixo vertical, mantendo-o entre 0 e \( \frac{\pi}{2} \). O ângulo resultante está, portanto, no primeiro quadrante do plano cartesiano.

Uma análise geométrica do triângulo retângulo associado ao lado terminal fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin\left(\frac{\pi}{2}-\alpha\right) &= \cos\alpha \\\\[6pt]
\cos\left(\frac{\pi}{2}-\alpha\right) &= \sin\alpha
\end{align}
\]
Neste caso, ambas as funções mantêm sinal positivo, de forma consistente com o fato de que o ângulo está no primeiro quadrante, e a troca por cofunção permuta seno com cosseno de maneira perfeitamente simétrica. As identidades para tangente e cotangente decorrem diretamente de suas definições como razões:
\[
\begin{align}
\tan\left(\frac{\pi}{2}-\alpha\right) &= \frac{\cos\alpha}{\sin\alpha} = \cot\alpha \\\\[6pt]
\cot\left(\frac{\pi}{2}-\alpha\right) &= \frac{\sin\alpha}{\cos\alpha} = \tan\alpha
\end{align}
\]
A tangente de \( \pi/2-\alpha \) coincide, portanto, com a cotangente de \( \alpha \), e vice-versa, em concordância com a regra geral de que ângulos medidos a partir de um eixo vertical produzem uma troca por cofunção.

## Fórmulas de redução para \( \pi + \alpha \)

Considere agora um ângulo da forma \(\pi+\alpha\), em que \( \alpha \) denota um ângulo agudo. Partindo de \( \pi \), que corresponde à direção negativa do eixo \( x \), a adição de \( \alpha \) gira o lado terminal ligeiramente para baixo, trazendo-o para a região inferior esquerda do plano cartesiano. O ângulo resultante está estritamente entre \( \pi \) e \( 3\pi/2 \), e portanto seu lado terminal cai no terceiro quadrante.

Uma leitura direta das coordenadas do lado terminal no círculo trigonométrico fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin(\pi+\alpha) &= -\sin\alpha \\\\[6pt]
\cos(\pi+\alpha) &= -\cos\alpha
\end{align}
\]
Ambos os valores carregam sinal negativo, como esperado no terceiro quadrante, onde o lado terminal está abaixo do eixo horizontal e à esquerda do eixo vertical. Em módulo, no entanto, cada função coincide com o valor correspondente em \( \alpha \), pois \( \pi+\alpha \) é obtido de \( \alpha \) por uma rotação de exatamente \( \pi \), que reflete o ponto no círculo trigonométrico em relação à origem. As identidades para tangente e cotangente decorrem imediatamente das definições dessas funções como razões:
\[
\begin{align}
\tan(\pi+\alpha) &= \frac{-\sin\alpha}{-\cos\alpha} = \tan\alpha \\\\[6pt]
\cot(\pi+\alpha) &= \frac{-\cos\alpha}{-\sin\alpha} = \cot\alpha
\end{align}
\]
Os dois sinais negativos se cancelam em cada quociente, e a tangente e a cotangente de \( \pi+\alpha \) coincidem, portanto, com as de \( \alpha \). Este é o correspondente analítico do fato de que tangente e cotangente têm período \( \pi \), enquanto seno e cosseno têm período \( 2\pi.\)

## Fórmulas de redução para \( \pi - \alpha \)

Considere agora um ângulo da forma \(\pi-\alpha\) em que \( \alpha \) denota um ângulo agudo. Como \( \pi \) corresponde à direção negativa do eixo \( x \), a subtração de \( \alpha \) gira o lado terminal ligeiramente para cima, trazendo-o para a região superior esquerda do plano cartesiano. O ângulo resultante está estritamente entre \( \pi/2 \) e \( \pi \), e portanto seu lado terminal cai no segundo quadrante.

Uma leitura direta das coordenadas do lado terminal no círculo trigonométrico fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin(\pi-\alpha) &= \sin\alpha \\\\[6pt]
\cos(\pi-\alpha) &= -\cos\alpha
\end{align}
\]
O seno mantém valor positivo, de forma consistente com o fato de que o lado terminal está acima do eixo horizontal, enquanto o cosseno muda de sinal porque o lado terminal está refletido à esquerda do eixo vertical. Em módulo, ambas as funções coincidem com os valores correspondentes em \( \alpha \), pois \( \pi-\alpha \) e \( \alpha \) são simétricos em relação ao eixo vertical. As identidades para tangente e cotangente decorrem imediatamente das definições dessas funções como razões:
\[
\begin{align}
\tan(\pi-\alpha) &= \frac{\sin\alpha}{-\cos\alpha} = -\tan\alpha \\\\[6pt]
\cot(\pi-\alpha) &= \frac{-\cos\alpha}{\sin\alpha} = -\cot\alpha
\end{align}
\]
Ambos os quocientes carregam um único sinal negativo, e a tangente e a cotangente de \( \pi-\alpha \) diferem, portanto, das de \( \alpha \) apenas por uma mudança de sinal. Isso é consistente com o fato de que, no segundo quadrante, ambas as funções assumem valores negativos.

## Fórmulas de redução para \( 3\pi/2 + \alpha \)

Considere agora um ângulo da forma \(\frac{3\pi}{2}+\alpha\) em que \( \alpha \) denota um ângulo agudo. Partindo de \( 3\pi/2 \), que corresponde à direção negativa do eixo \( y \), a adição de \( \alpha \) gira o lado terminal ligeiramente para a direita do eixo vertical. O ângulo resultante está estritamente entre \( 3\pi/2 \) e \( 2\pi \), e portanto seu lado terminal cai no quarto quadrante do plano cartesiano.

Uma leitura direta das coordenadas do lado terminal no círculo trigonométrico fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin\left(\frac{3\pi}{2}+\alpha\right) &= -\cos\alpha \\\\[6pt]
\cos\left(\frac{3\pi}{2}+\alpha\right) &= \sin\alpha
\end{align}
\]
O seno assume valor negativo porque o lado terminal está abaixo do eixo horizontal, enquanto o cosseno permanece positivo, pois o lado terminal cai à direita do eixo vertical. A troca por cofunção está novamente presente, de acordo com a regra geral de que ângulos medidos a partir de um eixo vertical trocam seno por cosseno e tangente por cotangente. As identidades para tangente e cotangente decorrem imediatamente das definições dessas funções como razões:
\[
\begin{align}
\tan\left(\frac{3\pi}{2}+\alpha\right) &= \frac{-\cos\alpha}{\sin\alpha} = -\cot\alpha \\\\[6pt]
\cot\left(\frac{3\pi}{2}+\alpha\right) &= \frac{\sin\alpha}{-\cos\alpha} = -\tan\alpha
\end{align}
\]
Ambos os quocientes carregam um único sinal negativo, e a tangente e a cotangente de \( 3\pi/2+\alpha \) diferem, portanto, da cotangente e da tangente de \( \alpha \) apenas por uma mudança de sinal. Isso é consistente com o fato de que, no quarto quadrante, ambas as funções assumem valores negativos.

## Fórmulas de redução para \( 3\pi/2 - \alpha \)

Considere agora um ângulo da forma \(\frac{3\pi}{2}-\alpha\) em que \( \alpha \) denota um ângulo agudo. Como \( 3\pi/2 \) corresponde à direção negativa do eixo \( y \), a subtração de \( \alpha \) gira o lado terminal de volta em direção a \( \pi \), trazendo-o para a região inferior esquerda do plano cartesiano. O ângulo resultante está estritamente entre \( \pi \) e \( 3\pi/2 \), e portanto seu lado terminal cai no terceiro quadrante.

Uma leitura direta das coordenadas do lado terminal no círculo trigonométrico fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin\left(\frac{3\pi}{2}-\alpha\right) &= -\cos\alpha \\\\[6pt]
\cos\left(\frac{3\pi}{2}-\alpha\right) &= -\sin\alpha
\end{align}
\]
Ambos os valores carregam sinal negativo, de forma consistente com o fato de que, no terceiro quadrante, o lado terminal está abaixo do eixo horizontal e à esquerda do eixo vertical. A troca por cofunção está novamente presente, como esperado para ângulos medidos como desvios de um eixo vertical. As identidades para tangente e cotangente decorrem imediatamente das definições dessas funções como razões:
\[
\begin{align}
\tan\left(\frac{3\pi}{2}-\alpha\right) &= \frac{-\cos\alpha}{-\sin\alpha} = \cot\alpha \\\\[6pt]
\cot\left(\frac{3\pi}{2}-\alpha\right) &= \frac{-\sin\alpha}{-\cos\alpha} = \tan\alpha
\end{align}
\]
Os dois sinais negativos se cancelam em cada quociente, e a tangente de \( 3\pi/2-\alpha \) coincide, portanto, com a cotangente de \( \alpha \), enquanto a cotangente de \( 3\pi/2-\alpha \) coincide com a tangente de \( \alpha \). Isso está de acordo com o fato de que ambas as funções assumem valores positivos no terceiro quadrante.

## Fórmulas de redução para \( 2\pi - \alpha = -\alpha \)

Considere, por fim, um ângulo da forma \(2\pi-\alpha\) em que \( \alpha \) denota um ângulo agudo. Como \( 2\pi \) corresponde a uma volta completa e, portanto, identifica o mesmo lado terminal que 0, a subtração de \( \alpha \) gira o lado terminal ligeiramente abaixo do semieixo positivo \( x \). O ângulo resultante está estritamente entre \( 3\pi/2 \) e \( 2\pi \), e portanto seu lado terminal cai no quarto quadrante.

O ângulo \( 2\pi-\alpha \) é côngruo a \( -\alpha \), isto é, os dois ângulos diferem por um múltiplo inteiro de \( 2\pi \) e, portanto, identificam o mesmo ponto no círculo trigonométrico. Como as funções trigonométricas têm período \( 2\pi \), elas assumem os mesmos valores em \( 2\pi-\alpha \) e em \( -\alpha \), e essa equivalência será usada implicitamente na identidade.

Uma leitura direta das coordenadas do lado terminal no círculo trigonométrico fornece as seguintes identidades para seno e cosseno:
\[
\begin{align}
\sin(2\pi-\alpha) &= -\sin\alpha \\\\[6pt]
\cos(2\pi-\alpha) &= \cos\alpha
\end{align}
\]
O seno assume valor negativo porque o lado terminal está abaixo do eixo horizontal, enquanto o cosseno permanece positivo, pois o lado terminal cai à direita do eixo vertical. Essas identidades também expressam o fato de que o seno é uma função ímpar e o cosseno uma função par do ângulo, já que \( 2\pi-\alpha \) é côngruo a \( -\alpha \). As identidades para tangente e cotangente decorrem imediatamente das definições dessas funções como razões:
\[
\begin{align}
\tan(2\pi-\alpha) &= \frac{-\sin\alpha}{\cos\alpha} = -\tan\alpha \\\\[6pt]
\cot(2\pi-\alpha) &= \frac{\cos\alpha}{-\sin\alpha} = -\cot\alpha
\end{align}
\]
Ambos os quocientes carregam um único sinal negativo, e a tangente e a cotangente de \( 2\pi-\alpha \) diferem, portanto, das de \( \alpha \) apenas por uma mudança de sinal. Isso é consistente com o fato de que, no quarto quadrante, ambas as funções assumem valores negativos, e com a simetria ímpar da tangente e da cotangente em relação à origem.

## Observações estruturais

Além de seu uso computacional imediato, as fórmulas de redução revelam uma característica estrutural das funções trigonométricas que vale a pena enunciar explicitamente. Toda identidade deduzida nesta página é consequência de duas simetrias elementares do círculo trigonométrico: a invariância das coordenadas sob uma rotação de \( 2\pi \), que codifica a periodicidade do seno e do cosseno, e seu comportamento sob reflexões em relação aos eixos coordenados, que produz as mudanças de sinal e as trocas por cofunção. Nesse sentido, as fórmulas de redução são a tradução algébrica de como um ponto se move no círculo trigonométrico sob um grupo finito de transformações rígidas.

Essa perspectiva tem consequências concretas em várias direções. Na resolução de equações trigonométricas, as fórmulas de redução são o que permite reduzir qualquer equação envolvendo \( \sin\theta \), \( \cos\theta \), \( \tan\theta \) ou \( \cot\theta \) a um problema sobre um ângulo de referência agudo, e então recuperar o conjunto completo de soluções explorando a periodicidade. No cálculo integral, elas são rotineiramente usadas para simplificar integrandos da forma \( \sin(k\pi\pm x) \) ou \( \cos(k\pi\pm x) \) antes de aplicar as técnicas padrão de integração. No estudo das séries de Fourier, as mesmas regras de sinal fundamentam a classificação de uma função como par, ímpar ou nenhuma das duas, e determinam quais coeficientes da série se anulam. De um ponto de vista mais avançado, as fórmulas de redução antecipam as fórmulas gerais de adição:

\[
\begin{align}
\sin(\alpha+\beta) &= \sin\alpha\cos\beta+\cos\alpha\sin\beta \\\\[6pt]
\cos(\alpha+\beta) &= \cos\alpha\cos\beta-\sin\alpha\sin\beta
\end{align}
\]

a partir das quais cada identidade desta página pode ser recuperada escolhendo \( \beta \) igual a \( \pi/2 \), \( \pi \), \( 3\pi/2 \) ou \( 2\pi \). O que aparece aqui como um catálogo de casos individuais é, portanto, uma especialização finita de uma única estrutura contínua, e este é o ponto de vista que a trigonometria analítica adota sistematicamente.
