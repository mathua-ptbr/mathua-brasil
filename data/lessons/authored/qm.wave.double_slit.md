# Coerência e interferência da dupla fenda de Young

O experimento da dupla fenda de Thomas Young, de 1801, confirmou a natureza ondulatória da luz ao projetar franjas claras e escuras alternadas a partir de duas fendas estreitas iluminadas por uma única fonte coerente. O mesmo padrão de interferência se forma ponto a ponto quando elétrons, nêutrons ou moléculas individuais atravessam uma dupla fenda, demonstrando que as amplitudes de probabilidade quânticas interferem como ondas. Franjas estáveis exigem tanto coerência temporal (largura espectral estreita) quanto coerência espacial (relação de fase fixa entre as duas fendas).

## Posições e espaçamento das franjas na dupla fenda

Duas fendas estreitas separadas por $d$ iluminam uma tela a uma distância $L \gg d$ com comprimento de onda $\lambda$. O caminho adicional $\Delta r = d\sin\theta$ produz franjas claras em $d\sin\theta = m\lambda$ ($m \in \mathbb{Z}$) e franjas escuras em $d\sin\theta = (m + \frac{1}{2})\lambda$. Para ângulos pequenos ($\sin\theta \approx y/L$), as franjas claras têm espaçamento uniforme $\Delta y = \lambda L/d$.

## Distribuição de intensidade na dupla fenda

Com intensidades iguais de fenda simples $I_0$ e largura de fenda desprezível, a diferença de fase $\phi = (2\pi d\sin\theta)/\lambda$ fornece o campo complexo $E_0(1 + e^{i\phi})$ e a intensidade $I(\theta) = 4 I_0\cos^2(\phi/2) = 4 I_0\cos^2[(\pi d\sin\theta)/\lambda]$.

## Comprimento de coerência temporal e visibilidade das franjas

Uma fonte de largura de banda $\Delta\lambda$ tem comprimento de coerência $L_c \approx \lambda^2/\Delta\lambda$; franjas nítidas exigem $\Delta r \ll L_c$. Para intensidades desiguais dos feixes $I_1$ e $I_2$, o contraste das franjas é medido pela visibilidade $V = (I_{\max} - I_{\min})/(I_{\max} + I_{\min}) = 2\sqrt{I_1 I_2}/(I_1 + I_2)$.

## Definição

Para separação entre fendas $d > 0$ ($\mathrm{m}$), distância à tela $L \gg d$ ($\mathrm{m}$) e comprimento de onda $\lambda > 0$ ($\mathrm{m}$, dimensão $L$), o deslocamento de fase é $\phi = 2\pi d\sin\theta/\lambda$ ($\mathrm{rad}$). As ordens claras $m \in \mathbb{Z}$, o espaçamento paraxial $\Delta y$ ($\mathrm{m}$), a intensidade $I(\theta)$ ($\mathrm{W/m^2}$) e a visibilidade $V \in [0, 1]$ obedecem a
$$d\sin\theta_m = m\lambda, \qquad \Delta y = \frac{\lambda L}{d}, \qquad I(\theta) = 4 I_0\cos^2\!\left(\frac{\phi}{2}\right), \qquad V = \frac{I_{\max} - I_{\min}}{I_{\max} + I_{\min}}.$$

## Dedução

No campo distante ($L \gg d$), os raios provenientes das duas fendas são quase paralelos, com diferença de caminho $\Delta r = d\sin\theta$ e diferença de fase $\phi = (2\pi/\lambda)d\sin\theta$. Somando os fasores complexos do campo elétrico, obtém-se
$$E_P = E_0(1 + e^{i\phi}) = E_0 e^{i\phi/2}\left(e^{-i\phi/2} + e^{i\phi/2}\right) = 2 E_0 e^{i\phi/2}\cos\!\left(\frac{\phi}{2}\right).$$
Como $I \propto |E_P|^2$ e $I_0 \propto |E_0|^2$, obtemos $I(\theta) = 4 I_0\cos^2(\phi/2)$. A média de $\cos^2(\phi/2) = \frac{1}{2}$ ao longo das franjas fornece $\langle I\rangle = 2 I_0$, conservando a energia total.

## Exemplo resolvido

Luz de $\lambda = 600\,\mathrm{nm}$ passa por duas fendas ($d = 0.30\,\mathrm{mm}$) e incide em uma tela a $L = 2.0\,\mathrm{m}$ de distância. Determine $\Delta y$, $y_3$ e $I/I_{\max}$ em $y = 1.0\,\mathrm{mm}$.

1. Espaçamento das franjas: $\Delta y = (6.0 \times 10^{-7}\,\mathrm{m})(2.0\,\mathrm{m})/(3.0 \times 10^{-4}\,\mathrm{m}) = 4.0\,\mathrm{mm}$. Verificação de unidades: $\mathrm{m^2/m} = \mathrm{m}$.
2. Terceira ordem clara: $y_3 = 3\Delta y = 12.0\,\mathrm{mm}$.
3. Em $y = 1.0\,\mathrm{mm} = \Delta y/4$, $\phi/2 = \pi/4$, logo $I/I_{\max} = \cos^2(\pi/4) = 0.50$.

## Casos limites e validade

Quando $\lambda/d \to 0$, $\Delta y \to 0$ e as franjas se desfocam em luz geométrica uniforme. Se $d < \lambda$, apenas $m = 0$ satisfaz $|\sin\theta| \le 1$. Em ângulos amplos ($y \sim L$), a aproximação de ângulos pequenos falha e $y_m = L\tan[\arcsin(m\lambda/d)]$ deve substituir $m\lambda L/d$.

### Erro comum

Os estudantes frequentemente definem $I_{\max} = 2 I_0$ em vez de $4 I_0$. A adição construtiva dobra a amplitude do campo para $2 E_0$, quadruplicando a intensidade de pico para $4 I_0$, enquanto as franjas escuras caem a zero.

## Conceitos relacionados

Esta aula se baseia em Superposição de ondas e frequências de batimento e em Ondas eletromagnéticas planas e polarização. Ela leva diretamente a Interferência em filmes finos e deslocamentos de fase, Difração de Fraunhofer por fenda simples e rede de difração e Ondas de matéria de de Broglie e difração de elétrons.
