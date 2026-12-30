# Movimento de projéteis em gravidade uniforme

Arremessar uma pedra através de um campo traça um arco simétrico e gracioso porque a gravidade puxa puramente para baixo, enquanto nenhuma força horizontal atua depois que a pedra deixa sua mão. O movimento de projéteis ilustra o princípio da superposição da cinemática: o movimento bidimensional sob um campo gravitacional vertical constante se decompõe completamente em movimento horizontal de velocidade constante e movimento vertical de aceleração constante, compartilhando o mesmo parâmetro de tempo. Essa idealização prevê com precisão as trajetórias de projéteis densos e lentos em curtas distâncias, onde a resistência do ar, a curvatura da Terra e a rotação planetária são desprezíveis.

## Definição

Escolha um sistema de coordenadas cartesianas com eixo horizontal $x$ ao longo do azimute de lançamento e eixo vertical $y$ apontando para cima, com origem no ponto de lançamento $(x_0, y_0) = (0, 0)$, a menos que uma elevação inicial $h$ seja indicada. Um projétil é lançado em $t = 0$ com velocidade inicial $v_0$ ($\text{m/s}$, dimensão $[L][T]^{-1}$) a um ângulo de elevação $\theta$ acima da horizontal ($0 \le \theta \le \pi/2$). A aceleração gravitacional constante é $\mathbf{g} = -g\hat{\mathbf{j}}$ com $g > 0$ ($\text{m/s}^2$, dimensão $[L][T]^{-2}$). As componentes da velocidade inicial são $v_{0x} = v_0\cos\theta$ e $v_{0y} = v_0\sin\theta$.

## Componentes horizontal e vertical independentes

Como $a_x = 0$ e $a_y = -g$, as duas equações de coordenadas evoluem independentemente:
$$x(t) = (v_0\cos\theta)t, \qquad y(t) = y_0 + (v_0\sin\theta)t - \frac{1}{2}gt^2.$$
As componentes da velocidade são $v_x(t) = v_0\cos\theta$ (constante durante todo o voo) e $v_y(t) = v_0\sin\theta - gt$. No ponto mais alto (ápice), $v_y = 0$, enquanto $v_x$ permanece $v_0\cos\theta$.

## Tempo de voo, altura do ápice e alcance horizontal

Em terreno plano ($y_0 = 0$), o projétil atinge seu ápice em $t_{\text{ápice}} = (v_0\sin\theta)/g$ com altura máxima
$$H = \frac{v_0^2\sin^2\theta}{2g}.$$
Retornar a $y = 0$ leva um tempo total de voo $T = 2t_{\text{ápice}} = (2v_0\sin\theta)/g$. Multiplicando $T$ pela velocidade horizontal constante, obtém-se o alcance horizontal em terreno plano:
$$R = v_{0x}T = \frac{v_0^2\sin(2\theta)}{g}.$$

## Equação da trajetória parabólica

Eliminando $t = x / (v_0\cos\theta)$ de $y(t)$, obtém-se a trajetória espacial para $y_0 = 0$:
$$y(x) = x\tan\theta - \frac{g}{2v_0^2\cos^2\theta}x^2.$$
Essa expressão quadrática em $x$ prova que toda trajetória ideal de projétil em gravidade uniforme é uma parábola com concavidade voltada para baixo, e fornece diretamente a altura do projétil em qualquer distância horizontal $x$ do alvo.

## Dedução

Comece pela descrição cinemática de Newton $\ddot{x} = 0$ e $\ddot{y} = -g$ com dados iniciais $x(0) = 0$, $y(0) = 0$, $\dot{x}(0) = v_0\cos\theta$ e $\dot{y}(0) = v_0\sin\theta$. Integrando uma vez, obtém-se $\dot{x}(t) = v_0\cos\theta$ e $\dot{y}(t) = v_0\sin\theta - gt$. Integrando novamente, obtém-se $x(t) = v_0 t\cos\theta$ e $y(t) = v_0 t\sin\theta - \frac{1}{2}gt^2$. Fazendo $y(T) = 0$ para $T > 0$, obtém-se $T(v_0\sin\theta - \frac{1}{2}gT) = 0$, logo $T = 2v_0\sin\theta / g$. Substituindo $T$ em $x(T)$ e aplicando $2\sin\theta\cos\theta = \sin(2\theta)$, obtém-se $R = v_0^2\sin(2\theta)/g$.

## Exemplo resolvido

Uma rampa de lançamento dispara uma esfera de aço do solo plano com componentes $v_{0x} = 15\text{ m/s}$ e $v_{0y} = 20\text{ m/s}$ em gravidade uniforme $g = 10\text{ m/s}^2$. Encontre a altura máxima, o tempo total de voo e o alcance horizontal.

O ápice ocorre quando $v_y = 0$: $t_{\text{ápice}} = v_{0y}/g = 20 / 10 = 2\text{ s}$. A altura máxima é $H = v_{0y}^2/(2g) = 400 / 20 = 20\text{ m}$. Em terreno plano, o tempo total de voo é $T = 2t_{\text{ápice}} = 4\text{ s}$. O alcance horizontal é $R = v_{0x}T = (15\text{ m/s})(4\text{ s}) = 60\text{ m}$. Verifique por $R = 2v_{0x}v_{0y}/g = 2(15)(20)/10 = 60\text{ m}$. Verificação dimensional: $(\text{m/s})^2/(\text{m/s}^2) = \text{m}$.

## Casos limites e validade

Em $\theta = 0$ (lançamento horizontal de $y_0 = 0$), $T = 0$ e $R = 0$; em $\theta = \pi/2$ (verticalmente para cima), $R = 0$ e $H = v_0^2/(2g)$. O alcance é máximo em $\theta = \pi/4$, onde $\sin(2\theta) = 1$, e ângulos complementares $\theta$ e $\pi/2 - \theta$ produzem alcances idênticos em terreno plano. Para lançamentos elevados ($y_0 > 0$), $R = v_0^2\sin(2\theta)/g$ deixa de valer e o ângulo ótimo cai abaixo de $45^\circ$. A resistência aerodinâmica quebra a simetria da trajetória, encurtando o trecho de descida e reduzindo tanto $H$ quanto $R$.

### Erro comum

Os estudantes frequentemente aplicam $R = v_0^2\sin(2\theta)/g$ quando um projétil é lançado de um penhasco de altura $h > 0$ em direção a um terreno mais baixo. Essa fórmula exige $y_{\text{final}} = y_{\text{inicial}}$. Para um lançamento elevado, sempre resolva $y_0 + v_{0y}T - \frac{1}{2}gT^2 = 0$ para a raiz positiva $T$ antes de calcular $x(T) = v_{0x}T$.

## Conceitos relacionados

Esta aula se baseia em Aceleração e cinemática de aceleração constante e em Adição de vetores e multiplicação por escalar. Ela fornece preparação física para a Segunda lei de Newton e equação do movimento e para Arrasto de fluido linear e quadrático.
