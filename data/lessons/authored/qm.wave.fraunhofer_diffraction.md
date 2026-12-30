# Difração de Fraunhofer por fenda simples e por rede de difração

Sempre que uma frente de onda atravessa uma abertura finita, as ondaletas secundárias de Huygens-Fresnel se espalham pelas bordas e interferem. No limite de Fraunhofer (campo distante) $L \gg a^2/\lambda$ para largura de abertura $a$, a amplitude no anteparo distante é a transformada de Fourier espacial da função de transmissão da abertura. A difração por fenda simples explica por que aberturas mais estreitas espalham as ondas mais amplamente e modula as franjas de fenda dupla, enquanto redes de difração de múltiplas fendas dispersam comprimentos de onda com alto poder de resolução cromática para espectroscopia atômica.

## Mínimos de difração por fenda simples e largura central

Emparelhar faixas separadas por $a/2$ ao longo de uma fenda de largura $a$ mostra cancelamento completo sempre que $a\sin\theta = m\lambda$ ($m = \pm 1, \pm 2, \dots$; $m = 0$ é o pico central). O lóbulo brilhante central tem o dobro da largura dos lóbulos secundários, abrangendo $W = 2\lambda L/a$ em ângulos pequenos.

## Perfil de intensidade de Fraunhofer por fenda simples

Integrar as ondaletas ao longo de $[-a/2, a/2]$ fornece $I(\theta) = I_0(\sin\beta/\beta)^2$ com $\beta = (\pi a\sin\theta)/\lambda$. Como o primeiro pico lateral próximo de $\beta \approx 1,43\pi$ atinge apenas $4,7\%$ de $I_0$, a maior parte da potência permanece dentro do pico central.

## Redes de difração e poder de resolução cromática

Uma rede de $N$ fendas de período $d$ produz máximos principais nítidos em $d\sin\theta = m\lambda$ ($m \in \mathbb{Z}$) com intensidade de pico $N^2 I_1$. Como o zero adjacente está em defasagem $\pi/N$, o poder de resolução cromática na ordem $m$ é $R = \lambda/\Delta\lambda = m N$.

## Definição

Para largura de fenda $a > 0$ ($\mathrm{m}$), espaçamento da rede $d > 0$ ($\mathrm{m}$), número de fendas iluminadas $N \ge 2$ e comprimento de onda $\lambda > 0$ ($\mathrm{m}$, dimensão $L$), defina $\beta = (\pi a\sin\theta)/\lambda$ ($\mathrm{rad}$). No regime de Fraunhofer $L \gg a^2/\lambda$:
$$I_{\text{slit}}(\theta) = I_0\left(\frac{\sin\beta}{\beta}\right)^2, \qquad a\sin\theta_m = m\lambda \quad (m \in \mathbb{Z}\setminus\{0\}),$$
$$d\sin\theta_m = m\lambda \quad (\text{máximos da rede}), \qquad R = \frac{\lambda}{\Delta\lambda} = m N.$$

## Dedução

Integrar a amplitude uniforme $E_0/a$ ao longo de $u \in [-a/2, a/2]$ com fase $-k u\sin\theta$ fornece
$$E(\theta) = \frac{E_0}{a}\int_{-a/2}^{a/2} e^{-i k u\sin\theta}\,\mathrm{d}u = E_0\frac{\sin\beta}{\beta}, \qquad \beta = \frac{\pi a\sin\theta}{\lambda}.$$
Assim, $I(\theta) = I_0(\sin\beta/\beta)^2$ se anula em $a\sin\theta = m\lambda$ ($m \neq 0$). Para $N$ fendas espaçadas por $d$, a soma geométrica multiplica $I_{\text{slit}}$ por $(\sin N\alpha/\sin\alpha)^2$ ($\alpha = \pi d\sin\theta/\lambda$); igualar a largura do primeiro zero $\Delta\alpha = \pi/N$ à dispersão de ordem $m$ fornece $R = mN$.

## Exemplo resolvido

Uma rede tem $500\,\text{linhas/mm}$ iluminada ao longo de $4,0\,\mathrm{mm}$ por luz em incidência normal ($\lambda = 600\,\mathrm{nm}$). Determine $d$, $\theta_1$, $m_{\max}$ e $R$ de terceira ordem.

1. Espaçamento $d = 1\,\mathrm{mm}/500 = 2000\,\mathrm{nm}$; número de fendas $N = 4,0 \times 500 = 2000$.
2. Primeira ordem: $\sin\theta_1 = \lambda/d = 600/2000 = 0,30 \implies \theta_1 \approx 17,46^\circ$.
3. Ordem máxima: $m_{\max} = \lfloor 2000/600 \rfloor = 3$.
4. Poder de resolução: $R = 3 \times 2000 = 6000$, resolvendo $\Delta\lambda = 600/6000 = 0,10\,\mathrm{nm}$. Verificação de unidades: $R$ é adimensional.

## Casos limites e validade

Quando $a \gg \lambda$, $\theta_1 \approx \lambda/a \to 0$ recupera a sombra geométrica nítida. Quando $a \le \lambda$, não existem mínimos escuros e a luz se espalha por todo o hemisfério frontal. A distâncias próximas $L \lesssim a^2/\lambda$ (difração de Fresnel), os termos de fase quadrática quebram a fórmula simples da transformada de Fourier.

### Erro comum

Os estudantes frequentemente confundem a equação de mínimo por fenda simples $a\sin\theta = m\lambda$ ($m \neq 0$) com franjas brilhantes porque ela espelha a fórmula de máximo da rede $d\sin\theta = m\lambda$. Múltiplos inteiros na fenda simples localizam zeros escuros, enquanto múltiplos inteiros na rede localizam picos principais brilhantes.

## Conceitos relacionados

Esta aula se baseia em Coerência e interferência de fenda dupla de Young e em Transformadas de Fourier e EDOs. Ela leva diretamente a Aberturas circulares e ao critério de resolução de Rayleigh.
