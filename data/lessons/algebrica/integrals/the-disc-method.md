> Conteúdo adaptado de [Algebrica](https://algebrica.org/the-disc-method/), CC BY-NC 4.0

## Sólidos gerados por rotação

O método dos discos é usado para calcular o volume de sólidos de revolução, que são gerados pela rotação de uma região plana em torno de uma reta fixa. Durante a rotação, cada ponto da região descreve uma circunferência cujo plano é perpendicular ao eixo de rotação, e a união de todas essas circunferências forma o sólido.

Seja \(f\) uma função contínua em \([a, b]\) com \(f(x) \geq 0,\) e seja \(R\) a região limitada superiormente pelo gráfico \(y = f(x),\) inferiormente pelo eixo \(x,\) e lateralmente pelas retas \(x = a\) e \(x = b.\) Nesse caso, o eixo \(x\) é o eixo de rotação.

![IMG. 1](/diagrams/algebrica/the-disk-method-1.svg)

Ao rotacionar a região \(R\) em torno do eixo \(x\), obtém-se um sólido, que chamamos de \(S,\) cujas seções transversais perpendiculares ao eixo são discos circulares.

![IMG. 2](/diagrams/algebrica/the-disk-method-2.svg)


Obtivemos um sólido que se assemelha a um cilindro que se alarga à medida que \(x\) diminui. Como podemos calcular seu volume? Primeiro, recordamos a fórmula do volume de um cilindro circular reto de raio \(r\) e altura \(h,\) dada por:

\[V = \pi r^2h \tag{1}\]

Dividimos agora o intervalo \([a, b]\) em \(n\) subintervalos, cada um de largura \(\Delta x = (b - a)/n,\) com pontos de divisão satisfazendo:

\[a = x_0 < x_1 < \dots < x_n = b.\]

Um subintervalo típico \([x_{k-1}, x_k]\) determina uma fatia de \(S\) perpendicular ao eixo \(x.\) Dentro desse subintervalo, escolhemos um ponto \(x_k^{*}\) no qual medir a altura do gráfico (excluindo os extremos). Aproximamos então a fatia por um cilindro de espessura \(\Delta x\) cuja base circular tem raio igual à altura do gráfico em \(x_k^{*},\) ou seja, \(f(x_k^{*}).\) Aplicando a fórmula do volume do cilindro \((1)\) a esse disco, obtemos:

\[\Delta V_k = \pi \big(f(x_k^{*})\big)^2 \Delta x\]

Estendendo esse procedimento e somando as contribuições de todas as fatias nas quais podemos conceitualmente dividir o sólido ao longo do intervalo, obtemos a seguinte aproximação para o volume de \(S\):

\[V \approx \sum_{k=1}^{n} \pi \big(f(x_k^{*})\big)^2 \Delta x \tag{2}\]

O lado direito é uma soma de Riemann para a função \(\pi(f(x))^2\) em \([a, b].\) À medida que \(\Delta x\) tende a 0 na partição, os discos tornam-se mais finos e acompanham o perfil do sólido com mais precisão, de modo que a soma converge para a integral definida. Podemos, portanto, expressar o volume do sólido de revolução gerado pela rotação de \(R\) em torno do eixo \(x\) como a seguinte integral ao longo do intervalo:

\[V = \int_a^b \pi \big(f(x)\big)^2 \ dx \tag{3}\]

O raio do disco em \(x\) é o valor \(f(x),\) e seu quadrado, multiplicado por \(\pi,\) fornece a área \(\pi r^2\) de cada base circular.

- - -

A mesma construção também se aplica quando o eixo de rotação é o eixo \(y.\) Se uma região está entre o gráfico \(x = g(y)\) e o eixo \(y,\) para \(c \leq y \leq d\) com \(g(y) \geq 0,\) rotacioná-la em torno do eixo \(y\) produz discos perpendiculares a esse eixo, e \((3)\) pode ser reescrita como:

\[V = \int_c^d \pi \big(g(y)\big)^2 \ dy \tag{4}\]

Como se pode ver, os papéis das variáveis se invertem, enquanto o princípio usado para construir o volume permanece o mesmo.

## Exemplo

Como exemplo, calculamos o volume do sólido gerado pela rotação em torno do eixo \(x\) da região \(R\) entre a curva \(y = \sqrt{x}\) e o eixo \(x,\) ao longo do intervalo \(0 \leq x \leq 4.\) O sólido resultante é um parabolóide de revolução e se assemelha a uma tigela com superfície lisa.

![IMG. 3](/diagrams/algebrica/the-disk-method-3.svg)

Em \(x,\) a seção transversal perpendicular ao eixo é um disco de raio \(f(x) = \sqrt{x},\) então sua área é \(\pi(\sqrt{x})^2 = \pi x.\) Como o eixo de rotação coincide com o eixo \(x,\) podemos aplicar o método dos discos diretamente para calcular o volume usando \((3),\) obtendo:

\[V = \int_0^4 \pi \big(\sqrt{x}\big)^2 \ dx\]

Efetuando os cálculos, obtemos:

\[V = \int_0^4 \pi x \ dx = \pi \int_0^4 x \ dx\]

Usamos então o teorema fundamental do cálculo para calcular o volume avaliando a integral nos extremos do nosso intervalo:

\[V = \pi \left[ \frac{x^2}{2} \right]_0^4 = \pi \left( \frac{16}{2} - \frac{0}{2} \right) = 8\pi\]

Assim, o parabolóide obtido pela rotação de \(R\) tem volume \(8\pi.\)


## Quando o método se aplica

Sob quais condições podemos usar \((3)\) e \((4)\) para calcular o volume de um sólido de revolução? Utilizamos duas hipóteses principais na construção anterior.

A primeira é a continuidade de \(f\) em \([a, b],\) que garante que \(f\) é integrável e que seu quadrado também é integrável, de modo que as somas de Riemann convergem para a integral que fornece o volume. A continuidade é uma condição suficiente, mas não necessária. O método também se aplica, por exemplo, a funções limitadas com um número finito de descontinuidades.

A segunda hipótese diz respeito à posição da região em relação ao eixo. O método dos discos se aplica quando toda seção transversal do sólido perpendicular ao eixo de rotação é um disco completo, mas se a região está separada do eixo, as seções transversais são anéis, e o método dos anéis pode ser usado nesses casos. Alternativamente, o método das cascas cilíndricas pode ser usado.

- - -

A condição \(f(x) \geq 0\) pode ser dispensada quando a região a ser rotacionada está entre o gráfico e o eixo \(x.\) Se \(f(x) < 0,\) o segmento que une o eixo ao gráfico está abaixo do eixo, mas sua rotação ainda gera um disco. Seu raio é o comprimento do segmento, dado pelo valor absoluto de \(f(x).\)

Por exemplo, considere um ponto do gráfico com ordenada 2 e outro com ordenada \(-2.\) Em cada caso, rotacionar o segmento que une o ponto ao eixo gera um disco de raio 2 e área \(4\pi.\) Assim, o raio do disco é sempre positivo.

Em geral, então, a área da seção transversal é \(\pi|f(x)|^2 = \pi(f(x))^2,\) de modo que a fórmula do volume permanece válida mesmo quando \(f\) assume valores negativos ou muda de sinal dentro do intervalo.

O mesmo raciocínio se aplica à rotação em torno de qualquer reta paralela a um eixo coordenado. Se a região entre o gráfico \(y = f(x)\) e a reta horizontal \(y = c,\) para \(a \leq x \leq b\) com \(f(x) \geq c,\) rotaciona em torno dessa reta, o raio em \(x\) é a distância \(f(x) - c,\) e o volume se torna:

\[\int_a^b \pi\big(f(x) - c\big)^2 \ dx\]

A estrutura da fórmula permanece essencialmente a mesma que em \((3)\) e \((4),\) mas o raio é medido a partir do eixo de rotação real.
