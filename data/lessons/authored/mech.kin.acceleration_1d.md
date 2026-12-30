# Aceleração e cinemática de aceleração constante

Sempre que um objeto acelera, desacelera ou inverte o sentido ao longo de uma reta, sua velocidade está variando no tempo. A aceleração mede essa taxa de variação e fornece a ponte cinemática direta com a dinâmica newtoniana, pois as forças produzem acelerações, e não velocidades. Quando a força resultante sobre um corpo é constante, a aceleração permanece constante e toda a trajetória se reduz a uma família algébrica compacta de equações que relacionam posição, velocidade, aceleração e tempo decorrido. Essas relações governam corpos em queda livre nas proximidades da superfície da Terra, veículos freando e trens em aceleração uniforme, sempre que o arrasto e a curvatura forem desprezíveis.

## Definição

Para o movimento unidimensional ao longo de um eixo $x$ com vetor unitário $\hat{\mathbf{i}}$, a aceleração instantânea é $a_x(t) = dv_x/dt = d^2x/dt^2$, com dimensão $[L][T]^{-2}$ e unidade SI $\text{m/s}^2$. A aceleração média em $[t_1, t_2]$ é $a_{\text{avg}} = (v_x(t_2) - v_x(t_1))/(t_2 - t_1)$. Tomamos o sentido positivo de $x$ como fixado previamente; um objeto acelera quando $v_x$ e $a_x$ têm o mesmo sinal e desacelera quando têm sinais opostos. As condições iniciais em $t = 0$ são denotadas por $x_0 = x(0)$ e $v_0 = v_x(0)$.

## Aceleração instantânea e média

A aceleração média depende apenas das velocidades inicial e final ao longo de $\Delta t$, ignorando picos ou vales intermediários. A aceleração instantânea é a inclinação do gráfico velocidade-tempo $v_x(t)$ em um instante específico. Se a posição for dada como uma função cúbica ou de grau superior do tempo, derivar duas vezes fornece uma aceleração variável no tempo $a_x(t)$ e somente quando $x(t)$ é no máximo quadrática em $t$ a aceleração é constante.

## Equações da cinemática com aceleração constante

Quando $a_x = a$ é constante, a velocidade cresce linearmente e a posição cresce quadraticamente no tempo:
$$v(t) = v_0 + at, \qquad x(t) = x_0 + v_0 t + \frac{1}{2}at^2.$$
Como a velocidade varia linearmente, a velocidade média em $[0, t]$ é simplesmente a média aritmética $\frac{1}{2}(v_0 + v)$, o que dá $\Delta x = \frac{1}{2}(v_0 + v)t$.

## Relação velocidade-deslocamento independente do tempo

Eliminando $t$ entre as equações de velocidade e posição, obtém-se uma relação direta entre velocidade inicial, velocidade final, aceleração constante e deslocamento resultante:
$$v^2 = v_0^2 + 2a(x - x_0).$$
Essa identidade é especialmente prática para distâncias de parada, alturas máximas em queda livre vertical e cálculos de velocidade de lançamento quando a duração do percurso não é dada nem necessária.

## Dedução

Parta de $dv/dt = a$ com $a$ constante e integre de $t' = 0$ a $t' = t$:
$$v(t) - v_0 = \int_0^t a\,dt' = at \implies v(t) = v_0 + at.$$
Substitua $dx/dt = v_0 + at$ e integre mais uma vez de 0 a $t$:
$$x(t) - x_0 = \int_0^t (v_0 + at')\,dt' = v_0 t + \frac{1}{2}at^2.$$
Para eliminar o tempo, resolva a primeira relação para $t = (v - v_0)/a$ (para $a \neq 0$) e substitua em $\Delta x = \frac{1}{2}(v_0 + v)t$:
$$\Delta x = \frac{v^2 - v_0^2}{2a} \implies v^2 = v_0^2 + 2a\Delta x.$$

## Exemplo resolvido

Um trem de passageiros viajando a $v_0 = 24\text{ m/s}$ ao longo de um trilho reto aplica frenagem uniforme com $a = -3\text{ m/s}^2$ até parar. Determine o tempo de frenagem e a distância de parada.

Faça $v = 0$ em $v = v_0 + at$: $0 = 24 + (-3)t$, o que dá $t = 24 / 3 = 8\text{ s}$. Para a distância de parada, aplique $v^2 = v_0^2 + 2a\Delta x$:
$$0 = (24\text{ m/s})^2 + 2(-3\text{ m/s}^2)\Delta x \implies 6\Delta x = 576 \implies \Delta x = 96\text{ m}.$$
Confira com a equação da posição: $\Delta x = 24(8) + \frac{1}{2}(-3)(8)^2 = 192 - 96 = 96\text{ m}$. Verificação dimensional: $(\text{m/s})^2 / (\text{m/s}^2) = \text{m}$.

## Casos limites e validade

Fazendo $a = 0$, recupera-se o movimento uniforme $v(t) = v_0$ e $x(t) = x_0 + v_0 t$, enquanto fazendo $v_0 = 0$ obtém-se $\Delta x = \frac{1}{2}at^2$ e $v^2 = 2a\Delta x$, mostrando que a distância de parada escala com $v_0^2$. Essas fórmulas tornam-se inválidas sempre que a aceleração varia com o tempo, a posição ou a velocidade, como durante o arrasto em fluidos, a oscilação harmônica ou o empuxo variável; nesses regimes é preciso integrar $a = dv/dt$ ou $v\,dv/dx = a$ diretamente.

### Erro comum

Os estudantes frequentemente confundem aceleração negativa com desaceleração. Se um carro se move no sentido negativo de $x$ ($v_x = -15\text{ m/s}$) com $a_x = -2\text{ m/s}^2$, sua velocidade passa a $-17\text{ m/s}$ após $1\text{ s}$, de modo que seu módulo da velocidade aumenta. A desaceleração ocorre apenas quando $v_x$ e $a_x$ têm sinais opostos.

## Conceitos relacionados

Esta aula se apoia em Posição, deslocamento e velocidade em mecânica e em Integrais definidas e área. Ela dá suporte a Lançamento oblíquo em gravidade uniforme, Análise dimensional e escalonamento físico e Segunda lei de Newton e equação do movimento.
