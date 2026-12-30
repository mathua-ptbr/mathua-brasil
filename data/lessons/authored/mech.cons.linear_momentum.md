# Momento linear e impulso

Um taco de beisebol golpeia uma bola arremessada por pouco mais de um milissegundo, exercendo uma força de contato que oscila violentamente e cujo pico exato é quase impossível de medir — ainda assim, a variação total da velocidade da bola é governada de forma limpa pela integral no tempo dessa força, chamada impulso. Juntamente com a terceira lei de Newton, a relação impulso-momento explica por que o momento linear total de qualquer sistema isolado permanece estritamente constante em colisões, recuos e explosões, mesmo quando a energia cinética se dissipa como calor ou som.

## Definição

O momento linear de uma partícula de massa $m > 0$ ($\text{kg}$) e velocidade $\mathbf{v}$ ($\text{m/s}$) é $\mathbf{p} = m\mathbf{v}$, com dimensão $[M][L][T]^{-1}$ e unidade SI $\text{kg}\cdot\text{m/s} = \text{N}\cdot\text{s}$. O impulso exercido por uma força $\mathbf{F}(t)$ ao longo de $[t_1, t_2]$ é $\mathbf{J} = \int_{t_1}^{t_2} \mathbf{F}(t)\,dt = \mathbf{F}_{\text{méd}}\Delta t$ (também em $\text{N}\cdot\text{s}$). O momento total de um sistema de $N$ partículas é $\mathbf{P} = \sum_{i=1}^N m_i \mathbf{v}_i$. Ao longo de um eixo, a direção é codificada estritamente pelo sinal de $v_x$ e $J_x$.

## Teorema do impulso-momento e força média de impacto

Integrando $\mathbf{F}_{\text{res}} = d\mathbf{p}/dt$ obtém-se o teorema do impulso-momento:
$$\mathbf{J} = \Delta\mathbf{p} = \mathbf{p}_2 - \mathbf{p}_1 = m(\mathbf{v}_2 - \mathbf{v}_1).$$
Conhecer a duração do contato $\Delta t$ determina a força média de impacto $\mathbf{F}_{\text{méd}} = \Delta\mathbf{p}/\Delta t$. Zonas de deformação e airbags preservam o mesmo $\Delta\mathbf{p}$ enquanto alongam $\Delta t$, reduzindo a força de pico sobre os passageiros.

## Conservação do momento em recuos isolados

Quando o impulso externo resultante se anula ($\mathbf{J}_{\text{ext}} = \mathbf{0}$), o momento linear total se conserva:
$$\sum_{i} m_i \mathbf{v}_{i,\text{inicial}} = \sum_{i} m_i \mathbf{v}_{i,\text{final}}.$$
Para um recuo de dois corpos inicialmente em repouso (canhão e projétil, astronauta e ferramenta), $m_1 v_1 + m_2 v_2 = 0$, logo $v_1 = -(m_2/m_1)v_2$.

## Perfis de força variável no tempo e rebotes vetoriais

Para um pulso de impacto triangular ou trapezoidal $F(t)$, o impulso é igual à área geométrica com sinal sob o gráfico de $F(t)$. Quando uma bola quica em uma parede com velocidade $-v_2$ após se aproximar com $+v_1$ (com $v_1, v_2 > 0$), o módulo da variação do momento é $m(v_1 + v_2)$ — e não $m(v_1 - v_2)$ — porque inverter a velocidade exige primeiro parar a bola e depois acelerá-la no sentido oposto.

## Dedução

Parta da segunda lei de Newton para um sistema de $N$ partículas, $\mathbf{F}_{\text{ext}}(t) = d\mathbf{P}/dt$, em que todas as forças internas já se cancelam em pares de ação e reação. Integre ambos os lados de $t_1$ a $t_2$:
$$\mathbf{J}_{\text{ext}} = \int_{t_1}^{t_2} \mathbf{F}_{\text{ext}}(t)\,dt = \int_{t_1}^{t_2} \frac{d\mathbf{P}}{dt}\,dt = \mathbf{P}(t_2) - \mathbf{P}(t_1).$$
Impor $\mathbf{F}_{\text{ext}} = \mathbf{0}$ (ou adotar a aproximação de impulso $\Delta t \to 0$ durante uma colisão breve, na qual a gravidade externa finita contribui com impulso desprezível $mg\Delta t \approx 0$) fornece $\mathbf{P}(t_2) = \mathbf{P}(t_1)$.

## Exemplo resolvido

Uma bola de borracha de massa $m = 0,4\text{ kg}$ atinge perpendicularmente uma parede rígida com $v_1 = +15\text{ m/s}$ ($+x$ no sentido da parede) e rebate com $v_2 = -10\text{ m/s}$ após uma duração de contato de $\Delta t = 0,02\text{ s}$. Determine o impulso exercido pela parede e a força média exercida sobre a bola.

Calcule a variação do momento com os sinais:
$$J_x = m(v_2 - v_1) = 0,4(-10 - 15) = 0,4(-25) = -10\text{ N}\cdot\text{s}.$$
Divida pelo tempo de contato para obter a força média:
$$F_{\text{méd},x} = \frac{J_x}{\Delta t} = \frac{-10\text{ N}\cdot\text{s}}{0,02\text{ s}} = -500\text{ N}.$$
O sinal negativo confirma que a parede empurra no sentido $-x$, afastando-se dela. Verificação dimensional: $(\text{kg}\cdot\text{m/s})/\text{s} = \text{N}$.

## Casos-limite e validade

Se a bola grudar na parede ($v_2 = 0$), $|J_x| = m v_1 = 6\text{ N}\cdot\text{s}$, estritamente menor que o impulso do rebote $10\text{ N}\cdot\text{s}$; um rebote elástico ($v_2 = -v_1$) dobra o impulso para $2 m v_1$. A conservação do momento falha para um subsistema escolhido sempre que um impulso externo não modelado (como o atrito com a parede ou um pino de articulação) atua durante $\Delta t$ e, a velocidades próximas de $c$, o momento se torna $\gamma m\mathbf{v}$.

### Erro comum

Os estudantes costumam subtrair velocidades escalares em vez de velocidades com sinal em um rebote, escrevendo $m(15 - 10) = 2\text{ N}\cdot\text{s}$ em vez de $m(-10 - 15) = -10\text{ N}\cdot\text{s}$. Escolha sempre um eixo positivo e mantenha os sinais explícitos em cada vetor velocidade antes de subtrair.

## Conceitos relacionados

Esta aula se apoia em Forças internas e dinâmica de muitas partículas e em Integrais definidas e área. Ela dá suporte a Colisões elásticas em uma e duas dimensões, Colisões inelásticas e coeficiente de restituição, Sistemas de massa variável e a equação do foguete de Tsiolkovsky e Energia relativística e quadrimomento.
